# Software Design Document (SDD)

## Event Notification System (Webhook Engine)

**Version:** 1.0
**Date:** May 1, 2026
**Project:** `github.com/SMSONE/notification-system`

---

## 1. Introduction

### 1.1 Purpose

This document describes the software design for the Event Notification System, detailing architecture, components, interfaces, and implementation decisions.

### 1.2 Scope

Covers the complete technical design including:

- System architecture and layers
- Component design and interactions
- Data models and database schema
- API design and contracts
- Concurrency and scaling patterns
- Error handling and resilience

### 1.3 References

- Software Requirements Specification (SRS.md)
- Data Model Document (DATA_MODEL.md)
- Go Project Standard (GOLANG_PROJECT_STANDARD.md)

---

## 2. System Architecture

### 2.1 Architectural Style

**Layered Monolith** with clear separation of concerns:

```
┌─────────────────────────────────────────────────────────┐
│                    HTTP Clients                         │
└────────────────────┬────────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────────────┐
│                  Router (Chi)                           │
│  ┌──────────────────────────────────────────────────┐  │
│  │  Middleware: Auth, Logging, Metrics, Recovery     │  │
│  └──────────────────────────────────────────────────┘  │
└────────────────────┬────────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────────────┐
│               Handler Layer                             │
│  (HTTP transport, request/response marshaling)          │
│  - WebhookHandler                                       │
│  - EventHandler                                         │
│  - HealthHandler                                        │
└────────────────────┬────────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────────────┐
│               Service Layer                             │
│  (Business logic, orchestration)                        │
│  - WebhookService                                       │
│  - EventService                                         │
│  - DispatcherService                                    │
└────────┬────────────────────────────────┬───────────────┘
         │                                │
┌────────▼────────────┐      ┌───────────▼──────────────┐
│  Storage Interface  │      │   External Services      │
│  (Contracts)        │      │  - HTTP Client (webhooks)│
│                     │      │  - Queue (RabbitMQ)      │
└────────┬────────────┘      │  - Cache (Redis)         │
         │                   └──────────────────────────┘
┌────────▼────────────┐
│ PostgreSQL Storage  │
│ (Implementation)    │
│  - WebhookStore     │
│  - EventStore       │
│  - DeliveryStore    │
└─────────────────────┘
```

### 2.2 Layer Responsibilities

#### Handler Layer

- Decode HTTP requests
- Validate input (syntax)
- Call service methods
- Encode HTTP responses
- Map errors to HTTP status codes
- Swagger annotations

#### Service Layer

- Business logic and validation
- Transaction coordination
- Interface-based dependencies
- Error handling and logging
- Audit event emission
- Metrics recording

#### Storage Layer

- Database operations (CRUD)
- Query construction
- Transaction management
- Cursor-based pagination
- Row scanning and mapping

### 2.3 Dependency Direction

**Strict unidirectional flow:**

- Handlers depend on Services
- Services depend on Storage Interfaces
- PostgreSQL package implements Storage Interfaces
- No circular dependencies

**Benefits:**

- Testable with mocks
- Swappable implementations
- Clear boundaries

---

## 3. Component Design

### 3.1 Webhook Service

**Responsibilities:**

- Webhook CRUD operations
- Validation of webhook configuration
- URL reachability checks
- Soft delete logic

**Interface:**

```go
type WebhookService interface {
    Create(ctx context.Context, req CreateWebhookRequest) (*Webhook, error)
    Get(ctx context.Context, id uuid.UUID) (*Webhook, error)
    List(ctx context.Context, filter WebhookFilter) (*WebhookList, error)
    Update(ctx context.Context, id uuid.UUID, req UpdateWebhookRequest) (*Webhook, error)
    Delete(ctx context.Context, id uuid.UUID) error
    Test(ctx context.Context, id uuid.UUID, payload map[string]interface{}) (*TestResult, error)
}
```

**Dependencies:**

- `WebhookStore` (storage interface)
- `HTTPClient` (for URL validation)
- `Logger`
- `Metrics`

**Key Logic:**

1. **Create**: Validate URL, check uniqueness, store record
2. **List**: Apply filters, paginate results
3. **Update**: Validate changes, update record
4. **Delete**: Soft delete (set deleted_at)
5. **Test**: Send test event, return result

---

### 3.2 Event Service

**Responsibilities:**

- Event publication
- Idempotency checking
- Event storage
- Finding matching webhooks
- Queueing delivery jobs

**Interface:**

```go
type EventService interface {
    Publish(ctx context.Context, req PublishEventRequest) (*Event, error)
    GetDeliveries(ctx context.Context, eventID uuid.UUID) ([]*Delivery, error)
}
```

**Dependencies:**

- `EventStore` (storage interface)
- `WebhookStore` (storage interface)
- `DeliveryStore` (storage interface)
- `DispatcherService` (dispatch coordination)
- `Logger`
- `Metrics`

**Key Logic:**

1. **Publish**:
   - Check idempotency key (if provided)
   - Store event
   - Query webhooks matching event type
   - Create delivery records
   - Trigger async dispatch
   - Return immediately

2. **GetDeliveries**:
   - Query all delivery attempts for event
   - Return with status

---

### 3.3 Dispatcher Service

**Responsibilities:**

- Async event delivery to webhooks
- HTTP request construction
- Signature generation
- Timeout handling
- Retry scheduling
- Concurrency management

**Interface:**

```go
type DispatcherService interface {
    Dispatch(ctx context.Context, delivery *Delivery) error
    ScheduleRetry(ctx context.Context, delivery *Delivery) error
}
```

**Dependencies:**

- `HTTPClient` (webhook HTTP calls)
- `DeliveryStore` (storage interface)
- `RetryQueue` (in-memory priority queue or external queue)
- `Logger`
- `Metrics`

**Concurrency Model:**

- Worker pool pattern
- Configurable number of workers (default: 100)
- Each worker processes deliveries from queue
- Bounded semaphore to limit concurrent HTTP requests

**Key Logic:**

1. **Dispatch**:
   - Build HTTP POST request
   - Add headers (Content-Type, X-Event-ID, X-Event-Type, X-Webhook-Signature)
   - Generate signature (HMAC-SHA256)
   - Send request with timeout
   - Parse response
   - Update delivery status
   - If failure, schedule retry

2. **ScheduleRetry**:
   - Check max attempts not exceeded
   - Calculate next retry time: `initial_delay * (multiplier ^ attempt)`
   - Add to retry queue with delay
   - Update delivery record

3. **Signature Generation**:
   ```
   signature = HMAC-SHA256(webhook.secret, request_body)
   header = "sha256=" + hex(signature)
   ```

**Retry Logic:**

```
Attempt 1: immediate
Attempt 2: 60s later
Attempt 3: 120s later
Attempt 4: 240s later
Attempt 5: 480s later
Max attempts: 5 (configurable)
```

**Retry Conditions:**

- HTTP 5xx → retry
- Network timeout → retry
- Connection error → retry
- HTTP 429 → retry with backoff
- HTTP 408 → retry
- HTTP 4xx (other) → no retry
- HTTP 2xx → success

---

### 3.4 Storage Layer Design

**Storage Interfaces** (`internal/storage/interfaces.go`):

```go
type WebhookStore interface {
    Create(ctx context.Context, webhook *Webhook) error
    GetByID(ctx context.Context, id uuid.UUID) (*Webhook, error)
    List(ctx context.Context, filter WebhookFilter, cursor string, limit int) ([]*Webhook, string, error)
    Update(ctx context.Context, webhook *Webhook) error
    SoftDelete(ctx context.Context, id uuid.UUID) error
    FindByEventType(ctx context.Context, eventType string) ([]*Webhook, error)
}

type EventStore interface {
    Create(ctx context.Context, event *Event) error
    GetByID(ctx context.Context, id uuid.UUID) (*Event, error)
    GetByIdempotencyKey(ctx context.Context, key string) (*Event, error)
}

type DeliveryStore interface {
    Create(ctx context.Context, delivery *Delivery) error
    Update(ctx context.Context, delivery *Delivery) error
    ListByEventID(ctx context.Context, eventID uuid.UUID) ([]*Delivery, error)
    ListPendingRetries(ctx context.Context, before time.Time, limit int) ([]*Delivery, error)
}
```

**PostgreSQL Implementation** (`internal/storage/postgres/`):

- `webhook_store.go`: WebhookStore implementation
- `event_store.go`: EventStore implementation
- `delivery_store.go`: DeliveryStore implementation
- `client.go`: Connection pool management

**Query Patterns:**

- Explicit SQL strings (no ORM)
- Parameterized queries (`$1`, `$2`)
- Cursor-based pagination using `WHERE id > $cursor ORDER BY id LIMIT $limit`
- Indexes on frequently queried columns

---

## 4. API Design

### 4.1 Request/Response Format

**Standard Response Envelope:**

```json
{
  "data": {},
  "error": null,
  "meta": {
    "request_id": "uuid",
    "timestamp": "2026-05-01T12:00:00Z"
  }
}
```

**Error Response:**

```json
{
  "data": null,
  "error": {
    "code": "WEBHOOK_NOT_FOUND",
    "message": "Webhook with ID abc123 not found",
    "details": {}
  },
  "meta": {
    "request_id": "uuid",
    "timestamp": "2026-05-01T12:00:00Z"
  }
}
```

### 4.2 Pagination

**Cursor-based:**

```json
{
  "data": [...],
  "meta": {
    "next_cursor": "uuid",
    "has_more": true,
    "limit": 20
  }
}
```

**Query Parameters:**

- `cursor`: Continue from this ID
- `limit`: Max results (default 20, max 100)

### 4.3 API Endpoints Detail

#### POST `/api/v1/webhooks`

**Request:**

```json
{
  "url": "https://example.com/webhook",
  "event_types": ["order.created", "order.updated"],
  "secret": "optional-secret-key",
  "description": "Orders webhook",
  "retry_config": {
    "max_attempts": 5,
    "initial_delay_seconds": 60,
    "backoff_multiplier": 2,
    "timeout_seconds": 30
  },
  "active": true
}
```

**Response: 201 Created**

```json
{
  "data": {
    "id": "uuid",
    "url": "https://example.com/webhook",
    "event_types": ["order.created", "order.updated"],
    "description": "Orders webhook",
    "retry_config": {...},
    "active": true,
    "created_at": "2026-05-01T12:00:00Z",
    "updated_at": "2026-05-01T12:00:00Z"
  }
}
```

#### GET `/api/v1/webhooks`

**Query Parameters:**

- `cursor`: Pagination cursor
- `limit`: Results per page
- `event_type`: Filter by event type
- `active`: Filter by status (true/false)

**Response: 200 OK**

```json
{
  "data": [
    {
      "id": "uuid",
      "url": "https://example.com/webhook",
      "event_types": ["order.created"],
      "active": true,
      ...
    }
  ],
  "meta": {
    "next_cursor": "uuid",
    "has_more": true,
    "limit": 20
  }
}
```

#### POST `/api/v1/events`

**Request:**

```json
{
  "event_type": "order.created",
  "payload": {
    "order_id": "12345",
    "customer_id": "67890",
    "total": 99.99
  },
  "idempotency_key": "optional-key",
  "metadata": {
    "source": "api",
    "version": "v1"
  }
}
```

**Response: 202 Accepted**

```json
{
  "data": {
    "id": "uuid",
    "event_type": "order.created",
    "payload": {...},
    "metadata": {...},
    "created_at": "2026-05-01T12:00:00Z",
    "status": "accepted"
  }
}
```

#### GET `/api/v1/events/:id/deliveries`

**Response: 200 OK**

```json
{
  "data": [
    {
      "id": "uuid",
      "event_id": "event-uuid",
      "webhook_id": "webhook-uuid",
      "attempt": 1,
      "status": "success",
      "response_status_code": 200,
      "response_body": "OK",
      "delivered_at": "2026-05-01T12:00:01Z"
    },
    {
      "id": "uuid2",
      "event_id": "event-uuid",
      "webhook_id": "webhook-uuid2",
      "attempt": 2,
      "status": "failed",
      "response_status_code": 500,
      "error_message": "Internal Server Error",
      "next_retry_at": "2026-05-01T12:02:00Z"
    }
  ]
}
```

---

## 5. Concurrency and Scaling

### 5.1 Worker Pool Pattern

**Dispatcher Workers:**

```
┌──────────────────┐
│   Delivery Queue │
│   (buffered chan)│
└────────┬─────────┘
         │
    ┌────┴────┬────────┬─────────┬─────────┐
    │         │        │         │         │
┌───▼───┐ ┌──▼──┐ ┌───▼───┐ ┌───▼───┐ ┌───▼───┐
│Worker1│ │Work2│ │Worker3│ │ ... │ │WorkerN│
└───┬───┘ └──┬──┘ └───┬───┘ └───┬───┘ └───┬───┘
    │        │        │         │         │
    └────────┴────────┴─────────┴─────────┘
                      │
              ┌───────▼────────┐
              │  HTTP Requests │
              │  (to webhooks) │
              └────────────────┘
```

**Implementation:**

```go
func (d *Dispatcher) Start(ctx context.Context) {
    for i := 0; i < d.numWorkers; i++ {
        go d.worker(ctx)
    }
}

func (d *Dispatcher) worker(ctx context.Context) {
    for {
        select {
        case <-ctx.Done():
            return
        case delivery := <-d.queue:
            d.processDelivery(ctx, delivery)
        }
    }
}
```

**Configuration:**

- Worker count: configurable (default: 100)
- Queue size: buffered channel (default: 10000)
- HTTP timeout: per-webhook (default: 30s)
- Max concurrent connections: via semaphore

### 5.2 Retry Queue

**Options:**

**Option 1: In-Memory Priority Queue**

- Min-heap ordered by next_retry_at
- Periodic poller checks for due retries
- Suitable for single instance

**Option 2: Database-Backed Queue**

- Query: `SELECT * FROM deliveries WHERE status='pending' AND next_retry_at <= NOW() LIMIT 100`
- Scheduled job runs every minute
- Suitable for multi-instance with distributed locking

**Option 3: RabbitMQ Delayed Queue**

- Use `x-delayed-message` plugin
- Publish with delay header
- Suitable for high-volume, horizontally scaled

**Chosen for v1: Option 1 (In-Memory)**

- Simpler implementation
- Good for moderate volume
- Can migrate to Option 2/3 later

### 5.3 Horizontal Scaling

**Considerations:**

- Multiple instances share PostgreSQL
- Deliveries distributed via queue
- Need coordination for retries

**Solutions:**

1. **Database-backed retry queue** with SELECT FOR UPDATE SKIP LOCKED
2. **External queue** (RabbitMQ) for delivery distribution
3. **Leader election** for retry scheduler (only one instance polls)

**For v1:**

- Single instance deployment
- Can add leader election in v2

---

## 6. Error Handling

### 6.1 Error Types

**Business Errors:**

- Webhook not found
- Duplicate webhook URL
- Invalid event type
- Idempotency conflict

**Infrastructure Errors:**

- Database connection failure
- Queue unavailable
- Redis unavailable

**Delivery Errors:**

- Webhook unreachable
- Timeout
- Invalid response

### 6.2 Error Mapping

| Error Type       | HTTP Status | Error Code       |
| ---------------- | ----------- | ---------------- |
| Validation error | 400         | VALIDATION_ERROR |
| Not found        | 404         | NOT_FOUND        |
| Duplicate        | 409         | CONFLICT         |
| Database error   | 500         | INTERNAL_ERROR   |
| Unauthorized     | 401         | UNAUTHORIZED     |
| Forbidden        | 403         | FORBIDDEN        |

### 6.3 Error Handling Strategy

**Handler Layer:**

- Catch service errors
- Map to HTTP status codes
- Return error response envelope
- Log error with context

**Service Layer:**

- Return typed errors
- Add context to errors
- Log business logic errors
- Emit metrics for failures

**Storage Layer:**

- Return specific errors (NotFound, Conflict)
- Wrap database errors
- Log query failures

---

## 7. Security Design

### 7.1 Authentication

**JWT Mode:**

- Validate bearer token
- Verify signature with JWKS
- Extract user ID and roles from claims
- Check token expiration

**Gateway Mode:**

- Trust upstream headers
- Extract user ID from `X-Auth-User-Id`
- Extract roles from `X-Auth-Roles`

**Implementation:**

```go
// Middleware
func AuthMiddleware(jwks *keyfunc.JWKS) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            token := extractToken(r)
            claims, err := validateToken(token, jwks)
            if err != nil {
                http.Error(w, "Unauthorized", 401)
                return
            }
            ctx := context.WithValue(r.Context(), "user_id", claims.UserID)
            ctx = context.WithValue(ctx, "roles", claims.Roles)
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}
```

### 7.2 Authorization

**Role-Based:**

- Admin: full access
- Developer: create/read/update webhooks
- Operator: read-only access

**Permission Checks:**

```go
func RequirePermission(perm string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            roles := r.Context().Value("roles").([]string)
            if !hasPermission(roles, perm) {
                http.Error(w, "Forbidden", 403)
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}
```

### 7.3 Webhook Signature

**HMAC-SHA256:**

```go
func generateSignature(secret, payload []byte) string {
    h := hmac.New(sha256.New, secret)
    h.Write(payload)
    return "sha256=" + hex.EncodeToString(h.Sum(nil))
}
```

**Header:**

```
X-Webhook-Signature: sha256=abc123...
```

**Subscriber Verification:**

```go
func verifySignature(secret, payload []byte, signature string) bool {
    expected := generateSignature(secret, payload)
    return hmac.Equal([]byte(expected), []byte(signature))
}
```

---

## 8. Observability Design

### 8.1 Logging

**Structured Logging with zerolog:**

```go
log.Info().
    Str("request_id", requestID).
    Str("method", r.Method).
    Str("path", r.URL.Path).
    Int("status", status).
    Dur("duration", duration).
    Msg("HTTP request")
```

**Key Log Events:**

- HTTP requests/responses
- Webhook registration/updates
- Event publication
- Delivery attempts
- Retry scheduling
- Errors and failures

### 8.2 Metrics

**Prometheus Metrics:**

```go
// HTTP metrics
httpRequestsTotal = prometheus.NewCounterVec(
    prometheus.CounterOpts{
        Name: "http_requests_total",
        Help: "Total HTTP requests",
    },
    []string{"method", "path", "status"},
)

httpRequestDuration = prometheus.NewHistogramVec(
    prometheus.HistogramOpts{
        Name:    "http_request_duration_seconds",
        Help:    "HTTP request duration",
        Buckets: []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10},
    },
    []string{"method", "path"},
)

// Webhook metrics
webhookDeliveriesTotal = prometheus.NewCounterVec(
    prometheus.CounterOpts{
        Name: "webhook_deliveries_total",
        Help: "Total webhook deliveries",
    },
    []string{"webhook_id", "event_type", "status"},
)

webhookDeliveryDuration = prometheus.NewHistogramVec(
    prometheus.HistogramOpts{
        Name:    "webhook_delivery_duration_seconds",
        Help:    "Webhook delivery duration",
        Buckets: []float64{.1, .25, .5, 1, 2.5, 5, 10, 30},
    },
    []string{"webhook_id"},
)

webhookRetriesTotal = prometheus.NewCounterVec(
    prometheus.CounterOpts{
        Name: "webhook_retries_total",
        Help: "Total webhook retries",
    },
    []string{"webhook_id", "attempt"},
)

// Event metrics
eventsPublishedTotal = prometheus.NewCounterVec(
    prometheus.CounterOpts{
        Name: "events_published_total",
        Help: "Total events published",
    },
    []string{"event_type"},
)
```

### 8.3 Health Checks

**Liveness:**

```go
func (h *HealthHandler) Liveness(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(map[string]string{"status": "alive"})
}
```

**Readiness:**

```go
func (h *HealthHandler) Readiness(w http.ResponseWriter, r *http.Request) {
    checks := map[string]bool{
        "database": h.checkDatabase(),
        "redis":    h.checkRedis(),
        "queue":    h.checkQueue(),
    }

    allHealthy := true
    for _, healthy := range checks {
        if !healthy {
            allHealthy = false
            break
        }
    }

    status := http.StatusOK
    if !allHealthy {
        status = http.StatusServiceUnavailable
    }

    w.WriteHeader(status)
    json.NewEncoder(w).Encode(map[string]interface{}{
        "status": allHealthy,
        "checks": checks,
    })
}
```

---

## 9. Database Design

See [DATA_MODEL.md](DATA_MODEL.md) for complete schema.

**Key Design Decisions:**

1. **UUIDs for IDs**: Distributed-friendly, no coordination
2. **Soft Deletes**: `deleted_at` column for webhooks
3. **JSONB for Payloads**: Flexible event data
4. **Indexes**: On frequently queried columns (event_type, status, next_retry_at)
5. **Foreign Keys**: Enforce referential integrity
6. **Timestamps**: Track creation and updates

---

## 10. Configuration Management

**Config Structure:**

```go
type Config struct {
    Server   ServerConfig
    Database DatabaseConfig
    Redis    RedisConfig
    Queue    QueueConfig
    Auth     AuthConfig
    Dispatcher DispatcherConfig
}

type ServerConfig struct {
    Port            int
    ReadTimeout     time.Duration
    WriteTimeout    time.Duration
    ShutdownTimeout time.Duration
}

type DispatcherConfig struct {
    NumWorkers      int
    QueueSize       int
    DefaultTimeout  time.Duration
    MaxRetries      int
    InitialDelay    time.Duration
    BackoffMultiplier float64
}
```

**Loading with Viper:**

```go
func LoadConfig() (*Config, error) {
    viper.SetConfigFile(".env")
    viper.AutomaticEnv()

    // Defaults
    viper.SetDefault("server.port", 8080)
    viper.SetDefault("dispatcher.num_workers", 100)
    viper.SetDefault("dispatcher.max_retries", 5)

    if err := viper.ReadInConfig(); err != nil {
        return nil, err
    }

    var config Config
    if err := viper.Unmarshal(&config); err != nil {
        return nil, err
    }

    return &config, nil
}
```

---

## 11. Testing Strategy

### 11.1 Unit Tests

**Service Layer Tests:**

- Mock storage interfaces
- Test business logic
- Verify error handling
- Check metric recording

**Example:**

```go
func TestWebhookService_Create(t *testing.T) {
    mockStore := &testutil.MockWebhookStore{
        CreateFunc: func(ctx context.Context, webhook *Webhook) error {
            return nil
        },
    }

    service := NewWebhookService(mockStore, logger, metrics)

    webhook, err := service.Create(ctx, CreateWebhookRequest{
        URL: "https://example.com/webhook",
        EventTypes: []string{"order.created"},
    })

    assert.NoError(t, err)
    assert.NotNil(t, webhook)
    assert.NotEmpty(t, webhook.ID)
}
```

### 11.2 Integration Tests

**Database Tests:**

- Use testcontainers for PostgreSQL
- Test actual queries
- Verify transactions

**HTTP Tests:**

- Test handler layer
- Mock service layer
- Verify response format

### 11.3 End-to-End Tests

**Scenario Tests:**

1. Register webhook → Publish event → Verify delivery
2. Failed delivery → Verify retry → Success
3. Webhook update → Verify changes applied
4. Webhook delete → Verify no deliveries

---

## 12. Deployment Design

### 12.1 Docker Packaging

**Multi-stage Dockerfile:**

```dockerfile
# Builder
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o bin/server cmd/server/main.go

# Runtime
FROM alpine:latest
RUN apk --no-cache add ca-certificates curl tzdata
WORKDIR /app
COPY --from=builder /app/bin/server .
COPY --from=builder /app/migrations ./migrations
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s \
  CMD curl -f http://localhost:8080/health/live || exit 1
CMD ["./server"]
```

### 12.2 Docker Compose

**Services:**

- `notification-api`: Main application
- `notification-postgres`: PostgreSQL 17
- `notification-redis`: Redis 8 (optional)
- `notification-rabbitmq`: RabbitMQ 3.13 (optional)

### 12.3 Kubernetes Deployment

**Resources:**

- Deployment with 3 replicas
- Service (ClusterIP)
- Ingress for external access
- ConfigMap for configuration
- Secret for credentials
- HPA (Horizontal Pod Autoscaler)

---

## 13. Migration Strategy

### 13.1 Schema Migrations

**Pattern:** Numbered SQL files

```
migrations/
  001_create_extensions.up.sql
  001_create_extensions.down.sql
  002_create_webhooks.up.sql
  002_create_webhooks.down.sql
  003_create_events.up.sql
  003_create_events.down.sql
  004_create_deliveries.up.sql
  004_create_deliveries.down.sql
```

**Execution:**

```bash
make migrate-up   # Apply all up migrations
make migrate-down # Rollback all migrations
```

### 13.2 Data Migrations

**For schema changes:**

1. Add new column (nullable)
2. Backfill data
3. Make column non-nullable
4. Remove old column

---

## 14. Performance Optimizations

### 14.1 Database Optimization

**Indexes:**

- `webhooks(event_type)` for event matching
- `deliveries(event_id)` for delivery lookup
- `deliveries(status, next_retry_at)` for retry query

**Connection Pooling:**

- Min connections: 5
- Max connections: 20
- Max idle time: 10 minutes

### 14.2 HTTP Optimization

**Keep-Alive:**

- Reuse HTTP connections to webhooks
- Connection pool per worker

**Timeouts:**

- Request timeout: 30s (configurable per webhook)
- Idle connection timeout: 90s

### 14.3 Caching

**Optional Redis Caching:**

- Cache active webhooks by event type
- TTL: 5 minutes
- Invalidate on webhook updates

---

## 15. Disaster Recovery

### 15.1 Backup Strategy

**PostgreSQL:**

- Daily automated backups
- Point-in-time recovery enabled
- Retention: 30 days

### 15.2 Graceful Shutdown

**Shutdown Sequence:**

1. Stop accepting new requests
2. Wait for in-flight requests (max 30s)
3. Drain delivery queue
4. Close database connections
5. Exit

**Implementation:**

```go
func (s *Server) Shutdown(ctx context.Context) error {
    // Stop HTTP server
    if err := s.httpServer.Shutdown(ctx); err != nil {
        return err
    }

    // Stop dispatcher
    s.dispatcher.Stop()

    // Close database
    s.db.Close()

    return nil
}
```

---

## 16. Future Enhancements

### 16.1 Performance

- Batch event publishing
- Bulk webhook registration
- Event streaming (WebSocket/SSE)

### 16.2 Features

- Event filtering with JSONPath
- Webhook templates
- Event replay
- Dashboard UI

### 16.3 Scalability

- Multi-region deployment
- Event partitioning
- Read replicas

---

## 17. Approval

| Role             | Name | Signature | Date |
| ---------------- | ---- | --------- | ---- |
| Technical Lead   |      |           |      |
| Senior Developer |      |           |      |
| DevOps Lead      |      |           |      |

---

**Document Control**

| Version | Date        | Author | Changes        |
| ------- | ----------- | ------ | -------------- |
| 1.0     | May 1, 2026 | System | Initial design |
