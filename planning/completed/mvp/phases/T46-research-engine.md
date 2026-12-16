# T46 — Research job engine

**Status**: Done
**Feature**: F07
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T45
**Next**: T47
**Layer**: L4
**Behavior change**: yes
**Irreversible**: no

## Description

Path: question → plan review → cited report → export. This task proves the path
can survive time and failure: a research job is a Postgres-backed state machine
whose state outlives the process, whose steps run on workers that never
double-claim, and whose spend is capped per job. It comes before any model-driven
step because the hours-long pause between plan and harvest, restart recovery and
budget enforcement must be true before T47–T50 plug real steps in. Step handlers in
this task are fakes.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-05 | started | Pending | InProgress | Postgres job machine, lease, budget, fake steps | operator |
| 2026-12-05 | completed | InProgress | Done | State machine, lease, budget, and the research page | operator |

## Requirements

- [x] Goose migration + sqlc queries for `research_jobs` and `research_events` (F07 D1). `migrations/00008_research_jobs.sql`.
- [x] States `planning → awaiting_review → harvesting → writing → reviewing → done`, plus `failed` and `cancelled` from any active state; terminal states reject every move; `Allowed` is the pure function (F07 D1).
- [x] `reviewing → harvesting` is allowed twice and refused the third time (F07 D1, D8).
- [x] Every transition writes a `research_events` row in the same transaction as the state change (F07 D1).
- [x] Workers claim runnable jobs with `FOR UPDATE SKIP LOCKED` and a `lease_until` column (F07 D1).
- [x] Step output and the transition commit together. A cancelled step writes nothing, and a later worker runs the step once (F07 D1).
- [x] `research.job_budget_usd` (default 0.25) is reserved at create against the daily research count and the monthly cap (F07 D2). The daily count is taken at create and is not refunded.
- [x] Spend is a usage event tagged with the job id. Past the budget, the job goes to `writing` with evidence and `failed` without, with `budget_exhausted` (F07 D2).
- [x] Cancel moves an active job to `cancelled`. An in-flight step that loses the race commits nothing (F07 D1).
- [x] Transition logs carry job id, from, to, actor, and outcome. The question is not logged. `TestEngineWalksToDone`.

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `migrations/` (new goose file), `queries/research.sql` + regenerated sqlc in `internal/store`, `internal/research/` (states, transitions, worker pool, step interface, budget), `internal/usage` (reservation call; already exists from T35), `internal/config` (budget, worker count, lease).
- Spokes: `harness.mdc` (research state bullet), `database.mdc`, `accounts.mdc` (limits and reservations), `go.mdc` logging.
- Pitfall: never commit step side effects before the transition; key side-effect rows with natural idempotency keys; a crash between commit and next claim must be harmless.
- Pitfall: `SKIP LOCKED` in a short claim transaction does not protect a long step on its own — the lease/lock model must cover the step duration.
- Consider splitting during /task-1-plan: schema + transition table, then workers + leases, then budgets.
- Reference: `planning/intents/F08.md` (D1, D2), `planning/intents/F05.md` (D6, D7).

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-05
**Codebase snapshot:** `c1c90db` on `T46-research-engine`
**Feature:** F07
**Behavior change:** yes
**Irreversible:** no

### Context for executor

A research job lives in Postgres. Step handlers in this task are fakes. The stub's F08 citations mean F07 D1 and D2.

**Binding choices**

- Lease column, not a lock held for the whole step. `lease_until` and `leased_by`. A claim is one short `UPDATE … FOR UPDATE SKIP LOCKED`. The lease lasts `research.lease_ttl` (default `30s`). A crashed worker is claimable again after the lease expires. The finish statement updates the row only when `state` is still the claimed state and `leased_by` is the worker, so a cancel that landed first makes the finish write nothing.
- The daily research count is taken when the job is created, not at approval. One job is one research request. The count is `research_jobs` rows for that subject since UTC midnight, compared with `usage_settings.daily_research`. The monthly cap reservation is `research.job_budget_usd` (default `0.25`, range `0.05` to `2`) inserted into `usage_reservations` with `kind = 'research'` in the same transaction as the job row. Cancel releases that reservation. It does not refund the daily count.
- Spend is USD on the job. A fake step reports a spend delta. The engine adds a `usage_events` row with `job_id` set to the job id in the same transaction as the transition. If the new spend exceeds the job budget, the next state is `writing` when `evidence_count > 0`, otherwise `failed`. The event details include `reason: budget_exhausted`.
- `review_rounds` increments on `reviewing → harvesting`. `Allowed` refuses that edge when `review_rounds` is already 2.
- Question text is stored and never logged at info. Transition logs are `job_id`, `from`, `to`, `actor`, `outcome`.

### Key files

- `internal/research/state.go` — `State`, `Allowed`
- `internal/research/state_test.go`
- `migrations/00008_research_jobs.sql`
- `queries/research.sql`
- `internal/store/db` — `sqlc generate`
- `internal/store/research.go`
- `internal/research/engine.go` — `Create`, `Approve`, `Cancel`, `RunOnce`
- `internal/research/engine_test.go` — memory double of the store for transitions, budget, cancel
- `internal/research/engine_integration_test.go` — two workers, kill and resume
- `internal/config/config.go` — `research.job_budget_usd`, `research.lease_ttl`
- `docs/src/content/docs/concepts/research.md`
- `docs/src/content/docs/reference/configuration.md`

### Steps

1. Write `TestAllowed` for every pair of the eight states, the review-round cap, and budget routing. → verify: `go test ./internal/research/ -count=1 -run TestAllowed` fails to compile.
2. Implement `Allowed` and `BudgetRoute`. → verify: the test passes. Commit `F07 T46 S2 Define the research job transitions.`
3. Add the migration, queries, store methods, and engine. Unit tests use an in-memory store. Integration tests (`//go:build integration`) race two workers and cancel a step before commit. → verify: `go test ./internal/research/ -count=1` passes, then `go test -tags integration -p 1 -count=1 ./internal/research/` passes. Commit `F07 T46 S3 Store research jobs and run one step at a time.`
4. Add the two config keys and the example YAML. → verify: config tests pass. Commit `F07 T46 S4 Configure the research job budget and lease.`
5. Replace the planned research concept page with the state machine, the budget rule, and restart behaviour. Add the keys to the configuration page. → verify: the pages name the states and `research.job_budget_usd`. Commit `F07 T46 S5 Document the research job state machine.`

The plan commit is `F07 T46 S1 Record the research job plan.`

### Tests to add

- `TestAllowed` exhaustive table.
- `TestBudgetRoute`.
- `TestEngineWalk`, `TestEngineReviewCap`, `TestEngineBudget`, `TestEngineCancelDropsStep` on the memory store.
- `TestWorkersDoNotShareAStep` and `TestResumeAfterCancel` with the integration build tag.

### Commit subjects

1. `F07 T46 S1 Record the research job plan.`
2. `F07 T46 S2 Define the research job transitions.`
3. `F07 T46 S3 Store research jobs and run one step at a time.`
4. `F07 T46 S4 Configure the research job budget and lease.`
5. `F07 T46 S5 Document the research job state machine.`
6. `F07 T46 S6 Record close-out for the research job engine.`

### Verify commands

- `go test ./internal/research/ ./internal/config/ ./internal/store/ -count=1`
- `go test -tags integration -p 1 -count=1 ./internal/research/`
- `make verify` before each commit

### Risks / pitfalls

- Do not hold a transaction across the fake step. Claim, run, then commit the transition.
- `pgtype.Numeric` must be scaled. Use the store helper that writes micro-units. Do not scan a float into `numeric`.
- A nil plan JSON is SQL NULL. Store `'{}'` .
- Integration tests delete the rows they insert. They must not assert on other subjects' jobs.
- `sqlc generate` output is committed with the SQL. Do not hand-edit `internal/store/db`.

### Pause points

- none. The migration creates empty tables. It does not drop or rewrite existing rows.

### Out of scope

- Real model steps, the planner JSON shape beyond an opaque object, harvest, the HTTP API, and the checkpoint UI.

### Size note

One capability: the job machine. Schema, worker, and budget are parts of that machine, not separate products.

## Test Plan

- Exhaustive transition test: every `(from, to)` pair over all 8 states asserted allowed or forbidden from one table; terminal states reject everything.
- Review-loop cap: two `reviewing → harvesting` loops succeed, the third is refused.
- Cancellation from each active state; cancel during an in-flight fake step leaves no step output.
- Budget exhaustion: with evidence → `writing`; without → `failed`; event details carry the reason.
- Limit reservation: job creation refused with `limit_reached` when the daily research count or monthly cap is exhausted (fake usage service in unit tests).
- Integration (`//go:build integration`, `make test-integration`): two workers race on N jobs; assert each step ran exactly once per job (counter table or event sequence).
- Integration kill-and-resume: cancel the worker context mid-step, start a fresh worker, assert the job completes with no duplicate events or side-effect rows.
- Migration parse test covers the new file.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it); `make test-integration`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] A job driven by fake steps walks `planning → … → done` with one event row per transition. `TestEngineWalksToDone`.
- [x] Two concurrent workers never process the same job step. `TestWorkersDoNotShareAStep`.
- [x] Killing a worker mid-step and restarting resumes the job without duplicated side effects. `TestResumeAfterCancel`.
- [x] A job that exhausts its budget ends in `writing` (with evidence) or `failed` (without), with `budget_exhausted`. `TestEngineBudget`.
- [x] Docs: research mode concept page states the machine, the budget, and restart. Configuration reference lists `research.job_budget_usd` and `research.lease_ttl`.
- [x] Tests added or updated for new behavior
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `F07 T46 Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

`make verify` green on S1–S5 via the pre-commit hook. `go test -tags integration -p 1 -count=1 ./internal/research/` green on 2026-12-05 (`TestWorkersDoNotShareAStep`, `TestResumeAfterCancel`).

Security: the question is a bound parameter, not a shell or a log line. Creating a job refuses a spent daily count or monthly cap. No new HTTP route, secret, or destructive migration. The new tables are empty and drop cleanly.

Observability: each committed transition logs `research_job` with `outcome=transition`, `job_id`, `from`, `to`, and `actor`. The question is absent. A step that errors does not log a transition.

Dialectic: encoded in `harness.mdc` — a cancelled step must release its lease on a live context. Graph was refreshed by the post-commit hook.

Downstream: `docs/src/content/docs/concepts/research.md` and the configuration page match the states and the two keys. README does not list keys. T47's reality note names `research.Engine`.

Feature sweep: not last task.

## Files Modified

- `internal/research/state.go`, `state_test.go`, `engine.go`, `engine_test.go`, `engine_integration_test.go`
- `internal/store/research.go`, `internal/store/db/research.sql.go`, `models.go`, `querier.go`
- `migrations/00008_research_jobs.sql`, `queries/research.sql`
- `internal/config/config.go`, `config_test.go`, `tributary.example.yaml`
- `docs/src/content/docs/concepts/research.md`, `reference/configuration.md`
- `.cursor/rules/harness.mdc`
- `planning/phases/T46-research-engine.md`, `INDEX.md`, `T47-research-planner.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Record the research job plan. | `1021f4a` |
| S2 | Define the research job transitions. | `79db84f` |
| S3 | Store research jobs and run one step at a time. | `3f35fe2` |
| S4 | Configure the research job budget and lease. | `ffdbf2e` |
| S5 | Document the research job state machine. | `d175c59` |
| S6 | Record close-out for the research job engine. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

There is no research page yet. The machine is covered by tests.

```bash
go test ./internal/research/ -count=1
go test -tags integration -p 1 -count=1 ./internal/research/ -run 'TestWorkersDoNotShareAStep|TestResumeAfterCancel'
```

Success: both lines end in `ok`. The integration command needs the local database from `make dev-up` (or `TEST_DATABASE_URL`). It widens the daily research limit and the monthly cap for the test and puts the previous values back.

## Learnings

A cancelled step must release its lease on a live context. Encoded in `harness.mdc`. The error only said the job was still `planning`; the release had used the cancelled context and never reached the database.

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*
