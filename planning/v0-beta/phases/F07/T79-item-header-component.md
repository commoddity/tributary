# T79 — Shared Item Header component and citation popup

**Status**: Done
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
| 2026-12-26 | planned | Pending | Planned | execution plan with the shared header props, claim param and passage grip | |
| 2026-12-26 | started | Planned | InProgress | executing the plan | |
| 2026-12-26 | completed | InProgress | Done | verify green; 1240 frontend tests pass; header, popover rebuild, claim param and Read-tab forcing landed | |

## Requirements

- [x] New shared component `frontend/src/components/ItemHeader.vue` renders the five
      rows top-down and omits an absent row without reserving space; row 1 carries the
      title, the `kindName` badge and the favourite control; row 3 joins author and
      date; row 4 wraps cited-for in a bordered panel; row 5 renders bordered tinted
      icon-and-text action buttons in fixed order (Show in Context, Show Full Screen,
      Show Original, Download Book) showing only applicable buttons.
- [x] `frontend/src/components/FavouriteStar.vue` is amber rather than bright yellow
      and reads `Favourite` / `Favourited`; every existing usage inherits the change.
- [x] `frontend/src/components/CitationPopover.vue` uses the shared header above the
      scrollable passage; the section path, summary and Reproducing lines are removed;
      Show in Context appears here only; Download Book opens the existing confirmation
      dialog; a bottom border with drop shadow separates the header from the passage;
      nothing renders below the scrollable area.
- [x] The citation popup modal is a dark frosted-glass panel: the modal surface behind
      the header and controls is dark translucent glass (`backdrop-blur`), while the
      scrollable passage text area stays fully opaque with the background colour and
      runs full width, so body text never sits on glass.
- [x] The scrollable passage text window in the citation popup is vertically
      resizable via a drag line on its bottom edge, with sensible min/max heights,
      keyboard/resize accessibility where practical, and the modal layout staying
      intact while resized.
- [x] Opening a citation through the popup's "Show in Context" (and the shared cited-works
      cards) always switches the right reader panel to its Read tab and shows the cited
      passage; it must not land on Search/Browse when the reader's saved tab is
      Browse/Favourites or the panel opens from a citation popup. The citation reader
      path forces the Read tab (`setReaderTab('read')`/equivalent) before/when opening
      the reader URL.
- [x] Choosing Show in Context or Show Full Screen from the citation popup closes the
      citation popup when the right reader panel or full-screen modal opens.
- [x] Actions use the existing `citationDetails`/`citationActions` rules so link
      policy, download detection and safe URLs stay single-sourced.
- [x] `frontend/src/lib/reader-url.ts` accepts the citation claim as a reader query
      param and clears it when a document opens from Browse or Favourites.
- [x] Component tests cover the header rows and omissions, action order and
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

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-26
**Codebase snapshot:** `65d37a47` (main, after the floor refresh)
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F07
**Task:** T79
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Build one shared `frontend/src/components/ItemHeader.vue` and make
`CitationPopover.vue` use it, so T80/T81 can reuse the same header above the reader
panel and the full-screen reader. Today `CitationPopover.vue` renders its own ad-hoc
header (section path, title, authors/date, Reproducing, Cited for, summary, source +
kind badge) inside a frosted popover with a scrollable opaque passage and an
icon-only action row. `FavouriteStar.vue` says `Save`/`Saved` with `yellow-400`.
`citation-display.ts` already single-sources link policy through `citationDetails` /
`citationActions` and `ACTION_LABELS`.

Invariants:
- `vue.mdc`: no `tailwind.config.js`; Chivo weights are already shifted; keep client
  fetches relative `/v1`; run `yarn build` after any CSS edit.
- `security.mdc`: safe URLs come from `citationDetails`; never build an href by hand.
- `comments.mdc`: no comment inside a function body; comment only an exported
  identifier contract, a file purpose, or a direct URL.
- The action row order is fixed by intent decision 3: Show in Context (popover only),
  Show Full Screen, Show Original, Download Book.

Binding choices recorded here (the intent leaves them open):
1. `ItemHeader.vue` takes a **presentational props shape** (`title`, `kind`, `badge`,
   `publication`, `authors`, `date`, `citedFor`, `favourite` state) plus named slots
   for the action row, so the popover, reader panel and full-screen reader pass their
   own actions while the rows themselves stay one implementation. It does not import
   `CitationPopover` or the reader.
2. Favourite wording is `Favourite` / `Favourited` in `FavouriteStar.vue` itself, so
   every usage inherits it; `compact` mode keeps the icon only and keeps its existing
   `aria-label` contract.
3. The claim travels as reader query param `claim`. `reader-url.ts` writes it in
   `documentReaderPath` when `citation.claim` is non-empty and parses it in
   `parseReaderLocation`. It is cleared by simply not carrying it on a Browse/Favourites
   open (`/read/{id}` built by `openBrowsedDocument`), which is already the code path.
4. The passage window's drag line reuses the `ComposerGrip` pattern (pointer capture,
   `role="separator"`, arrow/Home/End keys) but as its own small component
   `PassageResizeHandle.vue`, because the popover grip grows the box upward from a
   bottom edge while the composer grip grows downward.
5. "Show Full Screen" from the popover is wired through a new `fullscreen` emit that
   the containing view already has machinery for (T81 builds the modal); in T79 the
   emit exists and the button renders, and the view opens the full-screen reader it
   already has (`ReaderPanelTabs` `reader-fullscreen-toggle` path). T81 restyles that
   modal.

### Reality check

- `CitationPopover.vue` today: section path, title, authors/date, Reproducing, Cited
  for, summary in one `pr-32` block; frosted surface `bg-popover/85 backdrop-blur-2xl`;
  opaque scrollable passage with `max-h-[min(50vh,22rem)]`; icon action row at the
  bottom; favourite + external link in an absolutely positioned top-right column.
- `FavouriteStar.vue` is used by `CitationPopover.vue`, `ReaderPanelTabs.vue`
  (twice), `ReaderFavouritesTab.vue` and `DocumentCard.vue`; changing wording there
  updates all of them.
- `reader-url.ts` has `documentReaderPath` (writes `chunk_id`, `section`, `char_*`,
  `*_ms`) and `parseReaderLocation`; there is no `claim` param yet.
- `citationActions(details)` returns `external`, `download`, then `expand`; the
  popover maps `expand` to the `open` emit.
- `useChatDataLoaders.openSource` already calls `setRightCollapsed(false)` and
  `openSourceHref(href)`; the Read-tab forcing is `ReaderPanelTabs`'s
  `watch(props.documentId)` which calls `selectTab('read')` on a document change. It
  does **not** fire when the same document is reopened from another tab, so the
  explicit `setReaderTab('read')` in decision 21 is still required.

### Steps

1. Add failing tests first:
   - `frontend/src/components/ItemHeader.test.ts`: five rows in order, absent rows
     omit without reserved space, row 3 joins author and date, cited-for bordered
     panel, action slot order/visibility, favourite amber class and
     `Favourite`/`Favourited` wording, bottom border + shadow class.
   - `frontend/src/components/CitationPopover.test.ts` additions: no section path, no
     summary, no Reproducing line; header above the passage; passage area opaque
     `bg-popover` full width; drag handle present with `role="separator"` and changes
     the passage height on keyboard/pointer; nothing renders below the scrollable
     area; `Show in Context` emits `open` and closes the popover; `Show Full Screen`
     emits `fullscreen` and closes.
   - `frontend/src/lib/reader-url.test.ts`: `claim` round-trips through
     `documentReaderPath`/`parseReaderLocation`, absent when empty, and a Browse open
     (`/read/{id}`) carries none.
   - `frontend/src/components/ReaderPanelTabs.test.ts`: a citation open calls
     `setReaderTab('read')` even when the saved tab is `browse`.
   → verify: `yarn vitest run src/components/ItemHeader.test.ts
   src/components/CitationPopover.test.ts src/lib/reader-url.test.ts
   src/components/ReaderPanelTabs.test.ts` fails for the intended reasons (missing
   component, missing emit, missing param).

2. Create `frontend/src/components/ItemHeader.vue` with the five rows and a
   `#actions` slot; rows 1/2/3/4 render only when their content is non-empty; row 5
   renders the slot; the root carries `border-b shadow-sm`.
   → verify: `ItemHeader.test.ts` passes.

3. Create `frontend/src/components/PassageResizeHandle.vue` (pointer capture,
   `role="separator"`, `aria-orientation="horizontal"`, arrow/Home/End keys,
   min/max props) and wire it to the passage box height in `CitationPopover.vue`.
   → verify: the drag/keyboard assertions in `CitationPopover.test.ts` pass.

4. Rewrite `CitationPopover.vue`'s header to use `ItemHeader` above the passage,
   remove the section path, summary and Reproducing lines, keep the frosted modal
   surface with the opaque full-width passage, move Show in Context into the header
   action row, add Show Full Screen and Download Book (confirmation dialog), and
   render nothing below the passage.
   → verify: `CitationPopover.test.ts` passes in full.

5. Update `FavouriteStar.vue` to amber (`amber-400`/`amber-500`) with
   `Favourite`/`Favourited`, keeping `compact` and the `aria-label` contract; update
   any test that asserted `Save`/`Saved` or `yellow-400`.
   → verify: `yarn vitest run src/components` passes; `yarn typecheck` clean.

6. Add `claim` to `reader-url.ts` and force the Read tab on a citation open:
   `reader-url.ts` writes/parses `claim`; `useChatDataLoaders.openSource` calls
   `setReaderTab('read')` before `openSourceHref`; `openBrowsedDocument` does not.
   → verify: `reader-url.test.ts` and `ReaderPanelTabs.test.ts` pass.

7. Wire the popover's `fullscreen` emit in the views that host it
   (`ChatView.vue`, `CitedAnswer`/`SourcesModal` hosts, `ReadView.vue`) to open the
   existing full-screen reader and close the popover.
   → verify: `make verify` green; `yarn build` clean.

### Tests to add
- `frontend/src/components/ItemHeader.test.ts` (new)
- `frontend/src/components/CitationPopover.test.ts` (extended)
- `frontend/src/lib/reader-url.test.ts` (extended; create if absent)
- `frontend/src/components/ReaderPanelTabs.test.ts` (extended)
- `frontend/src/components/FavouriteStar.test.ts` (new, wording + amber)

### Commit subjects
1. `V0B F07 T79 S1 Add the shared item header component.`
2. `V0B F07 T79 S2 Rebuild the citation popup on the shared header.`
3. `V0B F07 T79 S3 Make the favourite star amber and say Favourite.`
4. `V0B F07 T79 S4 Carry the citation claim into the reader URL.`

### Verify commands
- `yarn --cwd frontend vitest run src/components src/lib/reader-url.test.ts`
- `yarn --cwd frontend typecheck`
- `make verify`

### Risks / pitfalls
- `CitationPopover` is portalled into `#sources-modal-content` in `SourcesModal`; the
  resize handle and the full-screen emit must keep working inside that portal, and a
  body-level dialog would lose focus. Do not move the popover out of the portal.
- The popover is height-bounded by `--reka-popover-content-available-height`; a
  resizable passage must shrink, not push the action row out (`min-h-0` on the flex
  child).
- `FavouriteStar`'s `compact` mode is used in the popover's corner column; keep it
  icon-only there.
- Do not add a comment inside a function body (comment lint refuses it).

### Pause points
- none

### Out of scope
- The reader panel header rewrite (T80), the full-screen modal restyle (T81).
- Any API/OpenAPI/schema change; the claim is already in `CitationPayload`.
- Making the shared header fetch document metadata (the reader panel does that in T80).

## Commits

| S | Subject | SHA |
| --- | ------- | --- |
| 1 | V0B F07 T79 S1 Record the task plan and the planned status. | 81250707 |
| 2 | V0B F07 T79 S2 Add the shared item header and the amber favourite. | 7f3d10a3 |
| 3 | V0B F07 T79 S3 Rebuild the citation popup on the shared header. | afd8d10e |
| 4 | V0B F07 T79 S4 Record which slice carries the claim path. | b1c5363e |
| 5 | V0B F07 T79 S5 Record close-out for the shared item header. | — |

S3 carries the citation claim into the reader URL and forces the Read tab on a
citation open, because both are part of the same open path the popover rebuild
touched; the planned S4 would have committed the same files twice.

## Files Modified

- `frontend/src/components/ItemHeader.vue` (new), `ItemHeader.test.ts` (new)
- `frontend/src/components/FavouriteStar.vue`, `FavouriteStar.test.ts` (new)
- `frontend/src/components/PassageResizeHandle.vue` (new)
- `frontend/src/components/CitationPopover.vue`, `CitationPopover.test.ts`
- `frontend/src/components/CitationMark.vue`, `SourcesModal.vue`, `ReaderPanelTabs.vue`
- `frontend/src/lib/citation-display.ts`, `reader-url.ts`, `reader-url.test.ts`
- `frontend/src/composables/useReaderTab.ts`, `useChatDataLoaders.ts`, `useChatDataLoaders.test.ts`
- `frontend/src/views/ChatView.vue`, `useChatView.ts`

## Learnings

- A shell that once ran `set -a && source .env` keeps every `TRIBUTARY_*` value exported for the rest of the session, and `go test ./cli/` then fails four flag tests that expect an unconfigured token. `make verify` from the same shell goes red with no diff to blame. Run verify in a shell that never sourced the stack `.env`, or `unset $(env | rg -o '^TRIBUTARY[A-Z_]*')` first.
- The popover is portalled into `#sources-modal-content` by `SourcesModal`, so a popover opened there must keep `portal-to`; a body-level popover would open invisible and lose focus inside the dialog's focus trap.
- `FavouriteStar`'s wording lives in the component, so the amber/`Favourite` change reached all five call sites without touching any of them; only the tests that asserted `Save`/`Saved` needed edits.

## Manual test

1. `cd frontend && corepack yarn dev`, sign in, open a conversation with a research report.
2. Click any `[n]` citation marker. Success: a frosted popover whose header reads title, type badge, publication, author · date, a bordered "Cited for" panel, then bordered action buttons in the order Show in Context, Show Full Screen, Show Original, Download Book (the last two only when the work has them).
3. Drag the thin line under the passage up and down. Success: the passage window grows and shrinks; the header stays put and nothing renders below the passage.
4. Press Tab to the drag line and press ArrowUp/ArrowDown. Success: the passage resizes from the keyboard and `aria-valuenow` changes.
5. Switch the right panel to Search / Browse, then click a citation's Show in Context. Success: the right panel opens on Read with the passage highlighted, and the popover closes.
6. Click Show Full Screen from a citation. Success: the right panel opens on Read and its full-screen view opens.
7. Favourite any work. Success: the star and label are amber and read `Favourited`; unfavourited reads `Favourite`.
