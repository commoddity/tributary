# T07 — Local database stack

**Status**: Pending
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

- Consider splitting: compose + Dockerfile, schema + indexes, sqlc + store + `migrate`, and the CI service container are four slices. At minimum give each its own commit. If the plan exceeds 5 behavior ACs, ask the human to split the INDEX row.
- Read `.cursor/rules/paradedb.mdc`: BM25 DDL for `pg_search` 0.27 (`USING paradedb`, stemmer syntax), the digest-pinned image, and that `halfvec` needs pgvector HNSW (`halfvec_cosine_ops`), not ParadeDB vector indexing.
- Pitfalls: *sqlc cannot see a conditional table* (prefer plain `CREATE … IF NOT EXISTS`); *Goose migration without annotations* (add a unit test that parses every embedded migration). sqlc may not know `halfvec` or the `bm25` index method; a type override (and a pgvector Go type) may be needed, chosen during /task-1-plan.
- Irreversible: schema v1 on an empty local database is reversible (`no`). Later destructive migrations (dropping columns or tables with data, truncation) are irreversible and must pause for a human (database.mdc 7).
- Spokes: `database.mdc`, `local-stack.mdc`, `go.mdc` logging (cmd). Docs URLs: pgx https://pkg.go.dev/github.com/jackc/pgx/v5 · sqlc https://docs.sqlc.dev/ · goose https://pressly.github.io/goose/ · Compose https://docs.docker.com/compose/ · multi-stage https://docs.docker.com/build/building/multi-stage/
- Reference: F01 D2, D5, D13–D17, D22.

## Execution plan (filled by /task-1-plan)

**Date:**
**Codebase snapshot:**
**Feature:** F01
**Execute model:** medium/small (default) | large (only if justified)
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- …

### Steps
1. … → verify: …
2. Behavior change: failing test → verify: it fails for the intended reason
3. Implementation → verify: the test passes

### Tests to add
- …

### Commit subjects
1. `Fnn Tnn S1 One imperative sentence.`

### Verify commands
- `make verify`

### Risks / pitfalls
- …

### Pause points
- none

### Out of scope
- …

### Execute model recommendation
- medium/small (default) | large — rationale: …

## Test Plan

- Proven without T08: unit test parses every embedded migration; integration tests (`//go:build integration`) migrate a fresh database, insert a document with sections and chunks in one transaction, assert unique `(provider, external_id)`, assert delete cascades to sections, segments, chunks and embeddings, and run one BM25 query and one HNSW cosine query on hand-written rows and fixed vectors.
- Runtime: `make stack-up`, `go run ./cmd/tributary migrate`, `curl /readyz` (ready), stop `db` (not ready), `make stack-down`.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it), `make test-integration`, `sqlc generate` then `git diff --exit-code` on generated files, `docker build .`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] `docker compose -f deploy/compose/compose.yaml up` starts `db` (digest-pinned, loopback port) and `tributary` (non-root, static binary)
- [ ] `tributary migrate` applies schema v1 with BM25 and HNSW indexes; rerunning is a no-op
- [ ] `/readyz` reports ready only when the DB is reachable and migrations are applied
- [ ] Integration tests prove the per-document transaction, the unique key, the delete cascade, and a BM25 and a vector query on fixture rows
- [ ] Docs site: self-hosting (local stack) and configuration reference pages updated; README quick start updated
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `Fnn Tnn Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

*(Filled by `/task-2-execute`; re-confirmed by `/task-3-complete`)*

## Files Modified

*(Filled by `/task-2-execute`)*

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| | | |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

*(Filled by `/task-3-complete` — runnable commands and what to look for, or
`Nothing to test — <why>`)*

## Learnings

*(Filled by `/task-3-complete` / dialectic — link rule entries)*

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*

Recorded by T05 `/task-3-complete` on 2026-12-02. `contract.Validate` checks string lengths in code points on the raw input, before `contract.Normalize` applies NFC, and NFC can make a string longer (a 1024 × U+0344 title normalizes to more than 2048 code points). The schema and contract-page limits therefore do not bound the normalized values T07 stores. Do not size `varchar(n)` or `CHECK` length constraints from those limits; use `text`, or plan a decision that rechecks lengths after normalization. The validation order is unchanged in T05. Content offsets are code points after normalization, set by `Normalize`.
