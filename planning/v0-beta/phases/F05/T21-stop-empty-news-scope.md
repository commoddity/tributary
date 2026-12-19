# T21 — Reject a news-only scope when the corpus has no journalism documents

**Status**: Done
**Feature**: F05
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T20
**Next**: T22
**Layer**: L4
**Behavior change**: yes
**Irreversible**: no

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-19 | planned | Pending | Planned | Execution plan added | |
| 2026-12-19 | completed | InProgress | Done | Empty news scope refused and preview scoped | |

## Description

Path: a reader choosing "News only" on a corpus that holds zero documents marked
`is_journalism = true` is either told the scope cannot find anything before a job is
created, or the scope resolution refuses it (or narrows it to all) rather than
creating a job that spends a plan and then returns zero results on every search. The
UI must also disable the news control entirely when the corpus has zero
journalism-marked documents, because offering "News only" or "Exclude News" against
an empty journalism set guarantees a zero-result scope.

Observed failure (2026-12-17): a `literature-review` job on a question about Ukraine
arming military groups in Africa was created with scope
`kinds: [article], news_mode: only, include_journalism: true`.
`ResolveJobScope` accepted it because the only validation was kind existence, date
range shape, and news_mode enum. The plan drafted 5 sub-questions and 15 queries.
All 15 harvest searches applied `filter_journalism = true` and returned 0 hits
(`trace` entries 409-423 all carry `"returned": 0`), so harvest kept zero evidence
and `writeStep`/`harvestStep` failed the job immediately with `error: no_evidence`
and the user-facing sentence:

> The research found nothing it could cite, so there was no report to write.
> Widening the question, or adding a source, is the way forward.

The job spent only $0.008327 on planning (4,068 input / 1,474 output / 11,379
reasoning tokens) before failing in about 17 seconds. At the time of the failure the
database confirmed `SELECT count(*) FILTER (WHERE is_journalism) FROM documents` was
0 and `SELECT count(*) FILTER (WHERE filter_journalism) FROM chunks` was 0 out of
13,805 chunks. The message blames the question ("found nothing it could cite") and
suggests widening it, when the actual cause is an unsatisfiable scope filter the
reader selected and no UI or server guard warned about.

Status update (2026-12-17, later): the zero-journalism state was a data/ingestion bug,
not a permanent corpus property. The source search exporter now projects
its journalism flag in `GET /export/items`, Tributary's
`backend/corpus/wire.go` `EncodeDocument` now carries `is_journalism` into
`POST /v1/documents`, and the live Tributary database was backfilled with
`scripts/backfill-journalism-filter.sql` (5,966 documents, 27,193 chunks, 27,193
chunk embeddings marked from 8,828 published source ids;
idempotency recheck reported 0 remaining). The live corpus therefore now has
journalism documents. This task remains required as the general guard for any corpus
(including a freshly ingested or filtered corpus) that holds zero journalism-marked
documents, and its tests must exercise zero-journalism corpora explicitly rather than
relying on the old live state.

Secondary inconsistency: the plan card's "Search results" preview (`expectedSources`,
`backend/research/service.go` lines 37-96) builds a `search.SearchRequest` with only
`Query`, `Limit`, `SkipRerank`, and `ProseOnly` — it never copies the job scope's
`Kinds`, `ExcludeNews`, or `NewsOnly` (nor the date bounds). It therefore listed 7
works from the preview (`US, NATO And Russia Continue Tug-of-War Over Ukraine` and
others) that harvest could never read under `news_mode: only`; all 7 preview works
have `is_journalism = false`. The preview promised sources the job's own scope
forbids.

## Root cause (exact code path)

1. `backend/research/job_scope.go` `ResolveJobScope` (lines 29-52) calls
   `resolveKinds`, checks date bounds, and calls `resolveNewsMode`, but never checks
   whether the combination of `news_mode: only` (or `news_mode: exclude` on a
   journalism-only corpus) matches any document. It returns a stored `JobScope` that
   the harvest cannot satisfy.
2. `backend/research/service.go` `ResolveJobScopeRequest` (lines 401-409) has access
   to `s.Facets` / `s.Ground.ListFacets(ctx)`, but `search.Facets` exposes only
   `Kinds` (with document counts), `Topics`, `Sources`, `Dates`, etc. — no
   journalism count (`is_journalism` per kind or total). So even a check inside
   `ResolveJobScope` cannot currently see whether any journalism documents exist.
3. `backend/search/search.go` `storeFilter` copies `NewsOnly` into `store.Filter`
   (`search.go` lines 508-514); `backend/database/store/candidates.go`
   `writeFiltersFor` emits `AND filter_journalism = true` for `NewsOnly`
   (lines 145-147). Because `documents.is_journalism` is false for every row
   (and was never set by ingest), both BM25 and vector queries return zero rows.
4. `backend/research/service.go` `harvestStep` (lines 986-996) sees
   `result.Empty()` and returns `StepResult{Next: Failed, Reason: "no_evidence"}`;
   `backend/research/failure.go` lines 87-89/125-126 map that to the user-facing
   "found nothing it could cite" sentence, which misattributes an empty-scope filter
   to the question itself.
5. The preview path: `backend/research/service.go` `expectedSources`
   (lines 37-96) omits scope fields from its `search.SearchRequest` (lines 56-64),
   and `conversation.go` `planPayload` (lines 206-217) passes only a
   `*SubQuestionScope`, not `job.Scope`. The preview therefore searches the whole
   corpus regardless of the job's stored ceiling.
6. Frontend: `frontend/src/components/ResearchScopePanel.vue` offers "News only" in
   the `<select>` (lines 612-625) with only a book-only `newsDisabled` guard
   (lines 261-266), and `ChatView.vue` sends `newsMode: 'only'` in the create request
   (`ChatView.vue` lines 601-608).

## Requirements

- [x] Scope resolution refuses `news_mode: only` when the corpus holds no documents
  marked `is_journalism = true` (or more precisely, none within the chosen `kinds` /
  date bounds), with a clear, actionable error the API maps to a 4xx `invalid_scope`
  message rather than letting the job be created and fail as `no_evidence`. The live
  corpus now has journalism documents after the 2026-12-17 backfill, so cover the
  zero-journalism refusal with fixtures/fakes rather than the live database.
- [x] Facets (or a small `NewsCount` / `JournalismCount` query and field on
  `search.Facets`) expose how many documents are marked journalism so
  `ResolveJobScopeRequest` can check the scope against the real corpus, not a hardcoded
  guess. Apply the same guard coherently to `news_mode: exclude` when a chosen kind
  has only journalism documents (or document the intended behavior and test it).
- [x] The planner prompt/scope sentence and the plan preview (`expectedSources`) use
  the job's stored scope (`job.Scope`: `Kinds`, `ExcludeNews`, `NewsOnly`,
  publish dates) so the preview cannot list works the harvest will never read. Add
  `NewsOnly`/`ExcludeNews`/`Kinds`/date bounds to `expectedSources`'s
  `search.SearchRequest` (thread `job.Scope` into `planPayload` /
  `expectedSources`; update tests in `scope_test.go` accordingly).
- [x] The frontend scope panel disables or refuses the news control when the corpus
  has zero documents marked `is_journalism = true` (expose the count via facets or
  runtime), resets any staged `only`/`exclude` choice back to `all` when the control
  is disabled, and shows a clear hint explaining why; the UI must not offer a choice
  that guarantees zero results.
- [x] The setup resolver loads the journalism count from facets/runtime at startup and
  passes it to `ResearchScopePanel` (both staging and thread views), so the panel
  can render the disabled state without a separate scope request; frontend tests
  cover zero-journalism, positive-journalism, and the book-only disabled case.
- [x] When a scope legitimately yields zero evidence despite valid corpus content
  (a genuinely absent topic), the failure message must not blame only question
  wording when the scope filter is the cause; at minimum distinguish
  "nothing in this collection is marked as news" / "this scope matched nothing"
  from "the corpus has no relevant passages". Keep existing neutral tests passing.
- [x] Unit tests: `ResolveJobScope` refuses `news_mode: only` with zero journalism
  documents and accepts it when at least one exists; facet count test; preview test
  proving preview requests carry the job scope filters; harvest/engine or service
  test reproducing the observed zero-hit scope and proving the job is refused before
  creation; no paid model calls.
- [x] `make verify` green.

## Verification

- `make verify` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Relevant code and tests

- `backend/research/job_scope.go` — `ResolveJobScope`, `resolveNewsMode`,
  `resolveKinds`.
- `backend/research/service.go` — `ResolveJobScopeRequest`,
  `expectedSources` (lines 37-96), `planScope`.
- `backend/research/conversation.go` — `planPayload` (lines 206-217),
  `planScopeOf`.
- `backend/research/job_scope_test.go` — `TestResolveJobScope*` cases.
- `backend/research/scope_test.go` — preview tests (lines 303-381) and harvest
  scope tests.
- `backend/search/facets.go` — `Facets`, `FacetKind`, `ListFacets`.
- `backend/database/queries/facets.sql` — `FacetKinds`; add a journalism count
  query here and run `make sqlc` if a new query is required (never hand-edit
  `backend/database/sqlc/*`).
- `backend/database/store/candidates.go` — `writeFiltersFor` `NewsOnly` predicate
  (lines 145-147).
- `backend/research/harvest.go` — `HarvestResult.Empty` (line 72), query execution
  (lines 414-482).
- `backend/research/failure.go` — no-evidence sentence (lines 87-89) and
  `FailureCode` (lines 125-126).
- `backend/api/research.go` — `writeScopeErr` (lines 747-766) for the API error
  shape.
- `frontend/src/components/ResearchScopePanel.vue` — news `<select>` and
  `newsDisabled` (lines 261-266, 612-625); add zero-journalism disabling and hint.
- `frontend/src/views/ChatView.vue` — scope request construction (lines 601-608)
  and `loadCorpusCounts` (`facets` fetch, lines 327-345); thread the journalism
  count into the panel.
- `frontend/src/lib/scope-summary.ts` — `newsModeOf`, `scopeSummary`; reset a
  disabled news mode to `all`.
- `frontend/src/lib/api.ts` — `FacetsResponse` (lines 280-296); add the
  journalism count field if the server exposes it there.
- `frontend/src/components/ResearchScopePanel.test.ts` and
  `frontend/src/views/ChatView.test.ts` — tests for zero vs positive journalism
  counts and the disabled state.

## Evidence

- Debug bundle: a captured run bundle (job
  `a40bc77a-4e82-4ccb-9bc9-80e475ba22a0`), state `failed`, error
  `no_evidence`, spend `0.008327`, scope `{kinds: [article], news_mode: only,
  include_journalism: true, range_stated: true}`.
- Trace entries 409-423: all 15 harvest queries under sub-questions sq1-sq5 returned
  `0` (`limit: 6`, `document_ids: null`). Planning trace 406 shows the plan and
  11,379 reasoning tokens; the job stopped at 17:11:34Z, about 6 seconds after the
  harvest started at 17:11:28Z.
- Plan card payload shows `expect` with the 7 works (all `kind: article`) that caused
  the misleading preview; message 3 is the failed `research_progress` turn with the
  "found nothing it could cite" sentence.
- Live database at time of analysis:
  - `documents`: 12,734 total, 12,526 `article`, 0 `is_journalism = true`
    (`SELECT count(*) FILTER (WHERE is_journalism) FROM documents` = 0).
  - `chunks`: 138,005 total, 0 `filter_journalism = true`.
  - The 7 preview works (plus republished duplicates) all have `is_journalism = false`.
- Backfill completed 2026-12-17 (after analysis):
  - `documents`: 5,966 `is_journalism = true` of 12,734 (all under one provider).
  - `chunks`: 27,193 `filter_journalism = true` of 138,005.
  - `chunk_embeddings`: 27,193 `filter_journalism = true` of 138,005.
  - Script dry run over 8,828 marked ids reported 5,966 documents, 27,193 chunks,
    27,193 embeddings; apply reported the same and committed; re-running the dry run
    reported 0 to mark.
- The failure sentence is generated by `backend/research/failure.go` lines 87-89
  (sentence) and 125-126 (code `no_evidence`).

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F05 T21 S1 Record the operating files and phase stubs. | e7cf391b |
| S2 | V0B F05 T21 S2 Expose the journalism count in facets. | 2d314c5d |
| S3 | V0B F05 T21 S3 Refuse unsatisfiable news scopes and scope the preview. | 3e89a5b4 |
| S5 | V0B F05 T21 S5 Name an empty news scope in the failure message. | 51b3bc62 |

## Verification

- `make verify` green (golangci-lint clean, comments clean, tests, web lint/build, go build).
- Definition of done: `planning/checklists/definition-of-done.md`.
- Added tests: `TestResolveJobScopeRefusesNewsOnlyWithoutJournalism`, `TestResolveJobScopeAcceptsNewsOnlyWithJournalism`, `TestResolveJobScopeRefusesExcludeWhenOnlyJournalism`, `TestResolveJobScopeAllowsExcludeWhenSomeNonJournalismRemains`, `TestThePreviewCarriesTheJobScope`, `TestFacetsCountJournalism`; frontend `ResearchScopePanel.test.ts` zero/positive journalism cases; updated `TestFacets` counts shape and ChatView/SearchView facets fixtures.
- Security: not applicable (no untrusted input beyond validated scope strings, auth, or secrets).
- Observability: new `invalid_scope` API messages and `no_evidence_news_scope`/`no_evidence_exclude_news` failure reasons mapping to `no_evidence`.

## Learnings

Facets now carry the journalism tally so scope resolution can check the real corpus; the preview now carries the job scope filters so it lists only works harvest can read.

## Manual test

1. On a corpus with journalism documents, open Research setup and confirm the News outlets control is enabled and `GET /v1/facets` reports `counts.journalism > 0`.
2. With zero journalism documents (fresh or filtered corpus), confirm the control is disabled with the hint, any staged `only`/`exclude` resets to `all`, and `POST /v1/research` with `news_mode: only` returns 400 `invalid_scope`.

## Relevant code and tests

- `backend/database/queries/facets.sql` — `CountJournalismDocuments`.
- `backend/database/store/facets.go` — `CountJournalismDocuments`.
- `backend/search/facets.go` — `FacetCounts.Journalism`, `ListFacets`.
- `backend/api/facets.go` — `countsJSON.Journalism`.
- `backend/research/job_scope.go` — `checkNewsAgainstCorpus`.
- `backend/research/errors.go` — `ErrScopeNoJournalism`, `ErrScopeOnlyJournalism`.
- `backend/research/service.go` — `expectedSources`, `harvestStep`.
- `backend/research/conversation.go` — `planPayload`.
- `backend/research/failure.go` — scope-aware `no_evidence` sentences.
- `frontend/src/components/ResearchScopePanel.vue`, `frontend/src/views/ChatView.vue`, `frontend/src/lib/api.ts`.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-19
**Codebase snapshot:** F05 T20 complete on main lineage plus `v0b-F05-T20-stop-rewrite-loop`
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F05 (stage-local id)
**Task:** T21
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- Goal: refuse `news_mode: only` (and exclude when the chosen kinds hold only journalism) before a job exists when the corpus has no journalism documents; expose the journalism count via `GET /v1/facets`; make the plan preview search under the job scope; disable the news control in the UI when the count is zero.
- Files: `backend/search/facets.go`, `backend/database/queries/facets.sql` (+ `make sqlc`), `backend/api/facets.go`, `backend/research/job_scope.go`, `backend/research/errors.go`, `backend/research/service.go` (`expectedSources`, `planPayload`), `backend/research/conversation.go`, `backend/research/failure.go`, `backend/openapi.yaml`, frontend `api.ts`, `ResearchScopePanel.vue`, `ChatView.vue`, `scope-summary.ts`.
- Invariants: no paid API in tests; add `NewsCount int64` to `search.FacetCounts` populated from a new `CountJournalismDocuments` query; `ResolveJobScope` returns new `ErrScopeNoJournalism` when `news_mode: only` and the facet count is 0, and refuses exclude when the chosen kinds hold only journalism; preview carries `Kinds`, `ExcludeNews`, `NewsOnly`, `PublishedAfter`, `PublishedBefore`.

### Steps
1. Add failing tests: `job_scope_test.go` cases for zero-journalism refusal and positive acceptance; `scope_test.go` preview request asserts scope fields; facet test for `Counts.News`; frontend tests for zero-journalism disabling news control and resetting to `all` → verify: tests fail for the intended reason.
2. Add the `CountJournalismDocuments` query, run `make sqlc`, extend `search.Facets.Counts.News`, implement `ResolveJobScope` news guards and `ErrScopeNoJournalism`, wire `expectedSources` to take `job.Scope`, update `planPayload` → verify: Go tests pass.
3. Expose `news` count in `GET /v1/facets` and frontend `FacetsResponse`; disable news options when `news === 0`, reset staged mode to `all`, show hint; update `ChatView` to pass the count → verify: frontend tests pass.
4. Distinguish a zero-scope `no_evidence` failure sentence in `failure.go`; update `backend/openapi.yaml` and `docs/src/content/docs/concepts/research.md` → verify: `make verify` green.

### Tests to add
- `TestResolveJobScopeRefusesNewsOnlyWithoutJournalism`, `TestResolveJobScopeAcceptsNewsOnlyWithJournalism`, `TestResolveJobScopeRefusesExcludeWhenOnlyJournalism`.
- `TestPreviewCarriesTheJobScope`, facet `Counts.News` test.
- `ResearchScopePanel.test.ts` zero/positive journalism and book-only cases.

### Commit subjects
1. `V0B F05 T21 S2 Expose the journalism count in facets.`
2. `V0B F05 T21 S3 Refuse unsatisfiable news scopes and scope the preview.`
3. `V0B F05 T21 S4 Disable the news control when no journalism exists.`
4. `V0B F05 T21 S5 Name an empty news scope in the failure message.`

### Verify commands
- `make verify`

### Risks / pitfalls
- `make sqlc` must be run after editing `facets.sql`; never hand-edit generated files.
- Frontend tests use vitest; keep news count optional for API compatibility.
- Simple-retrieval scope builds its own request; confirm it already carries news fields.

### Pause points
- none

### Out of scope
- Changing the scope wire enum, adding a new news mode, or paid eval runs.

## Notes

- Do not invent a paid model test; exercise `ResolveJobScope`, `expectedSources`,
  `writeFiltersFor`, and the service preview with fakes and a local integration
  test only where the database is available.
- Follow the stage task-numbering rule: this file stays
  `phases/F05/stop-empty-news-scope.md` with ``
  placeholders until `/setup-tasks` or the feature task sequence assigns the next
  global F05 task number; do not reuse or renumber existing F05 tasks.
- If `news_mode: only` is kept as a valid future feature, the cleanest contract is:
  the API resolves the scope against real facet counts and refuses a mode that can
  match zero documents; the UI hides or disables it when the count is zero. Update
  `openapi.yaml` scope descriptions if a new refusal code is introduced.
