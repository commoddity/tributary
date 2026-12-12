# T87 — The reader sets the scope before asking

**Status**: Pending
**Feature**: F17
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T86
**Next**: T88
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the reader sets the scope before asking. On a thread with no job yet, a
collapsible **Question scope** panel docks above the composer in the same chrome as the
Modify Plan panel: a chevron, the display-face label, one line of summary when closed,
and the submit control outside the collapsible body. It holds four controls and nothing
else. Once the first job exists the panel is gone and never returns in that thread.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-11 | created | — | Pending | Docked pre-question panel, copy, docs | |

## Requirements

- [ ] The panel renders on a thread with no job, collapsed, labelled **Question scope**.
      It does not render once the thread holds a job, beside the plan checkpoint, or on a
      follow-up.
- [ ] Four controls, each with one sentence:
      - **News outlets** — on by default. "Outlets marked as journalism, which report
        events. This does not separate a paper from an opinion piece. Off drops those
        documents from the library. It does not filter the web."
      - **Kinds** — a pill per kind the facets report, minus `other` and kinds with no
        documents, all on. "What this library may be cited for. Anything filed as other is
        never searched."
      - **Published** — two optional dates. "Limits the library by publication date, and
        the web search when that is on. Leave either blank for no bound on that side."
      - **Search the web** — off by default. "Adds a separate section of findings from the
        open web. Those pages are not treated as news outlets."
- [ ] When every kind pill is off, the news-outlet control is disabled and says it applies
      to the library only, and the submit is disabled until web search is on. The dates
      stay editable.
- [ ] An inverted date range disables the submit and says which bound is wrong, rather
      than letting the create request fail.
- [ ] The collapsed summary reads "Library kinds, news outlets included" while the scope
      is default, and lists only departures once it is not (for example "Books only · news
      outlets excluded · 2010–2020 · web on").
- [ ] The create request the composer sends carries the staged scope, including
      `web_search`. A server refusal is shown against the panel and the question stays in
      the composer.
- [ ] The scope survives a reload only as far as the job does: a reloaded thread with no
      job shows the panel's defaults, which is correct because no server state exists.
- [ ] `docs/src/content/docs/concepts/research.md` gains a **Scope** section with the same
      four sentences, what the report's scope line means, that a producer may omit the
      journalism field, and that the scope is fixed once the question is asked.

## Verification

- `make verify-all` green, including the browser suite.
- UI tests: an empty thread shows the panel collapsed; a thread with a job does not; web
  off with every kind off disables the submit; turning web on enables it and disables the
  news control; the create request body matches the staged scope after editing each
  control.
- A docs test or link check covers the new section if one exists.

## Notes

- Reuse `frontend/src/components/ResearchModifyPlan.vue`'s dock, chevron and grid-row
  expansion rather than a second pattern; the two panels never appear together, so they can
  share the visual language without sharing state.
- Kind pills come from `GET /v1/facets`, which the search view already loads. Do not
  hard-code `article` and `book`: a library that holds reports should offer them.
- The panel deliberately has no publisher picker and no presets. Both were considered and
  deferred; see the intent's Decisions 2 and `planning/FUTURE.md`.
