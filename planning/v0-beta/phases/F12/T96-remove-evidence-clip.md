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
      supplies. No per-row cap and no whole-block cap.
- [ ] One named input ceiling (`evidenceTokenCeiling`, 1,000,000 tokens) bounds the
      assembled evidence. A block that would exceed it fails the write with a named
      `evidence_over_budget` reason rather than being silently clipped; the failure
      maps to its own reader-facing code and does not surface as `plan_invalid`.
      The ceiling matches the DeepSeek chain F14 lands; F14 runs before this task,
      so Llama's 128k context is no longer the bound.
- [ ] Record the assembled evidence token count and the per-row expanded sizes in
      trace/debug, so prompt growth is inspectable and T97 can report it.
- [ ] `Write` and `Review` both use the same unclipped block; `reviewTokens` /
      `writeTokens` output budgets are adjusted if tests show truncation from the
      larger prompt.
- [ ] `alignSourcesToWriter` stores the same unclipped passage as the citation
      quote. The popover highlight covers that passage. Chunk id, locator and
      `QuoteAppears` stay unchanged.
- [ ] Tests: a row whose expanded passage exceeds 2,000 characters appears in full
      in the writer prompt and the reviewer prompt; the stored citation quote equals
      that unclipped passage; an assembled block over the ceiling fails with
      `evidence_over_budget` and records the size; existing evidence-shape tests
      updated.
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
