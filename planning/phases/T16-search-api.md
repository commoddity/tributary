# T16 — Search HTTP API

**Status**: Pending
**Feature**: F02
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T15
**Next**: T17
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no

## Description

Delivers the v1 retrieval HTTP surface in `internal/api` — search, document metadata, policy-aware paged content, expand and facets — behind F01's dev-token middleware, plus the OpenAPI 3.1 contract at `openapi/tributary.yaml` kept in lockstep with the router by a test. It follows T15 because it exposes the finished pipeline (fused, reranked, diversified, policy-trimmed), and precedes the MCP server (T17), which reuses the same `Retriever` methods completed here.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] `GET|POST /v1/search` → `{results: [{chunk_id, document_id, title, kind, source, authors, published_at, snippet, locator, deep_link, score, rank_sources: {bm25, vector, rerank}}], warnings: [], meta: {took_ms, reranked}}` (F02 D9)
- [ ] `GET /v1/documents/{id}` → metadata (F02 D9)
- [ ] `GET /v1/documents/{id}/content?section=&offset=&max_chars=` → paged text with `next_offset`, trimmed by the T14 policy helper (F02 D8, D9)
- [ ] `POST /v1/expand` → reading unit for a `chunk_id`, policy-trimmed (F02 D8, D9)
- [ ] `GET /v1/facets` → topics (with categories), sources, kinds, date histogram, counts (F02 D9)
- [ ] `Retriever` gains `Fetch` and `ListFacets` (internal calls untrimmed) (F02 D11)
- [ ] Boundary validation: limits on `q` length, page size, `max_chars`, filter values (exact limits chosen during `/task-1-plan`); JSON errors `{"error","message"}` (F02 Quality bar; F01 D5)
- [ ] Every route authenticated by the existing `internal/auth` dev-token middleware (F02 Constraint; F01 D9)
- [ ] OpenAPI 3.1 in `openapi/tributary.yaml`; a test fails when a registered route is missing from the spec; docs reference page generated from it (F02 D9, Quality bar)

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Suggested files: `internal/api/{search.go,documents.go,expand.go,facets.go,errors.go}`, `internal/api/openapi_test.go`, `openapi/tributary.yaml`, `queries/facets.sql`.
- Consider splitting: (a) search + OpenAPI + route↔spec test, (b) documents/content/expand/facets — decide in `/task-1-plan`.
- Read `.cursor/rules/retrieval.mdc`, `.cursor/rules/security.mdc`, `.cursor/rules/docs.mdc`, `.cursor/rules/go.mdc`.
- Pitfalls: if F01's ingest routes (T09) are not yet in the spec, the route↔spec test fails — add them or scope the test explicitly; `GET /v1/search` and `POST /v1/search` must parse the same filter set identically; `max_chars` paging must not split a UTF-8 rune.
- Reference: `planning/intents/F02.md` D8, D9, D11; `planning/checklists/security.md`.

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

- Without T17: `httptest` handler table tests with a fake `Retriever` (valid query, oversized `q`, bad page size, bad filter, missing token → 401, JSON error shape); policy table test per content endpoint × policy value; route↔spec test parsing `openapi/tributary.yaml`. Integration (`//go:build integration`, sample corpus): `GET /v1/search?q=…` returns expected passages; content pages through a long book section to `next_offset` exhaustion.
- Commands: `make verify`; `make test-integration`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] `GET /v1/search?q=…` over the sample corpus returns expected passages with locators, deep links and `meta`
- [ ] Content paging walks a long book section with `next_offset`; output changes with `display.full_text`
- [ ] Invalid input and missing auth return JSON errors with the right status codes
- [ ] Removing a route from the spec makes the route↔spec test fail
- [ ] Docs site search API reference page (from OpenAPI) and configuration reference are updated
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
