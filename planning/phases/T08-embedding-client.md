# T08 — Embedding client

**Status**: Pending
**Feature**: F01
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T07
**Next**: T09
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Delivers the OpenAI-compatible embedding client (batched, bounded concurrency, retries with backoff, timeouts), `embedding_set` handling so vectors from a new model can be backfilled side by side and switched atomically, a deterministic fake embedder for unit tests, and the compatibility check that must pass before the local server and the bulk host are mixed in one set. It is the first external process: it needs the `embedding_sets` table (T07), and the ingest pipeline (T09) calls it.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] `internal/embed`: a small consumer-declared `Embedder` interface and an OpenAI-compatible client calling `POST {base_url}/v1/embeddings` (F01 D12, go.mdc conventions).
- [ ] Batching default 32 inputs per call; bounded concurrency default 4; retries with backoff on 429/5xx; per-request timeout. Config key names chosen during /task-1-plan; the API key comes from the environment only (F01 D12, D3).
- [ ] Model Qwen3-Embedding-0.6B, 1,024 dimensions. Responses are checked: vector count equals input count, order by `index`, dimension 1024 (F01 Constraint).
- [ ] Documents are embedded without an instruction. Queries (F02) use `Instruct: <task>\nQuery: <text>`; whether the query formatter lands here or in F02 is chosen during /task-1-plan (F01 D12).
- [ ] `embedding_sets` (model id, dimensions, endpoint label, created_at, `active`): create or look up a set, one active set, atomic switch, via `internal/store` (F01 D12, ingest.mdc 8).
- [ ] Fake embedder (deterministic hash vectors) used by unit tests; no test, lint or CI step calls a real endpoint (F01 D12, hub quality bar).
- [ ] Compatibility check: embeds the same sample texts through the local server and the bulk API host and requires cosine ≥ 0.99 before they share a set; otherwise the bulk host is not used (F01 D12). Command name and shape chosen during /task-1-plan (F01 D2 lists only `serve`, `migrate`, `push`, later `eval`).
- [ ] The real compatibility run against the bulk host is a manual operator step: a few sample texts, cost well under one US cent, recorded in the task file. Agents do not run it without an explicit yes.
- [ ] Logs per batch: operation, outcome, counts, latency, retry count; never input text or keys (F01 D4).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Read `.cursor/rules/embeddings.mdc`: hosts differ in path prefix (store the base URL up to the version prefix, append `/embeddings`), the local server truncates at its default context length, normalize vectors in the client.
- Unit tests use `httptest.Server` for the wire format (429 then 200, 5xx exhaustion, timeout, wrong dimension, shuffled `index`) and the fake embedder elsewhere. Use `errgroup` with `SetLimit` for concurrency (go.mdc 8).
- Pitfalls: some OpenAI-compatible servers default to or reject `encoding_format`; inputs over the model's context may be truncated silently; honour `Retry-After` when present; context cancellation must stop retries.
- Never start, stop or reconfigure the shared embedding server container; reach it only by its configured URL (local-stack.mdc 2).
- Spokes: `ingest.mdc`, `go.mdc` logging (internal/embed), `security.mdc` (API key handling).
- Reference: F01 D3, D4, D12, D15; `planning/checklists/observability.md`.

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

- Proven without T09: table-driven unit tests against `httptest` (batch splitting at 32, max 4 in flight, retry on 429/5xx with backoff, give-up after the retry limit, timeout, response validation); fake embedder determinism; cosine computation and the 0.99 threshold on fixed vectors; integration test (`//go:build integration`) for creating and atomically switching the active `embedding_set`.
- Manual (operator, optional): run the compatibility check against the local server and the bulk host; record cosine values and cost.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it), `make test-integration`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] The client sends batches of at most 32 with at most 4 requests in flight, retries 429/5xx with backoff, and fails cleanly after the retry limit or timeout
- [ ] Responses with the wrong count, order or dimension are rejected with a wrapped error
- [ ] Exactly one `embedding_set` is active; switching the active set is atomic
- [ ] The compatibility check passes at cosine ≥ 0.99 and refuses the bulk host below it (proven with fixture vectors)
- [ ] Docs site: configuration reference (embedding keys) and self-hosting page (endpoints, compatibility check) updated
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

Recorded by T07 close-out on 2026-12-02. `internal/store` already has `CreateEmbeddingSet` (inserted inactive), `ActivateEmbeddingSet` (clears the active set and activates one in a single transaction; an unknown id is an error), and `InsertChunkEmbedding` taking a `pgvector.HalfVector`. A partial unique index allows one active set. `embedding_sets.dimensions` has `CHECK (dimensions = 1024)` and `chunk_embeddings.embedding` is `halfvec(1024)`, so another dimension needs a migration. There is no lookup-by-model query yet. Add it in `queries/` and regenerate with `make sqlc` rather than writing SQL outside the store.
