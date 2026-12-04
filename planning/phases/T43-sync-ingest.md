# T43 — Sync and bulk ingest

**Status**: Done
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
| 2026-12-04 | planned | Pending | Planned | sync mode, watermark, tombstones, run lock | agent |
| 2026-12-04 | started | Planned | InProgress | gocron schedule, watermark, lock, tombstones | agent |
| 2026-12-04 | completed | InProgress | Done | verify green; cron and interval sync; 4 commits | agent |

## Requirements

- [x] `--export` with exactly one of `--cron` or `--every` repeats the export walk. `--every` is a Go duration (`24h`, `6h30m`). `--cron` is five fields, or six with a leading seconds field. The two flags are mutually exclusive, and either one without `--export` is a usage error, because a manifest has no `since` semantics (F06 D9, revised during execution: no `serve` subcommand).
- [x] Modes share one pipeline: `--manifest` once, `--export` once (bulk), and `--export` plus a schedule (sync). `--once` defaults to true, so a sync process runs immediately and then waits for the next wall-clock fire (F06 D9).
- [x] The **watermark** is the start time of the last clean run, persisted beside the resume state, outside the repository. A sync run sends it as `since`; a bulk run sends no `since` (F06 D9).
- [x] The watermark advances only when `FailedItems()` is zero, after state is saved. A failed item, a fatal transport error, or a cancelled run leaves it untouched, so the next run retries the same window (F06 D9).
- [x] `since` is the watermark itself. There is no client-side skew. An item the export returns again is skipped by fingerprint when nothing changed (F06 D9, skew clause dropped during execution; see Learnings).
- [x] A sync run logs the same counts as bulk, plus `sync`, `since`, and duration. Stdout is the same summary, including `deleted` (F06 D9).
- [x] **Tombstones**: an item with `deleted: true`, `provider`, and `external_id` deletes that document through `DELETE /v1/documents`, and a `404` on that route counts as success (F06 D10).
- [x] A tombstone with a `url`, `file`, or `canonical_url` is a per-item error (F06 D10).
- [x] A fetch that returns 404 is a **per-item failure** and issues no delete. Only an explicit tombstone deletes (F06 D10).
- [x] A second process against the same state directory refuses to start while the lock is held, and the error names the lock path and the holding pid (F06 D9).
- [x] **The state path is one directory, and it is where the whole idempotency story lives.**
  - **`<state-dir>/state.json`** — map from `provider\x00external_id` to the extraction fingerprint (locator, extractor version, kind). A matching fingerprint skips extract, chunk, embed, and send.
  - **`<state-dir>/state.lock`** — `flock` on the open file, released by the kernel if the process dies.
  - **`<state-dir>/watermark.json`** — start of the last clean run, used as `since`.
  The default is the user cache directory, never the repository. A state path inside the module root is refused with an error naming the path.
- [x] The lock is acquired **before** the state file is read.
- [x] SIGINT and SIGTERM cancel the process context. A run that stops before it finishes does not advance the watermark, and a failed last run exits non-zero (F06 D9).
- [x] Sync never runs in the server process. `cmd/tributary` gained no fetcher (F06 D1, D9).
- [x] The long-running path logs start, completion with counts, and failure with `outcome` and `error_class`, and never a title, a URL, or a body (F06 D8).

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

### Documentation of the state directory
The operator-facing doc (`docs/src/content/docs/reference/cli.md` or a new
`concepts/corpus-import.md`) states, in plain language:
what the state directory is, the three files in it, that a second run over an
unchanged corpus does no work, and that a lock prevents two runs at once. Write
it for someone who has never seen the code and needs to reason about retrying a
half-finished import.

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

- [x] `tributary-import --export <url> --every 24h` (or `--cron`) runs once immediately, then repeats, and each later run sends the previous clean run's watermark as `since`.
- [x] A failed or interrupted run never advances the watermark.
- [x] A tombstone deletes exactly the document it names and is idempotent when the document is already gone.
- [x] A 404 during fetch does not delete anything.
- [x] Two processes on one state path cannot both run.
- [x] The server binary gained no fetching code.
- [x] The observability checklist is applied: the sync path logs start, completion, and failure.
- [x] Tests added or updated for new behavior
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `F06 T43 Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

- Toolchain present: `Makefile` `verify`, `lefthook.yml`, `.golangci.yml`.
- `make verify` green before `524f8f1` and again before this close-out (golangci-lint 0 issues, `go test`, web tests 221, web build, `go build`).
- Definition of done: acceptance matches the built flags, not the stub's `serve` ticker. Behavior is covered by `sync_test`, `lock_test`, `run_test` (tombstone, fetch 404, watermark held back), and flag tests. No secrets. README and `docs/.../reference/cli.md` already describe the three modes, the state directory, and restart behavior; re-read against `cmd/tributary-import` and they match.
- Security: the export and the delete route send the push token as a bearer and treat `401`/`403` as fatal. A tombstone is rejected when it carries a locator. State inside the module root is refused. No new dependency in the close-out slice; gocron was pinned in S2.
- Observability: `importRun` logs `sync` start, one `import` line per run (`outcome=completed` with counts, `since`, duration, or `outcome=failed` with `error_class`), and `sync` stop. Counts include `deleted`. No title, URL, or body.

## Files Modified

`internal/corpus/sync.go`, `lock.go`, `run.go`, `export.go`, `load.go`, their tests, `cmd/tributary-import/main.go`, `run.go`, `docs/src/content/docs/reference/cli.md`, `README.md`, `.cursor/rules/corpus-import.mdc`.

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S0 | `F06 T43 S0 Plan the sync and bulk ingest task.` | `e3f8848` |
| S1 | `F06 T43 S1 Sync on an interval with a watermark and a run lock.` | `76aa446` |
| S2 | `F06 T43 S2 Schedule sync with gocron and document every ingest mode.` | `a28d07c` |
| S3 | `F06 T43 S3 Prove a tombstone deletes and a missing fetch does not.` | `524f8f1` |
| S4 | `F06 T43 S4 Record close-out for sync and bulk ingest.` | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

```bash
make verify
go test ./internal/corpus/ -run 'TestRunDeletesTombstone|TestRunDoesNotDeleteOnFetch404|TestSyncFiresOnCron|TestLockPreventsSecondRun' -count=1
```

Against a running instance, with `TRIBUTARY_AUTH__PUSH_TOKEN` set:

```bash
go build -o /tmp/tributary-import ./cmd/tributary-import
/tmp/tributary-import --export https://host/export/items --every 24h --state /tmp/tributary-import-state/state.json
```

Success: the process logs `sync` `outcome=started`, runs once immediately, and a second process on the same `--state` exits 1 naming `state.lock` and a pid. `watermark.json` appears only after a run whose summary shows `failed 0`.

## Learnings

- **A wall-clock schedule is not an interval from process start.** gocron's cron fires on the next clock boundary. A crash does not replay a missed fire; `--once` plus the watermark covers the gap. That replaced the stub's ticker, and `corpus-import.mdc` now says so.
- **The fingerprint does not include the extracted byte length.** An earlier spoke sentence said it did. The hash is locator, extractor version, and kind. Byte length would change the skip decision without a parser change, which is the wrong trigger.
- **Client-side clock skew was not built.** The stub asked for a backward overlap. The importer sends the watermark unchanged. A clock difference between the two systems is an export-contract question, left for the workshop, because the fingerprint already makes a repeated item free.
- **`429` is fatal for the current walk, not retried in-process.** The next scheduled run retries the window because the watermark did not move. In-request backoff remains an open export-contract choice.

**Pre-seeded by the operator as a required learning.** The state directory, the
lock and idempotency are one story and must be written up in the app docs and in
`planning/learnings/F06.md` at feature close:

- **Idempotency is a fingerprint, not a flag.** A run is safe to repeat because
  each item's identity is `(provider, external_id)` and its fingerprint covers the
  locator, the extractor name *and version*, and the kind. Re-running an unchanged
  corpus re-extracts nothing, embeds nothing and sends nothing. This is the
  property that makes the import cheap to retry after a failure.
- **The fingerprint includes the extractor version on purpose.** A parser upgrade
  changes output, so it must invalidate the fingerprint; otherwise a re-run keeps
  silently serving the old extraction. Bump `extractorVersion` in the same commit
  as any adapter change that changes output.
- **The lock is an OS lock, not a marker file.** `flock` on an open descriptor is
  released by the kernel when the process dies, so a crash cannot wedge the
  importer. A "lock file exists" check can, and that is the classic bug.
- **Acquire before read.** The lock is taken before `state.json` is read, so two
  processes cannot both load a stale state and both decide to redo the corpus.
- **The state directory is corpus-derived, so it lives outside the repository by
  construction.** The default is the user cache directory and a path inside the
  module root is refused with an error naming it. Nothing needs a `.gitignore`
  entry, which is the point: a rule someone can forget is not a guarantee.
- **Atomic write, always.** `state.json` is written to a temp file in the same
  directory and renamed. A half-written state file after a crash would claim work
  that never landed, which is worse than no state at all.

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*
