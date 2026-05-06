package service

import (
	"context"
	"fmt"

	"github.com/SMSONE/notification-system/internal/dispatcher"
	"github.com/SMSONE/notification-system/internal/domain"
	"github.com/SMSONE/notification-system/internal/storage"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

// WebhookService handles webhook business logic
type WebhookService struct {
	webhookStore storage.WebhookStore
	dispatcher   *dispatcher.Dispatcher
	validator    *validator.Validate
	logger       zerolog.Logger
}

// NewWebhookService creates a new WebhookService
func NewWebhookService(
	webhookStore storage.WebhookStore,
	dispatcher *dispatcher.Dispatcher,
	validator *validator.Validate,
	logger zerolog.Logger,
) *WebhookService {
	return &WebhookService{
		webhookStore: webhookStore,
		dispatcher:   dispatcher,
		validator:    validator,
		logger:       logger,
	}
}

// Create creates a new webhook
func (s *WebhookService) Create(ctx context.Context, req domain.CreateWebhookRequest) (*domain.Webhook, error) {
	// Validate request
	if err := s.validator.Struct(req); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Set defaults
	if req.Active == nil {
		active := true
		req.Active = &active
	}

	// Set default retry config if not provided
	retryConfig := domain.RetryConfig{
		MaxAttempts:         5,
		InitialDelaySeconds: 60,
		BackoffMultiplier:   2.0,
		TimeoutSeconds:      30,
	}
	if req.RetryConfig != nil {
		retryConfig = *req.RetryConfig
	}

	// Build webhook
	webhook := &domain.Webhook{
		URL:         req.URL,
		EventTypes:  req.EventTypes,
		Secret:      req.Secret,
		Description: req.Description,
		RetryConfig: retryConfig,
		Active:      *req.Active,
	}

	// Create in storage
	if err := s.webhookStore.Create(ctx, webhook); err != nil {
		return nil, fmt.Errorf("failed to create webhook: %w", err)
	}

	s.logger.Info().
		Str("webhook_id", webhook.ID.String()).
		Str("url", webhook.URL).
		Strs("event_types", webhook.EventTypes).
		Msg("Webhook created")

	return webhook, nil
}

// Get retrieves a webhook by ID
func (s *WebhookService) Get(ctx context.Context, id uuid.UUID) (*domain.Webhook, error) {
	webhook, err := s.webhookStore.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("webhook not found: %w", err)
	}

	return webhook, nil
}

// List retrieves webhooks with pagination
func (s *WebhookService) List(ctx context.Context, filter domain.WebhookFilter, cursor *string, limit int) (*domain.WebhookList, error) {
	if limit <= 0 || limit > 100 {
		limit = 20 // Default
	}

	webhooks, nextCursor, err := s.webhookStore.List(ctx, filter, cursor, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list webhooks: %w", err)
	}

	return &domain.WebhookList{
		Data:       webhooks,
		NextCursor: nextCursor,
		HasMore:    nextCursor != nil,
		Limit:      limit,
	}, nil
}

// Update updates a webhook
func (s *WebhookService) Update(ctx context.Context, id uuid.UUID, req domain.UpdateWebhookRequest) (*domain.Webhook, error) {
	// Validate request
	if err := s.validator.Struct(req); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Get existing webhook
	webhook, err := s.webhookStore.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("webhook not found: %w", err)
	}

	// Apply updates
	if req.URL != nil {
		webhook.URL = *req.URL
	}
	if req.EventTypes != nil {
		webhook.EventTypes = req.EventTypes
	}
	if req.Secret != nil {
		webhook.Secret = req.Secret
	}
	if req.Description != nil {
		webhook.Description = req.Description
	}
	if req.RetryConfig != nil {
		webhook.RetryConfig = *req.RetryConfig
	}
	if req.Active != nil {
		webhook.Active = *req.Active
	}

	// Update in storage
	if err := s.webhookStore.Update(ctx, webhook); err != nil {
		return nil, fmt.Errorf("failed to update webhook: %w", err)
	}

	s.logger.Info().
		Str("webhook_id", webhook.ID.String()).
		Msg("Webhook updated")

	return webhook, nil
}

// Delete soft deletes a webhook
func (s *WebhookService) Delete(ctx context.Context, id uuid.UUID) error {
	// Check if webhook exists
	_, err := s.webhookStore.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("webhook not found: %w", err)
	}

	// Soft delete
	if err := s.webhookStore.SoftDelete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete webhook: %w", err)
	}

	s.logger.Info().
		Str("webhook_id", id.String()).
		Msg("Webhook deleted")

	return nil
}

// Test tests a webhook by sending a test event
func (s *WebhookService) Test(ctx context.Context, id uuid.UUID, payload map[string]interface{}) (*domain.TestWebhookResult, error) {
	// Get webhook
	webhook, err := s.webhookStore.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("webhook not found: %w", err)
	}

	// Test webhook
	result, err := s.dispatcher.TestWebhook(ctx, webhook, payload)
	if err != nil {
		return nil, fmt.Errorf("failed to test webhook: %w", err)
	}

	s.logger.Info().
		Str("webhook_id", webhook.ID.String()).
		Bool("success", result.Success).
		Int("status_code", result.ResponseStatusCode).
		Msg("Webhook tested")

	return result, nil
}
