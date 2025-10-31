package bot

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"
	"github.com/tensved/bobrix/mxbot"
	"github.com/tensved/bobrix/mxbot/messages"

	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"

	"summarizer-service/internal/config"
	"summarizer-service/internal/proto"
	summarizer_snet "summarizer-service/internal/snet"
)

// SummarizerBot handles message summarization in Matrix rooms
type SummarizerBot struct {
	bobrixBot  mxbot.Bot
	snetClient *summarizer_snet.SNETClient

	logger *zerolog.Logger

	isRunning bool
	mu        sync.RWMutex
}

// NewSummarizerBot creates a new summarizer bot instance
func NewSummarizerBot(snetClient *summarizer_snet.SNETClient) (*SummarizerBot, error) {
	logger := zerolog.New(os.Stdout).With().Timestamp().Logger()

	bobrixBot, err := mxbot.NewDefaultBot("summarizer", &mxbot.BotCredentials{
		Username:      config.Matrix.Username,
		Password:      config.Matrix.Password,
		HomeServerURL: config.Matrix.HomeserverURL,
		PickleKey:     []byte(config.Matrix.PickleKey),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create bobrix bot: %w", err)
	}

	bot := &SummarizerBot{
		bobrixBot:  bobrixBot,
		snetClient: snetClient,
		logger:     &logger,
	}

	if err := bot.setupEventHandlers(); err != nil {
		return nil, fmt.Errorf("failed to setup event handlers: %w", err)
	}

	return bot, nil
}

// Start launches the summarizer bot
func (b *SummarizerBot) Start(ctx context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.isRunning {
		return fmt.Errorf("bot is already running")
	}

	go func() {
		err := b.bobrixBot.StartListening(ctx)
		if err != nil {
			b.logger.Error().Err(err).Msg("❌ Bobrix bot sync error")
		}
	}()

	b.isRunning = true

	return nil
}

// setupEventHandlers configures event handlers for the bobrix bot
func (b *SummarizerBot) setupEventHandlers() error {
	b.bobrixBot.AddEventHandler(
		mxbot.AutoJoinRoomHandler(b.bobrixBot, mxbot.JoinRoomParams{
			PreJoinHook: func(ctx mxbot.Ctx) error {
				b.logger.Info().
					Str("room_id", ctx.Event().RoomID.String()).
					Str("sender", string(ctx.Event().Sender)).
					Msg("📨 Bot invited to room, attempting to join...")
				return nil
			},
			AfterJoinHook: func(ctx mxbot.Ctx) error {
				b.logger.Info().
					Str("room_id", ctx.Event().RoomID.String()).
					Msg("✅ Bot successfully joined room")
				return nil
			},
		}),
	)

	b.bobrixBot.AddCommand(mxbot.NewCommand(
		"summarize",
		func(c mxbot.CommandCtx) error {
			evt := c.Event()

			b.logger.Info().
				Str("sender", string(evt.Sender)).
				Str("room_id", evt.RoomID.String()).
				Strs("args", c.Args()).
				Int("body_length", len(evt.Content.AsMessage().Body)).
				Msg("🔍 Summarize command received and processed")

			// mentions := evt.Content.AsMessage().Mentions
			// if mentions != nil {
			// 	b.logger.Info().
			// 		Strs("mentions", func() []string {
			// 			result := make([]string, len(mentions.UserIDs))
			// 			for i, mention := range mentions.UserIDs {
			// 				result[i] = string(mention)
			// 			}
			// 			return result
			// 		}()).
			// 		Str("bot_user_id", string(b.bobrixBot.UserID())).
			// 		Msg("🔍 Mentions found in command")
			// } else {
			// 	b.logger.Info().Msg("🔍 No mentions found in command")
			// }

			return b.handleSummarizeCommand(c.Context(), evt, c.Args())
		},
		mxbot.CommandConfig{
			Prefix: "!",
			Description: map[string]string{
				"en": "Summarize recent messages in the room",
				"ru": "Суммаризировать последние сообщения в комнате",
			},
		},
	),
		mxbot.FilterTageMeOrPrivate(b.bobrixBot),
		mxbot.FilterNotMe(b.bobrixBot.Client()), // Only filter out bot's own messages
	)

	b.bobrixBot.AddEventHandler(
		mxbot.NewLoggerHandler("summarizer"),
	)

	return nil
}

// handleSummarizeCommand processes the summarization command
func (b *SummarizerBot) handleSummarizeCommand(ctx context.Context, evt *event.Event, args []string) error {
	messageCount, err := parseCommandArgs(args)
	// if err != nil {
	// 	b.logger.Debug().Err(err).Msg("Failed to parse command arguments. Using default value")
	// 	return b.SendMessage(ctx, evt.RoomID, "Failed to parse command arguments. Using default value")
	// }

	if err != nil || messageCount > config.Summarizer.MaxMessagesPerRequest || messageCount < 1 {
		b.logger.Warn().Int("requested", messageCount).Int("max", config.Summarizer.MaxMessagesPerRequest).Msg("Invalid count, using default")
		messageCount = config.Summarizer.MaxMessagesPerRequest
	}

	// Determine if the command is called from a thread
	var threadRootID *id.EventID
	contextType := "chat"
	if b.isThreadMessage(evt) {
		rootID, ok := b.getThreadRootEventID(evt)
		if ok {
			threadRootID = &rootID
			contextType = "thread"
		}
	}

	messages, err := b.GetMessagesFromRoom(ctx, evt.RoomID, messageCount, threadRootID)
	if err != nil {
		b.logger.Error().Err(err).Str("room_id", evt.RoomID.String()).Int("count", messageCount).Msg("Failed to get messages")
		return b.SendMessage(ctx, evt.RoomID, "Failed to get messages from room", threadRootID)
	}

	if len(messages) == 0 {
		b.logger.Warn().Str("room_id", evt.RoomID.String()).Int("count", messageCount).Msg("No messages found")
		return b.SendMessage(ctx, evt.RoomID, fmt.Sprintf("No messages found to summarize in %s", contextType), threadRootID)
	}

	// Warn if thread has fewer messages than requested
	// if threadRootID != nil && len(messages) < messageCount {
	// warningMsg := fmt.Sprintf("Found %d messages in thread. If you requested more some messages may be too old.", len(messages))
	// b.SendMessage(ctx, evt.RoomID, warningMsg, threadRootID)
	// b.logger.Warn().Str("room_id", evt.RoomID.String()).Int("count", messageCount).Int("found", len(messages)).Msg("Found fewer messages in thread than requested, some messages may be too old")
	// }

	b.logger.Debug().Str("room_id", evt.RoomID.String()).Int("messages", len(messages)).Str("context", contextType).Msg("Starting summarization")

	b.SendMessage(ctx, evt.RoomID, fmt.Sprintf("Processing %d messages from %s for summarization...", len(messages), contextType), threadRootID)

	summary, err := b.snetClient.SummarizeMessages(ctx, messages)
	if err != nil {
		b.logger.Error().Err(err).Str("room_id", evt.RoomID.String()).Int("messages", len(messages)).Msg("Failed to summarize")

		// Determine error type and provide specific message
		errorMessage := b.getErrorMessage(err)
		return b.SendMessage(ctx, evt.RoomID, errorMessage, threadRootID)
	}

	b.logger.Info().Str("room_id", evt.RoomID.String()).Int("message_count", len(messages)).Int("summary_length", len(summary)).Str("context", contextType).Msg("Summarization completed successfully")

	return b.SendMessage(ctx, evt.RoomID, summary, threadRootID)
}

// parseCommandArgs parses command arguments for summarization
func parseCommandArgs(args []string) (int, error) {
	if len(args) == 0 {
		return config.Summarizer.MaxMessagesPerRequest, nil
	}

	// Try to find a number in any of the arguments
	for _, arg := range args {
		if count, err := strconv.Atoi(arg); err == nil {
			return count, nil
		}
	}

	// No number found, use default
	return config.Summarizer.MaxMessagesPerRequest, nil
}

// IsRunning returns the bot's running status
func (b *SummarizerBot) IsRunning() bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.isRunning
}

// isThreadMessage checks if a message is part of a thread
func (b *SummarizerBot) isThreadMessage(evt *event.Event) bool {
	relatesTo, ok := evt.Content.Raw["m.relates_to"].(map[string]interface{})
	if !ok {
		return false
	}

	relType, ok := relatesTo["rel_type"].(string)
	if !ok {
		return false
	}

	return relType == "m.thread"
}

// getThreadRootEventID extracts the root event ID from a thread message
func (b *SummarizerBot) getThreadRootEventID(evt *event.Event) (id.EventID, bool) {
	relatesTo, ok := evt.Content.Raw["m.relates_to"].(map[string]interface{})
	if !ok {
		return "", false
	}

	eventID, ok := relatesTo["event_id"].(string)
	if !ok {
		return "", false
	}

	return id.EventID(eventID), true
}

// isMessageInThread checks if a message belongs to a specific thread
func (b *SummarizerBot) isMessageInThread(evt *event.Event, threadRootID id.EventID) bool {
	// If this is the root message of the thread
	if evt.ID == threadRootID {
		return true
	}

	// If this message is a reply to the thread root
	if b.isThreadMessage(evt) {
		rootID, ok := b.getThreadRootEventID(evt)
		return ok && rootID == threadRootID
	}

	return false
}

// GetMessagesFromRoom retrieves messages from a room with thread support
func (b *SummarizerBot) GetMessagesFromRoom(ctx context.Context, roomID id.RoomID, count int, threadRootID *id.EventID) ([]*proto.Message, error) {
	filter := &mautrix.FilterPart{
		Types: []event.Type{event.EventMessage},
	}

	client := b.bobrixBot.Client()

	var resp *mautrix.RespMessages
	var err error

	if threadRootID != nil {
		b.logger.Debug().Str("thread_root", string(*threadRootID)).Msg("Getting all thread messages")
		resp, err = client.Messages(ctx, roomID, "", "", 'b', filter, 1000)
	} else {
		b.logger.Debug().Int("count", count).Msg("Getting main chat messages")
		resp, err = client.Messages(ctx, roomID, "", "", 'b', filter, count*2)
	}

	if err != nil || resp == nil || resp.Chunk == nil {
		return nil, fmt.Errorf("failed to get messages from room %s: %w", roomID, err)
	}
	// Collect valid messages with proper capacity and counter
	allValidMessages := make([]*proto.Message, 0, count)
	validCount := 0

	// Both cases now use backward ('b'), so resp.Chunk is always [new->old]
	// Process from newest to oldest for efficiency (stop early when count reached)
	for i := 0; i < len(resp.Chunk) && validCount < count; i++ {
		evt := resp.Chunk[i]
		if msgType, ok := evt.Content.Raw["msgtype"].(string); ok && msgType == "m.text" {
			sender := evt.Sender.String()
			body, _ := evt.Content.Raw["body"].(string)

			// Check if this message should be included based on thread context
			shouldInclude := true
			if threadRootID != nil {
				// If we're in a thread context, only include messages from this thread
				shouldInclude = b.isMessageInThread(evt, *threadRootID)
			}

			switch {
			case !shouldInclude:
				b.logger.Debug().Str("sender", sender).Int("body_length", len(body)).Msg("Skipping message")
				continue
			case sender == b.bobrixBot.FullName():
				b.logger.Debug().Str("sender", sender).Msg("⏭️ Skipping bot's own message")
				continue
			case strings.HasPrefix(strings.TrimSpace(body), "!summarize"):
				b.logger.Debug().Int("body_length", len(body)).Msg("⏭️ Skipping summarize command")
				continue
			case b.isBotMentioned(evt):
				b.logger.Debug().Int("body_length", len(body)).Msg("⏭️ Skipping message with bot mention")
				continue
			}

			// Include this message

			timestamp := evt.Timestamp
			if timestamp == 0 {
				timestamp = time.Now().Unix()
			}

			allValidMessages = append(allValidMessages, &proto.Message{
				Author:      sender,
				Content:     body,
				Timestamp:   timestamp,
				MessageType: "text",
			})
			validCount++
		}
	}

	// Reverse the slice to get chronological order (oldest to newest)
	for i, j := 0, len(allValidMessages)-1; i < j; i, j = i+1, j-1 {
		allValidMessages[i], allValidMessages[j] = allValidMessages[j], allValidMessages[i]
	}

	b.logger.Debug().Int("valid_messages", len(allValidMessages)).Int("requested", count).Bool("is_thread", threadRootID != nil).Msg("📊 Filtering done")

	return allValidMessages, nil
}

// SendMessage sends a message to a room via bobrix, optionally in a thread
func (b *SummarizerBot) SendMessage(ctx context.Context, roomID id.RoomID, text string, threadRootID *id.EventID) error {
	msg := messages.NewText(text)

	// If threadRootID is provided, send in thread
	if threadRootID != nil {
		relatesTo := &event.RelatesTo{}
		relatesTo.SetThread(*threadRootID, "")
		msg.SetRelatesTo(relatesTo)
	}

	b.logger.Debug().Str("room_id", roomID.String()).Str("preview", truncateString(text, 30)).Bool("in_thread", threadRootID != nil).Msg("📤 Sending message")

	err := b.bobrixBot.SendMessage(ctx, roomID, msg)
	if err != nil {
		b.logger.Error().Err(err).Str("room_id", roomID.String()).Msg("Failed to send message")
	}
	return err
}

// truncateString truncates a string to the specified length
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// isBotMentioned checks if the bot is mentioned in the message
func (b *SummarizerBot) isBotMentioned(evt *event.Event) bool {
	mentions := evt.Content.AsMessage().Mentions
	if mentions == nil {
		// No mentions found
		return false
	}

	// Check if bot is mentioned

	for _, mention := range mentions.UserIDs {
		if mention == b.bobrixBot.UserID() {
			return true
		}
	}

	// Bot not mentioned
	return false
}

// getErrorMessage analyzes the error and returns a user-friendly message
func (b *SummarizerBot) getErrorMessage(err error) string {
	errorStr := err.Error()

	// Check for specific error types
	if strings.Contains(errorStr, "channel open timeout") {
		return "Network is currently overloaded. Please try again in a few minutes."
	}

	if strings.Contains(errorStr, "insufficient funds") {
		return "Insufficient funds for transaction. Please contact administrator."
	}

	if strings.Contains(errorStr, "execution reverted") {
		return "Transaction failed. The network may be overloaded. Please try again later."
	}

	if strings.Contains(errorStr, "gas price too low") {
		return "Network is congested. Please try again in a few minutes."
	}

	if strings.Contains(errorStr, "timeout") {
		return "Request timed out. The network may be overloaded. Please try again."
	}

	// Default error message
	return "Failed to summarize messages. Please try again later."
}
