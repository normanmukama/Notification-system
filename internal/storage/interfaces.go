package storage

import (
	"context"

	"github.com/SMSONE/notification-system/internal/domain"
	"github.com/google/uuid"
)

// WebhookStore defines the interface for webhook storage operations
type WebhookStore interface {
	Create(ctx context.Context, webhook *domain.Webhook) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Webhook, error)
	List(ctx context.Context, filter domain.WebhookFilter, cursor *string, limit int) ([]*domain.Webhook, *string, error)
	Update(ctx context.Context, webhook *domain.Webhook) error
	SoftDelete(ctx context.Context, id uuid.UUID) error
	FindByEventType(ctx context.Context, eventType string) ([]*domain.Webhook, error)
}

// EventStore defines the interface for event storage operations
type EventStore interface {
	Create(ctx context.Context, event *domain.Event) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Event, error)
	GetByIdempotencyKey(ctx context.Context, key string) (*domain.Event, error)
}

// DeliveryStore defines the interface for delivery storage operations
type DeliveryStore interface {
	Create(ctx context.Context, delivery *domain.Delivery) error
	Update(ctx context.Context, delivery *domain.Delivery) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Delivery, error)
	ListByEventID(ctx context.Context, eventID uuid.UUID) ([]*domain.Delivery, error)
	ListPendingRetries(ctx context.Context, limit int) ([]*domain.Delivery, error)
}
