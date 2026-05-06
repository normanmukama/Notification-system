package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/SMSONE/notification-system/internal/domain"
	"github.com/rs/zerolog"
)

// HealthHandler handles health check requests
type HealthHandler struct {
	dbPing    func(context.Context) error
	redisPing func(context.Context) error
	logger    zerolog.Logger
}

// NewHealthHandler creates a new HealthHandler
func NewHealthHandler(
	dbPing func(context.Context) error,
	redisPing func(context.Context) error,
	logger zerolog.Logger,
) *HealthHandler {
	return &HealthHandler{
		dbPing:    dbPing,
		redisPing: redisPing,
		logger:    logger,
	}
}

// Liveness handles GET /health/live
//
//	@Summary		Liveness check
//	@Description	Check if the service is running
//	@Tags			health
//	@Produce		json
//	@Success		200	{object}	domain.HealthCheck
//	@Router			/health/live [get]
func (h *HealthHandler) Liveness(w http.ResponseWriter, r *http.Request) {
	response := domain.HealthCheck{
		Status: "alive",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// Readiness handles GET /health/ready
//
//	@Summary		Readiness check
//	@Description	Check if the service is ready to accept requests (checks database and Redis connectivity)
//	@Tags			health
//	@Produce		json
//	@Success		200	{object}	domain.HealthCheck
//	@Failure		503	{object}	domain.HealthCheck
//	@Router			/health/ready [get]
func (h *HealthHandler) Readiness(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	checks := make(map[string]bool)
	allHealthy := true

	// Check database
	if err := h.dbPing(ctx); err != nil {
		checks["database"] = false
		allHealthy = false
		h.logger.Error().Err(err).Msg("Database health check failed")
	} else {
		checks["database"] = true
	}

	// Check Redis (if configured)
	if h.redisPing != nil {
		if err := h.redisPing(ctx); err != nil {
			checks["redis"] = false
			// Redis is optional, don't mark as unhealthy
			h.logger.Warn().Err(err).Msg("Redis health check failed")
		} else {
			checks["redis"] = true
		}
	}

	status := "ready"
	statusCode := http.StatusOK
	if !allHealthy {
		status = "not_ready"
		statusCode = http.StatusServiceUnavailable
	}

	response := domain.HealthCheck{
		Status: status,
		Checks: checks,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}

// Metrics handles GET /metrics
//
//	@Summary		Prometheus metrics
//	@Description	Get Prometheus metrics for monitoring and observability. Returns metrics in Prometheus text format.
//	@Description
//	@Description	**Available Metrics:**
//	@Description	- `http_requests_total` - Total HTTP requests by method, path, status
//	@Description	- `http_request_duration_seconds` - HTTP request latency histogram
//	@Description	- `http_response_size_bytes` - HTTP response size histogram
//	@Description	- `webhook_deliveries_total` - Webhook deliveries by status
//	@Description	- `webhook_delivery_duration_seconds` - Webhook delivery latency
//	@Description	- `webhook_retries_total` - Webhook retry attempts
//	@Description	- `events_published_total` - Total events published
//	@Description	- `event_delivery_queue_size` - Events in delivery queue
//	@Description	- `dispatcher_active_workers` - Number of active dispatcher workers
//	@Tags			monitoring
//	@Produce		plain
//	@Success		200	{string}	string	"Prometheus metrics in text format"
//	@Router			/metrics [get]
func (h *HealthHandler) Metrics(w http.ResponseWriter, r *http.Request) {
	// This is just for documentation - actual handler is promhttp.Handler()
}
