# T59 — Import CLI proof

**Status**: Pending
**Feature**: F09
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T58
**Next**: —
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Prove F09 end to end: the three subcommands, the exit codes, the human summary, and a stderr stream of JSON `slog` lines. It is last because it needs the command tree (T57) and the run log (T58). It fixes only gaps found while walking the F09 Success bullets, and it does not add a fourth command or a new import mode.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-04 | created | — | Pending | stub seeded from the confirmed intent | |

## Requirements

- [ ] F09 Success 1: `manifest`, `export`, and `sync` run against a fake ingest server. Help exits 0. A bad flag exits 2. A failed item exits 1. A clean run exits 0
- [ ] F09 Success 2: stdout is the human summary. Stderr of the run is JSON, one object per line, at the configured level, component `corpus-import`
- [ ] F09 Success 3: a forced item failure logs position, external id, stage, and outcome, and the line has no title, locator, body, or token. A batch line has counts. With `log.level` at debug, an unchanged item is logged; at info it is not
- [ ] F09 Success 4: README, CLI reference, and `planning/FUTURE.md` match the commands that were just run
- [ ] Gaps found are fixed with the smallest change in the owning package, each with a failing test first; no new subcommands and no change to extraction or the server binary

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: whatever gap the walk finds, plus the docs if a sentence drifted. The proof uses the fake server and fake extractor already used by `backend/corpus` tests.
- Spokes: `go.mdc`, `corpus-import.mdc`, `docs.mdc`.
- Pitfall: a proof that shells out to a real export URL is out of scope. Stay on the fake server.
- Reference: `planning/intents/F09.md` Success and D1–D7.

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

- One test process (or three subtests) runs `manifest`, `export`, and `sync` against the fake server and checks exit codes, stdout summary keys, and that stderr parses as JSON.
- A failure fixture asserts the forbidden fields are absent.
- Commands: `make verify`
- Behavior changes: only if a gap fix changes behavior; that fix gets a failing test first

## Acceptance Criteria

- [ ] The four F09 Success bullets are demonstrated on the fake server
- [ ] Docs named in Success 4 match the binary that was run
- [ ] No new command and no extraction or server change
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
