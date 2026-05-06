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

// DeliveryStore implements storage.DeliveryStore for PostgreSQL
type DeliveryStore struct {
	pool *pgxpool.Pool
}

// NewDeliveryStore creates a new DeliveryStore
func NewDeliveryStore(pool *pgxpool.Pool) *DeliveryStore {
	return &DeliveryStore{pool: pool}
}

// Create creates a new delivery
func (s *DeliveryStore) Create(ctx context.Context, delivery *domain.Delivery) error {
	query := `
		INSERT INTO deliveries (
			id, event_id, webhook_id, attempt, status, request_headers, request_body,
			response_status_code, response_headers, response_body, error_message,
			duration_ms, next_retry_at, delivered_at, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
	`

	delivery.ID = uuid.New()
	delivery.CreatedAt = time.Now()
	delivery.UpdatedAt = time.Now()

	_, err := s.pool.Exec(ctx, query,
		delivery.ID,
		delivery.EventID,
		delivery.WebhookID,
		delivery.Attempt,
		delivery.Status,
		delivery.RequestHeaders,
		delivery.RequestBody,
		delivery.ResponseStatusCode,
		delivery.ResponseHeaders,
		delivery.ResponseBody,
		delivery.ErrorMessage,
		delivery.DurationMs,
		delivery.NextRetryAt,
		delivery.DeliveredAt,
		delivery.CreatedAt,
		delivery.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create delivery: %w", err)
	}

	return nil
}

// Update updates a delivery
func (s *DeliveryStore) Update(ctx context.Context, delivery *domain.Delivery) error {
	query := `
		UPDATE deliveries
		SET status = $1, response_status_code = $2, response_headers = $3,
		    response_body = $4, error_message = $5, duration_ms = $6,
		    next_retry_at = $7, delivered_at = $8, updated_at = $9
		WHERE id = $10
	`

	delivery.UpdatedAt = time.Now()

	result, err := s.pool.Exec(ctx, query,
		delivery.Status,
		delivery.ResponseStatusCode,
		delivery.ResponseHeaders,
		delivery.ResponseBody,
		delivery.ErrorMessage,
		delivery.DurationMs,
		delivery.NextRetryAt,
		delivery.DeliveredAt,
		delivery.UpdatedAt,
		delivery.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update delivery: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("delivery not found")
	}

	return nil
}

// GetByID retrieves a delivery by ID
func (s *DeliveryStore) GetByID(ctx context.Context, id uuid.UUID) (*domain.Delivery, error) {
	query := `
		SELECT id, event_id, webhook_id, attempt, status, request_headers, request_body,
		       response_status_code, response_headers, response_body, error_message,
		       duration_ms, next_retry_at, delivered_at, created_at, updated_at
		FROM deliveries
		WHERE id = $1
	`

	delivery := &domain.Delivery{}
	err := s.pool.QueryRow(ctx, query, id).Scan(
		&delivery.ID,
		&delivery.EventID,
		&delivery.WebhookID,
		&delivery.Attempt,
		&delivery.Status,
		&delivery.RequestHeaders,
		&delivery.RequestBody,
		&delivery.ResponseStatusCode,
		&delivery.ResponseHeaders,
		&delivery.ResponseBody,
		&delivery.ErrorMessage,
		&delivery.DurationMs,
		&delivery.NextRetryAt,
		&delivery.DeliveredAt,
		&delivery.CreatedAt,
		&delivery.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("delivery not found")
		}
		return nil, fmt.Errorf("failed to get delivery: %w", err)
	}

	return delivery, nil
}

// ListByEventID retrieves all deliveries for an event
func (s *DeliveryStore) ListByEventID(ctx context.Context, eventID uuid.UUID) ([]*domain.Delivery, error) {
	query := `
		SELECT id, event_id, webhook_id, attempt, status, request_headers, request_body,
		       response_status_code, response_headers, response_body, error_message,
		       duration_ms, next_retry_at, delivered_at, created_at, updated_at
		FROM deliveries
		WHERE event_id = $1
		ORDER BY attempt, created_at
	`

	rows, err := s.pool.Query(ctx, query, eventID)
	if err != nil {
		return nil, fmt.Errorf("failed to list deliveries by event: %w", err)
	}
	defer rows.Close()

	deliveries := []*domain.Delivery{}
	for rows.Next() {
		delivery := &domain.Delivery{}
		if err := rows.Scan(
			&delivery.ID,
			&delivery.EventID,
			&delivery.WebhookID,
			&delivery.Attempt,
			&delivery.Status,
			&delivery.RequestHeaders,
			&delivery.RequestBody,
			&delivery.ResponseStatusCode,
			&delivery.ResponseHeaders,
			&delivery.ResponseBody,
			&delivery.ErrorMessage,
			&delivery.DurationMs,
			&delivery.NextRetryAt,
			&delivery.DeliveredAt,
			&delivery.CreatedAt,
			&delivery.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan delivery: %w", err)
		}
		deliveries = append(deliveries, delivery)
	}

	return deliveries, nil
}

// ListPendingRetries retrieves deliveries that need to be retried
func (s *DeliveryStore) ListPendingRetries(ctx context.Context, limit int) ([]*domain.Delivery, error) {
	query := `
		SELECT id, event_id, webhook_id, attempt, status, request_headers, request_body,
		       response_status_code, response_headers, response_body, error_message,
		       duration_ms, next_retry_at, delivered_at, created_at, updated_at
		FROM deliveries
		WHERE status = 'retrying' AND next_retry_at <= NOW()
		ORDER BY next_retry_at
		LIMIT $1
	`

	rows, err := s.pool.Query(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list pending retries: %w", err)
	}
	defer rows.Close()

	deliveries := []*domain.Delivery{}
	for rows.Next() {
		delivery := &domain.Delivery{}
		if err := rows.Scan(
			&delivery.ID,
			&delivery.EventID,
			&delivery.WebhookID,
			&delivery.Attempt,
			&delivery.Status,
			&delivery.RequestHeaders,
			&delivery.RequestBody,
			&delivery.ResponseStatusCode,
			&delivery.ResponseHeaders,
			&delivery.ResponseBody,
			&delivery.ErrorMessage,
			&delivery.DurationMs,
			&delivery.NextRetryAt,
			&delivery.DeliveredAt,
			&delivery.CreatedAt,
			&delivery.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan delivery: %w", err)
		}
		deliveries = append(deliveries, delivery)
	}

	return deliveries, nil
}
