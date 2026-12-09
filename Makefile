.PHONY: build test cover vet fmt lint install site-docs release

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

release:
	@test -z "$$(git status --porcelain)" || { echo "release: commit or stash your changes first"; exit 1; }
	@test "$$(git branch --show-current)" = main || { echo "release: run it on main"; exit 1; }
	git pull --ff-only
	v=$$(go run ./tools/release cut) && git commit -qam "chore(release): v$$v" && git tag -a "v$$v" -m "v$$v" && git push origin main "v$$v"
