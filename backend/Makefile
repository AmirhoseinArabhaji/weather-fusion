BINARY_NAME   := weather-fusion
BUILD_DIR     := ./tmp
CMD_DIR       := ./cmd/api

.PHONY: dev build run test test-cover lint tidy clean help

dev: ## Run the API with live reload (Air)
	@which air > /dev/null 2>&1 || go install github.com/air-verse/air@latest
	air

run: build ## Build and run the API binary
	$(BUILD_DIR)/$(BINARY_NAME)

build: ## Build the API binary
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 go build -ldflags="-s -w" -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_DIR)

test: ## Run Go tests with the race detector
	go test -v -race -count=1 ./...

test-cover: ## Run tests and write coverage.out / coverage.html
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

lint: ## Run golangci-lint
	@which golangci-lint > /dev/null 2>&1 || \
	  curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $$(go env GOPATH)/bin
	golangci-lint run ./...

tidy: ## Tidy and verify the Go module
	go mod tidy
	go mod verify

clean: ## Remove build artifacts
	rm -rf $(BUILD_DIR)

help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) \
	  | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'
