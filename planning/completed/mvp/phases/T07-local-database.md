# T07 — Local database stack

**Status**: Done
**Feature**: F01
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T06
**Next**: T08
**Layer**: L4
**Behavior change**: yes
**Irreversible**: no

## Description

Stands up the local stack and storage: `deploy/compose/compose.yaml` (ParadeDB `db` pinned by digest + the `tributary` service built from a multi-stage non-root `Dockerfile`), embedded goose migrations for schema v1 including the BM25 and HNSW indexes, sqlc queries with a pgx v5 `internal/store`, the `tributary migrate` subcommand, a real `/readyz` database check, integration tests, and the CI integration job on a ParadeDB service container. It follows the contract and chunkers because the `documents`, `sections`, `segments` and `chunks` tables mirror their output. Embedding (T08) and ingest (T09) write through this store.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-02 | planned | Pending | Planned | execution plan; text columns, embedding state, readiness, BM25 scope; size kept as extra slices | task-1-plan |
| 2026-12-02 | started | Planned | InProgress | execute in autonomous mode | task-2-execute |
| 2026-12-02 | completed | InProgress | Done | verify green, docs checked, close-out in autonomous mode | task-3-complete |

## Requirements

- [ ] `deploy/compose/compose.yaml`, project `tributary`: service `db` = `paradedb/paradedb:0.27.1-pg18` pinned by digest (version recorded beside it), named volume, port published on loopback only, `shared_preload_libraries = 'pg_search'`; service `tributary` built from the repo `Dockerfile`; embedding server external by URL; operator wiring in the gitignored `compose.override.yaml` (F01 D16, Constraint).
- [ ] `Dockerfile`: multi-stage, `CGO_ENABLED=0`, runs the binary as a non-root user (local-stack.mdc 5).
- [ ] `migrations/` goose SQL, embedded with `go:embed`, schema v1: `providers`, `sources`, `documents` (unique `provider, external_id`; metadata columns + `content_kind` sections|segments), `sections`, `segments`, `chunks` (document, ordinal, section/segment span, `start_ms`/`end_ms`, char offsets, `token_count`, `header`, `text`, `search_text`, `content_hash`, `chunker_version`), `chunk_embeddings` (`chunk_id`, `embedding_set_id`, `embedding halfvec(1024)`), `embedding_sets`, `topics` + `document_topics`, `ingest_runs` + `ingest_run_items`; deleting a document cascades (F01 D15).
- [ ] A per-document embedding state that can express `pending_embedding` (ingest.mdc 9). Column shape chosen during /task-1-plan; D15 does not name it.
- [ ] BM25 `pg_search` index on `chunks.search_text` with an English stemming tokenizer (F01 D13). HNSW on `halfvec(1024)` with `halfvec_cosine_ops` (F01 D14). Build parameters documented, with the note to rebuild after bulk load.
- [ ] `queries/` + `sqlc.yaml` (pgx v5, `emit_interface: true`); generated code committed, never hand-edited; `internal/store` with pool and per-document transaction helper (database.mdc 2–4).
- [ ] `tributary migrate` applies embedded migrations; `/readyz` checks DB reachable and migrations applied, replacing T02's `not_configured` (F01 D2, D5).
- [ ] Integration tests with `//go:build integration` run by `make test-integration` against the local Compose database and clean up after themselves; the CI integration job (T03) gains a ParadeDB service container (F01 Quality bar, D17).
- [ ] Agents start, stop, rebuild and query only this project's services (`docker compose -f deploy/compose/compose.yaml`); never other projects' containers or a shared embedding server (F01 D16, D22).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

Superseded by the execution plan below. Do not split this task. Do not size `varchar` columns from the contract limits.

- Consider splitting: compose + Dockerfile, schema + indexes, sqlc + store + `migrate`, and the CI service container are four slices. At minimum give each its own commit. If the plan exceeds 5 behavior ACs, ask the human to split the INDEX row.
- Read `.cursor/rules/paradedb.mdc`: BM25 DDL for `pg_search` 0.27 (`USING paradedb`, stemmer syntax), the digest-pinned image, and that `halfvec` needs pgvector HNSW (`halfvec_cosine_ops`), not ParadeDB vector indexing.
- Pitfalls: *sqlc cannot see a conditional table* (prefer plain `CREATE … IF NOT EXISTS`); *Goose migration without annotations* (add a unit test that parses every embedded migration). sqlc may not know `halfvec` or the `bm25` index method; a type override (and a pgvector Go type) may be needed, chosen during /task-1-plan.
- Irreversible: schema v1 on an empty local database is reversible (`no`). Later destructive migrations (dropping columns or tables with data, truncation) are irreversible and must pause for a human (database.mdc 7).
- Spokes: `database.mdc`, `local-stack.mdc`, `go.mdc` logging (cmd). Docs URLs: pgx https://pkg.go.dev/github.com/jackc/pgx/v5 · sqlc https://docs.sqlc.dev/ · goose https://pressly.github.io/goose/ · Compose https://docs.docker.com/compose/ · multi-stage https://docs.docker.com/build/building/multi-stage/
- Reference: F01 D2, D5, D13–D17, D22.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-02
**Codebase snapshot:** `T07-local-database` at `8bb8de8` (same commit as `T06-chunkers`). `main` is `71de5eb`. Planning left this task file, `planning/phases/INDEX.md`, and `.cursor/rules/decisions.mdc` dirty. Do not commit on `main`. Do not push.
**Feature:** F01
**Execute model:** medium/small
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Stand up this project's local ParadeDB, store schema v1, and make `tributary migrate` and `GET /readyz` tell the truth about that database. Embedding (T08) and ingest (T09) are not this task. The choices that bind later tasks are already in `.cursor/rules/decisions.mdc` (2026-12-02 entries). Follow those entries when this plan and an older decision disagree. In particular, string columns are `text`, not `varchar` sized from the contract.

Size: the title is one capability. The behavior acceptance criteria are the five product bullets in this file (Compose, migrate, readyz, integration proof, docs). Compose, schema, the store, and CI are slices of that one surface, so they stay in this task as seven commits.

Reality check:

- `migrate` and `push` share one branch in `cmd/tributary/main.go` and exit 1 with `tributary: <command> is not implemented`. Replace only `migrate`. `push` stays. No-arg, `help`, `-h`, `--help`, and `version` stay exit 0. An unknown command stays exit 2.
- `Config.DatabaseURL` already loads from `TRIBUTARY_DB__URL`. YAML keys `db` and `auth` are rejected. `serve` always passes `server.NotConfigured("db")`. `/readyz` is `{"checks":[{"name":"...","status":"..."}]}` and is HTTP 200 only when every status is `ok`.
- `internal/config.Load` rejects unknown `TRIBUTARY_*` names. The test URL must not use that prefix.
- There is no `internal/store`, `queries/`, `sqlc.yaml`, `Dockerfile`, or `deploy/`. `Makefile` already runs `docker compose -f deploy/compose/compose.yaml` for `stack-up` / `stack-down`, and `go test -tags integration ./...` for `test-integration`. `.gitignore` already ignores `deploy/compose/compose.override.yaml`.
- `.github/workflows/ci.yml` job `integration` has no `services` key. Add the ParadeDB service on that job only.
- `chunk.Version` is `v1`. `ContentHash` is SHA-256 hex of `v1`, a newline, the header, a newline, and the text. `SearchText` is the header, a newline, and the text. Text chunks set section fields and leave time fields nil. Transcript chunks do the opposite. Words stay on segments.
- Docs that state a current fact this task changes are listed in S7. Internal doc links stay `/tributary/<slug>/` with a trailing slash. Sidebar slugs stay unprefixed. Do not add a self-hosting page; fill `docs/src/content/docs/self-hosting/index.md`.

Invariants:

- Agents run only `docker compose -f deploy/compose/compose.yaml`. Do not stop, remove, or reconfigure any other container, and do not touch an embedding server or a deployed database.
- Images are digest-pinned. The ParadeDB digest is the one in `paradedb.mdc`. Do not change it.
- `CGO_ENABLED=0`. No paid API. Integration tests use `//go:build integration` and hand-written rows and vectors.
- Generated sqlc files are committed and never hand-edited. A new external module gets a spoke whose Docs URL is opened in this execute session.
- Logs and stderr never contain the database URL or password. Do not log document text.
- Stage named paths. Never `git add -A`. Subjects match `^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$`.
- S1 is the only slice that stages `planning/phases/INDEX.md`. Later slices do not edit INDEX. Close-out is the slice that may mark the task complete.

Library versions opened 2026-12-02. Pin these; do not float to `@latest`:

- `github.com/jackc/pgx/v5` v5.13.0
- `github.com/pressly/goose/v3` v3.30.2, Provider API (`goose.NewProvider`, `Provider.Up`, `*sql.DB` from `github.com/jackc/pgx/v5/stdlib`)
- `github.com/sqlc-dev/sqlc/cmd/sqlc` v1.31.1 as a Go tool (`go get -tool`)
- `github.com/pgvector/pgvector-go` v0.4.1, including its `pgx` subpackage (import it with the alias `pgxvec`)

`halfvec` and `USING paradedb` were not covered by the sqlc docs opened this session. Use the S3 fallback if generate fails. Do not switch the column to `vector`.

### Steps

1. **S1 Compose and image.** Add `Dockerfile`, `.dockerignore`, and `deploy/compose/compose.yaml` exactly as below. Do not change `Makefile` stack targets. → verify: `docker compose -f deploy/compose/compose.yaml config` succeeds; `docker build -f Dockerfile .` succeeds; `make stack-up` shows `db` healthy and `tributary` running; `docker compose -f deploy/compose/compose.yaml exec db psql -U tributary -d tributary -c "SHOW shared_preload_libraries"` includes `pg_search`; `SHOW data_directory` is under `/var/lib/postgresql`; from the host, `curl -sS -o /dev/null -w "%{http_code}" http://127.0.0.1:8080/healthz` prints `200`. `/readyz` may still be 503 `not_configured` until S5. If port 5432 or 8080 is already taken, do not stop the other process and do not change the published port; report the conflict and stop this slice.

`.dockerignore`:

```
.git
.private
.env
.env.*
dist
docs/node_modules
docs/dist
deploy/compose/data
```

`Dockerfile`:

```dockerfile
# golang 1.27, index digest from the library/golang tag 1.27 on 2026-12-01
FROM golang:1.27@sha256:6c84d962396dfb090cedb41e7ec9e9f979888641bb159a317a2bcb11c4f99bd5 AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ENV CGO_ENABLED=0
RUN go build -trimpath -ldflags="-s -w" -o /out/tributary ./cmd/tributary

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/tributary /tributary
COPY --from=build /src/tributary.example.yaml /config/tributary.yaml
USER 65532:65532
ENV SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt
ENV TRIBUTARY_CONFIG=/config/tributary.yaml
EXPOSE 8080
ENTRYPOINT ["/tributary"]
CMD ["serve"]
```

If `/etc/ssl/certs/ca-certificates.crt` is missing in that image, stop. Do not switch to an unpinned distroless tag.

`deploy/compose/compose.yaml`:

```yaml
name: tributary

services:
  db:
    image: paradedb/paradedb:0.27.1-pg18@sha256:5b4acb9de782433c2c990d2285dcc66db7bf85a1f3b2bc2025ac4660408193e3
    # paradedb/paradedb:0.27.1-pg18
    environment:
      POSTGRES_USER: tributary
      POSTGRES_PASSWORD: tributary
      POSTGRES_DB: tributary
    command:
      - postgres
      - -c
      - shared_preload_libraries=pg_search,pg_cron,pg_stat_statements
    ports:
      - "127.0.0.1:5432:5432"
    volumes:
      - tributary-db:/var/lib/postgresql
    shm_size: "1gb"
    healthcheck:
      test: ["CMD", "pg_isready", "-U", "tributary", "-d", "tributary"]
      interval: 2s
      timeout: 5s
      retries: 30

  tributary:
    build:
      context: ../..
      dockerfile: Dockerfile
    depends_on:
      db:
        condition: service_healthy
    environment:
      TRIBUTARY_DB__URL: postgres://tributary:tributary@db:5432/tributary?sslmode=disable
      TRIBUTARY_HTTP__LISTEN: 0.0.0.0:8080
    ports:
      - "127.0.0.1:8080:8080"
    command: ["serve"]

volumes:
  tributary-db:
```

The password `tributary` is the local loopback credential. Do not invent another one and do not put it in a GitHub secret.

Stage `Dockerfile`, `.dockerignore`, `deploy/compose/compose.yaml`, `planning/phases/T07-local-database.md`, `planning/phases/INDEX.md`, and `.cursor/rules/decisions.mdc`. Commit `F01 T07 S1 Add the ParadeDB Compose stack and image.`

2. **S2 Migrations, red then green.** Add `migrations/embed.go` with `package migrations` and `//go:embed *.sql` exporting `FS`. Add `migrations/migrations_test.go` (no integration tag) that fails unless every embedded `*.sql` file contains the lines `-- +goose Up` and `-- +goose Down`, and at least one such file exists. First add `migrations/00001_schema.sql` containing only `-- +goose Up` and a comment. → verify: `go test ./migrations/` fails because `-- +goose Down` is missing. Then replace that file with the full migration below. → verify: `go test ./migrations/` passes and `make verify` passes. Do not apply it to the database in this slice.

`migrations/00001_schema.sql` (goose version 1):

```sql
-- +goose Up
CREATE EXTENSION IF NOT EXISTS vector;
CREATE EXTENSION IF NOT EXISTS pg_search;

CREATE TABLE providers (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  slug text NOT NULL UNIQUE,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sources (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  provider_id bigint NOT NULL REFERENCES providers (id),
  external_id text NOT NULL,
  name text NOT NULL,
  url text NOT NULL,
  UNIQUE (provider_id, external_id)
);

CREATE TABLE documents (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  provider_id bigint NOT NULL REFERENCES providers (id),
  external_id text NOT NULL,
  kind text NOT NULL CHECK (kind IN (
    'article', 'podcast_episode', 'video', 'book', 'report', 'documentary', 'other'
  )),
  content_kind text NOT NULL CHECK (content_kind IN ('sections', 'segments')),
  title text NOT NULL,
  authors text[] NOT NULL DEFAULT '{}',
  source_id bigint NOT NULL REFERENCES sources (id),
  published_at timestamptz NOT NULL,
  updated_at timestamptz NOT NULL,
  language text,
  canonical_url text,
  media_url text,
  duration_s integer,
  summary text,
  embedding_state text NOT NULL DEFAULT 'pending_embedding'
    CHECK (embedding_state IN ('pending_embedding', 'embedded')),
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (provider_id, external_id)
);

CREATE TABLE sections (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  document_id bigint NOT NULL REFERENCES documents (id) ON DELETE CASCADE,
  ordinal integer NOT NULL CHECK (ordinal >= 0),
  path text[] NOT NULL,
  title text NOT NULL,
  text text NOT NULL,
  start_char integer NOT NULL,
  end_char integer NOT NULL,
  UNIQUE (document_id, ordinal)
);

CREATE TABLE segments (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  document_id bigint NOT NULL REFERENCES documents (id) ON DELETE CASCADE,
  ordinal integer NOT NULL CHECK (ordinal >= 0),
  start_ms bigint NOT NULL,
  end_ms bigint NOT NULL,
  speaker text,
  text text NOT NULL,
  words jsonb NOT NULL DEFAULT '[]',
  UNIQUE (document_id, ordinal),
  CHECK (start_ms < end_ms)
);

CREATE TABLE chunks (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  document_id bigint NOT NULL REFERENCES documents (id) ON DELETE CASCADE,
  ordinal integer NOT NULL CHECK (ordinal >= 0),
  header text NOT NULL,
  text text NOT NULL,
  search_text text NOT NULL,
  token_count integer NOT NULL CHECK (token_count >= 0),
  content_hash text NOT NULL CHECK (content_hash ~ '^[0-9a-f]{64}$'),
  chunker_version text NOT NULL,
  section_path text[],
  section_index integer,
  start_char integer,
  end_char integer,
  start_ms bigint,
  end_ms bigint,
  segment_start integer,
  segment_end integer,
  UNIQUE (document_id, ordinal),
  CHECK (
    (
      section_index IS NOT NULL
      AND section_path IS NOT NULL
      AND start_char IS NOT NULL
      AND end_char IS NOT NULL
      AND start_ms IS NULL
      AND end_ms IS NULL
      AND segment_start IS NULL
      AND segment_end IS NULL
    )
    OR
    (
      section_index IS NULL
      AND section_path IS NULL
      AND start_char IS NULL
      AND end_char IS NULL
      AND start_ms IS NOT NULL
      AND end_ms IS NOT NULL
      AND start_ms < end_ms
      AND segment_start IS NOT NULL
      AND segment_end IS NOT NULL
      AND segment_start >= 0
      AND segment_end > segment_start
    )
  )
);

CREATE TABLE embedding_sets (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  model_id text NOT NULL,
  dimensions integer NOT NULL CHECK (dimensions = 1024),
  endpoint_label text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  active boolean NOT NULL DEFAULT false
);

CREATE UNIQUE INDEX embedding_sets_one_active ON embedding_sets (active) WHERE active;

CREATE TABLE chunk_embeddings (
  chunk_id bigint NOT NULL REFERENCES chunks (id) ON DELETE CASCADE,
  embedding_set_id bigint NOT NULL REFERENCES embedding_sets (id),
  embedding halfvec(1024) NOT NULL,
  PRIMARY KEY (chunk_id, embedding_set_id)
);

CREATE TABLE topics (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  slug text NOT NULL UNIQUE,
  name text NOT NULL,
  category text NOT NULL
);

CREATE TABLE document_topics (
  document_id bigint NOT NULL REFERENCES documents (id) ON DELETE CASCADE,
  topic_id bigint NOT NULL REFERENCES topics (id),
  PRIMARY KEY (document_id, topic_id)
);

CREATE TABLE ingest_runs (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  started_at timestamptz NOT NULL DEFAULT now(),
  finished_at timestamptz,
  status text NOT NULL
);

CREATE TABLE ingest_run_items (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  ingest_run_id bigint NOT NULL REFERENCES ingest_runs (id) ON DELETE CASCADE,
  provider_slug text NOT NULL,
  external_id text NOT NULL,
  document_id bigint REFERENCES documents (id) ON DELETE SET NULL,
  outcome text NOT NULL
);

-- BM25: id tiebreaker and search_text only. T12 replaces this index when it adds filters.
CREATE INDEX chunks_search_idx ON chunks
  USING paradedb (id, (search_text::pdb.simple('stemmer=english')));

-- HNSW m=16, ef_construction=64. After a bulk load, drop and rebuild with a raised
-- maintenance_work_mem. Compose shm_size must be at least that setting.
-- Filtered scans in F02 set hnsw.iterative_scan per query. This index does not.
CREATE INDEX chunk_embeddings_embedding_idx ON chunk_embeddings
  USING hnsw (embedding halfvec_cosine_ops)
  WITH (m = 16, ef_construction = 64);

-- +goose Down
DROP TABLE IF EXISTS ingest_run_items;
DROP TABLE IF EXISTS ingest_runs;
DROP TABLE IF EXISTS document_topics;
DROP TABLE IF EXISTS topics;
DROP TABLE IF EXISTS chunk_embeddings;
DROP TABLE IF EXISTS embedding_sets;
DROP TABLE IF EXISTS chunks;
DROP TABLE IF EXISTS segments;
DROP TABLE IF EXISTS sections;
DROP TABLE IF EXISTS documents;
DROP TABLE IF EXISTS sources;
DROP TABLE IF EXISTS providers;
DROP EXTENSION IF EXISTS pg_search;
DROP EXTENSION IF EXISTS vector;
```

Also export `func Target() (int64, error)` from package `migrations`: the maximum numeric prefix of the embedded `*.sql` names (`00001_schema.sql` → `1`). The unit test asserts `Target()` equals that maximum and that `00001_schema.sql` is embedded.

Stage `migrations/` only. Commit `F01 T07 S2 Add the schema v1 goose migrations.`

3. **S3 Store, red then green.** Open these docs in this session before writing the spoke: `https://github.com/pgvector/pgvector-go` and `https://pkg.go.dev/github.com/pgvector/pgvector-go`. Add `.cursor/rules/pgvector-go.mdc` (globs `internal/store/**`) stating the module v0.4.1, `HalfVector`, pool registration via the pgx helper, and that tests use hand-written vectors. On the `internal/store/**` row of the spoke table in `.cursor/rules/general.mdc`, add `pgvector-go.mdc` beside `database.mdc` and `paradedb.mdc`. That rules edit is allowed because this slice adds the dependency spoke.

Add the four modules at the versions above. `go get -tool github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1`.

`sqlc.yaml`:

```yaml
version: "2"
sql:
  - engine: postgresql
    schema: "migrations"
    queries: "queries"
    gen:
      go:
        package: db
        out: internal/store/db
        sql_package: pgx/v5
        emit_interface: true
        overrides:
          - column: "chunk_embeddings.embedding"
            go_type:
              import: "github.com/pgvector/pgvector-go"
              type: "HalfVector"
          - column: "segments.words"
            go_type:
              import: "encoding/json"
              type: "RawMessage"
```

`queries/store.sql` holds the statements below. Then `go tool sqlc generate`. If generate fails on `USING paradedb`, `pdb.simple`, `|||`, or `pdb.score`, move only the two `CREATE INDEX` statements into `migrations/00002_indexes.sql` (its own goose Up and Down) and set sqlc `schema` to `migrations/00001_schema.sql`. If generate still fails on `halfvec`, keep the column type and the override; do not change it to `vector`. If `|||` or `pdb.score` still fails to parse, delete those two queries from the SQL file and run them from `internal/store/search.go` with `pool.Query` using the same SQL text. Handlers stay free of SQL.

Queries (names are the sqlc names):

- `UpsertProvider :one` — insert slug, `ON CONFLICT (slug) DO UPDATE SET slug = EXCLUDED.slug RETURNING id`.
- `UpsertSource :one` — `(provider_id, external_id, name, url)`, update name and url on conflict, `RETURNING id`.
- `InsertDocument :one` — every documents column except `id` and `created_at`, `RETURNING id`.
- `InsertSection :exec`, `InsertSegment :exec` (`words` bound as `jsonb`), `InsertChunk :exec`.
- `UpsertTopic :one` — on slug conflict, update name and category, `RETURNING id`.
- `InsertDocumentTopic :exec`.
- `InsertEmbeddingSet :one` — `active` stays false. `RETURNING id`.
- `ClearActiveEmbeddingSets :exec` — `UPDATE embedding_sets SET active = false WHERE active`.
- `ActivateEmbeddingSet :execrows` — `UPDATE embedding_sets SET active = true WHERE id = $1`.
- `InsertChunkEmbedding :exec` — `$3::halfvec(1024)`.
- `InsertIngestRun :one`, `InsertIngestRunItem :one`.
- `DeleteDocumentsByProvider :exec`, `DeleteSourcesByProvider :exec`, `DeleteProviderBySlug :exec`. `discardProvider` runs them in that order.
- `FindDocument :one` — join providers, match slug and external id, return `documents.id`.
- `DeleteDocument :exec` — `DELETE FROM documents WHERE id = $1`.
- `CountProvidersBySlug :one`, `CountSectionsByDocument :one`, `CountSegmentsByDocument :one`, `CountChunksByDocument :one`, `CountEmbeddingsByDocument :one` (join embeddings to chunks), `CountDocumentTopicsByDocument :one`, `CountTopicsBySlug :one`, `GetIngestItemDocumentID :one`. Use `count(*)::bigint`.
- `GetEmbeddingState :one`.
- `SetEmbeddingState :exec`.
- `CountActiveEmbeddingSets :one`.
- `SearchChunksBM25 :many`:

```sql
SELECT id, document_id, pdb.score(id) AS score
FROM chunks
WHERE search_text ||| $1
ORDER BY pdb.score(id) DESC, id
LIMIT $2;
```

- `SearchChunksByCosine :many`:

```sql
WITH r AS MATERIALIZED (
  SELECT chunk_id, (embedding <=> $1::halfvec(1024)) AS distance
  FROM chunk_embeddings
  WHERE embedding_set_id = $2
  ORDER BY embedding <=> $1::halfvec(1024)
  LIMIT $3
)
SELECT chunk_id, distance FROM r ORDER BY distance + 0, chunk_id;
```

If sqlc treats the second `$1` as `$2`, switch the CTE `ORDER BY` to `distance`.

Store API in `internal/store` (hand-written; sqlc output stays in `internal/store/db`):

- `Open(ctx, databaseURL)` parses a `pgxpool` config and sets `AfterConnect` to `pgxvec.RegisterTypes`. `Close` closes the pool.
- `Migrate(ctx) error` opens a short-lived `sql.Open("pgx", databaseURL)` and runs `goose.NewProvider(goose.DialectPostgres, db, migrations.FS).Up`. A second call is a nil error.
- `Ready(ctx) string` pings the pool, then reads `coalesce(max(version_id), 0)` from `goose_db_version` where `is_applied`. Compare with `migrations.Target()`. Map through `readyStatus(pingErr, queryErr, current, target int64) string`: ping error → `unavailable`; SQLSTATE `42P01` → `migrations_pending`; any other query error → `unavailable`; `current == target` and `target > 0` → `ok`; otherwise `migrations_pending`.
- `WithinTx(ctx, fn func(q db.Querier) error) error`.
- `CreateDocument` performs provider, source, document, sections or segments, chunks, topics, and document topics inside `WithinTx`. Empty `EmbeddingState` is stored as `pending_embedding`. Segment words are marshaled with a private struct whose JSON keys are `text`, `start_ms`, and `end_ms`. The store does not call `contract.Validate` or `chunk.Split`.
- `DeleteDocument`, `FindDocument`, `SetEmbeddingState`.
- `CreateEmbeddingSet` and `ActivateEmbeddingSet` (clear, then activate, inside one transaction; zero rows updated is an error and rolls back).
- `InsertChunkEmbedding`.
- `SearchBM25` and `SearchCosine`. `SearchCosine` begins a transaction, runs `SELECT set_config('hnsw.ef_search', $1, true)` with the greater of `limit` and `40`, runs the query, and commits. It does not set `hnsw.iterative_scan`. A limit below 1 returns `store search: limit`.
- Unexported `discardProvider(ctx, slug)` deletes that provider's documents, then its sources, then the provider. Integration tests use it for cleanup. It is not the product delete API.

Add a `sqlc` target to the Makefile: `go tool sqlc generate`. Do not add it to `verify`.

Write `internal/store/store_integration_test.go` with `//go:build integration` before implementing the methods, using the API above. `make test-integration` must fail to compile because the methods are missing. → verify: that compile failure. Then implement. → verify: with `make stack-up` already running, `make test-integration` passes, a second `go tool sqlc generate` leaves `git diff --exit-code` clean on `internal/store/db`, and `make verify` passes.

Integration cases, package `store`, not `t.Parallel()`, cleanup with `discardProvider`. Provider slugs match `^[a-z0-9]+(?:-[a-z0-9]+)*$` (for example `it` plus hex). Fixture sentences are invented; do not copy a corpus. Database URL helper: `TEST_DATABASE_URL`, else `postgres://tributary:tributary@127.0.0.1:5432/tributary?sslmode=disable`. `TestMain` calls `Migrate` and fatals if the database is down. It does not skip.

- Migrate twice. Both calls succeed. `Ready` is `ok`.
- Create a sections document and a transcript document, each with one chunk. The transcript segment stores one word and the read-back JSON uses `text`, `start_ms`, `end_ms`. A second create with the same slug and external id returns pg error `23505`, and one document row remains.
- Create with a chunk that sets both `section_index` and `segment_start`. The call fails, and `FindDocument` finds nothing.
- Insert an embedding set, a `halfvec(1024)` (first component `1`, rest `0`), and an ingest item pointing at the document. Delete the document. Section, segment, chunk, embedding, and document-topic counts are 0. The topic row remains. The ingest item's `document_id` is null.
- Two embedding sets. Activate the second, then the first. `CountActiveEmbeddingSets` is 1 and the active id is the one last activated.
- `SetEmbeddingState(id, "embedded")` round-trips. `SetEmbeddingState(id, "failed")` fails and the stored value stays `pending_embedding`.
- BM25: one chunk whose `search_text` contains the word `lighthouse`, and one that does not. `SearchBM25(ctx, "lighthouse", 10)` returns the first chunk.
- Cosine: two embeddings in one set, vectors `[1,0,0,...]` and `[0,1,0,...]`, each length 1024. Search with the first vector and limit 5. The first row is the matching chunk.

Stage `go.mod`, `go.sum`, `sqlc.yaml`, `queries/`, `internal/store/`, `Makefile`, `.cursor/rules/pgvector-go.mdc`, `.cursor/rules/general.mdc`, and `migrations/00002_indexes.sql` only if the fallback created it. Commit `F01 T07 S3 Add the sqlc store and integration tests.`

4. **S4 Migrate command, red then green.** In `cmd/tributary/main_test.go`, `TestRun` today expects `migrate` to print `tributary: migrate is not implemented`. Change that case, and extend `usage` / the test's `usageText`, before editing `run`. Also `t.Setenv("TRIBUTARY_DB__URL", "")` inside the `TestRun` loop so a developer URL cannot leak in. → verify: `go test ./cmd/tributary/ -run TestRun` fails because stderr is still `not implemented`.

Then split the switch so only `push` prints `not implemented`. `migrate` uses a flag set copied from `serve` (`--config`, help exit 0, bad flag exit 2, extra args exit 2 with `tributary: migrate does not take arguments`). It loads config the same way as `serve`. After a successful load:

- Empty URL: stderr is exactly `tributary: database url is not configured\n`, exit 1, no JSON log.
- Otherwise call `store.Open` and `Migrate`. Success: exit 0, one JSON log on stderr, `component` `migrate`, `outcome` `applied`, field `version` set to `migrations.Target()`. Failure to connect: exit 1, stderr contains `tributary: migrate: database unavailable`, one JSON log with `outcome` `failed` and `error_class` `unavailable`. Goose error: exit 1, stderr contains `tributary: migrate: migrations failed`, `error_class` `migrations`. Strip the database URL from any wrapped error before printing or logging. Do not print the raw pgx connect error.

Top-level usage gains a blank line and this block after the serve flags. The raw string still ends with a newline after the flag line:

```
Migrate flags:
  --config PATH   config file (env TRIBUTARY_CONFIG, default tributary.yaml)
```

Keep the existing serve cases, the push case, and the unknown-command case. Update `usageText` so help and unknown still match exactly. Add cases: `migrate --help` exit 0 and stdout contains `--config`; `migrate --bogus` exit 2; `migrate` with an extra arg exit 2; `migrate --config <temp yaml>` with an empty URL exit 1 and the exact not-configured line. Add `TestMigrateHidesDatabaseURL`: config file present, `TRIBUTARY_DB__URL` is `postgres://tributary:secret-token@127.0.0.1:1/tributary?sslmode=disable`, exit 1, and combined stdout plus stderr does not contain `secret-token` or `127.0.0.1:1`.

→ verify: `go test ./cmd/tributary/` passes and `make verify` passes. An integration check, not a new package: `TEST_DATABASE_URL` is unused here; run `go run ./cmd/tributary migrate --config tributary.example.yaml` with `TRIBUTARY_DB__URL` set to the local URL (copy `tributary.example.yaml` to a temp path if Load requires the file; the example file is valid). Run it twice. Both exit 0. Then `make test-integration` still passes.

Stage `cmd/tributary/`. Commit `F01 T07 S4 Apply migrations from the migrate command.`

5. **S5 Readyz, red then green.** Add `readyChecks` in `cmd/tributary` and a table test before wiring `serve`:

- Empty URL: the open function is not called; the only check is named `db` and its status is `not_configured`.
- URL set and open returns a stub whose `Ready` is `ok`: status `ok`.
- URL set and open returns an error: status `unavailable`, and the status string does not contain the URL.

→ verify: `go test ./cmd/tributary/ -run TestReadyChecks` fails because `readyChecks` does not exist or the open-error case still reports `not_configured`. Implement `readyChecks` and pass it from `serve` instead of `server.NotConfigured("db")`. An empty URL still uses `server.NotConfigured("db")`. A set URL opens the store once and the check calls `Store.Ready`. If open fails, the check returns `unavailable` and `serve` still starts. Log one JSON line at startup, `component` `server`, `outcome` `database_check`, `status` set to that first status, with no URL.

Add table tests in `internal/store` (`package store`, so they can call unexported `readyStatus`) covering `ok`, `migrations_pending` (including a `42P01` query error), and `unavailable`. → verify: those tests fail until `readyStatus` implements the mapping, then pass.

Runtime, against this Compose project only. The Compose `tributary` service already publishes `127.0.0.1:8080`, so stop that service first and leave `db` running: `docker compose -f deploy/compose/compose.yaml stop tributary`. Create a second database `tributary_ready` on `db` (`createdb` via the same `-f` file). Start `go run ./cmd/tributary serve` with the example config, `TRIBUTARY_HTTP__LISTEN=127.0.0.1:8080`, and `TRIBUTARY_DB__URL` pointed at `tributary_ready`. `curl` `http://127.0.0.1:8080/readyz` is 503 and the `db` status is `migrations_pending`. Run `migrate` against that same URL. The next `curl` is 200 and the status is `ok`. Stop the host process. Drop only the database `tributary_ready`. Rebuild and start the image so the container serves this slice: `docker compose -f deploy/compose/compose.yaml build tributary` and `docker compose -f deploy/compose/compose.yaml up -d tributary`. `curl` `http://127.0.0.1:8080/readyz` against the Compose URL (the `tributary` database, already migrated) is 200 and `db` is `ok`. Do not drop `tributary` and do not `down -v`.

→ verify: `go test ./cmd/tributary/ ./internal/store/ ./internal/server/` passes and `make verify` passes. `TestRoutes` still expects `not_configured` from `newTestServer`; do not change that fixture.

Stage `cmd/tributary/` and `internal/store/`. Commit `F01 T07 S5 Check the database from readyz.`

6. **S6 CI service.** Edit only `.github/workflows/ci.yml` job `integration`. Remove the comment that says there is no services key. Add:

```yaml
    services:
      db:
        image: paradedb/paradedb@sha256:5b4acb9de782433c2c990d2285dcc66db7bf85a1f3b2bc2025ac4660408193e3
        env:
          POSTGRES_USER: tributary
          POSTGRES_PASSWORD: tributary
          POSTGRES_DB: tributary
        ports:
          - 5432:5432
        options: >-
          --health-cmd "pg_isready -U tributary"
          --health-interval 2s
          --health-timeout 5s
          --health-retries 30
    env:
      TEST_DATABASE_URL: postgres://tributary:tributary@localhost:5432/tributary?sslmode=disable
```

Keep `make test-integration` as the job step. Do not add a second workflow, a repository secret, or a Docker build job. The digest must equal the digest in `deploy/compose/compose.yaml`. → verify: the integration job is the only job with `services:`; the digests match; `make test-integration` still passes locally. Do not run a live GitHub Actions workflow.

Stage `.github/workflows/ci.yml`. Commit `F01 T07 S6 Run integration tests on the ParadeDB service.`

7. **S7 Docs.** Update every page that states a fact this task changed. Keep Decision sections of ADRs as they are. Use `/tributary/<slug>/` links. Do not add a sidebar entry.

- `README.md`: replace "no database until T07" and the `/readyz` sentence that says the check stays `not_configured` until the database task. Quick start gains `make stack-up`, `tributary migrate` with `TRIBUTARY_DB__URL`, and `/readyz` reaching 200 after migrate. An empty URL stays `not_configured`. The deferred command block keeps `make samples-push` on T09 and T10, and no longer defers Compose or `make test-integration`. The integration job row says the job runs `make test-integration` against the ParadeDB service container.
- `docs/src/content/docs/getting-started.md`: same operator facts, with links to `/tributary/self-hosting/` and `/tributary/reference/cli/`.
- `docs/src/content/docs/self-hosting/index.md`: remove "Status: planned". Document the Compose project, the digest-pinned tag `paradedb/paradedb:0.27.1-pg18` (the digest lives in the yaml; say the image is digest-pinned), loopback ports, the volume path, the local user and password, `shared_preload_libraries`, migrate-then-ready order, the four `db` statuses, HNSW rebuild after bulk load (`m=16`, `ef_construction=64`, `shm_size` 1gb), and that the embedding server stays external until T08. `compose.override.yaml` is gitignored.
- `docs/src/content/docs/reference/configuration.md`: the `/readyz` row lists `not_configured`, `ok`, `migrations_pending`, and `unavailable`. Remove the "Database. Task T07" later-section bullet. Keep `TRIBUTARY_DB__URL` as environment-only.
- `docs/src/content/docs/reference/cli.md`: document `migrate` flags and exit codes (0 applied, 1 config or database failure, 2 bad flags or extra args). `push` stays unimplemented.
- `docs/src/content/docs/architecture.md`: the database is the local stack, not an unbuilt later task. Leave ingest, search, chat, accounts, research, and evaluation as later.
- `docs/src/content/docs/decisions/0010-local-stack.md`, `0009-indexes-and-schema.md`, and `0011-ci-and-verify.md`: rewrite only the consequence sentence that says the task has not happened yet, into present tense. Do not edit `0003-http-shell.md` or `decisions/index.md`.
- Leave `FUTURE.md` and `docs/src/content/docs/index.md` unless a sentence on `index.md` says migrate or the database is unavailable. The overview line that the process is one binary and one Postgres database stays.

→ verify: `make docs` passes. Search `docs/src/content/docs` for `Status: planned. Task T07` and for `not_configured` until and get no hits. `make verify` passes.

Stage `README.md` and `docs/src/content/docs/`. Commit `F01 T07 S7 Document the local database stack.`

### Tests to add

- `migrations/migrations_test.go`: every embedded SQL file has goose Up and Down; `Target()` matches the filenames.
- `internal/store/ready` table test for `readyStatus` (no database).
- `internal/store/store_integration_test.go`: migrate twice, unique `(provider, external_id)`, rolled-back invalid chunk, cascade delete, one active embedding set, embedding state, BM25 `lighthouse`, cosine on fixed 1024-d vectors.
- `cmd/tributary`: migrate flag and exit-code cases, URL redaction, `readyChecks` empty URL / ok / unavailable.

### Commit subjects

1. `F01 T07 S1 Add the ParadeDB Compose stack and image.`
2. `F01 T07 S2 Add the schema v1 goose migrations.`
3. `F01 T07 S3 Add the sqlc store and integration tests.`
4. `F01 T07 S4 Apply migrations from the migrate command.`
5. `F01 T07 S5 Check the database from readyz.`
6. `F01 T07 S6 Run integration tests on the ParadeDB service.`
7. `F01 T07 S7 Document the local database stack.`

### Verify commands

- `make verify`
- `make test-integration` (after `make stack-up`)
- `go tool sqlc generate` then `git diff --exit-code` on `internal/store/db`
- `docker build -f Dockerfile .`
- `make docs`

### Risks / pitfalls

- Mount the volume at `/var/lib/postgresql`, not `/var/lib/postgresql/data`. The pg18 image uses `PGDATA=/var/lib/postgresql/18/docker`.
- Do not set `shared_preload_libraries` to only `pg_search`. The 0.27 image also preloads `pg_cron` and `pg_stat_statements`.
- `go:embed` cannot use `..`. The embed directive lives in package `migrations`, next to the SQL files.
- sqlc may reject the ParadeDB index or `|||`. Use the S3 fallback. Do not hand-edit generated Go.
- pgx connect errors include the URL. The migrate tests must fail if `secret-token` appears.
- `make verify` does not start Docker and does not run the integration tag. Lefthook stays that way.
- A volume left from a failed attempt of this task can be removed with `docker compose -f deploy/compose/compose.yaml down -v`. That flag deletes this project's volume. Do not use it in `make stack-down`, and do not run it against another Compose file.
- HNSW `ef_search` defaults to 40. `SearchCosine` sets it to at least the limit inside the transaction.

### Pause points

- none. Schema v1 is created on a fresh local database. Dropping `tributary_ready` during S5 removes a database this slice just created. Do not drop the `tributary` database and do not touch a deployed instance.

### Out of scope

- T08 embedding client, compatibility check, and calling an embedding server.
- T09 ingest HTTP, upsert, reconcile, and `tributary push`.
- T12 filter columns, RRF, and `hnsw.iterative_scan`.
- Changing `Validate` / `Normalize`, auto-migrating inside `serve`, a release workflow, and `web/`.

### Execute model recommendation

- medium/small. The SQL, module versions, sqlc fallback, volume path, and readiness statuses are fixed in this plan and in `.cursor/rules/decisions.mdc`.

## Test Plan

- Proven without T08: unit test parses every embedded migration; integration tests (`//go:build integration`) migrate a fresh database, insert a document with sections and chunks in one transaction, assert unique `(provider, external_id)`, assert delete cascades to sections, segments, chunks and embeddings, and run one BM25 query and one HNSW cosine query on hand-written rows and fixed vectors.
- Runtime: `make stack-up`, `go run ./cmd/tributary migrate`, `curl /readyz` (ready), stop `db` (not ready), `make stack-down`.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it), `make test-integration`, `sqlc generate` then `git diff --exit-code` on generated files, `docker build .`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] `docker compose -f deploy/compose/compose.yaml up` starts `db` (digest-pinned, loopback port) and `tributary` (non-root, static binary)
- [x] `tributary migrate` applies schema v1 with BM25 and HNSW indexes; rerunning is a no-op
- [x] `/readyz` reports ready only when the DB is reachable and migrations are applied
- [x] Integration tests prove the per-document transaction, the unique key, the delete cascade, and a BM25 and a vector query on fixture rows
- [x] Docs site: self-hosting (local stack) and configuration reference pages updated; README quick start updated
- [x] Tests added or updated for new behavior
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `Fnn Tnn Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

*(Filled by `/task-2-execute`; re-confirmed by `/task-3-complete`)*

2026-12-02, `/task-2-execute`:

- `make verify` green before every commit (lefthook pre-commit also ran it).
- `docker compose -f deploy/compose/compose.yaml config` and `docker build -f Dockerfile .` pass. `make stack-up`: `db` healthy, `shared_preload_libraries` = `pg_search,pg_cron,pg_stat_statements`, `data_directory` = `/var/lib/postgresql/18/docker`, `/healthz` 200, container user `65532:65532`.
- Red runs seen: `go test ./migrations/` (missing `-- +goose Down`), `make test-integration` (store API undefined), `go test ./cmd/tributary/` (migrate still not implemented, usage text), `TestReadyChecks` and `TestReadyStatus` (undefined).
- `make test-integration` passes (8 store cases); afterwards providers, documents, sources, topics, embedding sets, and ingest runs are all 0 rows.
- `go tool sqlc generate` then `git diff --exit-code internal/store/db` clean. sqlc parsed `USING paradedb`, `|||`, and `pdb.score`; no fallback used. Search select lists cast score and distance to `float8`. `EXPLAIN` on the BM25 query shows `TopKScanExecState` on `chunks_search_idx`.
- Image extensions: `vector` 0.8.6, `pg_search` 0.27.1.
- `tributary migrate` twice against the Compose DB: both exit 0, one `applied` log with `version` 1.
- Runtime readiness: fresh `tributary_ready` DB gave `/readyz` 503 `migrations_pending`; after `migrate`, 200 `ok`; `tributary_ready` dropped. Rebuilt Compose `tributary` container: 200 `ok`. Stopping `db`: 503 `unavailable`; restarting it: 200 `ok`.
- CI service image check: the digest-pinned image with its default command preloads `pg_search`; `go test -tags integration ./internal/store/` passed against a throwaway container on `127.0.0.1:55432` (removed). No live GitHub Actions run.
- `make docs` passes; no `Status: planned. Task T07` or `not_configured` until phrases remain; no docs body link without `/tributary/`.

2026-12-02, `/task-3-complete`:

- Tooling present (`Makefile` `verify`, `lefthook.yml`, `.golangci.yml`). `make verify` green: golangci-lint 0 issues, `go test ./...` ok, `go build ./...` ok.
- Compose `db` healthy on the pinned digest; `extversion`: `vector` 0.8.6, `pg_search` 0.27.1. `curl http://127.0.0.1:8080/readyz` → 200 `{"checks":[{"name":"db","status":"ok"}]}`.
- sqlc check in a temp copy: without the `::float8` casts, `Score` and `Distance` generate as `interface{}`.
- Docs check: README, getting-started, self-hosting, configuration and CLI pages match `cmd/tributary` (migrate exit codes and messages, four `db` statuses, `serve` never migrates). No stale page.
- Definition of done applied. Security (`planning/checklists/security.md`): no new untrusted input or auth change; the database URL can carry a password and is never printed or logged (`TestMigrateHidesDatabaseURL`), and the loopback credential is not a secret. Observability: `migrate` logs `applied` / `failed` with `error_class`; `serve` logs one `database_check` line without the URL.

## Files Modified

*(Filled by `/task-2-execute`)*

- `Dockerfile`, `.dockerignore`, `deploy/compose/compose.yaml`
- `migrations/embed.go`, `migrations/migrations_test.go`, `migrations/00001_schema.sql`
- `sqlc.yaml`, `queries/store.sql`, `internal/store/db/*` (generated), `internal/store/store.go`, `internal/store/store_integration_test.go`, `internal/store/ready_test.go`
- `cmd/tributary/main.go`, `cmd/tributary/main_test.go`, `cmd/tributary/ready.go`, `cmd/tributary/ready_test.go`
- `go.mod`, `go.sum`, `Makefile` (`sqlc` target)
- `.github/workflows/ci.yml`
- `.cursor/rules/pgvector-go.mdc` (new), `.cursor/rules/general.mdc` (spoke table), `.cursor/rules/decisions.mdc` (planning entries)
- `README.md`, `docs/src/content/docs/{getting-started,architecture}.md`, `docs/src/content/docs/self-hosting/index.md`, `docs/src/content/docs/reference/{configuration,cli}.md`, `docs/src/content/docs/decisions/{0009-indexes-and-schema,0010-local-stack,0011-ci-and-verify}.md`
- `planning/phases/T07-local-database.md`, `planning/phases/INDEX.md`

Notes for `/task-3-complete`: `paradedb.mdc` still lists the image's pgvector version as unverified; it is 0.8.6. The `pgxvec` helper is its own module (`github.com/pgvector/pgvector-go/pgx` v0.4.1). `discardProvider` lives in the integration test file because the untagged lint build flags it unused. The README gained a pgvector-go Dependencies row in S3.

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F01 T07 S1 Add the ParadeDB Compose stack and image. | 1567ed5 |
| S2 | F01 T07 S2 Add the schema v1 goose migrations. | df2483a |
| S3 | F01 T07 S3 Add the sqlc store and integration tests. | b3a0913 |
| S4 | F01 T07 S4 Apply migrations from the migrate command. | ef75f7b |
| S5 | F01 T07 S5 Check the database from readyz. | 7f177e4 |
| S6 | F01 T07 S6 Run integration tests on the ParadeDB service. | acfb662 |
| S7 | F01 T07 S7 Document the local database stack. | 8722876 |
| S8 | F01 T07 S8 Record close-out for the local database stack. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

```bash
make stack-up
docker compose -f deploy/compose/compose.yaml ps        # db (healthy) and tributary (Up)
TRIBUTARY_DB__URL='postgres://tributary:tributary@127.0.0.1:5432/tributary?sslmode=disable' \
  go run ./cmd/tributary migrate --config tributary.example.yaml   # exit 0, JSON log outcome=applied version=1; rerun is also 0
curl -s -w ' %{http_code}\n' http://127.0.0.1:8080/readyz          # {"checks":[{"name":"db","status":"ok"}]} 200
docker compose -f deploy/compose/compose.yaml stop db
curl -s -w ' %{http_code}\n' http://127.0.0.1:8080/readyz          # status "unavailable", 503
docker compose -f deploy/compose/compose.yaml start db
make test-integration                                              # store cases pass, rows cleaned up
make stack-down                                                    # volume stays
```

## Learnings

- `database.mdc`: **Untyped computed column from sqlc**. Cast `pdb.score(id)` and `<=>` results to `::float8`, or sqlc emits `interface{}`. sqlc v1.31.1 parses the ParadeDB DDL and operators.
- `paradedb.mdc`: the pinned image runs pgvector 0.8.6 and pg_search 0.27.1. This replaces the unverified line.
- `pgvector-go.mdc` (from S3) already records the separate `github.com/pgvector/pgvector-go/pgx` v0.4.1 module.
- Reality notes were added to T08 (embedding-set store API, 1024-dim CHECK), T09 (insert-only `CreateDocument`, `embedding_state` values), and T11 (only `migrate` migrates).

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*

Recorded by T05 `/task-3-complete` on 2026-12-02. `contract.Validate` checks string lengths in code points on the raw input, before `contract.Normalize` applies NFC, and NFC can make a string longer (a 1024 × U+0344 title normalizes to more than 2048 code points). The schema and contract-page limits therefore do not bound the normalized values T07 stores. Do not size `varchar(n)` or `CHECK` length constraints from those limits; use `text`, or plan a decision that rechecks lengths after normalization. The validation order is unchanged in T05. Content offsets are code points after normalization, set by `Normalize`.
