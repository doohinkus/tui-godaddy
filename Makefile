.PHONY: build run clean test lint

BINARY_NAME=tui-godaddy-cname

build:
	go build -o $(BINARY_NAME) ./cmd/app

run: build
	./$(BINARY_NAME)

clean:
	rm -f $(BINARY_NAME)
	go clean

test:
	go test ./...

lint:
	golangci-lint run ./...

deps:
	go mod download
	go mod tidy

fmt:
	go fmt ./...

all: fmt lint build
