# Go Project Standard (Based on EMIS Person Management)

## 1. Project Identity

- Module: `github.com/SMSONE/emis-be-person`
- Language: Go `1.25.0`
- Architecture style: layered monolith (handler -> service -> storage), with clear package boundaries under `internal/`
- Primary concerns: person registry, identity management, deduplication, lifecycle/corrections, auditability

This document describes the Go-specific implementation choices used in this repository so they can be reused as a standard for similar backend projects.

---

## 2. Core Technology Stack

### Runtime and API

- HTTP server: standard library `net/http`
- Router: `github.com/go-chi/chi/v5`
- Middleware: custom middleware + Chi middleware (`RealIP`, `Recoverer`, `Compress`)
- JSON handling: standard library `encoding/json`

### Configuration and Logging

- Config management: `github.com/spf13/viper`
- Structured logging: `github.com/rs/zerolog`

### Data and Infra Clients

- PostgreSQL client/pool: `github.com/jackc/pgx/v5` and `pgxpool`
- Redis client: `github.com/redis/go-redis/v9`
- RabbitMQ client: `github.com/rabbitmq/amqp091-go`

### Auth and Identity

- JWT parsing/validation: `github.com/golang-jwt/jwt/v5`
- JWKS key retrieval and rotation: `github.com/MicahParks/keyfunc/v3`

### Validation and IDs

- Input validation: `github.com/go-playground/validator/v10`
- UUIDs: `github.com/google/uuid`

### Observability and API Docs

- Prometheus metrics: `github.com/prometheus/client_golang`
- OpenAPI generation: `github.com/swaggo/swag/v2`

---

## 3. Go Libraries Used (Direct Dependencies)

From `go.mod` direct `require` block:

1. `github.com/MicahParks/keyfunc/v3`: fetches and caches JWKS keys for JWT verification.
2. `github.com/go-chi/chi/v5`: HTTP routing and route grouping.
3. `github.com/go-playground/validator/v10`: struct-tag request validation.
4. `github.com/golang-jwt/jwt/v5`: JWT token parsing and claim handling.
5. `github.com/google/uuid`: UUID generation and parsing.
6. `github.com/jackc/pgx/v5`: PostgreSQL driver + connection pooling.
7. `github.com/prometheus/client_golang`: metrics collection and `/metrics` endpoint.
8. `github.com/rabbitmq/amqp091-go`: RabbitMQ AMQP client.
9. `github.com/redis/go-redis/v9`: Redis connectivity and health checks.
10. `github.com/rs/zerolog`: structured logging.
11. `github.com/spf13/viper`: configuration loading from `.env` + environment.
12. `github.com/swaggo/swag/v2`: Swagger/OpenAPI generation.

Notable indirect dependency groups:

- Viper support chain: `fsnotify`, `afero`, `cast`, `pflag`, YAML/TOML loaders.
- Swagger/OpenAPI support chain: `go-openapi/*`, `sv-tools/openapi`.
- Prometheus support chain: `client_model`, `common`, `procfs`.
- `golang.org/x/*` packages for crypto, sync, sys, text, tools.

---

## 4. Project Structure (Go-Centric)

## Entry point

- `cmd/person/main.go`
  - Loads config
  - Initializes logger
  - Connects to PostgreSQL, Redis, RabbitMQ
  - Builds repositories, services, handlers
  - Registers router
  - Starts HTTP server with graceful shutdown

## Internal packages

- `internal/config/`
  - Typed configuration structs
  - Viper loading and defaults
- `internal/domain/`
  - Domain entities, enums, DTOs, validation tags, helper normalizers
- `internal/storage/`
  - Interfaces (Reader/Writer contracts)
- `internal/storage/postgres/`
  - pgx implementations of storage interfaces
  - one reader/writer file per aggregate area
- `internal/service/`
  - Business logic and orchestration
  - receives interfaces, not concrete DB clients
- `internal/handler/`
  - HTTP adapters
  - request parsing, response shape, service error mapping
  - Swagger annotations in handler methods
- `internal/server/`
  - router registration and top-level middleware wiring
- `internal/server/middleware/`
  - request ID, auth, logging, metrics, route pattern helpers
- `internal/metrics/`
  - Prometheus metric declarations
- `internal/queue/`
  - RabbitMQ connection and publisher abstractions
- `internal/cache/`
  - Redis client wrapper and health checks
- `internal/audit/`
  - buffered async audit emitter with circuit breaker
- `internal/testutil/`
  - hand-written test doubles for interfaces

## Supporting folders

- `migrations/`: SQL schema migrations (`.up.sql` and `.down.sql`).
- `docs/`: architecture and API documentation.
- `scripts/`: tooling scripts, including swagger post-processing.

---

## 5. Architecture Pattern and Dependency Flow

This project follows strict directional dependencies:

1. Handlers call services.
2. Services depend on storage interfaces, not concrete DB code.
3. Postgres package implements storage interfaces.
4. Cross-cutting outputs (audit/events) are injected as interfaces.

Benefits:

- testability with simple mocks
- reduced coupling between business logic and infrastructure
- easier swap of storage/event implementations

A practical standard for new projects:

1. define contracts in `internal/storage/interfaces.go` (or equivalent)
2. implement contracts in `internal/storage/postgres/`
3. inject contracts into services through constructors
4. keep handlers transport-only

---

## 6. Migrations Standard Used Here

Migrations are plain SQL files with numeric ordering:

- pattern: `NNN_name.up.sql` and `NNN_name.down.sql`
- applied manually via `psql` in Make targets
- run inside Docker Compose PostgreSQL container

### How migrations are executed

`make migrate-up` loops through all `migrations/*.up.sql` and pipes each into:

- `docker compose exec -T person-postgres psql -U person -d emis_person`

`make migrate-down` does reverse order rollback using `ls -r` for `.down.sql`.

### What this implies

- No migration framework like goose/golang-migrate is used.
- Migration state/versioning is managed by file order and operator discipline.
- Good for explicit SQL control, but requires careful process in teams.

### SQL features leveraged

- `pg_trgm` extension enabled in migration `001`
- strong constraints and check enums in schema
- targeted indexes for dedup, filtering, and pagination
- soft-delete strategy (`deleted_at`)

---

## 7. Data Access Conventions (PostgreSQL + pgx)

- DB connection via `pgxpool` with configurable min/max connections.
- Repository split by capability:
  - readers and writers in separate files/constructors
- Query style:
  - explicit SQL strings in repository methods
  - cursor-based pagination for list endpoints
  - optional filters built with positional args (`$1`, `$2`, ...)
- Helper scanners map SQL rows to domain structs.

Standard recommendation:

1. keep SQL in repository layer only
2. use explicit columns (avoid `SELECT *`)
3. centralize row scanning helpers
4. apply context on all DB operations

---

## 8. API Layer and Middleware Conventions

Global middleware stack includes:

1. real client IP
2. request ID propagation/generation
3. structured request logging
4. Prometheus instrumentation
5. panic recovery
6. HTTP compression

Routing conventions:

- health and metrics endpoints unauthenticated
- API grouped under `/api/v1`
- nested resources for person subdomains (contacts, types, docs, relationships)
- domain-specific routes for dedup queue and corrections

Handler conventions:

- decode JSON
- call service
- map service errors to HTTP responses
- return uniform response shape

---

## 9. Authentication and Authorization Model

Auth middleware supports two modes:

1. Gateway mode:
   - trusts upstream headers (`X-Auth-User-Id`, `X-Auth-Roles`)
2. Direct JWT mode:
   - verifies bearer token against JWKS endpoint
   - validates issuer
   - extracts roles from realm/resource claims

Permission model:

- role -> permission mapping in middleware
- permission checks can be applied per route

Dev mode:

- auth can be disabled by config; middleware injects default dev principal.

---

## 10. Caching, Messaging, and Audit Patterns

### Redis

- initialized at startup
- used primarily for health/readiness and cache client abstraction

### RabbitMQ

- optional at runtime via feature flag
- topic exchange + declared queues + bindings
- publisher abstraction with noop fallback when disabled/unavailable

### Audit

- non-blocking buffered emitter
- periodic batch flush
- bulk endpoint support
- circuit breaker for repeated failures
- masking helpers for sensitive fields

These three integrations are injected into services, preserving service testability.

---

## 11. Observability Standard

### Metrics

Prometheus metrics include:

- HTTP request count by method/path/status
- HTTP request duration histogram
- HTTP response size histogram
- audit events emitted counters
- dedup check counters

### Logs

- structured zerolog output
- request logs include method, path pattern, status, size, duration, request ID

### Health

- liveness endpoint
- readiness endpoint checks PostgreSQL, Redis, RabbitMQ

---

## 12. Testing Standard

- Test framework: Go standard `testing` package
- Pattern: table and scenario tests per service area
- Mock strategy: hand-written mocks with function fields in `internal/testutil`
- Assertions: native `testing` checks (`t.Fatal`, `t.Errorf`), no external assert library
- Typical service test verifies:
  - business rule outputs
  - audit events emitted
  - published message side effects

This is a strong default for small-to-medium services without introducing heavy mocking frameworks.

---

## 13. Build, Run, and Tooling Workflow

Defined in `Makefile`:

- build/run: `go build`, local executable in `bin/`
- test: race-enabled test runs (`go test ./... -race`)
- fmt: `gofmt` + `goimports`
- lint: `golangci-lint run ./...`
- module hygiene: `go mod tidy`
- swagger generation via `swag` plus post-processing script
- dockerized infra and app lifecycle commands

Development productivity:

- hot reload via Air (`.air.toml`)
- dev container image installs Air and uses bind mounts

---

## 14. Docker and Runtime Packaging (Go)

- Production Dockerfile uses multi-stage build:
  1. Go Alpine builder
  2. minimal Alpine runtime with CA certs/curl/tzdata
- Binary built with `CGO_ENABLED=0` for static portability
- migration SQL copied into runtime image
- container healthcheck uses `/health/live`

Compose services include:

- API
- PostgreSQL 17
- Redis 8
- RabbitMQ 3.13 management

---

## 15. Reusable Standard Checklist for New Go Projects

Use this repository as a template if you want:

1. Clear layered architecture with strict dependency direction.
2. Interface-first service design for testability.
3. pgx repositories with explicit SQL and cursor pagination.
4. Plain SQL migration files (`up/down`) and deterministic ordering.
5. Structured logging + Prometheus metrics + health probes.
6. Optional external integrations behind abstractions (queue, cache, audit).
7. Config via Viper with typed structs and sane defaults.
8. Swagger annotations close to handlers.
9. Simple, maintainable standard-library tests with custom mocks.
10. Docker-based local development with hot reload.

---

## 16. Suggested Improvements if You Adopt This Standard Broadly

These are optional upgrades for larger teams:

1. Introduce migration version tracking tool (for example golang-migrate) to prevent drift.
2. Add lint config file to enforce uniform static checks across environments.
3. Add CI pipeline for fmt/lint/test/migration validation.
4. Add integration tests with ephemeral PostgreSQL and RabbitMQ.
5. Add dependency governance (vuln scanning and update cadence).

---

## 17. Key Files to Study

- `go.mod`
- `cmd/person/main.go`
- `internal/server/server.go`
- `internal/config/config.go`
- `internal/storage/interfaces.go`
- `internal/storage/postgres/client.go`
- `internal/service/person_service.go`
- `internal/service/dedup_service.go`
- `internal/server/middleware/auth.go`
- `internal/metrics/prometheus.go`
- `migrations/001_create_extensions.up.sql`
- `migrations/002_create_persons.up.sql`
- `Makefile`

This set gives a complete picture of how this Go service is designed, wired, and operated.
