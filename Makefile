APP_NAME=qubetics-healthcheck
PKG=github.com/CosmosCoder25/$(APP_NAME)
BUILD_DIR=bin

GOFILES=$(shell find . -type f -name '*.go' -not -path "./vendor/*")

.PHONY: all build run clean lint test deps healthcheck-test

all: build

## Build the binary
build:
	@echo ">> Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(APP_NAME) ./cmd

## Run the service
run: build
	@echo ">> Running $(APP_NAME)..."
	@./$(BUILD_DIR)/$(APP_NAME)

## Clean build artifacts
clean:
	@echo ">> Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR)

## Run gofmt and go vet
lint:
	@echo ">> Linting code..."
	@gofmt -s -w $(GOFILES)
	@go vet ./...

## Run unit tests
test:
	@echo ">> Running tests..."
	@go test ./... -v

## Download go modules
deps:
	@echo ">> Downloading dependencies..."
	@go mod tidy

## Run in Docker (optional, if you add Dockerfile)
docker-build:
	@echo ">> Building Docker image..."
	@docker build -t $(APP_NAME):latest .

docker-run:
	@echo ">> Running Docker container..."
	@docker run -p 8080:8080 $(APP_NAME):latest

## Quick healthcheck test with curl
healthcheck-test:
	@echo ">> Testing healthcheck API..."
	curl -X POST http://localhost:8080/healthcheck \
		-H "Content-Type: application/json" \
		-d '{"rpc_endpoint":"http://150.40.237.123:26657","lag_tolerance":5,"reference_rpc":"http://49.0.247.123:26657","check_sync_status":true}'
