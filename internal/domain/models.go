package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Webhook represents a webhook subscription
type Webhook struct {
	ID          uuid.UUID   `json:"id"`
	URL         string      `json:"url" validate:"required,url,startswith=https://"`
	EventTypes  []string    `json:"event_types" validate:"required,min=1"`
	Secret      *string     `json:"secret,omitempty"`
	Description *string     `json:"description,omitempty"`
	RetryConfig RetryConfig `json:"retry_config"`
	Active      bool        `json:"active"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
	DeletedAt   *time.Time  `json:"deleted_at,omitempty"`
}

// RetryConfig defines retry behavior for webhook deliveries
type RetryConfig struct {
	MaxAttempts         int     `json:"max_attempts" validate:"min=1,max=10" example:"5"`
	InitialDelaySeconds int     `json:"initial_delay_seconds" validate:"min=1" example:"60"`
	BackoffMultiplier   float64 `json:"backoff_multiplier" validate:"min=1" example:"2.0"`
	TimeoutSeconds      int     `json:"timeout_seconds" validate:"min=1,max=300" example:"30"`
}

// DefaultRetryConfig provides sensible defaults
var DefaultRetryConfig = RetryConfig{
	MaxAttempts:         5,
	InitialDelaySeconds: 60,
	BackoffMultiplier:   2.0,
	TimeoutSeconds:      30,
}

// Event represents a published event
type Event struct {
	ID             uuid.UUID       `json:"id"`
	EventType      string          `json:"event_type" validate:"required"`
	Payload        json.RawMessage `json:"payload" validate:"required"`
	IdempotencyKey *string         `json:"idempotency_key,omitempty"`
	Metadata       json.RawMessage `json:"metadata,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
}

// Delivery represents a delivery attempt of an event to a webhook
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

// DeliveryStatus represents the status of a delivery attempt
type DeliveryStatus string

const (
	DeliveryStatusPending  DeliveryStatus = "pending"
	DeliveryStatusSuccess  DeliveryStatus = "success"
	DeliveryStatusFailed   DeliveryStatus = "failed"
	DeliveryStatusRetrying DeliveryStatus = "retrying"
)

// CreateWebhookRequest is the request to create a webhook
type CreateWebhookRequest struct {
	URL         string       `json:"url" validate:"required,url,startswith=https://" example:"https://your-app.com/api/webhooks/notifications"`
	EventTypes  []string     `json:"event_types" validate:"required,min=1" example:"staff.created,staff.updated,staff.deleted"`
	Secret      *string      `json:"secret,omitempty" example:"your-secret-key-for-signature-verification"`
	Description *string      `json:"description,omitempty" example:"HR System webhook for staff events"`
	RetryConfig *RetryConfig `json:"retry_config,omitempty"`
	Active      *bool        `json:"active,omitempty" example:"true"`
}

// UpdateWebhookRequest is the request to update a webhook
type UpdateWebhookRequest struct {
	URL         *string      `json:"url,omitempty" validate:"omitempty,url,startswith=https://"`
	EventTypes  []string     `json:"event_types,omitempty" validate:"omitempty,min=1"`
	Secret      *string      `json:"secret,omitempty"`
	Description *string      `json:"description,omitempty"`
	RetryConfig *RetryConfig `json:"retry_config,omitempty"`
	Active      *bool        `json:"active,omitempty"`
}

// PublishEventRequest is the request to publish an event
type PublishEventRequest struct {
	EventType      string          `json:"event_type" validate:"required" example:"staff.created"`
	Payload        json.RawMessage `json:"payload" validate:"required" swaggertype:"object"`
	IdempotencyKey *string         `json:"idempotency_key,omitempty" example:"staff-456-creation"`
	Metadata       json.RawMessage `json:"metadata,omitempty" swaggertype:"object"`
}

// WebhookFilter filters webhook list queries
type WebhookFilter struct {
	EventType *string
	Active    *bool
}

// WebhookList is the paginated list of webhooks
type WebhookList struct {
	Data       []*Webhook `json:"data"`
	NextCursor *string    `json:"next_cursor,omitempty"`
	HasMore    bool       `json:"has_more"`
	Limit      int        `json:"limit"`
}

// TestWebhookResult contains the result of a webhook test
type TestWebhookResult struct {
	Success            bool    `json:"success"`
	ResponseStatusCode int     `json:"response_status_code"`
	ResponseBody       *string `json:"response_body,omitempty"`
	ErrorMessage       *string `json:"error_message,omitempty"`
	DurationMs         int     `json:"duration_ms"`
}

// APIResponse is the standard API response envelope
type APIResponse struct {
	Data  interface{}   `json:"data,omitempty"`
	Error *APIError     `json:"error,omitempty"`
	Meta  *ResponseMeta `json:"meta,omitempty"`
}

// APIError represents an error response
type APIError struct {
	Code    string                 `json:"code"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// ResponseMeta contains response metadata
type ResponseMeta struct {
	RequestID string    `json:"request_id"`
	Timestamp time.Time `json:"timestamp"`
}

// HealthCheck represents health check status
type HealthCheck struct {
	Status string          `json:"status"`
	Checks map[string]bool `json:"checks,omitempty"`
}
