# T18 — Add the Simple Retrieval UI, colour and setup panel

**Status**: Done
**Feature**: F04
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T17
**Next**: T19
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: Simple Retrieval appears in the UI to the right of Build a Timeline with its
own colour, its own setup panel without "Include specific sources", and renders the
intro plus Books and/or Articles lists with links and interactive citations.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-17 | created | — | Pending | stub from the confirmed F04 intent | |
| 2026-12-17 | planned | Pending | Planned | execution plan filled on v0b-F04-T18-simple-retrieval-ui | |
| 2026-12-17 | started | Planned | InProgress | execution began on the task branch | |
| 2026-12-17 | completed | InProgress | Done | UI, hue, setup panel and answer rendering implemented; `make verify` green | |

## Requirements

- [x] Simple Retrieval is fourth in `METHOD_ORDER` (right of Build a Timeline) with
      its own hue token in `style.css` and `METHOD_HUES`.
- [x] Example-question segments include simple-retrieval; redraw on repeat click
      still works.
- [x] The simple-retrieval setup panel keeps method, media types and news outlets
      and excludes "Include specific sources" and the timeline date range.
- [x] The answer renders an intro plus Books and/or Articles bulleted lists (only a
      present kind is shown), each item with a title link, explanation and citations;
      links open the reader view and canonical URL, citation markers are interactive.
- [x] UI tests cover placement, colour, panel controls, example segments and answer
      rendering; no paid API call in any test.
- [x] `make verify` green.

## Verification

- `make verify` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Uses existing reader route and citation components.


## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-17
**Codebase snapshot:** T17 closed on `b7c2e3ce` (`v0b-F04-T17-simple-retrieval-examples`), branch `v0b-F04-T18-simple-retrieval-ui`. `METHOD_ORDER`/`METHOD_HUES` in `frontend/src/lib/method-label.ts` carry three methods; `style.css` carries three method hue token sets in both light and dark blocks; `ResearchScopePanel` renders `ScopeWorksControl` when `worksMode !== ''` (survey `add`, compare `filter`), and `MethodPicker` orders via `orderMethods`; `NewResearchSession` offers `METHOD_ORDER` segments and a 3-column grid; `reportView` in `frontend/src/lib/report-view.ts` returns `comparison`, `timeline`, or `prose`; `ResearchReportMessage` dispatches to `ComparisonView`/`TimelineView`; the backend `writeSimpleAnswer` already stores one `report.Section` per kept work with `Kind: "work"`, `ID: title`, `Title: title`, and one block containing the explanation with verified footnotes; `payload.Summary` holds the intro; citations carry `kind`, `document_id`, `deep_link`, `source_link`.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F04 (stage-local id)
**Task:** T18
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Path: Simple Retrieval appears in the UI to the right of Build a Timeline with its own colour, its own setup panel without "Include specific sources" and without the timeline date range, renders as an intro plus Books and/or Articles bulleted lists with links and interactive citations, and its example-question segment works including redraw on repeat click.

Key decisions:
- **Hue token:** add `--method-retrieval` / `-border` / `-text` in both light and dark blocks in `frontend/src/style.css`, and `'simple-retrieval': 'retrieval'` in `METHOD_HUES`; append `'simple-retrieval'` to `METHOD_ORDER` fourth. Pick a hue distinct from 75 (survey), 275 (compare), 205 (timeline), and not red/green (reserved for Stop/Start) — e.g. a muted rose/violet or warm neutral; use e.g. hue 330 (rose) or 340; ensure dark tokens mirror light.
- **Example segments:** `NewResearchSession` already maps `METHOD_ORDER`; adding the fourth order entry and `METHOD_HUES` makes the segment appear. Change the method-segments container from `grid-cols-3` to `grid-cols-4` so four fit; `SuggestionPick` stays 3. Existing `NewResearchSession.test.ts` fails expecting three segments; update it to four and add a repeat-click redraw test for `simple-retrieval`. Also update `ChatView.test.ts` only if it asserts three segment texts (inspect; likely not).
- **Setup panel:** `simple-retrieval` has no `works_mode` in `skills/examples/simple-retrieval.md`, so `worksMode === ''` already hides `ScopeWorksControl`; `needs_range` is false so the date range is hidden. Add an explicit test in `ResearchScopePanel.test.ts` with a `simple-retrieval` method fixture: method picker, media types, news outlets are present; `scope-works` and `scope-range` are absent; order is method-picker, scope-kinds, scope-news. Ensure a simple-retrieval method in `methods` fixture has no works_mode/needs_range.
- **Answer rendering:** add a `SimpleRetrievalView.vue` component and a `'simple'` view in `reportView` (method `simple-retrieval`). Because all sections use `identity_kind: 'work'`, group by kind by looking up the citation matching the section's title (or the block's first footnote number -> citation kind). Implement a helper in `report-view.ts`: `simpleRetrievalGroups(sections, citations)` → `{ intro, books, articles }` where each item has `title`, `citation` (first matching citation for link/href), `section` (blocks). Grouping rules: book sections in a "Books" list, article sections in an "Articles" list; only render a list when non-empty. Items are bulleted (`<ul>`/`<li>`), each with a title link, the explanation paragraph (markdown rendered with `linkCitationMarkers` + `MessageResponse` so markers are live popovers via provided `citationContextKey`), and citations. Title link: use `sourceHref(citation)` for the internal reader route (in-app `useSourcePane` open) and render the canonical external link (`citation.source_link` or `deep_link` when absolute http) available. Requirement: "each item with a title link, explanation and citations; links open the reader view and canonical URL". Implement title as a link that opens the reader view via emitted `open` → `ChatView.openSource` (which calls `sourceHref` → `useSourcePane().open`); alongside it render a small external-link anchor when an http(s) `source_link`/`deep_link` exists, `target="_blank" rel="noreferrer noopener"`. Interactive citations: render `linkCitationMarkers(blockText)` inside `MessageResponse`, provide `citationContextKey` same as `ComparisonView` so `[n]` markers open the popover; on popover "Show in context" emit `open` upward (the existing chain `ResearchReportMessage` emits `open` → `ChatView.openSource`). Keep `CitedAnswer` for the copy action? The requirement is intro + lists; `ResearchReportMessage` for `view !== 'prose'` already renders `<CitedAnswer :content="prose" ...>` before the shaped view. For simple retrieval we want the intro rendered once. Approaches: render the intro inside `SimpleRetrievalView` using `payload.summary` (markdown + markers) and suppress the generic `CitedAnswer` prose for `'simple'` view, or let `CitedAnswer` render `proseWithoutSections` (summary) and SimpleRetrievalView render only the lists. `proseWithoutSections` returns summary for simple retrieval (no synthesis), so keeping existing `<CitedAnswer :content="prose">` renders the intro above the component automatically and provides copy. Then `SimpleRetrievalView` only renders Books/Articles lists. That matches the existing shaped-view branch with minimal change: add `v-else-if="view === 'simple'"` `<SimpleRetrievalView>`. Ensure the intro is not duplicated. Existing `ResearchReportMessage` test "draws a comparison's section once" relies on the shaped branch; add simple-retrieval tests: no `works-read` duplication issue, Books/Articles headings, only present kind shown, title link emits, external link, citation chip interactive, prose not duplicated.
- **Kind lookup:** citations carry `kind` and `title`; sections carry `Identity` (title) and `Title` (same). A helper `citationForSection(section, citations)` matches `citation.title === section.identity` (or `section.title`) first, else first footnote number. For kind: citation.kind normalized (`book`/`article`); unknown kind fall back to article? Requirement: Books and/or Articles lists, only a present kind is shown. Treat `book` as Books, `article` as Articles; ignore other? If citation kind missing, default to Books if the section is a book else put in an "Other"? Simpler: use citation.kind; `book` -> Books, otherwise article only if `article`; if neither, show under "Works"? Avoid speculative kinds; tests will cover book and article. Group order: Books then Articles (as in requirement "Books and/or Articles").
- **Title link and open:** `SimpleRetrievalView` emits `open: [citation: CitationPayload]`; title button/anchor calls find citation for the section then emits. Use `sourceHref(citation)` for reader; when null disable reader link or use external. For the internal link, follow existing pattern in `CitationPopover`/`ReaderPanel` tests — anchor href should be the reader href (`/read/<id>?...`) and click should emit open + prevent default? Existing citations open via `useSourcePane` not router; in `ChatView`, `openSource` calls `open(href)`. To behave simply, render title as `<button>` styled link that emits `open(citation)` (opening the reader panel in-app) and also render an external canonical `<a href=... target="_blank">`. But requirement says "title link ... links open the reader view and canonical URL (both available)". Could make title an `<a :href="readerHref(citation)" @click.prevent="emit('open', citation)">` — href is the reader route, and the click opens the in-app reader pane. Tests can assert href starts with `/read/` and click emits open. External anchor separate.
- **Suggestion API/UI:** `suggestionMethods` now includes simple-retrieval (T17), so `/v1/research/suggestions` returns the pool; `listSuggestions` already returns arbitrary keys; `NewResearchSession` draws from `poolsOf.value[method]`. No API/type changes needed. Ensure repeat click redraw for simple-retrieval tested in `NewResearchSession.test.ts`.
- **Panel height / CSS:** `PANEL_HEIGHT` comment says tallest of the three methods; simple retrieval is shorter, no height change needed; update comment wording only if touching (`comments.mdc` — don't edit comments gratuitously).
- **Backend:** no backend change needed for T18? The requirement "answer renders an intro plus Books and/or Articles bulleted lists ... each item with a title link ..." is all frontend derived from existing payload; confirm sections carry `identity_kind: 'work'` (reportTurn sets Kind from `section.Kind`; simple.go sets `Kind: sectionKindWork`). Yes. No backend edit.
- **Tests to update:** `method-label.test.ts` (hues size 4, METHOD_ORDER includes simple-retrieval, orderMethods), `MethodBadge.test.ts` (four names, distinct hues size 4, update "unknown method inventing a fourth" wording isn't required but assertions still pass since unknown has no hue), `MethodPicker.test.ts` (ordered methods list expects three; add simple-retrieval or keep fixtures without it — but orderMethods test in method-label covers; `MethodPicker.test.ts` fixtures only have 3 so fine; "invents no fourth hue" wording still fine), `NewResearchSession.test.ts` (4 segments and texts), `ResearchScopePanel.test.ts` (add simple-retrieval fixture and assertions), new `SimpleRetrievalView.test.ts`, `ResearchReportMessage.test.ts` (simple-retrieval view), `report-view.test.ts` (reportView returns `'simple'`, grouping helper). Also check `ResearchView.test.ts` if it asserts methods (grep `METHOD_ORDER` there was none; inspect `MethodBadge` etc.).
- **Comments policy:** no doc comments on unexported identifiers, no inline comments inside function bodies per `comments.mdc`; match existing style.

Key files:
- `frontend/src/style.css`
- `frontend/src/lib/method-label.ts`, `frontend/src/lib/method-label.test.ts`
- `frontend/src/components/MethodBadge.test.ts`
- `frontend/src/components/NewResearchSession.vue`, `frontend/src/components/NewResearchSession.test.ts`
- `frontend/src/components/ResearchScopePanel.test.ts`
- `frontend/src/lib/report-view.ts`, `frontend/src/lib/report-view.test.ts`
- `frontend/src/components/SimpleRetrievalView.vue` (new), `frontend/src/components/SimpleRetrievalView.test.ts` (new)
- `frontend/src/components/ResearchReportMessage.vue`, `frontend/src/components/ResearchReportMessage.test.ts`
- `planning/v0-beta/phases/F04/T18-simple-retrieval-ui.md`, `planning/v0-beta/phases/INDEX.md`

Invariants:
- No paid API calls; UI tests only.
- Existing three methods' rendering/order/hue unchanged.
- `make verify` green.
- No private-term specifics; stage named paths only.

### Steps

1. **Write failing UI tests first.** Update `method-label.test.ts`, `MethodBadge.test.ts`, `NewResearchSession.test.ts` to expect four methods with `simple-retrieval` fourth and its hue; add simple-retrieval panel test to `ResearchScopePanel.test.ts`; add `reportView`/`ReportMessage`/new `SimpleRetrievalView.test.ts` expectations. → verify: `yarn --cwd frontend test --run <new/updated tests>` fails for the missing hue, order, panel fixture, and no `SimpleRetrievalView`.
2. **Add hue/order and example segment.** Add CSS tokens, `METHOD_HUES`/`METHOD_ORDER`, update `NewResearchSession` grid to 4 columns. → verify: method/example tests pass.
3. **Build SimpleRetrievalView and wire report rendering.** Add grouping helper, `reportView` `'simple'` branch, component with Books/Articles bulleted lists, title links (reader + external), markdown explanation with interactive citation markers, wire into `ResearchReportMessage`. → verify: view tests and report message tests pass.
4. **Verify and close out.** Run `make verify` (unset leaked `TRIBUTARY_*` env), update task file/INDEX in `/task-3-complete`. → verify: `make verify` green.

### Tests to add
- `frontend/src/lib/method-label.test.ts`: four hues unique, order, simple-retrieval fourth.
- `frontend/src/components/NewResearchSession.test.ts`: four segments, simple-retrieval segment active/redraw with its pool.
- `frontend/src/components/ResearchScopePanel.test.ts`: simple-retrieval keeps picker/media/news, hides works and date range.
- `frontend/src/components/SimpleRetrievalView.test.ts`: Books and/or Articles lists, title reader link + external link, explanation, interactive citation markers, only present kind.
- `frontend/src/components/ResearchReportMessage.test.ts`: simple-retrieval renders the simple view and intro once.
- `frontend/src/lib/report-view.test.ts`: `reportView({method:'simple-retrieval'}) === 'simple'` and grouping helper.

### Commit subjects
1. `V0B F04 T18 S1 Add the simple-retrieval hue and method ordering.`
2. `V0B F04 T18 S2 Render the simple-retrieval answer lists and setup tests.`
3. `V0B F04 T18 S3 Verify and close out the simple-retrieval UI.`

### Verify commands
- `make verify`

### Risks / pitfalls
- Existing tests assert three segments (`NewResearchSession.test.ts`) and three hues (`method-label.test.ts`, `MethodBadge.test.ts`); update all counts to four. Check `ChatView.test.ts` and `ResearchView.test.ts` for method lists.
- The `NewResearchSession` example method control uses `grid-cols-3`; four segments need `grid-cols-4` (or flex wrap) so labels do not clip.
- Avoid rendering the intro twice: keep `CitedAnswer` for the intro and copy action in the shaped branch and let `SimpleRetrievalView` render only the lists; otherwise a test asserting the intro appears once will catch duplication.
- Citation markers in the explanation must be wrapped in `linkCitationMarkers` and provided `citationContextKey` so the popover works; do not strip markers.
- `simple-retrieval` has no `works_mode`/`needs_range`, so the scope panel already hides those; verify no `ScopeWorksControl` renders for it.
- Colour hue must avoid red/green (Stop/Start) and be distinct from 75/275/205; add both light and dark tokens.

### Pause points
- none

### Out of scope
- Proof task T19 and any backend payload changes.


## Learnings

- `METHOD_ORDER` is declared in `frontend/src/lib/method-label.ts` and drives both the method picker and the example-question segments; adding a method there also requires widening the example control grid from three columns to four.
- `simple-retrieval` declares no `works_mode` and no `needs_range`, so `ResearchScopePanel` already omits the specific-sources control and the date range without new panel logic; the only change is an explicit test for it.
- Simple Retrieval sections carry `identity_kind: 'work'`, so the answer view groups each section into Books or Articles by looking up the citation with matching title (falling back to the section's first footnote).
- The intro is `payload.summary` and is rendered once by the shared `CitedAnswer` block in `ResearchReportMessage`; `SimpleRetrievalView` renders only the kind lists so the intro is never duplicated.
- Heading text is `Simple Retrieval` via existing `methodLabel` capitalisation.

## Commits

| S | Subject | SHA |
| --- | --- | --- |
| 1 | `V0B F04 T18 S1 Record the simple-retrieval UI plan and start the task.` | `2d11cae7` |
| 2 | `V0B F04 T18 S2 Add the simple-retrieval hue and method ordering.` | `840751d7` |
| 3 | `V0B F04 T18 S3 Render the simple-retrieval answer lists and setup tests.` | pending |

## Execution log

- 2026-12-17: Added light and dark `--method-retrieval*` tokens in `frontend/src/style.css`, added `simple-retrieval` fourth in `METHOD_ORDER` with `retrieval` hue, and widened the example method control to `grid-cols-4`. Updated `method-label.test.ts`, `MethodBadge.test.ts` and `NewResearchSession.test.ts`, including a repeat-click redraw test for the simple-retrieval segment.
- 2026-12-17: Added `reportView` `'simple'` branch, `citationForSection` and `simpleRetrievalGroups` in `report-view.ts`, a new `SimpleRetrievalView.vue` rendering Books and/or Articles bulleted lists with reader links, canonical links and interactive citations, wired it into `ResearchReportMessage`, and added tests in `report-view.test.ts`, `SimpleRetrievalView.test.ts`, `ResearchReportMessage.test.ts` and `ResearchScopePanel.test.ts`. Full frontend suite and `make verify` green.
