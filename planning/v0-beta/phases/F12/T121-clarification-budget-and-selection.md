# T121 — Clarification budget and passage selection

**Status**: InProgress
**Feature**: F12
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T97
**Next**: T122
**Layer**: L4
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a clarification of a finished research report supplies every cited passage
the report used, in an order that puts the passages the question names first, and
the budget it reads them under is a decision recorded in code rather than the
current 16,000-token default. Today a follow-up can omit cited chunks because
`chat.context_budget_tokens` (default 16,000) cannot hold them; a measured run cited
fifty-seven chunks at a median of 377 tokens each, about 21,500 tokens, so roughly
forty fit and the rest are left out. The `Limit:` line names the omission today,
which is honest but not the goal. This task changes what a clarification reads and
records what it did; T122 measures whether the result is good enough, and T123
settles the disagreement shape.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-28 | created | — | Pending | stub from F12 Open item 1, folded in by the F12 grilling; F12's third pull request | |
| 2026-12-31 | started | Planned | InProgress | reality check: ordering, budget walk, `Limit:` line and trace counts already shipped in T90–T98; this task adds the unit field and the over-budget replay proof | agent |

## Requirements

- [ ] Passage selection is explicit and ordered: the cited passages the question
      names come first, then a search over the cited works uses whatever budget
      remains. The order is a named function with tests, not an incidental map
      iteration.
- [ ] The unit supplied is a decision, not a default: chunk body or parent reading
      unit, chosen and recorded in this task with the reason. If parent units are
      supplied, the count that fit is recorded per run.
- [ ] `chat.context_budget_tokens` is not changed by this task unless T122's
      measurement justifies it; the selection and ordering work first, so the
      measurement has something to measure.
- [ ] When any cited passage is left out, the stored answer keeps the server-appended
      `Limit:` line naming how many of the report's cited passages it read. The line
      is never model-generated and never suppressed by the model.
- [ ] A replay test proves a clarification with more cited passages than the budget
      holds reports the omitted count rather than silently dropping them, and that
      the passages the question names are the ones kept.
- [ ] Trace/debug records the supplied count, the omitted count, the unit supplied and
      the budget in force, so T122 can compare arms without guessing.

## Verification

- `make verify` green; replay tests cover the ordering, the omitted count and the
  `Limit:` line.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `harness.mdc` and `retrieval.mdc`. F12 Open item 1 states the goal: no
  valuable citation or context lost, and quality stays high.
- The corpus-chat measurement that favoured 16,000 over 64,000 used expanded sections
  on a whole-corpus question, which is a different passage set; do not carry that
  result over as if it settled this one.
- This task does not change the clarify prompt; that is T123.

## Commits

| S | Subject | SHA |
| --- | --- | --- |
| 1 | Record the clarification budget execution plan. | — |
| 2 | Record the clarification unit supplied in the selection. | — |
| 3 | Prove an over-budget report keeps the passages the question names. | — |
| 4 | Carry the clarification unit into the trace payload. | — |
| 5 | Prove the reduced-set line names the omitted count. | — |

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-31
**Codebase snapshot:** `95d2decd` (F12 T90–T98 merged; PR #134)
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F12
**Task:** T121
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Most of this task's machinery already landed on `main` while T90–T98 shipped, and the
reality check found the task is smaller than its stub implies. What exists today:

- `clarify.Engine.Gather` (`backend/clarify/retrieve.go` ~line 92) supplies each cited
  chunk as its own body from `ChunkTexts`, then appends a search over the cited works.
- `rankCited` (`backend/clarify/rank.go`) is the named ordering function the stub asks
  for: cited chunks the question names come first, ties keep citation order.
- `assembleBudgeted` (~line 196) walks that order, takes bodies first, and counts what
  it could not afford into `Selection.Omitted`.
- `reducedSetNote` (`backend/research/clarify_note.go`) emits the server-appended
  `Limit:` line from `Selection`, and `backend/research/clarify.go` (~line 155) appends
  it to the stored content at `EventDone`, outside the model's stream.
- `clarifyRecord` (`backend/research/clarify_trace.go`) already records supplied,
  omitted, candidates, used tokens, budget tokens and supplied chunk ids.

Two things the stub requires are **not** there, and they are this task's work:

1. **The unit supplied is not recorded.** `clarifyRecord` has no field saying whether a
   passage reached the prompt as a chunk body or a parent section. T122 cannot compare
   the two arms without it.
2. **No replay test covers a report whose citations overflow the budget.** The existing
   tests assert the full-fit case (`TestClarifySuppliesCitedChunksWithinBudget`) and the
   no-chunk-text collapse, but none proves that an over-budget cited set keeps the
   passages the question names and reports the rest as omitted with a `Limit:` line.

The unit supplied today is the chunk body, and it stays the chunk body: `Gather` reads
bodies by design because expanding every cited section spent the whole 16,000-token
allowance on a handful of passages (the measured "12 of 57" defect). This task records
that choice in code rather than changing it; T122 measures whether it holds.

Key files: `backend/clarify/retrieve.go`, `backend/clarify/rank.go`,
`backend/research/clarify_trace.go`, `backend/research/clarify.go`,
`backend/research/clarify_note.go`, `backend/clarify/retrieve_test.go`.

Invariants: `chat.context_budget_tokens` is not changed by this task. Chunk-id
citations, locators and grounding stay as they are. No paid call in any test.

### Steps

1. Add `Unit` to `clarify.Selection` (`backend/clarify/retrieve.go`): a small string
   type `SelectionUnit` with `SelectionUnitChunk = "chunk"` and `SelectionUnitSection =
   "section"`. Set it in `assembleBudgeted` to the unit the majority of supplied
   passages used — `chunk` when any passage came from a body, `section` otherwise — so a
   report-scope gather reports `chunk` and a corpus-scope gather reports `section`.
   → verify: `go -C backend build ./...` compiles.

2. Write the failing replay test first, in `backend/clarify/retrieve_test.go`:
   `TestClarifyKeepsTheNamedCitedPassagesAndReportsTheRestOmitted`. Seed 60 cited
   sources whose bodies each cost ~400 tokens against a 16,000-token budget (~40 fit),
   have the question name the terms in chunks 55 and 58 only, and assert: (a) the two
   named chunks are among the supplied passages, (b) `Selection.Omitted > 0`, (c)
   `Selection.ReportCited == 60`, (d) `Selection.ReportSupplied` equals the number of
   supplied cited passages, (e) `Selection.Unit == clarify.SelectionUnitChunk`.
   → verify: the test fails because `Selection.Unit` does not exist yet.

3. Add the same `unit` field to `clarifyRecord` as `json:"unit"` and set it from
   `passages.Selection.Unit` in `backend/research/clarify.go`, beside the existing
   selection fields. Extend the trace test to assert the payload carries `unit`.
   → verify: the new replay test passes and the trace test asserts `"unit":"chunk"`.

4. Write `TestReducedSetNoteNamesTheOmittedCount` in a new
   `backend/research/clarify_note_test.go`: a `Selection` with `ReportCited: 57`,
   `ReportSupplied: 40` produces a line starting `Limit: this answer read 40 of the
   report's 57 cited passages`; a full selection (`ReportSupplied == ReportCited`)
   produces `""`; a zero-cited selection produces `""`.
   → verify: the test passes.

5. Record the binding choice in the task file's close-out: the unit supplied is the
   chunk body, with the measured reason, and `chat.context_budget_tokens` stays at
   16,000 until T122 measures otherwise.
   → verify: `make verify` green.

### Tests to add

- `backend/clarify/retrieve_test.go`: `TestClarifyKeepsTheNamedCitedPassagesAndReportsTheRestOmitted`
- `backend/research/clarify_note_test.go`: `TestReducedSetNoteNamesTheOmittedCount`
- `backend/research/clarify_trace_test.go` (or the existing clarify trace test): assert
  the payload's `unit` field.

### Commit subjects

1. `V0B F12 T121 S1 Record the clarification unit supplied in the selection.`
2. `V0B F12 T121 S2 Prove an over-budget report keeps the passages the question names.`
3. `V0B F12 T121 S3 Carry the clarification unit into the trace payload.`
4. `V0B F12 T121 S4 Prove the reduced-set line names the omitted count.`
5. `V0B F12 T121 S5 Record close-out for the clarification budget and selection.`

### Verify commands

- `make verify`
- `make verify-all` before the pull request (Docker required)

### Risks / pitfalls

- `assembleBudgeted` serves both scopes. Do not set `Unit` per call site in `Gather` and
  `InitialRetrieve`; derive it inside `assembleBudgeted` from what actually reached the
  prompt, or a corpus answer will claim `chunk`.
- The replay test must build bodies with the real token counter
  (`reading.CountTokens`), not character counts, or the budget arithmetic drifts.
- Do not change the `Limit:` wording. T123 revisits the warning; this task only proves
  it survives.

### Pause points

- none

### Out of scope

- Changing `chat.context_budget_tokens` or `chat.min_passages` (T122 measures first).
- Expanding each citation to its parent section on a report follow-up.
- The clarify prompt and the disagreement shape (T123).
- Any paid eval run.
