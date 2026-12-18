# T16 — Run a follow-up round in the same session

**Status**: Done
**Feature**: F04
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T15
**Next**: T17
**Layer**: L4
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a follow-up question in a `simple-retrieval` session runs another round of the
same retrieval, judge and answer flow, using the prior query and kept works as
context.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-17 | created | — | Pending | stub from the confirmed F04 intent | |
| 2026-12-17 | planned | Pending | Planned | execution plan filled on v0b-F04-T16-simple-retrieval-followup | |
| 2026-12-17 | started | Planned | InProgress | execution began on the task branch | |
| 2026-12-17 | completed | InProgress | Done | all acceptance criteria met; verify green; isolated ParadeDB follow-up pass | |

## Requirements

- [x] A follow-up in the same session re-runs the simple-retrieval flow without a
      plan card or review loop.
- [x] The follow-up round receives the prior query and kept works/citations as
      context.
- [x] The conversation thread records each answer as its own turn.
- [x] Unit/integration tests with fake models cover the follow-up context; no paid
      API call in any test.
- [x] `make verify` green.

## Learnings

- The simple follow-up runs through the same `Planning` → `Done` step; context belongs in the simple judge and writer prompts, not in the standard planner path.
- `parentReport` already reads the parent question, summary, and cited titles; reusing it keeps the simple continuation block consistent with standard methods.
- `SaveReport` does not persist `Report.Continues`; the continuation sentence on conversation turns comes from `continuationOf` in `reportTurn`.
- The isolated ParadeDB integration test confirms a follow-up appends a second report turn with citation numbering offset by the parent.

## Verification

- `make verify` green (lint-comments, golangci-lint, go test ./..., web lint/build, fixture-term and private-term scans).
- `TEST_DATABASE_URL=postgres://tributary:tributary@127.0.0.1:55432/test_evals?sslmode=disable go -C backend test -tags integration ./research/ -run TestSimpleRetrievalPath -count=1` passed against a fresh ephemeral `paradedb` container (removed after the run).
- Definition of done: `planning/checklists/definition-of-done.md`.
- security: not applicable (no new endpoint, auth, or secrets; continuation context is existing owner-scoped research data).
- observability: reuses the existing engine step trace/usage recorder; no new long-running path.

## Files Modified

- `backend/research/simple.go`
- `backend/research/simple_test.go`
- `backend/research/simple_integration_test.go`
- `planning/v0-beta/phases/INDEX.md`, this task file

## Manual test

Nothing to test — end-to-end UI follow-up arrives in T18; unit and integration tests prove the follow-up context and a second report turn.

## Notes

- Part of the new F04 Simple Retrieval feature.


## Reality check

- T15 closed on `c694af7f`. `Service.start` already accepts `followUpOf`, and `StartFollowUp` creates the child job with the parent's method and scope when the reader does nothing.
- `Engine.RunJob` executes `Planning` once; for `simple-retrieval`, `planStep` dispatches to `simpleRetrievalStep`, which saves report revision 1 and returns `Next: Done`. Follow-ups therefore already reach `Done` on the first call, but they currently receive no prior question/kept-work context.
- `reportTurn` uses `HighestCitationNumberExcluding` to offset footnotes, and calls `ReplaceResearchReportTurn` when the fake/store supports it. A follow-up is a separate job, so it appends a fresh `research_report` turn rather than replacing the parent's turn.
- `reportPayload.Continues` is populated from `continuationOf` only inside `reportTurn` when `job.FollowUpOf != uuid.Nil`; the simple path does not set `report.Continues` yet.
- `planner.go` already has `continuationBlock` and `report.Continuation` is the shared shape; the simple prompts must carry a small continuation block themselves because they do not pass through the planner.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-17
**Codebase snapshot:** T15 complete (`c694af7f`), branch `v0b-F04-T16-simple-retrieval-followup`.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F04 (stage-local id)
**Task:** T16
**Behavior change:** yes
**Irreversible:** no

### Context for executor

A follow-up in a simple-retrieval session must re-run the same direct retrieval, judge, and structured answer path and receive the prior query, the parent's summary, and the kept works/citations as context. The follow-up must remain a separate job with its own report turn and its own evidence rows; it must not create a plan turn or a review loop. The parent job's question and latest report live in the existing store/backend, so the simple path can build its own small continuation context using the same `parentReport` helper and pass a compact block into both the judge and writer prompts. Existing follow-up behavior for the other three methods must not change.

Key decisions that bind T17 and later tasks:
- Add a small helper in `backend/research/simple.go` (for example `simpleContinuation`) that reads `parentReport` and builds a text block: parent question, clipped parent summary, and cited kept-work titles (the existing `citedTitles(rep)` helper already provides them, capped at `maxContinuationWorks`). Append the block to both `research_judge_simple.prompt` and `research_write_simple.prompt` inputs only when `job.FollowUpOf != uuid.Nil`; the first-round prompt stays unchanged.
- Set `rep.Continues = s.continuationOf(ctx, job)` on the simple report so `reportTurn`/export carry the same continuation sentence as standard methods. Use the repository's existing continuation helper rather than inventing a payload field.
- Keep `simpleRetrievalStep` writing exactly one saved report and one `research_report` turn for the child job. The parent's turn and citations must remain untouched; `HighestCitationNumberExcluding` offsets the child's footnote numbers.
- No change to `state.go`, engine transitions, or the standard planner/harvester/writer path.
- Add prompt/context tests with fake models and a fake report store; add an integration assertion in `backend/research/simple_integration_test.go` that a second `StartFollowUp` call reaches `done` and appends a second report turn without changing the parent's turn, using the isolated ParadeDB test setup only.

Key files:
- `backend/research/simple.go` (continuation context into judge/writer, `rep.Continues`)
- `backend/research/simple_test.go` (follow-up unit tests)
- `backend/research/simple_integration_test.go` (follow-up path)
- `planning/v0-beta/phases/F04/T16-simple-retrieval-followup.md`, `planning/v0-beta/phases/INDEX.md`

Invariants:
- No paid API calls; use fake models/retrievers only.
- Comment policy (`comments.mdc`): no doc comments on unexported identifiers and no comments inside function bodies.
- Existing three methods' follow-up behavior and transitions remain unchanged.
- No private-term specifics and no `git add -A`.

### Steps

1. **Write the failing follow-up unit tests.** Extend `backend/research/simple_test.go` with a `TestSimpleRetrievalFollowUpContext` case: create a finished parent job with a stored report (or use a report double that returns it for the parent ID), a fake retriever with hits, and a fake model whose judge/writer prompts are captured; call `svc.StartFollowUp` with a follow-up question. Assert the follow-up reaches `Done`, the parent's question and the parent's kept-work titles appear in both the judge and writer prompts, the child report has `Sections`/`Sources`, the parent report store entry is not overwritten, and a second report turn exists. Also assert a first-round `Start` prompt contains no continuation block.
   → verify: `go -C backend test ./research/ -run TestSimpleRetrievalFollowUp` fails because the continuation block is not yet added.
2. **Implement continuation context.** In `simple.go`:
   - Add a helper that builds the continuation text from `s.parentReport(ctx, job)` (question, clipped summary, works) and appends it to the judge prompt (before candidates) and the writer prompt (before question/evidence) when `job.FollowUpOf != uuid.Nil`.
   - Set `rep.Continues = s.continuationOf(ctx, job)` when saving a non-empty simple report and on the not-covered report if the helper returns a value (use the existing `report.Report` field).
   - Leave `reportTurn` behavior as is; it already offsets citations and appends a fresh turn for the child.
   → verify: `go -C backend test ./research/ -run TestSimpleRetrievalFollowUp` passes.
3. **Extend the isolated integration test.** In `backend/research/simple_integration_test.go`, after the first simple-retrieval report, call `svc.StartFollowUp(ctx, owner, FollowUp{Parent: view.ID, Question: "What else does it say?"})`; assert the follow-up reaches `done` on the first call, the parent report still has one report turn, the conversation now has two `research_report` turns, and the follow-up's report has sections/sources. Keep the fake model prompt-aware for the continuation block.
   → verify: run the integration test against a fresh ephemeral ParadeDB container (`TEST_DATABASE_URL=... go -C backend test -tags integration ./research/ -run TestSimpleRetrievalPath -count=1`); do not touch the live local stack DB.
4. **Verify and close out.** Run `make verify` (with leaked `TRIBUTARY_*` env vars cleared) and the integration run; update this task file and INDEX in `/task-3-complete`.
   → verify: `make verify` green.

### Tests to add
- `backend/research/simple_test.go`: `TestSimpleRetrievalFollowUpContext` and a first-round non-continuation assertion.
- `backend/research/simple_integration_test.go`: follow-up assertions in `TestSimpleRetrievalPath`.

### Commit subjects
1. `V0B F04 T16 S1 Record the follow-up plan and start the task.`
2. `V0B F04 T16 S2 Carry the prior simple-retrieval question and works into follow-ups.`
3. `V0B F04 T16 S3 Prove a simple-retrieval follow-up on an isolated corpus.`
4. `V0B F04 T16 S4 Record close-out for the simple-retrieval follow-up.`

### Verify commands
- `make verify`
- `TEST_DATABASE_URL=postgres://tributary:tributary@127.0.0.1:55432/test_evals?sslmode=disable go -C backend test -tags integration ./research/ -run TestSimpleRetrievalPath -count=1` against an ephemeral ParadeDB container

### Risks / pitfalls
- `parentReport` returns nil when the parent has no question/summary; handle nil without emitting an empty continuation block.
- `simple_test.go` uses `reportMem`, which currently returns `last` for any job ID; for follow-up tests use a keyed report double or seed the parent report via a map so parent context is visible.
- The integration model must keep its prompt matching robust when a continuation block is appended; match prompt prefixes rather than exact equality.
- Do not modify the standard follow-up planner path; only the simple retrieval prompt/context code.

### Pause points
- none

### Out of scope
- Example question pool (T17), UI (T18), proof (T19).

## Commits

| S | Subject | SHA |
| --- | --- | --- |
| 1 | `V0B F04 T16 S1 Record the follow-up plan and start the task.` | 28b822ef |
| 2 | `V0B F04 T16 S2 Carry the prior simple-retrieval question and works into follow-ups.` | ec88d911 |
| 3 | `V0B F04 T16 S3 Prove a simple-retrieval follow-up on an isolated corpus.` | 19f2073a |
| 4 | `V0B F04 T16 S4 Record close-out for the simple-retrieval follow-up.` | — |
