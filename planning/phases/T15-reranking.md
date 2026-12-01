# T15 — Reranking

**Status**: Pending
**Feature**: F02
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T14
**Next**: T16
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Delivers `internal/rerank`: a `Reranker` interface, one token-priced API vendor client (vendor chosen during `/task-1-plan` from official docs and pricing), and its insertion into the T12 pipeline between the deterministic sort and the keep-top-M cut, with a 3 s timeout that degrades to fused order. It comes after the pure retrieval core (T12–T14) because it is the first external process in F02, and before the HTTP/MCP surfaces so they expose reranked results and the `warnings` entry from day one.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] Interface `Rerank(ctx, query string, candidates []Candidate) ([]Scored, error)` in `internal/rerank` (F02 D5)
- [ ] One API vendor implementation; vendor chosen during `/task-1-plan`; API key from env only (e.g. `TRIBUTARY_RERANK__API_KEY`), never logged (F02 D5; F01 D3)
- [ ] Pipeline reranks the top 100 (configurable 50–150) then keeps top 12 (10–20) before diversity; `rank_sources.rerank` filled (F02 D1, D9)
- [ ] Timeout default 3 s (`rerank.timeout`); on timeout or error: fused order, log `rerank_degraded`, append a `warnings` entry, never fail the request (F02 D5)
- [ ] `rerank.provider: none` disables reranking; `meta.reranked` reflects reality (F02 D5, D9)
- [ ] Fake reranker for unit tests; vendor client tested against `httptest` with recorded fixtures — no paid calls (hub quality bar)

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Suggested files: `internal/rerank/{rerank.go,<vendor>.go,fake.go}`, `internal/rerank/testdata/*.json`; pipeline wiring in `internal/search`.
- Read `.cursor/rules/reranker.mdc` (verified vendor comparison: request/response shape, limits, pricing). Pick the vendor in /task-1-plan, re-open its Docs URL, and record the choice in that spoke.
- Read `.cursor/rules/retrieval.mdc`, `.cursor/rules/go.mdc` (logging).
- Pitfalls: vendor returns indices into the input list — map back to chunk ids and keep a deterministic tie-break; candidates past the vendor's document/token limit must be truncated; honour `ctx` deadline in addition to the HTTP client timeout.
- Reference: `planning/intents/F02.md` D1, D5; F02 Constraint (cost stays in cents per month).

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

- Without T16: unit tests with the fake reranker (reorders results; error → fused order + warning; slow fake beyond timeout → degraded; `provider: none` → no call); vendor client against `httptest` with recorded fixtures (success, 429, 5xx, malformed body); a log-capture test for `rerank_degraded`. Integration (`//go:build integration`) runs the pipeline with the fake reranker on the sample corpus.
- Commands: `make verify`; `make test-integration`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] With a reranker configured, results are reordered by reranker scores
- [ ] Timeout or error falls back to fused order, logs `rerank_degraded` and returns a `warnings` entry
- [ ] `rerank.provider: none` makes no reranker call and reports `reranked: false`
- [ ] `.cursor/rules/reranker.mdc` exists with an opened Docs URL; docs site configuration reference lists `rerank.*` keys and the vendor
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
