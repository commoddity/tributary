# T09 — Ingest API

**Status**: Pending
**Feature**: F01
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T08
**Next**: T10
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Wires the ingest pipeline (validate → normalize → chunk → store → embed → index) behind the authenticated HTTP API: batch upsert, batch delete, provider reconcile and ingest-run status. It adds per-document transactions, idempotency (unchanged content makes zero embedding calls), `pending_embedding` retry, and the `tributary push` CLI that reads contract JSON files and calls the API. It comes after every layer it composes (contract T05, chunkers T06, store T07, embedder T08, auth middleware T02), and the sample corpus (T10) is pushed through it.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] `internal/ingest` pipeline: validate (T05) → normalize → chunk (T06) → store in one transaction per document (T07) → embed (T08) → index. A rejected document is never partially written (F01 Quality bar, ingest.mdc 3).
- [ ] `PUT /v1/documents`: batch upsert, default max 100 documents or 25 MB per request (configurable; keys chosen during /task-1-plan); per-document status `created | updated | unchanged | rejected` with reasons and counts (sections, chunks, embedded) (F01 D7).
- [ ] Idempotency: identical content → `unchanged` and zero embedding calls; a changed document re-chunks, and only chunks whose `content_hash` changed are re-embedded (F01 Outcome, D11, ingest.mdc 2).
- [ ] `DELETE /v1/documents`: batch delete by `{provider, external_id}`; cascade removes sections, segments, chunks and embeddings (F01 D7, D15).
- [ ] `POST /v1/providers/{provider}/reconcile`: the provider sends its complete list of live `external_id`s (streamed or chunked; wire format chosen during /task-1-plan); Tributary deletes that provider's documents not in the list and reports what it removed (F01 D7).
- [ ] `GET /v1/ingest/runs/{id}`: status of a long batch from `ingest_runs` + `ingest_run_items`; the upsert response says whether embedding runs asynchronously after commit (F01 D7, D15).
- [ ] An embedding failure leaves the document stored and marked `pending_embedding`, retried later, never silently dropped; retry trigger chosen during /task-1-plan (ingest.mdc 9).
- [ ] Every route is wrapped by the T02 auth middleware (dev token `TRIBUTARY_AUTH__DEV_TOKEN`) (F01 D9).
- [ ] `tributary push <dir|file.jsonl>`: reads documents in contract JSON (one per file or JSON Lines), calls the ingest API, prints per-document status and counts. Server URL and token config chosen during /task-1-plan (F01 D8).
- [ ] Logs record per-document outcome and counts, never document text (F01 D4, ingest.mdc 10).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Consider splitting: pipeline + upsert + idempotency; delete + reconcile + runs; `push` CLI. That is three slices with more than 5 natural behavior ACs. Keep ≤5 ACs here, and ask the human whether to split the INDEX row if the plan grows.
- INDEX Notes list "dev-token auth" for this task. In this plan the middleware is built in T02 and T09 only applies it to the ingest routes.
- Pitfall *Re-push re-embeds unchanged content*: compare stored `content_hash` per chunk before embedding; keep a test that pushes twice and asserts zero embed calls (use a counting fake embedder).
- Pitfalls: request size must be enforced before decoding the whole body (`http.MaxBytesReader`); embedding must not run inside the document's DB transaction; reconcile with an empty list would delete everything for a provider, so the plan must state the guard; no OpenAPI contract yet (that arrives in F02, T16).
- Spokes: `ingest.mdc`, `security.mdc`, `go.mdc` logging, `database.mdc`.
- Reference: F01 D4, D6–D9, D11, D15; `planning/checklists/security.md`.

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

- Proven without T10 (fixtures from `internal/contract/testdata/`): unit tests with a store fake and a counting fake embedder (status per document, limits, rejection reasons, unchanged → zero embed calls, one edited paragraph → only affected chunks re-embedded, embed failure → `pending_embedding`); `httptest` handler tests (401 without token, JSON error shape, oversize request); integration tests (`//go:build integration`) against the local database for the transaction, delete cascade, reconcile removal and run status.
- Runtime: `make stack-up`, `tributary migrate`, `tributary serve`, `tributary push internal/contract/testdata/…` twice; the second run reports all `unchanged`.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it), `make test-integration`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] `PUT /v1/documents` returns per-document `created | updated | unchanged | rejected` with reasons and counts; a rejected document leaves no rows
- [ ] Re-pushing unchanged documents reports `unchanged` with zero embedding calls; editing one paragraph re-embeds only the affected chunks
- [ ] `DELETE /v1/documents` and reconcile remove documents with their sections, segments, chunks and embeddings, and report what was removed
- [ ] An embedding failure leaves the document `pending_embedding`, and a later retry completes it; `GET /v1/ingest/runs/{id}` reports run status
- [ ] `tributary push <dir|file.jsonl>` ingests through the API with the dev token and prints per-document status
- [ ] Docs site: Reference → Ingest API and CLI (`push`) pages updated, plus configuration reference for new keys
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

Recorded by T06 close-out on 2026-12-02. `chunk.Split` does not bound its own cost. A sentence with no usable space is hard-split one rune-prefix count at a time, about 1.2 s per 1,000 code points, so a multi-megabyte spaceless document inside the 25 MB request limit would run for hours. The chunker v1 behavior is locked by golden files. If ingest needs a bound, this task sets it at the route, or records a decision before a chunker `v2`.

Recorded by T07 close-out on 2026-12-02. `internal/store.CreateDocument` writes provider, source, document, sections or segments, chunks, and topics in one transaction, but it is insert-only: a second create with the same provider and external id fails with SQLSTATE `23505`. It does not call `contract.Validate` or `chunk.Split`. Upsert, the unchanged-content check (per-chunk `content_hash` is stored), and reconcile still need queries here. `documents.embedding_state` is `text` with `CHECK (embedding_state IN ('pending_embedding', 'embedded'))` and defaults to `pending_embedding`. `FindDocument`, `DeleteDocument` (which cascades), and `SetEmbeddingState` exist. `serve` never migrates. Operators run `tributary migrate` first.
