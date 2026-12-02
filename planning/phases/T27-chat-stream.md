# T27 — Chat stream

**Status**: Pending
**Feature**: F04
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T26
**Next**: T28
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: ask → streamed answer. Copy the AI Elements Vue chat components into the repo and drive them with our own composable on the existing SSE protocol. The user can ask, watch tokens arrive, stop a stream, copy an answer, switch conversations, and set the dev token. Citation chips and the source pane are the next tasks.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-02 | created | — | Pending | stub seeded for the Vue web app | |

## Requirements

- [ ] Copy `conversation`, `message`, `prompt-input`, `shimmer`, `loader` and `suggestion` from the AI Elements Vue registry into `web/src/components/ai-elements/`. Record the registry version. Ship the Apache-2.0 notice. Drop the `ai` package import for a local role type. Drop mermaid and KaTeX from the message markdown renderer (F04 D2, D3, D4).
- [ ] A `useChat` composable posts to `/v1/chat` and handles `meta`, `status`, `token`, `citation`, `warning`, `error` and `done`, plus abort on stop (F04 D3, D15).
- [ ] Conversation sidebar from `GET /v1/conversations`. Opening `?conversation_id=` loads history and must not wipe an answer that is already streaming (F04 D5).
- [ ] Stop and copy controls. Status uses the shimmer. The dev token lives in a header popover and auto-fills `dev` on localhost (F04 D15).
- [ ] Model prose renders as markdown and does not inject HTML (F04 Quality bar).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `web/src/components/ai-elements/` (copied), `web/src/composables/useChat.ts`, chat view, conversation sidebar, token popover. `NOTICE` or equivalent for Apache-2.0.
- Install with `yarn dlx`, never `npx`. Pin what the registry adds.
- Spokes: `vue.mdc` and `security.mdc` (no HTML injection, token not logged). T26 narrowed `astro.mdc` to `docs/**`.
- Pitfall: a conversation reload that replaces the transcript while tokens are still arriving leaves the answer invisible. Gate the reload on there being no active stream.
- Pitfall: the copied `Message` component imports `UIMessage` from `ai`. Delete that import. Do not add the AI SDK.
- Reference: `planning/intents/F04.md` D2, D3, D4, D15. SSE events are F03 D7 and stay unchanged.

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
1. `F04 T27 S1 One imperative sentence.`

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

- Vitest: the composable appends token text in order, records the conversation id from `meta`, surfaces `error` and `warning`, and abort stops the reader.
- A test that a late conversation load does not remove the node that tokens are appending to.
- Markdown fixture: a raw `<script>` in model text is not executed.
- Commands: `make verify` (lint + tests, and the web build once `web/` exists)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] Asking a question shows the user's message and the answer growing as tokens arrive.
- [ ] Stop aborts the stream. Copy puts the answer text on the clipboard.
- [ ] Reloading a conversation shows its saved messages. Starting a new question during that load does not lose the new answer.
- [ ] The dev token popover is present and, on localhost with an empty store, contains `dev`.
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F04 T27 Sn One sentence.`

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

Checked on 2026-12-02 after T26: `web/**` routes to `vue.mdc`. `astro.mdc` covers `docs/**` only. The API does not embed or serve the UI. The browser origin is `http://127.0.0.1:5173/`. Client calls stay relative `/v1` and `/mcp`.
