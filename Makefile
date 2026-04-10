APP := frpcman
MAIN := ./cmd/$(APP)
DIST := dist

GO ?= go
GOFMT ?= gofmt
GOCACHE ?= $(CURDIR)/.gocache
GOMODCACHE ?= $(CURDIR)/.gomodcache

VERSION ?= dev
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BUILD_TIME ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.buildTime=$(BUILD_TIME)

.PHONY: help fmt test build package release-artifacts clean tidy

help:
	@printf "Targets:\n"
	@printf "  make fmt              Format Go source files\n"
	@printf "  make test             Run all tests\n"
	@printf "  make build            Build local binary into ./dist\n"
	@printf "  make package          Build tar.gz archives for Linux amd64/arm64\n"
	@printf "  make release-artifacts Build archives and checksums for release\n"
	@printf "  make tidy             Run go mod tidy\n"
	@printf "  make clean            Remove generated artifacts\n"

fmt:
	$(GOFMT) $$(find ./cmd ./internal -name '*.go' -type f | sort)

test:
	GOCACHE=$(GOCACHE) GOMODCACHE=$(GOMODCACHE) $(GO) test ./...

build:
	mkdir -p $(DIST)
	GOCACHE=$(GOCACHE) GOMODCACHE=$(GOMODCACHE) CGO_ENABLED=0 $(GO) build -ldflags '$(LDFLAGS)' -o $(DIST)/$(APP) $(MAIN)

package:
	rm -rf $(DIST)
	mkdir -p $(DIST)
	set -e; \
	for arch in amd64 arm64; do \
		outdir="$(DIST)/$(APP)-$(VERSION)-linux-$$arch"; \
		mkdir -p "$$outdir"; \
		GOCACHE=$(GOCACHE) GOMODCACHE=$(GOMODCACHE) CGO_ENABLED=0 GOOS=linux GOARCH=$$arch $(GO) build -ldflags '$(LDFLAGS)' -o "$$outdir/$(APP)" $(MAIN); \
		cp config.example.yaml "$$outdir/"; \
		cp frpcman.service "$$outdir/"; \
		cp README.md "$$outdir/"; \
		tar -C "$(DIST)" -czf "$(DIST)/$(APP)-$(VERSION)-linux-$$arch.tar.gz" "$(APP)-$(VERSION)-linux-$$arch"; \
		rm -rf "$$outdir"; \
	done

release-artifacts: package
	cd $(DIST) && sha256sum *.tar.gz > checksums.txt

tidy:
	GOCACHE=$(GOCACHE) GOMODCACHE=$(GOMODCACHE) $(GO) mod tidy

clean:
	rm -rf $(DIST) coverage.out
