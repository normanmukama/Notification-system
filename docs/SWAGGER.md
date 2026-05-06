# Swagger API Documentation

## Overview

The Event Notification System API is fully documented using OpenAPI (Swagger) 2.0 specification. The interactive documentation provides a web-based interface to explore and test all API endpoints.

## Accessing Swagger UI

Once the server is running, access the Swagger UI at:

```
http://localhost:8080/swagger/index.html
```

## Features

### Interactive API Testing

- Execute API requests directly from the browser
- View real-time responses
- Test different parameter combinations
- Validate request/response formats

### Complete Documentation

- All endpoints documented with descriptions
- Request parameter definitions
- Response schema definitions
- HTTP status codes
- Example payloads

### Authentication

For endpoints requiring authentication (when `AUTH_MODE=jwt`):

1. Obtain a JWT token from your authentication provider
2. Click the "Authorize" button in Swagger UI
3. Enter: `Bearer YOUR_JWT_TOKEN`
4. Click "Authorize" to apply to all requests

## API Endpoints Summary

### Webhooks

| Method | Endpoint                   | Description                   |
| ------ | -------------------------- | ----------------------------- |
| POST   | /api/v1/webhooks           | Create webhook subscription   |
| GET    | /api/v1/webhooks           | List webhooks with pagination |
| GET    | /api/v1/webhooks/{id}      | Get webhook details           |
| PUT    | /api/v1/webhooks/{id}      | Update webhook                |
| DELETE | /api/v1/webhooks/{id}      | Delete webhook (soft)         |
| POST   | /api/v1/webhooks/{id}/test | Test webhook endpoint         |

### Events

| Method | Endpoint                       | Description                  |
| ------ | ------------------------------ | ---------------------------- |
| POST   | /api/v1/events                 | Publish event (202 Accepted) |
| GET    | /api/v1/events/{id}/deliveries | Get delivery attempts        |

### Health & Monitoring

| Method | Endpoint      | Description                 |
| ------ | ------------- | --------------------------- |
| GET    | /health/live  | Liveness check              |
| GET    | /health/ready | Readiness check (DB, Redis) |
| GET    | /metrics      | Prometheus metrics          |

## Swagger Annotations

The API documentation is generated from Go annotations in the handler files.

### General API Info (main.go)

```go
//	@title						Event Notification System API
//	@version					1.0
//	@description				A production-ready webhook delivery system
//	@host						localhost:8080
//	@BasePath					/api/v1
//	@schemes					http https
//	@securityDefinitions.apikey	BearerAuth
//	@in							header
//	@name						Authorization
```

### Endpoint Documentation (handlers)

```go
// Create handles POST /api/v1/webhooks
//
//	@Summary		Create webhook
//	@Description	Create a new webhook subscription
//	@Tags			webhooks
//	@Accept			json
//	@Produce		json
//	@Param			request	body		domain.CreateWebhookRequest	true	"Webhook creation request"
//	@Success		201		{object}	domain.APIResponse{data=domain.Webhook}
//	@Failure		400		{object}	domain.APIResponse{error=domain.APIError}
//	@Router			/webhooks [post]
func (h *WebhookHandler) Create(w http.ResponseWriter, r *http.Request) {
    // Handler implementation
}
```

## Generating Documentation

### Automatic Generation

Documentation is automatically generated from code annotations:

```bash
make swagger
```

### Manual Generation

```bash
swag init -g cmd/server/main.go -o docs --parseDependency --parseInternal
```

This command:

- Scans the codebase for Swagger annotations
- Generates `docs/docs.go` (Go code)
- Generates `docs/swagger.json` (OpenAPI JSON)
- Generates `docs/swagger.yaml` (OpenAPI YAML)

### When to Regenerate

Regenerate documentation after:

- Adding new endpoints
- Modifying request/response schemas
- Updating endpoint descriptions
- Changing API versioning
- Modifying authentication requirements

## File Structure

```
docs/
├── docs.go           # Generated Go file (imported by main.go)
├── swagger.json      # OpenAPI JSON specification
├── swagger.yaml      # OpenAPI YAML specification
├── API.md            # Markdown API documentation
├── SRS.md            # Requirements specification
├── SDD.md            # Design document
├── DATA_MODEL.md     # Database schema
├── DEPLOYMENT.md     # Deployment guide
└── SWAGGER.md        # This file
```

## Swagger Dependencies

The project uses the following Swagger libraries:

```go
import (
    httpSwagger "github.com/swaggo/http-swagger"
    _ "github.com/SMSONE/notification-system/docs"
)
```

Dependencies:

- `github.com/swaggo/http-swagger` - HTTP handler for Swagger UI
- `github.com/swaggo/swag` - Swagger documentation generator
- `github.com/swaggo/files` - Embedded Swagger UI files

## Common Annotations

### Tags

Group endpoints by functionality:

```go
// @Tags webhooks
// @Tags events
// @Tags health
```

### Request Parameters

**Path parameters:**

```go
// @Param id path string true "Webhook ID"
```

**Query parameters:**

```go
// @Param limit query int false "Results per page"
// @Param cursor query string false "Pagination cursor"
```

**Body parameters:**

```go
// @Param request body domain.CreateWebhookRequest true "Request body"
```

### Responses

**Success:**

```go
// @Success 200 {object} domain.APIResponse{data=domain.Webhook}
// @Success 201 {object} domain.APIResponse{data=domain.Webhook}
// @Success 202 {object} domain.APIResponse{data=domain.Event}
// @Success 204 "No Content"
```

**Errors:**

```go
// @Failure 400 {object} domain.APIResponse{error=domain.APIError}
// @Failure 404 {object} domain.APIResponse{error=domain.APIError}
// @Failure 500 {object} domain.APIResponse{error=domain.APIError}
```

## Example Requests

### Create Webhook

```bash
curl -X POST http://localhost:8080/api/v1/webhooks \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://example.com/webhook",
    "event_types": ["order.created"],
    "secret": "my-secret-key"
  }'
```

### Publish Event

```bash
curl -X POST http://localhost:8080/api/v1/events \
  -H "Content-Type: application/json" \
  -d '{
    "event_type": "order.created",
    "payload": {
      "order_id": "12345",
      "total": 99.99
    },
    "idempotency_key": "order-12345"
  }'
```

## Schema Definitions

All schemas are automatically generated from Go structs in `internal/domain/models.go`:

- `Webhook` - Webhook subscription
- `Event` - Published event
- `Delivery` - Delivery attempt
- `CreateWebhookRequest` - Webhook creation request
- `UpdateWebhookRequest` - Webhook update request
- `PublishEventRequest` - Event publish request
- `APIResponse` - Standard API response wrapper
- `APIError` - Error response structure
- `HealthCheck` - Health check response

## Best Practices

1. **Keep annotations up-to-date** - Update Swagger comments when modifying handlers
2. **Use descriptive summaries** - Write clear, concise endpoint descriptions
3. **Document all parameters** - Include all query, path, and body parameters
4. **Specify response codes** - Document all possible HTTP status codes
5. **Add examples** - Include example requests/responses in annotations
6. **Regenerate regularly** - Run `make swagger` before committing changes
7. **Test in Swagger UI** - Verify documentation accuracy using the interactive UI

## Troubleshooting

### Swagger UI not loading

- Check server is running: `curl http://localhost:8080/health/live`
- Verify route is registered: Check `internal/server/server.go`
- Check browser console for errors

### Documentation not updating

- Regenerate docs: `make swagger`
- Rebuild application: `make build`
- Clear browser cache

### Missing annotations

- Ensure swag comments start with `//` (not `/* */`)
- Check indentation of annotations
- Verify struct tags include `json:` tags

### swag command not found

- Install swag: `go install github.com/swaggo/swag/cmd/swag@latest`
- Or use `make install-tools`
- Verify $GOPATH/bin is in PATH

## Additional Resources

- [Swaggo Documentation](https://github.com/swaggo/swag)
- [OpenAPI Specification](https://swagger.io/specification/)
- [Swagger UI](https://swagger.io/tools/swagger-ui/)

---

For questions or issues with API documentation, please open a GitHub issue.
