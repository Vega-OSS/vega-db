.PHONY: all build clean test lint

BIN_DIR := bin
SERVER_BIN := $(BIN_DIR)/vegaserver

all: build

build:
	@mkdir -p $(BIN_DIR)
	go build -o $(SERVER_BIN) ./cmd/vegaserver

clean:
	rm -rf $(BIN_DIR)
