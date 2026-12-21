# T22 — Measure eval cost as a bill

**Status**: Done
**Feature**: F05
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T21
**Next**: T23
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Status History

| Date | Outcome | From | To | Notes |
| ---- | ------- | ---- | -- | ----- |
| 2026-12-19 | InProgress | Planned | InProgress | Started T22 slices S1–S4. |
| 2026-12-19 | completed | InProgress | Done | Eval cost is billed from recorded job spend and call-time sheets; docs and rules updated. |

## Description

Path: an eval run's cost is what it actually spent, not a bound. The runner records the
real cost of the answer and judge calls so the report states the bill and the cost cap
stops on actual spend.

## Root cause (exact code path)

1. `backend/cli/eval.go` `evalResearchBaseline` (lines 627–736) adds
   `evals.Cost(ans, prices) + jobCost` to `spent`, where `jobCost` is the whole
   configured `research.job_budget_usd` (default 0.25). `ans` holds only the judge
   call's usage (`JudgeAnswer` prices `Usage`/`JudgeCost`), while the research job's
   own model calls were made through a chain built with a nil usage recorder
   (`researchServiceDriver.RunJob`, `eval.go:525`, and `stack.NewResearchService`'s
   chain has no usage recorder), so the job's real spend is never read. Every
   research-arm question is therefore reported as `judge + 0.25`, i.e. a bound, not a
   bill (measured 2026-12-15: day's runs reported $5.14 against $2.72 billed).
2. `backend/evals/run.go` `Cost`/`Runner.cost` price `Usage.WithCost` at the peak
   sheet because no call timestamp is carried; the research engine prices each
   recorded usage record with `WithCostAt(..., rec.At)` through `usage.Recorder`
   (`backend/research/engine.go:210–215,317–323`) and stores the true sum on
   `research_jobs.spend_usd`, so the actual research spend is already available.
3. `backend/evals/run.go` `runOne` consumes `clarify.Engine` events and takes the
   answer call's `Usage` from `EventDone` (`run.go:300–307`), which is the actual
   answer-call usage; the judge usage is summed from every attempt
   (`run.go:420–430`), so the clarify/grounded arm is actual-spend except its
   unpriced-timestamp peak bias. The research arm is the bound.

## Requirements

- [x] Eval cost is measured as a bill from the recorded usage, not a bound.
- [x] The report states actual cost and the cap stops on actual spend.
- [x] Unit tests cover pricing the bill with a fake chain; no paid call in any test.
- [x] `make verify` green.

## Verification

- `make verify` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Absorbed from `FUTURE.md` (old F08). Extend `tributary-cli eval` and the existing
  runner; do not rebuild the harness.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-19
**Codebase snapshot:** F05 T21 complete on branch `v0b-F05-T20-stop-rewrite-loop` plus `v0b-F05-T21-stop-empty-news-scope`
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F05 (stage-local id)
**Task:** T22
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- Goal: replace the research arm's `cost + research.job_budget_usd` stand-in with the job's real spend, and carry call timestamps through the eval runner's pricing so the report's `cost_usd` is a bill. The cap stops on actual spend.
- Key files: `backend/cli/eval.go` (`evalResearchBaseline`, `researchServiceDriver`, `researchJobDriver`, `driveResearchJob`), `backend/cli/eval_research_test.go`, `backend/evals/run.go` (`Answer`, `Cost`, `Runner.cost`, `judge`, `judgeUngrounded`), `backend/evals/run_test.go` / `cost_judge_test.go`, `backend/evals/report.go` (cost wording), `backend/api` none.
- Invariants: no paid API in tests; use `model.MemRecorder` or a fake driver; never call `newResearchService` with real providers. `research_jobs.spend_usd` is the authoritative job bill in USD from every recorded step (engine commits it through `Finish`). The judge bill is `JudgeCost` priced by the judge model that answered (`JudgeProvider`/`JudgeModel`).

### Binding choices
- Add `SpendUSD float64` to `research_job` read interface (`researchJob` struct) and add `Get(ctx, id) (store.ResearchJob, error)` or a `Spend(ctx, id) (float64, error)` method on `researchJobDriver`; `researchServiceDriver` implements it from `Engine.Backend.Get`. `fakeDriver` gains a `spend float64` field.
- `driveResearchJob` returns `(state string, spend float64, err error)`; each terminal read calls `driver.Spend(ctx, job.ID)`. `evalResearchBaseline` then adds `evals.Cost(ans, prices) + jobSpend` per question, and the cap check uses `spent >= maxCost` before the next question. When the job runs, `spend` is read after terminal state; if a question fails mid-drive, the note includes spend if known.
- `Answer` gains `JudgeAt time.Time` (zero if unknown) and `At time.Time` (answer call completion time) — or keep it simpler: record `At` on the answer's `Usage` at the `EventDone` sink, and pass `At` into `judge`/`judgeUngrounded` from `time.Now()` if absent. `Cost`/`Runner.cost` use `WithCostAt(..., at)` so a run priced across a peak window is billed at the sheet in force at each call. `model.PriceTable.WindowAt` already exists; use `WithCostAt`.
- `Report` / `Answer` already carry `Usage` and `JudgeCost`; no schema break. `report.md` line `- Cost: $%.4f` stays.
- Document the fix in `docs/` only if a docs page states the old bound wording; check `docs/src/content/docs/` for eval cost text and update.

### Steps
1. Add a failing test in `backend/evals/cost_judge_test.go` (or a new `cost_bill_test.go`): a harness answer with `Usage{InputTokens:1_000_000}` at $1/Mtok and a judge with `JudgeCost{OutputTokens:1_000_000}` at $2/Mtok must price at $3, not the peak/other figure; assert `evals.Cost` and `Runner.Run`'s `TotalCostUSD` agree with hand arithmetic using `WithCostAt` at the call time → verify: fails before the fix.
2. Add a failing test in `backend/cli/eval_research_test.go`: a `fakeDriver` reporting `spend: 0.07` and a question whose judge cost is `0.01` must yield `BaselineResult.CostUSD == 0.08`, not `0.01 + 0.25`; and a second question exceeding `maxCost` must not run → verify: fails before the fix.
3. Implement `Spend` on `researchJobDriver`/`researchServiceDriver`, return spend from `driveResearchJob`, and replace `jobCost` addition in `evalResearchBaseline` with the per-job actual spend; track `spent` with actual numbers and keep the cap check on actual spend → verify: CLI tests pass.
4. Carry call timestamps into `Answer`/`judgeResult` and price `Cost` and `Runner.cost` with `WithCostAt`; keep `judgePricing` behavior; update all callers/tests → verify: `go test ./...` passes.
5. Update docs and `planning/FUTURE.md` if they still state the research arm is a bound; remove the stale `.cursor/rules/evals.mdc` bound note? (rules are updated by close-out, not execute) → verify: `make verify` green.

### Tests to add
- `TestCost_pricesAtCallTimeSheet` (evals): 1M input at $1 peak / $0.5 off-peak resolves by timestamp.
- `TestRunResearchBaseline_billsJobSpend` (cli): fake driver spend + judge cost equals reported `CostUSD`.
- `TestRunResearchBaseline_stopsAtActualSpend` (cli): cap stops before the second question once actual spend reaches it.
- `TestJudgeAnswer_carriesCallTime` (evals): judge cost records its call time.

### Commit subjects
1. `V0B F05 T22 S1 Price eval calls at the sheet in force when they ran.`
2. `V0B F05 T22 S2 Bill the research arm for each job's real spend.`
3. `V0B F05 T22 S3 Stop the eval cap on the billed spend.`
4. `V0B F05 T22 S4 Say eval cost is a bill in the docs.`

### Verify commands
- `make verify`

### Risks / pitfalls
- `researchServiceDriver.RunJob` runs steps using the service's chain; spend is read from the job row after each terminal state, so no recorder wiring is needed. If a job never reaches terminal, return the spend read so far with the error note.
- `model.PriceTable` with peak windows: zero `time.Time` prices at peak by design (`WithCostAt` comment says over-reporting stops early); passing actual times removes the padding.
- `evalAnswerBaseline` and comparison variants must keep working; `evals.Cost` is shared.
- No paid run in tests; `memStore`/`fakeDriver` only.

### Pause points
- none

### Out of scope
- Changing price tables, adding providers, or rebuilding the eval harness.
- Live paid eval runs (manual, explicit cap only).

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F05 T22 S1 Record the operating files and phase stubs. | ba8351c3 |
| S2 | V0B F05 T22 S2 Price eval calls at the sheet in force when they ran. | 3ebd377b |
| S3 | V0B F05 T22 S3 Bill the research arm for each job's real spend. | eaba3d78 |
| S4 | V0B F05 T22 S4 Say eval cost is a bill in the docs. | 604a3651 |
| S5 | V0B F05 T22 S5 Record close-out for the eval cost bill. | — |

## Verification

- `make verify` green (golangci-lint clean, comments clean, tests, web lint/build, go build).
- Definition of done: `planning/checklists/definition-of-done.md`.
- Added tests: `TestCost_pricesAtCallTimeSheet` (evals), `TestResearchJobSpend_returnsTheDriversSpend`, `TestResearchJobSpend_returnsZeroOnError`, `TestRunResearchBaseline_stopsAtActualSpend` (cli).
- Security: not applicable (no untrusted input beyond eval inputs, auth, or secrets).
- Observability: Nothing to observe — no new production path; CLI eval output unchanged.

## Learnings

The eval research arm now bills each job's recorded `research_jobs.spend_usd` plus judge cost, and `evals.Cost` prices answer and judge calls at the sheet in force when they ran, so `cost_usd` is actual spend and `--max-cost` stops on it.

## Manual test

1. Run `tributary-cli eval run --set backend/evals/sample/<set>.yaml --out /tmp/eval-out --max-cost 0.05` against the local stack.
2. Confirm the printed cost is a small actual figure (not a whole-number multiple of `0.25` per research question) and that the run stops before exceeding the cap, naming skipped questions in `report.md`.


## Files Modified

- `backend/evals/run.go`
- `backend/evals/cost_bill_test.go`
- `backend/cli/eval.go`
- `backend/cli/eval_research_test.go`
- `backend/cli/eval_spend_test.go`
- `docs/src/content/docs/evaluation.md`
- `.cursor/rules/evals.mdc`

## Notes

- Absorbed from `FUTURE.md` (old F08). Extend `tributary-cli eval` and the existing
  runner; do not rebuild the harness.
