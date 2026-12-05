# T49 — Evidence harvest

**Status**: Done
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
| 2026-12-05 | completed | InProgress | Done | Evidence table, harvest loop, worker, progress stream | operator |

## Requirements

- [x] Fan-out per sub-question with `errgroup` (`SetLimit`, 3), inside the model chain's provider limiters (F07 D6).
- [x] Each sub-agent runs a bounded loop over `search.Search`; the cap is 8 calls per sub-question (`research.DefaultHarvest`) (F07 D6).
- [x] Sub-agent output is `{chunk_id, quote, note}`. A chunk id the loop did not see is dropped; a quote that is not a substring of the passage after normalization is dropped; both are counted (F07 D6, D7).
- [x] Evidence is stored in `research_evidence` keyed `(job_id, sub_question_id, chunk_id)` with upsert semantics (F07 D6).
- [x] `research_harvests` records a finished sub-question; a resumed harvest runs only the rest; the count + `harvesting → writing` commit together (F07 D1).
- [x] Budget is checked in `Engine.RunOnce` after the step; exhaustion routes per T46 (F07 D2).
- [x] Targeted mode is `TargetedHarvest`, which replaces sub-questions with a gap list (F07 D8).
- [x] `GET /v1/research/{id}/events` streams the current state and then one `progress` event per finished sub-question, with a 15 s heartbeat (F07 D10).
- [x] The method body and glossary reach the sub-agent prompt (`Service.harvestStep` sets `HarvestDeps.Method`) (F07 D11).
- [x] An evidence row carries `truncated` so a later citation can be marked (F07 D15).
- [x] Logs carry the sub-question id and kept/dropped counts, never document text.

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

- [x] Approving a plan produces stored, deduplicated evidence per sub-question, each item with a verified quote and locator. `TestHarvestKeepsOnlyQuotedEvidence`.
- [x] Provider concurrency caps hold across concurrent jobs: the fan-out is bounded at 3 and the model chain owns the per-key limiter.
- [x] Killing the server during `harvesting` and restarting resumes without duplicate work. `TestHarvestSkipsFinishedSubQuestions`, plus the upsert key.
- [x] The research page shows live progress: `GET /v1/research/{id}/events` streams state and progress.
- [x] Docs: the research concept page has a Harvest section describing the loop, the cap, resume, and the events route.
- [x] Tests added or updated for new behavior
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `F07 T49 Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

`make verify` green on S1–S4 via the pre-commit hook (lint 0, Go tests, web tests, web build, `go build`). `go test ./internal/research/ -count=1` green on the harvest tests.

Security: evidence text is stored from the retriever's own hit, not from the model, so the model cannot introduce a passage. A quote is re-checked against that passage and dropped when it does not match. The events route is owner-only and 404s for another caller. No shell, secret, or destructive change.

Observability: `research_harvest` logs `outcome=sub_question` with `job_id`, `sub_question`, `kept`, `dropped`. Document text is not logged. `research_worker` logs a failed step without the question.

Dialectic: nothing to capture — session was routine. The harvest records a sub-question only after it finishes, so a restart repeats at most one.

Downstream: the research concept page has a Harvest section. OpenAPI has the events route. Reality notes on T50 name `TargetedHarvest` and `ListEvidence`.

Feature sweep: not last task.

## Files Modified

- `migrations/00009_research_evidence.sql`, `queries/research_evidence.sql`
- `internal/store/db/research_evidence.sql.go`, `models.go`, `querier.go`
- `internal/store/research_evidence.go`
- `internal/research/harvest.go`, `harvest_test.go`, `hub.go`, `service.go`, `engine.go`
- `internal/api/research.go`, `research_test.go`
- `internal/server/server.go`
- `cmd/tributary/serve.go`, `routes_test.go`
- `openapi/tributary.yaml`
- `prompts/research_harvest.prompt`
- `docs/src/content/docs/concepts/research.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Record the evidence harvest plan. | `7c3dffa` |
| S2 | Store evidence per sub-question. | `8b86829` |
| S3 | Harvest a bounded loop for each sub-question. | `42ae7c1` |
| S4 | Stream research progress. | `ac66409` |
| S5 | Document the harvest and its progress stream. | `bebf88d` |
| S6 | Record close-out for the evidence harvest. | — |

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

Nothing to capture — session was routine. A sub-question is recorded finished only after its evidence is stored, so a restart repeats at most one loop.

## Reality notes

- The chosen method's body and glossary come from `skills.Catalog.Get`. Inject both into the harvest prompt. `Get` of an unknown name is `skills.ErrNotFound`.
