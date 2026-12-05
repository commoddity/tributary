# T48 — Plan checkpoint UI

**Status**: Pending
**Feature**: F07
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T47
**Next**: T49
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: question → plan review → cited report → export. This task proves the human
checkpoint: in the browser a user asks a research question, sees the proposed plan,
edits it (sub-questions, skeleton, method) and approves or cancels. It follows T47
because it needs a stored plan, and precedes T49 because approval is the only way
a job enters `harvesting`. It also delivers the research page shell and per-user
jobs list that T49–T51 extend with progress, report view and export buttons.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] API (permission `research:run`, owner-only, OpenAPI): `GET /v1/research` jobs list; `GET /v1/research/methods` summaries; update plan (only in `awaiting_review`; stale-write protection via version, mechanism chosen during /task-1-plan); approve (`awaiting_review → harvesting`); cancel (any active state → `cancelled`). Exact routes chosen during /task-1-plan (F08 D5, D10).
- [ ] Edited plans pass the same validator as T47 (3–7 sub-questions, method exists, filters valid); errors returned per field (F08 D4, D5).
- [ ] Approve and cancel write `research_events` rows with the user subject as actor (F08 D1).
- [ ] Research page in `web/`: ask form → planning wait state → plan review editor (F08 D10).
- [ ] Plan editor: edit, add, remove, reorder sub-questions (reorder operable by keyboard, not drag-only); edit skeleton (concepts, actors, places, periods, relations); change method with its description shown; approve; cancel (F08 D5).
- [ ] Jobs list per user with question, state and updated time; opens a job (F08 D10).
- [ ] Empty, loading and error states visible; validation errors shown next to fields; controls labelled (`astro.mdc`).
- [ ] Wait state uses polling of `GET /v1/research/{id}` until T49 adds SSE progress, or SSE is pulled forward here — chosen during /task-1-plan (F08 D10).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `internal/api/` (research handlers), `internal/research/` (approve/cancel/edit commands using T46 transitions), `openapi/tributary.yaml`, `web/src/` (research page, plan editor, jobs list in the Vue app). The web app is the separate F04 image. There is no `internal/webui` embed.
- Spokes: `astro.mdc`, `security.mdc` (owner checks, input limits on edited plans), `harness.mdc`, `accounts.mdc`.
- Pitfall: approve must re-check state inside the transaction (double-click or concurrent cancel must not produce two transitions).
- Pitfall: another user's job returns 404, not 403, to avoid leaking existence.
- Consider splitting during /task-1-plan: checkpoint API, then web page + editor.
- Reference: `planning/intents/F08.md` (D5, D10), `planning/intents/F03.md` (D9 web app).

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

- Handler tests: edit in `awaiting_review` succeeds; edit in any other state refused; stale version refused; invalid edit (8 sub-questions, unknown method) returns field errors; approve moves to `harvesting` once (second approve refused); cancel from each active state; 401/403/404 paths.
- Transition tests reuse T46 table: approve and cancel produce exactly one event each with user actor.
- Integration: concurrent approve + cancel on one job → exactly one wins.
- Web: build and lint pass in `make verify`; component tests for the editor (add/remove/reorder, validation display) if a web test runner exists — runner chosen during /task-1-plan.
- Manual: open the research page on the local stack, submit a sample question (fake or cheap model), edit and approve.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it); `make test-integration`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] A user submits a question in the browser and sees the proposed plan.
- [ ] The user can edit, add, remove and reorder sub-questions, adjust skeleton and method, and the edited plan persists.
- [ ] Approve moves the job to `harvesting`; cancel moves it to `cancelled`; both are recorded as events.
- [ ] The jobs list shows only the user's own jobs.
- [ ] Docs: research API reference (list, methods, edit, approve, cancel) and OpenAPI updated; research mode concept page gains the checkpoint step.
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F07 T48 Sn One sentence.`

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

- Method summaries for the picker come from `skills.Catalog.List`. Names are `build-a-timeline`, `compare-sources`, and `literature-review`, plus whatever `research.method_dirs` adds.
- `POST /v1/research` creates a job and drafts the plan. `GET /v1/research/{id}` returns `{id, state, method, plan, error}` to the owner only. There is no approve or edit route yet.
