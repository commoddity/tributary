# T29 — Source pane and reader

**Status**: Pending
**Feature**: F04
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T28
**Next**: T30
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: open a passage. Clicking a book or article chip opens the source pane on the reader at the cited span. `/read/:id` stays a full page for a pasted link. The pane explains when the display policy trimmed the text. Media playback is the next task.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-02 | created | — | Pending | stub seeded for the Vue web app | |

## Requirements

- [ ] Three columns: conversations, chat, source pane. On a narrow window the pane is an overlay. `/read/:id` is a full-page route that reads the same query as today's reader (F04 D5, D7).
- [ ] The client builds `/read/{document_id}` from `document_id`, `chunk_id` and `locator` for every kind. `deep_link` is only the Open original link. No new server field (F04 D7).
- [ ] The reader loads `GET /v1/documents/{id}` and `GET /v1/documents/{id}/content`, scrolls the cited span into view and highlights it (F04 D8).
- [ ] When the content response is trimmed, the pane says so and still offers the original link (F04 D8, D9).
- [ ] `tributary.dev.yaml` sets `display.full_text: all`. The shipped default stays `quotes_only` (F04 D9).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: source-pane store, `ReaderPanel`, `/read/:id` view, `tributary.dev.yaml`.
- Reuse the ported `highlight` and `reader-url` helpers. Do not re-derive offsets with a second algorithm.
- Pitfall: `quotes_only` returns a short quote even for books. The pane must say the passage was shortened rather than look like the book ends there.
- Reference: `planning/intents/F04.md` D5, D7, D8, D9. Content and policy behavior are F02 and F03 and stay as they are.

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
1. `F04 T29 S1 One imperative sentence.`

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

- Component test: given a citation with `document_id`, `chunk_id` and `char_start`, the pane requests that document and renders the highlight marker on the cited span.
- A trimmed content fixture shows the explanation and the original link.
- `tributary.dev.yaml` parses with `display.full_text: all` (Go config test if one covers that file; otherwise a focused assertion).
- Commands: `make verify` (lint + tests, and the web build once `web/` exists)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] Clicking a book or article chip opens the reader at the cited passage with the span highlighted.
- [ ] Pasting a `/read/:id` URL opens the same reader full page.
- [ ] Under `quotes_only`, the pane says the text was trimmed and links to the original.
- [ ] Local dev config asks for full text. The shipped default is unchanged.
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F04 T29 Sn One sentence.`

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

Checked on 2026-12-03 after T27. The chat screen is two columns in `ChatView` at `/` (conversations and transcript). There is no source pane. `/read/:id` still renders `Shell.vue`.
