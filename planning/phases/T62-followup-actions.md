# T62 — Two follow-up actions

**Status**: Pending
**Feature**: F10
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T61
**Next**: T63
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: report → clarification → cited answer, and report → research further → new
report. After a report the reader has two explicit actions above the composer. The
typed question goes to whichever is selected, and the choice is visible before
typing, because a clarification is a single model call and research further is
minutes and a job budget.

Clarification reuses `internal/chat` against the report's stored evidence. That
engine exists and has been unused by the UI since F07 removed the Chat mode; this is
what it was kept for.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-06 | created | — | Pending | stub from the F10 intent | |

## Requirements

- [ ] Two controls above the composer after a report: Clarification and Research further.
      The selection is visible before typing, and a plain Enter sends to the selected one.
- [ ] Clarification builds passages from the report's stored citations, runs the existing
      repair-verify-cite path, and streams the answer into the thread as a `chat` turn.
- [ ] A clarification searches only the documents the report cites when it needs more
      context. It never searches the wider corpus; a request for that is research further.
- [ ] A clarification that the report's works cannot answer says so, rather than answering
      from the model's own knowledge.
- [ ] A clarification creates no research job, no plan and no checkpoint.
- [ ] Research further creates a new job in the same thread with no checkpoint, inheriting
      the previous turn's method and sources.
- [ ] The new report lands as a new turn, and its citation numbering continues the
      conversation's as every report does.
- [ ] Decide which message kind a clarification uses. `messages_kind_check` allows `chat`,
      `research_plan`, `research_progress` and `research_report`; the choice is recorded, not
      assumed.

## Verification

- `make verify` green, plus the live browser spec.
- A test asserts a clarification creates no research job and that research further does.
- A test asserts a clarification's citations resolve to stored quotes, the same check a
  report's footnotes get.

## Notes

- `internal/chat` and `POST /v1/chat` were deliberately not deleted in F07 for this task.
  Reusing them is the point: a second answering path would have its own prompt and its own
  trust story.
