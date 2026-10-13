.PHONY: all build clean test test-v race lint coverage bench integration proto docker-build docker-up docker-down help

BIN_DIR := bin
SERVER_BIN := $(BIN_DIR)/vegaserver
PROXY_BIN := $(BIN_DIR)/vegaproxy
COVERAGE_FILE := coverage.out

all: build

## —— Build ——————————————————————————————————————————————

build:
	@mkdir -p $(BIN_DIR)
	go build -o $(SERVER_BIN) ./cmd/vegaserver
	go build -o $(PROXY_BIN) ./cmd/vegaproxy

clean:
	rm -rf $(BIN_DIR) $(COVERAGE_FILE)

## —— Test ———————————————————————————————————————————————

test:
	go test ./internal/... ./tests/...

test-v:
	go test -v ./internal/... ./tests/...

race:
	go test -race ./internal/... ./tests/...

coverage:
	go test -coverprofile=$(COVERAGE_FILE) -covermode=atomic ./internal/... ./tests/...
	go tool cover -func=$(COVERAGE_FILE) | tail -1


bench:
	go test -bench=. -benchmem ./tests/bench/...

integration:
	go test -v -tags=integration ./tests/integration/...

## —— Lint ———————————————————————————————————————————————

lint:
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint is not installed. Run: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
	fi

## —— Proto ——————————————————————————————————————————————

proto:
	@if command -v buf > /dev/null; then \
		buf generate; \
	else \
		echo "buf is not installed. See https://buf.build/docs/installation"; \
	fi

## —— Docker —————————————————————————————————————————————

docker-build:
	docker build -f Dockerfile.server -t vega-server:latest .
	docker build -f Dockerfile.proxy -t vega-proxy:latest .

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

## —— Help ———————————————————————————————————————————————

help:
	@echo "Available targets:"
	@echo "  build         Build the vegaserver binary"
	@echo "  test          Run unit tests"
	@echo "  test-v        Run unit tests (verbose)"
	@echo "  race          Run tests with race detector"
	@echo "  coverage      Generate test coverage report"
	@echo "  bench         Run benchmarks"
	@echo "  integration   Run integration tests"
	@echo "  lint          Run golangci-lint"
	@echo "  proto         Generate protobuf code"
	@echo "  docker-build  Build Docker image"
	@echo "  docker-up     Start server via docker-compose"
	@echo "  docker-down   Stop server via docker-compose"
	@echo "  clean         Remove build artifacts"
	@echo "  help          Show this help message"
