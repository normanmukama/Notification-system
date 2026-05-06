# Event Notification System (Webhook Engine)

A production-grade webhook delivery system built in Go that enables real-time event notifications to external systems.

## 📋 Documentation

This project follows enterprise-grade documentation standards. Please review the following documents before implementation:

### Core Documentation

1. **[GOLANG_PROJECT_STANDARD.md](GOLANG_PROJECT_STANDARD.md)** - Project standards and conventions
   - Technology stack and libraries
   - Architecture patterns
   - Project structure
   - Development workflow
   - Best practices

2. **[docs/SRS.md](docs/SRS.md)** - Software Requirements Specification
   - Functional requirements
   - Non-functional requirements
   - API endpoint specifications
   - Acceptance criteria
   - Performance targets

3. **[docs/SDD.md](docs/SDD.md)** - Software Design Document
   - System architecture
   - Component design
   - Concurrency patterns
   - Error handling
   - Security design
   - Observability

4. **[docs/DATA_MODEL.md](docs/DATA_MODEL.md)** - Data Model
   - Database schema
   - Entity relationships
   - Indexes and constraints
   - Migration scripts
   - Query patterns
   - Storage planning

## 🎯 Overview

The Event Notification System is a webhook engine that allows applications to:

- Register webhook endpoints to receive event notifications
- Publish events that are automatically delivered to subscribed webhooks
- Handle delivery failures with automatic retry logic
- Track delivery status and performance metrics
- Secure webhook communications with HMAC signatures

## 🏗️ Architecture

**Layered Monolith**

```
HTTP Clients
    ↓
Router (Chi) + Middleware
    ↓
Handler Layer (HTTP transport)
    ↓
Service Layer (Business logic)
    ↓
Storage Layer (PostgreSQL)
```

## 🔑 Key Features

- ✅ **Webhook Management**: Full CRUD operations for webhook subscriptions
- ✅ **Event Publishing**: Async event dispatch to multiple subscribers
- ✅ **Retry Logic**: Exponential backoff with configurable attempts
- ✅ **Delivery Tracking**: Complete audit trail of all delivery attempts
- ✅ **Security**: HMAC-SHA256 signatures and JWT/Gateway auth
- ✅ **Observability**: Prometheus metrics, structured logging, health checks
- ✅ **Scalability**: Horizontal scaling support with worker pools
- ✅ **Idempotency**: Duplicate event prevention
- ✅ **Filtering**: Subscribe to specific event types

## 🛠️ Technology Stack

| Component   | Technology                |
| ----------- | ------------------------- |
| Language    | Go 1.25.0                 |
| HTTP Router | Chi v5                    |
| Database    | PostgreSQL 17+            |
| Cache       | Redis 8+ (optional)       |
| Queue       | RabbitMQ 3.13+ (optional) |
| Logging     | zerolog                   |
| Metrics     | Prometheus                |
| Validation  | validator/v10             |
| Auth        | JWT (golang-jwt/jwt/v5)   |
| Config      | Viper                     |

## 📡 API Endpoints

Full interactive API documentation is available via **Swagger UI** at:
**http://localhost:8080/swagger/index.html**

### Webhook Management

- `POST /api/v1/webhooks` - Register webhook
- `GET /api/v1/webhooks` - List webhooks
- `GET /api/v1/webhooks/:id` - Get webhook details
- `PUT /api/v1/webhooks/:id` - Update webhook
- `DELETE /api/v1/webhooks/:id` - Delete webhook
- `POST /api/v1/webhooks/:id/test` - Test webhook

### Event Management

- `POST /api/v1/events` - Publish event
- `GET /api/v1/events/:id/deliveries` - Get delivery status

### Health & Metrics

- `GET /health/live` - Liveness probe
- `GET /health/ready` - Readiness probe
- `GET /metrics` - Prometheus metrics

## 🚀 Quick Start

### Prerequisites

- Go 1.25.0+
- Docker & Docker Compose
- PostgreSQL 17+
- Make

### Local Development

```bash
# Clone repository
git clone <repository-url>
cd notification-system

# Start infrastructure (PostgreSQL, Redis, RabbitMQ)
docker compose up -d

# Run migrations
make migrate-up

# Install dependencies
go mod download

# Run application
make run

# Or use hot reload
make dev
```

### Configuration

Create `.env` file:

```env
# Server
SERVER_PORT=8080
SERVER_READ_TIMEOUT=30s
SERVER_WRITE_TIMEOUT=30s

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=notification
DB_PASSWORD=notification
DB_NAME=notification_system
DB_MAX_CONNS=20

# Redis (optional)
REDIS_HOST=localhost
REDIS_PORT=6379

# RabbitMQ (optional)
RABBITMQ_URL=amqp://guest:guest@localhost:5672/

# Dispatcher
DISPATCHER_NUM_WORKERS=100
DISPATCHER_QUEUE_SIZE=10000
DISPATCHER_MAX_RETRIES=5

# Auth
AUTH_MODE=jwt  # or 'gateway' or 'dev'
AUTH_JWKS_URL=https://auth.example.com/.well-known/jwks.json
AUTH_ISSUER=https://auth.example.com
```

## 📦 Project Structure

```
notification-system/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Configuration management
│   ├── domain/
│   │   └── models.go            # Domain entities and DTOs
│   ├── storage/
│   │   ├── interfaces.go        # Storage contracts
│   │   └── postgres/
│   │       ├── client.go        # DB client and pool
│   │       ├── webhook_store.go # Webhook repository
│   │       ├── event_store.go   # Event repository
│   │       └── delivery_store.go # Delivery repository
│   ├── service/
│   │   ├── webhook_service.go   # Webhook business logic
│   │   ├── event_service.go     # Event business logic
│   │   └── dispatcher_service.go # Delivery orchestration
│   ├── handler/
│   │   ├── webhook_handler.go   # Webhook HTTP handlers
│   │   ├── event_handler.go     # Event HTTP handlers
│   │   └── health_handler.go    # Health check handlers
│   ├── server/
│   │   ├── server.go            # HTTP server setup
│   │   └── middleware/
│   │       ├── auth.go          # Authentication
│   │       ├── logging.go       # Request logging
│   │       ├── metrics.go       # Prometheus metrics
│   │       └── recovery.go      # Panic recovery
│   ├── metrics/
│   │   └── prometheus.go        # Metric definitions
│   └── dispatcher/
│       ├── worker.go            # Worker pool
│       ├── retry.go             # Retry logic
│       └── signature.go         # HMAC signature
├── migrations/
│   ├── 001_create_extensions.up.sql
│   ├── 001_create_extensions.down.sql
│   ├── 002_create_webhooks.up.sql
│   ├── 002_create_webhooks.down.sql
│   ├── 003_create_events.up.sql
│   ├── 003_create_events.down.sql
│   ├── 004_create_deliveries.up.sql
│   └── 004_create_deliveries.down.sql
├── docs/
│   ├── SRS.md                   # Requirements specification
│   ├── SDD.md                   # Design document
│   ├── DATA_MODEL.md            # Database schema
│   └── API.md                   # API documentation (Swagger)
├── docker-compose.yml
├── Dockerfile
├── Makefile
├── go.mod
├── go.sum
├── .env.example
├── .air.toml                    # Hot reload config
└── README.md
```

## 🧪 Testing

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Run tests with race detection
go test ./... -race

# Run specific package tests
go test ./internal/service/...
```

## 📊 Monitoring

### Prometheus Metrics

Key metrics exposed at `/metrics`:

- `http_requests_total` - Total HTTP requests by method/path/status
- `http_request_duration_seconds` - Request duration histogram
- `webhook_deliveries_total` - Webhook deliveries by status
- `webhook_delivery_duration_seconds` - Delivery duration
- `webhook_retries_total` - Retry attempts
- `events_published_total` - Published events by type

### Health Checks

- **Liveness**: `/health/live` - Always returns 200 if service is running
- **Readiness**: `/health/ready` - Checks database, cache, queue connectivity

### Logging

Structured JSON logs with fields:

- `timestamp` - ISO8601 timestamp
- `level` - Log level (info, warn, error)
- `message` - Log message
- `request_id` - Request correlation ID
- `event_id` - Event identifier
- `webhook_id` - Webhook identifier
- Additional context fields

## 🔒 Security

### Authentication

- **JWT Mode**: Validates bearer tokens against JWKS endpoint
- **Gateway Mode**: Trusts upstream headers from API gateway
- **Dev Mode**: Disabled auth for local development

### Webhook Signatures

All webhook requests include `X-Webhook-Signature` header:

```
X-Webhook-Signature: sha256=<hmac_sha256_hex>
```

Recipients verify using:

```go
signature := hmac.New(sha256.New, []byte(secret))
signature.Write(requestBody)
expected := "sha256=" + hex.EncodeToString(signature.Sum(nil))
```

### HTTPS Only

Webhook URLs must use HTTPS protocol for secure communication.

## 🚢 Deployment

### Docker

```bash
# Build image
docker build -t notification-system:latest .

# Run container
docker run -p 8080:8080 \
  -e DB_HOST=postgres \
  -e DB_PASSWORD=secret \
  notification-system:latest
```

### Docker Compose

```bash
# Start all services
docker compose up -d

# View logs
docker compose logs -f

# Stop services
docker compose down
```

### Kubernetes

```bash
# Apply manifests
kubectl apply -f k8s/

# Check deployment
kubectl get pods -l app=notification-system
kubectl logs -f deployment/notification-system
```

## 📈 Performance

### Benchmarks

- **Throughput**: 1000+ events/second
- **API Latency**: < 100ms (p95)
- **Concurrent Deliveries**: 10,000+
- **Webhook Capacity**: 100,000+ active subscriptions

### Scaling Recommendations

| Events/Day | Setup                                             |
| ---------- | ------------------------------------------------- |
| < 100K     | Single instance, 2 CPU, 4GB RAM                   |
| 100K - 1M  | Single instance, 4 CPU, 8GB RAM                   |
| 1M - 10M   | 3+ instances, 8 CPU, 16GB RAM, read replicas      |
| 10M+       | Horizontal scaling, partitioning, event streaming |

## 🛣️ Roadmap

### Version 1.0 (Current)

- [x] Core webhook management
- [x] Event publishing and delivery
- [x] Retry logic with exponential backoff
- [x] Delivery tracking
- [x] Authentication and signatures
- [x] Observability (metrics, logs, health)

### Version 1.1 (Planned)

- [ ] Batch event publishing
- [ ] Advanced filtering (JSONPath)
- [ ] Event replay functionality
- [ ] Webhook templates
- [ ] Rate limiting per webhook
- [ ] Dashboard UI

### Version 2.0 (Future)

- [ ] Multi-tenancy support
- [ ] Event schema validation
- [ ] Webhook discovery
- [ ] Custom headers per webhook
- [ ] WebSocket/SSE streaming
- [ ] Multi-region deployment

## 🤝 Contributing

1. Read documentation (SRS, SDD, DATA_MODEL)
2. Follow Go project standards (GOLANG_PROJECT_STANDARD.md)
3. Write tests for new features
4. Update documentation
5. Submit pull request

### Code Style

- Run `gofmt` and `goimports`
- Follow Go best practices
- Use meaningful variable names
- Add comments for exported functions
- Keep functions focused and small

## 📄 License

[Specify your license here]

## 📞 Support

- **Documentation**: See `docs/` folder
- **Issues**: [GitHub Issues](link-to-issues)
- **Discussions**: [GitHub Discussions](link-to-discussions)

## 👥 Authors

- [Your Name/Team]

---

**Status**: Documentation Complete ✅
**Next Step**: Implementation Phase

Please review all documentation before proceeding with implementation.
