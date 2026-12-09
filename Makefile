.PHONY: build test vet fmt lint install site-docs

export GOPATH ?= $(HOME)/go

build:
	go build -o grove .

test:
	go test -race ./...

vet:
	go vet ./...

fmt:
	golangci-lint fmt ./...

lint:
	@test -z "$$(gofmt -l .)" || { gofmt -l .; exit 1; }
	go vet ./...
	golangci-lint run ./...

install:
	go install .

site-docs:
	go run ./tools/llms
