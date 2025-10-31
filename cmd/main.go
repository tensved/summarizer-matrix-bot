package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/tensved/snet-matrix-framework/pkg/blockchain"
	"github.com/tensved/snet-matrix-framework/pkg/db"
	"github.com/tensved/snet-matrix-framework/pkg/grpcmanager"
	ipfs "github.com/tensved/snet-matrix-framework/pkg/ipfs"
	"github.com/tensved/snet-matrix-framework/pkg/syncer"

	"summarizer-service/internal/bot"
	"summarizer-service/internal/config"
	summarizer_snet "summarizer-service/internal/snet"
)

func main() {
	config.Load()
	if err := config.Validate(); err != nil {
		log.Fatalf("Configuration validation failed: %v", err)
	}

	database := db.New()
	eth := blockchain.Init()
	ipfsClient := ipfs.Init()
	grpcManager := grpcmanager.NewGRPCClientManager()
	snetSyncer := syncer.New(eth, ipfsClient, database)

	snetSyncer.SyncOnce()

	service, err := database.GetSnetService(config.Summarizer.ServiceID)
	if err != nil {
		log.Fatalf("Failed to get summarization service from database: %v", err)
	}
	if service == nil {
		log.Fatalf("Summarization service not found in database")
	}
	log.Printf("Found summarization service: %s at %s", service.DisplayName, service.URL)

	snetClient, err := summarizer_snet.NewSNETClient(
		service,
		eth,
		database,
		grpcManager,
		ipfsClient,
	)
	if err != nil {
		log.Fatalf("Failed to create SNET client: %v", err)
	}

	summarizerBot, err := bot.NewSummarizerBot(snetClient)
	if err != nil {
		log.Fatalf("Failed to create summarizer bot: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	if err := summarizerBot.Start(ctx); err != nil {
		log.Fatalf("Failed to start summarizer bot: %v", err)
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan
	log.Println("Received shutdown signal, stopping service...")

	cancel()
}
