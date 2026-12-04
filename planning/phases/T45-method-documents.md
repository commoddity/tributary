# T45 — Method documents

**Status**: Pending
**Feature**: F07
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T44
**Next**: T46
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

Path: question → plan review → cited report → export. This task proves the first
precondition of the path: the method documents ("skills") the planner chooses from
exist, parse and validate. It delivers the `internal/skills` loader, the shipped
neutral example methods and the config key for operator method directories. It
comes first because it is pure core with no database, model or UI dependency, and
T47 (planner), T48 (method picker), T49 (harvest) and T50 (writer) all read
method documents.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] Method document format: Markdown file with YAML front matter `name`, `description`, `when_to_use` (all required, non-empty); body = the investigation procedure in prose (F08 D3).
- [ ] Loader in `internal/skills`: parse front matter + body; reject a file with missing/empty fields, duplicate `name`, or over a size cap, with an error naming the file; results sorted by `name` (never map order) (F08 D3).
- [ ] Two sources: shipped examples embedded with `go:embed`, plus zero or more operator directories from config (e.g. `research.method_dirs`); operator methods live outside tracked files. Override rule when an operator `name` collides with a shipped one: chosen during /task-1-plan (F08 D3).
- [ ] Ship at least three neutral, generic examples: *build a timeline*, *compare sources*, *literature review*. No corpus, website, publisher or person names; private-term scan passes (F08 D3).
- [ ] API for consumers: list summaries (`name`, `description`, `when_to_use`) for the planner prompt and method picker; get full body by `name` for harvest/writer prompts; unknown name → typed error (F08 D3, D4).
- [ ] Directory reads are bounded: only `*.md` files directly in each configured directory; behaviour for missing directory (startup error vs warning) chosen during /task-1-plan (F08 D3).
- [ ] Optional `glossary` front-matter block: a mapping of term → sense. Absent is valid. A non-mapping, an empty term or an empty sense is a validation error naming the file (F08 D11).
- [ ] Method bodies are retrievable by `name` for injection into the harvest, writer and reviewer prompts, not only the planner (F08 D11).
- [ ] Startup log: count of methods loaded per source at info level; never method bodies (F08 D3).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `internal/skills/` (loader, types, tests), embedded examples directory (path chosen during /task-1-plan, e.g. `internal/skills/examples/*.md`), `internal/config` (method dirs key), `docs/` method documents guide.
- Spokes: `harness.mdc` (neutral examples only, operator methods outside tracked files), `go.mdc`, `private-material.mdc` (neutral wording), `docs.mdc`.
- Front matter parsing: prefer a YAML library already in `go.mod` (from T02 config); new dependency only with a reason.
- Pitfall: example methods must stay generic; do not copy wording from `.private/` or any operator method.
- Reference: `planning/intents/F08.md` (D3, D4).

## Execution plan (filled by /task-1-plan)

**Date:**
**Codebase snapshot:**
**Feature:** F08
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

- Table-driven loader tests with `t.TempDir()` fixtures: valid file; each required field missing/empty; malformed front matter; duplicate `name` across sources; oversize file; non-`.md` and subdirectory files ignored; name collision follows the chosen override rule.
- Ordering test: output sorted by `name` regardless of file system order.
- Embedded examples test: every shipped example loads and validates; list contains the three named examples.
- `Get` unknown name returns the typed error.
- Private-term scan over the examples: `scripts/check-private-terms.sh`.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] Shipped examples load from the binary with no configuration.
- [ ] An operator directory configured in config adds methods without code changes; invalid files fail with a message naming the file.
- [ ] Planner-facing summaries and full bodies are retrievable by `name`.
- [ ] Docs: method documents guide (format, front matter fields, where operators put private methods, config key) added; configuration reference updated.
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F07 T45 Sn One sentence.`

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
