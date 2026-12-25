# T89 — Simple-retrieval follow-up search repair

**Status**: Pending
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

## Requirements

- [ ] Strip the UI staging boilerplate (`Please address these open questions:\n- …`
  and `Resolve these disagreements from the earlier report:\n- …` blocks) before
  building any search query while keeping `job.Question` intact for the judge/writer
  prompts (`simpleContinuationBlock`) and the report's `Question`.
- [ ] Add a query-rewrite step for simple retrieval (utility model, no thinking, low
  temperature, extractive): turn the cleaned question — first ask or follow-up — into
  2–3 focused search queries that approach the topic differently, deterministic in
  tests (focused fake model), never putting conversational framing or "does not
  provide" negation phrasing into the query.
- [ ] For a follow-up (`job.FollowUpOf`), anchor on the parent report's cited works
  via `parentReport`/`citedTitles`: search those works first (by title/document ids)
  and let their passages be eligible evidence and citable, then search the rewritten
  questions.
- [ ] When a search's judge keeps no candidate, run bounded reformulation retries (up
  to two further searches with different query terms; stop as soon as a candidate is
  kept), and only then conclude nothing answers.
- [ ] Record the search trail for the job: each query run, how many hits it returned,
  how many candidates the judge kept, and whether a query came from the rewrite, a
  parent-work anchor or a retry. Persist it through the existing evidence/trace
  storage or one nullable report column; expose it in the report payload for T89's
  tests and the debug bundle.
- [ ] Phrase a no-answer report from that trail (e.g. name the queries tried and say
  no passage answered) instead of the flat "The corpus does not cover this question."
  when the system did not run the searches to know it; keep the existing message only
  for a genuinely searched, exhausted trail or state it with the queries named.
- [ ] Shape the trail so v1 F01's web leg can append web queries and results to the
  same record and reuse the same honest no-answer semantics.
- [ ] Keep more than one passage per work eligible when a work has several relevant
  hits (e.g. sibling chunks kept as `Same document as [n], a different passage`), so
  the writer can cite distinct passages rather than reusing one marker; note this in
  simple retrieval's per-document dedupe (`simpleCandidates` currently keeps only
  `hit.ChunkIDs[0]` per document).
- [ ] Make work explanations vary in sentence count with relevance and evidence: one
  sentence when a single point answers, two or three only when the work contributes
  several distinct points — never a uniform two-sentence template. Update
  `research_write_simple.prompt` and its prompt test so the instruction is explicit
  and testable.
- [ ] Never repeat the same citation marker on consecutive sentences within one work's
  explanation. A single passage is cited once for the claim it carries; where multiple
  sentences need citations, each cites a distinct passage id (a different passage of
  the same work), and a sentence that adds no new claim does not re-cite the same
  passage. Enforce this in code after marker rewriting (deterministic dedupe/merge or
  guard for identical consecutive markers in the rendered block), and prompt for it.
- [ ] Tests: boilerplate never reaches a `search.SearchRequest.Query`; the rewrite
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
