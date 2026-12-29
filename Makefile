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

# Cross-compile matrix (override as needed)
GOOS_LIST ?= linux darwin
GOARCH_LIST ?= amd64 arm64

.PHONY: help lint lint-comments lint-boundaries lint-numerals lint-subject lint-guard lint-channels lint-e2e-live lint-release lint-web-bundle vet fmt test test-integration test-e2e web-test web-lint web-typecheck build build-binary build-all web-build verify verify-fast verify-all clean \
	install-hooks docs samples-push check-private-terms private-terms-history sqlc sqlc-generate sqlc-check erd erd-check \
	eval-ingest eval-ingest-stored eval-retrieval eval-run eval-regression eval-floor eval-floor-gap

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
	@echo "  make lint-web-bundle    - the built web bundle carries no product name"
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
	@echo "  make sqlc               - regenerate backend/database/sqlc and the schema ERD"
	@echo "  make erd                - regenerate the Mermaid ERD on the docs schema page"
	@echo "  make samples-push       - push the public-domain sample corpus to a running server"
	@echo "  make eval-retrieval     - score retrieval against EVAL_DB; no model call"
	@echo "  make eval-run           - score answers and judgments; paid, needs MAX_COST"
	@echo "  make eval-regression    - operator-started regression pass; paid, needs MAX_COST"
	@echo "  make eval-floor         - compare a stored label against the floor record"
	@echo "  make eval-ingest        - survey extraction shape from a local EPUB manifest"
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
	@sh scripts/lint-pr-title.sh --selftest

lint-guard:
	@sh scripts/test-guard-shell.sh
	@python3 scripts/test-comment-guard.py
	@bash scripts/check-eval-set-corpus_test.sh

lint-channels:
	@python3 scripts/lint-config-channels.py --selftest
	@python3 scripts/lint-config-channels.py

lint-e2e-live:
	@python3 scripts/lint-e2e-live.py

lint-release:
	@python3 scripts/lint-release-config.py --selftest
	@python3 scripts/lint-release-config.py

lint-web-bundle:
	@sh scripts/check-web-bundle.sh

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
SQLC_VERSION ?= v1.32.0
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

verify: lint lint-comments lint-boundaries lint-numerals lint-subject lint-guard lint-channels lint-e2e-live lint-release sqlc-check test web-lint web-typecheck web-test web-build lint-web-bundle build fixture-terms check-private-terms

# What the pre-commit hook runs. It keeps the checks that catch the mistakes that
# actually happen — the comment policy, import boundaries, generated-code drift, a
# broken build, a bad Vue binding — and drops the three heaviest (go test, yarn
# test, yarn build), which is 38s of the 55s. The full `verify` runs on push.
# The comment and fixture-term scans are absent here because the hook runs their
# --staged forms itself; running them --all again is the same work twice.
verify-fast: lint lint-boundaries lint-numerals lint-subject lint-guard lint-channels lint-e2e-live lint-release sqlc-check build web-typecheck

docs:
	@if [ -f "$(DOCS_DIR)/package.json" ]; then \
	  cd "$(DOCS_DIR)" && yarn install --immutable && yarn build; \
	else \
	  echo "docs: $(DOCS_DIR)/package.json not present, skipping"; \
	fi

# Eval settings. The eval targets read EVAL_DB, never DB, so a command that sets
# DB for a development task cannot redirect an eval into the development corpus.
DB ?= development
DB_USER ?= tributary
EVAL_DB ?= test_evals
EVAL_DB_URL ?= postgres://$(DB_USER):$(DB_USER)@127.0.0.1:5432/$(EVAL_DB)?sslmode=disable
# The eval database is operator material, so its URL lives in the gitignored
# .env.evals at the root, never in this file. Every eval target sources it, and
# refuses when it is absent or when the corpus it names is empty.
ENV_EVALS ?= .env.evals
# The question set is operator material too: it names the gold documents in the
# database being measured, so it lives in .env.evals with the URL. There is no
# committed default, because the committed sample set would score 0 of N against
# any real corpus. The .env.evals value may be relative to the repo root.
EVAL_SET ?=
# EVAL_SET_ABS resolves a relative EVAL_SET against the repository root, because
# the CLI runs with `go -C backend` and would otherwise resolve it inside backend/.
EVAL_SET_ABS = $$(case "$$EVAL_SET" in /*) echo "$$EVAL_SET" ;; *) echo "$(CURDIR)/$$EVAL_SET" ;; esac)
# A private set may write only under backend/evals/out, never at its root, so the
# default is a subdirectory rather than the ignored directory itself.
EVAL_OUT ?= $(CURDIR)/backend/evals/out/run
EVAL_CONTROLS ?= .private/evals/controls/baseline-set
FLOOR_FILE ?= backend/evals/floor.yaml
BASELINES ?= grounded,plain_llm
# Keys live in the gitignored .env, which `go run` does not read on its own.
# Without it the embedder has no key and every search fails as `internal`, which
# looks like a retrieval bug rather than a missing credential.
ENV_LOCAL ?= .env
# Absolute for the same reason as EVAL_SET: the CLI runs with `go -C backend`, so
# a relative config path would resolve inside backend/.
EVAL_CONFIG ?= $(CURDIR)/tributary.template.yaml

# The database that holds the operator's real data. Every eval refuses it.
DEV_DB ?= development

# require_eval_corpus refuses an eval that has no populated corpus behind it. A
# measurement against an empty or sample-only database scores nothing and looks
# like a regression, so the target stops before it spends anything.
define require_eval_corpus
	@test -f '$(ENV_EVALS)' \
		|| { echo "$(1): no $(ENV_EVALS) at the repo root; copy $(ENV_EVALS).example and point it at a populated corpus" >&2; exit 1; }
	@set -a; . './$(ENV_EVALS)'; set +a; \
	test -n "$${EVAL_DB_URL:-}" \
		|| { echo "$(1): $(ENV_EVALS) sets no EVAL_DB_URL" >&2; exit 1; }; \
	test -n "$${EVAL_SET:-}" \
		|| { echo "$(1): $(ENV_EVALS) sets no EVAL_SET; it must name a question set whose gold documents exist in that database" >&2; exit 1; }; \
	setfile="$$EVAL_SET"; case "$$setfile" in /*) ;; *) setfile="$(CURDIR)/$$setfile" ;; esac; \
	test -f "$$setfile" \
		|| { echo "$(1): no question set at $$setfile" >&2; exit 1; }; \
	count=$$(psql "$$EVAL_DB_URL" -tAc "SELECT count(*) FROM documents" 2>/dev/null || echo ""); \
	case "$$count" in \
		''|0) echo "$(1): $$EVAL_DB_URL holds no documents; point EVAL_DB_URL at a populated corpus" >&2; exit 1 ;; \
	esac; \
	scripts/check-eval-set-corpus.sh "$$setfile" "$$EVAL_DB_URL" \
		|| { echo "$(1): the question set and the database describe different corpora" >&2; exit 1; }
endef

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
	@set -a; . './$(ENV_EVALS)'; set +a; \
	TRIBUTARY_DB__URL="$$EVAL_DB_URL" $(GO) run $(CLI_PKG) eval ingest --stored --manifest $(CURDIR)/$(INGEST_MANIFEST)

# eval-retrieval scores retrieval only: no model call, and the reranker stays off
# unless EVAL_RERANK=1.
eval-retrieval:
	$(call require_eval_corpus,eval-retrieval)
	@set -a; [ -f '$(ENV_LOCAL)' ] && . './$(ENV_LOCAL)'; . './$(ENV_EVALS)'; set +a; \
	TRIBUTARY_DB__URL="$$EVAL_DB_URL" \
		$(GO) run $(CLI_PKG) eval run --config $(EVAL_CONFIG) \
		--set "$(EVAL_SET_ABS)" --retrieval-only --out $(EVAL_OUT)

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

# eval-regression runs an operator-started regression pass under an explicit cap.
# Like eval-run it is a paid run, so MAX_COST has no default and the development
# database is refused.
eval-regression:
	@if [ -z '$(MAX_COST)' ]; then \
		echo "eval-regression needs MAX_COST, for example: make eval-regression MAX_COST=2.00" >&2; \
		exit 1; \
	fi
	@set -a; . './$(ENV_EVALS)' 2>/dev/null || true; set +a; \
	case "$${EVAL_DB_URL:-}" in *"/$(DB)?"*|*"/$(DB)") \
		echo "refusing to run a regression pass against the development database '$(DB)'" >&2; exit 1 ;; esac
	$(call require_eval_corpus,eval-regression)
	@set -a; [ -f '$(ENV_LOCAL)' ] && . './$(ENV_LOCAL)'; . './$(ENV_EVALS)'; set +a; \
	TRIBUTARY_DB__URL="$$EVAL_DB_URL" $(GO) run $(CLI_PKG) eval regression --config $(EVAL_CONFIG) \
		--set "$(EVAL_SET_ABS)" --max-cost $(MAX_COST) --baselines $(BASELINES) --out $(EVAL_OUT)

# eval-run scores answers and judgments against EVAL_DB. It is a paid run, so it
# takes an explicit cap and no default: a target that silently spent money would
# defeat the point of the cap.
eval-run:
	@if [ -z '$(MAX_COST)' ]; then \
		echo "eval-run needs MAX_COST, for example: make eval-run MAX_COST=2.00" >&2; \
		exit 1; \
	fi
	@set -a; . './$(ENV_EVALS)' 2>/dev/null || true; set +a; \
	case "$${EVAL_DB_URL:-}" in *"/$(DB)?"*|*"/$(DB)") \
		echo "refusing to run an eval against the development database '$(DB)'" >&2; exit 1 ;; esac
	$(call require_eval_corpus,eval-run)
	@set -a; [ -f '$(ENV_LOCAL)' ] && . './$(ENV_LOCAL)'; . './$(ENV_EVALS)'; set +a; \
	TRIBUTARY_DB__URL="$$EVAL_DB_URL" $(GO) run $(CLI_PKG) eval run --config $(EVAL_CONFIG) \
		--set "$(EVAL_SET_ABS)" --max-cost $(MAX_COST) --baselines $(BASELINES) --out $(EVAL_OUT)

samples-push:
	@if [ -z "$${TRIBUTARY_AUTH__PUSH_TOKEN:-}" ]; then \
	  echo "samples-push: export TRIBUTARY_AUTH__PUSH_TOKEN (an access token with ingest:write)" >&2; \
	  exit 1; \
	fi
	$(GO) run $(CLI_PKG) push samples/

check-private-terms:
	scripts/check-private-terms.sh --tree

private-terms-history:
	scripts/check-private-terms.sh --all

# fixture-terms keeps corpus vocabulary out of code, prompts and fixtures. The list
# is private and absent on a fresh clone, where the script prints a notice and passes.
fixture-terms:
	@scripts/check-fixture-terms.sh --all

clean:
	rm -rf "$(DIST)"

install-hooks:
	lefthook install
