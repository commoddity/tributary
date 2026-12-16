# T38 — F05 proof

**Status**: Pending
**Feature**: F05
**Origin**: moved from the MVP tree (old F17 T92) on 2026-12-16
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T37
**Next**: T39
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: a peer's question runs through the finished product and the peer grades the report
without seeing a verdict. This task proves F05 end to end, and it proves the product: it is
the last task in the sequence, and its graders see a plan that is scoped, method-shaped and
reader-edited rather than the F07 original.

It also closes the instrument's oldest gap. `evals.MinimumLabelledAnswers` blocks publication
at 30, `backend/evals/sample/labels.yaml` does not exist, and `eval publish-check` therefore
refuses every report. Thirty human grades with `source: human` is what makes the docs site's
quality figure calibrated rather than merely scored.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-12 | created | — | Pending | Third F05 task; written when the renumber revealed the file never existed | |
| 2026-12-16 | numbered | Pending | Pending | assigned T38 | |

## Requirements

- [ ] At least 30 graded answers exist in a form `evals.Publishable` accepts, written to
      `backend/evals/sample/labels.yaml` with `source: human`.
- [ ] Every grade was recorded before that peer saw the judge's verdict, and the record can
      prove it: the grade carries the timestamp and the flag that no verdict had been shown.
- [ ] The report prints human-versus-judge agreement, computed with `CohenKappa`.
- [ ] The docs page presents the figure as calibrated, and says how many grades it rests on and
      which rubric version they were made against.
- [ ] A disagreement between a peer and the judge is inspectable: the dimension they differed on
      and the peer's own words for why.
- [ ] At least two pairs of reports answer the same question from a changed writer, and a peer's
      preference between each pair is recorded separately from the rubric score.
- [ ] The questions include ones a peer wrote, not only the operator's, so the set is not shaped
      by what the operator already knows the system answers well.
- [ ] No paid call is required to collect a grade.
- [ ] Gaps found while walking the path are fixed here rather than deferred.

## Verification

- `make verify-all` green.
- `tributary-cli eval publish-check` accepts the set: at least 30 human labels, agreement
  computed, no synthetic label presented as reliability.
- The sheet's unanchored property is checked by the unanchored-grading stub's assertion; this task re-checks that the
  labels it produced came through that path rather than being written by hand.
- Manual: thirty grades are collected by people, which no test can do. This task's job is to
  make the collection unanchored and the result publishable; whether the peers are diligent is
  not measurable here.

## Notes

- This is the task that can answer the question nothing in F08 could: whether a narrower report
  is a better report. F08 measured a writer change that roughly doubled cross-source reasoning
  while halving the works drawn on, at the same length. Focus, or breadth lost? One pair cannot
  answer it; the pairs this task collects can begin to.
- The shape dimension F12 adds has no control set. This task is where a person's judgement can
  validate it, by grading reports that ignore a declared relation and reports that answer it.
  If the dimension cannot separate them, say so rather than publishing the number.
- `planning/checklists/definition-of-done.md` applies; this is the last task of the last
  feature, so the feature sweep covers the whole sequence.
