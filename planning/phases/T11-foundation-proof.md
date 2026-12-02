# T11 — Foundation proof

**Status**: Pending
**Feature**: F01
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T10
**Next**: T12
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Holistic proof of F01: walk every Success bullet of `planning/intents/F01.md` end to end on the local stack, fix only the gaps found, and record the evidence. Behavior change is `no` unless a gap fix changes code; then it flips to `yes` and each fix starts with a failing test. It is last in F01 because it exercises every layer together, and F02 retrieval (T12) builds on the proven index.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] `docker compose -f deploy/compose/compose.yaml up` starts ParadeDB and Tributary; `tributary migrate` (or startup) applies embedded migrations (F01 Success 1).
- [ ] `make samples-push` ingests the sample corpus: every document has sections or segments, chunks, an embedding per chunk in the active set, and a BM25 index entry; counts are reported per document (F01 Success 2). Check with SQL counts.
- [ ] Pushing the same files again reports every document `unchanged` with zero embedding calls (F01 Success 3). How embed calls are observed (run report, log counter) is chosen during /task-1-plan.
- [ ] Editing one chunk's text re-embeds only the affected chunks; deleting a document removes its sections, chunks and embeddings (F01 Success 4).
- [ ] A SQL-level BM25 smoke query and a vector smoke query each return the expected sample passage; both queries are recorded in this file (F01 Success 5, D13, D14).
- [ ] `make verify`, `make test-integration` and `make docs` are green (F01 Success 6).
- [ ] CI green and Pages deploy from `main` (F01 Success 6). These need the GitHub remote, which the operator creates only after the full private-term scan (F01 D1). If it does not exist yet, record local evidence (workflow lint or review, `make docs`) and mark the remote check pending for the operator.
- [ ] Embeddings for the proof come from the operator-configured local endpoint (via `compose.override.yaml`). Agents never start or reconfigure the shared embedding server (F01 D16, D22).
- [ ] Fix only gaps found; each fix is its own commit with a failing test first. Results are recorded per Success bullet.

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Script the walk as a repeatable sequence (commands in the Verification section; a helper under `scripts/` only if the plan justifies it). Run from a fresh volume: `make stack-down`, remove this project's volume, `make stack-up`.
- Removing this project's own Compose volume is allowed (local-stack.mdc 2). Never touch other projects' volumes or containers.
- Pitfalls: HNSW is approximate, so pick a smoke query whose nearest passage is unambiguous; BM25 smoke uses an English-stemmed term present in exactly one sample passage; edit-one-chunk should change one paragraph inside one section so the expected re-embed count is exact.
- Run `scripts/check-private-terms.sh --all` before declaring F01 done; it gates the operator's first push (private-material.mdc 6).
- Spokes: `ingest.mdc`, `database.mdc`, `local-stack.mdc`, `docs.mdc`, `private-material.mdc`.
- Reference: F01 Success, Quality bar, D1, D13, D14, D16, D22.

## Execution plan (filled by /task-1-plan)

**Date:**
**Codebase snapshot:**
**Feature:** F01
**Execute model:** medium/small (default) | large (only if justified)
**Behavior change:** no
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

- This is the proof: the end-to-end walk on the local stack, with SQL checks after each step (row counts per table, embeddings per active set, `pending_embedding` count = 0).
- Gap fixes: table-driven unit tests or `//go:build integration` tests that fail before the fix.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it), `make stack-up`, `go run ./cmd/tributary migrate`, `make samples-push` (twice), `make test-integration`, `make docs`, `scripts/check-private-terms.sh --all`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] From a fresh volume: compose up, migrate and `make samples-push` succeed with per-document counts, and SQL confirms chunks, embeddings and BM25 coverage for every document
- [ ] A second push reports all `unchanged` with zero embedding calls; a one-paragraph edit re-embeds only the affected chunks; a delete removes all dependent rows
- [ ] The recorded BM25 and vector smoke queries return the expected sample passage
- [ ] `make verify`, `make test-integration` and `make docs` are green; CI/Pages is recorded green or pending the operator's first push
- [ ] Docs site and README match the walked operator path (quick start reproduced verbatim); gaps fixed are documented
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

Recorded by T07 close-out on 2026-12-02. Only `tributary migrate` applies migrations. `serve` never does, so the "(or startup)" branch in Requirements does not exist. Until `migrate` runs, `/readyz` is 503 with `db` set to `migrations_pending`. After it runs, `/readyz` is 200 with `db` set to `ok`.
