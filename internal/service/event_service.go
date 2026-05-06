package service

import (
	"context"
	"fmt"

	"github.com/SMSONE/notification-system/internal/dispatcher"
	"github.com/SMSONE/notification-system/internal/domain"
	"github.com/SMSONE/notification-system/internal/metrics"
	"github.com/SMSONE/notification-system/internal/storage"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

// EventService handles event business logic
type EventService struct {
	eventStore    storage.EventStore
	webhookStore  storage.WebhookStore
	deliveryStore storage.DeliveryStore
	dispatcher    *dispatcher.Dispatcher
	validator     *validator.Validate
	logger        zerolog.Logger
}

// NewEventService creates a new EventService
func NewEventService(
	eventStore storage.EventStore,
	webhookStore storage.WebhookStore,
	deliveryStore storage.DeliveryStore,
	dispatcher *dispatcher.Dispatcher,
	validator *validator.Validate,
	logger zerolog.Logger,
) *EventService {
	return &EventService{
		eventStore:    eventStore,
		webhookStore:  webhookStore,
		deliveryStore: deliveryStore,
		dispatcher:    dispatcher,
		validator:     validator,
		logger:        logger,
	}
}

// Publish publishes an event and dispatches to webhooks
func (s *EventService) Publish(ctx context.Context, req domain.PublishEventRequest) (*domain.Event, error) {
	// Validate request
	if err := s.validator.Struct(req); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Check idempotency
	if req.IdempotencyKey != nil {
		existing, err := s.eventStore.GetByIdempotencyKey(ctx, *req.IdempotencyKey)
		if err != nil {
			return nil, fmt.Errorf("failed to check idempotency: %w", err)
		}
		if existing != nil {
			s.logger.Info().
				Str("event_id", existing.ID.String()).
				Str("idempotency_key", *req.IdempotencyKey).
				Msg("Event already exists (idempotency)")
			return existing, nil
		}
	}

	// Create event
	event := &domain.Event{
		EventType:      req.EventType,
		Payload:        req.Payload,
		IdempotencyKey: req.IdempotencyKey,
		Metadata:       req.Metadata,
	}

	if err := s.eventStore.Create(ctx, event); err != nil {
		return nil, fmt.Errorf("failed to create event: %w", err)
	}

	// Record metric
	metrics.EventsPublishedTotal.WithLabelValues(event.EventType).Inc()

	s.logger.Info().
		Str("event_id", event.ID.String()).
		Str("event_type", event.EventType).
		Msg("Event published")

	// Find matching webhooks
	webhooks, err := s.webhookStore.FindByEventType(ctx, event.EventType)
	if err != nil {
		s.logger.Error().
			Err(err).
			Str("event_id", event.ID.String()).
			Msg("Failed to find webhooks for event")
		return event, nil // Return event even if webhook lookup fails
	}

	// Create deliveries for each webhook
	for _, webhook := range webhooks {
		delivery := &domain.Delivery{
			EventID:   event.ID,
			WebhookID: webhook.ID,
			Attempt:   1,
			Status:    domain.DeliveryStatusPending,
		}

		if err := s.deliveryStore.Create(ctx, delivery); err != nil {
			s.logger.Error().
				Err(err).
				Str("event_id", event.ID.String()).
				Str("webhook_id", webhook.ID.String()).
				Msg("Failed to create delivery")
			continue
		}

		// Enqueue for async delivery
		s.dispatcher.Enqueue(delivery)

		s.logger.Debug().
			Str("delivery_id", delivery.ID.String()).
			Str("event_id", event.ID.String()).
			Str("webhook_id", webhook.ID.String()).
			Msg("Delivery queued")
	}

	s.logger.Info().
		Str("event_id", event.ID.String()).
		Int("webhook_count", len(webhooks)).
		Msg("Event dispatched to webhooks")

	return event, nil
}

// GetDeliveries retrieves all delivery attempts for an event
func (s *EventService) GetDeliveries(ctx context.Context, eventID uuid.UUID) ([]*domain.Delivery, error) {
	// Check if event exists
	_, err := s.eventStore.GetByID(ctx, eventID)
	if err != nil {
		return nil, fmt.Errorf("event not found: %w", err)
	}

	// Get deliveries
	deliveries, err := s.deliveryStore.ListByEventID(ctx, eventID)
	if err != nil {
		return nil, fmt.Errorf("failed to get deliveries: %w", err)
	}

	return deliveries, nil
}
