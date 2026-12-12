# T65 — The job stores and applies its scope

**Status**: Pending
**Feature**: F11
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T64
**Next**: T66
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a scoped create changes the report. A create request may carry the three parts of a
question's scope the library can honour — news outlets included or not, an allow-list of
kinds, and two publication-date bounds — and the job stores them. Every search the harvest
makes reads the stored scope, so what the reader chose before planning is what the report
read.

An omitted scope resolves at start to the default and is stored resolved. That is what
keeps a follow-up identical to its parent when the corpus grows between the two.

The fourth part of a scope, the web leg, is F14's and arrives later. This task leaves the
column absent and the code paths unaware of it, so F14 adds a field rather than changing
one.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-11 | created | — | Pending | Job columns, create validation, harvest filters, report line | |
| 2026-12-12 | reality-checked | Pending | Pending | Web leg moved to F14; scope sentence gains the method; requirement check moved here from the plan | |
| 2026-12-12 | renumbered | Pending | Pending | Was T86 under F17; now T65 under the merged F11 | |

## Requirements

- [ ] Migration adds `research_jobs.include_journalism boolean NOT NULL DEFAULT true`,
      `kinds text[]` (resolved for new jobs), `published_after` and `published_before`
      (`timestamptz`, nullable), and `range_stated boolean NOT NULL DEFAULT true`.
      `range_stated` records whether the reader answered the date question: a job whose
      method required a range and whose reader chose **All time** stores null bounds and
      `range_stated = true`, so silence and consent are distinguishable.
- [ ] The create request accepts the scope. An omitted kind list resolves to every kind the
      library holds except `other`, and that resolution is stored. The request also accepts
      `focus_works` and `focus_only` for a **first** question, which it silently drops today.
- [ ] The create is refused, with a reason the panel can show, when the resolved kind list is
      empty; when a kind is `other`, unknown, or repeated; when `published_after` is after
      `published_before`; when a date is not a valid timestamp; when the chosen method's
      declared requirements are unmet (fewer works than it needs, or no stated range when it
      requires one). A refused request stores nothing.
- [ ] The same requirement check runs again in `Plan.Validate`, because the planner can drop a
      work the reader picked. One declaration, checked at create and at plan.
- [ ] A follow-up copies the parent's stored scope, including kinds, news, dates, works and
      `range_stated`.
- [ ] The planner prompt receives one sentence describing the scope and the method, so it does
      not plan for material the harvest will not search.
- [ ] Every corpus search the job makes carries the stored kinds, dates, and news filter.
- [ ] The stored report carries one provenance sentence, **method first**, and the Markdown,
      print and EPUB exports print it: "Compared *A* and *B*; books and articles only; news
      outlets excluded; 2010–2020." A job that excluded news outlets says so even when no
      document is marked `true`.
- [ ] A job created before this task, with no stored scope, behaves as the default: every held
      kind except `other`, news included, no dates, and the default method. `range_stated`
      defaults true, so an old job is never refused for a range it could not have set.

## Verification

- `make verify` green, plus `make test-integration` for the columns and the create path.
- Tests: the default kind list excludes `other`; news-off drops only `true` rows from the
  harvest's searches; dates bound corpus hits; a follow-up's stored scope equals its parent's;
  an empty kind list is refused and stores nothing; an inverted date range is refused; a
  `compare-sources` create with one work is refused and with two is accepted; a
  `build-a-timeline` create with `range_stated` false is refused.
- A report and each of its three exports contain the same provenance sentence.

## Notes

- The planner needs the sentence, not the filters: a model told "this library holds books and
  articles, news is excluded, the period is 2010–2020" asks questions in that vocabulary, while
  a model told nothing about a narrowed corpus writes sub-questions the harvest cannot fill.
- Keep the report line a statement of what was asked. Do not count dropped documents: the
  number invites reading coverage into a filter, and an unmarked library would make it read as
  a no-op.
- The lattice these columns implement: the job scope is a ceiling nothing downstream may
  widen; a reader instruction narrows inside it, and may narrow to one work; an added work is
  searched in addition; a planner-named narrow needs two or more works. `focus_only` is the
  reader-instruction case, which is why it may narrow and why treating it as "added" would
  reproduce the defect `TestAReaderAddedWorkDoesNotNarrowTheCorpus` reproduces.

## Reality notes

- `SearchRequest` already carries `Kinds`, `PublishedAfter`, `PublishedBefore` and
  `DocumentIDs` (`backend/search/filters.go:60`), so none of these columns needs a new search
  field.
- `POST /v1/research` decodes `focus_works` and `focus_only` (`backend/api/research.go:297`) and
  forwards them only to `StartFollowUp`. `Start` passes `nil, false` (`service.go:290`), so on a
  first question both are dropped without an error. This task is where that is fixed, because
  it is the task that first sends them.
- `research_jobs` is created in `00008_research_jobs.sql`; the new columns arrive as a new
  migration, never an edit to that file.
- T64 shipped the search side: `search.SearchRequest.ExcludeNews` and `store.Filter.ExcludeNews`
  exist and the predicate is in both query branches. This task stores the reader's positive
  choice (`include_journalism`, default `true`) on the job and flips it into `ExcludeNews` at the
  search boundary, so the column's zero value never means "exclude". The newest migration is now
  `00019_journalism.sql`, so this task adds `00020`.
