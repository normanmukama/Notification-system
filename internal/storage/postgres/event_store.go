package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/SMSONE/notification-system/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// EventStore implements storage.EventStore for PostgreSQL
type EventStore struct {
	pool *pgxpool.Pool
}

// NewEventStore creates a new EventStore
func NewEventStore(pool *pgxpool.Pool) *EventStore {
	return &EventStore{pool: pool}
}

// Create creates a new event
func (s *EventStore) Create(ctx context.Context, event *domain.Event) error {
	query := `
		INSERT INTO events (id, event_type, payload, idempotency_key, metadata, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	event.ID = uuid.New()
	event.CreatedAt = time.Now()

	_, err := s.pool.Exec(ctx, query,
		event.ID,
		event.EventType,
		event.Payload,
		event.IdempotencyKey,
		event.Metadata,
		event.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create event: %w", err)
	}

	return nil
}

// GetByID retrieves an event by ID
func (s *EventStore) GetByID(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	query := `
		SELECT id, event_type, payload, idempotency_key, metadata, created_at
		FROM events
		WHERE id = $1
	`

	event := &domain.Event{}
	err := s.pool.QueryRow(ctx, query, id).Scan(
		&event.ID,
		&event.EventType,
		&event.Payload,
		&event.IdempotencyKey,
		&event.Metadata,
		&event.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("event not found")
		}
		return nil, fmt.Errorf("failed to get event: %w", err)
	}

	return event, nil
}

// GetByIdempotencyKey retrieves an event by idempotency key
func (s *EventStore) GetByIdempotencyKey(ctx context.Context, key string) (*domain.Event, error) {
	query := `
		SELECT id, event_type, payload, idempotency_key, metadata, created_at
		FROM events
		WHERE idempotency_key = $1
	`

	event := &domain.Event{}
	err := s.pool.QueryRow(ctx, query, key).Scan(
		&event.ID,
		&event.EventType,
		&event.Payload,
		&event.IdempotencyKey,
		&event.Metadata,
		&event.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil // No duplicate found
		}
		return nil, fmt.Errorf("failed to get event by idempotency key: %w", err)
	}

	return event, nil
}
