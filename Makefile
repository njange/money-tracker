.PHONY: help build run migrate-up migrate-down clean test swagger

help:
	@echo "Available commands:"
	@echo "  make build        - Build the application"
	@echo "  make run          - Run the application"
	@echo "  make migrate-up   - Apply database migrations"
	@echo "  make migrate-down - Rollback database migrations"
	@echo "  make swagger      - Generate Swagger documentation"
	@echo "  make clean        - Remove build artifacts"

build:
	go build -o money-tracker main.go

run:
	go run main.go

swagger:
	@echo "Generating Swagger documentation..."
	@go run github.com/swaggo/swag/cmd/swag@latest init --parseDependency --parseInternal
	@echo "Swagger documentation generated in docs/"

migrate-up:
	@echo "Applying migrations..."
	@psql -d $(DB_NAME) -f migrations/001_create_users_table.up.sql
	@psql -d $(DB_NAME) -f migrations/002_create_wallets_table.up.sql
	@psql -d $(DB_NAME) -f migrations/003_create_transactions_table.up.sql
	@echo "Migrations applied successfully"

migrate-down:
	@echo "Rolling back migrations..."
	@psql -d $(DB_NAME) -f migrations/003_create_transactions_table.down.sql
	@psql -d $(DB_NAME) -f migrations/002_create_wallets_table.down.sql
	@psql -d $(DB_NAME) -f migrations/001_create_users_table.down.sql
	@echo "Migrations rolled back successfully"

clean:
	rm -f money-tracker
	rm -f money-tracker.exe

DB_NAME ?= money_tracker
