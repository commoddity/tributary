# T89 — Simple-retrieval follow-up search repair

**Status**: Done
**Feature**: F07
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T88
**Next**: T87
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a simple-retrieval follow-up on a staged open question (for example "The
evidence does not provide experimental or controlled evidence isolating framing
effects from prior beliefs and other wartime cues.") returned "The corpus does not
cover this question." after one search. `retrieveSimpleCandidates` sent
`job.Question` verbatim — including the frontend's `Please address these open
questions:` / `Resolve these disagreements from the earlier report:` boilerplate —
as the single BM25+vector query, ignored the parent report's cited works for search
(they reached only the judge and writer prompts), never retried after a judge-empty
result, and wrote the flat not-covered sentence without recording what was searched.

This task repairs simple-retrieval search: clean the staged boilerplate, rewrite
questions into focused queries, anchor follow-ups on the parent report's cited works,
retry a bounded number of times before concluding nothing answers, and record the
search trail so a no-answer report is phrased from what was actually tried. The trail
shape is the foundation v1 F01's web leg extends. It also fixes the simple-retrieval
output rigidity seen in the same review: every work entry rendered as exactly two
sentences whose two sentences both repeated the identical `[N]` marker because the
writer only received one passage per work and the prompt/output shape rewarded a
uniform template. Explanations must vary in sentence count with the work's relevance
and evidence, and must not show the same citation twice across consecutive sentences —
one passage is cited once, or distinct sentences cite distinct passages from the work.
No web search or egress is added.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-25 | created | — | Pending | stub from the amended F07 intent | |
| 2026-12-26 | planned | Pending | Planned | execution plan for cleaning, rewrite, trail, retries and citation shape | |
| 2026-12-26 | started | Planned | InProgress | executing the plan | |
| 2026-12-26 | completed | InProgress | Done | verify green; cleaned/rewritten queries, parent anchor, bounded retries, search trail, distinct passages | |

## Requirements

- [x] Strip the UI staging boilerplate (`Please address these open questions:\n- …`
  and `Resolve these disagreements from the earlier report:\n- …` blocks) before
  building any search query while keeping `job.Question` intact for the judge/writer
  prompts (`simpleContinuationBlock`) and the report's `Question`.
- [x] Add a query-rewrite step for simple retrieval (utility model, no thinking, low
  temperature, extractive): turn the cleaned question — first ask or follow-up — into
  2–3 focused search queries that approach the topic differently, deterministic in
  tests (focused fake model), never putting conversational framing or "does not
  provide" negation phrasing into the query.
- [x] For a follow-up (`job.FollowUpOf`), anchor on the parent report's cited works
  via `parentReport`/`citedTitles`: search those works first (by title/document ids)
  and let their passages be eligible evidence and citable, then search the rewritten
  questions.
- [x] When a search's judge keeps no candidate, run bounded reformulation retries (up
  to two further searches with different query terms; stop as soon as a candidate is
  kept), and only then conclude nothing answers.
- [x] Record the search trail for the job: each query run, how many hits it returned,
  how many candidates the judge kept, and whether a query came from the rewrite, a
  parent-work anchor or a retry. Persist it through the existing evidence/trace
  storage or one nullable report column; expose it in the report payload for T89's
  tests and the debug bundle.
- [x] Phrase a no-answer report from that trail (e.g. name the queries tried and say
  no passage answered) instead of the flat "The corpus does not cover this question."
  when the system did not run the searches to know it; keep the existing message only
  for a genuinely searched, exhausted trail or state it with the queries named.
- [x] Shape the trail so v1 F01's web leg can append web queries and results to the
  same record and reuse the same honest no-answer semantics.
- [x] Keep more than one passage per work eligible when a work has several relevant
  hits (e.g. sibling chunks kept as `Same document as [n], a different passage`), so
  the writer can cite distinct passages rather than reusing one marker; note this in
  simple retrieval's per-document dedupe (`simpleCandidates` currently keeps only
  `hit.ChunkIDs[0]` per document).
- [x] Make work explanations vary in sentence count with relevance and evidence: one
  sentence when a single point answers, two or three only when the work contributes
  several distinct points — never a uniform two-sentence template. Update
  `research_write_simple.prompt` and its prompt test so the instruction is explicit
  and testable.
- [x] Never repeat the same citation marker on consecutive sentences within one work's
  explanation. A single passage is cited once for the claim it carries; where multiple
  sentences need citations, each cites a distinct passage id (a different passage of
  the same work), and a sentence that adds no new claim does not re-cite the same
  passage. Enforce this in code after marker rewriting (deterministic dedupe/merge or
  guard for identical consecutive markers in the rendered block), and prompt for it.
- [x] Tests: boilerplate never reaches a `search.SearchRequest.Query`; the rewrite
  produces focused queries; a follow-up searches and can cite the parent's works; a
  judge-empty result triggers retries; the trail records query/hits/kept; a no-answer
  report names the searched queries; a work with one kept passage cites it at most once
  across its explanation; a work with two kept passages cites distinct passages per
  sentence with no identical adjacent `[N][N]`; explanation length varies (one-sentence
  result renders as one sentence); `make verify` green (no paid calls).

## Verification

- `make verify` green; fake models and fake retriever only.
- Reproduce the staged open-question follow-up against a fake retriever that returns
  relevant hits only for a focused query (not for the raw shipped string) and assert
  the report answers with those hits.
- Reproduce the two-sentence duplicate citation: a work given one passage whose
  `works[].text` repeats the same `[id]` across two sentences must render with the
  marker once (or distinct passages), and a one-point work must render as one sentence.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `harness.mdc` and `security.mdc`. The rewrite stays extractive and
  deterministic (no thinking, low temperature) like the plan re-query path
  (`regenerateQueries` in `subquestion_edit.go`).
- The parent report's cited works, not the whole corpus, are the anchor: the corpus
  in the reported session did not hold the empirical framing-effects literature, so
  the fix must make the system try honestly and say what it searched, never invent
  coverage.
- The duplicate citation comes from two places: `simpleCandidates` keeps only one
  `ChunkID` per document (`hit.ChunkIDs[0]`) so the writer has just one marker to use,
  and `research_write_simple.prompt` allowed "one to three sentences" while the
  observed output settled on two sentences both carrying that single marker. `rewriteIDs`
  already collapses `[N][N]` when adjacent in one run, but markers separated by a
  sentence were untouched; the fix must cover consecutive sentences, not only same-run
  duplicates.
- Builds the foundation v1 F01 (`planning/v1/intents/F01.md`) extends with web queries
  on the same trail.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-26
**Codebase snapshot:** `e50bb1dc` (T88 close-out)
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F07
**Task:** T89
**Behavior change:** yes
**Irreversible:** no

### Context for executor

`retrieveSimpleCandidates` (`backend/research/simple.go`) builds one
`search.SearchRequest` with `Query: job.Question` verbatim and judges the candidates;
`simpleRetrievalStep` writes the flat `simpleNotCovered` sentence when nothing is kept.
The frontend ships staging boilerplate inside `job.Question`
(`Please address these open questions:\n- …`,
`Resolve these disagreements from the earlier report:\n- …`). `parentReport`/`citedTitles`
already read the parent report's cited work titles but only feed the judge/writer
prompt. `regenerateQueries` in `subquestion_edit.go` is the precedent for a deterministic
extractive rewrite (utility role, `NoThinking`, temperature 0, a prompt marker a test
fake keys on). `simpleCandidates` keeps only `hit.ChunkIDs[0]` per document.

Invariants:
- `harness.mdc` / `security.mdc`: no paid call in a test (fakes only), no web egress.
- One nullable report field may be added for the trail (intent constraint); a new
  migration `00038_research_reports_search_trail.sql` adds
  `search_trail jsonb NOT NULL DEFAULT '[]'::jsonb`, plus queries + sqlc and the store
  `SaveReport`/`LatestReport` read/write, exactly as T88 did for `glossary`.
- `research_write_simple.prompt` changes are behaviour, so its prompt test must move.

Binding choices:
1. New `backend/research/simple_query.go`:
   - `simpleStagingBlocks` matches the two boilerplate headers and strips the bullet
     block that follows each, leaving the real question; `cleanSimpleQuestion(question)`
     is pure and tested.
   - `rewriteSimpleQueries(ctx, model, loader, question)` mirrors `regenerateQueries`:
     a `simpleQueryRewriteMarker` constant, JSON `{"queries":[...]}`, 2–3 queries,
     deduped, trimmed, with any query that still contains conversational framing or a
     negation phrase (`does not`, `cannot`, `no evidence`) dropped; falls back to the
     cleaned question when the model returns nothing usable.
2. `retrieveSimpleCandidates` becomes `retrieveSimpleTrail(ctx, job) ([]simpleCandidate,
   []searchTrailEntry, error)`:
   - for a follow-up (`job.FollowUpOf != uuid.Nil`), first search `DocumentIDs` of the
     parent's cited works (resolved from `LatestReport`'s sources) with the cleaned
     question, marked `source: "parent-work"`;
   - then search each rewritten query (`source: "rewrite"`);
   - if the judge keeps nothing, run at most `simpleRetryLimit = 2` further searches
     with the remaining rewritten queries (`source: "retry"`), stopping as soon as a
     candidate is kept;
   - every run appends `{query, hits, kept, source}` to the trail.
3. The trail is persisted through `research_reports.search_trail` (migration 00038) and
   exposed on the report payload so tests and the debug bundle can read it.
4. A no-answer report is phrased from the trail by `simpleNotCoveredFrom(trail)`: it
   names the queries tried and says no passage answered; the flat sentence survives only
   when the trail is empty (nothing was searched).
5. `simpleCandidates` keeps up to `simplePassagesPerWork = 2` chunk ids per document, so
   the writer can cite a second passage (`Same document as [n], a different passage`).
6. After `rewriteIDs`, `dedupeAdjacentMarkers(text)` removes a marker repeated on
   consecutive sentences when the second sentence cites only that marker (keeping the
   first), and `research_write_simple.prompt` gains the variable-length and
   distinct-passage instructions.

### Reality check

- `simpleHit`/`simpleModel` in `simple_test.go` are the fakes to extend: the model
  returns `judge` for `RoleUtility`, so a rewrite prompt must be distinguishable from the
  judge prompt (the marker), or the fake returns judge JSON to the rewrite.
- `simpleRetriever` records nothing today; the test needs the queries it received, so the
  fake gains a `queries []string` field.
- `SimpleRetrievalEmptyJudge` and `SimpleRetrievalDropsRejectedWork` assert the flat
  `simpleNotCovered` sentence; both must move to the trail wording.
- `MaxPerDocument: search.MaxPerDocumentUnlimited` already allows several chunks per
  document from search; the cap being removed is `simpleCandidates`' own.

### Steps

1. Add failing Go tests: `cleanSimpleQuestion` strips both blocks and keeps the
   question; a follow-up's first `SearchRequest` carries no boilerplate; the rewrite
   produces 2–3 focused queries and drops negated ones; a judge-empty result runs at most
   two retries; the trail records query/hits/kept/source; a no-answer report names the
   queries; a follow-up searches the parent's document ids first; a work with two kept
   passages cites distinct markers with no identical adjacent marker; a one-point work
   renders one sentence.
   → verify: those fail.

2. Implement `simple_query.go`, the trail, the migration and the store wiring, the
   candidate cap, the marker dedupe and the prompt edit.
   → verify: `go -C backend test ./research/ ./report/ ./database/store/` green.

3. Re-record the prompt version if `research_write_simple.prompt` changes
   (`make lint-prompts` / the prompt-version test names the bump).
   → verify: `make verify` green.

### Tests to add
- `backend/research/simple_query_test.go` (new): cleaning, rewrite, negation filter.
- `backend/research/simple_test.go`: trail, retries, parent anchor, no-answer wording,
  distinct passages, variable length.
- `backend/research/simple_integration_test.go`: the trail round-trips through the store.

### Commit subjects
1. `V0B F07 T89 S1 Clean and rewrite the simple-retrieval search query.`
2. `V0B F07 T89 S2 Record the simple-retrieval search trail.`
3. `V0B F07 T89 S3 Keep several passages per cited work.`
4. `V0B F07 T89 S4 Record close-out for the simple-retrieval search repair.`

### Verify commands
- `go -C backend test ./research/ ./report/ ./database/store/`
- `make verify`
- `make test-integration` (needs the local DB)

### Risks / pitfalls
- The rewrite adds a model call per simple question; it is the utility role with
  `NoThinking`, and a test must prove no retry loop can exceed `simpleRetryLimit`.
- A migration is irreversible-ish: it is additive with a default, so `git revert` can
  drop it, but the schema check must pass on an existing DB (`make migrate`).
- `sqlc` output is generated: edit the query, run `make sqlc`, commit both.
- The trail must not leak into the chat transcript as a new turn.

### Pause points
- none (the migration is additive with a default and reversible by dropping the column;
  record it in the close-out)

### Out of scope
- Web search or egress (v1 F01 extends the trail).
- Changing the plan-path rewrite (`regenerateQueries`).

## Commits

| S | Subject | SHA |
| --- | ------- | --- |
| 1 | V0B F07 T89 S1 Clean and rewrite the simple-retrieval search query. | 2cb999ac |
| 2 | V0B F07 T89 S2 Record the simple-retrieval search trail. | 38da7f34 |
| 3 | V0B F07 T89 S3 Keep several passages per cited work. | 60000a69 |
| 4 | V0B F07 T89 S4 Add the search trail to the schema reference. | 25b89f55 |
| 5 | V0B F07 T89 S5 Record close-out for the simple-retrieval search repair. | — |

## Files Modified

- `backend/research/simple_query.go` (new), `simple_query_test.go` (new)
- `backend/research/simple.go`, `simple_test.go`
- `backend/report/report.go` (`SearchTrailEntry`, `Report.SearchTrail`)
- `backend/database/migrations/00038_research_report_search_trail.sql` (new)
- `backend/database/queries/research_reports.sql`, `backend/database/sqlc/*`, `backend/database/store/research_reports.go`
- `backend/prompts/research_write_simple.prompt` (v10)
- `docs/src/content/docs/reference/schema.md` (generated)

## Learnings

- A test that stubs one model for both the judge and a new rewrite must distinguish the
  two prompts by a marker; otherwise the fake returns judge JSON to the rewrite and the
  test passes for the wrong reason.
- `simpleCandidates` deduplicated by title, so two passages of one work were only
  possible when they shared a `DocumentID`; a fixture with two document ids is a
  different work and is correctly dropped.
- The comment-debt file caps a per-file count: adding an exported type's doc comment to a
  listed file fails the gate, and the fix is deleting an unexported doc comment in that
  same file, never raising the number.

## Manual test

1. `cd frontend && corepack yarn dev`, sign in, run a simple-retrieval question, then use Continue report → Clarify with a staged open question.
2. Success: the follow-up is answered rather than returning a flat "The corpus does not cover this question."
3. If nothing answers, the report names the queries it tried instead of asserting the corpus lacks the topic.
4. Success: each work's explanation is one to three sentences as the evidence warrants, and no `[n]` marker repeats on two consecutive sentences.
5. `docker compose --env-file .env exec -T db psql -U tributary -d tributary -c "select search_trail from research_reports order by created_at desc limit 1;"` Success: a JSON array with `query`, `hits`, `kept` and `source` per search.
