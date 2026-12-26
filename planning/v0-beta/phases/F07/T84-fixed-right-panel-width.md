# T84 — Fixed right panel width

**Status**: Planned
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
| 2026-12-26 | planned | Pending | Planned | execution plan with the pure width function and the removed resizer | |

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

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-26
**Codebase snapshot:** `7483da55` (T83 close-out)
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F07
**Task:** T84
**Behavior change:** yes
**Irreversible:** no

### Context for executor

`usePanelLayout.ts` remembers a drag-resized width for each panel
(`tributary.panel.right_width`) and clamps it to `PANEL_BOUNDS.right = {280, 720, 384}`.
`ChatChrome.vue` renders a `PanelResizer` for the right panel and sizes `source-slot`
and `source-panel` from `rightWidth`; the right capsule's `right` offset is
`0.5rem + min(rightWidth, 100vw)`. The intent (decision 10) removes the drag and the
stored width, and computes one width from the viewport, the left panel and the
`max-w-3xl` chat column so the capsule clears the pinned question.

Invariants:
- The left sidebar stays resizable and keeps its stored width and collapse state.
- `vue.mdc`: no `tailwind.config.js`; `make web-lint`, `yarn typecheck` and `yarn build`
  are the gates.
- `useChatPanelLayout.test.ts` and `usePanelLayout.test.ts` pin the current storage
  behaviour; the right-width assertions must change with the removal.

Binding choices:
1. `usePanelLayout` keeps `rightWidth` as a **computed** value, not a ref: it derives
   from `window.innerWidth`, `leftWidth`, `leftCollapsed`, and the constants
   `CHAT_COLUMN = 48rem` (768px), `CAPSULE = 200px`, `MARGIN = 16px`, clamped to
   `PANEL_BOUNDS.right = {280, 720}`. `setWidth('right', …)` and the right storage key
   are deleted; the left path is untouched.
2. The derivation lives in an exported pure function
   `rightPanelWidth({ viewport, leftWidth, leftCollapsed })` so it can be tested without
   a DOM, and `usePanelLayout` wraps it in a `computed` that reads a reactive
   `viewportWidth` ref updated on `resize`.
3. The clamp is `clamp(280, viewport - leftEffective - CHAT_COLUMN - CAPSULE - MARGIN, 720)`,
   where `leftEffective` is 0 when the left panel is collapsed. This is the intent's
   formula and keeps the capsule clear of the centred `max-w-3xl` column.
4. `ChatChrome.vue` drops `PanelResizer` for the right side and its `resizeRight` emit;
   `source-slot`, `source-panel` and the capsule offset read the same computed width.
   The left `PanelResizer` stays.

### Reality check

- `usePanelLayout` writes `right_width` through a `watch` and reads it back through
  `readWidth`; both go.
- `ChatChrome.vue` has one `PanelResizer` for the right side (line ~497) and one for the
  left; only the right one goes.
- `ChatView.vue` passes `:right-width` and listens for `resizeRight`; both go.
- `useChatPanelLayout.test.ts` constructs a fake with `rightWidth: { value: 420 }`;
  a computed still satisfies `{ value }`, so that test can stay if the shape holds.

### Steps

1. Add failing tests in `usePanelLayout.test.ts`: `rightPanelWidth` clamps at 280 on a
   narrow viewport, at 720 on a wide one, subtracts a wider left panel, adds the space
   back when the left panel is collapsed, and never goes below the minimum; and
   `setWidth('right', …)`/`right_width` no longer exist while the left path still works.
   → verify: those assertions fail.

2. Implement `rightPanelWidth` and the computed in `usePanelLayout.ts`; delete the right
   storage key, the right `setWidth` branch and the right watch.
   → verify: `usePanelLayout.test.ts` passes.

3. Remove the right `PanelResizer` and `resizeRight` from `ChatChrome.vue` and
   `ChatView.vue`.
   → verify: `make verify` green; `yarn typecheck` clean.

### Tests to add
- `usePanelLayout.test.ts`: the clamp across viewport widths, the left-panel
  subtraction, the collapsed-left case, and the removed right resize state.

### Commit subjects
1. `V0B F07 T84 S1 Compute one fixed width for the right panel.`
2. `V0B F07 T84 S2 Drop the right panel resizer.`
3. `V0B F07 T84 S3 Record close-out for the fixed right panel width.`

### Verify commands
- `yarn --cwd frontend vitest run src/composables/usePanelLayout.test.ts`
- `yarn --cwd frontend typecheck`
- `make verify`

### Risks / pitfalls
- A `computed` cannot be assigned; any caller doing `rightWidth.value = x` must be
  found (`rg 'rightWidth.value *='`) before the ref is replaced.
- `window.matchMedia` is used by `isOverlayViewport`; the resize listener must be
  removed on unmount or a leaked listener keeps a destroyed layout alive.
- The capsule offset and the panel width must use the same number, or the capsule
  drifts off the panel edge as the viewport changes.

### Pause points
- none

### Out of scope
- Making the left sidebar non-resizable (intent: out of scope).
- Changing the `PanelResizer` component itself.

## Commits

| S | Subject | SHA |
| --- | ------- | --- |
| 1 | V0B F07 T84 S1 Compute one fixed width for the right panel. | — |
| 2 | V0B F07 T84 S2 Drop the right panel resizer. | — |
| 3 | V0B F07 T84 S3 Record close-out for the fixed right panel width. | — |
