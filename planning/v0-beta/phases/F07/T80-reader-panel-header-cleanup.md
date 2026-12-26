# T80 — Reader panel header cleaned up with the shared Item Header

**Status**: Planned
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
| 2026-12-26 | planned | Pending | Planned | execution plan with the subheader slot, claim prop and action row | |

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

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-26
**Codebase snapshot:** `7ac21be2` (T79 close-out)
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F07
**Task:** T80
**Behavior change:** yes
**Irreversible:** no

### Context for executor

`ReaderPanel.vue` still renders its own header: a title `<h2>`, the `reader-kind-badge`,
a `#header-action` slot, a byline line, a `metaLine` (kind · publication · date), the
book chapter nav, a `reader-work-name` reading label, a nested section path line, and a
`Contents` collapsible. T79 built `ItemHeader.vue` with rows
title/type/favourite, publication, author·date, cited-for, actions. This task replaces
the reader header body with `ItemHeader` and removes the duplicated lines and the
`Contents` list, keeping the chapter nav for books and the claim panel from the URL.

Invariants:
- `ReaderPanel.vue` is shared by the side panel (`ReaderPanelTabs`), the full-screen
  modal (`ReaderPanelTabs`) and `/read/:id` (`ReadView.vue`); all three must keep
  working.
- `vue.mdc`: no `tailwind.config.js`; `make web-lint` and `yarn typecheck` are the
  gates; run `yarn build` after CSS edits.
- The chapter nav test ids (`reader-chapter-nav`, `reader-chapter-prev|next|select`,
  `reader-chapter-position`) are asserted by `ReaderPanel.test.ts` and
  `ReaderPanelTabs.test.ts`; keep them.
- The reader scrolls its own body; a header that grows must not push the passage out.

Binding choices:
1. `ItemHeader` gains a `#subheader` slot between the author/date row and the
   cited-for row, which is where the chapter nav goes; it reserves no space when empty.
2. The `#header-action` slot stays for the favourite/full-screen controls, but those
   move into `ItemHeader`'s `#actions` slot as bordered tinted buttons matching T79's
   action style; the reader passes Show Full Screen (when not already full screen) and
   Download Book, and never Show in Context.
3. `metaLine`, `byline`, `readingLabel`, `sectionPathParts` and `contentsOpen` are
   deleted from `ReaderPanel.vue`; `Contents` disappears entirely (the chapter nav and
   the passage headings carry the structure).
4. The claim arrives as a `claim` prop from `parseReaderLocation`, so `/read/:id` and
   the side panel both show the Cited for panel, and a Browse/Favourites open (which
   builds `/read/{id}` with no `claim`) clears it.

### Reality check

- `ReaderPanel.vue` has `byline`, `metaLine`, `readingLabel`, `sectionPathParts`,
  `contents`, `contentsOpen`, `isBook`, `activeSection`, `chapterPosition`,
  `selectChapter`, `stepChapter`, `jumpToSection`.
- `ReaderPanelTabs.vue` passes `#header-action` with the favourite star and a
  `reader-fullscreen-toggle`; the full-screen instance passes only the star.
- `ReaderPanel.test.ts` asserts the header contains `River Notes`, `A. Example`,
  `Part I`, `Chapter 2`, and `reader-contents`; the Contents assertions must change
  with the removal, not be deleted for convenience.
- `ReadView.vue` passes `navigation="external"` and no claim today.

### Steps

1. Add failing tests:
   - `ReaderPanel.test.ts`: exactly one title and one byline in the header; no
     `Contents` control; `reader-chapter-nav` present for a book and absent for an
     article; a `claim` prop renders the Cited for panel; a full-screen/favourite
     action row renders in the shared order; the header carries `border-b shadow-sm`.
   - `ReaderPanelTabs.test.ts`: the side panel passes the claim through to the reader
     and drops it when a Browse document opens.
   → verify: those assertions fail (duplicate title, Contents present, no claim panel).

2. Add the `#subheader` slot to `ItemHeader.vue` and its test.
   → verify: `ItemHeader.test.ts` passes.

3. Replace `ReaderPanel.vue`'s header body with `ItemHeader` + `#subheader` (chapter
   nav) + `#actions`; delete the duplicate lines and `Contents`; add the `claim` prop.
   → verify: `ReaderPanel.test.ts` passes.

4. Thread `claim` through `ReaderPanelTabs.vue` and `ReadView.vue` from
   `parseReaderLocation`; clear it on a Browse/Favourites open.
   → verify: `ReaderPanelTabs.test.ts` passes; `make verify` green.

### Tests to add
- `ReaderPanel.test.ts`: single header, removed Contents, conditional chapter nav,
  claim panel, action order.
- `ReaderPanelTabs.test.ts`: claim passed on a citation open and absent on a browse open.
- `ItemHeader.test.ts`: the subheader slot and its empty case.

### Commit subjects
1. `V0B F07 T80 S1 Add the subheader slot to the shared item header.`
2. `V0B F07 T80 S2 Rebuild the reader header on the shared item header.`
3. `V0B F07 T80 S3 Carry the citation claim into the reader panel.`

### Verify commands
- `yarn --cwd frontend vitest run src/components/ReaderPanel.test.ts src/components/ReaderPanelTabs.test.ts src/components/ItemHeader.test.ts`
- `yarn --cwd frontend typecheck`
- `make verify`

### Risks / pitfalls
- The reader's body is `min-h-0 flex-1 overflow-y-auto`; a taller header must not
  remove `min-h-0` or the last paragraph is clipped.
- `ReaderPanelTabs` mounts two `ReaderPanel` instances (side panel and full screen);
  the full-screen one must not offer "Show Full Screen" to itself.
- `jumpToSection` emits `navigate` and, when `navigation === 'external'`, the host
  pushes the URL; keep that path intact.

### Pause points
- none

### Out of scope
- Restyling the full-screen modal (T81).
- Fetching document metadata inside `ItemHeader`.

## Commits

| S | Subject | SHA |
| --- | ------- | --- |
| 1 | V0B F07 T80 S1 Add the subheader slot to the shared item header. | — |
| 2 | V0B F07 T80 S2 Rebuild the reader header on the shared item header. | — |
| 3 | V0B F07 T80 S3 Carry the citation claim into the reader panel. | — |
