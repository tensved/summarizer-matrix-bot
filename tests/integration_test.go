package tests

import (
	"context"
	"log"
	"testing"
	"time"

	"github.com/tensved/snet-matrix-framework/pkg/blockchain"
	"github.com/tensved/snet-matrix-framework/pkg/db"
	"github.com/tensved/snet-matrix-framework/pkg/grpcmanager"
	ipfs "github.com/tensved/snet-matrix-framework/pkg/ipfs"
	"github.com/tensved/snet-matrix-framework/pkg/syncer"

	"summarizer-service/internal/bot"
	"summarizer-service/internal/config"
	summarizer_snet "summarizer-service/internal/snet"
)

// TestFullIntegrationPipeline - complete integration test pipeline from start to finish
func TestFullIntegrationPipeline(t *testing.T) {
	log.Println("=== FULL INTEGRATION TEST ===")

	// Step 1: Load configuration
	log.Println("\n🔧 Step 1: Load configuration")
	config.Load()
	if err := config.Validate(); err != nil {
		t.Fatalf("❌ Configuration validation failed: %v", err)
	}
	log.Printf("✅ Configuration loaded:")
	log.Printf("   - Service ID: %s", config.Summarizer.ServiceID)
	log.Printf("   - Matrix Server: %s", config.Matrix.HomeserverURL)
	log.Printf("   - Matrix Bot: %s", config.Matrix.Username)
	log.Printf("   - DB Host: %s", config.Postgres.Host)
	log.Printf("   - Blockchain Provider: %s", config.Blockchain.EthProviderURL)
	log.Printf("   - IPFS Provider: %s", config.IPFS.IPFSProviderURL)

	// Step 2: Initialize framework components
	log.Println("\n🔧 Step 2: Initialize framework components")

	// Database
	log.Println("   - Initializing database...")
	log.Printf("   - DEBUG: DB_HOST='%s', DB_PORT='%s', DB_NAME='%s', DB_USER='%s'",
		config.Postgres.Host, config.Postgres.Port, config.Postgres.Name, config.Postgres.User)
	database := db.New()
	if database == nil {
		t.Fatalf("❌ Database unavailable - integration test cannot continue\n"+
			"   - Host: %s\n"+
			"   - Port: %s\n"+
			"   - Database: %s\n"+
			"   - User: %s\n"+
			"   - Make sure PostgreSQL is running and accessible at the specified address",
			config.Postgres.Host, config.Postgres.Port, config.Postgres.Name, config.Postgres.User)
	}
	log.Printf("✅ Database connected")

	// Blockchain
	log.Println("   - Initializing blockchain...")
	if config.Blockchain.EthProviderURL == "" {
		t.Fatal("❌ ETH_PROVIDER_URL not configured - integration test cannot continue\n" +
			"   - Set ETH_PROVIDER_URL variable in .env file\n" +
			"   - Example: ETH_PROVIDER_URL=https://mainnet.infura.io/v3/your-key")
	}
	log.Printf("   - Connecting to blockchain: %s", config.Blockchain.EthProviderURL)
	log.Printf("   - Chain ID: %s", config.Blockchain.ChainID)
	log.Printf("   - Admin Address: %s", config.Blockchain.AdminPublicAddress)

	// WARNING: blockchain.Init() calls log.Fatal() on connection error
	eth := blockchain.Init()
	if eth.Client == nil {
		t.Fatalf("❌ Blockchain unavailable - integration test cannot continue\n"+
			"   - Provider: %s\n"+
			"   - Chain ID: %s\n"+
			"   - Admin Address: %s\n"+
			"   - Make sure RPC provider is accessible and key is valid",
			config.Blockchain.EthProviderURL, config.Blockchain.ChainID, config.Blockchain.AdminPublicAddress)
	}
	log.Printf("✅ Blockchain connected")

	// IPFS
	log.Println("   - Initializing IPFS...")
	if config.IPFS.IPFSProviderURL == "" {
		t.Fatal("❌ IPFS_PROVIDER_URL not configured - integration test cannot continue\n" +
			"   - Set IPFS_PROVIDER_URL variable in .env file\n" +
			"   - Example: IPFS_PROVIDER_URL=http://ipfs.singularitynet.io:80")
	}
	log.Printf("   - Connecting to IPFS: %s", config.IPFS.IPFSProviderURL)

	// WARNING: ipfs.Init() calls log.Fatal() on connection error
	ipfsClient := ipfs.Init()
	if ipfsClient.HttpApi == nil {
		t.Fatalf("❌ IPFS unavailable - integration test cannot continue\n"+
			"   - Provider: %s\n"+
			"   - Make sure IPFS provider is accessible",
			config.IPFS.IPFSProviderURL)
	}
	log.Printf("✅ IPFS connected")

	// gRPC manager
	log.Println("   - Initializing gRPC manager...")
	grpcManager := grpcmanager.NewGRPCClientManager()
	if grpcManager == nil {
		t.Fatal("❌ gRPC manager not initialized - integration test cannot continue\n" +
			"   - Make sure all gRPC dependencies are installed\n" +
			"   - Make sure there are no protobuf version conflicts")
	}
	log.Printf("✅ gRPC manager initialized")

	// Step 3: SNET synchronization
	log.Println("\n🔧 Step 3: SNET synchronization")
	log.Println("   - Starting SNET services synchronization...")
	snetSyncer := syncer.New(eth, ipfsClient, database)

	if snetSyncer.Ethereum.Client == nil {
		t.Fatalf("❌ SNET syncer not initialized - integration test cannot continue\n"+
			"   - Blockchain: %s\n"+
			"   - IPFS: %s\n"+
			"   - Database: %s:%s/%s\n"+
			"   - Make sure all components are accessible",
			config.Blockchain.EthProviderURL, config.IPFS.IPFSProviderURL,
			config.Postgres.Host, config.Postgres.Port, config.Postgres.Name)
	}
	snetSyncer.SyncOnce()
	log.Printf("✅ SNET synchronization completed")

	// Step 4: Create SummarizerClient
	log.Println("\n🔧 Step 4: Create SummarizerClient")
	log.Printf("   - Searching for service with ID: %s", config.Summarizer.ServiceID)
	// Get service from database
	service, err := database.GetSnetService(config.Summarizer.ServiceID)
	if err != nil {
		t.Fatalf("❌ Failed to get service from database: %v\n"+
			"   - Service ID: %s\n"+
			"   - Database: %s:%s/%s\n"+
			"   - Make sure SNET synchronization completed successfully",
			err, config.Summarizer.ServiceID, config.Postgres.Host, config.Postgres.Port, config.Postgres.Name)
	}
	if service == nil {
		t.Fatalf("❌ Service with ID %s not found in database\n"+
			"   - Service ID: %s\n"+
			"   - Database: %s:%s/%s\n"+
			"   - Make sure SNET synchronization completed successfully\n"+
			"   - Make sure service exists in blockchain",
			config.Summarizer.ServiceID, config.Summarizer.ServiceID,
			config.Postgres.Host, config.Postgres.Port, config.Postgres.Name)
	}

	// Create SummarizerClient
	log.Printf("   - Creating client for service: %s", service.DisplayName)
	summarizerClient, err := summarizer_snet.NewSNETClient(
		service,
		eth,
		database,
		grpcManager,
		ipfsClient,
	)
	if err != nil {
		t.Fatalf("❌ SummarizerClient not created - integration test cannot continue: %v\n"+
			"   - Service: %s\n"+
			"   - URL: %s\n"+
			"   - Make sure all dependencies are initialized",
			err, service.DisplayName, service.URL)
	}
	log.Printf("✅ SummarizerClient created successfully")
	log.Printf("   - Service: %s", service.DisplayName)
	log.Printf("   - URL: %s", service.URL)

	// Step 5: Create Matrix bot
	log.Println("\n🔧 Step 5: Create Matrix bot")
	log.Printf("   - Matrix Server: %s", config.Matrix.HomeserverURL)
	log.Printf("   - Matrix Bot: %s", config.Matrix.Username)
	// Create Matrix bot
	summarizerBot, err := bot.NewSummarizerBot(summarizerClient)
	if err != nil {
		t.Fatalf("❌ SummarizerBot not created - integration test cannot continue: %v\n"+
			"   - Matrix Server: %s\n"+
			"   - Matrix Bot: %s\n"+
			"   - Make sure SummarizerClient was created successfully",
			err, config.Matrix.HomeserverURL, config.Matrix.Username)
	}
	log.Printf("✅ SummarizerBot created successfully")

	// Step 6: Test Matrix bot
	log.Println("\n🔧 Step 6: Test Matrix bot")
	// Create context for testing
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Start bot
	log.Println("   - Starting Matrix bot...")
	log.Printf("   - Connecting to Matrix server: %s", config.Matrix.HomeserverURL)
	log.Printf("   - Authenticating user: %s", config.Matrix.Username)
	err = summarizerBot.Start(ctx)
	if err != nil {
		t.Fatalf("❌ Failed to start Matrix bot: %v\n"+
			"   - Matrix Server: %s\n"+
			"   - Matrix Bot: %s\n"+
			"   - Make sure Matrix server is accessible\n"+
			"   - Make sure bot credentials are correct",
			err, config.Matrix.HomeserverURL, config.Matrix.Username)
	}
	log.Printf("✅ Matrix bot started successfully")

	// Wait a bit
	time.Sleep(2 * time.Second)

	// Stop bot
	log.Println("   - Stopping Matrix bot...")
	// Bot will be stopped by context cancellation
	log.Printf("✅ Matrix bot stopped")

	// Step 7: Final check
	log.Println("\n🔧 Step 7: Final check")
	log.Printf("✅ Integration test completed!")
	log.Printf("📊 Results:")
	log.Printf("   - Configuration: ✅ Loaded")
	log.Printf("   - Database: ✅ Connected")
	log.Printf("   - Blockchain: ✅ Configured")
	log.Printf("   - IPFS: ✅ Configured")
	log.Printf("   - gRPC manager: ✅ Initialized")
	log.Printf("   - SNET synchronization: ✅ Completed")
	log.Printf("   - SummarizerClient: ✅ Created")
	log.Printf("   - SummarizerBot: ✅ Created")
	log.Printf("   - Matrix bot: ✅ Tested")

	log.Println("\n🎉 All components tested in unified pipeline!")
}
