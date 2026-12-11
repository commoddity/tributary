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

## Requirements

- [ ] The report's `open_questions` render as tickable rows. A clarification accepts at most three
  and says inline why a fourth is not offered; research further accepts every row.
- [ ] Ticks **append** to the typed text as an explicit list, and ticks alone are a valid follow-up.
  The follow-up request still carries one question string.
- [ ] A focus-work picker using `GET /v1/research/sources`, staged the same way the plan checkpoint's
  picker is. Adding a work switches the selected action to Research further and says so, because a
  clarification may read only the report's works and a control that is silently ignored is worse
  than one that changes the action.
- [ ] The inherited method and focus works are displayed. The method is a picker; a change sends it
  explicitly and the server uses it instead of the parent's stored value.
- [ ] Changing method or works on the panel never rewrites the plan that produced the report.
- [ ] The panel says the answer lands as a continuation turn in this thread with no plan checkpoint.
- [ ] "Start a new question" opens a new conversation; the report's thread stays in the sidebar.
- [ ] After a failed follow-up the panel remains on the newest report turn, with the failure shown
  above it rather than hiding the panel.
- [ ] Component tests: rows tickable and capped; a toggled action changes where a plain Enter sends;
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
