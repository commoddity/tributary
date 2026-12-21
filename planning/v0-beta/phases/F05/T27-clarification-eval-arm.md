# T27 — Add the clarification eval arm

**Status**: Done
**Feature**: F05
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T26
**Next**: T28
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no
## Description

Path: the clarification answerer is evaluated alongside research reports, so a
follow-up question's cited answer is measured by the same instrument.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F05 intent | |
| 2026-12-19 | planned | Pending | Planned | plan recorded | |
| 2026-12-19 | started | Planned | InProgress | executing T27 | |
| 2026-12-19 | completed | InProgress | Done | all acceptance criteria met; verify green | |

## Requirements

- [x] A clarification eval arm exists for grounded short answers scored against the
      clarification rubric.
- [x] Unit tests cover the arm with fakes; no paid call in any test.
- [x] The arm reports its cost and shares the runner's explicit cap.
- [x] `make verify` green.

## Verification

- `make verify` green on 2026-12-19: golangci-lint 0 issues, lint checks clean, `go test ./...` ok, web build ok, Go build ok.
- Definition of done: `planning/checklists/definition-of-done.md` applied.
- Security: not applicable — no untrusted input, auth, or secrets changed.
- Observability: `BaselineClarification` runs the report-scoped path via `Clarify` hook and judges under `ModeGrounded`; no paid call in tests.
- Docs: `docs/src/content/docs/evaluation.md` updated for the `clarification` baseline and rubric/cost/cap behavior.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F05 T27 S1 Record the execution plan for the clarification eval arm. | c340167d |
| S2 | V0B F05 T27 S2 Add the report-scoped clarification eval arm. | e4244790 |
| S3 | V0B F05 T27 S3 Document the clarification arm and close out. | — |

## Learnings

- `BaselineClarification` is a fourth baseline (`ScoresAnswers() == true`, `ScoresRetrieval() == false`) that reuses `groundedDimensions` + `citation_mechanics` by judging a `Mode: ModeGrounded` question copy, keeping the rich clarification rubric instead of adding an unvalidated dimension.
- The clarification arm needs a finished report; a `reportReader` seam (`fakeReportReader` in tests, `storeReportReader` in production) keeps `store.Store` out of unit tests. Follow-up questions reuse a parent's finished report from `finished[]` to avoid redundant jobs.
- `Runner.Run` already enforces the per-question cost cap via `overCap()` before each question, recording skipped IDs in `report.Skipped`; the clarification CLI arm mirrors that with `spent >= maxCost` and names the capped question.

## Files Modified

- `backend/evals/baseline.go`
- `backend/evals/baseline_test.go`
- `backend/evals/comparison.go`
- `backend/evals/run.go`
- `backend/evals/run_test.go`
- `backend/cli/eval.go`
- `backend/cli/eval_spend_test.go`
- `docs/src/content/docs/evaluation.md`
- `planning/v0-beta/phases/F05/T27-clarification-eval-arm.md`
- `planning/v0-beta/phases/INDEX.md`

## Notes

- Absorbed from `FUTURE.md` (old F10: clarification eval arm).
- `backend/evals/run.go` already runs grounded answers (`ModeGrounded`); this task makes
  the clarification arm reachable and reportable.
- Reality check 2026-12-19: `BaselineGrounded` already runs the clarification answerer
  (`clarify.Engine.Answer` over corpus-wide retrieval) through `evalAnswerBaseline`, and
  `evals.Runner` judges `ModeGrounded` on the clarification rubric. What is missing is
  the report-scoped arm the old F10 deferral describes (`FUTURE.md` at `d96e5279`):
  a `clarification` baseline that answers a follow-up from a finished report's stored
  citations (`clarify.Engine.Gather` over the report's cited documents, then
  `clarify.Engine.AnswerFrom`), judges it on the existing grounded dimensions, reports
  its own cost, and shares `--max-cost` with the other arms. `EvalReport`/`baseline.go`
  has no `clarification` baseline; `evalAnswerBaseline` always answers from the whole
  corpus; the runner has no per-answer cap check, so the grounded/plain arms currently
  do not stop between questions the way the research arm does.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-19
**Codebase snapshot:** F05 T26 complete at `98fd1d1f`; `BaselineGrounded` and
`BaselinePlainLLM` run through `evalAnswerBaseline`/`evals.Runner`; `BaselineResearch`
runs through `runResearchBaseline`; `Question.Scorable()` exists; `clarify.Engine`
exposes `Answer`, `Gather` and `AnswerFrom`.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F05 (stage-local id)
**Task:** T27
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- Goal: a clarification eval arm (`--baselines clarification`) measures the
  report-scoped clarification path: for a set's questions, a follow-up is answered
  only from a finished report's cited evidence — `clarify.Engine.Gather(ctx, question,
  rep.Sources, documents)` then `clarify.Engine.AnswerFrom(ctx, question, passages, 0,
  sink)` — and judged on the existing clarification rubric (`ModeGrounded` dimensions
  from `ApplicableDimensions`). It reports its own cost, includes that cost in the
  comparison, and shares the runner's explicit `--max-cost` cap with the other arms.
- Key files:
  - `backend/evals/baseline.go` — add `BaselineClarification Baseline = "clarification"`,
    register it in `validBaselines`, make `ScoresRetrieval()` false for it (it searches
    only the report's cited documents, not an arbitrary gold), and `ScoresAnswers()`
    true. Update the closed-set test in `backend/evals/baseline_test.go`
    (`TestBaselines_stayInsideThisInstance`) to expect four names in sorted order:
    `clarification`, `grounded`, `plain_llm`, `research`.
  - `backend/evals/run.go` — add an optional `Clarify` hook to `Options`:
    `Clarify func(ctx context.Context, q Question) (text string, passages []Passage, usage model.Usage, provider, modelName string, at time.Time, err error)`.
    When `Baseline == BaselineClarification` and the hook is set, `runOne` calls it instead
    of `Engine.Answer`; everything else (capture, attribution, `judge`, reading verdicts,
    `MechanicsVerdict`, cost) stays the same. Also add a per-answer cap check in `Run`:
    pass each answer's cost through the existing `r.add(cost)` and stop before the next
    question when `r.overCap()` (already checked at the top of the loop), and record what
    was skipped in `report.Skipped`. No new cost model: `Runner.cost` prices answer and
    judge usage with `Prices`.
  - `backend/cli/eval.go` — add `evalClarificationBaseline(ctx, d, chain, maxCost)` and
    dispatch `case evals.BaselineClarification:` in `evalBaselines`. The arm:
    1. Builds the same `clarify.Engine` as the grounded arm (`NewEngine`, `Budget` from
       `ChatContextBudgetTokens`/`ChatMinPassages`).
    2. For each `q.Scorable()` question with `q.Mode == evals.ModeResearch` (a
       report-scoped clarification is a follow-up on a research report; skip other modes
       with a note), creates/finishes a parent provider through the existing
       `researchJobDriver` (`startResearchJob` + `driveResearchJob`, same as
       `runResearchBaseline`) OR — when the driver returns no report (unit tests/failed
       job) — uses the stub report the test supplies. The real path: read
       `d.st.LatestReport(ctx, job.ID)`, collect unique non-zero `src.DocumentID`s, call
       `engine.Gather(ctx, q.Question, rep.Sources, documents)`, then
       `engine.AnswerFrom(ctx, q.Question, gathered, 0, sink)` capturing tokens, usage,
       provider/model and passages.
    3. If the question has `FollowUpOf`, reuse its parent's report instead of starting a
       new job when the parent already finished in this run (mirroring
       `finished[q.FollowUpOf]` in `runResearchBaseline`), so a follow-up pair is scored
       as a clarification on its parent report.
    4. Costs: add the clarification call's `Answer` usage (priced with
       `evals.Cost`) plus the judge's cost; add the parent report job's spend for a
       question that ran a job (from `driver.Spend`). Stop before the next question if
       total spend `>= maxCost`, and add a note naming the capped question.
    5. Judge through an `evals.Runner` with
       `Options{Baseline: evals.BaselineClarification}` and `JudgeAnswerWith` (or the
       same `judge` path as `runResearchBaseline`), and record
       `out.Dimensions = dimensionRatesOf(out.Answers)`, `out.Questions = len(out.Answers)`
       and `out.CostUSD = spent`.
    - Add `evals.BaselineClarification` to `evalDryRun`'s note if it enumerates baselines,
      and to `comparableQuestions` only if the arm runs a different question subset (it
      should run `Scorable` + `ModeResearch`, same count as the research arm).
  - `backend/evals/run_test.go` / `backend/cli/eval_spend_test.go` — fakes only:
    `search.FakeRetriever` with a hit/expand, `model.NewFake` scripted chat replies for
    clarify + judge, and a `stubSpendDriver` returning a scripted state/spend; no HTTP,
    no DB, no paid call.
  - `docs/src/content/docs/evaluation.md` — add `clarification` to the baseline table
    and explain that it answers from a finished report's cited evidence (`Gather` +
    `AnswerFrom`) and is scored on the clarification rubric; state it shares the cap and
    reports cost. Update the `TestBaselines_stayInsideThisInstance` count if mentioned.
- Invariants:
  - A baseline must stay inside this instance — no outside search service, no corpus
    name, no hardcoded title.
  - No test, lint or CI step calls a paid API.
  - The judge must see the passages the answer model saw (`Runner` captures
    `clarify.Passage`s and converts with `ToPassages`/`RenumberPassages`).
  - Cost is billed from recorded usage (`evals.Cost`) and the cap stops before the next
    question; a model with no `models.prices` row refuses to start (`RequirePrices`).
  - `ApplicableDimensions` decides the rubric in code: `ModeGrounded` uses
    `groundedDimensions` + `citation_mechanics`; a `clarification` answer is judged with
    `q.Mode` set to `ModeGrounded` (build the judge question copy with
    `Mode: evals.ModeGrounded` so the clarification rubric applies even when a set's
    question is declared `ModeResearch`).
  - Keep report ordering deterministic; do not change the sample question sets.

### Binding choices
- **`clarification` is a fourth baseline, not a rename of `grounded`.** `grounded` stays
  the corpus-wide one-retrieval-one-generation comparison arm; `clarification` is the
  report-scoped arm: a follow-up answered only from a finished report's cited works
  (`Gather` + `AnswerFrom`). This is the old F10 deferral's design and keeps `grounded`
  comparable across old reports.
- **Clarification is scored on the existing clarification rubric.** Reuse
  `groundedDimensions` + `citation_mechanics` by judging the clarification answer under
  a question copy with `Mode: ModeGrounded`; do not add a new dimension, because the
  clarification rubric already covers faithfulness, citation precision, attribution,
  completeness, abstention, scholarship and mechanics. (The old FUTURE note suggested an
  evidence-confinement dimension; the existing grounded rubric plus `Gather`/`AnswerFrom`'s
  report-scoped prompt already scores whether the answer used the report's evidence, and
  adding an unvalidated dimension would be a score with no controls.)
- **Cost shares one explicit cap.** The clarification arm's `--max-cost` covers its
  clarification call, judge call and any parent report job spend; the comparison report
  shows the arm's `CostUSD`; the cap stops before the next question and names it in
  `Notes`/`Skipped`.
- **Report context comes from a real research job when a driver is available, and a
  scripted report in tests.** In `evalClarificationBaseline`, the production path starts
  a research job through `researchJobDriver`, reads its latest report, and gathers the
  report's cited documents; the CLI test injects a `stubSpendDriver` whose `LatestReport`
  / report is supplied by a small fake store seam (or by an injectable `reportFor`
  function on the arm) so no DB is needed.
- **No retrieval score for the clarification arm.** It searches only a report's cited
  documents, which is not a gold retrieval query; `ScoresRetrieval()` stays false and
  its recall columns stay dashes.

### Steps
1. **Failing tests first.**
   - `backend/evals/baseline_test.go`: update `TestBaselines_stayInsideThisInstance`
     to expect `[]string{"clarification", "grounded", "plain_llm", "research"}`, and
     add a case to `TestParseBaselines` accepting `clarification` and asserting
     `BaselineClarification.ScoresAnswers()` is true and `ScoresRetrieval()` false.
   - `backend/evals/run_test.go`: add `TestRunner_clarificationUsesTheClarifyHook` —
     harness with `Baseline: evals.BaselineClarification`, a `Clarify` hook that returns
     a scripted answer and one passage, a scripted judge for a `ModeGrounded` question;
     assert the answer text/passages come from the hook, the judged verdicts are the
     grounded dimensions, and the report cost includes the hook's usage plus the judge.
     Also add `TestRunner_stopsAtCapBetweenQuestions` — two questions where the first
     answer costs more than `MaxCost`; assert the second is skipped and named in
     `Skipped`.
   - `backend/cli/eval_spend_test.go`: add
     `TestEvalClarificationBaseline_answersFromTheReport` — a two-question set with a
     `ModeResearch` question and a `FollowUpOf` question, a fake driver + fake report,
     and a scripted clarify chain; assert the arm calls `Gather`/`AnswerFrom` (observable
     by the fake retriever seeing only the report's document ids), returns one answer per
     question, reports `CostUSD > 0`, and stops before the second question when the cap
     is below the first's cost.
   → verify: the new tests fail for the intended reason (no `BaselineClarification`, no
   `Clarify` hook, no cap skip).
2. Add `BaselineClarification` and its properties in `backend/evals/baseline.go`; add the
   `Clarify` hook and the cap semantics in `backend/evals/run.go`.
   → verify: step 1 `evals` tests pass; existing evals tests still pass.
3. Implement `evalClarificationBaseline` in `backend/cli/eval.go` and dispatch it from
   `evalBaselines` (and `evalDryRun` usage text if needed). Keep `evalAnswerBaseline`
   unchanged for `grounded`/`plain_llm`. Use `evals.NewRunner` with
   `Baseline: evals.BaselineClarification` and `JudgeAnswerWith` for judging, so the
   clarification rubric applies to the clarification answer and the judge sees the
   gathered passages.
   → verify: step 1 CLI test passes; `go test ./cli/... ./evals/...` green.
4. Update `docs/src/content/docs/evaluation.md` baseline table and add a short
   "Clarification arm" paragraph: report-scoped answers from a finished report's cited
   evidence, clarification rubric, reports cost, shares `--max-cost`.
   → verify: `make verify`.
5. Close out: mark Requirements `[x]`, fill Verification/Commits/Learnings/Files
   Modified in this task file, mark `T27` `✅` in
   `planning/v0-beta/phases/INDEX.md`.
   → verify: `make verify`.

### Tests to add
- `TestBaselines_stayInsideThisInstance` update + `clarification` parse/property cases
  (`backend/evals/baseline_test.go`).
- `TestRunner_clarificationUsesTheClarifyHook` and
  `TestRunner_stopsAtCapBetweenQuestions` (`backend/evals/run_test.go`).
- `TestEvalClarificationBaseline_answersFromTheReport`
  (`backend/cli/eval_spend_test.go`).

### Commit subjects
1. `V0B F05 T27 S1 Record the execution plan for the clarification eval arm.`
2. `V0B F05 T27 S2 Add the report-scoped clarification eval arm.`
3. `V0B F05 T27 S3 Document the clarification arm and close out.`

### Verify commands
- `make verify`

### Risks / pitfalls
- The clarification answerer's `AnswerFrom` writes events via a sink; capture tokens and
  `EventDone` usage exactly as `Runner.runOne` does, and call `OnPassages`/`OnRenumber`
  through the engine so `Passages` are renumbered with `ToPassages` +
  `RenumberPassages`.
- `Gather` returns an empty `Context` when the report cites no documents; treat that as
  an abstention/no-answer (`streamNotCovered` produces an abstention text) so the arm
  scores abstention rather than erroring.
- A `ModeResearch` question in a set means the parent report shape; the clarification
  answer itself is judged under a `ModeGrounded` question copy so the clarification
  rubric applies.
- `DimensionRates` / `dimensionRatesOf` must be used consistently; the research arm's
  `BaselineResult` shape is the model to copy.
- Do not add a paid call in any test; use `model.FakeCaller`/`model.NewFake` and
  `search.FakeRetriever` only.
- Keep the baseline set closed: `clarification` must be added to `validBaselines`,
  `KnownBaselines`, and the agnosticism test.

### Pause points
- none

### Out of scope
- Adding a new judge dimension (e.g. evidence-confinement) or changing the rubric.
- Running a paid eval against the home corpus.
- Changing `grounded` or `plain_llm` arm behaviour.
