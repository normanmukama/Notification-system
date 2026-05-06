# Data Model

## Event Notification System (Webhook Engine)

**Version:** 1.0
**Date:** May 1, 2026
**Project:** `github.com/SMSONE/notification-system`

---

## 1. Introduction

### 1.1 Purpose

This document defines the complete data model for the Event Notification System, including:

- Entity relationship diagram
- Table schemas
- Data types and constraints
- Indexes and performance considerations
- Sample data

### 1.2 Database System

- **Database**: PostgreSQL 17+
- **Driver**: pgx/v5
- **Connection Pooling**: pgxpool

---

## 2. Entity Relationship Diagram

```
┌─────────────────────────────────────────────────────┐
│                    webhooks                         │
├─────────────────────────────────────────────────────┤
│ id                UUID PK                           │
│ url               TEXT NOT NULL UNIQUE              │
│ event_types       TEXT[] NOT NULL                   │
│ secret            TEXT                              │
│ description       TEXT                              │
│ retry_config      JSONB NOT NULL                    │
│ active            BOOLEAN NOT NULL DEFAULT TRUE     │
│ created_at        TIMESTAMPTZ NOT NULL              │
│ updated_at        TIMESTAMPTZ NOT NULL              │
│ deleted_at        TIMESTAMPTZ                       │
└────────────┬────────────────────────────────────────┘
             │
             │ 1
             │
             │ N
             │
┌────────────▼────────────────────────────────────────┐
│                   deliveries                        │
├─────────────────────────────────────────────────────┤
│ id                    UUID PK                       │
│ event_id              UUID FK → events.id           │
│ webhook_id            UUID FK → webhooks.id         │
│ attempt               INT NOT NULL                  │
│ status                TEXT NOT NULL                 │
│ request_headers       JSONB                         │
│ request_body          JSONB NOT NULL                │
│ response_status_code  INT                           │
│ response_headers      JSONB                         │
│ response_body         TEXT                          │
│ error_message         TEXT                          │
│ duration_ms           INT                           │
│ next_retry_at         TIMESTAMPTZ                   │
│ delivered_at          TIMESTAMPTZ                   │
│ created_at            TIMESTAMPTZ NOT NULL          │
│ updated_at            TIMESTAMPTZ NOT NULL          │
└────────────┬────────────────────────────────────────┘
             │
             │ N
             │
             │ 1
             │
┌────────────▼────────────────────────────────────────┐
│                    events                           │
├─────────────────────────────────────────────────────┤
│ id                UUID PK                           │
│ event_type        TEXT NOT NULL                     │
│ payload           JSONB NOT NULL                    │
│ idempotency_key   TEXT UNIQUE                       │
│ metadata          JSONB                             │
│ created_at        TIMESTAMPTZ NOT NULL              │
└─────────────────────────────────────────────────────┘
```

---

## 3. Table Schemas

### 3.1 webhooks

**Purpose**: Stores webhook subscription configurations.

**Schema:**

```sql
CREATE TABLE webhooks (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    url             TEXT NOT NULL,
    event_types     TEXT[] NOT NULL,
    secret          TEXT,
    description     TEXT,
    retry_config    JSONB NOT NULL DEFAULT '{
        "max_attempts": 5,
        "initial_delay_seconds": 60,
        "backoff_multiplier": 2.0,
        "timeout_seconds": 30
    }'::jsonb,
    active          BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ,

    CONSTRAINT webhooks_url_unique UNIQUE (url) WHERE deleted_at IS NULL,
    CONSTRAINT webhooks_event_types_not_empty CHECK (array_length(event_types, 1) > 0),
    CONSTRAINT webhooks_url_https CHECK (url LIKE 'https://%')
);

-- Indexes
CREATE INDEX idx_webhooks_event_types ON webhooks USING GIN (event_types);
CREATE INDEX idx_webhooks_active ON webhooks (active) WHERE deleted_at IS NULL;
CREATE INDEX idx_webhooks_deleted_at ON webhooks (deleted_at);

-- Trigger for updated_at
CREATE TRIGGER update_webhooks_updated_at
    BEFORE UPDATE ON webhooks
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
```

**Columns:**

| Column         | Type        | Nullable | Default           | Description                          |
| -------------- | ----------- | -------- | ----------------- | ------------------------------------ |
| `id`           | UUID        | No       | gen_random_uuid() | Primary key                          |
| `url`          | TEXT        | No       | -                 | Target webhook URL (must be HTTPS)   |
| `event_types`  | TEXT[]      | No       | -                 | Array of event types to subscribe to |
| `secret`       | TEXT        | Yes      | NULL              | Secret for HMAC signature (optional) |
| `description`  | TEXT        | Yes      | NULL              | Human-readable description           |
| `retry_config` | JSONB       | No       | Default config    | Retry configuration object           |
| `active`       | BOOLEAN     | No       | TRUE              | Whether webhook is active            |
| `created_at`   | TIMESTAMPTZ | No       | NOW()             | Creation timestamp                   |
| `updated_at`   | TIMESTAMPTZ | No       | NOW()             | Last update timestamp                |
| `deleted_at`   | TIMESTAMPTZ | Yes      | NULL              | Soft delete timestamp                |

**retry_config Structure:**

```json
{
  "max_attempts": 5,
  "initial_delay_seconds": 60,
  "backoff_multiplier": 2.0,
  "timeout_seconds": 30
}
```

**Constraints:**

- URL must be unique (excluding soft-deleted records)
- URL must start with `https://`
- event_types array must not be empty
- Partial index on active webhooks

**Indexes:**

- GIN index on `event_types` for array containment queries
- B-tree index on `active` for filtering
- B-tree index on `deleted_at` for soft delete queries

---

### 3.2 events

**Purpose**: Stores published events.

**Schema:**

```sql
CREATE TABLE events (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_type        TEXT NOT NULL,
    payload           JSONB NOT NULL,
    idempotency_key   TEXT,
    metadata          JSONB,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT events_idempotency_key_unique UNIQUE (idempotency_key)
);

-- Indexes
CREATE INDEX idx_events_event_type ON events (event_type);
CREATE INDEX idx_events_created_at ON events (created_at DESC);
CREATE INDEX idx_events_idempotency_key ON events (idempotency_key) WHERE idempotency_key IS NOT NULL;
```

**Columns:**

| Column            | Type        | Nullable | Default           | Description                           |
| ----------------- | ----------- | -------- | ----------------- | ------------------------------------- |
| `id`              | UUID        | No       | gen_random_uuid() | Primary key                           |
| `event_type`      | TEXT        | No       | -                 | Type of event (e.g., "order.created") |
| `payload`         | JSONB       | No       | -                 | Event data as JSON                    |
| `idempotency_key` | TEXT        | Yes      | NULL              | Optional key for deduplication        |
| `metadata`        | JSONB       | Yes      | NULL              | Additional metadata                   |
| `created_at`      | TIMESTAMPTZ | No       | NOW()             | Event creation timestamp              |

**Constraints:**

- idempotency_key must be unique if provided

**Indexes:**

- B-tree index on `event_type` for filtering
- B-tree index on `created_at` (descending) for pagination
- Partial index on `idempotency_key` for deduplication lookups

**Retention Policy:**

- Events older than 30 days are deleted by cleanup job

---

### 3.3 deliveries

**Purpose**: Tracks delivery attempts of events to webhooks.

**Schema:**

```sql
CREATE TABLE deliveries (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id                UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    webhook_id              UUID NOT NULL REFERENCES webhooks(id) ON DELETE CASCADE,
    attempt                 INT NOT NULL DEFAULT 1,
    status                  TEXT NOT NULL,
    request_headers         JSONB,
    request_body            JSONB NOT NULL,
    response_status_code    INT,
    response_headers        JSONB,
    response_body           TEXT,
    error_message           TEXT,
    duration_ms             INT,
    next_retry_at           TIMESTAMPTZ,
    delivered_at            TIMESTAMPTZ,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT deliveries_status_check CHECK (
        status IN ('pending', 'success', 'failed', 'retrying')
    ),
    CONSTRAINT deliveries_attempt_positive CHECK (attempt > 0)
);

-- Indexes
CREATE INDEX idx_deliveries_event_id ON deliveries (event_id);
CREATE INDEX idx_deliveries_webhook_id ON deliveries (webhook_id);
CREATE INDEX idx_deliveries_status ON deliveries (status);
CREATE INDEX idx_deliveries_next_retry_at ON deliveries (next_retry_at)
    WHERE status = 'retrying' AND next_retry_at IS NOT NULL;
CREATE INDEX idx_deliveries_created_at ON deliveries (created_at DESC);

-- Composite index for retry query
CREATE INDEX idx_deliveries_retry_query ON deliveries (status, next_retry_at)
    WHERE status = 'retrying';

-- Trigger for updated_at
CREATE TRIGGER update_deliveries_updated_at
    BEFORE UPDATE ON deliveries
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
```

**Columns:**

| Column                 | Type        | Nullable | Default           | Description                      |
| ---------------------- | ----------- | -------- | ----------------- | -------------------------------- |
| `id`                   | UUID        | No       | gen_random_uuid() | Primary key                      |
| `event_id`             | UUID        | No       | -                 | Foreign key to events            |
| `webhook_id`           | UUID        | No       | -                 | Foreign key to webhooks          |
| `attempt`              | INT         | No       | 1                 | Attempt number (1-based)         |
| `status`               | TEXT        | No       | -                 | Delivery status                  |
| `request_headers`      | JSONB       | Yes      | NULL              | HTTP headers sent                |
| `request_body`         | JSONB       | No       | -                 | Request payload                  |
| `response_status_code` | INT         | Yes      | NULL              | HTTP response code               |
| `response_headers`     | JSONB       | Yes      | NULL              | Response headers                 |
| `response_body`        | TEXT        | Yes      | NULL              | Response body (truncated)        |
| `error_message`        | TEXT        | Yes      | NULL              | Error description if failed      |
| `duration_ms`          | INT         | Yes      | NULL              | Request duration in milliseconds |
| `next_retry_at`        | TIMESTAMPTZ | Yes      | NULL              | Scheduled retry time             |
| `delivered_at`         | TIMESTAMPTZ | Yes      | NULL              | Successful delivery timestamp    |
| `created_at`           | TIMESTAMPTZ | No       | NOW()             | Creation timestamp               |
| `updated_at`           | TIMESTAMPTZ | No       | NOW()             | Last update timestamp            |

**Status Values:**

- `pending`: Queued for delivery
- `success`: Successfully delivered (2xx response)
- `failed`: Failed permanently (max retries exceeded or non-retryable error)
- `retrying`: Failed, scheduled for retry

**Constraints:**

- status must be one of the valid values
- attempt must be positive
- Foreign keys cascade on delete

**Indexes:**

- B-tree indexes on foreign keys for joins
- B-tree index on `status` for filtering
- Partial index on `next_retry_at` for retry scheduler query
- Composite index for efficient retry query
- B-tree index on `created_at` for pagination

**Retention Policy:**

- Deliveries are cascade deleted with events (30 days)

---

## 4. Support Functions and Triggers

### 4.1 Updated At Trigger Function

```sql
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
```

**Purpose**: Automatically updates `updated_at` column on row modification.

**Usage**: Applied to `webhooks` and `deliveries` tables.

---

## 5. Sample Data

### 5.1 Sample Webhook

```sql
INSERT INTO webhooks (
    url,
    event_types,
    secret,
    description,
    retry_config,
    active
) VALUES (
    'https://example.com/webhooks/orders',
    ARRAY['order.created', 'order.updated', 'order.cancelled'],
    'my-secret-key-12345',
    'Production order processing webhook',
    '{
        "max_attempts": 5,
        "initial_delay_seconds": 60,
        "backoff_multiplier": 2.0,
        "timeout_seconds": 30
    }'::jsonb,
    true
);
```

### 5.2 Sample Event

```sql
INSERT INTO events (
    event_type,
    payload,
    idempotency_key,
    metadata
) VALUES (
    'order.created',
    '{
        "order_id": "ORD-12345",
        "customer_id": "CUST-67890",
        "items": [
            {
                "product_id": "PROD-111",
                "quantity": 2,
                "price": 29.99
            }
        ],
        "total": 59.98,
        "currency": "USD",
        "status": "pending"
    }'::jsonb,
    'order-created-12345',
    '{
        "source": "api",
        "version": "v1",
        "user_id": "USER-999"
    }'::jsonb
);
```

### 5.3 Sample Delivery

```sql
INSERT INTO deliveries (
    event_id,
    webhook_id,
    attempt,
    status,
    request_headers,
    request_body,
    response_status_code,
    response_headers,
    response_body,
    duration_ms,
    delivered_at
) VALUES (
    'event-uuid-here',
    'webhook-uuid-here',
    1,
    'success',
    '{
        "Content-Type": "application/json",
        "X-Event-ID": "event-uuid-here",
        "X-Event-Type": "order.created",
        "X-Webhook-Signature": "sha256=abc123..."
    }'::jsonb,
    '{
        "order_id": "ORD-12345",
        "customer_id": "CUST-67890",
        "total": 59.98
    }'::jsonb,
    200,
    '{
        "Content-Type": "application/json"
    }'::jsonb,
    '{"status": "received"}',
    245,
    NOW()
);
```

---

## 6. Query Patterns

### 6.1 Find Active Webhooks for Event Type

```sql
SELECT *
FROM webhooks
WHERE deleted_at IS NULL
  AND active = true
  AND $1 = ANY(event_types)
ORDER BY created_at;
```

**Parameters:**

- `$1`: event_type (e.g., 'order.created')

**Performance:**

- Uses GIN index on `event_types`
- Filters on `active` and `deleted_at`

---

### 6.2 List Webhooks with Pagination

```sql
SELECT *
FROM webhooks
WHERE deleted_at IS NULL
  AND ($1::uuid IS NULL OR id > $1)
ORDER BY id
LIMIT $2;
```

**Parameters:**

- `$1`: cursor (last ID from previous page, NULL for first page)
- `$2`: limit (page size)

**Returns**: Next batch of webhooks with cursor for next page

---

### 6.3 Get Deliveries for Event

```sql
SELECT d.*, w.url, w.description
FROM deliveries d
JOIN webhooks w ON d.webhook_id = w.id
WHERE d.event_id = $1
ORDER BY d.attempt, d.created_at;
```

**Parameters:**

- `$1`: event_id

**Performance:**

- Uses index on `deliveries.event_id`
- Joins with webhooks for display

---

### 6.4 Find Deliveries Ready for Retry

```sql
SELECT *
FROM deliveries
WHERE status = 'retrying'
  AND next_retry_at <= NOW()
ORDER BY next_retry_at
LIMIT $1;
```

**Parameters:**

- `$1`: batch_size (e.g., 100)

**Performance:**

- Uses composite index on `(status, next_retry_at)`
- Efficient for retry scheduler

**Note**: In multi-instance deployment, use `FOR UPDATE SKIP LOCKED` to prevent conflicts:

```sql
SELECT *
FROM deliveries
WHERE status = 'retrying'
  AND next_retry_at <= NOW()
ORDER BY next_retry_at
LIMIT $1
FOR UPDATE SKIP LOCKED;
```

---

### 6.5 Check Idempotency

```sql
SELECT *
FROM events
WHERE idempotency_key = $1;
```

**Parameters:**

- `$1`: idempotency_key

**Performance:**

- Uses partial index on `idempotency_key`
- Fast lookup for duplicate prevention

---

### 6.6 Delete Old Events (Cleanup)

```sql
DELETE FROM events
WHERE created_at < NOW() - INTERVAL '30 days'
RETURNING id;
```

**Note**: Deliveries cascade delete automatically.

---

## 7. Database Migrations

### 7.1 Migration 001: Create Extensions

**File**: `migrations/001_create_extensions.up.sql`

```sql
-- Enable UUID generation
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Enable JSONB operators
-- (included by default in PostgreSQL 9.4+, explicit for clarity)
```

**File**: `migrations/001_create_extensions.down.sql`

```sql
DROP EXTENSION IF EXISTS "pgcrypto";
```

---

### 7.2 Migration 002: Create Webhooks Table

**File**: `migrations/002_create_webhooks.up.sql`

```sql
-- Create updated_at trigger function
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create webhooks table
CREATE TABLE webhooks (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    url             TEXT NOT NULL,
    event_types     TEXT[] NOT NULL,
    secret          TEXT,
    description     TEXT,
    retry_config    JSONB NOT NULL DEFAULT '{
        "max_attempts": 5,
        "initial_delay_seconds": 60,
        "backoff_multiplier": 2.0,
        "timeout_seconds": 30
    }'::jsonb,
    active          BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ,

    CONSTRAINT webhooks_url_unique UNIQUE (url) WHERE deleted_at IS NULL,
    CONSTRAINT webhooks_event_types_not_empty CHECK (array_length(event_types, 1) > 0),
    CONSTRAINT webhooks_url_https CHECK (url LIKE 'https://%')
);

-- Indexes
CREATE INDEX idx_webhooks_event_types ON webhooks USING GIN (event_types);
CREATE INDEX idx_webhooks_active ON webhooks (active) WHERE deleted_at IS NULL;
CREATE INDEX idx_webhooks_deleted_at ON webhooks (deleted_at);

-- Trigger
CREATE TRIGGER update_webhooks_updated_at
    BEFORE UPDATE ON webhooks
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
```

**File**: `migrations/002_create_webhooks.down.sql`

```sql
DROP TRIGGER IF EXISTS update_webhooks_updated_at ON webhooks;
DROP TABLE IF EXISTS webhooks;
DROP FUNCTION IF EXISTS update_updated_at_column();
```

---

### 7.3 Migration 003: Create Events Table

**File**: `migrations/003_create_events.up.sql`

```sql
CREATE TABLE events (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_type        TEXT NOT NULL,
    payload           JSONB NOT NULL,
    idempotency_key   TEXT,
    metadata          JSONB,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT events_idempotency_key_unique UNIQUE (idempotency_key)
);

-- Indexes
CREATE INDEX idx_events_event_type ON events (event_type);
CREATE INDEX idx_events_created_at ON events (created_at DESC);
CREATE INDEX idx_events_idempotency_key ON events (idempotency_key)
    WHERE idempotency_key IS NOT NULL;
```

**File**: `migrations/003_create_events.down.sql`

```sql
DROP TABLE IF EXISTS events;
```

---

### 7.4 Migration 004: Create Deliveries Table

**File**: `migrations/004_create_deliveries.up.sql`

```sql
CREATE TABLE deliveries (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id                UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    webhook_id              UUID NOT NULL REFERENCES webhooks(id) ON DELETE CASCADE,
    attempt                 INT NOT NULL DEFAULT 1,
    status                  TEXT NOT NULL,
    request_headers         JSONB,
    request_body            JSONB NOT NULL,
    response_status_code    INT,
    response_headers        JSONB,
    response_body           TEXT,
    error_message           TEXT,
    duration_ms             INT,
    next_retry_at           TIMESTAMPTZ,
    delivered_at            TIMESTAMPTZ,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT deliveries_status_check CHECK (
        status IN ('pending', 'success', 'failed', 'retrying')
    ),
    CONSTRAINT deliveries_attempt_positive CHECK (attempt > 0)
);

-- Indexes
CREATE INDEX idx_deliveries_event_id ON deliveries (event_id);
CREATE INDEX idx_deliveries_webhook_id ON deliveries (webhook_id);
CREATE INDEX idx_deliveries_status ON deliveries (status);
CREATE INDEX idx_deliveries_next_retry_at ON deliveries (next_retry_at)
    WHERE status = 'retrying' AND next_retry_at IS NOT NULL;
CREATE INDEX idx_deliveries_created_at ON deliveries (created_at DESC);
CREATE INDEX idx_deliveries_retry_query ON deliveries (status, next_retry_at)
    WHERE status = 'retrying';

-- Trigger
CREATE TRIGGER update_deliveries_updated_at
    BEFORE UPDATE ON deliveries
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
```

**File**: `migrations/004_create_deliveries.down.sql`

```sql
DROP TRIGGER IF EXISTS update_deliveries_updated_at ON deliveries;
DROP TABLE IF EXISTS deliveries;
```

---

## 8. Go Domain Models

### 8.1 Webhook Model

```go
package domain

import (
    "time"
    "github.com/google/uuid"
)

type Webhook struct {
    ID           uuid.UUID     `json:"id"`
    URL          string        `json:"url" validate:"required,url,https"`
    EventTypes   []string      `json:"event_types" validate:"required,min=1"`
    Secret       *string       `json:"secret,omitempty"`
    Description  *string       `json:"description,omitempty"`
    RetryConfig  RetryConfig   `json:"retry_config"`
    Active       bool          `json:"active"`
    CreatedAt    time.Time     `json:"created_at"`
    UpdatedAt    time.Time     `json:"updated_at"`
    DeletedAt    *time.Time    `json:"deleted_at,omitempty"`
}

type RetryConfig struct {
    MaxAttempts         int     `json:"max_attempts" validate:"min=1,max=10"`
    InitialDelaySeconds int     `json:"initial_delay_seconds" validate:"min=1"`
    BackoffMultiplier   float64 `json:"backoff_multiplier" validate:"min=1"`
    TimeoutSeconds      int     `json:"timeout_seconds" validate:"min=1,max=300"`
}

// Default retry config
var DefaultRetryConfig = RetryConfig{
    MaxAttempts:         5,
    InitialDelaySeconds: 60,
    BackoffMultiplier:   2.0,
    TimeoutSeconds:      30,
}
```

### 8.2 Event Model

```go
package domain

import (
    "encoding/json"
    "time"
    "github.com/google/uuid"
)

type Event struct {
    ID              uuid.UUID       `json:"id"`
    EventType       string          `json:"event_type" validate:"required"`
    Payload         json.RawMessage `json:"payload" validate:"required"`
    IdempotencyKey  *string         `json:"idempotency_key,omitempty"`
    Metadata        json.RawMessage `json:"metadata,omitempty"`
    CreatedAt       time.Time       `json:"created_at"`
}
```

### 8.3 Delivery Model

```go
package domain

import (
    "encoding/json"
    "time"
    "github.com/google/uuid"
)

type Delivery struct {
    ID                 uuid.UUID       `json:"id"`
    EventID            uuid.UUID       `json:"event_id"`
    WebhookID          uuid.UUID       `json:"webhook_id"`
    Attempt            int             `json:"attempt"`
    Status             DeliveryStatus  `json:"status"`
    RequestHeaders     json.RawMessage `json:"request_headers,omitempty"`
    RequestBody        json.RawMessage `json:"request_body"`
    ResponseStatusCode *int            `json:"response_status_code,omitempty"`
    ResponseHeaders    json.RawMessage `json:"response_headers,omitempty"`
    ResponseBody       *string         `json:"response_body,omitempty"`
    ErrorMessage       *string         `json:"error_message,omitempty"`
    DurationMs         *int            `json:"duration_ms,omitempty"`
    NextRetryAt        *time.Time      `json:"next_retry_at,omitempty"`
    DeliveredAt        *time.Time      `json:"delivered_at,omitempty"`
    CreatedAt          time.Time       `json:"created_at"`
    UpdatedAt          time.Time       `json:"updated_at"`
}

type DeliveryStatus string

const (
    DeliveryStatusPending  DeliveryStatus = "pending"
    DeliveryStatusSuccess  DeliveryStatus = "success"
    DeliveryStatusFailed   DeliveryStatus = "failed"
    DeliveryStatusRetrying DeliveryStatus = "retrying"
)
```

---

## 9. Storage Capacity Planning

### 9.1 Size Estimates

**Assumptions:**

- 1M events/day
- Average event payload: 2 KB
- Average webhook response: 500 bytes
- Retention: 30 days

**Calculations:**

**events table:**

- Rows: 1M/day × 30 days = 30M rows
- Size per row: ~2.5 KB (with indexes)
- Total: 30M × 2.5 KB = **75 GB**

**deliveries table:**

- Rows: 1M events × 2 webhooks/event × 1.2 retries = 2.4M/day
- 30 days: 72M rows
- Size per row: ~3 KB (with indexes)
- Total: 72M × 3 KB = **216 GB**

**webhooks table:**

- Rows: ~10,000
- Size: **< 1 GB**

**Total Database Size**: ~**300 GB** for 30-day retention

### 9.2 Scaling Recommendations

**Up to 100K events/day:**

- Single PostgreSQL instance
- 4 CPU, 8 GB RAM
- 100 GB SSD

**100K - 1M events/day:**

- Single PostgreSQL instance
- 8 CPU, 16 GB RAM
- 500 GB SSD
- Connection pooling

**1M+ events/day:**

- PostgreSQL with read replicas
- 16 CPU, 32 GB RAM
- 1 TB SSD
- Partitioning by date
- Archived storage for old data

---

## 10. Data Integrity and Consistency

### 10.1 Foreign Key Constraints

**Enforces:**

- Deliveries reference valid events
- Deliveries reference valid webhooks
- Cascade delete: deleting event removes deliveries

### 10.2 Unique Constraints

**Enforces:**

- No duplicate webhook URLs (active webhooks only)
- No duplicate idempotency keys (event deduplication)

### 10.3 Check Constraints

**Enforces:**

- Valid delivery status values
- Positive attempt numbers
- HTTPS URLs only
- Non-empty event_types array

### 10.4 Transaction Guarantees

**Event Publishing:**

```go
tx.Begin()
  Insert event
  For each matching webhook:
    Insert delivery (pending)
tx.Commit()
// Then dispatch async
```

**Ensures**: Either all deliveries created or none (atomic)

---

## 11. Performance Optimization

### 11.1 Index Strategy

**GIN Indexes:**

- `event_types` array for fast containment queries

**B-tree Indexes:**

- Foreign keys for join performance
- Timestamp columns for range queries
- Status columns for filtering

**Partial Indexes:**

- Active webhooks only
- Pending retries only
- Non-null idempotency keys

### 11.2 Query Optimization

**Use EXPLAIN ANALYZE:**

```sql
EXPLAIN ANALYZE
SELECT * FROM webhooks
WHERE 'order.created' = ANY(event_types)
  AND active = true
  AND deleted_at IS NULL;
```

**Monitor:**

- Index usage statistics
- Slow query log
- Connection pool metrics

---

## 12. Backup and Recovery

### 12.1 Backup Strategy

**Full Backups:**

- Daily at 2 AM UTC
- Retention: 30 days

**Point-in-Time Recovery:**

- WAL archiving enabled
- Recovery window: 7 days

**Verification:**

- Monthly restore test

### 12.2 Disaster Recovery

**RTO (Recovery Time Objective):** < 1 hour
**RPO (Recovery Point Objective):** < 5 minutes

**Procedure:**

1. Promote read replica (if available)
2. Or restore from backup
3. Apply WAL logs
4. Update application connection string
5. Verify data integrity

---

## 13. Security Considerations

### 13.1 Sensitive Data

**Webhook Secrets:**

- Should be encrypted at rest
- Consider using PostgreSQL `pgcrypto` extension
- Or store in external secrets manager (Vault, AWS Secrets Manager)

**Implementation:**

```sql
-- Encrypt secret before insert
INSERT INTO webhooks (url, secret, ...)
VALUES ('https://...', pgp_sym_encrypt('secret', 'encryption-key'), ...);

-- Decrypt on read
SELECT id, url, pgp_sym_decrypt(secret::bytea, 'encryption-key') as secret
FROM webhooks;
```

### 13.2 Access Control

**Database Roles:**

- `notification_app`: Read/write on all tables
- `notification_readonly`: Read-only access
- `notification_admin`: Full access + schema changes

**Row-Level Security:**

- Optional: implement RLS for multi-tenancy

---

## 14. Monitoring Queries

### 14.1 Webhook Health

```sql
SELECT
    w.id,
    w.url,
    COUNT(d.id) as total_deliveries,
    SUM(CASE WHEN d.status = 'success' THEN 1 ELSE 0 END) as successful,
    SUM(CASE WHEN d.status = 'failed' THEN 1 ELSE 0 END) as failed,
    AVG(d.duration_ms) as avg_duration_ms
FROM webhooks w
LEFT JOIN deliveries d ON w.id = d.webhook_id AND d.created_at > NOW() - INTERVAL '24 hours'
WHERE w.deleted_at IS NULL AND w.active = true
GROUP BY w.id, w.url
ORDER BY failed DESC;
```

### 14.2 Pending Retries

```sql
SELECT COUNT(*) as pending_retries
FROM deliveries
WHERE status = 'retrying' AND next_retry_at <= NOW();
```

### 14.3 Event Throughput

```sql
SELECT
    DATE_TRUNC('hour', created_at) as hour,
    event_type,
    COUNT(*) as event_count
FROM events
WHERE created_at > NOW() - INTERVAL '24 hours'
GROUP BY hour, event_type
ORDER BY hour DESC;
```

---

## 15. Approval

| Role                   | Name | Signature | Date |
| ---------------------- | ---- | --------- | ---- |
| Database Administrator |      |           |      |
| Backend Lead           |      |           |      |
| Security Engineer      |      |           |      |

---

**Document Control**

| Version | Date        | Author | Changes            |
| ------- | ----------- | ------ | ------------------ |
| 1.0     | May 1, 2026 | System | Initial data model |
