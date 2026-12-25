# T84 — Fixed right panel width

**Status**: Pending
**Feature**: F07
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T83
**Next**: T85
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the right reader panel no longer resizes by dragging; it opens and closes at a
computed fixed width that keeps the top right capsule clear of the research question
panel at the top of the chat.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-24 | created | — | Pending | stub from the confirmed F07 intent | |

## Requirements

- [ ] Remove the right-panel `PanelResizer`, drag handlers and persisted
      `tributary.panel.right_width` storage; the right panel opens and closes at one
      fixed width.
- [ ] Compute that width from the viewport, the left panel width and the chat column
      (`max-w-3xl`/`PinnedQuestion`) with a clamp so the top right capsule stops before
      overlapping the research question panel; keep the left sidebar resizable as
      today.
- [ ] The reader panel and its source slot use the computed width consistently in
      open/collapsed state and on resize; the top capsule offset follows the same value.
- [ ] Tests cover the width computation and capsule clearance across viewport widths
      and the removal of right-panel resize state; `make verify-all` green.

## Verification

- `make verify-all` green; layout/component tests cover the fixed width and capsule
  clearance.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `vue.mdc` and `security.mdc`; touches `usePanelLayout.ts`, `ChatView.vue` and
  `PanelResizer` usage only.
- `max-w-3xl` is 48rem; current bounds live in `PANEL_BOUNDS` in
  `frontend/src/composables/usePanelLayout.ts`.
