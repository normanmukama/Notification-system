# Software Requirements Specification (SRS)

## Event Notification System (Webhook Engine)

**Version:** 1.0
**Date:** May 1, 2026
**Project:** `github.com/SMSONE/notification-system`

---

## 1. Introduction

### 1.1 Purpose

This document specifies the functional and non-functional requirements for an Event Notification System (Webhook Engine) that enables real-time event delivery to external systems via HTTP webhooks.

### 1.2 Scope

The system provides a RESTful API for:

- Webhook subscription management
- Event publishing and dispatch
- Delivery tracking and retry mechanisms
- Health monitoring and observability

### 1.3 Intended Audience

- Backend developers integrating with the notification system
- DevOps engineers deploying and monitoring the service
- Product teams defining event schemas
- External system integrators

### 1.4 Definitions and Acronyms

- **Webhook**: HTTP callback that delivers event data to a registered URL
- **Subscriber**: External system that registers to receive events
- **Event**: Occurrence in the system that triggers notifications
- **Delivery Attempt**: Single HTTP request to deliver an event to a webhook
- **Retry Policy**: Rules for re-attempting failed deliveries

---

## 2. Overall Description

### 2.1 Product Perspective

The Event Notification System is a standalone service that can be integrated into any microservices architecture. It acts as a centralized hub for event distribution.

### 2.2 Product Functions

1. **Subscription Management**: Register, update, delete, and list webhook subscriptions
2. **Event Publishing**: Accept events and dispatch to relevant subscribers
3. **Delivery Management**: Track delivery status, handle failures, implement retries
4. **Testing**: Provide test endpoints for webhook validation
5. **Monitoring**: Expose health checks and metrics

### 2.3 User Classes and Characteristics

- **System Administrators**: Configure and monitor the service
- **Backend Developers**: Integrate event publishing into applications
- **External Integrators**: Register webhooks to receive events

### 2.4 Operating Environment

- **Language**: Go 1.25.0
- **Runtime**: Linux container (Docker)
- **Database**: PostgreSQL 17+ (for persistence)
- **Cache**: Redis 8+ (optional, for rate limiting)
- **Message Queue**: RabbitMQ 3.13+ (optional, for event buffering)

### 2.5 Design and Implementation Constraints

- Follow standard Go project structure per GOLANG_PROJECT_STANDARD.md
- Use Chi router for HTTP routing
- Use pgx/v5 for PostgreSQL access
- Use zerolog for structured logging
- Use Prometheus for metrics
- Implement graceful shutdown
- Support horizontal scaling

---

## 3. Functional Requirements

### 3.1 Webhook Subscription Management

#### FR-1.1: Register Webhook

**Priority**: High
**Description**: System SHALL allow registration of new webhook subscriptions.

**Input**:

- Target URL (required, valid HTTPS URL)
- Event types to subscribe (required, array of strings)
- Secret token for signature validation (optional)
- Description (optional)
- Retry configuration (optional: max attempts, backoff multiplier, timeout)
- Active status (default: true)

**Processing**:

- Validate URL format and reachability
- Generate unique webhook ID (UUID)
- Store subscription in database
- Return webhook details with ID

**Output**: Webhook object with ID and metadata

**Error Conditions**:

- Invalid URL format → 400 Bad Request
- Duplicate URL → 409 Conflict
- Database error → 500 Internal Server Error

---

#### FR-1.2: List Webhooks

**Priority**: High
**Description**: System SHALL return paginated list of all webhook subscriptions.

**Input**:

- Pagination parameters (cursor, limit)
- Filter by event type (optional)
- Filter by active status (optional)

**Processing**:

- Query database with filters
- Apply cursor-based pagination
- Return results with next cursor

**Output**: Array of webhook objects with pagination metadata

---

#### FR-1.3: Get Webhook Details

**Priority**: High
**Description**: System SHALL retrieve details of a specific webhook by ID.

**Input**: Webhook ID (UUID)

**Processing**:

- Query database by ID
- Return webhook details

**Output**: Webhook object

**Error Conditions**:

- Webhook not found → 404 Not Found

---

#### FR-1.4: Update Webhook

**Priority**: High
**Description**: System SHALL allow modification of webhook subscriptions.

**Input**:

- Webhook ID (UUID)
- Updated fields (URL, event types, secret, retry config, active status)

**Processing**:

- Validate webhook exists
- Validate updated fields
- Update database record
- Return updated webhook

**Output**: Updated webhook object

**Error Conditions**:

- Webhook not found → 404 Not Found
- Invalid update data → 400 Bad Request

---

#### FR-1.5: Delete Webhook

**Priority**: High
**Description**: System SHALL allow deletion of webhook subscriptions.

**Input**: Webhook ID (UUID)

**Processing**:

- Soft delete webhook (set deleted_at timestamp)
- Stop future deliveries to this webhook
- Return success confirmation

**Output**: 204 No Content

**Error Conditions**:

- Webhook not found → 404 Not Found

---

#### FR-1.6: Test Webhook

**Priority**: Medium
**Description**: System SHALL allow sending test events to validate webhook endpoints.

**Input**:

- Webhook ID (UUID)
- Test payload (optional)

**Processing**:

- Send HTTP POST to webhook URL with test payload
- Include webhook signature
- Return delivery result

**Output**: Delivery status (success/failure, response code, response body)

---

### 3.2 Event Publishing and Dispatch

#### FR-2.1: Publish Event

**Priority**: High
**Description**: System SHALL accept events and dispatch to matching subscribers.

**Input**:

- Event type (required, string)
- Event payload (required, JSON object)
- Idempotency key (optional, for deduplication)
- Metadata (optional, object)

**Processing**:

- Generate unique event ID (UUID)
- Store event in database
- Find matching webhook subscriptions (by event type, active status)
- Queue delivery attempts for each subscriber
- Return immediately (async dispatch)

**Output**: Event object with ID and accepted timestamp

**Error Conditions**:

- Invalid event type → 400 Bad Request
- Invalid payload → 400 Bad Request
- Duplicate idempotency key → 409 Conflict

---

#### FR-2.2: Dispatch Event to Webhooks

**Priority**: High
**Description**: System SHALL asynchronously deliver events to registered webhooks.

**Processing**:

- For each matching webhook:
  - Create delivery attempt record
  - Send HTTP POST to webhook URL
  - Include headers: Content-Type, X-Event-ID, X-Event-Type, X-Signature
  - Set timeout from webhook configuration
  - Record response status and body
  - If failure, schedule retry per retry policy

**Success Criteria**: 2xx response from webhook endpoint

**Failure Handling**: See FR-2.3

---

#### FR-2.3: Implement Retry Logic

**Priority**: High
**Description**: System SHALL retry failed webhook deliveries with exponential backoff.

**Processing**:

- On delivery failure (non-2xx response or timeout):
  - Check if max retry attempts reached
  - If not, calculate next retry time using exponential backoff
  - Schedule retry delivery attempt
  - Update delivery attempt status
- Retry backoff formula: `initial_delay * (backoff_multiplier ^ attempt_number)`
- Default: 60s \* (2 ^ attempt), max 5 attempts

**Retry Scenarios**:

- HTTP 5xx errors → retry
- Connection timeout → retry
- Connection refused → retry
- HTTP 4xx errors → do not retry (except 408, 429)
- HTTP 2xx → success, no retry

---

### 3.3 Delivery Tracking

#### FR-3.1: Get Event Deliveries

**Priority**: Medium
**Description**: System SHALL provide delivery status for a specific event.

**Input**: Event ID (UUID)

**Processing**:

- Query all delivery attempts for event
- Return attempt details with status

**Output**: Array of delivery attempt objects

**Error Conditions**:

- Event not found → 404 Not Found

---

#### FR-3.2: Track Delivery Metrics

**Priority**: Medium
**Description**: System SHALL track delivery statistics per webhook.

**Metrics**:

- Total deliveries
- Successful deliveries
- Failed deliveries
- Average response time
- Retry count

**Storage**: In-memory for Prometheus, aggregated in database

---

### 3.4 Security Requirements

#### FR-4.1: Webhook Signature

**Priority**: High
**Description**: System SHALL sign webhook requests for verification by subscribers.

**Processing**:

- Compute HMAC-SHA256 of request body using webhook secret
- Include signature in `X-Webhook-Signature` header
- Format: `sha256=<hex_encoded_signature>`

---

#### FR-4.2: Authentication

**Priority**: High
**Description**: API endpoints SHALL require authentication.

**Options**:

1. Gateway mode: trust upstream headers (X-Auth-User-Id, X-Auth-Roles)
2. JWT mode: validate bearer token against JWKS endpoint

**Protected Endpoints**: All webhook management and event publishing endpoints

**Public Endpoints**: Health checks

---

### 3.5 Observability Requirements

#### FR-5.1: Health Checks

**Priority**: High
**Description**: System SHALL expose health check endpoints.

**Endpoints**:

- `/health/live`: Liveness probe (always returns 200 if running)
- `/health/ready`: Readiness probe (checks database, cache, queue connectivity)

---

#### FR-5.2: Metrics

**Priority**: High
**Description**: System SHALL expose Prometheus metrics.

**Metrics**:

- `webhook_deliveries_total`: Counter by webhook_id, event_type, status
- `webhook_delivery_duration_seconds`: Histogram
- `webhook_retries_total`: Counter by webhook_id
- `events_published_total`: Counter by event_type
- HTTP request metrics (standard)

**Endpoint**: `/metrics`

---

#### FR-5.3: Structured Logging

**Priority**: High
**Description**: System SHALL log all significant operations.

**Log Events**:

- Webhook registration/update/deletion
- Event publication
- Delivery attempts (success/failure)
- Retry scheduling
- Error conditions

**Format**: JSON structured logs with zerolog

**Fields**: timestamp, level, request_id, event_id, webhook_id, message, context

---

## 4. Non-Functional Requirements

### 4.1 Performance

- **NFR-1**: System SHALL handle 1000 events/second
- **NFR-2**: API response time SHALL be < 100ms (p95)
- **NFR-3**: Event dispatch SHALL begin within 1 second of publication
- **NFR-4**: System SHALL support 10,000 concurrent webhook deliveries

### 4.2 Scalability

- **NFR-5**: System SHALL support horizontal scaling
- **NFR-6**: System SHALL support 100,000 active webhook subscriptions
- **NFR-7**: Database SHALL support 1M events/day retention

### 4.3 Reliability

- **NFR-8**: System availability SHALL be 99.9% (excluding maintenance)
- **NFR-9**: No event loss during graceful shutdown
- **NFR-10**: Retry mechanism SHALL persist across service restarts

### 4.4 Security

- **NFR-11**: All webhook URLs SHALL use HTTPS
- **NFR-12**: Webhook secrets SHALL be stored securely (encrypted at rest)
- **NFR-13**: API SHALL support rate limiting (100 req/min per client)

### 4.5 Maintainability

- **NFR-14**: Code SHALL follow standard Go project structure
- **NFR-15**: API SHALL be versioned (v1, v2, etc.)
- **NFR-16**: Database migrations SHALL be reversible
- **NFR-17**: All endpoints SHALL have OpenAPI documentation

### 4.6 Compatibility

- **NFR-18**: System SHALL support JSON payloads up to 1MB
- **NFR-19**: Webhook endpoints SHALL support HTTP/1.1 and HTTP/2
- **NFR-20**: System SHALL be deployable via Docker Compose and Kubernetes

---

## 5. API Endpoints Summary

| Method | Endpoint                        | Description          | Auth Required |
| ------ | ------------------------------- | -------------------- | ------------- |
| POST   | `/api/v1/webhooks`              | Register webhook     | Yes           |
| GET    | `/api/v1/webhooks`              | List webhooks        | Yes           |
| GET    | `/api/v1/webhooks/:id`          | Get webhook details  | Yes           |
| PUT    | `/api/v1/webhooks/:id`          | Update webhook       | Yes           |
| DELETE | `/api/v1/webhooks/:id`          | Delete webhook       | Yes           |
| POST   | `/api/v1/webhooks/:id/test`     | Test webhook         | Yes           |
| POST   | `/api/v1/events`                | Publish event        | Yes           |
| GET    | `/api/v1/events/:id/deliveries` | Get event deliveries | Yes           |
| GET    | `/health/live`                  | Liveness check       | No            |
| GET    | `/health/ready`                 | Readiness check      | No            |
| GET    | `/metrics`                      | Prometheus metrics   | No            |

---

## 6. Data Retention and Cleanup

### 6.1 Event Retention

- **Requirement**: Events SHALL be retained for 30 days
- **Cleanup**: Automated job runs daily to delete old events

### 6.2 Delivery Attempt Retention

- **Requirement**: Delivery attempts SHALL be retained for 30 days
- **Cleanup**: Cascade delete with events

### 6.3 Webhook Soft Delete

- **Requirement**: Deleted webhooks SHALL be retained for 90 days
- **Cleanup**: Hard delete after retention period

---

## 7. Future Enhancements (Out of Scope for v1)

1. **Webhook Templates**: Pre-configured webhook patterns for common integrations
2. **Event Filtering**: Advanced filtering with JSONPath expressions
3. **Batch Events**: Support publishing multiple events in single request
4. **Webhook Groups**: Group webhooks for easier management
5. **Custom Headers**: Allow subscribers to specify custom HTTP headers
6. **Event Replay**: Replay events for a specific webhook
7. **Dashboard UI**: Web interface for webhook management
8. **Webhook Discovery**: Auto-discovery of webhook endpoints
9. **Event Schema Validation**: Enforce JSON schemas for event payloads
10. **Multi-tenancy**: Support multiple isolated tenants

---

## 8. Acceptance Criteria

### 8.1 Functional Testing

- [ ] All API endpoints return correct responses for valid inputs
- [ ] Error cases return appropriate HTTP status codes
- [ ] Webhook deliveries succeed for 2xx responses
- [ ] Retry logic executes with exponential backoff
- [ ] Signature validation works correctly
- [ ] Pagination works correctly
- [ ] Soft delete prevents webhook execution

### 8.2 Performance Testing

- [ ] Load test confirms 1000 events/second throughput
- [ ] API response times meet p95 < 100ms
- [ ] Concurrent delivery test confirms 10K deliveries

### 8.3 Integration Testing

- [ ] PostgreSQL integration works correctly
- [ ] Redis integration works correctly (if enabled)
- [ ] RabbitMQ integration works correctly (if enabled)
- [ ] Health checks validate dependency connectivity

### 8.4 Security Testing

- [ ] Unauthenticated requests are rejected
- [ ] Invalid JWT tokens are rejected
- [ ] Webhook signatures match expected values
- [ ] Rate limiting prevents abuse

### 8.5 Observability Testing

- [ ] Logs are structured and contain required fields
- [ ] Metrics are exposed and accurate
- [ ] Health checks reflect actual system state

---

## 9. Dependencies and Assumptions

### 9.1 Dependencies

- PostgreSQL 17+ for data persistence
- (Optional) Redis 8+ for caching and rate limiting
- (Optional) RabbitMQ 3.13+ for event queue buffering
- HTTPS endpoints for webhook URLs

### 9.2 Assumptions

1. External webhook endpoints are publicly accessible
2. Network connectivity is reliable between service and webhooks
3. PostgreSQL handles expected transaction volume
4. Subscribers implement idempotency for duplicate deliveries
5. Event payloads are JSON-serializable

---

## 10. Approval

| Role             | Name | Signature | Date |
| ---------------- | ---- | --------- | ---- |
| Product Owner    |      |           |      |
| Technical Lead   |      |           |      |
| QA Lead          |      |           |      |
| Security Officer |      |           |      |

---

**Document Control**

| Version | Date        | Author | Changes       |
| ------- | ----------- | ------ | ------------- |
| 1.0     | May 1, 2026 | System | Initial draft |
