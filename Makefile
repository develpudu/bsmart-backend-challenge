# BSmart Backend Challenge - Makefile

.PHONY: help build run test clean seed-all seed-users seed-categories seed-products clear-db test-api swagger docs

# Default target
help:
	@echo "BSmart Backend Challenge - Available Commands"
	@echo ""
	@echo "Development:"
	@echo "  make run          - Run the development server"
	@echo "  make build        - Build the application binary"
	@echo "  make test         - Run all tests"
	@echo "  make test-cover   - Run tests with coverage"
	@echo "  make test-api     - Run comprehensive API tests"
	@echo ""
	@echo "Database:"
	@echo "  make seed-all     - Seed all test data"
	@echo "  make seed-users   - Seed test users only"
	@echo "  make seed-categories - Seed categories only"
	@echo "  make seed-products - Seed products only"
	@echo "  make clear-db     - Clear all data from database"
	@echo ""
	@echo "Documentation:"
	@echo "  make swagger      - Generate Swagger documentation"
	@echo "  make docs         - Open API documentation in browser"
	@echo ""
	@echo "Utilities:"
	@echo "  make clean        - Clean build artifacts"
	@echo "  make fmt          - Format Go code"
	@echo "  make lint         - Run linter (requires golangci-lint)"
	@echo "  make tidy         - Tidy Go modules"

# Development commands
run:
	go run cmd/server/main.go

build:
	go build -o bin/server cmd/server/main.go

test:
	go test ./...

test-cover:
	go test -cover ./...

test-api:
	@echo "Running comprehensive API tests..."
	@./scripts/test-api.sh

test-api-health:
	@./scripts/test-api.sh health

test-api-auth:
	@./scripts/test-api.sh auth

test-api-products:
	@./scripts/test-api.sh products

test-api-categories:
	@./scripts/test-api.sh categories

# Database commands
seed-all:
	go run cmd/seeder/main.go -all

seed-users:
	go run cmd/seeder/main.go -seed UserSeeder

seed-categories:
	go run cmd/seeder/main.go -seed CategorySeeder

seed-products:
	go run cmd/seeder/main.go -seed ProductSeeder

clear-db:
	go run cmd/seeder/main.go -clear

# Documentation commands
swagger:
	@echo "Generating Swagger documentation..."
	@swag init -g cmd/server/main.go -o docs --parseDependency --parseInternal
	@echo "✅ Swagger documentation generated at docs/"

docs:
	@echo "Opening API documentation..."
	@echo "Swagger UI: http://localhost:8080/swagger/index.html"
	@open http://localhost:8080/swagger/index.html 2>/dev/null || echo "Please open http://localhost:8080/swagger/index.html in your browser"

# Utility commands
clean:
	rm -rf bin/
	go clean

fmt:
	go fmt ./...

lint:
	golangci-lint run

tidy:
	go mod tidy

# Docker commands (if using Docker)
docker-build:
	docker build -t bsmart-backend .

docker-run:
	docker-compose up -d

docker-logs:
	docker-compose logs -f app

docker-stop:
	docker-compose down