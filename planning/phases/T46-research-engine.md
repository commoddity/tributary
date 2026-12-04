# T46 — Research job engine

**Status**: Pending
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

## Requirements

- [ ] Goose migration + sqlc queries for `research_jobs` (owner subject, question, state, plan JSONB, method, budget, spend, review round, error, timestamps; exact columns chosen during /task-1-plan) and `research_events` (job id, sequence, from, to, actor, time, details JSONB) (F08 D1).
- [ ] States `planning → awaiting_review → harvesting → writing → reviewing → done`, plus `failed` and `cancelled` from any active state (including `awaiting_review`); `done`/`failed`/`cancelled` are terminal; transition rules are one pure function; forbidden transitions return a typed error (F08 D1).
- [ ] `reviewing → harvesting` allowed at most 2 times per job; a third attempt is refused (F08 D1, D8).
- [ ] Every transition writes a `research_events` row (actor, time, details) in the same transaction as the state change (F08 D1).
- [ ] Workers claim runnable jobs (`planning`, `harvesting`, `writing`, `reviewing`; never `awaiting_review` or terminal) with `SELECT … FOR UPDATE SKIP LOCKED`; claim/lease model for crash recovery (held lock vs lease column with expiry) chosen during /task-1-plan (F08 D1).
- [ ] Step contract: each step is idempotent; step results and the next transition commit in one transaction; a restarted worker resumes the job without duplicated side effects (F08 D1; "Research job runs a step twice after restart").
- [ ] Per-job budget (tokens/cost; config key, default sized for a few tens of cents) reserved against F05 limits when the job is created: daily research count and instance monthly cap reservation; whether the daily count is taken at create or approve chosen during /task-1-plan (F08 D2; F05 D7).
- [ ] Spend accumulates from usage ledger entries tagged with the job id; on exhaustion the engine moves the job to `writing` if usable evidence exists, else `failed`, with a clear reason in the event details (F08 D2).
- [ ] Cancellation: user cancel moves any active job to `cancelled`; an in-flight step observes it (context cancel or state check at commit) and commits nothing further (F08 D1, D5).
- [ ] Structured logs per transition (job id, from, to, actor, outcome); no question text at info level (`go.mdc` logging).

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

**Date:**
**Codebase snapshot:**
**Feature:** F08
**Execute model:** medium/small (default) | large (only if justified)
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- …

### Steps
1. … → verify: …
2. Behavior change: failing test → verify: it fails for the intended reason
3. Implementation → verify: the test passes

### Tests to add
- …

### Commit subjects
1. `Fnn Tnn S1 One imperative sentence.`

### Verify commands
- `make verify`

### Risks / pitfalls
- …

### Pause points
- none

### Out of scope
- …

### Execute model recommendation
- medium/small (default) | large — rationale: …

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

- [ ] A job driven by fake steps walks `planning → … → done` with one event row per transition.
- [ ] Two concurrent workers never process the same job step (integration test).
- [ ] Killing a worker mid-step and restarting resumes the job without duplicated side effects.
- [ ] A job that exhausts its budget ends in `writing` (with evidence) or `failed` (without), with a clear reason.
- [ ] Docs: research mode concept page started (state machine diagram, budgets, restart behaviour); configuration reference updated.
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F07 T46 Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

*(Filled by `/task-2-execute`; re-confirmed by `/task-3-complete`)*

## Files Modified

*(Filled by `/task-2-execute`)*

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| | | |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

*(Filled by `/task-3-complete` — runnable commands and what to look for, or
`Nothing to test — <why>`)*

## Learnings

*(Filled by `/task-3-complete` / dialectic — link rule entries)*

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*
