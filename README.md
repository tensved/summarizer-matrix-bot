# Summarizer Service

Specialized Matrix bot for message summarization through SNET ecosystem with automatic blockchain payments.

## Description

Summarizer Service is a standalone bot that uses the `snet-matrix-framework` for blockchain and SNET service integration. The bot is designed exclusively for message summarization in Matrix chats using decentralized AI services.

### Key Features

- **Decentralized summarization**: Uses AI services from SNET ecosystem
- **Automatic payments**: Payments are processed through blockchain automatically
- **Smart authentication**: Automatic Matrix bot registration/login
- **Configurable limits**: Restrictions on message count and requests
- **Graceful shutdown**: Proper termination on system signals

## Functionality

- **Message summarization**: Handles `!summarize N` commands to summarize the last N messages
- **SNET integration**: Uses blockchain to find and pay for summarization AI services
- **Matrix integration**: Works as a Matrix bot in chats with full protocol support
- **Payment channels**: Automatic creation and management of payment channels
- **gRPC communication**: Direct interaction with AI services via gRPC

## Architecture

### General Overview

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   Matrix        │───▶│ Summarizer       │───▶│ SNET Framework  │
│   Server        │    │ Bot              │    │ (Blockchain +   │
└─────────────────┘    └──────────────────┘    │ Payment + gRPC) │
                                               └─────────────────┘
                                                        │
                                                        ▼
                                               ┌─────────────────┐
                                               │ AI Service      │
                                               │ (Summarizer)    │
                                               └─────────────────┘
```

### Detailed Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                        Summarizer Service                       │
├─────────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌──────────────┐  ┌─────────────────────────┐ │
│  │    main.go  │  │ SummarizerBot│  │    CommandHandler       │ │
│  │             │  │              │  │                         │ │
│  │ • config    │  │ • Matrix     │  │ • HandleMessage()       │ │
│  │ • framework │  │   Client     │  │ • parseCommand()        │ │
│  │   init      │  │ • Auth       │  │ • GetMessagesFromRoom() │ │
│  └─────────────┘  │ • Sync       │  └─────────────────────────┘ │
│         │         └──────────────┘              │                │
│         │                │                      │                │
│         ▼                ▼                      ▼                │
│  ┌─────────────┐  ┌──────────────┐  ┌─────────────────────────┐ │
│  │ Summarizer  │  │   Matrix     │  │      SNET Framework     │ │
│  │   Client    │  │   Protocol   │  │                         │ │
│  │             │  │              │  │ • Database (PostgreSQL) │ │
│  │ • Initialize│  │ • Login/Reg  │  │ • Blockchain (Ethereum) │ │
│  │ • Summarize │  │ • Messages   │  │ • IPFS Client           │ │
│  │ • Payment   │  │ • Events     │  │ • gRPC Manager          │ │
│  └─────────────┘  └──────────────┘  │ • Payment Manager       │ │
│         │                           │ • SNET Syncer           │ │
│         ▼                           └─────────────────────────┘ │
│  ┌─────────────┐                              │                │
│  │   SNET      │                              ▼                │
│  │  Service    │                    ┌─────────────────────────┐ │
│  │             │                    │    AI Service           │ │
│  │ • gRPC      │                    │   (Summarizer)          │ │
│  │ • Payment   │                    │                         │ │
│  │ • Proto     │                    │ • Neural Network        │ │
│  └─────────────┘                    │ • Text Processing       │ │
└─────────────────────────────────────┴─────────────────────────┘
```

### Execution Flow

1. **Service Initialization**:
   - Load configuration from environment variables
   - Initialize framework components (DB, Blockchain, IPFS, gRPC)
   - Synchronize SNET services
   - Create SummarizerClient and SummarizerBot

2. **Bot Startup**:
   - Initialize Matrix client
   - Smart authentication (check/register/login)
   - Initialize SNET client
   - Start message processing

3. **Command Processing**:
   - Receive message from user
   - Parse command `!summarize N`
   - Get message history from Matrix
   - Call SNET service for summarization
   - Send result to user

## Installation

### Requirements

- Docker and Docker Compose
- Go 1.21+ (for development)
- Access to Matrix server
- Configured SNET summarization service

### Quick Start

1. **Clone the repository**:
   ```bash
   git clone https://github.com/tensved/snet-matrix-framework.git
   cd snet-matrix-framework/summarizer-service
   ```

2. **Configure environment variables**:
   ```bash
   cp example.env .env
   # Edit .env file with your settings
   ```

3. **Start the service**:
   ```bash
   docker-compose up -d --build
   ```

## Configuration

### Environment Variables

#### Summarizer Settings
- `SUMMARIZER_SERVICE_ID` - Summarization service ID in SNET (required)
- `SUMMARIZER_ORG_ID` - Organization ID in SNET (required)
- `SUMMARIZER_GROUP_ID` - Group ID in SNET (required)
- `MAX_MESSAGES_PER_REQUEST` - Maximum messages per request (default: 50)
- `MAX_REQUESTS_PER_HOUR` - Maximum requests per hour (default: 100)
- `COMMAND_PREFIX` - Command prefix (default: !summarize)
- `RESPONSE_TIMEOUT` - Response timeout in seconds (default: 30)

#### Matrix Settings
- `MATRIX_HOMESERVER_URL` - Matrix server URL (required)
- `MATRIX_USERNAME` - Bot username (required)
- `MATRIX_PASSWORD` - Bot password (required)
- `MATRIX_SERVERNAME` - Server name for Matrix ID

#### Blockchain Settings
- `ETH_PROVIDER_URL` - Ethereum RPC provider URL (required)
- `CHAIN_ID` - Blockchain network ID (required)
- `ADMIN_PRIVATE_KEY` - Private key for transactions (required)
- `REGISTRY_ADDRESS` - SNET Registry contract address
- `MPE_ADDRESS` - Multi-Party Escrow contract address

#### Database Settings
- `POSTGRES_HOST` - PostgreSQL host (default: localhost)
- `POSTGRES_PORT` - PostgreSQL port (default: 5432)
- `POSTGRES_USER` - PostgreSQL user (required)
- `POSTGRES_PASSWORD` - PostgreSQL password (required)
- `POSTGRES_DB` - Database name (required)

#### IPFS Settings
- `IPFS_URL` - IPFS node URL (required)

#### Application Settings
- `APP_PORT` - Health check port (default: 8080)
- `LOG_LEVEL` - Logging level (default: info)

### Configuration Example

```bash
# Summarizer settings
SUMMARIZER_SERVICE_ID=0x1234567890abcdef
SUMMARIZER_ORG_ID=0xabcdef1234567890
SUMMARIZER_GROUP_ID=0x9876543210fedcba
MAX_MESSAGES_PER_REQUEST=50
COMMAND_PREFIX=!summarize

# Matrix settings
MATRIX_HOMESERVER_URL=https://matrix.example.com
MATRIX_USERNAME=summarizer_bot
MATRIX_PASSWORD=secure_password
MATRIX_SERVERNAME=example.com

# Blockchain settings
ETH_PROVIDER_URL=https://mainnet.infura.io/v3/YOUR_PROJECT_ID
CHAIN_ID=1
ADMIN_PRIVATE_KEY=0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef

# Database settings
POSTGRES_HOST=localhost
POSTGRES_USER=summarizer
POSTGRES_PASSWORD=secure_db_password
POSTGRES_DB=summarizer_db

# IPFS settings
IPFS_URL=https://ipfs.example.com:5001
```

## Usage

### Bot Commands

- `!summarize` - Summarize last 10 messages (default)
- `!summarize 20` - Summarize last 20 messages
- `!summarize 5` - Summarize last 5 messages

### Detailed Workflow

1. **User sends command**:
   ```
   @summarizer_bot !summarize 15
   ```

2. **Bot processes command**:
   - Parse message count (15)
   - Check limits (doesn't exceed MAX_MESSAGES_PER_REQUEST)
   - Get last 15 messages from room

3. **Bot sends notification**:
   ```
   Processing 15 messages for summarization...
   ```

4. **Summarization is performed**:
   - Create payment channel with AI service (if doesn't exist)
   - Send gRPC request to neural network
   - Process payment through blockchain
   - Get summarization result

5. **Bot sends result**:
   ```
   **Summary of 15 messages:**

   The conversation covered the following topics:
   - Project status update and current progress
   - Discussion about new features and requirements
   - Planning for next week's tasks and priorities
   - Questions about implementation details and architecture
   - Team coordination and resource allocation
   ```

### Usage Examples

#### Basic Usage
```
User: !summarize
Bot: Processing 10 messages for summarization...
Bot: **Summary of 10 messages:**
[Summarization result]
```

#### With Message Count
```
User: !summarize 25
Bot: Processing 25 messages for summarization...
Bot: **Summary of 25 messages:**
[Summarization result]
```

#### Errors and Limitations
```
User: !summarize 100
Bot: ❌ Error: Too many messages requested. Maximum: 50

User: !summarize abc
Bot: ❌ Error: Invalid command: strconv.Atoi: parsing "abc": invalid syntax
```

### Limits and Restrictions

- **Maximum messages per request**: Configured via `MAX_MESSAGES_PER_REQUEST`
- **Maximum requests per hour**: Configured via `MAX_REQUESTS_PER_HOUR`
- **Response timeout**: Configured via `RESPONSE_TIMEOUT`
- **Command prefix**: Configured via `COMMAND_PREFIX`

## Development

### Project Structure

```
summarizer-service/
├── cmd/
│   └── main.go                    # Application entry point
├── internal/
│   ├── bot/
│   │   ├── summarizer_bot.go      # Main Matrix bot
│   │   └── command_handler.go     # Summarization command handler
│   ├── config/
│   │   └── config.go             # Configuration and global variables
│   └── snet/
│       └── summarizer_client.go  # Client for SNET interaction
├── go.mod                         # Go modules and dependencies
├── go.sum                         # Dependency hashes
├── Dockerfile                     # Docker image
├── docker-compose.yml             # Docker Compose configuration
├── example.env                    # Environment variables example
└── README.md                      # Documentation
```

### Component Details

#### `cmd/main.go`
- **Purpose**: Application entry point
- **Functions**:
  - Load and validate configuration
  - Initialize framework components
  - Synchronize SNET services
  - Create and start SummarizerBot
  - Handle signals for graceful shutdown

#### `internal/bot/summarizer_bot.go`
- **Purpose**: Main Matrix bot
- **Functions**:
  - Initialize Matrix client
  - Smart authentication (check/register/login)
  - Handle incoming messages
  - Manage bot lifecycle

#### `internal/bot/command_handler.go`
- **Purpose**: Summarization command handler
- **Functions**:
  - Parse commands `!summarize N`
  - Get message history from Matrix
  - Call SNET service for summarization
  - Send results to user

#### `internal/config/config.go`
- **Purpose**: Configuration management
- **Functions**:
  - Load environment variables
  - Validate required parameters
  - Provide global configuration variables

#### `internal/snet/summarizer_client.go`
- **Purpose**: Client for SNET interaction
- **Functions**:
  - Initialize SNET client
  - Get service proto files
  - Execute summarization via SNET
  - Manage payment channels

### Local Development

1. **Clone the repository**:
   ```bash
   git clone https://github.com/tensved/snet-matrix-framework.git
   cd snet-matrix-framework/summarizer-service
   ```

2. **Install dependencies**:
   ```bash
   go mod tidy
   ```

3. **Configure environment variables**:
   ```bash
   cp example.env .env
   # Edit .env file
   ```

4. **Run locally**:
   ```bash
   go run cmd/main.go
   ```

### Build

```bash
# Build for current platform
go build -o summarizer-service cmd/main.go

# Build for Linux (for Docker)
GOOS=linux GOARCH=amd64 go build -o summarizer-service cmd/main.go

# Build with optimizations
go build -ldflags="-s -w" -o summarizer-service cmd/main.go
```

### Testing

```bash
# Run tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests with verbose output
go test -v ./...
```

### Debugging

```bash
# Run with race detector
go run -race cmd/main.go

# Profiling
go run cmd/main.go -cpuprofile=cpu.prof
go tool pprof cpu.prof
```

## Monitoring

### Logs

Logs are saved in `./logs/` folder when running via Docker Compose.

#### Log Levels
- `DEBUG` - Detailed debug information
- `INFO` - General service operation information
- `WARN` - Warnings about potential issues
- `ERROR` - Non-critical errors
- `FATAL` - Critical errors leading to shutdown

#### Log Examples
```
2024-01-15 10:30:15 INFO Starting Summarizer Service...
2024-01-15 10:30:16 INFO Configuration loaded successfully
2024-01-15 10:30:17 INFO Database initialized
2024-01-15 10:30:18 INFO Blockchain initialized
2024-01-15 10:30:19 INFO SNET syncer initialized
2024-01-15 10:30:20 INFO Found summarization service: AI Summarizer at https://ai.example.com
2024-01-15 10:30:21 INFO Summarizer Bot started successfully!
2024-01-15 10:35:22 INFO Received summarization command: !summarize 10 from @user:example.com in room !room:example.com
2024-01-15 10:35:23 INFO Processing 10 messages for summarization...
2024-01-15 10:35:25 INFO Summarizing 10 messages
2024-01-15 10:35:30 INFO Summarizer Client initialized successfully
```

### Health Check

Service provides health check endpoint on the port specified in `APP_PORT`.

```bash
# Check service status
curl http://localhost:8080/health

# Response when running normally
{
  "status": "healthy",
  "timestamp": "2024-01-15T10:30:15Z",
  "version": "1.0.0"
}
```

### Metrics

Service collects the following metrics:
- Number of processed commands
- Summarization execution time
- Number of errors
- Resource usage

## Security

### Security Recommendations

1. **Matrix Authentication**:
   - Use strong passwords for Matrix bot
   - Regularly update credentials
   - Restrict bot permissions in rooms

2. **Blockchain Security**:
   - Store private keys in a secure location
   - Use hardware wallet for production
   - Regularly check wallet balance

3. **Database**:
   - Restrict database access
   - Use SSL connections
   - Regularly backup database

4. **Network Security**:
   - Use VPN for accessing private services
   - Restrict incoming connections
   - Monitor network traffic

5. **Updates**:
   - Regularly update dependencies
   - Follow security advisories
   - Use automatic updates

## Troubleshooting

### Common Issues

#### 1. Matrix Connection Error
**Symptoms**: `Failed to initialize Matrix client`

**Solutions**:
- Check `MATRIX_HOMESERVER_URL`
- Verify bot credentials are correct
- Check Matrix server availability
- Make sure bot has registration permissions

#### 2. Blockchain Connection Error
**Symptoms**: `Failed to initialize blockchain`

**Solutions**:
- Check `ETH_PROVIDER_URL`
- Verify `CHAIN_ID` is correct
- Check wallet balance
- Verify RPC provider availability

#### 3. Summarization Service Not Found
**Symptoms**: `Summarization service not found in database`

**Solutions**:
- Check `SUMMARIZER_SERVICE_ID`
- Make sure service is registered in SNET
- Run SNET services synchronization
- Check IPFS connection

#### 4. Payment Channel Error
**Symptoms**: `Failed to create payment channel`

**Solutions**:
- Check wallet balance
- Verify contract addresses are correct
- Check gas price and limit
- Verify blockchain availability

#### 5. gRPC Connection Error
**Symptoms**: `Failed to connect to AI service`

**Solutions**:
- Check AI service availability
- Verify proto files are correct
- Check gRPC settings
- Verify payment channel is correct

### Diagnostics

#### Configuration Check
```bash
# Check environment variables
env | grep -E "(MATRIX|ETH|POSTGRES|IPFS)"

# Check database connection
psql -h $POSTGRES_HOST -U $POSTGRES_USER -d $POSTGRES_DB -c "SELECT 1;"

# Check blockchain connection
curl -X POST -H "Content-Type: application/json" \
  --data '{"jsonrpc":"2.0","method":"eth_blockNumber","params":[],"id":1}' \
  $ETH_PROVIDER_URL
```

#### Log Check
```bash
# View logs in real-time
docker-compose logs -f summarizer-service

# Search for errors
docker-compose logs summarizer-service | grep ERROR

# Analyze performance
docker-compose logs summarizer-service | grep "Processing.*messages"
```

### Recovery After Failures

1. **Restart Service**:
   ```bash
   docker-compose restart summarizer-service
   ```

2. **Clear State**:
   ```bash
   docker-compose down
   docker-compose up -d --build
   ```

3. **Database Recovery**:
   ```bash
   # Restore from backup
   psql -h $POSTGRES_HOST -U $POSTGRES_USER -d $POSTGRES_DB < backup.sql
   ```

## Performance

### Optimization

1. **Limit Configuration**:
   - Increase `MAX_MESSAGES_PER_REQUEST` for large chats
   - Configure `MAX_REQUESTS_PER_HOUR` for load control
   - Optimize `RESPONSE_TIMEOUT` for fast responses

2. **Scaling**:
   - Use load balancer for multiple instances
   - Configure connection pooling for database
   - Use caching for frequently requested data

3. **Resource Monitoring**:
   - Track CPU and memory usage
   - Monitor AI service response time
   - Control database size

### Benchmarks

Typical performance on server with 4 CPU and 8GB RAM:
- Initialization time: ~5-10 seconds
- Command processing time: ~2-5 seconds
- Throughput: ~100 commands/hour
- Memory usage: ~200-500MB

## API Reference

### Internal Interfaces

#### SummarizerBot
```go
type SummarizerBot struct {
    matrixClient      *mautrix.Client
    summarizerClient  *summarizer_snet.SummarizerClient
    isRunning         bool
    mu                sync.RWMutex
}

func NewSummarizerBot(summarizerClient *summarizer_snet.SummarizerClient) *SummarizerBot
func (b *SummarizerBot) Start(ctx context.Context) error
func (b *SummarizerBot) Stop() error
func (b *SummarizerBot) IsRunning() bool
func (b *SummarizerBot) GetMessagesFromRoom(ctx context.Context, roomID id.RoomID, count int) ([]string, error)
func (b *SummarizerBot) SendMessage(ctx context.Context, roomID id.RoomID, text string) error
```

#### SummarizerClient
```go
type SummarizerClient struct {
    blockchain  blockchain.Ethereum
    database    db.Service
    grpcManager *grpcmanager.GRPCClientManager
    ipfsClient  ipfs.IPFSClient
    service     *db.SnetService
    paymentManager *snet.PaymentManager
}

func NewSummarizerClient(service *db.SnetService, blockchain blockchain.Ethereum, database db.Service, grpcManager *grpcmanager.GRPCClientManager, ipfsClient ipfs.IPFSClient) *SummarizerClient
func (c *SummarizerClient) Initialize() error
func (c *SummarizerClient) SummarizeMessages(ctx context.Context, messages []string) (string, error)
```

#### CommandHandler
```go
type CommandHandler struct {
    bot *SummarizerBot
}

func NewCommandHandler(bot *SummarizerBot) *CommandHandler
func (h *CommandHandler) HandleMessage(ctx context.Context, evt *event.Event) error
func (h *CommandHandler) parseCommand(command string) (int, error)
```

## Changelog

### v1.0.0 (2024-01-15)
- First release of Summarizer Service
- Basic summarization functionality
- Integration with SNET framework
- Matrix bot with smart authentication
- Docker and Docker Compose support

### Roadmap

- [ ] Support for multiple AI services
- [ ] Web interface for management
- [ ] Extended metrics and analytics
- [ ] Support for other chat protocols
- [ ] Automatic scaling
- [ ] Integration with external monitoring systems

## License

MIT License - see [LICENSE](../../LICENSE) file.

## Support

For questions and support, create an issue in the [main repository](https://github.com/tensved/snet-matrix-framework).

### Contacts

- **GitHub**: [snet-matrix-framework](https://github.com/tensved/snet-matrix-framework)
- **Issues**: [Create issue](https://github.com/tensved/snet-matrix-framework/issues)
- **Discussions**: [Discussions](https://github.com/tensved/snet-matrix-framework/discussions)

### Contributing

We welcome contributions to the project! Please see [CONTRIBUTING.md](../../CONTRIBUTING.md) for detailed information on how to contribute.

### Acknowledgments

- SNET development team for creating the ecosystem
- Matrix community for the protocol and libraries
- All project contributors
