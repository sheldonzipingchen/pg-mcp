# PostgreSQL MCP Server Makefile

# Build variables
BINARY_NAME=pgmcp
BUILD_DIR=bin
CMD_DIR=cmd/pgmcp
GO_FILES=$(shell find . -name '*.go' -type f)
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME=$(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
GIT_COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# Go build flags
LDFLAGS=-ldflags "-X main.Version=$(VERSION) -X main.BuildDate=$(BUILD_TIME) -X main.GitCommit=$(GIT_COMMIT)"

# Default target
.PHONY: all
all: build

# Build the binary
.PHONY: build
build: $(BUILD_DIR)/$(BINARY_NAME)

$(BUILD_DIR)/$(BINARY_NAME): $(GO_FILES)
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) ./$(CMD_DIR)
	@echo "Build complete: $(BUILD_DIR)/$(BINARY_NAME)"
	@echo "Signing binary for macOS..."
	@codesign --force --deep -s - $(BUILD_DIR)/$(BINARY_NAME) 2>/dev/null || true
	@echo "Code signing complete"

# Install the binary
.PHONY: install
install:
	@echo "Installing $(BINARY_NAME)..."
	go install $(LDFLAGS) ./$(CMD_DIR)
	@echo "Installed to $(shell go env GOPATH)/bin/$(BINARY_NAME)"

# Run tests
.PHONY: test
test:
	@echo "Running tests..."
	go test -v -race -coverprofile=coverage.out ./...
	@echo "Test coverage:"
	go tool cover -func=coverage.out | grep total

# Run tests with coverage report
.PHONY: test-coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -v -race -coverprofile=coverage.out -covermode=atomic ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run linting
.PHONY: lint
lint:
	@echo "Running linters..."
	golangci-lint run ./...
	@echo "Linting complete"

# Format code
.PHONY: fmt
fmt:
	@echo "Formatting code..."
	go fmt ./...
	goimports -w .
	@echo "Formatting complete"

# Clean build artifacts
.PHONY: clean
clean:
	@echo "Cleaning..."
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html
	@echo "Clean complete"

# Run go mod tidy
.PHONY: tidy
tidy:
	@echo "Tidying go.mod..."
	go mod tidy
	@echo "Tidy complete"

# Download dependencies
.PHONY: deps
deps:
	@echo "Downloading dependencies..."
	go mod download
	@echo "Dependencies downloaded"

# Verify dependencies
.PHONY: verify
verify:
	@echo "Verifying dependencies..."
	go mod verify
	@echo "Verification complete"

# Run the server
.PHONY: run
run: build
	@echo "Starting server..."
	$(BUILD_DIR)/$(BINARY_NAME)

# Run integration tests
.PHONY: test-integration
test-integration: build
	@echo "Running integration tests..."
	@chmod +x scripts/test.sh
	@./scripts/test.sh

# Start test database
.PHONY: db-start
db-start:
	@echo "Starting test PostgreSQL database..."
	@docker run -d --name pg-mcp-test \
		-e POSTGRES_PASSWORD=test123 \
		-e POSTGRES_DB=testdb \
		-p 5432:5432 \
		postgres:16 2>/dev/null || echo "Database already running"
	@echo "Waiting for database to be ready..."
	@sleep 3
	@echo "Database ready at localhost:5432"

# Stop test database
.PHONY: db-stop
db-stop:
	@echo "Stopping test PostgreSQL database..."
	@docker stop pg-mcp-test 2>/dev/null || echo "Database not running"
	@docker rm pg-mcp-test 2>/dev/null || echo "Container already removed"

# Clean test database
.PHONY: db-clean
db-clean: db-stop
	@echo "Cleaning up test database..."
	@docker volume rm pg-mcp-test-data 2>/dev/null || echo "No volume to remove"

# Build for multiple platforms
.PHONY: build-all
build-all: clean
	@echo "Building for multiple platforms..."
	@mkdir -p $(BUILD_DIR)
	@echo "Building for linux/amd64..."
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 ./$(CMD_DIR)
	@echo "Building for linux/arm64..."
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64 ./$(CMD_DIR)
	@echo "Building for darwin/amd64..."
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 ./$(CMD_DIR)
	codesign --force --deep -s - $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 2>/dev/null || true
	@echo "Building for darwin/arm64..."
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 ./$(CMD_DIR)
	codesign --force --deep -s - $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 2>/dev/null || true
	@echo "Building for windows/amd64..."
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe ./$(CMD_DIR)
	@echo "Cross-platform builds complete"

# Docker build
.PHONY: docker-build
docker-build:
	@echo "Building Docker image..."
	docker build -t pgmcp:$(VERSION) .
	docker tag pgmcp:$(VERSION) pgmcp:latest
	@echo "Docker image built: pgmcp:$(VERSION)"

# Show help
.PHONY: help
help:
	@echo "PostgreSQL MCP Server - Makefile"
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@echo "  all           Build the binary (default)"
	@echo "  build         Build the binary"
	@echo "  install       Install the binary to GOPATH/bin"
	@echo "  test          Run tests"
	@echo "  test-coverage Run tests with coverage report"
	@echo "  lint          Run linters"
	@echo "  fmt           Format code"
	@echo "  clean         Clean build artifacts"
	@echo "  tidy          Run go mod tidy"
	@echo "  deps          Download dependencies"
	@echo "  verify        Verify dependencies"
	@echo "  run           Build and run the server"
	@echo "  build-all     Build for multiple platforms"
	@echo "  docker-build  Build Docker image"
	@echo "  help          Show this help message"
