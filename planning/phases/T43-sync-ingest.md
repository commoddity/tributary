# T43 — Sync and bulk ingest

**Status**: Pending
**Feature**: F06
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T42
**Next**: T44
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no

## Description

Path: export endpoint → periodic updates. `T41` made the importer able to walk a
paginated export once. This task adds the other half: a mode that repeats that
walk on an interval, and the bookkeeping that makes a repeat cheap and correct.
Bulk and sync share one loader, one cache and one resume state, so a sync run is
a bulk run with a watermark. It sits before the proof because the proof must show
both modes agreeing.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-03 | created | — | Pending | stub seeded with the F06 insertion | |

## Requirements

- [ ] `tributary-import serve --export <url> --every <duration>` runs a bulk walk immediately, then repeats on a fixed interval. `--every` is a Go duration (`24h`, `6h30m`); a value below a sane floor is a configuration error naming the flag (F06 D9).
- [ ] Modes are explicit and share one pipeline: `--manifest`, `--export` (bulk, once) and `serve --export` (sync). `serve` without `--export` is a usage error; `--manifest` combined with `serve` is a usage error, because a file has no `since` semantics (F06 D9).
- [ ] The **watermark** is the start time of the last successful run, persisted beside the resume state, outside the repository. A sync run sends it as `since`; a bulk run sends no `since` (F06 D9).
- [ ] The watermark advances only after a run completes without a fatal error. A failed or interrupted run leaves it untouched, so the next run retries the same window rather than skipping it (F06 D9).
- [ ] `since` selects items whose `updated_at` is at or after the watermark, adjusted backwards by a small overlap (a configurable skew, default one interval at most, capped) so an item written during the previous run is not missed by a clock difference between the two systems (F06 D9). The fingerprint remains the authority: an overlapped item that did not change costs no extraction and no embedding.
- [ ] A run in sync mode reports the same summary as bulk, plus the window it covered and whether the watermark advanced (F06 D9).
- [ ] **Tombstones**: an export item with `deleted: true` and an `external_id` deletes that document by `provider`/`external_id` through the ingest delete path, and is idempotent when the document is already gone (F06 D10).
- [ ] A tombstone carries no locator and no metadata; receiving one with a `url` or `file` field is a per-item error rather than a guess (F06 D10).
- [ ] A fetch that returns 404 is a **per-item failure** and leaves the stored document untouched. Only an explicit tombstone deletes (F06 D10).
- [ ] Overlapping runs are prevented: a second `serve` or bulk process against the same state path refuses to start while a lock is held, naming the lock path (F06 D9).
- [ ] `serve` shuts down cleanly on SIGINT/SIGTERM: an in-flight run finishes its current item or aborts safely without advancing the watermark, and the process exits non-zero when the last run failed (F06 D9).
- [ ] Sync never runs in the server process. `cmd/tributary` gains no fetcher; the ticker lives in `cmd/tributary-import` and uses the same guarded client as a bulk run (F06 D1, D9).
- [ ] Logging for the long-running path: one structured line per run at start and end with counts and window, one per failure with the item position and stage, and no corpus text, title or URL (F06 D8; `go.mdc`).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `cmd/tributary-import/serve.go` (flag surface and signal handling), `internal/corpus/sync.go` (ticker, watermark, window arithmetic), `internal/corpus/state.go` (watermark + lock beside the existing resume state), `internal/corpus/export.go` (tombstone handling and `since` parameter), with tests beside each.
- Spokes: `go.mdc`, `corpus-import.mdc`, `ingest.mdc`, `security.mdc` (token handling), `observability` checklist (this task adds a long-running path, so the checklist is mandatory, not "nothing to observe").
- Reuse `T41`'s run loop and HTTP client; a sync run calls the same function with a `since` value. Do not fork the pipeline.
- Reuse the ingest delete path the server already exposes rather than inventing a second delete mechanism.
- Pitfall: the watermark must be written **after** the run commits its last batch, and atomically (temp file + rename). A watermark written before completion silently skips items on a crash.
- Pitfall: a clock skew adjustment that is too small misses items; too large wastes a fetch. Make it explicit and configurable rather than hidden, and document the trade in the flag help.
- Pitfall: two processes on one state directory is the realistic failure; the lock must be an OS lock (`flock`), not a "lock file exists" check that survives a crash.
- Testing: never sleep for a real interval. Inject the ticker as a channel or a `func(time.Duration) <-chan time.Time` so tests drive it, and inject the clock for watermark arithmetic.
- Reference: `planning/intents/F06.md` decisions 9 and 10; `T44`'s export contract, rule 10 and 11.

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

- Ticker test with an injected channel: two intervals produce two runs; the second sends the watermark as `since`, the first sends none.
- Watermark test: a successful run advances it; a run that fails mid-batch does not; an interrupted run leaves the previous value intact.
- Overlap-skew test: an item whose `updated_at` sits inside the skew window is re-fetched and reported unchanged, with no extraction call.
- Tombstone test: `{"deleted":true,"external_id":"x"}` deletes `x` and is idempotent on a second pass; a tombstone carrying a `url` is a per-item error.
- 404 test: a fetch 404 leaves the stored document in place and reports a failure for that item.
- Lock test: a second process on the same state path refuses to start and names the lock file.
- Signal test: `SIGTERM` during a run exits without advancing the watermark.
- Flag test: `serve` without `--export`, `serve` with `--manifest`, and `--every 0s` each produce a usage error naming the flag.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] `tributary-import serve --export <url> --every 24h` runs once immediately, then repeats, and each run after the first sends the previous run's watermark.
- [ ] A failed or interrupted run never advances the watermark.
- [ ] A tombstone deletes exactly the document it names and is idempotent.
- [ ] A 404 during fetch does not delete anything.
- [ ] Two processes on one state path cannot both run.
- [ ] The server binary gained no fetching code.
- [ ] The observability checklist is applied, not waived: a long-running path exists.
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F06 T43 Sn One sentence.`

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
