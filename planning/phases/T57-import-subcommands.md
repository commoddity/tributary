# T57 — Import subcommands

**Status**: Pending
**Feature**: F09
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T56
**Next**: T58
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no

## Description

Replace the flat `flag` parser in `backend/cmd/tributary-import` with a Cobra root and three subcommands: `manifest <path>`, `export <url>`, and `sync <url>`. Shared flags live on the root. Exit codes, the human stdout summary, and the import pipeline stay as they are. The README, the CLI reference, and the two `planning/FUTURE.md` sentences that name the old flags change in this task, because this task is what makes them false. It comes first in F09 because the log task (T58) writes against this command tree. The importer it wraps is T41 and T43, so with human approval it may start after T43 rather than after T56.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-04 | created | — | Pending | stub seeded from the confirmed intent | |

## Requirements

- [ ] `tributary-import manifest <path>`, `export <url>`, and `sync <url>` are Cobra commands. The path and the export URL are the one positional argument (`ExactArgs(1)`). Persistent flags: `--config`, `--url`, `--cache`, `--state`, `--kind`, `--max-items` (F09 D1, D2, D3)
- [ ] `export` flags: `--since`, `--until`, `--external-id`, `--full`, with `--external-id` mutually exclusive with the other three. `sync` flags: `--cron` and `--every` (one required, mutually exclusive), `--tz`, `--once` (default true), `--full`, `--full-every`, `--since`, `--until` (F09 D3)
- [ ] Go checks that Cobra cannot express keep their current sentences: required supported `--kind`, RFC 3339 window with `--until` after `--since`, positive `--full-every`, `corpus.Schedule.Validate`, missing push token exit 2, unreadable config exit 1 (F09 D4)
- [ ] No arguments, `help`, `-h`, and `--help` print help to stdout and exit 0. An unknown command or a bad flag exits 2, as one `tributary-import:` line, without a second copy of the help (F09 D5)
- [ ] A successful parse does not open the network: tests inject the runner. Stdout summary and the existing run log lines are unchanged in this task (F09 D6)
- [ ] README examples, `docs/src/content/docs/reference/cli.md`, the `planning/FUTURE.md` sentences that name `tributary-import --export` / `--cron`, and the pipeline bullet in `.cursor/rules/corpus-import.mdc` name the three subcommands (F09 Success)

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `backend/cmd/tributary-import/` (root, `manifest`, `export`, `sync`), `go.mod` / `go.sum` (promote `github.com/spf13/cobra` v1.10.2 to a direct require), `README.md`, `docs/src/content/docs/reference/cli.md`, `planning/FUTURE.md`, the pipeline bullet in `.cursor/rules/corpus-import.mdc`.
- Spokes: `go.mdc`, `corpus-import.mdc`, `docs.mdc`. Cobra docs opened while the intent was written: https://cobra.dev/docs/ and https://pkg.go.dev/github.com/spf13/cobra@v1.10.2 . A dependency spoke is a separate yes; do not add one in this task unless that yes is given.
- Pitfall: `MarkPersistentFlagRequired` on `--kind` makes a bare `tributary-import` fail instead of printing help. Validate `--kind` in Go.
- Pitfall: `--once` defaults to true. Disabling it is `--once=false`.
- Reference: `planning/intents/F09.md` (D1–D5).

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
1. `F09 T57 S1 One imperative sentence.`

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

- Table tests for each subcommand: missing kind, bad kind, bad window, missing token, unreadable config, sync with both `--cron` and `--every`, sync with neither, export `--external-id` with `--since`.
- Help tests: no arguments, `--help`, and `manifest --help` exit 0 and name the subcommand.
- A success-path test injects the runner and asserts the resolved options, with no fetch.
- Commands: `make verify`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] `manifest`, `export`, and `sync` match F09 D2 and D3, including the mutual-exclusion groups
- [ ] Exit codes match F09 Success: 0 help and a clean run, 1 failed item or bad config file, 2 usage or a missing token
- [ ] README, CLI reference, `planning/FUTURE.md`, and the corpus-import pipeline bullet describe the subcommands
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F09 T57 Sn One sentence.`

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
