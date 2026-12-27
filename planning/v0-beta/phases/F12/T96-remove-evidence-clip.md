# T96 — Raise or remove the fixed evidence context clip

**Status**: Pending
**Feature**: F12
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T95
**Next**: T97
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the writer and reviewer evidence block carries the full expanded passage
from T90 instead of clipping every passage at `evidenceContextChars = 2000` in
`backend/research/write.go`. With parent-section expansion that clip would discard
the surrounding argument the expansion exists to supply. A later literature-review
run clipped several chunks over 2,000 characters; the chunk whose citation
highlight mismatched the writer was under that clip, so the clip is a separate
defect. After the clip is gone, the stored citation quote and the reader
highlight still have to cover the unclipped passage the writer read.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-25 | created | — | Pending | stub from the confirmed F12 intent | |
| 2026-12-27 | amended | Pending | Pending | later run: clip confirmed on other chunks; citation quote must follow the unclipped writer passage | |

## Requirements

- [ ] Remove the fixed per-passage 2,000-character clip (`evidenceContextChars`)
      from `evidenceBlock`; passages render at the full expanded length T90
      supplies.
- [ ] Protect against prompt blow-up at the whole-block level rather than per
      passage: if a total evidence-block cap is needed, apply one documented
      budget across rows, label any truncated row `(clipped)` as today, and keep
      at least enough rows for every cited id to appear; the cap is configurable
      or a named constant with tests.
- [ ] `Write` and `Review` both use the same unclipped block; `reviewTokens` /
      `writeTokens` output budgets are adjusted if tests show truncation from the
      larger prompt; token/char budget behaviour is recorded in trace/debug.
- [ ] `alignSourcesToWriter` stores the same unclipped passage as the citation
      quote. The popover highlight covers that passage. Chunk id, locator and
      `QuoteAppears` stay unchanged. If a whole-block budget later clips a row,
      the stored quote is that same clipped text the writer saw, labelled in the
      prompt as today.
- [ ] Tests: a row whose expanded passage exceeds 2,000 characters appears in
      full in the writer prompt and the reviewer prompt; the stored citation
      quote equals that unclipped passage; an over-budget total evidence block
      truncates by the documented rule without dropping all of a later
      sub-question's evidence; existing evidence-shape tests updated.
- [ ] Measure or estimate prompt growth in tests/debug notes (no paid calls);
      open-questions/no-answer behavior unchanged.

## Verification

- `make verify` green; `write_evidence_test.go` and `review_evidence_test.go`
  updated to cover the unclipped path.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `harness.mdc` and `go.mdc`. See `evidenceBlock`, `evidenceProvenance`
  and `evidenceContextChars` in `backend/research/write.go`.
- In the evaluated run the evidence block already reached ~135k characters for 75
  rows, so headroom exists for larger passages; a prompt-size sanity ceiling is
  still prudent.
