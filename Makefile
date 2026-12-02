# Tributary verify gate and developer targets.
# Gate: make verify  (lint + test + build; the web app is built first once web/ exists)
# Install hooks once: make install-hooks

GO ?= go
GOLANGCI_LINT ?= golangci-lint
BINARY ?= tributary
DIST ?= dist
MAIN_PKG ?= ./cmd/tributary
# Exclude gitignored deploy/compose/data bind-mounts that may be root-owned locally.
GO_PKGS ?= ./cmd/... ./internal/...
WEB_DIR ?= web
WEB_EMBED_DIR ?= internal/webui/dist
DOCS_DIR ?= docs
COMPOSE ?= docker compose -f deploy/compose/compose.yaml

# Cross-compile matrix (override as needed)
GOOS_LIST ?= linux darwin
GOARCH_LIST ?= amd64 arm64

.PHONY: help lint vet fmt test test-integration web-test build build-binary build-all web-build verify clean \
	install-hooks docs samples-push check-private-terms stack-up stack-down dev-up dev-down sqlc

help:
	@echo "Targets:"
	@echo "  make verify             - lint + test + build (default gate; CI / lefthook)"
	@echo "  make lint               - golangci-lint run (.golangci.yml)"
	@echo "  make vet                - go vet ./..."
	@echo "  make fmt                - go fmt ./... (+ goimports if installed)"
	@echo "  make test               - unit tests: go test ./..."
	@echo "  make test-integration   - DB-backed tests (-tags integration) against the local stack"
	@echo "  make build              - web build (when web/ exists) + go build ./..."
	@echo "  make build-binary       - CGO_ENABLED=0 binary of cmd/tributary at dist/tributary"
	@echo "  make build-all          - cross-compile into $(DIST)/ ($(GOOS_LIST) x $(GOARCH_LIST))"
	@echo "  make docs               - build the Starlight docs site (docs/, Yarn 4)"
	@echo "  make stack-up/down      - start/stop full Compose stack (db + container app)"
	@echo "  make stack-db           - start ParadeDB only (for source serve / dev-up)"
	@echo "  make dev-up             - DB + migrate + fakeembed + serve + UI + samples (one command)"
	@echo "  make dev-down           - stop dev serve and fakeembed (keeps the database)"
	@echo "  make sqlc               - regenerate internal/store/db from queries/ and migrations/"
	@echo "  make samples-push       - push the public-domain sample corpus to a running server"
	@echo "  make check-private-terms - full private-term scan (tree + history)"
	@echo "  make clean              - remove $(DIST)/"
	@echo "  make install-hooks      - lefthook install"

lint:
	$(GOLANGCI_LINT) run $(GO_PKGS)

vet:
	$(GO) vet ./...

fmt:
	$(GO) fmt ./...
	@command -v goimports >/dev/null 2>&1 && goimports -w . || true

test: web-build
	$(GO) test $(GO_PKGS)

web-test:
	@if [ -f "$(WEB_DIR)/package.json" ]; then \
	  cd "$(WEB_DIR)" && yarn install --immutable && yarn test; \
	else \
	  echo "web-test: $(WEB_DIR)/package.json not present, skipping"; \
	fi

test-integration: web-build
	$(GO) test -tags integration ./...

sqlc:
	$(GO) tool sqlc generate

# Builds the Astro web app and copies it into the Go embed directory.
# Skipped until web/package.json exists (F03).
web-build:
	@if [ -f "$(WEB_DIR)/package.json" ]; then \
	  cd "$(WEB_DIR)" && yarn install --immutable && yarn build && cd - >/dev/null && \
	  rm -rf "$(WEB_EMBED_DIR)" && mkdir -p "$(dir $(WEB_EMBED_DIR))" && cp -R "$(WEB_DIR)/dist" "$(WEB_EMBED_DIR)"; \
	else \
	  echo "web-build: $(WEB_DIR)/package.json not present, skipping"; \
	fi

build: web-build
	$(GO) build $(GO_PKGS)

build-binary:
	@mkdir -p "$(DIST)"
	CGO_ENABLED=0 $(GO) build -o "$(DIST)/$(BINARY)" $(MAIN_PKG)

# Multi-platform binaries (not part of `verify` — run explicitly for releases).
build-all: web-build
	@mkdir -p "$(DIST)"
	@set -e; \
	for goos in $(GOOS_LIST); do \
	  for goarch in $(GOARCH_LIST); do \
	    out="$(DIST)/$(BINARY)-$${goos}-$${goarch}"; \
	    echo "→ $$out"; \
	    GOOS=$${goos} GOARCH=$${goarch} CGO_ENABLED=0 \
	      $(GO) build -trimpath -ldflags="-s -w" -o "$$out" $(MAIN_PKG); \
	  done; \
	done

verify: lint test web-test build

docs:
	@if [ -f "$(DOCS_DIR)/package.json" ]; then \
	  cd "$(DOCS_DIR)" && yarn install --immutable && yarn build; \
	else \
	  echo "docs: $(DOCS_DIR)/package.json not present yet (T04)"; \
	fi

stack-up:
	$(COMPOSE) up -d

# ParadeDB only — use before source `serve` (port 8080) or `make dev-up`.
stack-db:
	@$(COMPOSE) stop tributary 2>/dev/null || true
	$(COMPOSE) up -d db

stack-down:
	$(COMPOSE) down

dev-up:
	scripts/dev-up.sh

dev-down:
	scripts/dev-down.sh

samples-push:
	@if [ -z "$${TRIBUTARY_AUTH__DEV_TOKEN:-}" ]; then \
	  echo "samples-push: export TRIBUTARY_AUTH__DEV_TOKEN (same value as serve)" >&2; \
	  exit 1; \
	fi
	$(GO) run $(MAIN_PKG) push samples/

check-private-terms:
	scripts/check-private-terms.sh --all

clean:
	rm -rf "$(DIST)"

install-hooks:
	lefthook install
