.PHONY: all build clean test test-v race lint

BIN_DIR := bin
SERVER_BIN := $(BIN_DIR)/vegaserver

all: build

build:
	@mkdir -p $(BIN_DIR)
	go build -o $(SERVER_BIN) ./cmd/vegaserver

test:
	go test ./...

test-v:
	go test -v ./...

race:
	go test -race ./...

lint:
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint is not installed. Run: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
	fi

clean:
	rm -rf $(BIN_DIR)
