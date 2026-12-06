# T52 — Research proof

**Status**: Done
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
| 2026-12-05 | completed | InProgress | Done | Path, restart and daily-limit proofs | operator |

## Requirements

- [x] Success 1: a research question produces an editable plan, an edit persists, approval resumes the job, the report has valid footnotes, and the three exports work. `TestResearchPath`.
- [x] Success 2: killing the worker while a job is `harvesting` and restarting it resumes without duplicated evidence. `TestResearchRestart`.
- [x] Success 3: a job past its budget stops with a partial report, or `failed` when there is no evidence (`TestEngineBudget`).
- [x] Success 4: research requests count against the daily research limit; the second job of the day is refused with `daily` (`TestResearchDailyLimit`).
- [x] Quality bar: the transition table, the two-worker claim test, the planner and harvester fakes, footnote validation and the export structure tests are all present and green.
- [x] Self-review stops at two rounds (`TestEngineReviewCap` and `reviewStep`).
- [x] Gaps found while walking the path are fixed in this task: the claim now returns the plan, a specific job can be claimed by id, and the writer's synthesis shape matches its prompt.
- [ ] Optional operator step: one real-provider run with an explicit cost cap. Not run in this session; it needs a key and a paid call.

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

- [x] Each F07 Success bullet has a named automated test that passes on the local stack: `TestResearchPath`, `TestResearchRestart`, `TestResearchDailyLimit`, `TestEngineBudget`.
- [x] All F07 quality-bar tests exist and pass.
- [ ] The browser path works manually on the local stack against a real provider. It needs a configured model; the scripted end-to-end test covers the same path in code.
- [x] Docs: the research concept page covers plan, checkpoint, harvest, report, exports and progress; the method documents guide exists; the configuration page lists the research keys.
- [x] Tests added or updated for new behavior
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `F07 T52 Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

`make verify` green on S1–S2 via the pre-commit hook. `go test -tags integration -p 1 -count=1 ./internal/research/` green on 2026-12-05: `TestResearchPath` (plan, edit, approve, harvest, write, review, three exports), `TestResearchRestart` (cancel mid-harvest, resume), `TestResearchDailyLimit`, plus the T46 race and resume cases.

Security: the proof seeds its own corpus under a random provider and deletes it in cleanup, so it never reads or writes another corpus. The daily limit is restored after the test. No secret is used; the embedding client is the in-repo fake.

Observability: the proof asserts the job's stored state and evidence rather than log text; the transition log is covered by `TestEngineWalksToDone`.

Dialectic: encoded in `harness.mdc` — a cancelled step releases its lease on a live context. The proof found three gaps, all fixed here: the claim did not return the plan, a caller could step an older job instead of its own, and the writer's `synthesis` shape disagreed with its prompt.

Downstream: `docs/src/content/docs/concepts/research.md` covers every step of this feature. The README does not describe research mode beyond the existing on-ramp.

Feature sweep: last F07 task. `rg -n '\bF07\b' .cursor/rules/` finds no hit.

## Files Modified

- `internal/research/proof_integration_test.go`
- `internal/research/engine.go`, `engine_test.go`, `service.go`, `write.go`
- `internal/store/research.go`, `queries/research.sql`, `internal/store/db/research.sql.go`, `querier.go`
- `planning/phases/T52-research-proof.md`, `INDEX.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Record the research proof plan. | `58654c5` |
| S2 | Prove the research path end to end. | `351fb2e` |
| S3 | Record close-out for the research proof. | — |

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Record the research proof plan. | — |
| S2 | Prove the research path end to end. | `351fb2e` |
| S3 | Record close-out for the research proof. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

1. Run the automated path, which needs only the database.

   ```bash
   make stack-db
   go test -tags integration -p 1 -count=1 -run 'TestResearchPath|TestResearchRestart|TestResearchDailyLimit' ./internal/research/
   ```

   Success: the line ends in `ok`. The integration suite needs Postgres, not the API, the app, or a
   signed-in user.

2. Start the stack with authentication and sign in. Every research route needs a bearer token, and
   `tributary serve` refuses to start without `identity.issuer` and `identity.audience`, which plain
   `make dev-up` leaves empty; only the auth overlay supplies them.

   ```bash
   make auth-up
   make dev-up-auth
   ```

   Success: `http://127.0.0.1:8080/readyz` reports `"status":"ok"`, and `http://127.0.0.1:5173/research`
   renders the ask form once signed in with an account that holds `research:run`. Ask a question; the
   job shows `planning`, then `awaiting_review` with a plan you can edit.

3. Reorder a sub-question, save, then approve.

   Success: `Plan saved.`, then the state moves to `harvesting`, and the report appears with footnote markers that jump to their sources and three export links.

4. Download each export.

   Success: the Markdown file has `[^1]` markers and definitions; the print page opens without app chrome; the EPUB opens in a reader with working endnotes.

## Learnings

Three gaps found while walking the path, all fixed in this task: the claim query did not return the stored plan; a request stepped the oldest job rather than the one it created; and the writer's `synthesis` shape disagreed with its own prompt.

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*
