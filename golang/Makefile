# Golang CLI Makefile

# Variables
BINARY_NAME=adviser
BUILD_DIR=build
SRC_DIR=.
PACKAGE_PATH=github.com/timeless/adviser-cli/golang

# Set the default goal when make is run without arguments
.DEFAULT_GOAL := help

# Help command
.PHONY: help
help:
	@echo "Adviser CLI Build System"
	@echo ""
	@echo "Usage:"
	@echo "  make build    - Build the application"
	@echo "  make clean    - Remove build artifacts"
	@echo "  make test     - Run tests"
	@echo "  make lint     - Run linting checks"
	@echo "  make fmt      - Format the code"
	@echo "  make install  - Install the application locally"
	@echo "  make all      - Clean, format, lint, test, and build"

# Build command
.PHONY: build
build:
	@echo "Building..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) $(SRC_DIR)

# Install command
.PHONY: install
install:
	@echo "Installing..."
	go install

# Clean command
.PHONY: clean
clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@go clean

# Test command
.PHONY: test
test:
	@echo "Running tests..."
	go test ./...

# Lint command
.PHONY: lint
lint:
	@echo "Linting..."
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint not installed. Run: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
		exit 1; \
	fi

# Format command
.PHONY: fmt
fmt:
	@echo "Formatting..."
	go fmt ./...

# Run all tasks
.PHONY: all
all: clean fmt lint test build
