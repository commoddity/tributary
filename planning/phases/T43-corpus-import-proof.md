# T43 — Corpus import proof

**Status**: Pending
**Feature**: F06
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T42
**Next**: T44
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Holistic proof of F06. One synthetic manifest proves the whole path without any
real corpus text: manifest to intermediate to contract JSON to `chunk.Split` to
`contract.Validate` to a fake server, and a citation from the resulting document
linkable back to its canonical URL. The task closes with a manual operator
checklist for a real import.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-03 | created | — | Pending | stub seeded with the F06 insertion | |

## Requirements

- [ ] One synthetic fixture set (fake manifest, fake extractor, fake server) proves manifest loading, extraction, cache, contract JSON, chunking and validation in a single test (F06 Success).
- [ ] The same fixture proves the resume and unchanged paths: a second run makes no extraction call and no contract change (F06 Success).
- [ ] The fixture proves a citation from the imported document carries a source link equal to the item's canonical URL (F06 D4).
- [ ] A manual checklist covers a real import: items created, a re-run reports unchanged, a kill and restart resumes, the private-term scan is clean, and `git status` is clean afterwards (F06 Constraint, D8).
- [ ] Any gap found between the stub assumptions and the built code is recorded in the F06 task stubs' Reality notes rather than only in this task.

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: a proof test under `internal/corpus/` or `internal/evals/`, plus a checklist section in this stub filled by `/task-1-plan`.
- Spokes: `go.mdc`, `ingest.mdc`, `corpus-import.mdc`, `evals.mdc` (if the proof lands beside the eval fixtures), `private-material.mdc`.
- Pitfall: the proof must use synthetic text only; never add a real corpus excerpt to make it pass.
- Reference: `planning/intents/F06.md` Success, decisions 4, 7 and 8.

## Execution plan (filled by /task-1-plan)

**Date:**
**Codebase snapshot:**
**Feature:** F06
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

- End-to-end synthetic proof test as described above.
- Resume and unchanged assertions inside the same test.
- Source-link assertion on a citation built from the imported document.
- Manual checklist executed once by the operator.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)

## Acceptance Criteria

- [ ] The synthetic proof covers manifest, extraction, cache, contract, chunking, validation and a source link in one run.
- [ ] A second run extracts nothing and changes nothing.
- [ ] The manual checklist is recorded with its outcome.
- [ ] No real corpus text, name, URL or filename enters tracked files.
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
