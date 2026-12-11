BINARY_NAME := apiserver
BIN_DIR := bin
CMD_PATH := ./cmd/apiserver
GO := go

.PHONY: all build run test test-race clean help

all: build

## build: Compile the apiserver binary into ./bin/apiserver
build:
	@mkdir -p $(BIN_DIR)
	$(GO) build -o $(BIN_DIR)/$(BINARY_NAME) $(CMD_PATH)

## run: Build and run apiserver locally
run: build
	./$(BIN_DIR)/$(BINARY_NAME)

## test: Run unit tests across the repository
test:
	$(GO) test -v ./...

## test-race: Run tests with the Go race detector enabled
test-race:
	$(GO) test -race -v ./...

## clean: Remove built binaries
clean:
	rm -rf $(BIN_DIR)

## help: Display available make targets
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/^## //'