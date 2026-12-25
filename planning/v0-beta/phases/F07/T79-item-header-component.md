# T79 — Shared Item Header component and citation popup

**Status**: Pending
**Feature**: F07
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T74
**Next**: T80
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: one shared Item Header component renders the item's information above the
citation popup passage and is ready for the reader panel and full-screen reader. The
header rows read top-down, with absent rows reserving no space: (1) Item Title, Item
Type badge and Favourite, (2) Publication/resource name, (3) Author and Date, (4)
Cited for in a bordered panel, (5) tail of action buttons (Show in Context, Show Full
Screen, Show Original, Download Book). The shared `FavouriteStar` becomes amber with
Favourite/Favourited wording app-wide, the popover header drops its section path,
summary and Reproducing lines, and the claim travels into the reader URL query param.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-24 | created | — | Pending | stub from the confirmed F07 intent | |

## Requirements

- [ ] New shared component `frontend/src/components/ItemHeader.vue` renders the five
      rows top-down and omits an absent row without reserving space; row 1 carries the
      title, the `kindName` badge and the favourite control; row 3 joins author and
      date; row 4 wraps cited-for in a bordered panel; row 5 renders bordered tinted
      icon-and-text action buttons in fixed order (Show in Context, Show Full Screen,
      Show Original, Download Book) showing only applicable buttons.
- [ ] `frontend/src/components/FavouriteStar.vue` is amber rather than bright yellow
      and reads `Favourite` / `Favourited`; every existing usage inherits the change.
- [ ] `frontend/src/components/CitationPopover.vue` uses the shared header above the
      scrollable passage; the section path, summary and Reproducing lines are removed;
      Show in Context appears here only; Download Book opens the existing confirmation
      dialog; a bottom border with drop shadow separates the header from the passage;
      nothing renders below the scrollable area.
- [ ] The citation popup modal is a dark frosted-glass panel: the modal surface behind
      the header and controls is dark translucent glass (`backdrop-blur`), while the
      scrollable passage text area stays fully opaque with the background colour and
      runs full width, so body text never sits on glass.
- [ ] The scrollable passage text window in the citation popup is vertically
      resizable via a drag line on its bottom edge, with sensible min/max heights,
      keyboard/resize accessibility where practical, and the modal layout staying
      intact while resized.
- [ ] Opening a citation through the popup's "Show in Context" (and the shared cited-works
      cards) always switches the right reader panel to its Read tab and shows the cited
      passage; it must not land on Search/Browse when the reader's saved tab is
      Browse/Favourites or the panel opens from a citation popup. The citation reader
      path forces the Read tab (`setReaderTab('read')`/equivalent) before/when opening
      the reader URL.
- [ ] Choosing Show in Context or Show Full Screen from the citation popup closes the
      citation popup when the right reader panel or full-screen modal opens.
- [ ] Actions use the existing `citationDetails`/`citationActions` rules so link
      policy, download detection and safe URLs stay single-sourced.
- [ ] `frontend/src/lib/reader-url.ts` accepts the citation claim as a reader query
      param and clears it when a document opens from Browse or Favourites.
- [ ] Component tests cover the header rows and omissions, action order and
      visibility, favourite amber/wording, cited-for panel, header border and shadow,
      the dark frosted-glass modal surface with an opaque scrollable passage, drag
      resizing of the passage window, Show in Context landing on the reader Read tab
      even when another tab was last saved, and the popover cleanup; `make verify-all`
      green.

## Verification

- `make verify-all` green; `ItemHeader.test.ts` and `CitationPopover.test.ts` cover the
  requirements.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `vue.mdc` and `security.mdc`; client fetches stay relative `/v1`.
- No API, OpenAPI or schema changes.
