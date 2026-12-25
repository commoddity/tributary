# T86 — Cited works panel cards

**Status**: Pending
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
stats header summary, and is opened from both "View all Sources" and "Cited N works".

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-24 | created | — | Pending | stub from the confirmed F07 intent | |

## Requirements

- [ ] Extract one shared narrow bordered work card component (condensed Item Header:
      type badge, title, author, publication, date; absent fields omitted, no reserved
      space) and use it in both the report's `Cited N works` panel and the Sources
      modal; the whole card is clickable/keyboard-accessible and opens the work in the
      right-side reader panel via the existing `openSource`/reader route path.
- [ ] `frontend/src/components/CitedAnswer.vue` replaces its plain bullet list in
      `[data-testid="works-read"]` with the shared cards from the grouped works
      (`citedWorks`), keeping the collapsed-by-default `Cited N works` summary,
      singular/plural count and grouping/dedup behavior; making the summary (or a
      button beside it) open the shared Sources modal instead of expanding inline.
- [ ] `frontend/src/components/SourcesModal.vue` becomes a dark frosted-glass modal
      with fully opaque work cards (space around and between cards stays frosted
      glass), grouped Books at the top and Articles below while preserving citation
      order and each work's `[n]` `CitationPopover` passage triggers; clicking a card
      opens the work in the reader.
- [ ] The modal header combines the thread question/topic title line with a stats
      summary: total works, kind breakdown, publication date range and unique author
      count.
- [ ] The `View all Sources` button continues to open the same modal from the pinned
      question; absent fields and missing `document_id` are handled gracefully.
- [ ] Component tests cover the shared card, condensed metadata rows and omitted
      fields, narrow bordered opaque styling over the frosted modal, Books/Articles
      grouping, passage popovers, click-to-open reader, modal header summary, and
      `Cited N works` opening the modal; `make verify-all` green.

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
