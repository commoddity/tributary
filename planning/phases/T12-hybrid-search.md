# T12 — Hybrid search core

**Status**: Pending
**Feature**: F02
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T11
**Next**: T13
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

Delivers `internal/search`: a query embedded with the Qwen3 instruction format, BM25 top 100 (`pg_search`) and vector top 100 (cosine on `halfvec`, active embedding set) run in parallel, fused by RRF (k = 60), sorted deterministically, narrowed by filters and diversified per document/source. It comes first in F02 because every later layer (reading units, policy, reranking, HTTP, MCP, the F03 harness) consumes its ranked candidates; it stands on F01's schema, BM25/HNSW indexes and embedding client (T07, T08) and is proved against the sample corpus (T10).

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] Pipeline in `internal/search`: `q` → (fewer than 3 letters/digits: BM25 only) → BM25 top 100 ∥ vector top 100 → RRF k = 60 → sort score desc, chunk id asc → keep top 12 (10–20) → diversity → result assembly; every K/limit is config (`search.*`, names fixed in `/task-1-plan`) (F02 D1)
- [ ] Query embedding via `internal/embed` with the active embedding set and `Instruct: Given a research question, retrieve passages that answer it\nQuery: <q>`; instruction text configurable; documents carry no instruction (F02 D2)
- [ ] Filters `kinds[]`, `published_after`/`published_before`, `topics[]` (slugs, all must match), `sources[]`, `language`, `provider`, `document_ids[]`; validated at the boundary; expressed inside the `pg_search` query for BM25 (F02 D3)
- [ ] Filtered vector search uses pgvector iterative index scans (`hnsw.iterative_scan` = `relaxed_order` or `strict_order`, chosen during `/task-1-plan`) so a selective filter still fills a page (F02 D3)
- [ ] Diversity: at most 3 chunks per document and 4 per source (configurable); adjacent chunks of one document merge into one hit with a combined locator (F02 D4)
- [ ] Each result records `rank_sources` (`bm25`, `vector` ranks/scores; `rerank` empty until T15) (F02 D9)
- [ ] Internal `Retriever` interface started with `Search(ctx, SearchRequest) (SearchResponse, error)`, shaped like the MCP `search` tool; `Expand`/`Fetch`/`ListFacets` added by T13/T16 (F02 D11)
- [ ] One info log per search: `took_ms`, candidate counts per source, reranked flag, degradation; query text at debug only (F02 D12)
- [ ] p50 latency measured on the sample corpus and recorded; whether a synthetic ~400k-chunk scale test runs here or in T18 is chosen during `/task-1-plan` (F02 Success)

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Suggested files: `internal/search/{search.go,fuse.go,diversity.go,filters.go}`, `queries/search.sql` (sqlc), `internal/search/search_integration_test.go`.
- Keep `Fuse`, `Diversify`, filter validation and the short-query rule pure; only candidate generation touches the DB. Run the two candidate queries with `errgroup`.
- Read `.cursor/rules/retrieval.mdc`, `.cursor/rules/paradedb.mdc` (BM25 syntax, `hnsw.iterative_scan`, `ef_search` — the default `ef_search` of 40 caps a top-100 vector query near 40 rows), `.cursor/rules/database.mdc`, `.cursor/rules/embeddings.mdc`, `.cursor/rules/go.mdc`.
- Pitfalls: *Filtered search returns a short page* — assert page size under a selective filter; *Order assumed from a map* — RRF accumulates in a map, sort with a total order; `SET LOCAL hnsw.iterative_scan` needs a transaction around the vector query.
- Reference: `planning/intents/F02.md` D1–D4, D11, D12; F01 D13–D15 (indexes, schema).

## Execution plan (filled by /task-1-plan)

**Date:**
**Codebase snapshot:**
**Feature:** F02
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

- Without T13: unit table tests for RRF (ties broken by chunk id, k = 60 arithmetic, one-sided candidates), short-query rule, filter validation (bad slugs, inverted date range, unknown kind), diversity caps and adjacent merging; fake embedder (F01 D12). Integration (`//go:build integration`, sample corpus pushed): sample questions return expected chunk ids; each filter narrows correctly; selective filter still returns a full page; BM25-only path for a 2-character query. Latency: a benchmark or integration timing over the sample questions, p50 recorded.
- Commands: `make verify`; `make test-integration` (local Compose DB with `make samples-push` done)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] Sample questions return their expected passages in deterministic order across repeated runs
- [ ] Every filter narrows results correctly; a selective filter on vector search still fills the requested page
- [ ] Diversity caps (3/document, 4/source) hold and adjacent chunks merge with a combined locator
- [ ] p50 latency on the sample corpus is measured and recorded, with the ~400k-chunk plan noted
- [ ] Docs site retrieval concept page and configuration reference describe the pipeline, filters and `search.*` keys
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
