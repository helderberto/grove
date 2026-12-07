.PHONY: build test vet fmt lint install

export GOMODCACHE ?= $(HOME)/go/pkg/mod

build:
	go build -o grove .

test:
	go test -race ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

lint:
	@test -z "$$(gofmt -l .)" || { gofmt -l .; exit 1; }
	go vet ./...
	golangci-lint run ./...

install:
	go install .
