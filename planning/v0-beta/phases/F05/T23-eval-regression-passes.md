# T23 — Run scheduled regression passes a person starts with a cap

**Status**: Done
**Feature**: F05
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T22
**Next**: T24
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a person starts a regression pass under an explicit cost cap on demand. Scheduled
regression runs are started manually with a cap and never call a paid API from tests,
lint or CI.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F05 intent | |
| 2026-12-19 | planned | Pending | Planned | plan recorded | |
| 2026-12-19 | completed | InProgress | Done | close-out recorded | |

## Requirements

- [x] A regression pass can be started by a person with an explicit cost cap.
- [x] The regression entry point reports its cost and completion; it never runs in
  test, lint or CI, and makes no paid call without an explicit human yes.
- [x] Unit tests cover the regression path with fakes; no paid call in any test.
- [x] `make verify` green.

## Verification

- `make verify` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Absorbed from `FUTURE.md` (old F08: scheduled regression runs).

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-19
**Codebase snapshot:** F05 T22 complete on branch `v0b-F05-T22-eval-cost-bill`
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F05 (stage-local id)
**Task:** T23
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- Goal: give the operator a repeatable "regression pass" entry point that (a) runs the
  existing eval suite under an explicit cost cap, (b) reports the billed cost and
  whether the run completed, and (c) can be scheduled by a person (`workflow_dispatch`
  + a local `make` target) while never running in PR CI or calling a paid API without
  an explicit cap.
- The eval runner, cost bill (T22), floor check and Makefile `eval-run`/`eval-floor`
  targets already exist. T23 adds the **regression pass** composition and the
  **scheduled-but-manually-started** entry points, not a new eval harness.
- Key files: `backend/evals/regression.go` (new pure composition), `backend/evals/regression_test.go`
  (new fakes-only tests), `backend/cli/eval_regression.go` (new `eval regression` command
  or `make eval-regression`), `backend/cli/cmd_eval.go`, `backend/cli/eval.go` usage text,
  `Makefile` (`eval-regression` target requiring an explicit `MAX_COST`), a
  `.github/workflows/eval-regression.yml` workflow triggered only by
  `workflow_dispatch` with a required `max_cost` input and no `pull_request`/`push`
  trigger, `docs/src/content/docs/evaluation.md`, and the phase file.
- Invariants: no paid API in tests/lint/CI; `make verify-fast` and `make verify` must
  never invoke a paid run. A pass without an explicit positive cost cap is refused.
  `scripts/lint-release-config.py` already refuses any `API_KEY` env name in a workflow
  and requires top-level `permissions: contents: read`, action SHA pins, and only
  `GITHUB_TOKEN`; the new workflow must satisfy it (it will carry no provider key at all
  and runs on a self-hosted/local runner path only as documented, or it only invokes the
  local Make target).

### Binding choices
- **Regression pass = a named composition over the existing `eval run` path**, not a new
  runner. `evals.RegressionPass` carries: `Set`, `MaxCost`, `Baselines` (default
  `research`), and a `StartedAt`/`Completed`/`CostUSD`/`Skipped` result record. It
  refuses `MaxCost <= 0`.
- **Entry point is operator-invoked only**:
  - `make eval-regression MAX_COST=<usd>` (requires explicit `MAX_COST`, refuses
    `MAX_COST` empty or <= 0, and refuses the dev database, reusing the existing
    `eval-run` guards).
  - `tributary-cli eval regression --set PATH --max-cost USD [--baselines ...]` — a
    thin wrapper over the existing `eval run` execution that prints a completion line
    with billed cost and outcome, exiting non-zero when the pass did not complete or
    cost exceeded the cap.
  - `.github/workflows/eval-regression.yml`: `on: workflow_dispatch` only, with a
    required `max_cost` input; it has no `pull_request`/`push` trigger, no paid API
    keys, and never runs in CI automatically. It is documented as needing a runner that
    already holds the operator's local stack/config (a local/self-hosted runner), so a
    stock GitHub-hosted runner cannot and does not make the paid call; the workflow
    fails closed if no such runner is selected.
- **Completion and cost report**: the pass prints/records `completed: <n>/<m>`,
  `cost_usd: <actual>`, and `outcome: complete|partial|capped`; a capped or partial run
  is reported as such, never as green.

### Steps
1. Add `backend/evals/regression.go` with `RegressionPass` and `RegressionResult`
   (pure, no I/O) + `TestRegressionPass_refusesZeroCap` and a fakes-only result-shape
   test in `backend/evals/regression_test.go` → verify: fails before implementation,
   passes after.
2. Add `backend/cli/eval_regression.go` `evalRegression` command wired in
   `backend/cli/cmd_eval.go`, delegating to the existing `eval run` execution path
   (`evalRun`) with an explicit cap, and printing the completion/cost summary; add CLI
   flag tests (missing `--max-cost`, non-positive, unknown baseline) in
   `backend/cli/eval_regression_test.go` → verify: tests pass; no paid call.
3. Add `Makefile` `eval-regression` target that requires `MAX_COST` (like `eval-run`)
   and calls `eval regression`; update `Makefile` `.PHONY`/help.
4. Add `.github/workflows/eval-regression.yml` (`workflow_dispatch` only, required
   `max_cost` input, no paid keys, pinned actions, top-level read permissions) and
   `make lint-release` proves it; add a selftest case in `scripts/lint-release-config.py`
   only if the existing checks do not already cover it → verify: `make lint-release`.
5. Document the regression pass and its manual/scheduled start in
   `docs/src/content/docs/evaluation.md`; update this phase file Commits table and
   `INDEX.md` status as slices land → verify: `make verify`.

### Tests to add
- `TestRegressionPass_refusesZeroCap` (evals): `MaxCost <= 0` is refused.
- `TestRegressionResult_reportsPartialAndCost` (evals): a capped/partial pass reports
  `outcome: capped|partial` and the billed cost, not complete.
- `TestEvalRegression_requiresPositiveCap` (cli): flags without `--max-cost` or with
  `<= 0` return exit 2 with a clear message and make no call.
- `TestEvalRegression_unknownBaselineRejected` (cli): unknown baseline rejected before
  any run.

### Commit subjects
1. `V0B F05 T23 S1 Record the operating files and phase stubs.`
2. `V0B F05 T23 S2 Model a regression pass that refuses an unset cap.`
3. `V0B F05 T23 S3 Add the operator regression entry points with an explicit cap.`
4. `V0B F05 T23 S4 Schedule the regression workflow only by manual dispatch.`
5. `V0B F05 T23 S5 Document starting a regression pass with a cap.`

### Verify commands
- `make verify`
- `make lint-release`

### Risks / pitfalls
- The workflow must never run on `pull_request`/`push` and must carry no
  `*_API_KEY` env name (`lint-release-config.py` refuses the literal `API_KEY` pattern).
- Reuse the existing `eval-run` cap and database guards; do not duplicate a second
  paid path that can call a provider without a cap.
- `workflow_dispatch` inputs are strings; parse and validate `max_cost` as a positive
  number in the job and fail closed otherwise.
- No paid run in tests; use flag/parse tests and pure evals package tests only.

### Pause points
- none

### Out of scope
- Adding a new eval harness, changing the rubric, or running a live paid pass.
- Server-managed cron (F06 T53 owns stack-managed ingest schedules).

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F05 T23 S1 Record the operating files and phase stubs. | cdacbf2c |
| S2 | V0B F05 T23 S2 Model a regression pass that refuses an unset cap. | b09b77f6 |
| S3 | V0B F05 T23 S3 Add the operator regression entry points with an explicit cap. | bf6ee0ad |
| S4 | V0B F05 T23 S4 Schedule the regression workflow only by manual dispatch. | 2f465ca2 |
| S5 | V0B F05 T23 S5 Document starting a regression pass with a cap. | b47f5908 |
| S6 | V0B F05 T23 S6 Document the regression command in the CLI reference. | 2484a45e |
| S7 | V0B F05 T23 S7 Record close-out for the operator regression pass. | — |

## Verification

- `make verify` green on 2026-12-19: golangci-lint 0 issues, all lint checks clean, `go test ./...` ok, web tests 888 passed, web build ok, Go build ok, `lint-release` clean (17 selftest cases).
- Definition of done: `planning/checklists/definition-of-done.md` applied.
- Security: reviewed — the workflow carries no provider key, allows only `GITHUB_TOKEN`, stays `contents: read`, pins actions by SHA, validates `max_cost` and `baselines` before calling `make`, and fails closed on a GitHub-hosted runner or missing operator config; the CLI validates input before any DB or model call.
- Observability: Nothing to observe — this is a one-shot operator CLI and a manually dispatched workflow; the pass prints its outcome, billed cost and completion itself.
- No paid API was called by tests, lint, or any command in this close-out.

## Learnings

Nothing to capture — session was routine.

## Manual test

1. `go -C backend run ./cmd/tributary-cli eval regression --set backend/evals/sample/questions.yaml --max-cost 2.00 --dry-run` — prints the question count, cap and baseline list without calling a model.
2. `make eval-regression` without `MAX_COST` — exits non-zero naming the required variable.
3. `make lint-release` — clean, proving the new workflow is manual-dispatch only and keyless.

- Mode A: no debugging triggers — skipping.
- Mode B: no new recognition class to encode; stale research-arm rule in `harness.mdc` (nil recorder) synced to the T22/T23 fact.

## Files Modified

- `backend/evals/regression.go`
- `backend/evals/regression_test.go`
- `backend/cli/eval_regression.go`
- `backend/cli/eval_regression_test.go`
- `backend/cli/cmd_eval.go`
- `backend/cli/eval.go`
- `Makefile`
- `.github/workflows/eval-regression.yml`
- `docs/src/content/docs/evaluation.md`
- `docs/src/content/docs/reference/cli.md`
- `.cursor/rules/harness.mdc`
- `planning/v0-beta/phases/F05/T23-eval-regression-passes.md`
- `planning/v0-beta/phases/INDEX.md`
