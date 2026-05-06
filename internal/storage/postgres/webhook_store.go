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

// WebhookStore implements storage.WebhookStore for PostgreSQL
type WebhookStore struct {
	pool *pgxpool.Pool
}

// NewWebhookStore creates a new WebhookStore
func NewWebhookStore(pool *pgxpool.Pool) *WebhookStore {
	return &WebhookStore{pool: pool}
}

// Create creates a new webhook
func (s *WebhookStore) Create(ctx context.Context, webhook *domain.Webhook) error {
	query := `
		INSERT INTO webhooks (
			id, url, event_types, secret, description, retry_config, active, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	webhook.ID = uuid.New()
	webhook.CreatedAt = time.Now()
	webhook.UpdatedAt = time.Now()

	_, err := s.pool.Exec(ctx, query,
		webhook.ID,
		webhook.URL,
		webhook.EventTypes,
		webhook.Secret,
		webhook.Description,
		webhook.RetryConfig,
		webhook.Active,
		webhook.CreatedAt,
		webhook.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create webhook: %w", err)
	}

	return nil
}

// GetByID retrieves a webhook by ID
func (s *WebhookStore) GetByID(ctx context.Context, id uuid.UUID) (*domain.Webhook, error) {
	query := `
		SELECT id, url, event_types, secret, description, retry_config, active, created_at, updated_at, deleted_at
		FROM webhooks
		WHERE id = $1 AND deleted_at IS NULL
	`

	webhook := &domain.Webhook{}
	err := s.pool.QueryRow(ctx, query, id).Scan(
		&webhook.ID,
		&webhook.URL,
		&webhook.EventTypes,
		&webhook.Secret,
		&webhook.Description,
		&webhook.RetryConfig,
		&webhook.Active,
		&webhook.CreatedAt,
		&webhook.UpdatedAt,
		&webhook.DeletedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("webhook not found")
		}
		return nil, fmt.Errorf("failed to get webhook: %w", err)
	}

	return webhook, nil
}

// List retrieves webhooks with pagination
func (s *WebhookStore) List(ctx context.Context, filter domain.WebhookFilter, cursor *string, limit int) ([]*domain.Webhook, *string, error) {
	query := `
		SELECT id, url, event_types, secret, description, retry_config, active, created_at, updated_at, deleted_at
		FROM webhooks
		WHERE deleted_at IS NULL
	`

	args := []interface{}{}
	argIndex := 1

	// Apply filters
	if filter.EventType != nil {
		query += fmt.Sprintf(" AND $%d = ANY(event_types)", argIndex)
		args = append(args, *filter.EventType)
		argIndex++
	}

	if filter.Active != nil {
		query += fmt.Sprintf(" AND active = $%d", argIndex)
		args = append(args, *filter.Active)
		argIndex++
	}

	// Apply cursor
	if cursor != nil && *cursor != "" {
		cursorID, err := uuid.Parse(*cursor)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid cursor: %w", err)
		}
		query += fmt.Sprintf(" AND id > $%d", argIndex)
		args = append(args, cursorID)
		argIndex++
	}

	// Order and limit
	query += fmt.Sprintf(" ORDER BY id LIMIT $%d", argIndex)
	args = append(args, limit+1) // Fetch one extra to check if there are more

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to list webhooks: %w", err)
	}
	defer rows.Close()

	webhooks := []*domain.Webhook{}
	for rows.Next() {
		webhook := &domain.Webhook{}
		if err := rows.Scan(
			&webhook.ID,
			&webhook.URL,
			&webhook.EventTypes,
			&webhook.Secret,
			&webhook.Description,
			&webhook.RetryConfig,
			&webhook.Active,
			&webhook.CreatedAt,
			&webhook.UpdatedAt,
			&webhook.DeletedAt,
		); err != nil {
			return nil, nil, fmt.Errorf("failed to scan webhook: %w", err)
		}
		webhooks = append(webhooks, webhook)
	}

	// Check for more results
	var nextCursor *string
	if len(webhooks) > limit {
		webhooks = webhooks[:limit]
		lastID := webhooks[len(webhooks)-1].ID.String()
		nextCursor = &lastID
	}

	return webhooks, nextCursor, nil
}

// Update updates a webhook
func (s *WebhookStore) Update(ctx context.Context, webhook *domain.Webhook) error {
	query := `
		UPDATE webhooks
		SET url = $1, event_types = $2, secret = $3, description = $4,
		    retry_config = $5, active = $6, updated_at = $7
		WHERE id = $8 AND deleted_at IS NULL
	`

	webhook.UpdatedAt = time.Now()

	result, err := s.pool.Exec(ctx, query,
		webhook.URL,
		webhook.EventTypes,
		webhook.Secret,
		webhook.Description,
		webhook.RetryConfig,
		webhook.Active,
		webhook.UpdatedAt,
		webhook.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update webhook: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("webhook not found")
	}

	return nil
}

// SoftDelete soft deletes a webhook
func (s *WebhookStore) SoftDelete(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE webhooks
		SET deleted_at = $1, updated_at = $2
		WHERE id = $3 AND deleted_at IS NULL
	`

	now := time.Now()
	result, err := s.pool.Exec(ctx, query, now, now, id)
	if err != nil {
		return fmt.Errorf("failed to delete webhook: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("webhook not found")
	}

	return nil
}

// FindByEventType finds all active webhooks subscribed to an event type
func (s *WebhookStore) FindByEventType(ctx context.Context, eventType string) ([]*domain.Webhook, error) {
	query := `
		SELECT id, url, event_types, secret, description, retry_config, active, created_at, updated_at, deleted_at
		FROM webhooks
		WHERE deleted_at IS NULL
		  AND active = true
		  AND $1 = ANY(event_types)
		ORDER BY created_at
	`

	rows, err := s.pool.Query(ctx, query, eventType)
	if err != nil {
		return nil, fmt.Errorf("failed to find webhooks by event type: %w", err)
	}
	defer rows.Close()

	webhooks := []*domain.Webhook{}
	for rows.Next() {
		webhook := &domain.Webhook{}
		if err := rows.Scan(
			&webhook.ID,
			&webhook.URL,
			&webhook.EventTypes,
			&webhook.Secret,
			&webhook.Description,
			&webhook.RetryConfig,
			&webhook.Active,
			&webhook.CreatedAt,
			&webhook.UpdatedAt,
			&webhook.DeletedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan webhook: %w", err)
		}
		webhooks = append(webhooks, webhook)
	}

	return webhooks, nil
}
