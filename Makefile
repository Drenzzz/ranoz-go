BINARY_NAME := ranoz-go
MODULE := github.com/Drenzzz/ranoz-go
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
BUILD_DATE := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -s -w \
	-X main.version=$(VERSION) \
	-X main.commit=$(COMMIT) \
	-X main.buildDate=$(BUILD_DATE)

.PHONY: build test vet lint clean install run

build:
	go build -ldflags="$(LDFLAGS)" -o $(BINARY_NAME) .

test:
	go test -v -race ./...

vet:
	go vet ./...

lint:
	golangci-lint run ./...

clean:
	rm -f $(BINARY_NAME)

install: build
	sudo mv $(BINARY_NAME) /usr/local/bin/

run: build
	./$(BINARY_NAME)
