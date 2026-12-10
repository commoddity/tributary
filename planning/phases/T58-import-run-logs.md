# T58 — Import run logs

**Status**: Pending
**Feature**: F09
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T57
**Next**: T59
**Layer**: L1
**Behavior change**: yes
**Irreversible**: no

## Description

Make an import run's stderr JSON `slog` at `log.level` from the config file. Item failures, acknowledged batches, and unchanged skips are log lines. The plain-text failure list goes away so a log shipper sees one JSON object per line. The human summary on stdout stays. It follows T57 because the lines are emitted by `tributary-cli import`, and it is the logging half of F09 rather than part of the command parser.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-04 | created | — | Pending | stub seeded from the confirmed intent | |
| 2026-12-10 | revised | Pending | Pending | log path is `backend/cli` import, not `cmd/tributary-import` | operator |

## Requirements

- [ ] The importer logger is `logx.NewHandler` at `cfg.LogLevel` with component `corpus-import`. There is no `--log-level` flag (F09 D12)
- [ ] `corpus.RunOptions` takes an optional `*slog.Logger`. Nil discards, so existing corpus tests stay quiet (F09 D13)
- [ ] Each reported item failure is one error line: position, external id, stage, outcome `failed`, operation and error class set to the stage. The detail is the operator string the failure list already prints. The plain-text dump is not written (F09 D12, D13)
- [ ] Each acknowledged batch is one info line of counts. An unchanged fingerprint is debug: position, external id, stage, outcome `unchanged` (F09 D13)
- [ ] The existing run and sync lines stay: outcomes `completed`, `failed`, `interrupted`, `started`, `stopped`, each failure naming the operation and error class (F09 D13)
- [ ] No line includes a title, a locator, a body, or the push token (F09 Constraint)
- [ ] The CLI reference describes stderr as that JSON stream, if a sentence still says the plain-text failure list

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: the import run path in `backend/cli`, `backend/corpus/run.go`, tests beside each. The command package is `backend/cli` after T57, not `backend/cmd/tributary-import`.
- Spokes: `go.mdc` (slog JSON, component, outcome, operation, error class), `corpus-import.mdc` (never log text, title, or source URL). Observability checklist applies: this is a long-running path.
- Pitfall: some fetch errors already contain a hostname. Do not add a URL, a title, or a body field. Do not widen what the failure string contains.
- Pitfall: logging every unchanged item at info floods a re-run. Unchanged is debug.
- Pitfall: a usage error happens before a run log exists. It stays one `tributary-cli:` line (F09 D12).
- Reference: `planning/intents/F09.md` (D12, D13).

## Execution plan (filled by /task-1-plan)

**Date:**
**Codebase snapshot:**
**Feature:** F09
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
1. `F09 T58 S1 One imperative sentence.`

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

- A run with a failing extractor and a JSON handler produces one object per failure with `component`, `position`, `external_id`, `stage`, and `outcome`, and the recorded line has no title and no URL.
- A batch send logs counts at info. An unchanged item logs only when the handler level is debug.
- Nil logger: existing corpus tests still pass and write nothing.
- A CLI test injects the logger and asserts the same fields, with no network.
- Commands: `make verify`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] Stderr for an import run is JSON `slog` at `log.level`, component `corpus-import`
- [ ] Failures, batches, and unchanged skips match F09 D13, and the plain-text failure list is gone
- [ ] Stdout is still `Result.Summary()`
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F09 T58 Sn One sentence.`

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

T57 wired `corpus.RunOptions.Log`, batch and unchanged lines in `run.go`, and `logx` on `import_run.go`. T58 still owes stderr documentation on the CLI reference, tests for batch/unchanged levels, and confirmation the plain-text failure dump is gone.
