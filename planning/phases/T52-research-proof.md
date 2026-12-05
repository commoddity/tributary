# T52 — Research proof

**Status**: InProgress
**Feature**: F07
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T51
**Next**: T53
**Layer**: L8
**Behavior change**: yes
**Irreversible**: no

## Description

Path: question → plan review → cited report → export. This task proves the whole
path end to end: on the local stack with the sample corpus, every F08 Success
bullet is walked by automated tests using fake or scripted models and real
retrieval, and the F08 Quality bar is re-checked. It comes last in F08 because it
needs every step (T45–T51) in place, and before F08 so evaluation measures a
finished research mode. A manual run with a real provider is an optional operator
step with an explicit cost cap.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-05 | started | Pending | InProgress | End-to-end proof with a scripted model | operator |

## Requirements

- [ ] Success 1: on the sample corpus a research question produces an editable plan; an edit persists; approval resumes the job; the report arrives with valid footnotes (every quote appears in its passage); Markdown, print page and EPUB exports work (F08 Success; D4, D5, D7, D9).
- [ ] Success 2: killing and restarting the server while a job is `harvesting` resumes it without duplicate evidence, events or usage entries (F08 Success; D1).
- [ ] Success 3: a job that exceeds its budget stops cleanly with a partial report and a clear status; with no usable evidence it ends `failed` with a clear reason (F08 Success; D2).
- [ ] Success 4: research requests count against the daily research limit — with the default of 1, the second request that day gets `limit_reached` (429); after an admin raise it succeeds (F08 Success; F05 D5, D7).
- [ ] Quality bar re-check: exhaustive transition tests, two-worker no-double-claim test, fake-model planner/harvester/writer tests, footnote validation, export structure tests all present and green (F08 Quality bar).
- [ ] Self-review bound: an end-to-end run with scripted gaps stops after 2 rounds (F08 D1, D8).
- [ ] Gaps found while walking the path are fixed in this task or recorded as Reality notes on the owning task.
- [ ] Optional operator step: one manual run with a real provider on the sample corpus with an explicit cost cap (per-job budget and instance cap set low, e.g. ≤ US$0.50 total; exact cap chosen during /task-1-plan); never in tests or CI (`general.mdc` quality bar).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: end-to-end integration tests (location chosen during /task-1-plan, e.g. `internal/research/e2e_test.go` with `//go:build integration`), scripted fake model fixtures, docs pages, README operator story.
- Spokes: `harness.mdc`, `database.mdc`, `accounts.mdc`, `local-stack.mdc` (only this project's Compose services), `evals.mdc` (cost cap discipline for the optional real-provider run), `docs.mdc`.
- Pitfall: "Research job runs a step twice after restart" — the restart test must kill during `harvesting` after partial progress, not before the first sub-question.
- Pitfall: the limit test must use an F05 test identity, not the removed dev token in a running server.
- Reference: `planning/intents/F08.md` (Success, Quality bar), `planning/phases/T25-chat-proof.md`, `planning/phases/T38-accounts-proof.md` for proof-task shape.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-05
**Codebase snapshot:** `e815d18` on `T52-research-proof`
**Feature:** F07
**Behavior change:** yes
**Irreversible:** no

### Context for executor

An integration test drives a job through the real engine, store, retriever and report writers, with a scripted model. It needs the local Postgres and a seeded corpus, so it carries `//go:build integration`.

**Binding choices**

- The proof seeds its own corpus with a random provider, so it never depends on what a developer happens to have stored.
- The scripted model answers the planner, the harvest turns, the writer and the reviewer in order; a counter picks the answer.
- The restart case cancels the worker context mid-harvest and starts a second engine on the same job.
- The limit case uses the store's own `CreateResearchJob` with the daily limit set to 1.

### Steps

1. Write the end-to-end proof. → verify: `go test -tags integration -p 1 -count=1 -run TestResearchPath ./internal/research/` passes.
2. Write the restart and limit cases. → verify: the same command with `-run 'TestResearchPath|TestResearchRestart|TestResearchDailyLimit'`.

### Commit subjects

1. `F07 T52 S1 Record the research proof plan.`
2. `F07 T52 S2 Prove the research path end to end.`
3. `F07 T52 S3 Record close-out for the research proof.`

### Verify commands

- `make verify`
- `go test -tags integration -p 1 -count=1 ./internal/research/`

### Pause points

- none

### Out of scope

- A paid model run; that is the optional manual step.

## Test Plan

- Integration (`make test-integration`, local Compose database, sample corpus pushed): full path via HTTP — create → plan → edit → approve → SSE progress → report → three exports — with scripted fake models and real retrieval.
- Footnote check over the final report: each quote found in the passage fetched through the retrieval interface.
- Kill-and-resume: stop the server process (or worker pool) mid-`harvesting`; restart; assert completion and no duplicate evidence/events/usage rows.
- Two workers (or two server instances) against one database: no step processed twice.
- Budget: low per-job budget → partial report + clear status; zero evidence → `failed`.
- Limits: default daily research limit 1 → second request 429 `limit_reached`; raised override → success.
- Exports: Markdown footnotes resolve; print page renders; EPUB structural check (EPUBCheck optional locally).
- Optional manual: real provider run with explicit cost cap; record spend from the usage ledger in Manual test.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it); `make test-integration`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] Each F08 Success bullet has a named automated test that passes on the local stack.
- [ ] All F08 Quality bar tests exist and pass.
- [ ] The browser path (ask → plan review → progress → report → export) works manually on the local stack with the sample corpus.
- [ ] Docs: research mode concept page complete; method documents guide; SSE research events and research API reference complete; README operator story for research mode (config keys, budgets, operator method directories).
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F07 T52 Sn One sentence.`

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
| S1 | Record the research proof plan. | — |
| S2 | Prove the research path end to end. | — |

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
