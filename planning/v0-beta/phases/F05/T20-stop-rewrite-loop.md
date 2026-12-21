# T20 — Stop the write-review rewrite loop

**Status**: Done
**Feature**: F05
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T19
**Next**: T21
**Layer**: L4
**Behavior change**: yes
**Irreversible**: no

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-19 | planned | Pending | Planned | Execution plan added | |
| 2026-12-19 | completed | InProgress | Done | Budget route and rewrite loop fixed | |

## Description

Path: after the first report is written and emitted, the research job either reaches a
bounded finishing review or gives up cleanly. It never rewrites the same report
repeatedly, never loops on an illegal transition, and stops spending when the job
budget is reached.

Observed failure (2026-12-17): a `compare-sources` job with a $0.25 budget and one
focused-work plan wrote revision 1 in 62 seconds (16:31:33Z). Review found 5 gaps and
2 unsupported claims; one gap harvest added evidence; the rewrite wrote revision 2 at
16:36:53Z. That rewrite's cost pushed the job over budget. The worker then re-claimed
the same job in `writing` and issued 12 more full write calls (14 writes total, about
22 minutes, ~903k input / ~56k output / ~258k reasoning tokens) until the job was
manually cancelled at 17:03:05Z. Stored `spend_usd` never rose past 0.236833 because
every failed transition returned before committing spend, so the cap never took
effect. Each repeated write was still paid to the provider.

## Root cause (exact code path)

1. `Service.writeStep` returns `StepResult{Next: Reviewing}` after saving a report
   (`backend/research/service.go` around lines 657-702; return at ~696).
2. `Engine.run` computes `spend := job.SpendUSD + result.SpendDelta` and, when
   `spend > job.BudgetUSD`, replaces the transition with:
   `next = BudgetRoute(evidence); reason = "budget_exhausted"`
   (`backend/research/engine.go` lines 237-244).
3. `BudgetRoute` only takes `evidenceCount` and returns `Writing` whenever evidence
   exists (`backend/research/state.go` lines 75-81). It does not know the source state.
4. On a rewrite step the job is already in `writing`, so `Allowed(writing, writing)` is
   rejected by the `from == to` guard (`state.go` lines 51-73; call at
   `engine.go` lines 249-252).
5. When `Allowed` fails, `Engine.run` only releases the lease and returns the error
   (`engine.go` lines 249-252). It never calls `Backend.Finish`, so neither the new
   spend nor any terminal state is persisted. The job stays runnable in `writing` at
   the old `spend_usd`; the worker immediately re-claims it and pays for another full
   write. This repeats without bound.

Related defects found while tracing the run:

- `BudgetRoute` is also unsafe from `reviewing`: a review that pushes spend over
  budget can be routed to `writing`, which may be legal and starts another write
  round instead of finishing.
- `Service.writeStep` marks a report partial only when
  `job.State == "writing" && job.Error == "budget_exhausted"` (`service.go` ~669).
  A `writing` step that exceeds its budget is routed terminal after the report was
  saved, and `Engine.run` sets `errText` only when `next == Failed`
  (`engine.go` ~253-256), so the partial flag is not guaranteed on that path.
  `budget_exhausted` is really only the reason string passed to `Finish`; the
  `job.Error` field is set only when `next == Failed`, so `deps.Partial` can never be
  true for a budget stop that finishes as `done` unless the condition is changed.
- `reviewStep` allows a rewrite (`draftNotes` branch) without an explicit budget check,
  unlike the gaps branch which checks `job.SpendUSD < job.BudgetUSD`
  (`service.go` ~805-818). The engine budget override must remain the hard stop even
  if the review decides work remains; without the guard, a review over budget could
  return `Next: Writing` and be routed from `reviewing` to `writing` by
  state-blind `BudgetRoute`, starting another write round.

## Requirements

- [x] `BudgetRoute` is state-aware (or the engine selects a budget route with the
  current state) and always returns a state `Allowed` permits from the current state.
  The transition table (`backend/research/state.go`) allows only
  `writing → reviewing` (or `failed`), so a budget stop while in `writing` must route
  to `reviewing` (to finish with the saved report) or `failed`; it must NEVER route
  `writing → writing` or the illegal `writing → done`. From `reviewing`, a budget stop
  must route to `done` (or `failed` if no report exists), never back to `writing`.
  From `harvesting` with evidence, `writing` remains valid; with no evidence, `failed`.
- [x] A budget-exhausted step always commits its spend and transition through
  `Backend.Finish` (or fails deterministically if the transition is impossible). The
  job can never be left runnable in its current state at the old spend.
- [x] An illegal transition on the post-step path is surfaced as a deterministic
  failure via `FailStep`/failure logging, never a release-and-return that lets the
  worker re-claim and repeat the same paid step.
- [x] A report written before budget exhaustion remains the latest report and is not
  overwritten or lost; if the report should be shown partial, the partial flag is set
  on a path that can actually observe budget exhaustion (do not leave a dead
  `job.Error` check).
- [x] Review-driven rewrite remains bounded to one rewrite round and still honors the
  review caps; a regression test reproduces the observed sequence (review with gaps
  and unsupported claims, gap harvest, one rewrite, spend over budget) and proves
  exactly one rewrite write call and a legal terminal state.
- [x] Unit tests cover: budget route from `writing`/`reviewing`/`harvesting` with and
  without evidence; `Engine.run` committing spend and ending the job when a `writing`
  step exceeds budget; illegal-transition path not leaving the job runnable; existing
  budget and review-cap tests updated for the new `BudgetRoute` signature.
- [x] All tests use scripted fake models/steps; no paid API call in any test.
- [x] `make verify` green.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F05 T20 S1 Record the operating files and phase stubs. | 30b2b100 |
| S2 | V0B F05 T20 S2 Route budget stops through legal states. | 0a3adc8a |
| S3 | V0B F05 T20 S3 Stop paid review and rewriting past the budget. | 517cd6c9 |
| S4 | V0B F05 T20 S4 Document the state-aware budget route. | 389a0ea0 |

## Verification

- `make verify` green (golangci-lint clean, comments clean, tests, web lint/build, go build).
- Definition of done: `planning/checklists/definition-of-done.md`.
- Added tests: `TestBudgetRoute` table with `AllowedFor`, `TestEngineBudgetFromWritingFinishesInReviewing`, `TestEngineBudgetFromReviewingFinishesDone`, `TestEngineIllegalNextSettlesFailedWithSpend`, `TestService_reviewStep_spendsNothingAtBudget`, `TestService_reviewStep_neverRewritesOverBudget`, `TestService_writeStep_marksPartialFromSpend`; updated `TestEngineReviewCap` and zero-budget review fixture.
- Security: not applicable (no untrusted input, auth, or secrets).
- Observability: `research_job` error log line `illegal_transition` added on the refused post-step path.

## Learnings

A post-step transition refused by the state machine previously released the lease without committing spend, leaving the job claimable in the same state; routing budget stops by the current state and settling refused transitions as `failed` prevents repeated paid rewrites.

## Manual test

1. Start a research job on the local stack with `research.job_budget_usd` set low (e.g. `0.01` in `tributary.yaml`) and approve its plan.
2. Success looks like: the job ends in `done` or `failed` within one write and one review rather than repeating `forbidden transition: writing to writing` in `docker compose logs api`; `GET /v1/research/{id}` shows `spend_usd` committed and no further claims.

## Relevant code and tests

- `backend/research/state.go` — `Allowed`, `BudgetRoute`, transitions table.
- `backend/research/engine.go` — `run` post-step budget block, `Allowed` failure path,
  `Finish`, `FailStep`, `keepLease`.
- `backend/research/service.go` — `writeStep`, `reviewStep`, review gap/rewrite
  branches, `deps.Partial`.
- `backend/research/state_test.go` — `TestBudgetRoute` (currently calls
  `BudgetRoute(0)`/`BudgetRoute(2)` and asserts `Writing`; update for the state-aware
  signature).
- `backend/research/engine_test.go` — `TestEngineBudget` at line 88; retry tests around
  lines 555-665.
- `backend/research/spend_test.go` — budget-stop test around lines 111-125.
- `backend/research/review_loop_test.go` — `TestTheRewriteEdgeCannotBeTakenTwice`.
- `backend/database/queries/research.sql` / `backend/database/store/research.go` —
  `FinishResearchJob` persists state, spend, error, and releases the lease; use the
  existing interface unless a query change is truly required (run `make sqlc` if so).

## Evidence

- Captured API logs (private capture) — trace shows one review verdict with 5 gaps
  and 2 unsupported claims, then 14
  `write` calls and 14 `assemble` events; the worker logs
  `research: forbidden transition: writing to writing` after each rewrite.
- Job snapshot before cancellation (private capture)
  — state `writing`, spend `0.236833`, error `budget_exhausted` absent or stale,
  lease held/cleared as observed.
- Stored reports snapshot (private capture)
  — revision 1 emitted at 16:31:33Z; revision 2 at 16:36:53Z; later rewrites did not
  produce new stored revisions because the transition failed before commit.
- Original debug bundle (private capture).

## Suggested implementation shape

1. Replace `BudgetRoute(evidenceCount int)` with a state-aware decision, for example
   `BudgetRoute(from State, evidenceCount, reportCount int)` or pass a small
   budget-input struct. Allowed edges are: `writing → reviewing` (with a report saved)
   or `failed`; `reviewing → done` (with a report) or `failed`; `harvesting → writing`
   (when evidence exists) or `failed`. Never return the same state (`from == to`) and
   never `writing → done` (not in `Transitions`). Keep the function pure and
   table-test every combination.
2. In `Engine.run`, after computing `next`, verify `Allowed`; on failure do not just
   release and return. Log the transition error and settle the job through the
   existing failure path (`FailStep` or `Finish` to `Failed` with a deterministic
   reason) while committing the observed spend, so a worker cannot re-claim the same
   state and repeat the paid step. If `Finish` itself fails, surface the error and
   drop the lease but ensure the attempt accounting/next claim cannot bypass the
   budget (e.g. persist spend before returning if possible).
3. Make `writeStep` mark the saved report partial when the step's own spend or the
   projected job spend crosses `BudgetUSD`, not from a `job.Error` field that is only
   set on a later failed transition. Alternatively, set the flag after the engine
   decides the budget route and before saving/report-turn emission, ensuring the
   emitted report is intact and marked partial when applicable. Keep the existing
   revision-1 report intact on any budget stop.
4. Add an explicit budget guard to the `reviewStep` rewrite branch
   (`draftNotes`/unsupported claims) mirroring the gaps branch: when
   `job.SpendUSD >= job.BudgetUSD` (or the projected spend would), return `Done` with
   unresolved findings instead of `Writing`; retain the single-rewrite review cap.
   Also ensure a `reviewing` step entered after a budget stop cannot call the review
   model again: when the job is already at/over budget, `reviewStep` must return `Done`
   (or the engine must route straight to a legal terminal state) with no paid call.
5. Regression tests with fake steps/models:
   - `TestBudgetRoute` table: from each state × evidence/report presence.
   - Engine test: a `writing` step returns `Next: Reviewing` with `SpendDelta` that
     pushes spend over budget; assert `Finish` persisted a legal next state
     (`reviewing` with a report, or `failed`), spend updated exactly once, job not
     claimable again, and only one step call.
   - Service/engine sequence test mirroring the incident: revision 1 → review
     gaps+unsupported → harvest → rewrite revision 2 over budget; assert exactly one
     rewrite model call, a legal terminal state with no further model call, report
     revision 2 present (partial if marked), and worker cannot re-claim. Reuse
     `reviewStepService`/`reviewModel`/`reviewStore`/`fakeTurns`
     (`service_review_test.go`, `conversation_test.go`) and `memStore`/`engine()`
     helpers (`engine_test.go`), or add a small scripted model; note `Service`
     carries `nextGaps`/`nextDraftNotes` between steps, so drive both steps on one
     `Service` instance.
   - Illegal-transition test: force an impossible `next` from a step (e.g. `writing`
     to `writing`); assert the error path settles/fails the job deterministically and
     does not release it runnable.
6. Update any callers and tests of `BudgetRoute`/`Allowed` signatures and keep
   `make verify` (plus `make verify-fast` during iteration) green.

## Execution plan (filled by /task-1-plan)
**Date:** 2026-12-19
**Codebase snapshot:** `main` at 564c10fe plus S1 operating-files commit
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F05 (stage-local id)
**Task:** T20
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- Goal: a budget-exhausted post-step path always routes to a state `AllowedFor` permits, commits spend through `Finish`, and an illegal transition settles the job as `failed` instead of releasing it runnable. `reviewStep` must not issue a paid call or take the rewrite edge when the job is already at/over budget; `writeStep` marks partial only from an observable budget state.
- Files: `backend/research/state.go`, `backend/research/engine.go`, `backend/research/service.go`, `docs/src/content/docs/concepts/research.md`; tests in `state_test.go`, `engine_test.go`, `spend_test.go`, `service_review_test.go`, `review_loop_test.go`.
- Invariants: no paid API in tests; scripted fakes only; default `BudgetRoute` routes are legal from the current state; an illegal post-step transition commits spend and ends `failed`.

### Steps
1. Add failing tests: update `TestBudgetRoute` to the state-aware signature with a table asserting `AllowedFor` accepts each route; add `engine_test.go` tests for (a) a `writing` step crossing budget finishes in `reviewing` with spend committed once, one step call, and not claimable again, (b) a `reviewing` step crossing budget finishes `done`, (c) an illegal `writing → writing` next settles the job `failed` with spend committed and an error returned; add `service_review_test.go` tests that `reviewStep` at/over budget returns `Done` without calling the model and never takes the rewrite edge; add a `writeStep` test that `deps.Partial` is true when `job.SpendUSD >= job.BudgetUSD` → verify: new tests fail for the intended reason.
2. Implement `BudgetRoute(from State, evidenceCount int) State` (Writing→Reviewing, Reviewing→Done, Harvesting→Writing with evidence else Failed, otherwise Failed) and update `Engine.run` to call it, then on `AllowedFor` failure commit `Finish` to `Failed` with spend/evidence, log the outcome, call `OnFailed`, and return the error → verify: engine tests pass.
3. Guard `reviewStep` (no paid call when already at/over budget; rewrite branch requires `job.SpendUSD < job.BudgetUSD`) and replace the dead `job.Error == "budget_exhausted"` partial check in `writeStep` with `deps.Partial = job.SpendUSD >= job.BudgetUSD` → verify: service tests pass.
4. Update `docs/src/content/docs/concepts/research.md` Budget section to state the state-aware route and the failed settlement on an illegal transition → verify: docs statement matches code.

### Tests to add
- Table `TestBudgetRoute` covering all states × evidence with `AllowedFor`.
- `TestEngineBudgetFromWriting`, `TestEngineBudgetFromReviewing`, `TestIllegalNextSettlesFailed`.
- `TestReviewStepSpendsNothingAtBudget`, `TestReviewStepDoesNotRewriteOverBudget`.
- `TestWriteStepMarksPartialFromSpend`.

### Commit subjects
1. `V0B F05 T20 S2 Route budget stops through legal states.`
2. `V0B F05 T20 S3 Stop paid review and rewriting past the budget.`

### Verify commands
- `make verify`

### Risks / pitfalls
- Keep the simple-retrieval `directDone` guard ahead of `BudgetRoute`.
- `memStore.Finish` returns nil when lease/state mismatches; tests must assert `job.State`.
- Single `S1` already records the operating files and phase stubs.

### Pause points
- none

### Out of scope
- Extending review caps, changing prompt wording, or any paid eval run.

## Notes

- Evidence was captured from the uploaded debug bundle, the API container logs, and
  PostgreSQL rows before cancellation.
- No private material from the captured artifacts belongs in tracked test files;
  tests must use neutral synthetic questions and scripted fake models.
- Follow the stage task-numbering rule: this file stays
  `phases/F05/stop-rewrite-loop.md` with `` placeholders
  until `/setup-tasks` or the feature task sequence assigns the next global F05 task
  number; do not reuse or renumber existing F05 tasks.
