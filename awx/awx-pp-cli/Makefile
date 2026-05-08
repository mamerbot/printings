.PHONY: build test lint install clean

build:
	go build -o bin/awx-pp-cli ./cmd/awx-pp-cli

test:
	go test ./...

lint:
	golangci-lint run

install:
	go install ./cmd/awx-pp-cli

clean:
	rm -rf bin/

build-mcp:
	go build -o bin/awx-pp-mcp ./cmd/awx-pp-mcp

install-mcp:
	go install ./cmd/awx-pp-mcp

build-all: build build-mcp
