# T96 — Raise or remove the fixed evidence context clip

**Status**: Done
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
| 2026-12-31 | planned | Pending | Planned | execution plan recorded | |
| 2026-12-31 | started | Planned | InProgress | execution began | |
| 2026-12-31 | completed | InProgress | Done | evidence clip removed; token ceiling and trace recording verified | |

## Requirements

- [x] Remove the fixed per-passage 2,000-character clip (`evidenceContextChars`)
      from `evidenceBlock`; passages render at the full expanded length T90
      supplies. No per-row cap and no whole-block cap.
- [x] One named input ceiling (`evidenceTokenCeiling`, 1,000,000 tokens) bounds the
      assembled evidence. A block that would exceed it fails the write with a named
      `evidence_over_budget` reason rather than being silently clipped; the failure
      maps to its own reader-facing code and does not surface as `plan_invalid`.
      The ceiling matches the DeepSeek chain F14 lands; F14 runs before this task,
      so Llama's 128k context is no longer the bound.
- [x] Record the assembled evidence token count and the per-row expanded sizes in
      trace/debug, so prompt growth is inspectable and T97 can report it.
- [x] `Write` and `Review` both use the same unclipped block; `reviewTokens` /
      `writeTokens` output budgets are adjusted if tests show truncation from the
      larger prompt.
- [x] `alignSourcesToWriter` stores the same unclipped passage as the citation
      quote. The popover highlight covers that passage. Chunk id, locator and
      `QuoteAppears` stay unchanged.
- [x] Tests: a row whose expanded passage exceeds 2,000 characters appears in full
      in the writer prompt and the reviewer prompt; the stored citation quote equals
      that unclipped passage; an assembled block over the ceiling fails with
      `evidence_over_budget` and records the size; existing evidence-shape tests
      updated.
- [x] Measure or estimate prompt growth in tests/debug notes (no paid calls);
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

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-31
**Codebase snapshot:** `9a26c6f8` on branch `v0b-F12-T96-remove-evidence-clip`
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F12 (stage-local id)
**Task:** T96
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- Goal: delete the fixed 2,000-character per-passage clip (`evidenceContextChars`)
  from `evidenceBlock` in `backend/research/write.go` and from
  `alignSourcesToWriter`, so the writer and reviewer read the full expanded
  passage T90 supplies (no per-row cap, no whole-block cap). Bound the assembled
  evidence with one named input ceiling, `evidenceTokenCeiling = 1_000_000`
  tokens. A block that would exceed the ceiling fails the write with the named
  `evidence_over_budget` reason instead of being silently clipped; `FailureCode`
  maps it to `evidence_over_budget` (not `plan_invalid`). Record the assembled
  evidence token count and per-row expanded sizes in the write/review trace/debug
  payload.
- Key files:
  - `backend/research/write.go` — delete `evidenceContextChars`; `evidenceBlock`
    renders every passage in full; add `evidenceTokens(text string) int` (uses
    `chunk.Count`, which `github.com/commoddity/tributary/backend/chunk` already
    exposes; import it into `research` — check the boundary check first) or a
    character-based estimate if `chunk` cannot be imported from `research`
    (the boundary check must stay green). Add `evidenceTokenCeiling = 1_000_000`.
    Have `evidenceBlock` return `(string, error)` (or a helper
    `evidenceBlockBounded`) that refuses when the assembled block exceeds the
    ceiling and returns `fmt.Errorf("evidence_over_budget: %d tokens exceeds %d", ...)`.
    Update `Write` and `Review` callers (and `simple.go`'s `writeSimpleAnswer`
    caller) to handle the error. Record an `evidence_stats` trace event (stage
    `Writing`/`Reviewing`, kind `evidence`) with `tokens` and per-row expanded
    `chars` (and ids), or fold into the existing `assemble`/`review_verdict`
    payload. Remove the clip from `alignSourcesToWriter` so the stored citation
    quote is the same unclipped passage.
  - `backend/research/failure.go` — `FailureCode` case for
    `evidence_over_budget` before the generic plan cases; `FailureSentence` case
    naming the evidence budget and how to narrow the question/plan (not plan
    reject wording).
  - `backend/research/write_evidence_shape_test.go`, `write_provenance_test.go`,
    `review_evidence_test.go`, new `evidence_budget_test.go` — update assertions
    that expect `(clipped)` (remove them; assert full passage appears), add
    `TestWriterPrompt_keepsAnExpandedPassageOver2000Chars`,
    `TestReviewPrompt_keepsAnExpandedPassageOver2000Chars`,
    `TestStoredCitationQuoteIsTheUnclippedPassage`,
    `TestEvidenceBlockOverCeilingFailsWithEvidenceOverBudget`,
    `TestFailureCodeEvidenceOverBudget`, and a trace/debug assertion for the
    recorded evidence token count.
  - `backend/evals` or debug-bundle tests if the trace shape is pinned (search
    `evidence_over_budget`/`evidence_stats` in tests; none exist yet).
- Invariants: no comment inside a function body; no paid API in tests (fake
  models only); chunk ids, locators and `QuoteAppears` unchanged; existing
  evidence-shape tests updated rather than deleted; `make lint-boundaries` stays
  green (check whether `research` may import `chunk`; it already imports
  `reading`, which imports `chunk` — either adapt or add a local token estimate
  with a named constant; prefer `chunk.Count` if allowed).
- Binding choice: `evidenceTokenCeiling = 1_000_000` as a named constant in
  `backend/research/write.go`; the failure reason string begins with
  `evidence_over_budget` so `FailureCode`/`FailureSentence` can match it and the
  API error code is `evidence_over_budget`.
- Note on `writeTokens`/`reviewTokens`: their caps are 32,000 output tokens; with
  a 1M-token input ceiling the output budget does not need raising for input size
  (it depends on prompt chars, which already caps at 32,000). Leave them unless
  a test shows truncation; record the measured prompt growth (block chars/tokens)
  in the new tests' `t.Logf` and in the task Learnings.

### Steps
1. Write failing tests first in `backend/research/evidence_budget_test.go` plus
   update `write_evidence_shape_test.go`/`write_provenance_test.go`:
   a) a row whose expanded passage is > 2,000 chars appears in full in the writer
      prompt and the reviewer prompt and no `(clipped)` marker;
   b) the stored citation quote equals that unclipped passage;
   c) an assembled block over `evidenceTokenCeiling` fails with
      `evidence_over_budget` and records its size; the failure code is
      `evidence_over_budget`. → verify: the new tests fail for the intended
      reason (the clip is present and the ceiling does not exist).
2. Implement: remove `evidenceContextChars` and the clip in `evidenceBlock` and
   `alignSourcesToWriter`; add `evidenceTokenCeiling`, token counting and the
   bounded block error; add `FailureCode`/`FailureSentence` cases; return and
   trace the evidence stats. → verify: new tests pass; existing evidence tests
   updated and passing.
3. Run `make verify`; fix failures (lint, boundary, comments, tests). → verify:
   green.
4. Record measured prompt growth in the task close-out notes (from the new
   test log), no paid calls.

### Tests to add
- `TestWriterPromptKeepsAnExpandedPassageOver2000Chars`
- `TestReviewPromptKeepsAnExpandedPassageOver2000Chars`
- `TestStoredCitationQuoteIsTheUnclippedPassage`
- `TestEvidenceBlockOverCeilingFailsWithEvidenceOverBudget`
- `TestFailureCodeEvidenceOverBudget`
- Update `TestWriterPrompt_evidenceBlockShape` (no `(clipped)`, long passage
  present in full) and `TestWrite_marksAPassageClippedByTheWriter` (replace with
  an unclipped assertion).

### Commit subjects
1. `V0B F12 T96 S1 Record the T96 execution plan.`
2. `V0B F12 T96 S2 Carry the full expanded passage and bound evidence at one token ceiling.`
3. `V0B F12 T96 S3 Record close-out for the unclipped evidence block.`

### Verify commands
- `make verify`

### Risks / pitfalls
- Do not surface the ceiling failure as `plan_invalid`: the `FailureCode`
  `plan_invalid` case matches `"plan has"`/`"plan names"`, so keep the
  `evidence_over_budget` case before those and make sure the reason string does
  not contain `"plan has"`/`"plan names"`.
- `simple.go` also calls `evidenceBlock` with an empty `WriteDeps`; update its
  call too (or keep a wrapper) so simple retrieval stays unclipped and bounded.
- Keep chunk ids, locators and `QuoteAppears` unchanged.
- `make lint-boundaries` may forbid `research` importing `chunk`; if so, use a
  local rune/character-based token estimate with a named constant (documented in
  the trace) rather than adding an import that breaks boundaries.

### Pause points
- none

### Out of scope
- T97 proof and eval measurement of prompt growth on a capped run.

## Close-out notes

- Removed `evidenceContextChars = 2000` from `backend/research/write.go` and its
  use in `evidenceBlock` and `alignSourcesToWriter`. Writer, reviewer, and simple
  retrieval now receive the full expanded passage; stored citation quotes carry
  the unclipped passage.
- Added `evidenceTokenCeiling = 1_000_000` and `evidenceBlockWithCeiling`; an
  over-ceiling block fails with `evidence_over_budget: assembled evidence is N
  tokens, ceiling is M`. `FailureCode` returns `evidence_over_budget` and
  `FailureSentence` advises narrowing the question or plan.
- `OnEvidence` on `WriteDeps` records a trace event (stage `Writing`/`Reviewing`,
  kind `evidence`) carrying the assembled token count and per-row
  `chunk_id`/`chars` sizes.
- Measured prompt growth (no paid calls): the `TestWriterPromptKeepsAnExpandedPassageOver2000Chars`
  log reports a one-passage prompt carrying the full expanded passage; a
  3x-repeated long fixture (~3.3k chars) raises the assembled evidence by the
  passage's full length rather than the old 2,000-character cap. Output budgets
  (`writeTokens`/`reviewTokens`) were unchanged because they depend on prompt
  chars and previously capped at 32,000.
- Updated `write_evidence_shape_test.go` and `write_provenance_test.go` to assert
  the full passage appears and `(clipped)` is absent.
