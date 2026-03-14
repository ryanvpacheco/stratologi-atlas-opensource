# =============================================================================
# Stratologi Atlas — Makefile
# =============================================================================

BINARY     := stratologi-atlas
BUILD_DIR  := ./bin
MAIN       := ./cmd/api/main.go
MODULE     := github.com/stratologi/atlas

.PHONY: all run build clean migrate tidy vet lint test import import-br help

# Default target
all: build

## run: Download dependencies and start the server with hot-reloading via 'go run'
run:
	@echo "Starting Stratologi Atlas API..."
	go run $(MAIN)

## build: Compile the binary to ./bin/stratologi-atlas
build:
	@echo "Building $(BINARY)..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 go build -ldflags="-s -w" -o $(BUILD_DIR)/$(BINARY) $(MAIN)
	@echo "Binary written to $(BUILD_DIR)/$(BINARY)"

## migrate: Apply schema.sql to the database defined in DATABASE_URL
migrate:
	@if [ -z "$$DATABASE_URL" ]; then \
		echo "ERROR: DATABASE_URL is not set. Export it or create a .env file."; \
		exit 1; \
	fi
	@echo "Applying schema.sql to database..."
	psql "$$DATABASE_URL" -f schema.sql
	@echo "Migration complete."

## tidy: Synchronise go.mod and go.sum
tidy:
	go mod tidy

## vet: Run Go static analysis
vet:
	go vet ./...

## test: Run all tests
test:
	go test ./... -v -race

## import: Run the GeoNames importer (set file=, country=, dry-run=true, verbose=true as needed)
import:
	@echo "Running GeoNames importer..."
	go run ./cmd/importer/main.go \
		$(if $(file),--file $(file)) \
		$(if $(country),--country $(country)) \
		$(if $(min-cities),--min-cities $(min-cities)) \
		$(if $(filter true,$(dry-run)),--dry-run) \
		$(if $(filter true,$(verbose)),--verbose)

## import-br: Run the Brazil OSM importer (bairros, logradouros, CEPs)
import-br:
	@echo "Running Brazil OSM importer..."
	go run ./cmd/br-importer/main.go \
		$(if $(pbf),--pbf $(pbf)) \
		$(if $(filter true,$(skip-bairros)),--skip-bairros) \
		$(if $(filter true,$(skip-logradouros)),--skip-logradouros) \
		$(if $(filter true,$(skip-ceps)),--skip-ceps)

## docker-up: Build and start API + PostgreSQL via Docker Compose
docker-up:
	docker compose up --build

## docker-down: Stop and remove containers
docker-down:
	docker compose down

## docker-reset: Stop containers and remove all data volumes
docker-reset:
	docker compose down -v

## clean: Remove compiled binaries
clean:
	@rm -rf $(BUILD_DIR)
	@echo "Cleaned $(BUILD_DIR)"

## help: Show this help message
help:
	@echo ""
	@echo "Stratologi Atlas — available targets:"
	@echo ""
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## /  /'
	@echo ""
