# T62 — Follow-up aiming controls

**Status**: Pending
**Feature**: F10
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T61
**Next**: T63
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: report → follow-up panel. The panel becomes the place a reader aims a
follow-up: the report's "Still open" questions are tickable rows, focus works can be
added from the library, and the inherited method and works are shown and changeable.
"Start a new question" opens a new conversation.

The panel is not a plan editor. Changing method or focus works here changes what the
follow-up inherits; it does not rewrite the plan that produced the report.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-11 | created | — | Pending | Panel inputs, cap, inheritance, new question | |
| 2026-12-11 | started | Pending | InProgress | Panel controls, cap, picker, new question | operator |
| 2026-12-11 | completed | InProgress | Done | Aiming controls live; verify and 413 web tests green | operator |

## Execution plan

**Date:** 2026-12-11
**Codebase snapshot:** `6aa4d75` on `T62-followup-aiming-controls`
**Feature:** F10
**Behavior change:** yes
**Irreversible:** no

Binding choices:

- **The panel reads `open_questions`, `method` and `works` from the report payload**, which
  T61 made durable, so the panel needs no request of its own.
- **Ticked gaps are appended to the one question string.** The server has no field for a
  list of gaps, and a reader who ticks two has asked one question that names both.
- **The cap is a disabled control, not a rejected one.** A fourth row cannot be ticked
  while Clarification is selected, and the panel says why; switching to Research further
  lifts it.
- **Adding a work switches the action.** A clarification reads only the report's works,
  so a picker that stayed silent under it would be a control that does nothing.
- **"Start a new question" reuses `startNew`**, so the report's thread stays in the
  sidebar and the reader can return to it.
- **A failed follow-up leaves the panel where it was**: `latestReportJobId` finds the
  newest report turn, and the failure renders above it as its own turn.

## Requirements

- [x] The report's `open_questions` render as tickable rows. A clarification accepts at most three
  and says inline why a fourth is not offered; research further accepts every row.
- [x] Ticks **append** to the typed text as an explicit list, and ticks alone are a valid follow-up.
  The follow-up request still carries one question string.
- [x] A focus-work picker using `GET /v1/research/sources`. Adding a work switches the selected
  action to Research further, because a clarification may read only the report's works.
- [x] The inherited method and focus works are displayed. The method is a picker; a change sends it
  explicitly and the server uses it instead of the parent's stored value.
- [x] Changing method or works on the panel never rewrites the plan that produced the report: the
  panel sends them with the follow-up request and writes nothing.
- [x] The panel says the answer lands as a continuation turn in this thread with no plan checkpoint.
- [x] "Start a new question" opens a new conversation; the report's thread stays in the sidebar.
- [x] After a failed follow-up the panel remains on the newest report turn, with the failure shown
  above it rather than hiding the panel.
- [x] Component tests: rows tickable and capped; a toggled action changes where a plain Enter sends;
  adding a focus work switches the action; a failed follow-up keeps the panel.

## Verification

- `make verify` green, plus the live browser spec.
- A test asserts a clarification refuses a fourth tick and research further accepts every row.
- A test asserts adding a focus work switches the action to Research further.
- A test asserts a plain Enter sends to the selected action, not always to clarification.
- A test asserts "Start a new question" opens a new conversation and the old thread is still listed.

## Notes

- `open_questions` is already on the report payload, so the rows need no new endpoint.
- The cap matters: a follow-up answers one gap, and a clarification that answers four is a research
  question wearing a follow-up's clothes.
