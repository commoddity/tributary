# T28 — Inline citations

**Status**: Pending
**Feature**: F04
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T27
**Next**: T29
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: cited answer. Turn each `[n]` in the answer into a chip with a hover card, leave the model's quotes in the prose, and show a citation that failed verification as a muted marker. Kind and source filters, loaded from `/v1/facets`, go out with the next question. Opening the source itself is the next task.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-02 | created | — | Pending | stub seeded for the Vue web app | |

## Requirements

- [ ] Copy `inline-citation` and `sources` from the registry, then adapt them to our citation payload. The chip label is `[n]` and the title, not a URL hostname (F04 D2, D4, D6).
- [ ] A renderer maps `[n]` outside fenced code to a chip. The quoted text stays in the prose. `[n]` with no matching citation event renders muted and is not a control (F04 D6, Quality bar).
- [ ] Hover card shows the quote, title, source and date from the `citation` event (F04 D6).
- [ ] A sources list for the answer lists the same citations (F04 D4).
- [ ] Kind and source filters load from `GET /v1/facets` and are sent on the next `POST /v1/chat` as `kinds` and `sources` (F04 D15).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: citation renderer, chip component, sources list, filters in the prompt footer, Vitest for the `[n]` parser.
- The server already emits `citation` after the draft. The client must not invent a chip for an `n` that never arrived.
- Pitfall: `[n]` inside a fenced code block is not a citation. The parser has to skip fences, matching `internal/chat/verify.go`.
- Reference: `planning/intents/F04.md` D4, D6, D15. Citation payload is F03 D7.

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
1. `F04 T28 S1 One imperative sentence.`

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

- Parser tests: `[n]` becomes a chip; `[n]` inside a fence does not; an unknown `n` is muted; quotes remain in the rendered prose.
- Filters test: selected kind and source appear on the chat request body and absent filters are omitted.
- Commands: `make verify` (lint + tests, and the web build once `web/` exists)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] A streamed answer shows a chip for each verified citation and a muted marker for any `[n]` that was not verified.
- [ ] The hover card shows that citation's quote, title and source.
- [ ] Choosing a kind or source filter changes the next chat request's filters.
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F04 T28 Sn One sentence.`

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

Checked on 2026-12-03 after T27. `/` is `ChatView`: a conversations sidebar, the transcript, and the composer. `/search` and `/read/:id` still render `Shell.vue`. `useChat` stores each `citation` event on the assistant message and does not render it. `send` does not pass `kinds` or `sources`. Assistant prose goes through `MessageResponse`, which escapes `<` and limits link protocols to `http` and `https`. User text is Vue text.
