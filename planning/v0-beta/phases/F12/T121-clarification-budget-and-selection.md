# T121 — Clarification budget and passage selection

**Status**: Done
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
| 2026-12-31 | completed | InProgress | Done | six slices; unit supplied recorded and carried into the trace, over-budget replay and reduced-set note proven | agent |
| 2026-12-31 | started | Planned | InProgress | reality check: ordering, budget walk, `Limit:` line and trace counts already shipped in T90–T98; this task adds the unit field and the over-budget replay proof | agent |

## Requirements

- [x] Passage selection is explicit and ordered: the cited passages the question
      names come first, then a search over the cited works uses whatever budget
      remains. The order is a named function with tests, not an incidental map
      iteration.
- [x] The unit supplied is a decision, not a default: chunk body or parent reading
      unit, chosen and recorded in this task with the reason. If parent units are
      supplied, the count that fit is recorded per run.
- [x] `chat.context_budget_tokens` is not changed by this task unless T122's
      measurement justifies it; the selection and ordering work first, so the
      measurement has something to measure.
- [x] When any cited passage is left out, the stored answer keeps the server-appended
      `Limit:` line naming how many of the report's cited passages it read. The line
      is never model-generated and never suppressed by the model.
- [x] A replay test proves a clarification with more cited passages than the budget
      holds reports the omitted count rather than silently dropping them, and that
      the passages the question names are the ones kept.
- [x] Trace/debug records the supplied count, the omitted count, the unit supplied and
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
| 1 | Record the clarification budget execution plan. | 83a5e2c2 |
| 2 | Record the clarification unit supplied in the selection. | 93b5c34d |
| 3 | Prove an over-budget report keeps the passages the question names. | (folded into S2) |
| 4 | Carry the clarification unit into the trace payload. | 24713783 |
| 5 | Prove the reduced-set line names the omitted count. | 116f767c |
| 6 | Record close-out for the clarification budget and selection. | — |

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

## Learnings

- **The reality check found most of the task already shipped.** T90–T98 landed the
  ordering (`rankCited`), the budget walk (`assembleBudgeted`), the server-appended
  `Limit:` line (`reducedSetNote`) and the trace counts. The stub was written before
  that PR existed, so its first four requirements described code that was already
  there. The remaining gap was narrower and more useful: nothing recorded *which unit*
  a passage reached the prompt as, which is exactly what T122's paired measurement
  needs to compare a body arm against a section arm.
- **Derive the unit from what landed, not from which function ran.** The first
  attempt set `Unit` at the two call sites and reported `section` for a report
  follow-up, because the test helper supplied no `ChunkTexts` and so fell through to
  expansion. Setting it inside `assembleBudgeted` from the passages actually appended
  fixed it and made the zero-budget path correct too — that path never calls
  `used.Take`, so a count-based check read `""`.
- **A test helper that omits a production dependency measures the wrong arm.** The
  clarify test helper built an engine with no `ChunkTexts`, while production wires
  `ChunkTexts: st.ChunkTextsByID`. Every assertion about supplied text was therefore
  exercising the section path. Wiring the helper the way production does is what
  makes the unit assertion meaningful.
- The unit supplied stays the chunk body, with the measured reason recorded in the
  intent: expanding every cited section spent the whole 16,000-token allowance on a
  handful of passages. `chat.context_budget_tokens` is untouched; T122 measures
  whether that holds.

## Verification

- `make verify` green (golangci-lint, `go test ./...`, web lint and build, boundary,
  comment, subject and e2e static checks, private-term and fixture-term scans).
- New tests: `TestClarifyKeepsTheNamedCitedPassagesAndReportsTheRestOmitted` (60 cited
  sources, 16,000-token budget, asserts the two question-named chunks survive, the
  rest are counted omitted, and the unit is `chunk`);
  `TestReducedSetNoteNamesTheOmittedCount` (four cases: reduced, full, corpus, empty);
  the corpus-scope assertion in `TestInitialRetrieve_budget` and the `unit` field in
  `TestClarifyRecordsWhatItSupplied`.
- Definition of done applied: acceptance criteria checked, behaviour covered by tests
  that failed before the change, no debug output or secrets, no route change so
  `backend/openapi.yaml` is unchanged, README needs no change (no operator command,
  flag or default moved), and the new trace field is documented in
  `docs/src/content/docs/reference/debug-export.md`.
- Security: reviewed — no untrusted input, auth or secret handling touched; the change
  adds an enum-shaped field to an existing struct.
- Observability: the `context_budget` log line already carries the counts; the new
  `unit` field is in the clarify trace payload, which is the debug-export surface.
- Dialectic: Mode A had no trigger (no debugging over five minutes, no external docs,
  one corrective attempt on the unit derivation, root cause visible from the failing
  assertion). Mode B encoded one map entry in `harness.mdc`.

## Manual test

1. Start the local development stack from the deployment directory and sign in.

   Success: `api`, `auth`, `db` and `web` all report healthy, and the dev site
   loads the sign-in page.

2. Run a literature-review question, wait for the report, then ask a follow-up that
   names something specific from one of its sources.

3. Open the job's debug export and read the `clarify` trace row:

   ```bash
   curl -s -H "Authorization: Bearer $ADMIN_TOKEN" \
     localhost:8081/v1/admin/jobs/<job-id>/debug \
     | jq '.jobs[0].trace[] | select(.stage=="clarify")'
   ```

   Success: the row carries `"unit":"chunk"` beside `report_cited`, `report_supplied`,
   `supplied` and `omitted`.

4. Ask a corpus question in a new conversation (no report attached) and read its trace
   the same way.

   Success: that row carries `"unit":"section"`, because a corpus answer expands
   parent sections rather than supplying chunk bodies.

5. Force a reduced set to see the `Limit:` line: ask a follow-up on a report that
   cites many passages while the budget is small, for example by temporarily setting
   `chat.context_budget_tokens: 16000` and asking about a report that cited more than
   forty.

   Success: the stored answer ends with `Limit: this answer read N of the report's M
   cited passages; the rest were left out for length, so an absence here is not
   evidence about the report.`
