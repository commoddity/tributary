# T81 — Full-screen reader modal

**Status**: Planned
**Feature**: F07
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T80
**Next**: T83
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the full-screen reader is a chat-width rounded bordered panel over the faded,
blurred app. It uses the shared Item Header (including the book chapter selector) and
no longer shows the redundant Read/Close row. Clicking outside the panel, pressing
Escape or using the header X closes it; the text scrolls inside the fixed-tall panel.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-24 | created | — | Pending | stub from the confirmed F07 intent | |
| 2026-12-26 | planned | Pending | Planned | execution plan for the chat-width panel and the removed row | |

## Requirements

- [ ] The full-screen `Dialog` in `frontend/src/components/ReaderPanelTabs.vue` renders
      a `max-w-3xl` rounded bordered panel, fixed tall (`calc(100dvh - 2rem)`) with
      internal scroll, centred over the existing faded blur overlay.
- [ ] The redundant Read/Close top row is removed; outside-click, Escape and the header
      X close the modal.
- [ ] The panel renders the shared Item Header above the text, with the book chapter
      selector present for books and absent for non-books.
- [ ] No content renders below the scrollable passage inside the modal.
- [ ] `ReaderPanelTabs.test.ts` covers the chat-width rounded panel, the blurred
      overlay, close by outside-click/Escape/X and the absence of the Read/Close row;
      `make verify-all` green.

## Verification

- `make verify-all` green; component tests cover the full-screen modal behaviour.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `vue.mdc` and `security.mdc`.
- The dialog keeps its accessible title; the focus trap and modal semantics come from
  the existing `Dialog` primitive.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-26
**Codebase snapshot:** `c0a5363a` (T80 close-out)
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F07
**Task:** T81
**Behavior change:** yes
**Irreversible:** no

### Context for executor

`ReaderPanelTabs.vue` already owns a full-screen `Dialog` (`reader-fullscreen-dialog`),
but it renders a full-bleed `h-dvh w-screen max-w-none rounded-none` surface with a
"Read / Close" top row and a `max-w-3xl` inner body. T80 made `ReaderPanel` render the
shared `ItemHeader`, so the modal inherits the shared header already. This task
restyles the dialog into a chat-width rounded panel and deletes the redundant row.

Invariants:
- The `Dialog` primitive from `reka-ui`/`components/ui/dialog` supplies the focus trap,
  Escape and outside-click behaviour; do not reimplement them.
- The modal must keep `DialogTitle` (screen-reader only is acceptable) so the dialog
  has an accessible name.
- The reader inside must keep its own internal scroll; the modal panel is fixed tall.

Binding choices:
1. The panel is `w-[min(100vw-2rem,48rem)]` (i.e. `max-w-3xl`) with `h-[calc(100dvh-2rem)]`,
   `rounded-xl`, `border`, and `overflow-hidden`; the overlay keeps the existing
   `bg-background/80 backdrop-blur-md`.
2. The Read/Close row is deleted; the close affordance is the `DialogContent`'s built-in
   X plus outside-click and Escape. Keep a `reader-fullscreen-close` test id on that X so
   existing selectors and screen-reader users keep a named close control.
3. The inner body loses `overflow-y-auto` (the `ReaderPanel` body already scrolls), so
   nothing double-scrolls and no content sits below the passage.
4. The header action slot in the modal offers the favourite star only; it must not offer
   "Show Full Screen" to itself.

### Reality check

- `ReaderPanelTabs.vue` renders the dialog with `DialogContent` + `DialogTitle sr-only`
  and an inner `reader-fullscreen-body`.
- `ReaderPanelTabs.test.ts` asserts the dialog opens, contains the title, has a
  `reader-fullscreen-close`, and that the body carries `max-w-3xl`.
- T79's `requestReaderFullscreen()` already opens this modal from a citation popover,
  and a pending request is replayed once a document arrives.

### Steps

1. Add failing tests in `ReaderPanelTabs.test.ts`: the dialog content is `max-w-3xl`,
   `rounded-xl`, `border`, `h-[calc(100dvh-2rem)]`; the overlay keeps `backdrop-blur`;
   no `Read`/`Close` row text renders; the header X closes it; Escape closes it; the
   chapter nav appears inside the modal for a book.
   → verify: those assertions fail.

2. Restyle the dialog in `ReaderPanelTabs.vue`, delete the row, and keep the X with
   `reader-fullscreen-close`.
   → verify: the new tests pass; `make verify` green.

### Tests to add
- `ReaderPanelTabs.test.ts`: panel width/rounding/border/height, overlay blur, no
  Read/Close row, X and Escape close, chapter nav inside the modal.

### Commit subjects
1. `V0B F07 T81 S1 Make the full-screen reader a chat-width panel.`
2. `V0B F07 T81 S2 Record close-out for the full-screen reader.`

### Verify commands
- `yarn --cwd frontend vitest run src/components/ReaderPanelTabs.test.ts`
- `make verify`

### Risks / pitfalls
- `h-dvh` on the content plus an inner `overflow-y-auto` was what made the old modal
  scroll twice; remove one.
- A `DialogContent` that keeps `w-screen` also keeps a full-bleed overlay border, which
  contradicts the rounded panel.
- The modal hosts a second `ReaderPanel`; keep the favourite star wired to the same
  `onToggleRead`.

### Pause points
- none

### Out of scope
- New full-screen actions beyond closing (intent: out of scope).
- Changing the `Dialog` primitive.

## Commits

| S | Subject | SHA |
| --- | ------- | --- |
| 1 | V0B F07 T81 S1 Make the full-screen reader a chat-width panel. | — |
| 2 | V0B F07 T81 S2 Record close-out for the full-screen reader. | — |
