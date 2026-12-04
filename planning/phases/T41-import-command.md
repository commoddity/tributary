# T41 — Import command

**Status**: Pending
**Feature**: F06
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T40
**Next**: T42
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no

## Description

Path: manifest → extracted text → searchable document. This task proves the whole
path end to end for a real manifest: `cmd/tributary-import` streams items, extracts
what is missing from cache, emits contract JSON, and PUTs it to the running
instance. It delivers the command, the intermediate cache, the resume state, and
the run summary. It follows T40 because it sequences the adapters, and precedes
T42, which makes every resulting citation link back to its source.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-03 | created | — | Pending | stub seeded with the F06 insertion | |

## Requirements

- [ ] `tributary-import` command with a manifest path, a server URL, a token, and an explicit cache and state directory that defaults outside the repository (F06 D2, D5, D8).
- [ ] `--export <url>` as an alternative to `--manifest <path>`: walk the paginated export documented in T44 via `next_cursor` to exhaustion and feed each item to the same loader, so no hand-editing step sits between a corpus owner's system and the import (F06 D2).
- [ ] Per item: load from manifest, extract if the fingerprint changed, write the intermediate to the cache, emit contract JSON, and PUT to `/v1/documents` in batches with the same request rules the `push` command uses (F06 D1, D2).
- [ ] Extraction fingerprint: hash of the locator, the extractor name and version, and the extracted byte length. An unchanged fingerprint skips extraction and embedding and reports the item as unchanged (F06 D5).
- [ ] Resume state: a local file records per-item status and fingerprint, so a killed run resumes without redoing finished items (F06 D5).
- [ ] Bounded memory: items are processed one at a time and the intermediate is streamed to disk; the process never holds the whole corpus (F06 Constraint).
- [ ] Failures are per item and reported, never aborting the batch; the exit code distinguishes a clean run from a run with failures and from a misconfiguration (F06 D6).
- [ ] End-of-run summary: created, updated, unchanged, failed, and embedded counts, plus the state and cache paths, with no corpus text (F06 D8).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `cmd/tributary-import/main.go` and subcommand files, `internal/corpus/run.go`, `internal/corpus/cache.go`, `internal/corpus/state.go`, with tests beside each.
- Spokes: `go.mdc`, `ingest.mdc`, `corpus-import.mdc`, `private-material.mdc` (state path never inside the repo), `security.mdc` (token handling).
- Reuse the `push` command's HTTP client and contract-JSON encoding from `cmd/tributary/push.go` rather than a second implementation. Its flags are the settled shape: `--config` plus `--url` defaulting to `http://127.0.0.1:8080`, with the token read from `TRIBUTARY_AUTH__PUSH_TOKEN` (permission `ingest:write`) and the process exiting 2 when it is absent. Mirror that rather than inventing a token flag.
- Exit codes already have a convention: 0 clean, 1 a failed item or an HTTP/config/auth error, 2 usage or misconfiguration. Keep it, and add the per-item failure count to stdout so a run with failures is still machine-readable.
- Pitfall: a state path that defaults to the working directory can land inside the repo; make the default an explicit user cache directory and fail closed otherwise.
- Pitfall: the fingerprint must cover the extractor *and its version*, not just the locator. A parser upgrade that changes output, or a switch between a flat and a structured PDF path, must count as changed or a re-run silently keeps the old extraction.
- Note: F05 settled authentication. There is no dev token; `TRIBUTARY_AUTH__DEV_TOKEN` is refused at config load. The importer needs a real `ingest:write` token from the configured issuer, so its proof steps depend on the local auth server being up.
- Reference: `planning/intents/F06.md` decisions 1, 2, 5, 6, 7 (book provenance), 8, 9.

## Execution plan (filled by /task-1-plan)

**Date:**
**Codebase snapshot:**
**Feature:** F06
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

- Run test against an `httptest` server with a fake manifest and fake extractor: created counts, PUT bodies validate against `contract.Validate`.
- Re-run test: zero extraction calls and zero PUT changes, all items unchanged.
- Resume test: interrupt after the first item, restart, and assert the finished item is not re-extracted.
- Failure test: one bad locator plus one good item; the good item still imports and the exit code reports failure.
- State-path test: a default inside the repository is refused.
- Log test: no extracted text appears in the summary or errors.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] A manifest imports end to end against a local instance and the documents are searchable.
- [ ] Re-running an unchanged manifest extracts nothing and reports all items unchanged.
- [ ] An interrupted run resumes without duplicating finished work.
- [ ] A single bad item does not stop the batch, and the exit code reflects it.
- [ ] The state and cache never default inside the repository.
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F06 T41 Sn One sentence.`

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
