.PHONY: help build run test clean migrate-up migrate-down db-reset

help: ## Display this help screen
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Build the application
	go build -o bin/api cmd/api/main.go

run: ## Run the application
	go run cmd/api/main.go

test: ## Run tests
	go test -v ./...

clean: ## Clean build artifacts
	rm -rf bin/

migrate-up: ## Run database migrations
	psql -d $(DB_NAME) -f migrations/001_create_tables.sql

migrate-down: ## Rollback database migrations
	psql -d $(DB_NAME) -c "DROP TABLE IF EXISTS events CASCADE;"
	psql -d $(DB_NAME) -c "DROP TABLE IF EXISTS account_read_model CASCADE;"

db-reset: migrate-down migrate-up ## Reset database

# Default values for environment variables
DB_NAME ?= bankdb
