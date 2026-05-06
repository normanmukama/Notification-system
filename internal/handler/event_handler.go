package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/SMSONE/notification-system/internal/domain"
	"github.com/SMSONE/notification-system/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

// EventHandler handles event HTTP requests
type EventHandler struct {
	service *service.EventService
	logger  zerolog.Logger
}

// NewEventHandler creates a new EventHandler
func NewEventHandler(service *service.EventService, logger zerolog.Logger) *EventHandler {
	return &EventHandler{
		service: service,
		logger:  logger,
	}
}

// Publish handles POST /api/v1/events
//
//	@Summary		Publish event
//	@Description	Publish an event to be delivered to all matching webhooks
//	@Description	The event will be saved and asynchronously delivered to all webhooks subscribed to the event_type
//	@Description	Returns 202 Accepted immediately while delivery happens in the background
//	@Description
//	@Description	Example - Staff Created Event:
//	@Description	{
//	@Description	  "event_type": "staff.created",
//	@Description	  "idempotency_key": "staff-456-creation",
//	@Description	  "metadata": {"source": "school-management", "user_id": "admin-123"},
//	@Description	  "payload": {"staff_id": 456, "name": "Jane Smith", "email": "jane@school.com", "position": "Math Teacher"}
//	@Description	}
//	@Description
//	@Description	Example - Order Placed Event:
//	@Description	{
//	@Description	  "event_type": "order.placed",
//	@Description	  "idempotency_key": "order-789-placed",
//	@Description	  "payload": {"order_id": 789, "customer_id": 123, "total_amount": 299.99, "currency": "USD"}
//	@Description	}
//	@Description
//	@Description	Example - User Registration:
//	@Description	{
//	@Description	  "event_type": "user.registered",
//	@Description	  "payload": {"user_id": 555, "email": "john@example.com", "username": "johndoe"}
//	@Description	}
//	@Tags			events
//	@Accept			json
//	@Produce		json
//	@Param			request	body		domain.PublishEventRequest	true	"Event publish request"	SchemaExample({"event_type": "staff.created", "idempotency_key": "staff-456", "metadata": {"source": "school-system"}, "payload": {"staff_id": 456, "name": "Jane Smith", "email": "jane@school.com", "position": "Teacher"}})
//	@Success		202		{object}	domain.APIResponse{data=domain.Event}	"Event accepted for delivery"
//	@Failure		400		{object}	domain.APIResponse{error=domain.APIError}	"Invalid request body or validation error"
//	@Failure		409		{object}	domain.APIResponse{error=domain.APIError}	"Duplicate idempotency key"
//	@Router			/events [post]
func (h *EventHandler) Publish(w http.ResponseWriter, r *http.Request) {
	var req domain.PublishEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body", nil)
		return
	}
	//
	//	@Summary		Get event deliveries
	//	@Description	Get all delivery attempts for a specific event
	//	@Tags			events
	//	@Produce		json
	//	@Param			id	path		string	true	"Event ID"
	//	@Success		200	{object}	domain.APIResponse{data=[]domain.Delivery}
	//	@Failure		400	{object}	domain.APIResponse{error=domain.APIError}
	//	@Failure		404	{object}	domain.APIResponse{error=domain.APIError}
	//	@Router			/events/{id}/deliveries [get]

	event, err := h.service.Publish(r.Context(), req)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "PUBLISH_FAILED", err.Error(), nil)
		return
	}

	h.respondSuccess(w, r, http.StatusAccepted, event)
}

// GetDeliveries handles GET /api/v1/events/:id/deliveries
//
//	@Summary		Get event deliveries
//	@Description	Get all delivery attempts for a specific event. Shows webhook delivery status, responses, retry information, and errors.
//	@Description
//	@Description	**What you'll see:**
//	@Description	- All webhook delivery attempts for this event
//	@Description	- Delivery status (success, failed, retrying, pending)
//	@Description	- HTTP response codes and bodies
//	@Description	- Error messages for failed deliveries
//	@Description	- Retry timing information
//	@Description	- Duration of each delivery attempt
//	@Tags			events
//	@Produce		json
//	@Param			id	path		string	true	"Event ID"
//	@Success		200	{object}	domain.APIResponse{data=[]domain.Delivery}	"List of delivery attempts"
//	@Failure		400	{object}	domain.APIResponse{error=domain.APIError}	"Invalid event ID"
//	@Failure		404	{object}	domain.APIResponse{error=domain.APIError}	"Event not found"
//	@Router			/events/{id}/deliveries [get]
func (h *EventHandler) GetDeliveries(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "INVALID_ID", "Invalid event ID", nil)
		return
	}

	deliveries, err := h.service.GetDeliveries(r.Context(), id)
	if err != nil {
		h.respondError(w, r, http.StatusNotFound, "NOT_FOUND", "Event not found", nil)
		return
	}

	h.respondSuccess(w, r, http.StatusOK, deliveries)
}

func (h *EventHandler) respondSuccess(w http.ResponseWriter, r *http.Request, status int, data interface{}) {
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

func (h *EventHandler) respondError(w http.ResponseWriter, r *http.Request, status int, code, message string, details map[string]interface{}) {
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
