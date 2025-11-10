# ============================================
# Namespace Management
# ============================================
.PHONY: namespace-create
namespace-create:
	@echo "Creating namespaces (scraper, nivel1-embedding)..."
	@go run cmd/main.go namespace create --force

# ============================================
# Scraper Workflows
# ============================================
.PHONY: scraper-worker
scraper-worker:
	@echo "Starting Property Scraper Worker..."
	@go run cmd/main.go worker scraper

.PHONY: scraper-execute
scraper-execute:
	@echo "Executing Property Scraper..."
	@go run cmd/main.go execute scraper --max-urls 0 --batch-size 20

# ============================================
# Embedding Workflows (Nivel 1)
# ============================================
.PHONY: nivel1-worker
nivel1-worker:
	@echo "Starting Nivel1 Embedding Worker..."
	@go run cmd/main.go worker nivel1

.PHONY: nivel1-execute
nivel1-execute:
	@echo "Executing Nivel1 Embeddings..."
	@go run cmd/main.go execute nivel1 --chunk-size 0

# ============================================
# Quick Start & Pipeline
# ============================================
.PHONY: quick-start
quick-start:
	@echo "Starting complete stack..."
	@./scripts/quick-start.sh

.PHONY: pipeline
pipeline:
	@echo "Running complete ETL pipeline..."
	@./scripts/pipeline.sh

# ============================================
# Docker Services
# ============================================
.PHONY: services-up
services-up:
	@echo "Starting all services..."
	@docker-compose up -d

.PHONY: services-down
services-down:
	@echo "Stopping all services..."
	@docker-compose down

# ============================================
# Docker Stack (API + Frontend + Services)
# ============================================
.PHONY: docker-build
docker-build:
	@echo "Building all Docker images..."
	@docker-compose build

.PHONY: docker-up
docker-up:
	@echo "Starting complete stack (API + Frontend + Services)..."
	@docker-compose up -d

.PHONY: docker-down
docker-down:
	@echo "Stopping complete stack..."
	@docker-compose down

.PHONY: docker-logs
docker-logs:
	@echo "Showing logs..."
	@docker-compose logs -f

.PHONY: docker-logs-api
docker-logs-api:
	@docker logs -f etl-api

.PHONY: docker-logs-frontend
docker-logs-frontend:
	@docker logs -f etl-frontend

.PHONY: docker-restart
docker-restart:
	@echo "Restarting stack..."
	@docker-compose restart

.PHONY: docker-clean
docker-clean:
	@echo "Cleaning Docker artifacts..."
	@docker-compose down -v
	@docker system prune -f
