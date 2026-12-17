# Tributary verify gate and developer targets.
# Gate: make verify (lint, test, web test, web build, and the Go build).
# The web build is its own step. Install hooks once: make install-hooks

GO ?= go -C backend
GOLANGCI_LINT ?= golangci-lint
BINARY ?= tributary
DIST ?= dist
# The version stamped into a release binary. A debug bundle records it so a run
# can be traced back to a commit; an unstamped binary reports "dev" instead.
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS ?= -s -w -X github.com/commoddity/tributary/backend/buildinfo.version=$(VERSION)
MAIN_PKG ?= ./cmd/tributary
CLI_PKG ?= ./cmd/tributary-cli
GO_PKGS ?= ./...
SQLC_CONFIG ?= database/sqlc/sqlc.yaml
WEB_DIR ?= frontend
DOCS_DIR ?= docs
COMPOSE ?= docker compose -f docker/compose/compose.yaml

# Cross-compile matrix (override as needed)
GOOS_LIST ?= linux darwin
GOARCH_LIST ?= amd64 arm64

.PHONY: help lint lint-comments lint-boundaries lint-numerals lint-subject lint-guard lint-channels lint-e2e-live lint-release lint-home home-up home-down home-logs home-migrate home-import home-token home-backup home-restore vet fmt test test-integration test-e2e web-test web-lint web-typecheck build build-binary build-all web-build verify verify-fast verify-all clean \
	install-hooks docs samples-push check-private-terms stack-up stack-down dev-up dev-down sqlc sqlc-generate sqlc-check erd erd-check \
	auth-up auth-down auth-status auth-certs auth-trust-system quickstart \
	db-create db-use db-list db-which db-count eval-retrieval eval-run eval-floor

help:
	@echo "Targets:"
	@echo "  make verify             - every gate: lint, checks, test, web, build"
	@echo "  make lint               - golangci-lint run (.golangci.yml)"
	@echo "  make lint-comments      - comments outside .cursor/rules/comments.mdc"
	@echo "  make lint-boundaries    - os.Getenv, database/sqlc and sentinel-error boundaries"
	@echo "  make lint-numerals      - bare five-digit literals in Go"
	@echo "  make lint-subject       - the commit-subject check still accepts and refuses"
	@echo "  make lint-e2e-live      - live-stack specs listed in playwright.config.ts"
	@echo "  make lint-release       - workflow pinning, permissions and release config"
	@echo "  make vet                - go vet ./..."
	@echo "  make fmt                - go fmt ./... (+ goimports if installed)"
	@echo "  make test               - unit tests: go test ./..."
	@echo "  make test-integration   - DB-backed tests (-tags integration) against the local stack"
	@echo "  make test-e2e           - browser proof (Playwright); not part of verify"
	@echo "  make verify-all         - verify + integration + e2e (run once per feature close-out)"
	@echo "  make build              - go build ./... (cmd/tributary and cmd/tributary-cli)"
	@echo "  make build-binary       - CGO_ENABLED=0 API server at dist/tributary"
	@echo "  make build-all          - cross-compile into $(DIST)/ ($(GOOS_LIST) x $(GOARCH_LIST))"
	@echo "  make web-lint           - eslint over frontend/src, e2e and server tests"
	@echo "  make web-typecheck      - vue-tsc with the app project"
	@echo "  make web-test           - vitest unit suite"
	@echo "  make web-build          - production Vite build"
	@echo "  make docs               - build the Starlight docs site (docs/, Yarn 4)"
	@echo "  make stack-up/down      - start/stop full Compose stack (db + container app)"
	@echo "  make stack-db           - start ParadeDB only (for source serve / dev-up)"
	@echo "  make quickstart         - ask for API keys, then start Tributary with the sample library"
	@echo "  make dev-up             - DB + migrate + auth + fakeembed + API + Vite + samples (one command)"
	@echo "  make dev-down           - stop the API, Vite, and fakeembed (keeps the database)"
	@echo "  make auth-certs         - create the local dev CA and server certificate (once)"
	@echo "  make auth-trust-system  - trust the CA system-wide (needs sudo; fixes every browser)"
	@echo "  make auth-up            - start the local auth server (zeroauthy) alone; dev-up does this for you"
	@echo "  make auth-down          - stop the auth server and discard its data"
	@echo "  make auth-status        - show the auth server and the values .env.local needs"
	@echo "  make sqlc               - regenerate backend/database/sqlc and the schema ERD"
	@echo "  make erd                - regenerate the Mermaid ERD on the docs schema page"
	@echo "  make samples-push       - push the public-domain sample corpus to a running server"
	@echo "  make check-private-terms - full private-term scan (tree + history)"
	@echo "  make fixture-terms      - keep corpus vocabulary out of code and fixtures"
	@echo "  make clean              - remove $(DIST)/"
	@echo "  make install-hooks      - lefthook install"

lint:
	cd backend && $(GOLANGCI_LINT) run ./...

# The comment policy in .cursor/rules/comments.mdc. One check for Go, Vue, SQL,
# shell and YAML, so the hook and this target cannot disagree.
lint-comments:
	@python3 scripts/lint-comments.py --selftest
	@python3 scripts/lint-comments.py --all

lint-boundaries:
	@python3 scripts/lint-boundaries.py --all

lint-numerals:
	@python3 scripts/lint-numerals.py --all

lint-subject:
	@sh scripts/lint-commit-subject.sh --selftest

lint-guard:
	@sh scripts/test-guard-shell.sh

lint-channels:
	@python3 scripts/lint-config-channels.py --selftest
	@python3 scripts/lint-config-channels.py

lint-e2e-live:
	@python3 scripts/lint-e2e-live.py

lint-release:
	@python3 scripts/lint-release-config.py --selftest
	@python3 scripts/lint-release-config.py

lint-home:
	@python3 scripts/lint-home-compose.py --selftest
	@python3 scripts/lint-home-compose.py
	@sh scripts/test-home-guard.sh

vet:
	$(GO) vet $(GO_PKGS)

fmt:
	$(GO) fmt ./...
	@command -v goimports >/dev/null 2>&1 && goimports -w backend || true

test:
	$(GO) test $(GO_PKGS)

web-test: web-deps
	@if [ -f "$(WEB_DIR)/package.json" ]; then \
	  cd "$(WEB_DIR)" && yarn test; \
	else \
	  echo "web-test: $(WEB_DIR)/package.json not present, skipping"; \
	fi

web-lint: web-deps
	@if [ -f "$(WEB_DIR)/eslint.config.js" ]; then \
	  cd "$(WEB_DIR)" && yarn eslint .; \
	else \
	  echo "web-lint: $(WEB_DIR)/eslint.config.js not present, skipping"; \
	fi

web-typecheck: web-deps
	@if [ -f "$(WEB_DIR)/package.json" ]; then \
	  cd "$(WEB_DIR)" && yarn typecheck; \
	else \
	  echo "web-typecheck: $(WEB_DIR)/package.json not present, skipping"; \
	fi

# One install for every web target, keyed on the lockfile, so four targets share
# it instead of each running `yarn install --immutable` for ~1.2s.
WEB_STAMP := $(WEB_DIR)/node_modules/.install-stamp
web-deps: $(WEB_STAMP)

$(WEB_STAMP): $(WEB_DIR)/package.json $(WEB_DIR)/yarn.lock
	@if [ -f "$(WEB_DIR)/package.json" ]; then \
	  cd "$(WEB_DIR)" && yarn install --immutable && touch node_modules/.install-stamp; \
	else \
	  echo "web-deps: $(WEB_DIR)/package.json not present, skipping"; \
	fi

test-integration:
	$(GO) test -p 1 -tags integration $(GO_PKGS)

test-e2e:
	cd "$(WEB_DIR)" && yarn install --immutable && \
	  if [ -n "$$CI" ]; then \
	    sudo apt-get update && \
	    yarn playwright install --with-deps --only-shell chromium; \
	  else yarn playwright install --only-shell chromium; fi && \
	  yarn test:e2e

# Everything CI runs, in the order that fails fastest: the cheap gates first, the
# DB and browser proofs last. A feature close-out runs this once so a broken
# integration test or a stale e2e selector is found here rather than in CI.
verify-all: verify test-integration test-e2e

# Pinned to the version named in the generated header. A different version
# rewrites that header and reflows unrelated files, burying the real change.
SQLC_VERSION ?= v1.31.1
SQLC_BIN_DIR ?= /tmp/sqlc-bin

# sqlc-generate is the sqlc binary step alone. sqlc-check runs it in a scratch
# directory that has only the SQL sources, so it cannot also run erd (which needs
# the repo's Markdown hosts and tributary-cli erd).
sqlc-generate:
	@# `go tool sqlc` needs its own module's go.sum entries, which a sandbox that
	@# cannot fetch them will refuse. Falling back to a pinned binary keeps the
	@# generated output correct and, more importantly, removes the temptation to
	@# hand-edit backend/database/sqlc/*.sql.go when the tool will not run.
	@if $(GO) tool sqlc generate -f $(SQLC_CONFIG) 2>/dev/null; then :; else \
		echo "go tool sqlc failed; installing pinned sqlc $(SQLC_VERSION)"; \
		GOBIN=$(SQLC_BIN_DIR) $(GO) install github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION) && \
		cd backend && $(SQLC_BIN_DIR)/sqlc generate -f $(SQLC_CONFIG); \
	fi

# sqlc regenerates the query bindings and the schema ERD together so a migration
# change cannot update one without the other.
sqlc: sqlc-generate erd

# erd regenerates the Mermaid entity-relationship diagram from backend/database/migrations/.
erd:
	$(GO) run ./cmd/tributary-cli erd

erd-check:
	$(GO) run ./cmd/tributary-cli erd --check

# sqlc-check fails when backend/database/sqlc does not match queries and migrations.
# Generated output that has drifted from its source means someone edited it by
# hand, and the next regeneration will silently throw that work away.
#
# It regenerates into a scratch copy rather than in place: running the generator
# against the working tree would either clobber uncommitted work or, if it
# refused to run on a dirty tree, fail on the ordinary case of "I edited the
# queries and am about to commit both".
#
# The comparison is generated-vs-source, not working-tree-vs-HEAD. Comparing
# against HEAD fails the pre-commit hook by construction: the SQL change being
# committed is not in HEAD yet, so the committed generated code can never match
# it. What actually matters is that regenerating the SQL in the tree produces
# exactly the generated code in the tree.
#
# erd-check runs against the working tree (not the scratch copy): the diagram
# lives in Markdown hosts that are not copied into the temp dir, and it must
# already match the migrations that are about to be committed.
.PHONY: sqlc-check
sqlc-check:
	@tmp=$$(mktemp -d); \
	trap 'rm -rf "$$tmp"' EXIT; \
	mkdir -p "$$tmp/database/sqlc"; \
	cp -a backend/database/queries backend/database/migrations "$$tmp/database/" || { echo "sqlc-check: cannot copy sources"; exit 1; }; \
	cp backend/database/sqlc/sqlc.yaml "$$tmp/database/sqlc/sqlc.yaml" || { echo "sqlc-check: cannot copy sources"; exit 1; }; \
	SQLC_CONFIG="$$tmp/database/sqlc/sqlc.yaml" $(MAKE) --no-print-directory -f "$(CURDIR)/Makefile" sqlc-generate \
	  || { echo "sqlc-check: regeneration failed"; exit 1; }; \
	if ! /usr/bin/diff -r -q "$$tmp/database/sqlc" "$(CURDIR)/backend/database/sqlc" >/dev/null; then \
	  echo "backend/database/sqlc does not match its queries and migrations:"; \
	  /usr/bin/diff -r -q "$$tmp/database/sqlc" "$(CURDIR)/backend/database/sqlc" | sed 's|^|  |' | head -10; \
	  echo "run 'make sqlc' and commit the result"; exit 1; \
	fi; \
	echo "sqlc output matches its source"; \
	cd "$(CURDIR)" && $(MAKE) --no-print-directory erd-check

# Builds the web app in frontend/. Output stays in frontend/dist.
# Skipped until frontend/package.json exists.
web-build: web-deps
	@if [ -f "$(WEB_DIR)/package.json" ]; then \
	  cd "$(WEB_DIR)" && yarn build; \
	else \
	  echo "web-build: $(WEB_DIR)/package.json not present, skipping"; \
	fi

build:
	$(GO) build $(GO_PKGS)

build-binary:
	@mkdir -p "$(DIST)"
	# An absolute path: GO runs with -C backend, so a relative -o would land inside
	# backend/ and leave the dist/tributary the CLI commands run stale.
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags="$(LDFLAGS)" -o "$(CURDIR)/$(DIST)/$(BINARY)" $(MAIN_PKG)

# Multi-platform binaries (not part of `verify` — run explicitly for releases).
build-all:
	@mkdir -p "$(DIST)"
	@set -e; \
	for goos in $(GOOS_LIST); do \
	  for goarch in $(GOARCH_LIST); do \
	    out="$(CURDIR)/$(DIST)/$(BINARY)-$${goos}-$${goarch}"; \
	    echo "→ $$out"; \
	    GOOS=$${goos} GOARCH=$${goarch} CGO_ENABLED=0 \
	      $(GO) build -trimpath -ldflags="$(LDFLAGS)" -o "$$out" $(MAIN_PKG); \
	  done; \
	done

verify: lint lint-comments lint-boundaries lint-numerals lint-subject lint-guard lint-channels lint-e2e-live lint-release lint-home sqlc-check test web-lint web-typecheck web-test web-build build fixture-terms

# What the pre-commit hook runs. It keeps the checks that catch the mistakes that
# actually happen — the comment policy, import boundaries, generated-code drift, a
# broken build, a bad Vue binding — and drops the three heaviest (go test, yarn
# test, yarn build), which is 38s of the 55s. The full `verify` runs on push.
# The comment and fixture-term scans are absent here because the hook runs their
# --staged forms itself; running them --all again is the same work twice.
verify-fast: lint lint-boundaries lint-numerals lint-subject lint-guard lint-channels lint-e2e-live lint-release lint-home sqlc-check build web-typecheck

docs:
	@if [ -f "$(DOCS_DIR)/package.json" ]; then \
	  cd "$(DOCS_DIR)" && yarn install --immutable && yarn build; \
	else \
	  echo "docs: $(DOCS_DIR)/package.json not present, skipping"; \
	fi

stack-up:
	$(COMPOSE) up -d

# ParadeDB only — use before source `serve` (port 8080) or `make dev-up`.
stack-db:
	@$(COMPOSE) stop tributary 2>/dev/null || true
	$(COMPOSE) up -d db

stack-down:
	$(COMPOSE) down

HOME_COMPOSE ?= docker compose -f docker/home/compose.yaml --env-file docker/home/.env
home-up:
	@[ -f docker/home/.env ] || { echo "home-up: missing docker/home/.env; copy docker/home/.env.example and fill it" >&2; exit 1; }
	$(HOME_COMPOSE) up -d
home-down:
	$(HOME_COMPOSE) down
home-logs:
	$(HOME_COMPOSE) logs -f

# Apply the embedded schema migrations to the home database.
home-migrate:
	$(HOME_COMPOSE) run --rm tributary-cli migrate

# A corpus import into tributary-prod-db is paid (DeepInfra embeddings) and must
# state a confirmed cap. HOME_IMPORT_ARGS carries the import subcommand and
# flags, for example: HOME_IMPORT_ARGS="import manifest /import/manifest.jsonl --kind article".
HOME_IMPORT_ARGS ?=
HOME_IMPORT_ROOT ?= .private/home-import
home-import:
	@if [ -z '$(HOME_COST_CAP_USD)' ]; then \
	  echo "home-import: state the confirmed cap, e.g. make home-import HOME_COST_CAP_USD=5.00 HOME_IMPORT_ARGS=..." >&2; exit 1; \
	fi
	@if [ -z '$(HOME_IMPORT_ARGS)' ]; then \
	  echo "home-import: set HOME_IMPORT_ARGS to the import invocation" >&2; exit 1; \
	fi
	@mkdir -p '$(HOME_IMPORT_ROOT)'
	@echo "→ home-import with confirmed cap $(HOME_COST_CAP_USD) USD"
	HOME_IMPORT_ROOT='$(abspath $(HOME_IMPORT_ROOT))' $(HOME_COMPOSE) run --rm \
	  tributary-cli $(HOME_IMPORT_ARGS)

# Mint an ingest:write token from the home auth server for the CLI; prints only
# the token. Export it as TRIBUTARY_AUTH__PUSH_TOKEN in docker/home/.env.
home-token:
	@$(HOME_COMPOSE) exec -T tributary-auth node -e \
	  "fetch('https://localhost:8443/oauth/token',{method:'POST',headers:{'content-type':'application/json'},body:JSON.stringify({grant_type:'client_credentials',client_id:'tributary-ingest',client_secret:process.env.ZEROAUTHY_INGEST_SECRET,audience:'https://api.example.test'})}).then(r=>r.json()).then(j=>{if(!j.access_token){console.error(j);process.exit(1)}console.log(j.access_token)})"

# Back up the home database to a gitignored local directory; never pushed.
HOME_BACKUP_DIR ?= .private/home-backups
home-backup:
	@mkdir -p '$(HOME_BACKUP_DIR)'
	$(HOME_COMPOSE) exec -T tributary-db \
	  pg_dump -U $${TRIBUTARY_DB_USER:-tributary} -d $${TRIBUTARY_DB_NAME:-tributary} -Fc \
	  > '$(HOME_BACKUP_DIR)/tributary-prod-db-$$(date -u +%Y%m%dT%H%M%SZ).dump'
	@echo "→ backup written under $(HOME_BACKUP_DIR)/ (gitignored)"
home-restore:
	@if [ -z '$(HOME_BACKUP)' ]; then \
	  echo "home-restore: set HOME_BACKUP to a .dump file from home-backup" >&2; exit 1; \
	fi
	$(HOME_COMPOSE) exec -T tributary-db \
	  pg_restore -U $${TRIBUTARY_DB_USER:-tributary} -d $${TRIBUTARY_DB_NAME:-tributary} --clean --if-exists \
	  < '$(HOME_BACKUP)'

# Database lifecycle. The Postgres files live in the named Docker volume
# `tributary_tributary-db`, not in a directory in this repository.
#
# DB ?= development  which database inside that volume to act on
DB ?= development
DB_USER ?= tributary
# The host-side URL migrations use. The container reaches the same server at
# `db:5432`; from here it is the loopback port compose publishes.
DB_URL ?= postgres://$(DB_USER):$(DB_USER)@127.0.0.1:5432/$(DB)?sslmode=disable
# The config migrations read. It must be a file this repository keeps current;
# an operator's local tributary.yaml may hold keys a newer binary rejects.
DB_CONFIG ?= tributary.example.yaml

# The eval targets read EVAL_DB, never DB. Two variables so a command that sets DB
# for a development task cannot redirect an eval into the development corpus.
EVAL_DB ?= test_evals
EVAL_DB_URL ?= postgres://$(DB_USER):$(DB_USER)@127.0.0.1:5432/$(EVAL_DB)?sslmode=disable
# Absolute, because GO carries `-C backend`: a repo-root path resolves to
# backend/backend/..., and evals.OutputDir refuses a relative out path that does
# not contain backend/evals/out.
EVAL_SET ?= $(CURDIR)/backend/evals/sample/questions.yaml
EVAL_OUT ?= $(CURDIR)/backend/evals/out
EVAL_CONTROLS ?= .private/evals/controls/baseline-set
FLOOR_FILE ?= backend/evals/floor.yaml
BASELINES ?= grounded,plain_llm
# Keys live in the gitignored .env.local, which `go run` does not read on its own.
# Without it the embedder has no key and every search fails as `internal`, which
# looks like a retrieval bug rather than a missing credential.
ENV_LOCAL ?= .env.local

# The database that holds the operator's real data. db-reset refuses to drop it
# without ALLOW_DEV_WIPE=yes, so the sample/eval workflow cannot destroy it by
# being run with the wrong variable.
DEV_DB ?= development

# db-reset drops and recreates one database, then migrates it. It asks for the name first.
.PHONY: db-reset
db-reset:
	@printf 'This drops and recreates database "%s". Type the database name to continue: ' '$(DB)'; \
	read -r answer; \
	if [ "$$answer" != '$(DB)' ]; then \
	  echo "aborted: got '$$answer', expected '$(DB)'"; \
	  exit 1; \
	fi
	@if [ "$(DB)" = "$(DEV_DB)" ] && [ "$(ALLOW_DEV_WIPE)" != "yes" ]; then \
	  echo "refusing: '$(DB)' is the development database, which holds real data." >&2; \
	  echo "to drop it deliberately, run:" >&2; \
	  echo "  make db-reset DB=$(DB) ALLOW_DEV_WIPE=yes" >&2; \
	  echo "the sample corpus is a separate database and needs none of this." >&2; \
	  exit 1; \
	fi
	@$(COMPOSE) exec -T db psql -U $(DB_USER) -d postgres -v ON_ERROR_STOP=1 \
		-c "DROP DATABASE IF EXISTS $(DB) WITH (FORCE)" \
		-c "CREATE DATABASE $(DB) OWNER $(DB_USER)"
	@TRIBUTARY_DB__URL='$(DB_URL)' $(GO) run $(CLI_PKG) migrate --config $(DB_CONFIG)

# db-limits prints the spend guard; db-limits-reset restores daily_quick 20,
# daily_research 1, cap $20.
.PHONY: db-limits
db-limits:
	@$(COMPOSE) exec -T db psql -U $(DB_USER) -d $(DB) -c \
		"SELECT daily_quick, daily_research, monthly_cap_usd, updated_at FROM usage_settings"

.PHONY: db-limits-reset
db-limits-reset:
	@$(COMPOSE) exec -T db psql -U $(DB_USER) -d $(DB) -c \
		"UPDATE usage_settings SET daily_quick = 20, daily_research = 1, \
		 monthly_cap_usd = 20.00, updated_at = now() WHERE id"
	@$(MAKE) --no-print-directory db-limits

# db-count prints what is currently stored, which is the quickest answer to
# "did that import actually land".
.PHONY: db-count
db-count:
	@$(COMPOSE) exec -T db psql -U $(DB_USER) -d $(DB) -tAc \
		"SELECT 'documents '||count(*) FROM documents UNION ALL \
		 SELECT 'chunks '||count(*) FROM chunks UNION ALL \
		 SELECT 'providers '||coalesce(string_agg(slug,',' ORDER BY slug),'(none)') FROM providers"

# Anything that can destroy data names its database, and an eval never defaults to development.
define require_database
	@$(COMPOSE) exec -T db psql -U $(DB_USER) -d postgres -tAc \
		"SELECT 1 FROM pg_database WHERE datname = '$(1)'" | grep -q 1 \
		|| { echo "no database '$(1)'; create it with 'make db-create DB=$(1)'" >&2; exit 1; }
endef

# db-list shows every database with its document count.
db-list:
	@printf '%-20s %-10s %s\n' DATABASE DOCUMENTS PROVIDERS
	@for name in $$($(COMPOSE) exec -T db psql -U $(DB_USER) -d postgres -tAc \
		"SELECT datname FROM pg_database WHERE datistemplate = false ORDER BY 1"); do \
		docs=$$($(COMPOSE) exec -T db psql -U $(DB_USER) -d "$$name" -tAc \
			"SELECT count(*) FROM documents" 2>/dev/null); \
		prov=$$($(COMPOSE) exec -T db psql -U $(DB_USER) -d "$$name" -tAc \
			"SELECT coalesce(string_agg(slug,',' ORDER BY slug),'(none)') FROM providers" 2>/dev/null); \
		printf '%-20s %-10s %s\n' "$$name" "$${docs:--}" "$${prov:--}"; \
	done

# db-which prints which database the eval targets and which development uses.
db-which:
	@echo "eval    $(EVAL_DB)"
	@echo "dev     $(DB)"
	@if [ "$(EVAL_DB)" = "$(DB)" ]; then \
		echo "WARNING: eval and dev target the same database" >&2; \
	fi

# db-create makes an empty database and migrates it, and refuses one that already exists.
db-create:
	@$(COMPOSE) exec -T db psql -U $(DB_USER) -d postgres -tAc \
		"SELECT 1 FROM pg_database WHERE datname = '$(DB)'" | grep -q 1 \
		&& { echo "database '$(DB)' already exists; nothing to do" >&2; exit 1; } || true
	@$(COMPOSE) exec -T db psql -U $(DB_USER) -d postgres -v ON_ERROR_STOP=1 \
		-c "CREATE DATABASE $(DB) OWNER $(DB_USER)"
	@TRIBUTARY_DB__URL='$(DB_URL)' $(GO) run $(CLI_PKG) migrate --config $(DB_CONFIG)
	@echo "created $(DB); put data in it with 'make eval-load' or 'make samples-push DB=$(DB)'"

# eval-load puts the committed sample corpus into EVAL_DB, never into development.
eval-load:
	@if [ "$(EVAL_DB)" = "$(DEV_DB)" ]; then \
		echo "refusing to load the sample corpus into '$(EVAL_DB)': that is the development database" >&2; \
		echo "set EVAL_DB to a database of its own, for example: make eval-load EVAL_DB=test_evals" >&2; \
		exit 1; \
	fi
	$(call require_database,$(EVAL_DB))
	@if [ -z "$${TRIBUTARY_AUTH__PUSH_TOKEN:-}" ]; then \
		echo "eval-load: export TRIBUTARY_AUTH__PUSH_TOKEN (an access token with ingest:write)" >&2; \
		exit 1; \
	fi
	@echo "loading samples/ into $(EVAL_DB)"
	@TRIBUTARY_DB__URL='$(EVAL_DB_URL)' $(GO) run $(CLI_PKG) push samples/

# eval-ingest surveys the extraction shape of a manifest of local EPUBs with no
# model, database or network. The manifest is operator material; point
# INGEST_MANIFEST at it.
INGEST_MANIFEST ?= .private/ingest-manifest.jsonl
eval-ingest:
	@if [ ! -f '$(INGEST_MANIFEST)' ]; then \
		echo "eval-ingest: no manifest at $(INGEST_MANIFEST); set INGEST_MANIFEST to a JSONL manifest of local EPUBs" >&2; \
		exit 1; \
	fi
	$(GO) run $(CLI_PKG) eval ingest --manifest $(CURDIR)/$(INGEST_MANIFEST) --out $(CURDIR)/backend/evals/out/ingest


# eval-ingest-stored proves a repeated import rewrites rows under a changed
# fingerprint, against a throwaway database with a fake embedder.
eval-ingest-stored:
	@if [ ! -f '$(INGEST_MANIFEST)' ]; then \
		echo "eval-ingest-stored: no manifest at $(INGEST_MANIFEST); set INGEST_MANIFEST" >&2; exit 1; \
	fi
	TRIBUTARY_DB__URL='$(EVAL_DB_URL)' $(GO) run $(CLI_PKG) eval ingest --stored --manifest $(CURDIR)/$(INGEST_MANIFEST)

# eval-retrieval scores retrieval only: no model call, and the reranker stays off
# unless EVAL_RERANK=1.
eval-retrieval:
	$(call require_database,$(EVAL_DB))
	@set -a; [ -f '$(ENV_LOCAL)' ] && . './$(ENV_LOCAL)'; set +a; \
	TRIBUTARY_DB__URL='$(EVAL_DB_URL)' TRIBUTARY_RERANK__PROVIDER=$(if $(filter 1,$(EVAL_RERANK)),$(EVAL_RERANK_PROVIDER),none) \
		$(GO) run $(CLI_PKG) eval run \
		--set $(EVAL_SET) --retrieval-only --out $(EVAL_OUT)

# eval-floor compares a stored label against the floor record. Paths are absolute
# because GO runs with -C backend. The controls are operator material, so a fresh
# clone has none until .private is restored.
eval-floor:
	@if [ -z '$(FLOOR_LABEL)' ]; then \
		echo "eval-floor needs FLOOR_LABEL, for example: make eval-floor FLOOR_LABEL=split" >&2; \
		exit 1; \
	fi
	@if [ ! -f '$(EVAL_CONTROLS)/controls.json' ]; then \
		echo "eval-floor: no controls at $(EVAL_CONTROLS)" >&2; \
		echo "they are operator material kept in .private/evals/controls; set EVAL_CONTROLS to another set" >&2; \
		exit 1; \
	fi
	$(GO) run $(CLI_PKG) eval floor check \
		--controls "$(CURDIR)/$(EVAL_CONTROLS)" --label $(FLOOR_LABEL) --floor "$(CURDIR)/$(FLOOR_FILE)"

# eval-floor-gap names the controls standing between one dimension and its target.
eval-floor-gap:
	@if [ -z '$(FLOOR_LABEL)' ] || [ -z '$(FLOOR_DIMENSION)' ]; then \
		echo "eval-floor-gap needs FLOOR_LABEL and FLOOR_DIMENSION" >&2; \
		exit 1; \
	fi
	@if [ ! -f '$(EVAL_CONTROLS)/controls.json' ]; then \
		echo "eval-floor-gap: no controls at $(EVAL_CONTROLS); set EVAL_CONTROLS" >&2; \
		exit 1; \
	fi
	$(GO) run $(CLI_PKG) eval floor gap \
		--controls "$(CURDIR)/$(EVAL_CONTROLS)" --label $(FLOOR_LABEL) \
		--dimension $(FLOOR_DIMENSION) --floor "$(CURDIR)/$(FLOOR_FILE)"

# eval-run scores answers and judgments against EVAL_DB. It is a paid run, so it
# takes an explicit cap and no default: a target that silently spent money would
# defeat the point of the cap.
eval-run:
	@if [ -z '$(MAX_COST)' ]; then \
		echo "eval-run needs MAX_COST, for example: make eval-run MAX_COST=2.00" >&2; \
		exit 1; \
	fi
	@if [ "$(EVAL_DB)" = "$(DB)" ]; then \
		echo "refusing to run an eval against the development database '$(DB)'" >&2; \
		exit 1; \
	fi
	$(call require_database,$(EVAL_DB))
	@set -a; [ -f '$(ENV_LOCAL)' ] && . './$(ENV_LOCAL)'; set +a; \
	TRIBUTARY_DB__URL='$(EVAL_DB_URL)' $(GO) run $(CLI_PKG) eval run \
		--set $(EVAL_SET) --max-cost $(MAX_COST) --baselines $(BASELINES) --out $(EVAL_OUT)

dev-up:
	scripts/dev-up.sh

dev-down:
	scripts/dev-down.sh

# The local auth server is optional. Without it the API still serves health and
# retrieval, but every authenticated route answers 401 and the web app cannot
# sign in.
AUTH_COMPOSE ?= docker compose -f docker/auth/compose.yaml
AUTH_COMPOSE_FILES ?= -f docker/compose/compose.yaml -f docker/compose/compose.dev.yaml -f docker/compose/compose.auth.yaml

# A stable local dev CA, so the browser trusts it once instead of after every
# restart. Files land in gitignored docker/auth/certs/.
auth-certs:
	@mkdir -p docker/auth/certs
	@if [ -f docker/auth/certs/ca.pem ] && [ -f docker/auth/certs/server-cert.pem ]; then \
	  echo "auth-certs: using the existing certificate in docker/auth/certs/"; \
	else \
	  echo "auth-certs: creating a local dev CA and server certificate (10 years)"; \
	  cd docker/auth/certs && \
	  openssl req -x509 -newkey rsa:2048 -nodes -days 3650 \
	    -subj "/O=tributary local dev/CN=tributary local dev CA" \
	    -keyout ca-key.pem -out ca.pem 2>/dev/null && \
	  openssl req -newkey rsa:2048 -nodes -subj "/O=tributary local dev/CN=localhost" \
	    -keyout server-key.pem -out server.csr 2>/dev/null && \
	  printf "subjectAltName=DNS:localhost,DNS:system.localhost,DNS:zeroauthy,IP:127.0.0.1,IP:::1\n" > san.ext && \
	  openssl x509 -req -in server.csr -CA ca.pem -CAkey ca-key.pem -CAcreateserial \
	    -days 3650 -extfile san.ext -out server-cert.pem 2>/dev/null && \
	  rm -f server.csr san.ext ca.srl; \
	fi

# Installs the local dev CA into the system trust store, which every browser and
# embedded webview reads. Needs sudo, so it is a separate explicit step.
auth-trust-system: auth-certs
	@echo "Installing the local dev CA into the system trust store (sudo required)."
	sudo cp docker/auth/certs/ca.pem /usr/local/share/ca-certificates/tributary-local-dev.crt
	sudo update-ca-certificates
	@echo "Done. Restart the browser (and the editor's embedded browser) to pick it up."

auth-up: auth-certs
	$(AUTH_COMPOSE) up -d --wait
	scripts/auth-bootstrap.sh
	@# zeroauthy generates a new signing key set on every start, and the API
	@# caches the old one. Restart the API when it is running so it reloads.
	@if docker compose $(AUTH_COMPOSE_FILES) ps --status running --services 2>/dev/null | grep -qx tributary; then \
	  echo "→ restarting the API so it reloads the auth server's signing keys"; \
	  docker compose $(AUTH_COMPOSE_FILES) restart tributary >/dev/null; \
	fi

auth-down:
	$(AUTH_COMPOSE) down -v

auth-status:
	@echo "Issuer and audience Tributary needs:"
	@echo "  TRIBUTARY_IDENTITY__ISSUER=https://localhost:8443/"
	@echo "  TRIBUTARY_IDENTITY__AUDIENCE=https://api.example.test"
	@echo ""
	@echo "Web sign-in values, served at GET /v1/auth/config:"
	@echo "  TRIBUTARY_WEB_AUTH__ISSUER=https://localhost:8443/"
	@echo "  TRIBUTARY_WEB_AUTH__CLIENT_ID=tributary-web"
	@echo "  TRIBUTARY_WEB_AUTH__AUDIENCE=https://api.example.test"
	@echo "  TRIBUTARY_WEB_AUTH__REDIRECT_URI=http://127.0.0.1:5173/callback"
	@echo "  TRIBUTARY_WEB_AUTH__LOGOUT_REDIRECT_URI=http://127.0.0.1:5173/"
	@echo ""
	@echo "docker/compose/compose.auth.yaml already sets all of these, so"
	@echo "'make dev-up' is enough. .env.local is only for overrides."
	@echo ""
	@echo "Signed-in users created by the seed (recreated on every auth start):"
	@echo "  reader@example.test  Local-Reader-Password-1  (chat:use)"
	@echo "  admin@example.test   Local-Admin-Password-1   (chat, research, admin)"

quickstart:
	@scripts/quickstart.sh

samples-push:
	@if [ -z "$${TRIBUTARY_AUTH__PUSH_TOKEN:-}" ]; then \
	  echo "samples-push: export TRIBUTARY_AUTH__PUSH_TOKEN (an access token with ingest:write)" >&2; \
	  exit 1; \
	fi
	$(GO) run $(CLI_PKG) push samples/

check-private-terms:
	scripts/check-private-terms.sh --all

# fixture-terms keeps corpus vocabulary out of code, prompts and fixtures. The list
# is private and absent on a fresh clone, where the script prints a notice and passes.
fixture-terms:
	@scripts/check-fixture-terms.sh --all

clean:
	rm -rf "$(DIST)"

install-hooks:
	lefthook install
