# T33 — Vue app proof

**Status**: Pending
**Feature**: F04
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T32
**Next**: T34
**Layer**: L8
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the whole app. Document the Vue app, point the rules at it, and prove the feature on the local stack: a streamed answer, then a citation that opens a book or article at the passage, a podcast at the second, and a YouTube video at the second. Record the deferred mini-player and the synced transcript in `FUTURE.md`.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-02 | created | — | Pending | stub seeded for the Vue web app | |

## Requirements

- [ ] Docs: a web UI page that describes chat, the source pane, the reader, playback and search, and how the web app and the API run as separate Compose services. `display.full_text` stays the policy key. `docs/` stays Astro (F04 Constraint, D1).
- [ ] Confirm the T26 spoke edit: `web/**` routes to `vue.mdc` and `docs/**` routes to `astro.mdc`. Fix it if `web/` still routes to an embed rule (F04 D1).
- [ ] `FUTURE.md` records the persistent mini-player and the synced read-along transcript (F04 Deferred).
- [ ] Manual proof on the local stack covers one streamed answer and one citation of each kind the samples support: book or article, audio, YouTube (F04 Success).
- [ ] README stays a short on-ramp. It may name the `make dev-up` command. It does not gain a dependency catalog.

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `docs/src/content/docs/` (including getting-started and self-hosting, which must not say the API process serves the UI), `FUTURE.md`. `planning/learnings/F04.md` is written by `/build-entire-feature` at the end, not by this task's early slices.
- This task is the proof. It does not add a new product surface.
- Pitfall: a doc that still says open the UI on the API port, or turn on `serve_web_ui`, describes the F03 embed. The UI is the Compose web service.
- Reference: `planning/intents/F04.md` Success, Constraint, Deferred.

## Execution plan (filled by /task-1-plan)

**Date:**
**Codebase snapshot:**
**Feature:** F04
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
1. `F04 T33 S1 One imperative sentence.`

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

- A docs link check or the existing docs build covers the new page.
- Grep: `astro.mdc` globs do not include `web/**`. `vue.mdc` does.
- The manual script in the close-out runs against the local stack without a paid key, apart from an optional YouTube step labelled optional.
- Commands: `make verify` (lint + tests, and the web build once `web/` exists)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] A reader of the docs can start the app and find the chat, reader, player and search.
- [ ] `web/**` routes to `vue.mdc` and `docs/**` routes to `astro.mdc`.
- [ ] The manual proof shows a streamed answer, a reader opened at a passage, and audio or video started at a cited second.
- [ ] `FUTURE.md` lists the mini-player and the synced transcript, and neither is in the app.
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F04 T33 Sn One sentence.`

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
