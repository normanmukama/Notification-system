package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/SMSONE/notification-system/internal/domain"
	"github.com/SMSONE/notification-system/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

// WebhookHandler handles webhook HTTP requests
type WebhookHandler struct {
	service *service.WebhookService
	logger  zerolog.Logger
}

// NewWebhookHandler creates a new WebhookHandler
func NewWebhookHandler(service *service.WebhookService, logger zerolog.Logger) *WebhookHandler {
	return &WebhookHandler{
		service: service,
		logger:  logger,
	}
}

// Create handles POST /api/v1/webhooks
//
//	@Summary		Create webhook subscription
//	@Description	Register a new webhook to receive event notifications
//	@Description	Subscribe your application to receive HTTP POST notifications when specific events occur
//	@Description
//	@Description	**What is a webhook?**
//	@Description	A webhook is like a phone number - you register it once, and the system calls it whenever something happens.
//	@Description
//	@Description	**Example 1 - HR System subscribes to staff events:**
//	@Description	{
//	@Description	  "url": "https://hr-system.com/api/webhooks/staff",
//	@Description	  "event_types": ["staff.created", "staff.updated", "staff.deleted"],
//	@Description	  "description": "HR System webhook for staff lifecycle events",
//	@Description	  "secret": "hr-secret-key-123",
//	@Description	  "active": true
//	@Description	}
//	@Description
//	@Description	**Example 2 - Email service subscribes to user events:**
//	@Description	{
//	@Description	  "url": "https://email-service.com/webhooks/notifications",
//	@Description	  "event_types": ["user.registered", "user.verified"],
//	@Description	  "description": "Email notification service"
//	@Description	}
//	@Description
//	@Description	**Example 3 - Payroll system with custom retry config:**
//	@Description	{
//	@Description	  "url": "https://payroll.company.com/api/webhooks",
//	@Description	  "event_types": ["staff.created"],
//	@Description	  "description": "Payroll system - new employee onboarding",
//	@Description	  "retry_config": {
//	@Description	    "max_attempts": 3,
//	@Description	    "initial_delay_seconds": 30,
//	@Description	    "backoff_multiplier": 2.0,
//	@Description	    "timeout_seconds": 45
//	@Description	  }
//	@Description	}
//	@Description
//	@Description	**Notes:**
//	@Description	- URL must use HTTPS for security
//	@Description	- Subscribe to one or multiple event types
//	@Description	- Secret is used to sign webhook payloads (HMAC-SHA256) for verification
//	@Description	- Default retry config: 5 attempts, 60s initial delay, 2x backoff, 30s timeout
//	@Description	- Set active=false to temporarily pause notifications without deleting webhook
//	@Tags			webhooks
//	@Accept			json
//	@Produce		json
//	@Param			request	body		domain.CreateWebhookRequest	true	"Webhook creation request"
//	@Success		201		{object}	domain.APIResponse{data=domain.Webhook}	"Webhook created successfully"
//	@Failure		400		{object}	domain.APIResponse{error=domain.APIError}	"Invalid request body or validation error"
//	@Failure		500		{object}	domain.APIResponse{error=domain.APIError}	"Internal server error"
//	@Router			/webhooks [post]
func (h *WebhookHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateWebhookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body", nil)
		return
	}
	//
	//	@Summary		Get webhook
	//	@Description	Get details of a specific webhook by ID
	//	@Tags			webhooks
	//	@Produce		json
	//	@Param			id	path		string	true	"Webhook ID"
	//	@Success		200	{object}	domain.APIResponse{data=domain.Webhook}
	//	@Failure		400	{object}	domain.APIResponse{error=domain.APIError}
	//	@Failure		404	{object}	domain.APIResponse{error=domain.APIError}
	//	@Router			/webhooks/{id} [get]

	webhook, err := h.service.Create(r.Context(), req)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "CREATION_FAILED", err.Error(), nil)
		return
	}

	h.respondSuccess(w, r, http.StatusCreated, webhook)
}

// Get handles GET /api/v1/webhooks/:id
//
//	@Summary		Get webhook
//	@Description	Get details of a specific webhook by ID
//	@Tags			webhooks
//	@Produce		json
//	@Param			id	path		string	true	"Webhook ID"
//	@Success		200	{object}	domain.APIResponse{data=domain.Webhook}
//	@Failure		400	{object}	domain.APIResponse{error=domain.APIError}
//	@Failure		404	{object}	domain.APIResponse{error=domain.APIError}
//	@Router			/webhooks/{id} [get]
func (h *WebhookHandler) Get(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "INVALID_ID", "Invalid webhook ID", nil)
		return
	}

	webhook, err := h.service.Get(r.Context(), id)
	if err != nil {
		h.respondError(w, r, http.StatusNotFound, "NOT_FOUND", "Webhook not found", nil)
		return
	}

	h.respondSuccess(w, r, http.StatusOK, webhook)
}

// List handles GET /api/v1/webhooks
//
//	@Summary		List webhooks
//	@Description	List all webhook subscriptions with pagination and filtering
//	@Tags			webhooks
//	@Produce		json
//	@Param			cursor		query		string	false	"Pagination cursor"
//	@Param			limit		query		int		false	"Number of results per page (default 20, max 100)"
//	@Param			event_type	query		string	false	"Filter by event type"
//	@Param			active		query		bool	false	"Filter by active status"
//	@Success		200			{object}	domain.APIResponse{data=domain.WebhookList}
//	@Failure		500			{object}	domain.APIResponse{error=domain.APIError}
//	@Router			/webhooks [get]
func (h *WebhookHandler) List(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	cursor := r.URL.Query().Get("cursor")
	limitStr := r.URL.Query().Get("limit")
	eventType := r.URL.Query().Get("event_type")
	activeStr := r.URL.Query().Get("active")

	limit := 20
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	filter := domain.WebhookFilter{}
	if eventType != "" {
		filter.EventType = &eventType
	}
	if activeStr != "" {
		active := activeStr == "true"
		filter.Active = &active
	}

	var cursorPtr *string
	if cursor != "" {
		cursorPtr = &cursor
	}

	list, err := h.service.List(r.Context(), filter, cursorPtr, limit)
	if err != nil {
		h.respondError(w, r, http.StatusInternalServerError, "LIST_FAILED", err.Error(), nil)
		return
	}

	h.respondSuccess(w, r, http.StatusOK, list)
}

// Update handles PUT /api/v1/webhooks/:id
//
//	@Summary		Update webhook
//	@Description	Update an existing webhook subscription
//	@Tags			webhooks
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string							true	"Webhook ID"
//	@Param			request	body		domain.UpdateWebhookRequest		true	"Webhook update request"
//	@Success		200		{object}	domain.APIResponse{data=domain.Webhook}
//	@Failure		400		{object}	domain.APIResponse{error=domain.APIError}
//	@Failure		404		{object}	domain.APIResponse{error=domain.APIError}
//	@Router			/webhooks/{id} [put]
func (h *WebhookHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "INVALID_ID", "Invalid webhook ID", nil)
		return
	}

	var req domain.UpdateWebhookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body", nil)
		return
	}

	webhook, err := h.service.Update(r.Context(), id, req)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "UPDATE_FAILED", err.Error(), nil)
		return
	}

	h.respondSuccess(w, r, http.StatusOK, webhook)
}

// Delete handles DELETE /api/v1/webhooks/:id
//
//	@Summary		Delete webhook
//	@Description	Soft delete a webhook subscription
//	@Tags			webhooks
//	@Param			id	path	string	true	"Webhook ID"
//	@Success		204	"No Content"
//	@Failure		400	{object}	domain.APIResponse{error=domain.APIError}
//	@Failure		404	{object}	domain.APIResponse{error=domain.APIError}
//	@Router			/webhooks/{id} [delete]
func (h *WebhookHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "INVALID_ID", "Invalid webhook ID", nil)
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		h.respondError(w, r, http.StatusNotFound, "DELETE_FAILED", err.Error(), nil)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Test handles POST /api/v1/webhooks/:id/test
//
//	@Summary		Test webhook
//	@Description	Send a test event to a webhook to validate the endpoint
//	@Tags			webhooks
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string					true	"Webhook ID"
//	@Param			payload	body		map[string]interface{}	false	"Test payload (optional)"
//	@Success		200		{object}	domain.APIResponse{data=domain.TestWebhookResult}
//	@Failure		400		{object}	domain.APIResponse{error=domain.APIError}
//	@Router			/webhooks/{id}/test [post]
func (h *WebhookHandler) Test(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "INVALID_ID", "Invalid webhook ID", nil)
		return
	}

	var payload map[string]interface{}
	if r.Body != nil {
		json.NewDecoder(r.Body).Decode(&payload)
	}

	result, err := h.service.Test(r.Context(), id, payload)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "TEST_FAILED", err.Error(), nil)
		return
	}

	h.respondSuccess(w, r, http.StatusOK, result)
}

func (h *WebhookHandler) respondSuccess(w http.ResponseWriter, r *http.Request, status int, data interface{}) {
	response := domain.APIResponse{
		Data: data,
		Meta: &domain.ResponseMeta{
			RequestID: getRequestID(r),
			Timestamp: time.Now(),
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(response)
}

func (h *WebhookHandler) respondError(w http.ResponseWriter, r *http.Request, status int, code, message string, details map[string]interface{}) {
	response := domain.APIResponse{
		Error: &domain.APIError{
			Code:    code,
			Message: message,
			Details: details,
		},
		Meta: &domain.ResponseMeta{
			RequestID: getRequestID(r),
			Timestamp: time.Now(),
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(response)
}

func getRequestID(r *http.Request) string {
	if id := r.Context().Value("request_id"); id != nil {
		return id.(string)
	}
	return ""
}
