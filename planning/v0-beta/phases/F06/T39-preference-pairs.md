# T39 — Record report-preference pairs separately

**Status**: Pending
**Feature**: F06
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T38
**Next**: T40
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a reader compares two reports answering the same question from a changed writer
and records which they would rather have used. The preference is recorded separately
from the rubric score and never pooled with it.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F06 intent | |

## Requirements

- [ ] At least two pairs of reports answer the same question from a changed writer, and
      a peer's preference within each pair is recorded.
- [ ] The preference record is separate from the rubric grade and never pooled into the
      agreement figure.
- [ ] A preference can be recorded before any judge verdict is visible, without a model
      call.
- [ ] Tests cover the preference record and its separation from rubric grades;
      `make verify` green.

## Verification

- `make verify` green (plus the browser spec if the sheet is extended).
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Build on the label-sheet path (`evals.LabelSheet`, `ParseFilledSheet`,
  `tributary-cli eval label-sheet` / `label-import`); do not add a grading UI beyond
  the sheet.
- Follow `evals.mdc`; preference pairs are recorded separately from rubric grades.
