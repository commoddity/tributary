# Tributary

**Local RAG over your own mixed-media corpus** — articles, books, and full podcast or
video transcripts — with passage-level search, citations, and optional chat. One Go
binary (`tributary`) plus Postgres (ParadeDB: BM25 + pgvector).

[Documentation](docs/) · [Getting started](docs/src/content/docs/getting-started.md) · [Web app](docs/src/content/docs/concepts/web-app.md) · [Configuration reference](docs/src/content/docs/reference/configuration.md) · [FUTURE.md](FUTURE.md)

---

## Why this exists

| Pain | What Tributary does |
| ---- | ------------------- |
| General chatbots never read your library | Ingest your documents; answer and cite stored passages |
| One embedding per whole file | Chunk on structure; index each passage for keyword + vector search |
| Stuffing entire books into context | Retrieve a small set of passages, then generate |

```text
provider ──PUT /v1/documents──▶ ingest ─▶ chunk ─▶ embed ─▶ Postgres (BM25 + HNSW)
```

---

## What ships today

- **CLI:** `serve`, `migrate`, `push`, `embed check`
- **HTTP:** health, ingest, search, expand, facets, `POST /v1/chat` (SSE when a chat model chain is configured), conversations, `POST /mcp`
- **UI:** Vue app from the Compose web service at `http://127.0.0.1:5173/`; the API stays on `127.0.0.1:8080`
- **Sample corpus:** English public-domain material under `samples/`

`migrate` is separate from `serve` — run it once against your database URL before serving.

---

## Quick start

**Toolchain:** Go 1.27, Docker Compose, golangci-lint 2.15, lefthook 2.2, sqlc 1.31, Node 24 + Yarn 4 (corepack).

```bash
make install-hooks     # pre-commit: private-term scan + make verify
make help
make verify            # lint + unit tests + build (required on every commit)
```

**Local dev (UI + samples, one command):**

```bash
make dev-up    # DB, migrate, fakeembed, API, Vite — UI http://127.0.0.1:5173/
make dev-down  # stop the API, Vite, and fakeembed
```

For live DeepSeek chat (not the fake demo), copy `tributary.local.yaml.example` → `tributary.local.yaml` and `.env.local.example` → `.env.local`, set `TRIBUTARY_MODELS__DEEPSEEK_API_KEY` in `.env.local`, then `make dev-up` again. The UI banner tells you when chat is still offline.

**Database lifecycle:**

```bash
make db-count                   # documents, chunks, providers
make db-reset                   # drop + recreate + migrate `tributary`
make db-reset DB=tributary_corpus   # disposable database, sample corpus untouched
```

`db-reset` never removes the Docker volume and never touches a directory on the
host. It asks for confirmation: type the database name, not `y`. Data lives in
the named volume `tributary_tributary-db`; a legacy `deploy/compose/data/`
directory may exist but nothing reads it. See the
[local stack](docs/src/content/docs/self-hosting/index.md#starting-clean).

**Manual stack and serve:**

```bash
make stack-up
cp tributary.example.yaml tributary.yaml
export TRIBUTARY_DB__URL='postgres://tributary:tributary@127.0.0.1:5432/tributary?sslmode=disable'
go run ./cmd/tributary migrate --config tributary.yaml

docker compose -f deploy/compose/compose.yaml stop tributary
export TRIBUTARY_IDENTITY__ISSUER='https://auth.example.test/'
export TRIBUTARY_IDENTITY__AUDIENCE='https://api.example.test'
go run ./cmd/tributary serve --config tributary.yaml
```

- `make stack-down` stops Compose and keeps the DB volume.
- `make test-integration` — DB tests (optional `TEST_DATABASE_URL`).

**Config:** `--config` or `TRIBUTARY_CONFIG` (default `tributary.yaml`). Non-secrets override as `TRIBUTARY_<SECTION>__<KEY>` (e.g. `TRIBUTARY_HTTP__LISTEN`). Secrets are **environment only**: `TRIBUTARY_DB__URL`, `TRIBUTARY_AUTH__PUSH_TOKEN`, embedding and model API keys — never in YAML. See `tributary.example.yaml` for every key.

| Flag / env | Meaning |
| ---------- | ------- |
| `GET /readyz` | `db`: `not_configured`, `migrations_pending`, `unavailable`, or `ok` (200); otherwise 503. |

**Auth:** every non-health route needs `Authorization: Bearer` with an access token from the configured issuer, and one permission (`chat:use`, `mcp:read`, `ingest:write`, `admin:manage`). Users sign in with authorization code + PKCE; machine clients use client credentials. `serve` needs `identity.issuer` and `identity.audience`. Run the local auth server with `make auth-up`, then `make dev-up-auth`. See [Local auth setup](docs/src/content/docs/self-hosting/auth.md).

**Load samples** (stack up, migrations done, `scripts/fakeembed` running, `embed.base_url` pointed at it — see [Getting started](docs/src/content/docs/getting-started.md)):

```bash
make samples-push
```

**Import a real corpus.** `tributary-import` is a separate binary: it fetches and
extracts, the server never does. Three modes share one loader, one cache and one
resume state.

```bash
export TRIBUTARY_AUTH__PUSH_TOKEN=<token with ingest:write>

# once, from a hand-written manifest
go run ./cmd/tributary-import --manifest corpus.jsonl

# once, from a paginated export endpoint
go run ./cmd/tributary-import --export https://host/export/items

# on a schedule: wall-clock cron, runs once at start, then at 03:00 daily
go run ./cmd/tributary-import --export https://host/export/items --cron "0 3 * * *"
```

Re-running is cheap and safe: an unchanged corpus is skipped by extraction
fingerprint, so nothing is re-extracted, re-chunked or re-embedded. Two runs
cannot overlap — a `flock` on the state directory refuses the second and names
the lock path. The state directory, the watermark that makes a sync incremental,
and what survives a restart are covered in the [CLI reference](docs/src/content/docs/reference/cli.md#tributary-import).

**Docs site:** `make docs` (Yarn in `docs/`). Published from `main` to GitHub Pages when configured ([`.github/workflows/docs.yml`](.github/workflows/docs.yml)).

---

## Repo layout

| Path | Role |
| ---- | ---- |
| `cmd/`, `internal/` | Service code |
| `migrations/`, `queries/`, `schemas/` | Database and contracts |
| `web/`, `docs/` | Vue app and Starlight docs |
| `deploy/compose/` | Local ParadeDB + optional containerized app |
| `samples/` | Public-domain sample corpus ([provenance](samples/PROVENANCE.md)) |
| `.cursor/rules/`, `.cursor/skills/` | Agent conventions and skills |

---

## Stack and deeper docs

The service is Go + Postgres (sqlc, goose, pgx). Search uses ParadeDB and pgvector; embeddings and optional rerank/chat providers are configured in YAML and env.

**Humans:** use the [docs site](docs/) — architecture, ingest, search, MCP, SSE, CLI, config, [schema](docs/src/content/docs/reference/schema.md).

**Agents:** dependency-specific facts live in [`.cursor/rules/`](.cursor/rules/) (one spoke per library or concern). Keep spokes authoritative; the README stays a short on-ramp, not a dependency encyclopedia.

### Database schema

Regenerated from `migrations/` by `make sqlc` / `make erd`. Do not edit the
diagram by hand.

<details>
<summary>Entity-relationship diagram</summary>

<!-- BEGIN ERD: generated by cmd/erdgen, DO NOT EDIT -->

```mermaid
erDiagram
    chunk_embeddings {
        int chunk_id PK, FK
        int embedding_set_id PK, FK
        string embedding
        string document_id
    }
    chunks {
        int id PK
        int document_id FK
        int ordinal
        string header
        string text
        string search_text
        int token_count
        string content_hash
        string chunker_version
        string section_path
        int section_index
        int start_char
        int end_char
        int start_ms
        int end_ms
        int segment_start
        int segment_end
        string filter_kind
    }
    conversations {
        string id PK
        string owner_subject
        string created_at
        string updated_at
        string archived_at
    }
    document_topics {
        int document_id PK, FK
        int topic_id PK, FK
    }
    documents {
        int id PK
        int provider_id FK
        string external_id
        string kind
        string content_kind
        string title
        string authors
        int source_id FK
        string published_at
        string updated_at
        string language
        string canonical_url
        string media_url
        int duration_s
        string summary
        string embedding_state
        string created_at
    }
    embedding_sets {
        int id PK
        string model_id
        int dimensions
        string endpoint_label
        string created_at
        boolean active
    }
    ingest_run_items {
        int id PK
        int ingest_run_id FK
        string provider_slug
        string external_id
        int document_id FK
        string outcome
    }
    ingest_runs {
        int id PK
        string started_at
        string finished_at
        string status
    }
    message_citations {
        string message_id PK, FK
        int n PK
        int chunk_id
        int document_id
        string title
        string kind
        string source
        string published_at
        string quote
        string locator
        string deep_link
        string source_name
    }
    messages {
        string id PK
        string conversation_id FK
        string role
        string content
        string model
        string provider
        string prompt_version
        int input_tokens
        int output_tokens
        int reasoning_tokens
        int cached_input_tokens
        string created_at
        string kind
    }
    providers {
        int id PK
        string slug
        string created_at
    }
    research_effects {
        string job_id PK, FK
        string state PK
        int sequence
    }
    research_events {
        string job_id PK, FK
        int sequence PK
        string from_state
        string to_state
        string actor
        string at
        string details
    }
    research_evidence {
        string job_id PK, FK
        string sub_question_id PK
        int chunk_id PK
        int document_id
        string quote
        string note
        string locator
        string title
        string kind
        string source_name
        string authors
        string published_at
        string deep_link
        string source_link
        string section_path
        boolean truncated
        string created_at
    }
    research_harvests {
        string job_id PK, FK
        string sub_question_id PK
        int kept
        int dropped
        string finished_at
    }
    research_jobs {
        string id PK
        string owner_subject
        string question
        string state
        string plan
        string method
        float budget_usd
        float spend_usd
        int review_rounds
        int evidence_count
        string error
        string request_id
        string lease_until
        string leased_by
        string created_at
        string updated_at
        string conversation_id FK
        int attempts
        int plan_revision
    }
    research_reports {
        string job_id PK, FK
        int revision PK
        string summary
        string sections
        string synthesis
        string contradictions
        string open_questions
        string sources
        string markdown
        boolean partial
        string prompt_write
        string prompt_review
        string created_at
    }
    sections {
        int id PK
        int document_id FK
        int ordinal
        string path
        string title
        string text
        int start_char
        int end_char
    }
    segments {
        int id PK
        int document_id FK
        int ordinal
        int start_ms
        int end_ms
        string speaker
        string text
        string words
    }
    sources {
        int id PK
        int provider_id FK
        string external_id
        string name
        string url
    }
    topics {
        int id PK
        string slug
        string name
        string category
    }
    usage_events {
        int id PK
        string subject
        string kind
        string request_id
        string conversation_id
        string job_id
        string provider
        string model
        int input_tokens
        int output_tokens
        int reasoning_tokens
        int cached_input_tokens
        float cost_usd
        string created_at
    }
    usage_reservations {
        string id PK
        string subject
        string kind
        string request_id
        float estimate_usd
        string created_at
    }
    usage_settings {
        boolean id PK
        int daily_quick
        int daily_research
        float monthly_cap_usd
        string updated_at
    }
    chunk_embeddings }o--|| chunks : ""
    chunk_embeddings }o--|| embedding_sets : ""
    chunks }o--|| documents : ""
    document_topics }o--|| documents : ""
    document_topics }o--|| topics : ""
    documents }o--|| providers : ""
    documents }o--|| sources : ""
    ingest_run_items }o--|| documents : ""
    ingest_run_items }o--|| ingest_runs : ""
    message_citations }o--|| messages : ""
    messages }o--|| conversations : ""
    research_effects }o--|| research_jobs : ""
    research_events }o--|| research_jobs : ""
    research_evidence }o--|| research_jobs : ""
    research_harvests }o--|| research_jobs : ""
    research_jobs }o--|| conversations : ""
    research_reports }o--|| research_jobs : ""
    sections }o--|| documents : ""
    segments }o--|| documents : ""
    sources }o--|| providers : ""
```

<!-- END ERD -->

</details>

---

## CI

[`.github/workflows/ci.yml`](.github/workflows/ci.yml) on every push and PR: lint, unit tests, build, integration tests against digest-pinned ParadeDB, and `make check-private-terms`. The `e2e` job runs `make test-e2e`. No repository secrets; no paid APIs in CI. Dependabot watches Go modules, Actions, and Yarn (`docs/`, and `web/` when present).

---

## Development notes

This repository is built with the [Turboplan](https://github.com/commoddity/turboplan) methodology.

### Security / invariants

- Ingest payloads are validated before storage.
- Secrets only via env; document text is not logged at info level.
- Tests and CI use fakes only; eval runs are manual with a cost cap.
- Gitignored `.private/` holds operator-only material; `scripts/check-private-terms.sh` blocks identifying terms on commit.
- Irreversible changes (auth, destructive migrations, secrets) need an explicit human yes.

## License

Apache License 2.0 — see [LICENSE](LICENSE).