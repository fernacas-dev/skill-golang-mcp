BINARY      := __NAME__
VERSION     := $(shell tr -d '[:space:]' < VERSION)
COMMIT      := $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)$(shell test -n "$$(git status --porcelain -- . ':!release' 2>/dev/null)" && echo -dirty)
DATE        := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS     := -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)
STATICCHECK ?= $(shell command -v staticcheck 2>/dev/null || echo $(HOME)/go/bin/staticcheck)

.PHONY: all build test vet lint fmt check release install clean help

all: check build

## build   Compile ./__NAME__ (the path the MCP registration points to)
build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY) ./cmd/__NAME__

## test    Run the unit and end-to-end tests with the race detector
test:
	go test -race ./...

## vet     Run go vet
vet:
	go vet ./...

## lint    go vet, gofmt check and staticcheck (if installed)
lint: vet
	@test -z "$$(gofmt -l cmd internal)" || { echo "Files need gofmt:"; gofmt -l cmd internal; exit 1; }
	@if [ -x "$(STATICCHECK)" ]; then $(STATICCHECK) ./...; else echo "staticcheck not installed (go install honnef.co/go/tools/cmd/staticcheck@latest)"; fi

## fmt     Format the code
fmt:
	gofmt -w cmd internal

## check   lint + test
check: lint test

## release Build release/ for Linux, macOS and Windows (binaries, packages, checksums)
release: check
	scripts/release.sh

## install Build and register the server in Claude Code (token read from stdin)
install: build
	scripts/install.sh

## clean   Remove the local binary
clean:
	rm -f $(BINARY) $(BINARY).exe

## help    List the targets
help:
	@sed -n 's/^## //p' $(MAKEFILE_LIST)
