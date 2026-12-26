# T86 — Cited works panel cards

**Status**: Done
**Feature**: F07
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T85
**Next**: T88
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the collapsible "Cited N works" panel at the top of a completed research report
and the "View all Sources" modal both show works as small narrow bordered cards with
a condensed Item Header (type badge, title, author, publication, date; absent fields
omitted); clicking a card opens the work in the right-side reader panel. The Sources
modal is dark frosted glass with fully opaque cards (the space around and between
cards stays frosted), sortable with Books above Articles, a combined question/topic +
stats header summary, and is opened through one shared source-trigger button component
from both "View all Sources" and "Cited N works"; the pinned question's button moves
inside its collapsible body so collapsing leaves only the method colour strip.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-24 | created | — | Pending | stub from the confirmed F07 intent | |
| 2026-12-26 | planned | Pending | Planned | execution plan for the card, the modal and the moved trigger | |
| 2026-12-26 | started | Planned | InProgress | executing the plan | |
| 2026-12-26 | completed | InProgress | Done | verify green; card, grouped frosted modal, moved pinned trigger | |

## Requirements

- [x] Extract one shared narrow bordered work card component (condensed Item Header:
      type badge, title, author, publication, date; absent fields omitted, no reserved
      space) and use it in both the report's `Cited N works` panel and the Sources
      modal; the whole card is clickable/keyboard-accessible and opens the work in the
      right-side reader panel via the existing `openSource`/reader route path.
- [x] Extract/standardise one shared source-trigger button component and style across
      the research view (same pill border, icon and uppercase label treatment as the
      current `SourcesButton.vue`) used by every entry point that opens the Sources
      modal, so the modal and the way to open it are consistent across the app.
- [x] `frontend/src/components/CitedAnswer.vue` replaces its plain bullet list in
      `[data-testid="works-read"]` with the shared source-trigger button (adapted
      `Cited N works` label/count) that opens the shared Sources modal instead of an
      inline `<details>` expansion; no inline card list remains there.
- [x] `frontend/src/components/SourcesModal.vue` becomes a dark frosted-glass modal
      with fully opaque work cards (space around and between cards stays frosted
      glass), grouped Books at the top and Articles below while preserving citation
      order and each work's `[n]` `CitationPopover` passage triggers; clicking a card
      opens the work in the reader.
- [x] The modal header combines the thread question/topic title line with a stats
      summary: total works, kind breakdown, publication date range and unique author
      count.
- [x] In `frontend/src/components/PinnedQuestion.vue`, the `View all Sources` button
      moves inside the collapsible question body so when the panel is collapsed all
      that remains visible is the method colour strip; it uses the shared
      source-trigger style and opens the same Sources modal. Absent fields and missing
      `document_id` are handled gracefully.
- [x] Component tests cover the shared card, condensed metadata rows and omitted
      fields, narrow bordered opaque styling over the frosted modal, Books/Articles
      grouping, passage popovers, click-to-open reader, modal header summary, the
      shared source-trigger button style used by every modal entry point, `Cited N
      works` opening the modal, and the pinned question button hiding when collapsed;
      `make verify-all` green.

## Verification

- `make verify-all` green; `CitedAnswer.test.ts` (and `citation-display` tests if
  needed) cover every requirement.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `vue.mdc` and `security.mdc`; reuses existing citation display helpers and
  reader navigation with no API change.
- Existing components: `frontend/src/components/CitedAnswer.vue`,
  `frontend/src/lib/citation-display.ts`, `frontend/src/views/ChatView.vue`
  (`openSource`).

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-26
**Codebase snapshot:** `d480de25` (T85 close-out)
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F07
**Task:** T86
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Today: `CitedAnswer.vue` renders an inline `<details data-testid="works-read">` with a
plain bullet list of works; `SourcesModal.vue` renders works as a flat `<li>` per work
with `[n]` `CitationPopover` triggers and a "Sources" title; `SourcesButton.vue` is the
one trigger, used only by `PinnedQuestion.vue`, where it sits **outside** the collapsible
body (a comment explains why). `citedWorks()` in `citation-display.ts` already groups
citations by title+authors and returns `{ title, byline, citations }`.

The intent (decision 15) wants: one narrow bordered card component used in both the
report's "Cited N works" panel and the modal; the panel's `<details>` replaced by a
source-trigger button that opens the modal; the modal dark frosted with opaque cards,
Books above Articles in citation order, a combined question+stats header; and the
pinned question's button moved **inside** its collapsible body.

Invariants:
- `vue.mdc`: no `tailwind.config.js`; `make web-lint`, `yarn typecheck`, `yarn build`.
- `security.mdc`: card clicks go through the existing `openSource`/reader path; no href
  is built by hand.
- `CitationPopover` must keep `portal-to="#sources-modal-content"` inside the modal.

Binding choices:
1. New `frontend/src/components/WorkCard.vue`: a narrow bordered, fully opaque card
   (`bg-background`, `border`, `rounded-md`, `p-2`) with a condensed header — type badge,
   title, author, publication, date, each omitted when absent — and a slot for the
   passage triggers. The whole card is a `<button>`-less clickable region: a `<div
   role="button" tabindex="0">` with `@click`/`@keydown.enter`/`@keydown.space` calling
   `open(work)`, so the `[n]` popover buttons inside stay independently focusable.
2. `CitedAnswer.vue` keeps the `works-read` test id but renders `SourcesButton` with the
   `Cited N works` label instead of `<details>`; it emits `show-sources` upward, which
   `ResearchReportMessage`/`ChatView` wire to the same `sourcesOpen` the pinned
   question uses.
3. `SourcesModal.vue` becomes dark frosted (`bg-zinc-950/70` + `backdrop-blur-xl` in both
   themes, per the intent's "dark frosted glass"), cards opaque, grouped Books then
   Articles while preserving citation order within each group, header combining the
   thread question with stats (total works, kind breakdown, publication date range,
   unique author count). The stats are computed in a new pure helper
   `frontend/src/lib/source-stats.ts` so they are testable.
4. `SourcesButton.vue` gains a `label`/`count`-driven form used by both entry points:
   `View all Sources (N)` for the pinned question and `Cited N works` for the report
   panel; the pill border/icon/uppercase treatment stays.
5. `PinnedQuestion.vue` moves `SourcesButton` **inside** the collapsible body, so the
   collapsed panel shows only the method colour strip.

### Reality check

- `CitedAnswer.vue` is used by `ChatView.vue` (plain chat answers) and twice by
  `ResearchReportMessage.vue`; the `works-read` details appears in all three. Making it
  emit `show-sources` requires both hosts to handle it.
- `SourcesModal.vue` receives `citations`, `open`, and emits `update:open`,
  `open-source`, `open-source-fullscreen` (added in T79).
- `PinnedQuestion.vue`'s comment explicitly defends the button being outside the fold;
  this task reverses that decision, so the comment must be deleted with the move (a
  comment that argues against the shipped behaviour is the bug).
- `source-stats.ts` needs `kindName`/`kindLabel` from `kind-label.ts` and
  `formatDate` from `citation-display.ts`.

### Steps

1. Add failing tests:
   - `frontend/src/lib/source-stats.test.ts` (new): total works, kind breakdown, date
     range (min/max, absent when no dates), unique authors ignoring case and blanks.
   - `frontend/src/components/WorkCard.test.ts` (new): condensed rows, omitted absent
     fields, opaque/narrow/bordered classes, click and Enter open the work, inner
     passage buttons still clickable.
   - `CitedAnswer.test.ts`: `works-read` renders a source-trigger button (no
     `<details>`, no bullet list) and emits `show-sources`.
   - `SourcesModal.test.ts`: Books group precedes Articles, cards are opaque inside a
     frosted modal, header carries the question and the stats line, passage popovers
     still render.
   - `PinnedQuestion.test.ts`: the sources button is inside the collapsible body and
     absent from the collapsed strip.
   → verify: those fail.

2. Implement `source-stats.ts`, `WorkCard.vue`, the `CitedAnswer`/`SourcesButton`
   changes, the modal rebuild and the `PinnedQuestion` move.
   → verify: all new tests pass; `make verify` green.

### Tests to add
- `source-stats.test.ts`, `WorkCard.test.ts` (new)
- `CitedAnswer.test.ts`, `SourcesModal.test.ts`, `PinnedQuestion.test.ts` (extended)
- `ResearchReportMessage.test.ts` / `ChatView*` wiring for `show-sources`

### Commit subjects
1. `V0B F07 T86 S1 Add the narrow cited-work card.`
2. `V0B F07 T86 S2 Open the sources modal from the cited works panel.`
3. `V0B F07 T86 S3 Rebuild the sources modal over frosted glass.`
4. `V0B F07 T86 S4 Record close-out for the cited works cards.`

### Verify commands
- `yarn --cwd frontend vitest run src/components/WorkCard.test.ts src/components/SourcesModal.test.ts src/components/CitedAnswer.test.ts src/components/PinnedQuestion.test.ts src/lib/source-stats.test.ts`
- `yarn --cwd frontend typecheck`
- `make verify`

### Risks / pitfalls
- A card that is itself a `<button>` cannot contain the `[n]` popover `<button>`s; use a
  `role="button"` div and stop propagation on the inner triggers.
- The modal is `reka-ui`'s `Dialog`; `CitationPopover` inside it must keep
  `portal-to="#sources-modal-content"` or it opens invisible under the focus trap.
- Grouping Books above Articles must not renumber the `[n]` markers.
- Moving the pinned button inside the fold removes the thread's only sources route when
  collapsed; the collapsed strip must keep a route (the report panel's own button is one,
  and the method strip stays), so verify the collapsed state still exposes a way in.

### Pause points
- none

### Out of scope
- New citation display helpers or reader navigation.
- The `CitedAnswer` prose/markdown rendering.

## Commits

| S | Subject | SHA |
| --- | ------- | --- |
| 1 | V0B F07 T86 S1 Add the narrow cited-work card. | 31719e28 |
| 2 | V0B F07 T86 S2 Open the sources modal from the cited works panel. | fcf26af6 |
| 3 | V0B F07 T86 S3 Rebuild the sources modal over frosted glass. | 7272a4a9 |
| 4 | V0B F07 T86 S4 Record close-out for the cited works cards. | — |

## Files Modified

- `frontend/src/components/WorkCard.vue` (new), `WorkCard.test.ts` (new)
- `frontend/src/lib/source-stats.ts` (new), `source-stats.test.ts` (new)
- `frontend/src/components/SourcesButton.vue` (`variant`), `CitedAnswer.vue`, `CitedAnswer.test.ts`
- `frontend/src/components/SourcesModal.vue`, `SourcesModal.test.ts`
- `frontend/src/components/PinnedQuestion.vue`, `PinnedQuestion.test.ts`
- `frontend/src/components/ResearchReportMessage.vue`, `frontend/src/views/ChatView.vue`

## Learnings

- A card that is itself clickable and contains the `[n]` popover buttons must be a
  `role="button"` div with the inner triggers' container stopping `click`/`keydown`;
  a real `<button>` cannot legally contain the popover buttons and the inner click
  bubbles to the card.
- `SourcesModal.test.ts` selected passage triggers by `[data-testid="source-work-numbers"] button`;
  the rebuild had to keep that wrapper span around the slot or the existing selectors
  silently found nothing.
- The pinned question's comment argued for keeping the sources button outside the fold;
  reversing a documented decision means deleting the comment in the same diff, or the
  next reader re-litigates it.

## Manual test

1. `cd frontend && corepack yarn dev`, sign in, open a conversation with a completed research report.
2. Click the "Cited N works" button at the top of the report. Success: a dark frosted modal opens, headed by the thread question and a line reading e.g. "7 works · 5 books, 2 articles · 1912–1950 · 6 authors".
3. Success: works appear as narrow bordered opaque cards, Books above Articles, each card showing badge, title, author, publication and date, with its `[n]` passage links.
4. Click a card. Success: the modal closes and the work opens in the right reader panel on the Read tab.
5. Click a `[n]` inside a card. Success: the citation popover opens over the modal without closing it.
6. Collapse the pinned question at the top of the chat. Success: only the method colour strip remains; expanding it shows the question and the "View all Sources (N)" button again.
7. Click "View all Sources (N)" in the pinned question. Success: the same modal opens.
