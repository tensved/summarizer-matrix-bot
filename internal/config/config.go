package config

import (
	"log"

	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
	"github.com/tensved/snet-matrix-framework/pkg/config"
)

// SummarizerConfig holds the configuration values for the summarizer service.
type SummarizerConfig struct {
	ServiceID             string `env:"SUMMARIZER_SERVICE_ID"`    // The service ID for the summarizer.
	OrgID                 string `env:"SUMMARIZER_ORG_ID"`        // The organization ID for the summarizer.
	GroupID               string `env:"SUMMARIZER_GROUP_ID"`      // The group ID for the summarizer.
	MaxMessagesPerRequest int    `env:"MAX_MESSAGES_PER_REQUEST"` // Maximum number of messages per request.
	MaxRequestsPerHour    int    `env:"MAX_REQUESTS_PER_HOUR"`    // Maximum number of requests per hour.
	CommandPrefix         string `env:"COMMAND_PREFIX"`           // The command prefix for the bot.
	ResponseTimeout       int    `env:"RESPONSE_TIMEOUT"`         // Response timeout in seconds.
}

// Global configuration variables
var (
	Summarizer SummarizerConfig

	App        config.AppConfig
	Matrix     config.MatrixConfig
	Blockchain config.BlockchainConfig
	Postgres   config.PostgresConfig
	IPFS       config.IPFSConfig
)

// Load loads configuration from environment variables and initializes global variables
func Load() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found: %v", err)
	}

	Summarizer.MaxMessagesPerRequest = 100
	Summarizer.MaxRequestsPerHour = 100
	Summarizer.CommandPrefix = "!summarize"
	Summarizer.ResponseTimeout = 300

	if err := env.Parse(&Summarizer); err != nil {
		log.Fatalf("Failed to parse summarizer config: %v", err)
	}

	config.Init()

	App = config.App
	Matrix = config.Matrix
	Blockchain = config.Blockchain
	Postgres = config.Postgres
	IPFS = config.IPFS
}

// Validate checks configuration correctness
func Validate() error {
	if Summarizer.ServiceID == "" {
		log.Fatal("SUMMARIZER_SERVICE_ID is required")
	}
	if Summarizer.OrgID == "" {
		log.Fatal("SUMMARIZER_ORG_ID is required")
	}
	if Summarizer.GroupID == "" {
		log.Fatal("SUMMARIZER_GROUP_ID is required")
	}
	if Summarizer.MaxMessagesPerRequest <= 0 {
		log.Fatal("MAX_MESSAGES_PER_REQUEST must be positive")
	}
	if Summarizer.MaxRequestsPerHour <= 0 {
		log.Fatal("MAX_REQUESTS_PER_HOUR must be positive")
	}

	if Matrix.HomeserverURL == "" {
		log.Fatal("MATRIX_HOMESERVER_URL is required")
	}
	if Matrix.Username == "" {
		log.Fatal("MATRIX_BOT_USERNAME is required")
	}
	if Matrix.Password == "" {
		log.Fatal("MATRIX_BOT_PASSWORD is required")
	}
	if Matrix.Servername == "" {
		log.Fatal("MATRIX_SERVERNAME is required")
	}

	if Postgres.Host == "" {
		log.Fatal("DB_HOST is required")
	}
	if Postgres.Port == "" {
		log.Fatal("DB_PORT is required")
	}
	if Postgres.Name == "" {
		log.Fatal("DB_NAME is required")
	}
	if Postgres.User == "" {
		log.Fatal("DB_USER is required")
	}
	if Postgres.Password == "" {
		log.Fatal("DB_PASSWORD is required")
	}

	if Blockchain.AdminPrivateKey == "" {
		log.Fatal("ADMIN_PRIVATE_KEY is required")
	}
	if Blockchain.AdminPublicAddress == "" {
		log.Fatal("ADMIN_PUBLIC_ADDRESS is required")
	}
	if Blockchain.EthProviderURL == "" {
		log.Fatal("ETH_PROVIDER_URL is required")
	}
	if Blockchain.ChainID == "" {
		log.Fatal("CHAIN_ID is required")
	}

	if IPFS.IPFSProviderURL == "" {
		log.Fatal("IPFS_PROVIDER_URL is required")
	}

	if App.Port == "" {
		log.Fatal("APP_PORT is required")
	}
	if App.Domain == "" {
		log.Fatal("DOMAIN is required")
	}

	return nil
}
