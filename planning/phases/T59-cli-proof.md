# T59 — Operator CLI proof

**Status**: Pending
**Feature**: F09
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T58
**Next**: T60
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Prove F09 end to end: two binaries, the Cobra tree, the exit codes, the import summary, and a stderr stream of JSON `slog` lines. It is last because it needs the command tree (T57) and the import run log (T58). It fixes only gaps found while walking the F09 Success bullets. It does not add a command, a flag, or an import mode.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-04 | created | — | Pending | stub seeded from the confirmed intent | |
| 2026-12-10 | revised | Pending | Pending | proof covers both binaries and `backend/cli` coverage | operator |

## Requirements

- [ ] F09 Success: `backend/cmd` lists `tributary` and `tributary-cli` only. `tributary serve` and `tributary version` still parse. A server command that moved exits 2
- [ ] `import manifest`, `export`, and `sync` run against a fake ingest server. Help exits 0. A bad flag exits 2. A failed item exits 1. A clean run exits 0
- [ ] Stdout of that run is the human summary. Stderr is JSON, one object per line, at the configured level, component `corpus-import`
- [ ] A forced item failure logs position, external id, stage, and outcome, and the line has no title, locator, body, or token. A batch line has counts. With `log.level` at debug, an unchanged item is logged; at info it is not
- [ ] Every other `tributary-cli` command has a test that reaches its `RunE` through `Execute` with an injected runner or a fixture, and a test for its usage exit. `go test -cover ./cli` is recorded. Any command, flag check, or exit path the coverage report leaves untested gets a test in this task
- [ ] README, the CLI reference, the evaluation page, and `planning/FUTURE.md` match the commands that were just run
- [ ] Gaps are fixed with the smallest change in the owning package, each with a failing test first. No new command, no extraction change, no server fetch

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: whatever gap the walk finds, plus a doc sentence that drifted. The import proof uses the fake server and fake extractor already used by `backend/corpus` tests. The coverage walk is `go test -cover ./cli` from `backend/`.
- Spokes: `go.mdc`, `corpus-import.mdc`, `docs.mdc`.
- Pitfall: a proof that shells out to a real export URL, or that calls a model, is out of scope. Stay on the fake server and the injected runner.
- Pitfall: do not add a CI percentage gate. The gap is an untested command, flag check, or exit path, and the fix is a test.
- Reference: `planning/intents/F09.md` Success and D1–D14.

## Execution plan (filled by /task-1-plan)

**Date:**
**Codebase snapshot:**
**Feature:** F09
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
1. `F09 T59 S1 One imperative sentence.`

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

- One test process runs `manifest`, `export`, and `sync` against the fake server and checks exit codes, stdout summary keys, and that stderr parses as JSON.
- A failure fixture asserts the forbidden fields are absent.
- A table walks every `tributary-cli` command for help and for one usage error.
- `go test -cover ./cli` output is pasted into Verification. An uncovered command, flag check, or exit path gets a test before the task closes.
- Commands: `make verify`
- Behavior changes: only if a gap fix changes behavior; that fix gets a failing test first

## Acceptance Criteria

- [ ] The F09 Success bullets are demonstrated on the fake server and the injected runners
- [ ] Docs named in Success match the binaries that were run
- [ ] `backend/cli` has no untested command, flag check, or exit path
- [ ] No new command and no extraction or server-fetch change
- [ ] Tests added or updated for any gap fix
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F09 T59 Sn One sentence.`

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
