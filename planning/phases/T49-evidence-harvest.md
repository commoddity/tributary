# T49 — Evidence harvest

**Status**: InProgress
**Feature**: F07
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T48
**Next**: T50
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: question → plan review → cited report → export. This task proves that an
approved plan turns into verified evidence: parallel sub-agents, one per
sub-question, run bounded search/expand loops within provider concurrency caps and
store deduplicated evidence items whose quotes are checked against passage text at
retrieval time. It follows T48 because only an approved job enters `harvesting`,
and precedes T50 because the writer cites only stored evidence. It also adds live
progress over SSE, since harvest is the first long-running step a user waits on.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-05 | started | Pending | InProgress | Evidence table, bounded sub-agent loop, SSE progress | operator |

## Requirements

- [ ] Fan-out per sub-question with `errgroup` (`SetLimit`) and the shared per-provider limiters from F03 (process-wide, not per job), so concurrent jobs together respect provider caps (e.g. 8 concurrent per key) (F08 D6; F03 D3).
- [ ] Each sub-agent runs a bounded tool loop over the internal retrieval interface (`Search`, `Expand`; `Fetch` only within budget), seeded by the plan's strategies; default max 8 tool calls, configurable (F08 D6; F02 D11).
- [ ] Sub-agent output: evidence items `{chunk_id, locator, quote, note}`; `chunk_id` must have been returned by a tool call in that loop; quote must be found in the passage text after normalization (reuse the F03 citation verifier); failures dropped and logged (F08 D6, D7).
- [ ] Evidence stored in a new table (name chosen during /task-1-plan) with a unique key `(job_id, sub_question_id, chunk_id)` and upsert semantics; cross-sub-question dedup for the writer view chosen during /task-1-plan (F08 D6; "Research job runs a step twice after restart").
- [ ] Per-sub-question completion is recorded; a resumed harvest runs only unfinished sub-questions; final evidence + `harvesting → writing` commit in one transaction (F08 D1).
- [ ] Budget checked before each model call; exhaustion stops harvest and moves to `writing` (usable evidence) or `failed` (none) per T46 (F08 D2).
- [ ] Targeted mode: harvest accepts a gap list (from T50 self-review) and searches only for those gaps (F08 D8).
- [ ] SSE progress stream for a job (route chosen during /task-1-plan): events per state change and per sub-question progress, `warning`, `error`, `done`; heartbeat every 15 s; events derived from `research_events`; reconnect/replay semantics chosen during /task-1-plan. Research page shows live progress (F08 D10; F03 D7).
- [ ] The method body and its glossary are included in the sub-agent prompt, so passages are interpreted with the declared senses rather than at plain-text face value (F08 D11).
- [ ] Evidence records whether its source section was read whole or truncated at the context budget, so a later citation can be marked accordingly (F08 D15).
- [ ] Logs: per sub-question tool-call count, evidence kept/dropped counts, limiter waits; no document text at info level (`go.mdc` logging).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `internal/research/` (harvest step, sub-agent loop, evidence store), `migrations/` + `queries/` (evidence table, completion markers), `prompts/research_harvest.prompt` (name chosen during /task-1-plan), `internal/api/` (SSE handler), `openapi/tributary.yaml`, `web/src/` (progress view).
- Spokes: `harness.mdc`, `genkit.mdc` (tool loops; `compat_oai` JSON-escapes string tool outputs — return structured objects), `retrieval.mdc`, `database.mdc`, `go.mdc` logging, `astro.mdc`.
- Pitfall: limiters must be shared across jobs; a per-job limiter lets two jobs exceed a provider's per-key cap.
- Pitfall: a mid-stream provider error inside a sub-agent is an error, not a finished loop (`harness.mdc`).
- Consider splitting during /task-1-plan: harvest engine, then SSE progress + UI.
- Reference: `planning/intents/F08.md` (D6, D8, D10), `planning/intents/F03.md` (D2, D3, D7).

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-05
**Codebase snapshot:** `7ac7b99` on `T49-evidence-harvest`
**Feature:** F07
**Behavior change:** yes
**Irreversible:** no

### Context for executor

The harvest is one bounded loop per sub-question. Each turn searches once and asks the model to keep passages. A quote that is not a substring of the passage after normalization is dropped. A chunk id the loop did not see is dropped. A sub-question that finished is skipped on a later run.

**Binding choices**

- Concurrency is `errgroup` with a limit of 3. Provider limiters stay in the model chain, which already bounds per-key requests, so the harvest does not add a second limiter.
- The tool-call cap is 8 per sub-question (`research.DefaultHarvest`). Exhausting it records the sub-question as finished with what it kept.
- A harvest that keeps nothing moves the job to `failed` with `no_evidence` rather than writing from nothing.
- Evidence rows are keyed `(job_id, sub_question_id, chunk_id)`, so a replayed sub-agent updates.
- `GET /v1/research/{id}/events` streams the current state first, then hub events. Nothing is replayed, so the client reads the job row for the state it missed.
- The worker starts with the listener and stops with it.

### Steps

1. Migration `00009_research_evidence.sql`, queries, store methods. → verify: `go build ./internal/store/...`.
2. `internal/research/harvest.go` and its tests with a fake retriever and a scripted model. → verify: `go test ./internal/research/ -count=1 -run TestHarvest`.
3. `harvestStep` on the service, `Hub`, and `Worker`. → verify: `go test ./internal/research/ -count=1`.
4. The SSE route and its OpenAPI entry. → verify: `go test ./internal/api/ ./cmd/tributary/ -count=1`.
5. Document the harvest and the events route. → verify: the concept page names the events route.

### Commit subjects

1. `F07 T49 S1 Record the evidence harvest plan.`
2. `F07 T49 S2 Store evidence per sub-question.`
3. `F07 T49 S3 Harvest a bounded loop for each sub-question.`
4. `F07 T49 S4 Stream research progress.`
5. `F07 T49 S5 Document the harvest and its progress stream.`
6. `F07 T49 S6 Record close-out for the evidence harvest.`

### Verify commands

- `make verify`

### Risks / pitfalls

- Do not run the harvest inside the claim transaction.
- A quote check compares against the passage the search hit carried, not the whole document.
- `sqlc` needs named arguments for a `jsonb` column; a positional `$7::jsonb` failed to type.

### Pause points

- none

### Out of scope

- The writer, the reviewer, and targeted re-harvest. T50 owns those.

## Test Plan

- Fake model with scripted tool calls + fixture retrieval results; no network.
- Tool-call cap: a fake that never stops is cut at 8 calls (and at a configured lower cap).
- Limiter: instrumented fake provider records max concurrent calls across two jobs; never exceeds the cap.
- Evidence validation: unknown `chunk_id` dropped; paraphrased quote dropped; valid item kept with locator.
- Dedup: the same chunk returned twice for one sub-question stores one row.
- Budget: exhaustion mid-harvest → `writing` with evidence / `failed` without.
- Targeted mode: gap list limits searches to the gaps.
- Integration kill-and-resume: cancel during `harvesting` after some sub-questions finish; restart; assert finished sub-questions are not re-run, no duplicate evidence rows, no duplicate usage entries.
- SSE handler tests: event order for a scripted job, heartbeat, `error` on failure, `done` at end.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it); `make test-integration`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] Approving a plan produces stored, deduplicated evidence per sub-question, each item with a verified quote and locator.
- [ ] Provider concurrency caps hold across concurrent jobs.
- [ ] Killing the server during `harvesting` and restarting resumes without duplicate work.
- [ ] The research page shows live progress per state and sub-question.
- [ ] Docs: SSE research events reference added; research mode concept page gains harvest, limits and resume behaviour; configuration reference (tool-call cap, concurrency) updated.
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F07 T49 Sn One sentence.`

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
| S1 | Record the evidence harvest plan. | — |
| S2 | Store evidence per sub-question. | — |
| S3 | Harvest a bounded loop for each sub-question. | — |
| S4 | Stream research progress. | — |
| S5 | Document the harvest and its progress stream. | — |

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

- The chosen method's body and glossary come from `skills.Catalog.Get`. Inject both into the harvest prompt. `Get` of an unknown name is `skills.ErrNotFound`.
