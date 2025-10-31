package snet

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/rs/zerolog"
	"google.golang.org/protobuf/types/dynamicpb"

	"github.com/tensved/snet-matrix-framework/pkg/blockchain"
	"github.com/tensved/snet-matrix-framework/pkg/db"
	"github.com/tensved/snet-matrix-framework/pkg/grpcmanager"
	ipfs "github.com/tensved/snet-matrix-framework/pkg/ipfs"
	"github.com/tensved/snet-matrix-framework/pkg/snet"

	"summarizer-service/internal/config"
	"summarizer-service/internal/proto"
)

// SNETClient handles interaction with SNET chat service (neural network)
type SNETClient struct {
	service        *db.SnetService
	paymentManager *snet.PaymentManager

	logger *zerolog.Logger
}

// NewSNETClient creates a new client for interacting with SNET chat service
func NewSNETClient(
	service *db.SnetService,
	blockchain blockchain.Ethereum,
	database db.Service,
	grpcManager *grpcmanager.GRPCClientManager,
	ipfsClient ipfs.IPFSClient,
) (*SNETClient, error) {
	logger := zerolog.New(os.Stdout).With().Timestamp().Logger()

	protoFiles, err := getProtoFilesForService(service, ipfsClient, &logger)
	if err != nil {
		return nil, fmt.Errorf("failed to get proto files: %w", err)
	}

	privateKey, err := crypto.HexToECDSA(strings.TrimPrefix(config.Blockchain.AdminPrivateKey, "0x"))
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}

	paymentManager := snet.NewPaymentManager(
		blockchain,
		database,
		grpcManager,
		privateKey,
		protoFiles,
	)

	return &SNETClient{
		service:        service,
		paymentManager: paymentManager,
		logger:         &logger,
	}, nil
}

// SummarizeMessages performs message summarization via SNET
func (c *SNETClient) SummarizeMessages(ctx context.Context, messages []*proto.Message) (string, error) {
	request := &proto.SummarizeRequest{
		Messages: messages,
	}

	response, err := c.paymentManager.ExecuteProtobufCall(ctx, c.service, "Summarize", request)
	if err != nil {
		return "", fmt.Errorf("failed to call summarization service: %w", err)
	}

	c.logger.Debug().
		Str("response_type", fmt.Sprintf("%T", response)).
		Msg("received response type")

	if dynamicMsg, ok := response.(*dynamicpb.Message); ok {
		summary := dynamicMsg.Get(dynamicMsg.Descriptor().Fields().ByName("summary")).String()
		messageCount := dynamicMsg.Get(dynamicMsg.Descriptor().Fields().ByName("message_count")).Int()
		status := dynamicMsg.Get(dynamicMsg.Descriptor().Fields().ByName("status")).String()

		c.logger.Debug().
			Int("summary_length", len(summary)).
			Int64("message_count", messageCount).
			Str("status", status).
			Msg("Successfully extracted summary from gRPC service response")
		return summary, nil
	}

	if summarizeResponse, ok := response.(*proto.SummarizeResponse); ok {
		c.logger.Debug().
			Int("summary_length", len(summarizeResponse.Summary)).
			Int32("message_count", summarizeResponse.MessageCount).
			Str("status", summarizeResponse.Status).
			Msg("Successfully extracted summary from gRPC service response")
		return summarizeResponse.Summary, nil
	}

	return "", fmt.Errorf("unexpected response type from summarization service: %T", response)
}

// getProtoFilesForService retrieves proto files for the service
func getProtoFilesForService(service *db.SnetService, ipfsClient ipfs.IPFSClient, logger *zerolog.Logger) (map[string]string, error) {
	var protoHashes []string
	if service.ServiceApiSource != "" {
		protoHashes = append(protoHashes, service.ServiceApiSource)
	}
	if service.ModelIpfsHash != "" {
		protoHashes = append(protoHashes, service.ModelIpfsHash)
	}

	if len(protoHashes) == 0 {
		return nil, fmt.Errorf("both ModelIpfsHash and ServiceApiSource are empty for service %s", service.SnetID)
	}

	var content []byte
	var protoErr error
	for _, protoHash := range protoHashes {
		logger.Debug().Str("hash", protoHash).Msg("Trying to get proto files from IPFS")
		content, protoErr = ipfsClient.GetIpfsFile(protoHash)
		if protoErr == nil {
			logger.Debug().Str("hash", protoHash).Msg("Successfully got proto files from IPFS")
			break
		}
		logger.Warn().Str("hash", protoHash).Err(protoErr).Msg("Failed to get proto files from IPFS")
	}

	if protoErr != nil {
		return nil, fmt.Errorf("failed to get proto files from IPFS: %w", protoErr)
	}

	protoFiles, err := ipfs.ReadFilesCompressed(string(content))
	if err != nil {
		return nil, fmt.Errorf("failed to read compressed proto files: %w", err)
	}

	protoFilesMap := make(map[string]string)
	for fileName, fileContent := range protoFiles {
		protoFilesMap[fileName] = string(fileContent)
	}
	return protoFilesMap, nil
}

// GetServiceInfo returns service information
func (c *SNETClient) GetServiceInfo() *db.SnetService {
	return c.service
}

// IsInitialized checks if the client is initialized
func (c *SNETClient) IsInitialized() bool {
	return c.paymentManager != nil
}
