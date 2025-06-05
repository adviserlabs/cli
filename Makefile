# Golang CLI Makefile

# Environment Settings
SHELL := /bin/bash

# Variables
BINARY_NAME=adviser
BUILD_DIR=build
SRC_DIR=.
PACKAGE_PATH=github.com/adviserlabs/cli/golang
CODE_SIGN_TOOL=../lib/jar/code_sign_tool-1.3.2.jar

# Set the default goal when make is run without arguments
.DEFAULT_GOAL := help

# Help command
.PHONY: help
help:
	@echo "Adviser CLI Build System"
	@echo ""
	@echo "Usage:"
	@echo "  make build    - Build the application"
	@echo "  make sign     - Sign generated binaries"
	@echo "  make clean    - Remove build artifacts"
	@echo "  make test     - Run tests"
	@echo "  make lint     - Run linting checks"
	@echo "  make fmt      - Format the code"
	@echo "  make install  - Install the application locally"
	@echo "  make all      - Clean, format, lint, test, and build"

# Version information
GIT_SHORT="$$(git rev-parse --short HEAD)"
VERSION_FLAGS=-ldflags "-X $(PACKAGE_PATH)/cmd.BuildTime=$$(date +'%Y-%m-%d+%H:%M') -X $(PACKAGE_PATH)/cmd.GitCommit=$(GIT_SHORT)"

# Build command
.PHONY: build
build: linux win mac
	@echo "Building..."
	@mkdir -p $(BUILD_DIR)

.PHONY: linux
linux:
	@echo "Building Linux (amd64)."
	GOOS=linux GOARCH=amd64 go build $(VERSION_FLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 $(SRC_DIR)
	@echo "Building Linux (arm64)."
	GOOS=linux GOARCH=arm64 go build $(VERSION_FLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64 $(SRC_DIR)

.PHONY: win
win:
	@echo "Building Windows (amd64)."
	GOOS=windows GOARCH=amd64 go build $(VERSION_FLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe $(SRC_DIR)
	@echo "Building Windows (arm64)."
	GOOS=windows GOARCH=arm64 go build $(VERSION_FLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-arm64.exe $(SRC_DIR)

.PHONY: mac
mac:
	@echo "Building macOS (amd64)."
	GOOS=darwin GOARCH=amd64 go build $(VERSION_FLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 $(SRC_DIR)
	@echo "Building macOS (arm64, Apple Silicon)."
	GOOS=darwin GOARCH=arm64 go build $(VERSION_FLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 $(SRC_DIR)

# Deploy command
.PHONY: deploy
deploy:
	@echo "Deploying to S3..."
	@for i in darwin linux ; do \
		echo " - $$i Builds..."; \
		aws s3 cp build/adviser-$$i-amd64 s3://adviser-public-bucket/ ; \
		aws s3 cp build/adviser-$$i-arm64 s3://adviser-public-bucket/ ; \
		aws s3 cp s3://adviser-public-bucket/adviser-$$i-amd64 s3://adviser-public-bucket/adviser-$$i-amd64-$(GIT_SHORT) ; \
		aws s3 cp s3://adviser-public-bucket/adviser-$$i-arm64 s3://adviser-public-bucket/adviser-$$i-arm64-$(GIT_SHORT) ; \
	done
	@aws s3 cp build/adviser-windows-amd64.exe s3://adviser-public-bucket/
	@aws s3 cp build/adviser-windows-arm64.exe s3://adviser-public-bucket/
	@aws s3 cp s3://adviser-public-bucket/adviser-windows-amd64.exe s3://adviser-public-bucket/adviser-windows-amd64-$(GIT_SHORT).exe
	@aws s3 cp s3://adviser-public-bucket/adviser-windows-arm64.exe s3://adviser-public-bucket/adviser-windows-arm64-$(GIT_SHORT).exe
	@echo ""
	@echo "INFO: URLs For Everything in the Adviser Public Bucket:"
	@aws s3 ls s3://adviser-public-bucket/ | awk '{print "https://adviser-public-bucket.s3.us-east-2.amazonaws.com/" $$4}'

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
	@echo "Removing errant whitespace..."
	@find . -name '*.go' -exec sed -i '' 's/ $$//g' {} \;
	@echo "Do \`git diff\` to understand any changes fmt did."

.PHONY: sign
sign:
	security unlock-keychain -p "${KEYCHAIN_PASSWORD}" "${KEYCHAIN_NAME}"
	security find-identity -v -p codesigning "${KEYCHAIN_NAME}"
	security dump-keychain "${KEYCHAIN_NAME}" | grep 'key=' || echo "Private key not visible"
	codesign --verbose=4 --keychain build.keychain -s "Developer ID Application: Adviser Labs Inc. (7SJSP86HCT)" -v $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 --options=runtime
	spctl -at install $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64

.PHONY: sign-darwin
sign-darwin:
	@if [ -z "${AC_USERNAME}" ] ; then \
		echo "AC_USERNAME environment variable not set.  See README for setup instructions."; \
		exit 1 ; \
	fi
	@if [ -z "${AC_PASSWORD}" ] ; then \
		echo "AC_PASSWORD environment variable not set.  See README for setup instructions."; \
		exit 1; \
	fi
	@for arch in arm64 amd64; do \
		echo "Performing codesigning and notarization for (darwin, $$arch)"; \
		codesign -v $(BUILD_DIR)/$(BINARY_NAME)-darwin-$$arch; \
		if [ $$? != 0 ]; then \
			echo "Signing binary..."; \
			codesign --keychain build.keychain -s "Developer ID Application: Adviser Labs Inc. (7SJSP86HCT)" -v $(BUILD_DIR)/$(BINARY_NAME)-darwin-$$arch --options=runtime ; \
			echo "Creating archive to notarize..."; \
			zip "$(BUILD_DIR)/$(BINARY_NAME)-darwin-$${arch}_signed.zip" $(BUILD_DIR)/$(BINARY_NAME)-darwin-$$arch; \
		else \
			echo "Binary was already signed [or a codesign error occurred, be careful]; skipping signing and zipping..." ; \
		fi; \
		if [ ! -f "$(BUILD_DIR)/$(BINARY_NAME)-darwin-$${arch}_signed.zip" ]; then \
			echo "Creating archive to notarize..."; \
			zip "$(BUILD_DIR)/$(BINARY_NAME)-darwin-$${arch}_signed.zip" $(BUILD_DIR)/$(BINARY_NAME)-darwin-$$arch; \
		fi; \
		spctl -at install $(BUILD_DIR)/$(BINARY_NAME)-darwin-$$arch; \
		if [ $$? != 0 ]; then \
			echo "Submitting archive for Apple notarization (this can take a few minutes)..." ; \
			xcrun notarytool submit "$(BUILD_DIR)/$(BINARY_NAME)-darwin-$${arch}_signed.zip" --apple-id ${AC_USERNAME} --password ${AC_PASSWORD} --team-id 7SJSP86HCT --wait ; \
		else \
			echo "Binary already appears to be notarized, skipping notarization..."; \
		fi; \
		rm -f "$(BUILD_DIR)/$(BINARY_NAME)-darwin-$${arch}_signed.zip"; \
		echo ""; \
	done

.PHONY: sign-windows
sign-windows:
	@for arch in arm64 amd64; do \
		java -jar $(CODE_SIGN_TOOL) sign -username="${SSLCOM_USERNAME}" -password="${SSLCOM_PASSWORD}" -input_file_path=$(BUILD_DIR)/$(BINARY_NAME)-windows-$${arch}.exe -output_dir_path=$(BUILD_DIR)/signed/ -program_name=Adviser -totp_secret="${SSLCOM_TOTP_SECRET}"; \
		mv $(BUILD_DIR)/signed/$(BINARY_NAME)-windows-$${arch}.exe $(BUILD_DIR)/ ; \
	done
	@rm -rf signed

# Run all tasks
.PHONY: all
all: clean fmt lint test build
