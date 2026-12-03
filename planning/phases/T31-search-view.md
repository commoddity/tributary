# T31 — Search view

**Status**: Pending
**Feature**: F04
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T30
**Next**: T32
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: search → open a hit. `/search` takes a query and the same kind and source filters, calls `POST /v1/search`, and lists hits. Choosing a hit opens it in the source pane from T29 and T30, at the hit's passage or timestamp.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-02 | created | — | Pending | stub seeded for the Vue web app | |

## Requirements

- [ ] A `/search` route with a labelled query field, kind and source filters fed by `/v1/facets`, and visible empty, loading and error states (F04 D16, Quality bar).
- [ ] Results come from `POST /v1/search` and show title, kind, source and the returned snippet (F04 D16).
- [ ] Activating a hit opens the source pane with the same reader or player rules as a chat citation, using the hit's document id, chunk id, locator and deep link (F04 D7, D16).
- [ ] The search request sends only the filters the user set (F04 D16).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `SearchView.vue`, a small mapper from a search hit to the source-pane input the reader and players already accept.
- Do not add a search endpoint. `POST /v1/search` and `GET /v1/facets` already exist.
- Pitfall: search hits and chat citations use different JSON shapes. Map them in one function so the pane does not grow a second code path.
- Reference: `planning/intents/F04.md` D16, D7.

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
1. `F04 T31 S1 One imperative sentence.`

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

- Mapper test: a search hit with a document id, chunk id and `start_ms` becomes the same pane input a chat citation would.
- View test: submitting the form calls search with the query and the selected filters, and an empty result renders the empty state.
- Commands: `make verify` (lint + tests, and the web build once `web/` exists)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] Submitting a query lists matching hits.
- [ ] Opening a hit shows that passage or seeks that timestamp in the source pane.
- [ ] An empty result and a failed request are both visible and distinct.
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F04 T31 Sn One sentence.`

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

Checked on 2026-12-03 after T29. `/search` still renders `Shell.vue`. The pane is the module-level `useSourcePane` shared with chat. A text hit should call `open` with the same `readerHref` rules. `ReaderPanel` is the passage view. Playback is not in the pane yet. No Pinia.

Checked on 2026-12-03 after T30. Playback is in that same pane. Chat opens it with `sourceHref`. Books, articles, and reports still use the reader path. `podcast_episode`, `video`, and `documentary` use `/read/{document_id}` with `start_ms`, and `readerHref` stays null for those kinds. `ReaderPanel` renders `<audio>`, `<video>`, or a youtube-nocookie iframe, plus **Play from here** when a player is shown. A different document id unmounts the player. `/search` still renders `Shell.vue`. No Pinia. `samples/` still has no timed audio or YouTube document.
