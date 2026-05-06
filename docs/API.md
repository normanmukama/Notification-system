# API Documentation

## Event Notification System (Webhook Engine)

**Base URL**: `http://localhost:8080`

---

## Authentication

For development, the API uses dev mode authentication (no auth required).

For production, set `AUTH_MODE=jwt` and configure `AUTH_JWKS_URL` and `AUTH_ISSUER`.

---

## Webhook Management

### Create Webhook

**POST** `/api/v1/webhooks`

Create a new webhook subscription.

**Request Body:**

```json
{
  "url": "https://example.com/webhook",
  "event_types": ["order.created", "order.updated"],
  "secret": "optional-secret-key",
  "description": "Orders webhook",
  "retry_config": {
    "max_attempts": 5,
    "initial_delay_seconds": 60,
    "backoff_multiplier": 2.0,
    "timeout_seconds": 30
  },
  "active": true
}
```

**Response:** `201 Created`

```json
{
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "url": "https://example.com/webhook",
    "event_types": ["order.created", "order.updated"],
    "description": "Orders webhook",
    "retry_config": {
      "max_attempts": 5,
      "initial_delay_seconds": 60,
      "backoff_multiplier": 2.0,
      "timeout_seconds": 30
    },
    "active": true,
    "created_at": "2026-05-02T12:00:00Z",
    "updated_at": "2026-05-02T12:00:00Z"
  },
  "meta": {
    "request_id": "req-123",
    "timestamp": "2026-05-02T12:00:00Z"
  }
}
```

---

### List Webhooks

**GET** `/api/v1/webhooks`

List all webhook subscriptions with pagination.

**Query Parameters:**

- `cursor` (optional): Pagination cursor from previous response
- `limit` (optional): Number of results per page (default: 20, max: 100)
- `event_type` (optional): Filter by event type
- `active` (optional): Filter by active status (true/false)

**Example:**

```
GET /api/v1/webhooks?limit=10&event_type=order.created&active=true
```

**Response:** `200 OK`

```json
{
  "data": {
    "data": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440000",
        "url": "https://example.com/webhook",
        "event_types": ["order.created", "order.updated"],
        "active": true,
        "created_at": "2026-05-02T12:00:00Z",
        "updated_at": "2026-05-02T12:00:00Z"
      }
    ],
    "next_cursor": "550e8400-e29b-41d4-a716-446655440001",
    "has_more": true,
    "limit": 10
  },
  "meta": {
    "request_id": "req-123",
    "timestamp": "2026-05-02T12:00:00Z"
  }
}
```

---

### Get Webhook

**GET** `/api/v1/webhooks/:id`

Get details of a specific webhook.

**Response:** `200 OK`

```json
{
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "url": "https://example.com/webhook",
    "event_types": ["order.created"],
    "secret": null,
    "description": "Orders webhook",
    "retry_config": {
      "max_attempts": 5,
      "initial_delay_seconds": 60,
      "backoff_multiplier": 2.0,
      "timeout_seconds": 30
    },
    "active": true,
    "created_at": "2026-05-02T12:00:00Z",
    "updated_at": "2026-05-02T12:00:00Z"
  }
}
```

---

### Update Webhook

**PUT** `/api/v1/webhooks/:id`

Update a webhook subscription. All fields are optional.

**Request Body:**

```json
{
  "url": "https://example.com/new-webhook",
  "event_types": ["order.created", "order.cancelled"],
  "active": false
}
```

**Response:** `200 OK`

---

### Delete Webhook

**DELETE** `/api/v1/webhooks/:id`

Soft delete a webhook subscription.

**Response:** `204 No Content`

---

### Test Webhook

**POST** `/api/v1/webhooks/:id/test`

Send a test event to a webhook to validate the endpoint.

**Request Body (optional):**

```json
{
  "test": true,
  "message": "Custom test payload"
}
```

**Response:** `200 OK`

```json
{
  "data": {
    "success": true,
    "response_status_code": 200,
    "response_body": "{\"received\": true}",
    "duration_ms": 245
  }
}
```

---

## Event Management

### Publish Event

**POST** `/api/v1/events`

Publish an event to be delivered to all matching webhooks.

**Request Body:**

```json
{
  "event_type": "order.created",
  "payload": {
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
    "currency": "USD"
  },
  "idempotency_key": "order-created-12345",
  "metadata": {
    "source": "api",
    "version": "v1"
  }
}
```

**Response:** `202 Accepted`

```json
{
  "data": {
    "id": "650e8400-e29b-41d4-a716-446655440000",
    "event_type": "order.created",
    "payload": { ... },
    "idempotency_key": "order-created-12345",
    "metadata": { ... },
    "created_at": "2026-05-02T12:00:00Z"
  }
}
```

---

### Get Event Deliveries

**GET** `/api/v1/events/:id/deliveries`

Get all delivery attempts for a specific event.

**Response:** `200 OK`

```json
{
  "data": [
    {
      "id": "750e8400-e29b-41d4-a716-446655440000",
      "event_id": "650e8400-e29b-41d4-a716-446655440000",
      "webhook_id": "550e8400-e29b-41d4-a716-446655440000",
      "attempt": 1,
      "status": "success",
      "response_status_code": 200,
      "response_body": "{\"received\": true}",
      "duration_ms": 245,
      "delivered_at": "2026-05-02T12:00:01Z",
      "created_at": "2026-05-02T12:00:00Z",
      "updated_at": "2026-05-02T12:00:01Z"
    },
    {
      "id": "750e8400-e29b-41d4-a716-446655440001",
      "event_id": "650e8400-e29b-41d4-a716-446655440000",
      "webhook_id": "550e8400-e29b-41d4-a716-446655440001",
      "attempt": 2,
      "status": "retrying",
      "response_status_code": 500,
      "error_message": "Internal Server Error",
      "duration_ms": 120,
      "next_retry_at": "2026-05-02T12:02:00Z",
      "created_at": "2026-05-02T12:00:00Z",
      "updated_at": "2026-05-02T12:01:00Z"
    }
  ]
}
```

---

## Health & Monitoring

### Liveness Check

**GET** `/health/live`

Check if the service is running.

**Response:** `200 OK`

```json
{
  "status": "alive"
}
```

---

### Readiness Check

**GET** `/health/ready`

Check if the service is ready to accept requests.

**Response:** `200 OK`

```json
{
  "status": "ready",
  "checks": {
    "database": true,
    "redis": true
  }
}
```

**Response (not ready):** `503 Service Unavailable`

```json
{
  "status": "not_ready",
  "checks": {
    "database": false,
    "redis": true
  }
}
```

---

### Prometheus Metrics

**GET** `/metrics`

Prometheus metrics endpoint.

**Key Metrics:**

- `http_requests_total` - Total HTTP requests by method/path/status
- `http_request_duration_seconds` - Request duration histogram
- `webhook_deliveries_total` - Webhook deliveries by status
- `webhook_delivery_duration_seconds` - Delivery duration
- `webhook_retries_total` - Retry attempts
- `events_published_total` - Published events by type
- `event_delivery_queue_size` - Current queue size
- `dispatcher_active_workers` - Number of active workers

---

## Error Responses

All error responses follow this format:

```json
{
  "error": {
    "code": "ERROR_CODE",
    "message": "Human readable error message",
    "details": {
      "field": "additional context"
    }
  },
  "meta": {
    "request_id": "req-123",
    "timestamp": "2026-05-02T12:00:00Z"
  }
}
```

**Common Error Codes:**

- `INVALID_REQUEST` - Malformed request body (400)
- `VALIDATION_ERROR` - Validation failed (400)
- `NOT_FOUND` - Resource not found (404)
- `CONFLICT` - Resource already exists (409)
- `INTERNAL_ERROR` - Server error (500)

---

## Webhook Signature Verification

All webhook requests include an `X-Webhook-Signature` header for verification.

**Header Format:**

```
X-Webhook-Signature: sha256=<hmac_sha256_hex>
```

**Verification (Example in Go):**

```go
import (
    "crypto/hmac"
    "crypto/sha256"
    "encoding/hex"
)

func verifySignature(secret, payload []byte, signature string) bool {
    h := hmac.New(sha256.New, secret)
    h.Write(payload)
    expected := "sha256=" + hex.EncodeToString(h.Sum(nil))
    return hmac.Equal([]byte(expected), []byte(signature))
}
```

**Additional Headers:**

- `Content-Type: application/json`
- `X-Event-ID: <uuid>`
- `X-Event-Type: <event_type>`
- `X-Delivery-ID: <uuid>`
- `X-Delivery-Attempt: <number>`

---

## Rate Limits

Currently no rate limits enforced in development mode.

For production deployments, recommended rate limits:

- **Webhook Registration**: 10 requests/minute
- **Event Publishing**: 1000 requests/minute
- **List Operations**: 100 requests/minute

---

## Example Integration

### cURL Examples

**Create Webhook:**

```bash
curl -X POST http://localhost:8080/api/v1/webhooks \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://example.com/webhook",
    "event_types": ["order.created"],
    "secret": "my-secret"
  }'
```

**Publish Event:**

```bash
curl -X POST http://localhost:8080/api/v1/events \
  -H "Content-Type: application/json" \
  -d '{
    "event_type": "order.created",
    "payload": {
      "order_id": "12345",
      "total": 99.99
    }
  }'
```

**List Webhooks:**

```bash
curl http://localhost:8080/api/v1/webhooks?limit=10
```

---

## Best Practices

1. **Use HTTPS URLs**: All webhook URLs must use HTTPS
2. **Implement Idempotency**: Use idempotency keys to prevent duplicate events
3. **Verify Signatures**: Always verify webhook signatures on receiving end
4. **Handle Retries**: Implement idempotent handlers to handle retry deliveries
5. **Return 2xx Quickly**: Respond with 2xx status codes within timeout period
6. **Monitor Deliveries**: Use GET `/api/v1/events/:id/deliveries` to track status

---

For more information, see the complete documentation in the `docs/` folder.
