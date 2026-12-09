.PHONY: build test cover vet fmt lint install site-docs

export GOPATH ?= $(HOME)/go

build:
	go build -o grove .

test:
	go test -race ./...

COVER_MIN ?= 90

cover:
	go test -race -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out | awk -v min=$(COVER_MIN) '/^total:/ { sub("%", "", $$3); printf "coverage %s%%, minimum %s%%\n", $$3, min; exit ($$3 < min) }'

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

site-docs:
	go run ./tools/llms
