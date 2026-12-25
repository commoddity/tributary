# T81 — Full-screen reader modal

**Status**: Pending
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
