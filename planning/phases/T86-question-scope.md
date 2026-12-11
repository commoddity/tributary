# T86 — A scoped job applies its scope

**Status**: Pending
**Feature**: F17
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T85
**Next**: T87
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a scoped create changes the report. A create request may carry the four parts of a
question's scope — news outlets included or not, an allow-list of kinds, two date bounds,
and F16's web-search enable — and the job stores them. Every search the harvest makes
reads the stored scope, so what the reader chose before planning is what the report read.

An omitted scope resolves at start to the default and is stored resolved. That is what
keeps a follow-up identical to its parent when the corpus grows between the two.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-11 | created | — | Pending | Job columns, create validation, harvest filters, report line | |

## Requirements

- [ ] Migration adds `research_jobs.include_journalism boolean NOT NULL DEFAULT true`,
      `kinds text[]` (resolved for new jobs), `published_after` and `published_before`
      (`timestamptz`, nullable). `web_search` is F16's column; this task reads it and does
      not add a second one.
- [ ] The create request accepts the scope. An omitted kind list resolves to every kind
      the library holds except `other`, and that resolution is stored. The request also
      accepts F16's `web_search`.
- [ ] The create is refused, with a reason the panel can show, when the resolved kind list
      is empty and web search is off; when a kind is `other`, unknown, or repeated; when
      `published_after` is after `published_before`; and when a date is not a valid
      timestamp. A refused request stores nothing.
- [ ] A follow-up copies the parent's stored scope, including `web_search`, kinds and
      news.
- [ ] The planner prompt receives one sentence describing the scope, so it does not plan
      for material the harvest will not search.
- [ ] Every corpus search the job makes carries the stored kinds, dates, and news filter.
      When web search is on, the web query carries `after:` and `before:` for the set
      bounds; the news filter is never applied to the web leg.
- [ ] The stored report carries one scope sentence, and the Markdown, print and EPUB
      exports print it. A web-only job says the library was not searched. A job that
      excluded news outlets says so even when no document is marked `true`.
- [ ] A job created before this task, with no stored scope, behaves as the default: every
      held kind except `other`, news included, no dates, and F16's `web_search` value.

## Verification

- `make verify` green, plus `make test-integration` for the columns and the create path.
- Tests: the default kind list excludes `other`; news-off drops only `true` rows from the
  harvest's searches; dates bound corpus hits; the web query carries `after:`/`before:`
  exactly when the bounds are set; a follow-up's stored scope equals its parent's; an
  empty kind list with web off is refused and stores nothing; an inverted date range is
  refused.
- A report and each of its three exports contain the same scope sentence.

## Notes

- The planner needs the sentence, not the filters: a model told "this library holds books
  and articles, news is excluded, the period is 2010–2020" asks questions in that
  vocabulary, while a model told nothing about a narrowed corpus writes sub-questions the
  harvest cannot fill.
- The web leg's date operators are F16's query surface; this task only decides what to put
  in them. Assert against a fake endpoint, never the real one.
- Keep the report line a statement of what was asked. Do not count dropped documents: the
  number invites reading coverage into a filter, and an unmarked library would make it
  read as a no-op.
