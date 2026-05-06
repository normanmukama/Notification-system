# Changelog

All notable changes to the Event Notification System (Webhook Engine) will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Initial release of Event Notification System
- Webhook management (CRUD operations)
- Event publishing with idempotency support
- Asynchronous event delivery with worker pool pattern
- Exponential backoff retry mechanism
- HMAC-SHA256 webhook signature verification
- Prometheus metrics integration
- Structured logging with zerolog
- Health check endpoints (liveness and readiness)
- PostgreSQL storage with connection pooling
- Cursor-based pagination for webhook listings
- Soft delete support for webhooks
- Docker and Docker Compose configuration
- Kubernetes deployment manifests
- Comprehensive API documentation
- Database migrations (4 migration files)
- Makefile for build automation
- Development hot reload support with Air

### Features

#### Webhook Management

- Create webhook subscriptions with custom retry configurations
- List webhooks with filtering and pagination
- Update webhook settings
- Soft delete webhooks
- Test webhook endpoints

#### Event Publishing

- Publish events to matching webhooks
- Idempotency key support to prevent duplicates
- JSONB payload support for flexible event data
- Event metadata support

#### Delivery System

- Worker pool pattern with configurable workers (default: 100)
- Async delivery queue with configurable size (default: 10000)
- Exponential backoff retry (60s \* 2^attempt, max 5 attempts)
- Delivery tracking with full request/response details
- Automatic retry scheduling for failed deliveries

#### Observability

- Prometheus metrics:
  - `http_requests_total` - HTTP request counter
  - `http_request_duration_seconds` - Request duration histogram
  - `webhook_deliveries_total` - Delivery counter by status
  - `webhook_delivery_duration_seconds` - Delivery duration
  - `webhook_retries_total` - Retry counter
  - `events_published_total` - Published events counter
  - `event_delivery_queue_size` - Current queue size
  - `dispatcher_active_workers` - Active worker count
- Structured JSON logging with request ID propagation
- Health check endpoints

#### Security

- HMAC-SHA256 webhook signatures
- JWT authentication support (production mode)
- Dev authentication mode for development
- HTTPS-only webhook URLs
- Secret key support for webhook verification

#### Database

- PostgreSQL 17+ with pgx/v5 driver
- Connection pooling with configurable limits
- GIN index on event_types for fast webhook matching
- Soft delete with unique constraints
- Automatic timestamp triggers
- Migration support (up/down)

### Technical Stack

- Go 1.25+
- Chi v5 HTTP router
- PostgreSQL 17+ (pgx/v5)
- Redis 8+ (optional, for future caching)
- RabbitMQ 3.13+ (optional, for future queuing)
- Prometheus metrics
- zerolog structured logging
- Viper configuration management
- validator/v10 for request validation
- JWT authentication with JWKS support

### Documentation

- Comprehensive API documentation with examples
- Software Requirements Specification (SRS)
- Software Design Document (SDD)
- Data Model documentation
- Deployment guide with multiple deployment scenarios
- README with quick start guide

### Deployment

- Multi-stage Dockerfile with Alpine base
- Docker Compose for local development
- Kubernetes manifests (Deployment, Service, Ingress, HPA)
- Systemd service configuration
- Nginx reverse proxy example
- Environment variable configuration

---

## [1.0.0] - 2026-05-02

### Initial Release

- First production-ready version
- Core webhook engine functionality
- Full CRUD operations for webhooks
- Event publishing and delivery
- Retry mechanism with exponential backoff
- Comprehensive monitoring and observability
- Production-ready deployment configurations

---

## Version History

### v1.0.0 (2026-05-02)

- Initial release with all core features

---

## Upgrade Guide

### Future Versions

Instructions for upgrading between versions will be added here as new versions are released.

### Breaking Changes

None yet - this is the initial release.

---

## Support

For questions, issues, or feature requests, please:

1. Check the [API Documentation](API.md)
2. Review the [Deployment Guide](DEPLOYMENT.md)
3. Search existing GitHub issues
4. Open a new issue with detailed information

---

## Contributors

- Initial development and architecture
- Following GOLANG_PROJECT_STANDARD.md conventions

---

## License

[Add your license here]
