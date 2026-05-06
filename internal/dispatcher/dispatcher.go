package dispatcher

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"

	"github.com/SMSONE/notification-system/internal/domain"
	"github.com/SMSONE/notification-system/internal/metrics"
	"github.com/SMSONE/notification-system/internal/storage"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

// Dispatcher handles async event delivery to webhooks
type Dispatcher struct {
	deliveryStore storage.DeliveryStore
	webhookStore  storage.WebhookStore
	eventStore    storage.EventStore
	logger        zerolog.Logger
	queue         chan *domain.Delivery
	numWorkers    int
	httpClient    *http.Client
	stopChan      chan struct{}
}

// NewDispatcher creates a new Dispatcher
func NewDispatcher(
	deliveryStore storage.DeliveryStore,
	webhookStore storage.WebhookStore,
	eventStore storage.EventStore,
	logger zerolog.Logger,
	numWorkers int,
	queueSize int,
) *Dispatcher {
	return &Dispatcher{
		deliveryStore: deliveryStore,
		webhookStore:  webhookStore,
		eventStore:    eventStore,
		logger:        logger,
		queue:         make(chan *domain.Delivery, queueSize),
		numWorkers:    numWorkers,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		stopChan: make(chan struct{}),
	}
}

// Start starts the dispatcher workers
func (d *Dispatcher) Start(ctx context.Context) {
	d.logger.Info().Int("workers", d.numWorkers).Msg("Starting dispatcher workers")

	for i := 0; i < d.numWorkers; i++ {
		go d.worker(ctx, i)
	}

	// Start retry scheduler
	go d.retryScheduler(ctx)
}

// Stop stops the dispatcher
func (d *Dispatcher) Stop() {
	d.logger.Info().Msg("Stopping dispatcher")
	close(d.stopChan)
}

// Enqueue adds a delivery to the queue
func (d *Dispatcher) Enqueue(delivery *domain.Delivery) {
	d.queue <- delivery
	metrics.EventDeliveryQueueSize.Set(float64(len(d.queue)))
}

// worker processes deliveries from the queue
func (d *Dispatcher) worker(ctx context.Context, workerID int) {
	d.logger.Debug().Int("worker_id", workerID).Msg("Worker started")
	metrics.ActiveWorkers.Inc()
	defer metrics.ActiveWorkers.Dec()

	for {
		select {
		case <-ctx.Done():
			d.logger.Debug().Int("worker_id", workerID).Msg("Worker stopped")
			return
		case <-d.stopChan:
			d.logger.Debug().Int("worker_id", workerID).Msg("Worker stopped")
			return
		case delivery := <-d.queue:
			d.processDelivery(ctx, delivery)
			metrics.EventDeliveryQueueSize.Set(float64(len(d.queue)))
		}
	}
}

// processDelivery processes a single delivery
func (d *Dispatcher) processDelivery(ctx context.Context, delivery *domain.Delivery) {
	// Get webhook details
	webhook, err := d.webhookStore.GetByID(ctx, delivery.WebhookID)
	if err != nil {
		d.logger.Error().
			Err(err).
			Str("webhook_id", delivery.WebhookID.String()).
			Msg("Failed to get webhook")
		return
	}

	// Get event details
	event, err := d.eventStore.GetByID(ctx, delivery.EventID)
	if err != nil {
		d.logger.Error().
			Err(err).
			Str("event_id", delivery.EventID.String()).
			Msg("Failed to get event")
		return
	}

	start := time.Now()

	// Build request
	req, err := d.buildRequest(ctx, webhook, event, delivery)
	if err != nil {
		d.handleDeliveryError(ctx, delivery, webhook, event, err, 0)
		return
	}

	// Set timeout from webhook config
	httpClient := &http.Client{
		Timeout: time.Duration(webhook.RetryConfig.TimeoutSeconds) * time.Second,
	}

	// Send request
	resp, err := httpClient.Do(req)
	duration := time.Since(start)
	durationMs := int(duration.Milliseconds())

	if err != nil {
		d.handleDeliveryError(ctx, delivery, webhook, event, err, durationMs)
		return
	}
	defer resp.Body.Close()

	// Read response
	responseBody, _ := io.ReadAll(io.LimitReader(resp.Body, 10*1024)) // Limit to 10KB
	responseBodyStr := string(responseBody)

	// Record metrics
	metrics.WebhookDeliveryDuration.WithLabelValues(webhook.ID.String()).Observe(duration.Seconds())

	// Update delivery based on status code
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		d.handleDeliverySuccess(ctx, delivery, webhook, event, resp.StatusCode, responseBodyStr, durationMs)
	} else {
		d.handleDeliveryFailure(ctx, delivery, webhook, event, resp.StatusCode, responseBodyStr, durationMs)
	}
}

// buildRequest builds the HTTP request for webhook delivery
func (d *Dispatcher) buildRequest(ctx context.Context, webhook *domain.Webhook, event *domain.Event, delivery *domain.Delivery) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, "POST", webhook.URL, bytes.NewReader(event.Payload))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Event-ID", event.ID.String())
	req.Header.Set("X-Event-Type", event.EventType)
	req.Header.Set("X-Delivery-ID", delivery.ID.String())
	req.Header.Set("X-Delivery-Attempt", fmt.Sprintf("%d", delivery.Attempt))

	// Generate signature if secret is provided
	if webhook.Secret != nil && *webhook.Secret != "" {
		signature := generateSignature([]byte(*webhook.Secret), event.Payload)
		req.Header.Set("X-Webhook-Signature", signature)
	}

	// Store request headers
	headersJSON, _ := json.Marshal(req.Header)
	delivery.RequestHeaders = headersJSON
	delivery.RequestBody = event.Payload

	return req, nil
}

// handleDeliverySuccess handles successful delivery
func (d *Dispatcher) handleDeliverySuccess(ctx context.Context, delivery *domain.Delivery, webhook *domain.Webhook, event *domain.Event, statusCode int, responseBody string, durationMs int) {
	now := time.Now()
	delivery.Status = domain.DeliveryStatusSuccess
	delivery.ResponseStatusCode = &statusCode
	delivery.ResponseBody = &responseBody
	delivery.DurationMs = &durationMs
	delivery.DeliveredAt = &now

	if err := d.deliveryStore.Update(ctx, delivery); err != nil {
		d.logger.Error().
			Err(err).
			Str("delivery_id", delivery.ID.String()).
			Msg("Failed to update delivery")
	}

	metrics.WebhookDeliveriesTotal.WithLabelValues(
		webhook.ID.String(),
		event.EventType,
		"success",
	).Inc()

	d.logger.Info().
		Str("webhook_id", webhook.ID.String()).
		Str("event_id", event.ID.String()).
		Str("delivery_id", delivery.ID.String()).
		Int("attempt", delivery.Attempt).
		Int("status_code", statusCode).
		Int("duration_ms", durationMs).
		Msg("Delivery successful")
}

// handleDeliveryFailure handles failed delivery (may retry)
func (d *Dispatcher) handleDeliveryFailure(ctx context.Context, delivery *domain.Delivery, webhook *domain.Webhook, event *domain.Event, statusCode int, responseBody string, durationMs int) {
	delivery.ResponseStatusCode = &statusCode
	delivery.ResponseBody = &responseBody
	delivery.DurationMs = &durationMs

	// Check if should retry
	shouldRetry := d.shouldRetry(statusCode, delivery.Attempt, webhook.RetryConfig.MaxAttempts)

	if shouldRetry {
		// Schedule retry
		nextRetryAt := d.calculateNextRetry(delivery.Attempt, webhook.RetryConfig)
		delivery.Status = domain.DeliveryStatusRetrying
		delivery.NextRetryAt = &nextRetryAt

		metrics.WebhookRetriesTotal.WithLabelValues(
			webhook.ID.String(),
			fmt.Sprintf("%d", delivery.Attempt+1),
		).Inc()

		d.logger.Warn().
			Str("webhook_id", webhook.ID.String()).
			Str("event_id", event.ID.String()).
			Str("delivery_id", delivery.ID.String()).
			Int("attempt", delivery.Attempt).
			Int("status_code", statusCode).
			Time("next_retry", nextRetryAt).
			Msg("Delivery failed, will retry")
	} else {
		// Max retries exceeded
		delivery.Status = domain.DeliveryStatusFailed
		errMsg := fmt.Sprintf("Max retries exceeded. Status code: %d", statusCode)
		delivery.ErrorMessage = &errMsg

		d.logger.Error().
			Str("webhook_id", webhook.ID.String()).
			Str("event_id", event.ID.String()).
			Str("delivery_id", delivery.ID.String()).
			Int("attempt", delivery.Attempt).
			Int("status_code", statusCode).
			Msg("Delivery permanently failed")
	}

	if err := d.deliveryStore.Update(ctx, delivery); err != nil {
		d.logger.Error().
			Err(err).
			Str("delivery_id", delivery.ID.String()).
			Msg("Failed to update delivery")
	}

	metrics.WebhookDeliveriesTotal.WithLabelValues(
		webhook.ID.String(),
		event.EventType,
		string(delivery.Status),
	).Inc()
}

// handleDeliveryError handles network/connection errors
func (d *Dispatcher) handleDeliveryError(ctx context.Context, delivery *domain.Delivery, webhook *domain.Webhook, event *domain.Event, err error, durationMs int) {
	errMsg := err.Error()
	delivery.ErrorMessage = &errMsg
	delivery.DurationMs = &durationMs

	// Always retry on network errors (unless max attempts reached)
	shouldRetry := delivery.Attempt < webhook.RetryConfig.MaxAttempts

	if shouldRetry {
		nextRetryAt := d.calculateNextRetry(delivery.Attempt, webhook.RetryConfig)
		delivery.Status = domain.DeliveryStatusRetrying
		delivery.NextRetryAt = &nextRetryAt

		metrics.WebhookRetriesTotal.WithLabelValues(
			webhook.ID.String(),
			fmt.Sprintf("%d", delivery.Attempt+1),
		).Inc()

		d.logger.Warn().
			Err(err).
			Str("webhook_id", webhook.ID.String()).
			Str("event_id", event.ID.String()).
			Str("delivery_id", delivery.ID.String()).
			Int("attempt", delivery.Attempt).
			Time("next_retry", nextRetryAt).
			Msg("Delivery error, will retry")
	} else {
		delivery.Status = domain.DeliveryStatusFailed

		d.logger.Error().
			Err(err).
			Str("webhook_id", webhook.ID.String()).
			Str("event_id", event.ID.String()).
			Str("delivery_id", delivery.ID.String()).
			Int("attempt", delivery.Attempt).
			Msg("Delivery permanently failed")
	}

	if err := d.deliveryStore.Update(ctx, delivery); err != nil {
		d.logger.Error().
			Err(err).
			Str("delivery_id", delivery.ID.String()).
			Msg("Failed to update delivery")
	}

	metrics.WebhookDeliveriesTotal.WithLabelValues(
		webhook.ID.String(),
		event.EventType,
		string(delivery.Status),
	).Inc()
}

// shouldRetry determines if delivery should be retried based on status code
func (d *Dispatcher) shouldRetry(statusCode int, currentAttempt int, maxAttempts int) bool {
	if currentAttempt >= maxAttempts {
		return false
	}

	// Retry on 5xx errors
	if statusCode >= 500 && statusCode < 600 {
		return true
	}

	// Retry on 408 (Request Timeout) and 429 (Too Many Requests)
	if statusCode == 408 || statusCode == 429 {
		return true
	}

	// Don't retry on 4xx errors (except 408 and 429)
	return false
}

// calculateNextRetry calculates the next retry time with exponential backoff
func (d *Dispatcher) calculateNextRetry(attempt int, config domain.RetryConfig) time.Time {
	delay := float64(config.InitialDelaySeconds) * math.Pow(config.BackoffMultiplier, float64(attempt))
	return time.Now().Add(time.Duration(delay) * time.Second)
}

// retryScheduler periodically checks for deliveries that need to be retried
func (d *Dispatcher) retryScheduler(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-d.stopChan:
			return
		case <-ticker.C:
			d.processRetries(ctx)
		}
	}
}

// processRetries processes deliveries ready for retry
func (d *Dispatcher) processRetries(ctx context.Context) {
	deliveries, err := d.deliveryStore.ListPendingRetries(ctx, 100)
	if err != nil {
		d.logger.Error().Err(err).Msg("Failed to list pending retries")
		return
	}

	for _, delivery := range deliveries {
		// Increment attempt
		delivery.Attempt++
		delivery.Status = domain.DeliveryStatusPending
		delivery.NextRetryAt = nil

		// Enqueue for delivery
		d.Enqueue(delivery)
	}

	if len(deliveries) > 0 {
		d.logger.Info().Int("count", len(deliveries)).Msg("Queued retries for delivery")
	}
}

// generateSignature generates HMAC-SHA256 signature
func generateSignature(secret, payload []byte) string {
	h := hmac.New(sha256.New, secret)
	h.Write(payload)
	return "sha256=" + hex.EncodeToString(h.Sum(nil))
}

// TestWebhook sends a test event to a webhook
func (d *Dispatcher) TestWebhook(ctx context.Context, webhook *domain.Webhook, payload map[string]interface{}) (*domain.TestWebhookResult, error) {
	// Create test payload
	var payloadBytes []byte
	var err error
	if payload != nil {
		payloadBytes, err = json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal payload: %w", err)
		}
	} else {
		payloadBytes = []byte(`{"test": true, "message": "This is a test webhook"}`)
	}

	// Build request
	req, err := http.NewRequestWithContext(ctx, "POST", webhook.URL, bytes.NewReader(payloadBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Event-Type", "test.webhook")
	req.Header.Set("X-Event-ID", uuid.New().String())

	// Generate signature if secret is provided
	if webhook.Secret != nil && *webhook.Secret != "" {
		signature := generateSignature([]byte(*webhook.Secret), payloadBytes)
		req.Header.Set("X-Webhook-Signature", signature)
	}

	// Send request
	httpClient := &http.Client{
		Timeout: time.Duration(webhook.RetryConfig.TimeoutSeconds) * time.Second,
	}

	start := time.Now()
	resp, err := httpClient.Do(req)
	duration := time.Since(start)
	durationMs := int(duration.Milliseconds())

	result := &domain.TestWebhookResult{
		DurationMs: durationMs,
	}

	if err != nil {
		result.Success = false
		errMsg := err.Error()
		result.ErrorMessage = &errMsg
		return result, nil
	}
	defer resp.Body.Close()

	// Read response
	responseBody, _ := io.ReadAll(io.LimitReader(resp.Body, 10*1024))
	responseBodyStr := string(responseBody)
	result.ResponseStatusCode = resp.StatusCode
	result.ResponseBody = &responseBodyStr
	result.Success = resp.StatusCode >= 200 && resp.StatusCode < 300

	return result, nil
}
