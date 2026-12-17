# T37 — Peer question intake

**Status**: Pending
**Feature**: F06
**Origin**: moved from the MVP tree (old F17 T90) on 2026-12-16
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T36
**Next**: T38
**Layer**: L4
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a peer's question enters the set with its own words. The operator hands out a neutral
sheet, a person who did not build the system writes a question and what a good answer would
contain, and that question enters the research set with the peer's wording intact.

The sheet already exists and is tracked: `backend/evals/sample/question-intake.md`, with
`question-intake.example.md` filled in and `question-form-fields.md` as the same thing as a
form. What does not exist is the step that turns a returned sheet into a `Question` in the
set, with the peer recorded as its author.

This comes first in F06 because every later step depends on there being questions the
operator did not write.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-12 | created | — | Pending | First F06 task; written when the renumber revealed the file never existed | |
| 2026-12-16 | numbered | Pending | Pending | assigned T37 | |

## Requirements

- [ ] A returned intake sheet is read into a `Question` with the peer's own wording for
      `question`, `notes` and `targets`. The importer never rewrites the question text: a
      paraphrased question measures the paraphraser.
- [ ] The question records its author as an identifier the operator assigned, not a name. The
      field is optional on a question the operator wrote.
- [ ] A sheet missing a required field is refused, naming the field and the sheet, and nothing
      is written to the set.
- [ ] A peer's question that the corpus cannot answer is accepted and flagged, not dropped:
      `work_absent` and `unanswerable` are scored on behaviour, and a peer asking about a book
      the library lacks is exactly the case the v1 source-upload path handles.
- [ ] The intake path makes no model call. Reading a sheet and appending a question is text
      handling.
- [ ] `Question` gains the author field in `backend/evals/set.go` and the set parser accepts a
      file written before the field existed.

## Verification

- `make verify` green.
- A table test reads three filled sheets: one complete, one missing `notes`, one missing the
  question text. The first produces a `Question` equal to the fixture; the others are refused
  naming the field.
- A test asserts a question whose text the sheet contains verbatim is stored verbatim.
- An old set file without the author field still parses.

## Notes

- The sheet is deliberately not a web form. `planning/v0-beta/intents/F06.md` sets the bar: a
  spreadsheet or a YAML edit is the grading UI, and this feature does not raise it.
- Peer questions carry corpus text in their notes, so their reports live under
  `backend/evals/out/` like every other private artefact (`private-material.mdc`).
- Do not make the operator's own questions look like a peer's. If the author field is absent,
  the report says so rather than attributing it to the operator by default.
