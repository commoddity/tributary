# T65 — The job stores and applies its scope

**Status**: Done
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
| 2026-12-12 | started | Planned | InProgress | The scope resolves, stores, filters, and reaches the planner and the report | |
| 2026-12-12 | completed | InProgress | Done | Eight slices; the method-requirement check deferred to T66 as the plan recorded | |

## Requirements

- [x] Migration adds `research_jobs.include_journalism boolean NOT NULL DEFAULT true`,
      `kinds text[]` (resolved for new jobs), `published_after` and `published_before`
      (`timestamptz`, nullable), and `range_stated boolean NOT NULL DEFAULT true`.
      `range_stated` records whether the reader answered the date question: a job whose
      method required a range and whose reader chose **All time** stores null bounds and
      `range_stated = true`, so silence and consent are distinguishable.
- [x] The create request accepts the scope. An omitted kind list resolves to every kind the
      library holds except `other`, and that resolution is stored. The request also accepts
      `focus_works` and `focus_only` for a **first** question, which it silently drops today.
- [x] The create is refused, with a reason the panel can show, when the resolved kind list is
      empty; when a kind is `other`, unknown, or repeated; when `published_after` is after
      `published_before`; when a date is not a valid timestamp; when a `published_at` bound
      arrives with `range_stated` false. A refused request stores nothing.
- [x] The method-requirement check (fewer works than the method needs, no stated range when it
      requires one) is **not** in this task: it needs T66's front-matter declaration, which does
      not exist yet. T65 stores the columns and the create fields a requirement will read;
      T66 adds the check at create and at plan. See the binding choice in the execution plan.
- [x] A follow-up copies the parent's stored scope, including kinds, news, dates, works and
      `range_stated`.
- [x] The planner prompt receives one sentence describing the scope and the method, so it does
      not plan for material the harvest will not search.
- [x] Every corpus search the job makes carries the stored kinds, dates, and news filter.
- [x] The stored report carries one provenance sentence, **method first**, and the Markdown,
      print and EPUB exports print it: "Compared *A* and *B*; books and articles only; news
      outlets excluded; 2010–2020." A job that excluded news outlets says so even when no
      document is marked `true`.
- [x] A job created before this task, with no stored scope, behaves as the default: every held
      kind except `other`, news included, no dates, and the default method. `range_stated`
      defaults true, so an old job is never refused for a range it could not have set.

## Verification

- `make verify` green, plus `make test-integration` for the columns and the create path.
- Tests: the default kind list excludes `other`; news-off drops only `true` rows from the
  harvest's searches; dates bound corpus hits; a follow-up's stored scope equals its parent's;
  an empty kind list is refused and stores nothing; an inverted date range is refused; a first
  question carrying `focus_works` reaches the job rather than being dropped.
- A report and each of its three exports contain the same provenance sentence.

### Results

| Gate | Result |
| --- | --- |
| `make verify` | green on the close-out commit |
| `make test-integration` (`database/store`) | green: the scope round trip, the defaults, and the parent copy |
| Failing test before the fix | `TestResolveJobScope*`, `TestHarvestCarriesTheStoredScope` and `TestEveryExportCarriesTheSameScopeLine` each failed first for the intended reason |
| Non-vacuity | replacing `parent.Scope` with `store.DefaultScope()` makes the follow-up test fail; removing the filter fields from the harvest search makes the harvest test fail |
| `make sqlc` | idempotent |

Two of the plan's criteria are covered differently than it proposed, and the difference is
recorded rather than silently dropped:

- **The follow-up copy is a test on the service, not on the store.** The store test would have
  had to perform the copy itself, which is not where it lives; `TestAFollowUpKeepsItsParentsScope`
  drives the real `StartFollowUp` path instead.
- **The method-requirement check is T66's**, as the plan's binding choice says. T65 stores and
  applies the scope; T66 adds the declaration and checks it at create and at plan.

### Definition of done

- Correctness: acceptance criteria met; behaviour exercised against the local DB; every
  behaviour change has a test that failed first.
- Security: `include_journalism` is a pointer at the boundary so an omitted field cannot be read
  as an exclusion, and every scope value reaches SQL as a parameter. No new endpoint.
- Observability: Nothing to observe — the scope adds no new path. A refused scope is an info
  line through `writeScopeErr`'s siblings and carries no filter value.
- Public interface: the create body gains five optional fields; an existing caller sends none and
  is unaffected. `GET /v1/research/methods` is unchanged.
- Docs: `research.md` states the scope, the resolution and the follow-up copy; `schema.md` was
  regenerated by `make sqlc`.
- No irreversible step. The migration only adds columns with defaults.

## Learnings

The work was mostly plumbing once the shape was known, and the shape came from one question: is
a scope a *parameter of creating a job* or a *fact about a job*? Threading it as a parameter
touched `Backend.Create`, `Engine.Create`, `Service.start` and twenty test call sites before a
single test could run; writing it as a fact through a setter touched three. The repo had already
answered that question — `SetResearchFocusOnly` exists for exactly this reason — and following
the existing answer was cheaper than improving on it.

**A bool at an API boundary needs a pointer, twice.** `include_journalism` and `range_stated` both
default to true, so both had to be `*bool`: a plain bool cannot tell "the caller omitted this"
from "the caller said false", and reading omitted as false would have excluded news from every
default question and refused every job for a range it could not have set. The first draft of the
resolver used plain bools and the test caught it in one run — which is the argument for writing
the default-scope test before the implementation, not after.

**A stored resolution beats a re-resolution.** The follow-up path copies the parent's `kinds`
array rather than resolving it again, so a corpus that gained a new kind between the two runs does
not quietly widen the child. That is the difference between "the reader's job read this" and "a
job like the reader's would read this today", and only the first is a scope.

**A scope sentence in a prompt must say nothing when nothing was narrowed.** The planner already
receives a corpus inventory; adding "kinds book, article" to a default job would have been noise
that changes the prompt for every existing caller. `scopeSentence` returns an empty string for a
default scope, so the default prompt is byte-identical to before this task.

Dialectic: no new class. The zero-value lesson is a design decision recorded in the task's own
plan, and the fingerprint and index-column lessons this task touched are already bullets in
`corpus-import.mdc` and `paradedb.mdc`.

## Manual test

1. Start the local stack with the database.

   ```bash
   make dev-up
   ```

   Success: `curl -s http://127.0.0.1:8080/readyz` reports `"status":"ok"`.

2. Create a question with a narrowed scope.

   ```bash
   curl -s -X POST http://127.0.0.1:8080/v1/research \
     -H "Authorization: Bearer $TOKEN" -H 'content-type: application/json' \
     -d '{"question":"How did the term change?","kinds":["book"],"include_journalism":false}' | jq '{state,method}'
   ```

   Success: `state` is `awaiting_review` and the request is accepted.

3. Ask for a scope the harvest could not search.

   ```bash
   curl -s -X POST http://127.0.0.1:8080/v1/research \
     -H "Authorization: Bearer $TOKEN" -H 'content-type: application/json' \
     -d '{"question":"q","kinds":[]}' | jq '{error,message}'
   ```

   Success: HTTP 400, `error` is `invalid_scope`, and the message says to choose at least one kind.
   No job is created.

4. Read the report of the first job and check the scope line.

   Success: the report opens with a sentence naming the method, the kinds and the news choice —
   "Surveyed the range of positions the corpus holds; book only; news outlets excluded." — and the
   Markdown, print page and EPUB exports carry the same sentence.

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
- The job row is created through `InsertResearchJob` (`backend/database/queries/research.sql:7`)
  and read into `db.ResearchJob` (`models.go:200`); `Store.CreateResearchJob`
  (`store/research.go:73`) is the one construction path, and `FocusWorks`/`FocusOnly` are already
  columns on it (migration `00015` and `00016`).
- `report.Report.Method` (`report/report.go:122`) already exists and is printed in no format.
  `Report.Preamble` (`:88`) is the one place a leading sentence is composed, and every exporter
  renders the same `Report`, so the provenance line belongs beside the preamble rather than in
  three renderers.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-12
**Codebase snapshot:** `c4e9b9a` on `T65-question-scope`
**Feature:** F11
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Six things land here, and they are one capability: **a job remembers what it was allowed to
read, and every later stage reads that**. The stored scope is a ceiling — the harvest may narrow
inside it and must never widen it, the planner is told it in one sentence so it does not plan
for material it cannot see, and the report states it.

**Binding choice — the method-requirement check moves to T66.** The stub's requirement says a
create is refused when "the chosen method's declared requirements are unmet". That needs T66's
front-matter declaration, which does not exist yet, and T65 may not invent it. So T65 stores
`focus_works` on a first question and validates only what it can see: kinds, dates, and the
`range_stated` consistency. T66 adds the method check at create and at plan, on the same
declaration it builds. The stub's requirement list and Verification section have been amended
to say this.

**Binding choice — the columns are positive and the filter is negative.** `include_journalism
boolean NOT NULL DEFAULT true` on the job; `ExcludeNews` at the search boundary is
`!includeJournalism`. A column whose default excluded news would silently narrow every job
created before this task.

**Binding choice — `kinds` is resolved and stored, never left empty.** An omitted list resolves
at start to every kind the facets report except `other`, and that resolved array is written to
the row. A follow-up copies the array rather than re-resolving it, so the corpus growing between
the two does not widen the child.

Key files:
- `backend/database/migrations/00020_scope.sql` (new)
- `backend/database/queries/research.sql` (insert, and the follow-up copy)
- `backend/database/store/research.go`, `backend/database/sqlc/` (generated)
- `backend/research/service.go` (create path, scope resolution), `planner.go` (the sentence)
- `backend/research/harvest.go` (the filters every search carries)
- `backend/api/research.go` (create body, refusal codes)
- `backend/report/report.go` (the provenance line), `backend/research/write.go` (set it)
- `backend/openapi.yaml`, `docs/src/content/docs/concepts/research.md`

Invariants: migrations are goose SQL and `make sqlc` output is never hand-edited
(`database.mdc`); a search filter must be an index column to push down (`paradedb.mdc`); the
report line states what was asked, never what was measured.

### Steps

1. **Failing integration test for the columns.** Add to
   `backend/database/store/scope_integration_test.go` (`//go:build integration`): creating a job
   with kinds, dates and news-off round-trips every field; an omitted scope stores the resolved
   defaults; a follow-up copies its parent's scope. → verify: `make test-integration` fails
   because the columns do not exist.
2. **Migration `00020_scope.sql`.** Add `include_journalism boolean NOT NULL DEFAULT true`,
   `kinds text[] NOT NULL DEFAULT '{}'`, `published_after`/`published_before` (`timestamptz`,
   nullable) and `range_stated boolean NOT NULL DEFAULT true` to `research_jobs`. Down drops
   them. → verify: `make migrate` on the local DB, then `\d research_jobs` lists all five.
3. **Queries and generated code.** Add the five fields to `InsertResearchJob` and to the
   follow-up insert; run `make sqlc`. → verify: a second `make sqlc` produces no diff and
   `go -C backend build ./...` succeeds.
4. **Wire `Store.CreateResearchJob`.** Take a scope value rather than five arguments (the call
   already has seven positional parameters), set the fields, and map them on every read path —
   grep the new field names in `backend/database/store` as `database.mdc` requires. → verify:
   step 1's test passes.
5. **Failing create-validation tests.** In `backend/research/service_test.go`: an empty resolved
   kind list is refused; `other` in the list is refused; an inverted date range is refused; a
   `published_at` bound with `range_stated` false is refused; and none of them creates a row.
   → verify: the tests fail because no validation exists.
6. **Implement the resolution and validation.** A `Scope` type in `backend/research/scope.go`
   that resolves an omitted kind list from the facets, refuses the four invalid shapes with a
   typed error the API can map, and carries `include_journalism`/`range_stated`. → verify: step
   5 passes.
7. **Forward `focus_works` on a first question.** `POST /v1/research` already decodes it; pass it
   through `Start` instead of `nil`. → verify: a test asserts a first question's job row carries
   the works, where today it is empty.
8. **Failing harvest-filter test.** An integration test that a job with news excluded, a kind
   allow-list and a date range produces searches carrying exactly those values. → verify: it
   fails because `harvest` does not read the scope.
9. **Apply the scope in the harvest.** Every `SearchRequest` the harvest builds takes the job's
   kinds, dates and `ExcludeNews`. → verify: step 8 passes.
10. **The planner sentence.** One line in the draft prompt naming the kinds, the news choice, the
    dates and the method. → verify: a test asserts the prompt contains it and that a
    default-scope prompt does not claim a narrowing.
11. **The provenance line.** `Report` gains a scope description, `write.go` sets it, and
    `Markdown`, the print page and the EPUB all render it (they share `Report`, so the work is in
    `Preamble`/`Heading`). → verify: a test asserts the same sentence in all three exports.
12. **API surface.** Add the scope fields to the create body, map the validation errors to a
    400 with a code the panel can show, and update `backend/openapi.yaml`. → verify:
    `TestRoutesMatchSpec` and a handler test green.

### Tests to add

- `backend/database/store/scope_integration_test.go`: round trip, defaults resolved, follow-up
  copies.
- `backend/research/scope_test.go`: resolution and the four refusals (table-driven).
- `backend/research/service_test.go`: a first question keeps its `focus_works`.
- `backend/research/harvest_scope_test.go` (integration): the searches carry the stored filters.
- `backend/research/planner_test.go`: the sentence reaches the prompt.
- `backend/report/report_test.go`: the provenance line in all three renderings.

### Commit subjects

1. `F11 T65 S1 Record the question scope plan.`
2. `F11 T65 S2 Store a job's scope on its row.`
3. `F11 T65 S3 Resolve and validate a create's scope.`
4. `F11 T65 S4 Keep the works a first question names.`
5. `F11 T65 S5 Apply the stored scope to every harvest search.`
6. `F11 T65 S6 Tell the planner what the job may read.`
7. `F11 T65 S7 State the scope on the report and its exports.`
8. `F11 T65 S8 Accept a scope on the create request.`

### Verify commands

- `go -C backend test ./research/ ./report/ ./database/store/ -count=1`
- `make verify`
- `make test-integration`

### Risks / pitfalls

- The migration defaults matter more than the columns: `include_journalism DEFAULT true` and
  `range_stated DEFAULT true` are what keep a pre-existing job behaving as it did. A default of
  `false` on either silently changes every old job's behaviour.
- `kinds` as `text[] NOT NULL DEFAULT '{}'` means an empty array is a legal stored value, so the
  "empty is refused" rule lives in the resolver, not in a constraint. Do not add a CHECK that
  makes the default illegal.
- The follow-up path copies the parent's scope; do not re-resolve it, or a corpus that grew
  between the two runs widens the child.
- `Store.CreateResearchJob` already takes seven positional parameters. Adding five more is the
  point at which it takes a struct; do not add five arguments.
- The provenance line must render in the EPUB too. `backend/report/epub.go` builds XHTML from the
  same `Report`, so if the line goes in `Preamble`, all three get it; if it goes in a renderer,
  two of them will not.

### Pause points

- none. The migration only adds columns with defaults; nothing is dropped or rewritten.

### Out of scope

- The method-requirement check at create and plan (T66).
- The panel and its controls (T70, T71).
- The web leg and its column (F14).
- Per-line pins and constraint chips (T69).

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Record the question scope plan. | `867f823` |
| S2 | Store a job's scope on its row. | `512eea9` |
| S3 | Resolve and validate a create's scope. | `d897fbb` |
| S4 | Accept a scope and the reader's works on a first question. | `ec28eb8` |
| S5 | Apply the stored scope to every harvest search. | `533914b` |
| S6 | Tell the planner what the job may read. | `9f0edf8` |
| S7 | State the scope on the report and its exports. | `ccd533b` |
| S8 | Carry a follow-up's scope from its parent. | `7bedd75` |
| S9 | Record close-out for the question scope. | — |

S2 departs from the plan's original shape in one way worth recording: rather than threading a
`JobScope` argument through `Backend.Create`, `Engine.Create`, `Service.start` and twenty test
call sites, the columns are written by a `SetResearchScope` setter after insert, the same way
`SetResearchFocusOnly` already works. The scope is a fact about a job, not a parameter of
creating one, and the setter keeps the create signature stable.

S4 and S8 folded two plan slices: the create body and the follow-up inheritance both exist to
carry a scope the resolver produced, so they shipped with the surfacing rather than as separate
API-only commits.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Files Modified

- `backend/database/migrations/00020_scope.sql`
- `backend/database/queries/research.sql`, `backend/database/sqlc/{models,querier,research.sql}.go`
- `backend/database/store/research.go`, `backend/database/store/scope_integration_test.go`
- `docs/src/content/docs/reference/schema.md`
