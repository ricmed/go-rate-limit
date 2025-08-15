.PHONY: build test test-integration test-unit clean run docker-build docker-run docker-test setup-redis help

# Variables
APP_NAME=rate-limiter
DOCKER_IMAGE=$(APP_NAME):latest
REDIS_CONTAINER=redis-rate-limiter-test

# Default target
help: ## Show this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# Build
build: ## Build the application
	go build -o bin/$(APP_NAME) ./cmd/server

# Test commands
test: test-unit test-integration ## Run all tests

test-unit: ## Run unit tests
	go test -v -race -short ./internal/...

test-integration: setup-redis ## Run integration tests (requires Redis)
	go test -v -race ./test/...

test-coverage: ## Run tests with coverage
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Redis setup for testing
setup-redis: ## Start Redis container for testing
	@docker ps -q -f name=$(REDIS_CONTAINER) | grep -q . || \
	docker run -d --name $(REDIS_CONTAINER) -p 6379:6379 redis:7-alpine

stop-redis: ## Stop Redis test container
	@docker ps -q -f name=$(REDIS_CONTAINER) | grep -q . && docker stop $(REDIS_CONTAINER) || true
	@docker ps -aq -f name=$(REDIS_CONTAINER) | grep -q . && docker rm $(REDIS_CONTAINER) || true

# Development
run: ## Run the application locally
	go run ./cmd/server

run-demo: ## Run demo version (uses memory storage, no Redis required)
	go run ./cmd/demo

run-with-env: ## Run with custom environment
	RATE_LIMIT_PER_IP=5 RATE_LIMIT_PER_TOKEN=50 go run ./cmd/server

# Docker commands
docker-build: ## Build Docker image
	docker build -t $(DOCKER_IMAGE) .

docker-run: ## Run application with Docker Compose
	docker-compose up --build

docker-test: ## Run tests in Docker environment
	docker-compose up -d redis
	sleep 3
	docker-compose run --rm app go test -v ./...
	docker-compose down

docker-stop: ## Stop Docker Compose services
	docker-compose down

# Dependencies
deps: ## Download dependencies
	go mod download
	go mod tidy

deps-update: ## Update dependencies
	go get -u ./...
	go mod tidy

# Code quality
lint: ## Run linter
	golangci-lint run ./...

fmt: ## Format code
	go fmt ./...

vet: ## Run go vet
	go vet ./...

# Benchmarks
bench: ## Run benchmarks
	go test -bench=. -benchmem ./...

# Load testing
load-test: ## Run simple load test (requires server running)
	@echo "Running load test against localhost:8080"
	@for i in {1..20}; do \
		curl -s -o /dev/null -w "Request $$i: %{http_code} - %{time_total}s\n" \
		http://localhost:8080/ & \
	done; wait
	@echo "Load test completed"

load-test-with-token: ## Run load test with API token
	@echo "Running load test with API token"
	@for i in {1..10}; do \
		curl -s -o /dev/null -w "Request $$i: %{http_code} - %{time_total}s\n" \
		-H "API_KEY: abc123" http://localhost:8080/ & \
	done; wait

# Cleanup
clean: ## Clean build artifacts and test containers
	rm -rf bin/
	rm -f coverage.out coverage.html
	$(MAKE) stop-redis

# Development helpers
demo: ## Run a demo showing rate limiting in action
	@echo "Starting demo..."
	@echo "1. Starting server in background..."
	@go run ./cmd/server &
	@SERVER_PID=$$!; \
	sleep 2; \
	echo "2. Making normal requests (should work):"; \
	for i in {1..3}; do \
		curl -s http://localhost:8080/ | jq .message; \
	done; \
	echo "3. Making many requests (should get rate limited):"; \
	for i in {1..15}; do \
		echo -n "Request $$i: "; \
		curl -s -w "%{http_code}" http://localhost:8080/ | tail -c 3; \
		echo ""; \
		sleep 0.1; \
	done; \
	echo "4. Testing with API token:"; \
	curl -s -H "API_KEY: abc123" http://localhost:8080/ | jq .message; \
	echo "5. Stopping server..."; \
	kill $$SERVER_PID

# Install development tools
install-tools: ## Install development tools
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
