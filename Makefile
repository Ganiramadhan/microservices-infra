.PHONY: help build-all clean proto tidy docker-build docker-up docker-down docker-restart docker-logs-all docker-logs-auth docker-logs-product docker-logs-gateway docker-logs-log

# Colors for output
RED=\033[0;31m
GREEN=\033[0;32m
YELLOW=\033[1;33m
NC=\033[0m # No Color

help: ## Show this help message
	@echo '$(GREEN)Ganipedia Microservices$(NC)'
	@echo ''
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  $(YELLOW)%-20s$(NC) %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Build targets
build-all: build-auth build-product build-gateway build-log ## Build all services

build-auth: ## Build auth-service
	@echo "$(GREEN)Building auth-service...$(NC)"
	@cd auth-service && go build -o bin/main cmd/main.go

build-product: ## Build product-service
	@echo "$(GREEN)Building product-service...$(NC)"
	@cd product-service && go build -o bin/main cmd/main.go

build-gateway: ## Build gateway
	@echo "$(GREEN)Building gateway...$(NC)"
	@cd gateway && go build -o bin/main cmd/main.go

build-log: ## Build log-service
	@echo "$(GREEN)Building log-service...$(NC)"
	@cd log-service && go build -o bin/log-service cmd/main.go

# Docker targets
docker-build: ## Build all docker images
	@echo "$(GREEN)Building all docker images...$(NC)"
	@docker-compose build

docker-build-auth: ## Build auth-service docker image
	@echo "$(GREEN)Building auth-service docker image...$(NC)"
	@docker-compose build auth-service

docker-build-product: ## Build product-service docker image
	@echo "$(GREEN)Building product-service docker image...$(NC)"
	@docker-compose build product-service

docker-build-gateway: ## Build gateway docker image
	@echo "$(GREEN)Building gateway docker image...$(NC)"
	@docker-compose build gateway

docker-build-log: ## Build log-service docker image
	@echo "$(GREEN)Building log-service docker image...$(NC)"
	@docker-compose build log-service

docker-up: ## Start all docker containers
	@echo "$(GREEN)Starting all containers...$(NC)"
	@docker-compose up -d

docker-down: ## Stop all docker containers
	@echo "$(RED)Stopping all containers...$(NC)"
	@docker-compose down

docker-restart: ## Restart all docker containers
	@echo "$(YELLOW)Restarting all containers...$(NC)"
	@docker-compose restart

docker-restart-auth: ## Restart auth-service
	@echo "$(YELLOW)Restarting auth-service...$(NC)"
	@docker-compose restart auth-service

docker-restart-product: ## Restart product-service
	@echo "$(YELLOW)Restarting product-service...$(NC)"
	@docker-compose restart product-service

docker-restart-gateway: ## Restart gateway
	@echo "$(YELLOW)Restarting gateway...$(NC)"
	@docker-compose restart gateway

docker-restart-log: ## Restart log-service
	@echo "$(YELLOW)Restarting log-service...$(NC)"
	@docker-compose restart log-service

docker-logs-all: ## Show logs for all services
	@docker-compose logs -f

docker-logs-auth: ## Show auth-service logs
	@docker logs -f infra-auth-service

docker-logs-product: ## Show product-service logs
	@docker logs -f infra-product-service

docker-logs-gateway: ## Show gateway logs
	@docker logs -f infra-gateway

docker-logs-log: ## Show log-service logs
	@docker logs -f infra-log-service

docker-ps: ## Show running containers
	@docker-compose ps

# Proto targets
proto: proto-auth proto-product proto-log ## Generate all protobuf files

proto-auth: ## Generate auth-service proto files
	@echo "$(GREEN)Generating auth-service proto files...$(NC)"
	@cd auth-service && protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		api/grpc/proto/auth/auth.proto
	@cd auth-service && protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		api/grpc/proto/log/log.proto
	@echo "$(GREEN)Auth-service proto files generated$(NC)"

proto-product: ## Generate product-service proto files
	@echo "$(GREEN)Generating product-service proto files...$(NC)"
	@cd product-service && protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		api/grpc/proto/auth/auth.proto
	@cd product-service && protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		api/grpc/proto/log/log.proto
	@echo "$(GREEN)Product-service proto files generated$(NC)"

proto-log: ## Generate log-service proto files
	@echo "$(GREEN)Generating log-service proto files...$(NC)"
	@cd log-service && protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		api/grpc/proto/log/log.proto
	@echo "$(GREEN)Log-service proto files generated$(NC)"

proto-gateway: ## Generate gateway proto files
	@echo "$(GREEN)Generating gateway proto files...$(NC)"
	@cd gateway && protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		api/grpc/proto/log/log.proto
	@echo "$(GREEN)Gateway proto files generated$(NC)"

# Swagger targets
swagger: swagger-auth swagger-product ## Generate all swagger docs

swagger-auth: ## Generate auth-service swagger docs
	@echo "$(GREEN)Generating auth-service swagger docs...$(NC)"
	@cd auth-service && swag init -g cmd/main.go -o docs
	@echo "$(GREEN)Auth-service swagger docs generated$(NC)"

swagger-product: ## Generate product-service swagger docs
	@echo "$(GREEN)Generating product-service swagger docs...$(NC)"
	@cd product-service && swag init -g cmd/main.go -o docs
	@echo "$(GREEN)Product-service swagger docs generated$(NC)"

# Go module targets
tidy: tidy-auth tidy-product tidy-gateway tidy-log ## Tidy all go modules

tidy-auth: ## Tidy auth-service modules
	@echo "$(GREEN)Tidying auth-service modules...$(NC)"
	@cd auth-service && go mod tidy

tidy-product: ## Tidy product-service modules
	@echo "$(GREEN)Tidying product-service modules...$(NC)"
	@cd product-service && go mod tidy

tidy-gateway: ## Tidy gateway modules
	@echo "$(GREEN)Tidying gateway modules...$(NC)"
	@cd gateway && go mod tidy

tidy-log: ## Tidy log-service modules
	@echo "$(GREEN)Tidying log-service modules...$(NC)"
	@cd log-service && go mod tidy

# Clean targets
clean: clean-auth clean-product clean-gateway clean-log ## Clean all build artifacts

clean-auth: ## Clean auth-service artifacts
	@echo "$(RED)Cleaning auth-service...$(NC)"
	@cd auth-service && rm -rf bin/ && go clean

clean-product: ## Clean product-service artifacts
	@echo "$(RED)Cleaning product-service...$(NC)"
	@cd product-service && rm -rf bin/ && go clean

clean-gateway: ## Clean gateway artifacts
	@echo "$(RED)Cleaning gateway...$(NC)"
	@cd gateway && rm -rf bin/ && go clean

clean-log: ## Clean log-service artifacts
	@echo "$(RED)Cleaning log-service...$(NC)"
	@cd log-service && rm -rf bin/ && go clean

# Development targets
dev: tidy proto ## Prepare for development
	@echo "$(GREEN)Development environment ready$(NC)"

fmt: ## Format all code
	@echo "$(GREEN)Formatting code...$(NC)"
	@cd auth-service && go fmt ./...
	@cd product-service && go fmt ./...
	@cd gateway && go fmt ./...
	@cd log-service && go fmt ./...

vet: ## Run go vet on all services
	@echo "$(GREEN)Running go vet...$(NC)"
	@cd auth-service && go vet ./...
	@cd product-service && go vet ./...
	@cd gateway && go vet ./...
	@cd log-service && go vet ./...

test: ## Run all tests
	@echo "$(GREEN)Running tests...$(NC)"
	@cd auth-service && go test -v ./...
	@cd product-service && go test -v ./...
	@cd gateway && go test -v ./...
	@cd log-service && go test -v ./...

# Quick start targets
up: docker-up ## Quick start all services
	@echo "$(GREEN)All services started!$(NC)"
	@echo ""
	@echo "$(YELLOW)Service URLs:$(NC)"
	@echo "  Gateway:        http://localhost:8000"
	@echo "  Auth Service:   http://localhost:8001"
	@echo "  Product Service: http://localhost:8002"
	@echo "  Log Service:    http://localhost:8003"
	@echo ""
	@echo "$(YELLOW)Management UIs:$(NC)"
	@echo "  Grafana:        http://localhost:3000 (admin/admin)"
	@echo "  RabbitMQ:       http://localhost:15672 (admin/admin)"
	@echo "  Loki:           http://localhost:3100"
	@echo ""
	@echo "$(YELLOW)Databases:$(NC)"
	@echo "  Auth DB:        localhost:5434"
	@echo "  Product DB:     localhost:5433"

down: docker-down ## Quick stop all services
	@echo "$(RED)All services stopped$(NC)"

rebuild: docker-down docker-build docker-up ## Rebuild and restart all services
	@echo "$(GREEN)All services rebuilt and restarted!$(NC)"

restart: docker-restart ## Quick restart all services
	@echo "$(GREEN)All services restarted!$(NC)"

logs: docker-logs-all ## Show all logs

status: docker-ps ## Show container status

# Open management UIs
open-grafana: ## Open Grafana in browser
	@echo "$(GREEN)Opening Grafana...$(NC)"
	@open http://localhost:3000 || xdg-open http://localhost:3000 || echo "Please open http://localhost:3000 in your browser"

open-rabbitmq: ## Open RabbitMQ Management in browser
	@echo "$(GREEN)Opening RabbitMQ Management...$(NC)"
	@open http://localhost:15672 || xdg-open http://localhost:15672 || echo "Please open http://localhost:15672 in your browser"

urls: ## Display all service URLs
	@echo "$(YELLOW)Service URLs:$(NC)"
	@echo "  Gateway:        http://localhost:8000"
	@echo "  Auth Service:   http://localhost:8001"
	@echo "  Product Service: http://localhost:8002"
	@echo "  Log Service:    http://localhost:8003"
	@echo ""
	@echo "$(YELLOW)Management UIs:$(NC)"
	@echo "  Grafana:        http://localhost:3000 (admin/admin)"
	@echo "  RabbitMQ:       http://localhost:15672 (admin/admin)"
	@echo "  Loki:           http://localhost:3100"
	@echo ""
	@echo "$(YELLOW)Databases:$(NC)"
	@echo "  Auth DB:        localhost:5434"
	@echo "  Product DB:     localhost:5433"
