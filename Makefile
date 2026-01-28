.PHONY: build run clean test lint install-tools setup-dev migrate swag fmt make-migration

# Variables
APP_NAME=microservice-api
BUILD_DIR=./build/bin
MIGRATIONS_DIR=./migrations

# Build the application
build:
	go build -o $(BUILD_DIR)/$(APP_NAME) ./cmd/api

# Run the application
run:
	go run ./cmd/api

# Clean build artifacts
clean:
	rm -rf $(BUILD_DIR)

# Run tests
test:
	go test -v ./...

# Install required development tools
install-tools:
	@echo "Installing development tools..."
	@echo "Installing golangci-lint..."
	@command -v golangci-lint >/dev/null 2>&1 || go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "Installing swag..."
	@command -v swag >/dev/null 2>&1 || go install github.com/swaggo/swag/cmd/swag@latest
	@echo "✅ All tools installed successfully!"

# Run fmt
fmt:
	gofmt -w .

# Run linter
lint: fmt
	golangci-lint run

# Generate API documentation with swag
swag:
	swag init -g cmd/api/main.go -o api/swagger

# Setup database migrations
migrate:
	go run ./cmd/migrate

# Create a new SQL migration file
# Usage: make make-migration name="create_new_feature_table"
make-migration:
ifndef name
	$(error Usage: make make-migration name="<migration_description>")
endif
	@echo "Creating new migration file for: $(name)..."
	@go run ./scripts/create_migration.go -name "$(name)" -dir "$(MIGRATIONS_DIR)"
	@echo "✅ Migration file created. Please edit the generated SQL file in $(MIGRATIONS_DIR)/"

# Setup full development environment
setup-dev: install-tools
	@echo "✅ Development environment setup complete!"
