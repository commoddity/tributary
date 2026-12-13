# T74 — F11 and F12 proof

**Status**: Pending
**Feature**: F12
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T73
**Next**: T75
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: a question scoped before it is asked, a method chosen that shapes what the question
needs, a plan the reader rewrote, a skeleton the reader shaped, and a report that says what
it read and answers that skeleton.

This task proves both halves of the merged feature — F11 (scope, method, the reader's
plan) and F12 (the skeleton as contract) — because their proofs share one fixture and one
walk. Splitting them would run the same question twice.

It comes last because it needs the field (T64), the job's scope (T65), the requirements
(T66/T67), the edits (T68–T70), the dock (T71) and the writer contract (T72/T73).

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-11 | created | — | Pending | F17 proof: scoped question, proved end to end | |
| 2026-12-11 | created | — | Pending | F15 proof: the reader-shaped plan, proved end to end | |
| 2026-12-12 | created | — | Pending | F11 proof: one question, three methods, three shapes | |
| 2026-12-12 | merged | Pending | Pending | Three proofs into one walk over one fixture | |

## Requirements

- [ ] Scope 1: a default question can cite both a marked and an unmarked document.
- [ ] Scope 2: a question with news outlets excluded cites only the unmarked document, and
      the report, Markdown, print page and EPUB each carry the scope sentence saying news
      outlets were excluded.
- [ ] Scope 3: a request with no kinds is refused with a reason, and no job is created. (The
      web-only escape hatch is F14's, because the web leg does not exist yet.)
- [ ] Scope 4: a follow-up on a scoped report keeps the parent's scope and is not offered the
      panel.
- [ ] Method 1: `compare-sources` refuses a first question with one work chosen, at create,
      with the declared message; two works are accepted and confine the search.
- [ ] Method 2: `build-a-timeline` with All time untouched submits, and the stored job records
      that the reader chose All time rather than never answering.
- [ ] Method 3: each of the three stages receives only its own method section.
- [ ] Edit 1: a rewritten sub-question is searched with its regenerated queries, and its
      section follows the reader's order under `literature-review`.
- [ ] Edit 2: a pinned work confines that sub-question's search and no other.
- [ ] Edit 3: an edit that breaks a cap or the relation enum is refused with the reason and
      nothing is written.
- [ ] Shape 1: a chosen skeleton with an edited relation is what the writer answers, and the
      reviewer's coverage check passes it.
- [ ] Shape 2: under `compare-sources` the same question produces per-work sections; under
      `build-a-timeline`, period-ordered ones; under `literature-review`, today's shape.
- [ ] Shape 3: `literature-review` output is structurally unchanged from F07, so the default
      did not regress.
- [ ] Every report's citations resolve to verified passages, under all three methods.
- [ ] The method reaches the report: the provenance line names the method first, then the
      scope — "Compared A and B; books and articles only; news outlets excluded; 2010–2020".
- [ ] The plan turn and the job's stored plan agree after a reload.
- [ ] Quality bar: every declared requirement has a refusal test and an acceptance test; the
      per-stage prompts are proved distinct; an unknown requirement kind fails to load; the
      search-layer filter test and the import both-ways test are present and green.
- [ ] Gaps found while walking the path are fixed here rather than deferred.

## Verification

- `make verify-all` green.
- The path is walked by automated tests with fake or scripted models, the local database and
  the real search layer. No paid call, no request to the open web.
- A docs page and the UI copy agree on the three scope control sentences and the three method
  descriptions.
- The three-method comparison is a fixture, not a live call: the eval harness pins
  `literature-review` (`backend/cli/eval.go:491`) and `evals.Question` has no method field, so
  a method sweep is not available to this task.
- Manual: the optional real-provider run with an explicit cost cap, only if the operator asks.
  It needs a key and three paid jobs.

## Notes

- The fixture marks the document through the import JSONL, not by writing the column in SQL, so
  the proof covers the field's whole path.
- An unmarked library is the ordinary case until the provider's export carries the field, so one
  assertion runs with every document unmarked: the job still starts and the report still says
  news outlets were excluded. That is the intended meaning of omitted, not a defect.
- The proof needs a corpus that holds two named works, so its fixture includes them rather than
  depending on what a developer has stored.
- `planning/intents/F08.md` owns the measured comparison between methods. This task proves the
  machinery produces different shapes; F08 measures which shape answers better.
- The skeleton-coverage dimension's control set belongs to F17 (peer grading), which is the
  feature that can put humans against the instrument. Say so in the close-out rather than
  implying the dimension is validated.
