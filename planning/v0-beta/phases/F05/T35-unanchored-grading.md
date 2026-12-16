# T35 — Unanchored grading

**Status**: Pending
**Feature**: F05
**Origin**: moved from the MVP tree (old F17 T91) on 2026-12-16
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T34
**Next**: T36
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a grade is recorded before any verdict is visible. A peer reads one report against one
question, writes a score per dimension and one free-text reason, and records it. The judge's
verdict, the rubric's answer and any earlier grade are not on the page, because anchoring is
the defect this feature exists to avoid — `planning/completed/mvp/learnings/F08.md` records "labelling cannot
be anchored" as a measured lesson.

A grade sheet is one report at a time. It carries the rubric version the report was judged
with, so a later reader can tell which instrument a grade describes.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-12 | created | — | Pending | Second F05 task; written when the renumber revealed the file never existed | |
| 2026-12-16 | numbered | Pending | Pending | assigned T35 | |

## Requirements

- [ ] A grade sheet renders one report and one question, with no score, no verdict, no rubric
      answer and no other peer's grade. The absence is asserted, not merely intended.
- [ ] A grade is a small set of scores plus one free-text reason, so a disagreement can be read
      later rather than inferred from a number.
- [ ] The record carries the rubric version, the report's label and the peer's identifier.
- [ ] A grade written against a rubric version the report was not judged with is refused, with
      the two versions named.
- [ ] A grade cannot be revised once the judge's verdict has been shown to that peer. The
      refusal says why rather than silently failing.
- [ ] Writing a grade makes no model call. The only model cost is the judging the report already
      has.
- [ ] The grade file is written to `backend/evals/out/` for a peer question and to
      `backend/evals/sample/labels.yaml` only when the operator explicitly promotes it.

## Verification

- `make verify` green, plus the browser spec for the sheet.
- A test asserts the rendered page contains the report and the question and contains none of:
  a judge verdict, a dimension pass rate, a rubric answer, another peer's identifier.
- A test asserts a grade against a mismatched rubric version is refused and nothing is written.
- A test asserts the revise path is closed once the verdict has been displayed.

## Notes

- Reuse `CohenKappa` (`backend/evals/`) for agreement; it is the same function the instrument
  uses for two raters, so the figure is comparable with its own stability numbers.
- Whether a grade can be revised before the verdict is shown is a UI question; the constraint
  is only that the verdict path closes revision.
- The sheet's rubric text comes from `dimensionQuestion` and `DimensionLabel`
  (`backend/evals/contactsheet.go`), so a peer reads the same words the instrument scores
  against.
