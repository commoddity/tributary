# T101 — A comparison reads every work it names

**Status**: Done
**Feature**: F18
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T100
**Next**: T106
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-15 | created | — | Pending | A two-work comparison failed three times because the harvest never read the smaller work, and the writer was told not to title a section with a work | |
| 2026-12-15 | completed | Pending | Done | Each work is searched on its own, the shortlist is made to cover every work, and the writer is sent the works it must title | |

## Description

Path: a reader approves a comparison of two works → the harvest reads both, however unequal →
the writer gives each one its own section → the report draws two columns.

The job failed at `writing` with `research: the report's sections do not follow the method:
compare-sources needs one section per work, and none of these was one`. Three defects met:

- **The harvest read one work.** All forty evidence rows came from the larger work. A confined
  search is one request across `DocumentIDs`, and one ranked list means the long work fills it:
  measured, the top twenty-four passages were **24/24 from the 293-chunk work**, and the
  6-chunk work's best score was 4.8 against 23.4. `roundRobin` already existed for exactly this
  fairness, and ran only in Include mode.
- **The writer was told the opposite of the method.** The prompt's only JSON example used
  `sub_question_id`, and its closing rule said not to turn a work into a heading, while the
  comparison's own method prose says to organise the report by work. Every draft came back by
  sub-question.
- **The failure had no sentence of its own.** `FailureSentence` fell to the default "trying
  again is the first thing to do", and the engine spent three step attempts on a deterministic
  defect: six writer calls, twenty-two minutes, $0.02.

The work that exposed it is an article mislabelled `book` — 7,972 characters in six chunks,
against a corpus median of 176 chunks for a book and 4 for an article. The label did not cause
the failure: one global window loses to a longer work at any scale. It did set the constraint
that the per-work floor must adapt to size rather than assume comparable weight.

## Requirements

- [x] Each method's section shape is one table: `shapeFor` gives the section key and whether
      every work must be read.
- [x] A confined comparison searches each named work on its own and interleaves the answers,
      one passage per work per round, exhausting a short work in its own time.
- [x] The shortlist is told to cover every work, names them, and the read stage is given that
      work's best candidate when the model skips one anyway.
- [x] The writer prompt shows `work` and `period`, states the key the method needs, and warns
      which work has no evidence.
- [x] A work no passage came from is left out of the shape check and named in the report's
      unanswered line, which every export already renders.
- [x] A shape failure says which organisation the report came back with, per method, and is
      attempted once rather than three times.
- [x] Ingest warns when a book arrives as one flat, short section — a warning, never a refusal.
- [x] A comparison whose columns differ tenfold in citations says so, in the scope line every
      export renders.

## Verification

- `make verify-all` green: 16 e2e specs.
- Measured on the local corpus with SQL only, no paid call: the two-work BM25 window is 24/24
  from one document, and per-work searches return both (24 + 5).
- New tests: a confined comparison searches each document separately; a survey under a filter
  still searches once across both; a shortlist answering only with work A's chunk still reads
  one from work B; a draft naming no work is rejected but a work with no evidence is named in
  the report; `FailureSentence` names what was not written and `maxAttemptsFor` returns 1; a
  one-section book warns and a single-file monograph does not; the scope line gains its weight
  clause only above tenfold.

## Files Modified

- `backend/research/method_shape.go` (new), `shape.go`, `harvest.go`, `plan.go`, `write.go`,
  `service.go`, `failure.go`, `engine.go`
- `backend/prompts/research_write.prompt` (v10), `backend/prompts/prompts_test.go`
- `backend/ingest/pipeline.go`
- `backend/report/report.go`
- Tests: new `method_shape_test.go`, `per_work_search_test.go`, `unread_work_test.go`,
  `replay_scope_test.go`, `book_shape_test.go`, `weight_test.go`
- `docs/src/content/docs/concepts/research.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Declare each method's section shape in one table. | `abca053` |
| S2 | Search each work a comparison names on its own. | `445de26` |
| S3 | Tell the writer the works it must title, and name an unread one. | `57fbb40` |
| S4 | Say what a wrongly shaped report was, and stop retrying it. | `5f17ef6` |
| S5 | Flag a book that arrives as one flat, short section. | `2172d4e` |
| S6 | Say when one side of a comparison is much lighter. | `4766f63` |
| S7 | Describe the search and the report a comparison now writes. | `5a63911` |

## Notes

**A per-work floor is the only floor that survives unequal works.** The failure looked like a
retrieval bug and was reported as one, but the fix was not a bigger window: a window is a single
ranking, and a ranking has a winner. Interleaving gives each work its first passage before any
work gets its second, which is the one allocation that does not depend on how long the works are.

**A method's shape belongs in code, not only in its prose.** The comparison's method document
said "organise the report by work" in prose the writer receives; the writer ignored it because
the JSON example showed only `sub_question_id` and a closing rule forbade works as headings. The
shape is now stated where the writer reads the other structural rules, and `shapeFor` is the one
place a new method declares it.

**A deterministic failure must not be retried.** The step budget exists for transient faults; a
report in the wrong shape is the same answer every time, and `Write` had already spent a repair
call on it. `maxAttemptsFor` now returns 1 for `ErrWrongShape`, as it already did for
`ErrPlanOffTopic`.

**The label was a red herring that pointed at a real check.** Relabelling the document would not
have prevented the failure, but 10 of 150 books in the local corpus are one flat section, and
three of those are genuine single-file monographs of 389 to 611 chunks. The warning therefore
requires both signals — one section *and* fewer than twenty chunks — so it flags a mistyped
article without crying wolf at a long book.
