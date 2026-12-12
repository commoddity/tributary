# Tributary verify gate and developer targets.
# Gate: make verify (lint, test, web test, web build, and the Go build).
# The web build is its own step. Install hooks once: make install-hooks

GO ?= go -C backend
GOLANGCI_LINT ?= golangci-lint
BINARY ?= tributary
DIST ?= dist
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

.PHONY: help lint lint-comments lint-boundaries lint-numerals lint-e2e-live vet fmt test test-integration test-e2e web-test web-lint web-typecheck build build-binary build-all web-build verify verify-all clean \
	install-hooks docs samples-push check-private-terms stack-up stack-down dev-up dev-down sqlc sqlc-generate sqlc-check erd erd-check \
	auth-up auth-down auth-status auth-certs auth-trust-system dev-up-auth quickstart \
	db-create db-use db-list db-which db-count eval-retrieval eval-run eval-floor

help:
	@echo "Targets:"
	@echo "  make verify             - every gate: lint, checks, test, web, build"
	@echo "  make lint               - golangci-lint run (.golangci.yml)"
	@echo "  make lint-comments      - comments outside .cursor/rules/comments.mdc"
	@echo "  make lint-boundaries    - os.Getenv and database/sqlc import boundaries"
	@echo "  make lint-numerals      - bare five-digit literals in Go"
	@echo "  make lint-e2e-live      - live-stack specs listed in playwright.config.ts"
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
	@echo "  make dev-up             - DB + migrate + fakeembed + API + Vite + samples (one command)"
	@echo "  make dev-down           - stop the API, Vite, and fakeembed (keeps the database)"
	@echo "  make auth-certs         - create the local dev CA and server certificate (once)"
	@echo "  make auth-trust-system  - trust the CA system-wide (needs sudo; fixes every browser)"
	@echo "  make auth-up            - start the optional local auth server (zeroauthy) and assign roles"
	@echo "  make auth-down          - stop the auth server and discard its data"
	@echo "  make auth-status        - show the auth server and the values .env.local needs"
	@echo "  make dev-up-auth        - dev stack with authentication enabled (needs make auth-up)"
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
	@python3 scripts/lint-comments.py --all

lint-boundaries:
	@python3 scripts/lint-boundaries.py --all

lint-numerals:
	@python3 scripts/lint-numerals.py --all

lint-e2e-live:
	@python3 scripts/lint-e2e-live.py

vet:
	$(GO) vet $(GO_PKGS)

fmt:
	$(GO) fmt ./...
	@command -v goimports >/dev/null 2>&1 && goimports -w backend || true

test:
	$(GO) test $(GO_PKGS)

web-test:
	@if [ -f "$(WEB_DIR)/package.json" ]; then \
	  cd "$(WEB_DIR)" && yarn install --immutable && yarn test; \
	else \
	  echo "web-test: $(WEB_DIR)/package.json not present, skipping"; \
	fi

web-lint:
	@if [ -f "$(WEB_DIR)/eslint.config.js" ]; then \
	  cd "$(WEB_DIR)" && yarn install --immutable && yarn eslint .; \
	else \
	  echo "web-lint: $(WEB_DIR)/eslint.config.js not present, skipping"; \
	fi

web-typecheck:
	@if [ -f "$(WEB_DIR)/package.json" ]; then \
	  cd "$(WEB_DIR)" && yarn install --immutable && yarn typecheck; \
	else \
	  echo "web-typecheck: $(WEB_DIR)/package.json not present, skipping"; \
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
web-build:
	@if [ -f "$(WEB_DIR)/package.json" ]; then \
	  cd "$(WEB_DIR)" && yarn install --immutable && yarn build; \
	else \
	  echo "web-build: $(WEB_DIR)/package.json not present, skipping"; \
	fi

build:
	$(GO) build $(GO_PKGS)

build-binary:
	@mkdir -p "$(DIST)"
	# An absolute path: GO runs with -C backend, so a relative -o would land inside
	# backend/ and leave the dist/tributary the CLI commands run stale.
	CGO_ENABLED=0 $(GO) build -o "$(CURDIR)/$(DIST)/$(BINARY)" $(MAIN_PKG)

# Multi-platform binaries (not part of `verify` — run explicitly for releases).
build-all:
	@mkdir -p "$(DIST)"
	@set -e; \
	for goos in $(GOOS_LIST); do \
	  for goarch in $(GOARCH_LIST); do \
	    out="$(CURDIR)/$(DIST)/$(BINARY)-$${goos}-$${goarch}"; \
	    echo "→ $$out"; \
	    GOOS=$${goos} GOARCH=$${goarch} CGO_ENABLED=0 \
	      $(GO) build -trimpath -ldflags="-s -w" -o "$$out" $(MAIN_PKG); \
	  done; \
	done

verify: lint lint-boundaries lint-numerals lint-e2e-live sqlc-check test web-lint web-typecheck web-test web-build build fixture-terms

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
EVAL_SET ?= backend/evals/sample/questions.yaml
EVAL_OUT ?= backend/evals/out
EVAL_CONTROLS ?= backend/evals/out/controls/baseline-set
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

# db-reset drops and recreates one database, then applies migrations.
#
# This is the sanctioned way to start clean. It never removes the volume and
# never touches a directory on the host, so a mistake cannot destroy anything
# outside Postgres. Use DB=development to work on the
# development corpus and DB=test_evals for the sample one; each is independent.
#
# It asks first, and the answer must be the database name. A bare "y" is what a
# reflex types, and this target destroys data; spelling the name means the
# operator has read which database is about to go.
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

# db-limits prints the spend guard, and db-limits-reset puts it back to the
# migration's seeded defaults.
#
# The integration tests widen these so they can create jobs. They restore them
# with t.Cleanup, but a killed run cannot run a cleanup, so a leak is always
# possible. This target is the one-command answer, and it exists so nobody has to
# remember what the defaults were: daily_quick 20, daily_research 1, cap $20.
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

# --- Database isolation ---------------------------------------------------
#
# One Postgres server holds several databases. Each is a complete, independent
# corpus with its own documents, embeddings and settings, so an eval over the
# sample corpus and development against a real one cannot contaminate each other.
#
# Every target above already takes DB=<name>, so isolation needs no new
# mechanism — only defaults that are hard to get wrong. The rule this section
# enforces: anything that can destroy data names its database, and an eval never
# defaults to the development database.
#
#   development   the development corpus (operator's own data)
#   test_evals    the committed sample corpus, for evals and demos
#   test_ci       scratch, for the integration suite

# Guard used by anything that writes to or deletes from a database. It refuses
# unless the database exists, so a typo cannot create a half-migrated empty one
# that later looks like a corpus.
define require_database
	@$(COMPOSE) exec -T db psql -U $(DB_USER) -d postgres -tAc \
		"SELECT 1 FROM pg_database WHERE datname = '$(1)'" | grep -q 1 \
		|| { echo "no database '$(1)'; create it with 'make db-create DB=$(1)'" >&2; exit 1; }
endef

# db-list shows every database with its document count, so "which one am I
# about to touch" has a one-line answer.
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

# db-which states which database the eval targets and which development uses,
# which is the question that matters before a paid run.
db-which:
	@echo "eval    $(EVAL_DB)"
	@echo "dev     $(DB)"
	@if [ "$(EVAL_DB)" = "$(DB)" ]; then \
		echo "WARNING: eval and dev target the same database" >&2; \
	fi

# db-create makes an empty database and migrates it. It refuses to touch one that
# already exists, because the useful failure is "you already have that" rather
# than "I merged two corpora".
db-create:
	@$(COMPOSE) exec -T db psql -U $(DB_USER) -d postgres -tAc \
		"SELECT 1 FROM pg_database WHERE datname = '$(DB)'" | grep -q 1 \
		&& { echo "database '$(DB)' already exists; nothing to do" >&2; exit 1; } || true
	@$(COMPOSE) exec -T db psql -U $(DB_USER) -d postgres -v ON_ERROR_STOP=1 \
		-c "CREATE DATABASE $(DB) OWNER $(DB_USER)"
	@TRIBUTARY_DB__URL='$(DB_URL)' $(GO) run $(CLI_PKG) migrate --config $(DB_CONFIG)
	@echo "created $(DB); put data in it with 'make eval-load' or 'make samples-push DB=$(DB)'"

# eval-load puts the committed sample corpus into EVAL_DB.
#
# It loads into a database of its own name and refuses to run against the
# development database, so the sample set can never be mixed into real data. It
# reuses `push`, which is idempotent per document, so running it twice is safe.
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

# eval-retrieval scores retrieval only against EVAL_DB. It makes no model call, so
# it is free apart from the query embedding and needs no cost decision.
#
# The reranker is off by default for scoring. A rerank is a paid call per query, and
# measuring retrieval is about whether the right passage was found, not about how a
# cross-encoder ordered it. Set EVAL_RERANK=1 to score with the configured reranker.
eval-retrieval:
	$(call require_database,$(EVAL_DB))
	@set -a; [ -f '$(ENV_LOCAL)' ] && . './$(ENV_LOCAL)'; set +a; \
	TRIBUTARY_DB__URL='$(EVAL_DB_URL)' TRIBUTARY_RERANK__PROVIDER=$(if $(filter 1,$(EVAL_RERANK)),$(EVAL_RERANK_PROVIDER),none) \
		$(GO) run $(CLI_PKG) eval run \
		--set $(EVAL_SET) --retrieval-only --out $(EVAL_OUT)

# eval-floor compares a stored controls label against the tracked floor record. It
# makes no model call and needs no database: both sides are files, which is what makes
# it cheap enough to run on every local change.
#
# Paths are absolute because GO runs with -C backend, so a relative path would resolve
# inside backend/ and miss the file.
eval-floor:
	@if [ -z '$(FLOOR_LABEL)' ]; then \
		echo "eval-floor needs FLOOR_LABEL, for example: make eval-floor FLOOR_LABEL=split" >&2; \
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
	@echo "'make dev-up-auth' is enough. .env.local is only for overrides."
	@echo ""
	@echo "Signed-in users created by the seed (recreated on every auth start):"
	@echo "  reader@example.test  Local-Reader-Password-1  (chat:use)"
	@echo "  admin@example.test   Local-Admin-Password-1   (chat, research, admin)"

dev-up-auth:
	scripts/dev-up-auth.sh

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
