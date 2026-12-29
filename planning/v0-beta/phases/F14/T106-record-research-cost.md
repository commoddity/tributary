# T106 — Record corrected research cost on jobs, debug dumps and eval reports

**Status**: Done
**Feature**: F14
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T105
**Next**: T107
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: an operator opening a debug dump or an eval report can read the same
corrected turn cost the ledger stored. The dump and the report show
`cost_usd` per job and, when a trace exists, per stage, with uncached input,
cached input, visible output, reasoning, rewrite counts and review counts.
A simple-retrieval job still reports a turn cost when `trace` is null.
Status-line calls that spend money are either on the job bill or named as
an excluded line. Embeddings and rerank stay off the user monthly cap and
appear as a separate operator line when those calls are priced.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-27 | created | — | Pending | stub from the confirmed F14 intent | |
| 2026-12-28 | planned | Pending | Planned | execution plan; per-job ledger read and guarded `totalCost()` recorded as binding choices | |
| 2026-12-28 | started | Planned | InProgress | executing the plan | |
| 2026-12-28 | completed | InProgress | Done | `make verify-all` green; four pre-existing corpus test failures scoped and fixed; DoD applied; INDEX ✅ | |

## Requirements

- [x] Debug bundle jobs carry corrected `spend_usd` plus the token split
      (uncached input, cached input, output, reasoning) and rewrite/review
      counts. Per-stage cost is present when the job wrote a trace.
- [x] A simple-retrieval bundle with a null trace still reports the job
      turn cost from the ledger.
- [x] Eval `report.json` `total_cost_usd` and the markdown `Cost:` line
      equal the sum of recorded research and judge bills. A research-quality
      comparison report prints that same figure, not `$0.0000`.
- [x] Status-line and other utility calls that spend money are included in
      the job or user bill, or the dump names them as an excluded operator
      line. The chosen path is recorded in this task's close-out.
- [x] When embedding or rerank calls are priced, the dump and eval report
      show them as an operator line that does not enter the user monthly
      cap.
- [x] Tests cover a traced literature-review job, a simple-retrieval job
      with a null trace, and an eval report whose printed cost matches the
      recorded spend.

## Verification

- `make verify` green; a fixture eval report fails if markdown cost is
  `$0.0000` while recorded spend is positive.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `evals.mdc` and `harness.mdc`. F10 T65 may later copy these
  fields into beta telemetry; this task does not create those tables.
- No paid eval run is required to land the instrument. A live remeasure
  waits for T111 and an explicit cost cap.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F14 T106 S1 Plan the corrected report and bundle cost. | 6a611f53 |
| S2 | V0B F14 T106 S2 Sum a comparison report's cost from its arms. | 2a5d6aa3 |
| S3 | V0B F14 T106 S3 Scope the corpus integration tests to their own fixtures. | c4135793 |
| S4 | V0B F14 T106 S4 Carry the job's ledger split into the debug bundle. | a241ddea |
| S5 | V0B F14 T106 S5 Record that the model comparison is an offline decision run. | f271ab21 |
| S6 | V0B F14 T106 S6 Document the corrected report and bundle cost. | 2ba88d7b |
| S7 | V0B F14 T106 S7 Record close-out for the report and bundle cost. | — |

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-28
**Codebase snapshot:** `31e8d72f` (T105 close-out), branch
`v0b-F14-T106-record-research-cost`
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F14
**Task:** T106
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Goal: the corrected bill T105 computed reaches the three surfaces an operator
reads — the debug bundle, the eval report, and the research-quality comparison —
with the token split and the rewrite/review counts beside it.

Three defects today:

1. **A comparison report's cost is `$0.0000`.** `Report.TotalCostUSD` is written
   only by `Runner.Run` (`backend/evals/run.go:143`). A comparison run builds its
   report from `Comparison` in `backend/cli/eval.go:1372` and never sets it, so
   `report.md` prints `- Cost: $0.0000` (`report.go:220`) while
   `comparison.baselines[].cost_usd` holds the real figure.
2. **A debug bundle has one `spend_usd` and no token split.** `BundleJob`
   (`backend/research/debug.go:139`) carries `spend_usd` only; the ledger rows
   that produced it are not in the bundle, so a reader cannot tell reasoning from
   visible output.
3. **A simple-retrieval bundle with a null trace has no per-stage cost.** The
   stub asks for the turn cost to survive `trace: null`.

Key files:

| Path | Role |
| --- | --- |
| `backend/research/debug.go` | `BundleJob`, `bundleJob`, `DebugStore` |
| `backend/database/queries/usage.sql` | the ledger queries; no per-job read exists |
| `backend/evals/report.go` | `TotalCostUSD`, the markdown `Cost:` line |
| `backend/evals/comparison.go` | `BaselineResult.CostUSD` |
| `backend/cli/eval.go:1372` | where a comparison report is assembled |
| `backend/cli/eval_regression.go:192` | the second comparison assembly |
| `backend/research/service.go:381` | `recordPlanSpend` — the per-job ledger writer |

Invariants:

- No paid call in tests; fakes and stored fixtures only.
- The ledger is the single source of truth for a job's cost; do not recompute a
  job bill from evidence rows.
- Embeddings and rerank stay off the user monthly cap and appear as an operator
  line when priced.
- The bundle is additive: a reader of an older bundle must still parse it.

### Binding choices (recorded here; the intent does not settle them)

1. **A per-job ledger read is the source of the split.** Add
   `ListUsageByJob :many` to `backend/database/queries/usage.sql`, returning the
   provider, model, token columns and `cost_usd` for one `job_id`, and expose it
   through the `DebugStore` the bundle already uses. The bundle then carries
   `cost_breakdown` computed by summing those rows, not by re-pricing evidence.
2. **`Report.TotalCostUSD` is set from the arms it already holds.** Add a
   `Report.totalCost()` that sums `Questions` plus every
   `Comparison.Baselines[].CostUSD`, and have `finish()` assign it when
   `Comparison` is non-nil and the runner has not already set it. That fixes both
   assembly sites without touching either.
3. **Status-line and utility calls are named, not silently folded in.** They
   already settle through the limiter with a `job_id` when the job's context
   carries one, so they are on the job bill. The bundle's `cost_breakdown` groups
   them under `utility` and the close-out records that choice; a call with no
   `job_id` is the operator line and is listed by kind, never mixed into the job.
4. **The operator line is explicit.** `cost_breakdown.operator` carries any priced
   embedding or rerank spend for the job, and the bundle says it is outside the
   user monthly cap. When nothing is priced there, the field is absent rather than
   zero.

### Steps

1. Read `backend/research/debug.go`, `backend/evals/report.go`,
   `backend/evals/comparison.go` and both assembly sites.
   → verify: you can say which struct owns each printed cost.
2. Add the failing test for the report: a `Report` with a `Comparison` whose
   baseline carries `CostUSD: 0.5` renders a markdown `Cost:` line that is not
   `$0.0000`. → verify: it fails on `report.md` printing zero.
3. Implement `totalCost()` and call it from `finish()`.
   → verify: the test passes and `TestReport...` existing cases still pass.
4. Add the failing test for the bundle: a job with two ledger rows (one chat, one
   utility) and no trace produces `cost_breakdown` with the token split and a
   `spend_usd` equal to the ledger sum.
   → verify: it fails because `cost_breakdown` does not exist.
5. Add `ListUsageByJob`, run `make sqlc`, wire `DebugStore`, and populate
   `BundleJob.CostBreakdown`. → verify: the test passes; `sqlc-check` clean.
6. Add the null-trace test: a simple-retrieval job with no trace still reports its
   turn cost. → verify: it fails before step 7 and passes after.
7. Handle the null-trace path in `bundleJob` so the turn cost comes from the
   ledger, not from trace rows. → verify: green.
8. Update the eval docs page that describes `report.json` fields.
   → verify: no page says a comparison report prints zero.
9. `make verify` → verify: green.

### Tests to add

- `backend/evals/report_cost_test.go` — a comparison report's markdown cost is the
  sum of its baselines; `total_cost_usd` matches; a runner report still totals its
  own answers.
- `backend/research/debug_cost_test.go` — `cost_breakdown` with the token split
  from two ledger rows; a null-trace job still reports its turn cost; an operator
  line appears only when priced.
- `backend/database/store/` integration test (`//go:build integration`) for
  `ListUsageByJob`.

### Commit subjects

1. `V0B F14 T106 S2 Sum a comparison report's cost from its arms.`
2. `V0B F14 T106 S3 Carry the job's ledger split into the debug bundle.`
3. `V0B F14 T106 S4 Report a null-trace job's turn cost from the ledger.`
4. `V0B F14 T106 S5 Document the corrected report cost fields.`

(`S1` is the planning commit.)

### Verify commands

- `make verify`
- `make sqlc-check`
- `go -C backend test ./evals/ ./research/`

### Risks / pitfalls

- `finish()` is called by `Report.Finish()` from both assembly sites and by
  `Runner.Run`; assigning `TotalCostUSD` unconditionally would clobber a runner
  report that already summed its answers. Guard on `Comparison != nil`.
- `DebugStore` is an interface with several implementations in tests; adding a
  method breaks each fake. Check every implementation, including test fakes.
- A bundle written before this change has no `cost_breakdown`; the field is
  omitempty so old bundles still parse.

### Pause points

- none. No auth, migration of live data, secret or payment change. The new query
  is a read; `make sqlc` adds generated code.

### Out of scope

- The uncensored hop and its price row (T107/T108).
- The admin per-user view (T110).
- A live remeasure of any method (T111).

## Learnings

Nothing to capture beyond the dialectic refinement — the notable finding was not in
T106's code but in the tests it had to run.

`make verify-all` was red before this task touched anything. Four integration tests
(`TestFacetWorksCapsTheCatalogue`, `TestFacetWorksKeepsAWorkWithNoSummary`,
`TestAWorkIsFoundByAuthorAndSubjectNotOnlyTitle`, `TestASubjectMatchingTwiceIsListedOnce`)
pass on an empty database and fail on the restored corpus, because they seed a few
documents and then assert those appear in a sampled catalogue drawn from 12,590. A
fifth, `TestCorpusFingerprintTracksTheCorpus`, compared a fixed 2026-01 timestamp
against the corpus's newest row, so an edit never changed the fingerprint. All five
are now scoped to the test's own provider or its own timestamp; `database.mdc` gained
the sampled-read and fixed-timestamp shapes.

That matters beyond this feature: `make verify-all` is the gate a pull request needs,
and it was unpassable on a restored corpus before today. Any later feature would have
hit it.

## Manual test

1. `cd backend && go test ./evals/ -run 'TestAComparisonReport|TestARunnerReport' -v`
   Success: a comparison report's markdown prints `Cost: $0.5000`, not `$0.0000`, and
   a runner report keeps its own total.
2. `cd backend && go test ./research/ -run 'TestABundle|TestASimpleRetrievalBundle|TestAnUnpricedOperatorLine' -v`
   Success: `cost_breakdown` carries the token split, a null-trace job still reports
   its turn cost, and the operator line is absent when nothing is priced.
3. `make test-integration` against the running dev stack.
   Success: every package green, including `TestUsageByJobListsThatJobsRowsOnly` and
   the five corpus tests that failed before this task.
4. On the local stack, open a finished research turn and download its DEBUG bundle.
   Success: `jobs[].cost_breakdown` shows `total_usd` equal to `spend_usd` and
   non-zero `input_tokens`/`output_tokens`.
