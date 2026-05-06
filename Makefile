.PHONY: help build run test clean docker-build docker-up docker-down migrate-up migrate-down swagger

# Variables
APP_NAME=notification-system
BINARY=bin/server
DOCKER_IMAGE=$(APP_NAME):latest
POSTGRES_CONTAINER=notification-postgres

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the application
	@echo "Building $(APP_NAME)..."
	@mkdir -p bin
	@go build -o $(BINARY) cmd/server/main.go
	@echo "Build complete: $(BINARY)"

run: ## Run the application
	@echo "Running $(APP_NAME)..."
	@go run cmd/server/main.go

test: ## Run tests
	@echo "Running tests..."
	@go test -v -race ./...

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	@go test -v -race -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@echo "Clean complete"

fmt: ## Format code
	@echo "Formatting code..."
	@gofmt -w .
	@go mod tidy

lint: ## Run linter
	@echo "Running linter..."
	@golangci-lint run ./...

swagger: ## Generate Swagger documentation
	@echo "Generating Swagger docs..."
	@~/go/bin/swag init -g cmd/server/main.go -o docs --parseDependency --parseInternal
	@echo "Swagger docs generated at docs/"

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	@docker build -t $(DOCKER_IMAGE) .
	@echo "Docker image built: $(DOCKER_IMAGE)"

docker-up: ## Start Docker Compose services
	@echo "Starting Docker Compose services..."
	@docker compose up -d
	@echo "Services started"

docker-down: ## Stop Docker Compose services
	@echo "Stopping Docker Compose services..."
	@docker compose down
	@echo "Services stopped"

docker-logs: ## View Docker Compose logs
	@docker compose logs -f

migrate-up: ## Run database migrations up
	@echo "Running migrations..."
	@for file in migrations/*_*.up.sql; do \
		echo "Applying $$file..."; \
		docker compose exec -T $(POSTGRES_CONTAINER) psql -U notification -d notification_system < $$file; \
	done
	@echo "Migrations complete"

migrate-down: ## Run database migrations down
	@echo "Rolling back migrations..."
	@for file in $$(ls -r migrations/*_*.down.sql); do \
		echo "Reverting $$file..."; \
		docker compose exec -T $(POSTGRES_CONTAINER) psql -U notification -d notification_system < $$file; \
	done
	@echo "Rollback complete"

db-shell: ## Open PostgreSQL shell
	@docker compose exec $(POSTGRES_CONTAINER) psql -U notification -d notification_system

setup: ## Setup development environment
	@echo "Setting up development environment..."
	@cp .env.example .env
	@docker compose up -d notification-postgres notification-redis notification-rabbitmq
	@echo "Waiting for PostgreSQL to be ready..."
	@sleep 5
	@make migrate-up
	@echo "Setup complete! Run 'make run' to start the server"

dev: ## Run in development mode with hot reload (requires Air)
	@air

install-tools: ## Install development tools
	@echo "Installing development tools..."
	@go install github.com/air-verse/air@latest
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@go install github.com/swaggo/swag/cmd/swag@latest
	@echo "Tools installed"

.DEFAULT_GOAL := help
