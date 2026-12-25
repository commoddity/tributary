# T80 — Reader panel header cleaned up with the shared Item Header

**Status**: Pending
**Feature**: F07
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T79
**Next**: T81
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the reader side panel's Read tab renders the shared Item Header above the
passage in place of its duplicated header body. The duplicate title lines, duplicate
byline/meta lines and the Contents text are gone; the book chapter selector stays
under the header only for books; the citation claim carried in the reader URL shows
the Cited for panel until a work opens from Browse or Favourites.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-24 | created | — | Pending | stub from the confirmed F07 intent | |

## Requirements

- [ ] `frontend/src/components/ReaderPanel.vue` replaces its header body with the
      shared Item Header; duplicate title and meta lines are removed; the `Contents`
      text is gone.
- [ ] The book chapter selector (`reader-chapter-nav`) remains beneath the header for
      books in the reader panel; the reading label and nested section path lines are
      not duplicated.
- [ ] The Cited for panel renders from the claim query param in the reader location
      and clears when a document opens from Browse or Favourites.
- [ ] The action row shows Show Full Screen, Show Original and Download Book where
      applicable (no Show in Context); Download Book keeps its confirmation dialog.
- [ ] A clear bottom border and drop shadow separate the header from the scrollable
      passage; nothing renders below the scrollable passage.
- [ ] Tests in `ReaderPanel.test.ts` and `ReaderPanelTabs.test.ts` cover the single
      header, removed duplicates, conditional chapter selector and claim handling;
      `make verify-all` green.

## Verification

- `make verify-all` green; reader panel component tests cover the cleanup and actions.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `vue.mdc` and `security.mdc`.
- `ReaderPanel.vue` is shared by the side panel, the full-screen reader and the
  standalone `/read` route; verify all three render the shared header.
