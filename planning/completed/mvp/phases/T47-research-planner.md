# T47 — Research planner

**Status**: Done
**Feature**: F07
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T46
**Next**: T48
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: question → plan review → cited report → export. This task proves the first
user-visible step: a submitted research question becomes a stored, validated plan
(sub-questions, concept skeleton, method, search strategies) and the job pauses in
`awaiting_review`. It follows T46 because the planner is the first real step
handler plugged into the engine, and precedes T48 because the checkpoint UI needs a
plan to show. It adds the create/read research API so the step is provable by a
request, not only by a unit test.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-05 | started | Pending | InProgress | Plan validator and draft first. HTTP routes follow. | operator |
| 2026-12-05 | completed | InProgress | Done | Plan validator, draft, and create/read routes | operator |

## Requirements

- [ ] `POST /v1/research` (question; optional method name; optional filters) creates a job in `planning` after the T46 limit reservation; requires permission `research:run`; input validated at the boundary (question length, filter values per F02 D3); `GET /v1/research/{id}` returns state + plan to the owner only (F08 D1, D4; F05 D2).
- [ ] Planner step produces JSON via structured output: 3–7 sub-questions (stable ids); concept skeleton (concepts, actors, places, periods, relations between them); chosen method `name`; per sub-question search strategies (queries + filters) (F08 D4).
- [ ] Skeleton grounded in corpus: planner input includes `ListFacets` topics/sources and a light `Search` on the question through the internal retrieval interface (F08 D4; F02 D11).
- [ ] Method chosen from T45 summaries; a user-supplied method is honoured; an unknown method name is a validation error (F08 D3, D4).
- [ ] Plan validated in code (sub-question count, method exists, filters valid, strategy per sub-question); repair policy for invalid model output (one retry vs fail) chosen during /task-1-plan (F08 D4).
- [ ] Valid plan stored on the job and `planning → awaiting_review` committed in one transaction with its event; re-running the step after a crash does not store a second plan (F08 D1).
- [ ] Prompt in `prompts/` as a versioned Dotprompt file; version stored with the plan and logged; model role (`utility` vs `chat`) chosen during /task-1-plan (F03 D6).
- [ ] Every model call goes through the F03 `Model` interface (provider chain, refusal fallback) and records usage tagged with the job id; spend counts against the job budget (F03 D3, D4; F08 D2).
- [ ] Skeleton relations are constrained to the closed vocabulary held in `internal/research` (`contradicts`, `mediates`, `reproduces`, `determines`, `transforms_into`, `presupposes`, `expresses`); an unknown relation is a validation error, not free text (F08 D12).
- [ ] Skeleton concept nodes support an optional `period` and an optional `sense`; two nodes may share a term with different senses and are never merged (F08 D12).
- [ ] The validated plan — relations and periods included — is what T48 renders and what authorises harvest; nothing is retrieved before approval (F08 D13).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `internal/research/` (planner step, plan types + validator shared with T48), `prompts/research_plan.prompt` (name chosen during /task-1-plan), `internal/api/` (research handlers), `openapi/tributary.yaml`.
- Spokes: `harness.mdc`, `genkit.mdc` (structured output; Z.ai rejects forced `tool_choice`), `retrieval.mdc` (internal interface, filters), `security.mdc`, `accounts.mdc` (permission + limits), `go.mdc` logging.
- Pitfall: the plan validator is the trust boundary for both model output (here) and user edits (T48) — one function, not two.
- Pitfall: "Research job runs a step twice after restart" — plan write + transition in one transaction.
- Reference: `planning/intents/F08.md` (D3, D4), `planning/intents/F03.md` (D1–D6).

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-05
**Codebase snapshot:** `59ffb34` on `T47-research-planner`
**Feature:** F07
**Behavior change:** yes
**Irreversible:** no

### Context for executor

F07 D13 wins over the stub's "light Search": the planner may read facet names and must not retrieve passages. Harvest after approval is the first retrieval. Invalid model JSON is retried once, then the job stays in `planning`. The utility model role is used. Relations are the closed set in `internal/research.Relations`.

### Binding choices

- One retry, then a typed error. No second plan row.
- `POST /v1/research` and `GET /v1/research/{id}` are the next slice. They are not in S1.
- Question length cap is 4000 runes.

### Key files

- `internal/research/plan.go`, `plan_test.go`
- `internal/research/planner.go`, `planner_test.go`
- `prompts/research_plan.prompt` version `v1`

### Steps

1. `Validate` and `DraftPlan` are in S1. → verify: `go test ./internal/research/ -count=1 -run 'TestValidate|TestDraft'` passes.
2. Next slice: store the plan JSON on the finish transition, add the two routes with `research:run`, owner checks, and OpenAPI. → verify: route test and handler tests pass.

### Commit subjects

1. `F07 T47 S1 Record the research planner plan.`
2. `F07 T47 S2 Validate a research plan before retrieval.`

### Verify commands

- `make verify`

### Pause points

- none

### Out of scope for S1

- HTTP, OpenAPI, and wiring `DraftPlan` into `Engine.RunOnce`.

## Test Plan

- Fake model (scripted structured outputs) + fixture facets/search results; no network.
- Validator table: 2 and 8 sub-questions rejected; 3 and 7 accepted; unknown method; invalid filter; sub-question without strategy; missing skeleton fields.
- Planner step: valid output → plan stored, state `awaiting_review`, one event; invalid output → repair policy behaviour; provider refusal → next provider used.
- Idempotency: run the planner step twice for the same job → one plan, one transition.
- Usage: each fake call recorded with the job id and prompt version.
- Handler tests: 401 without token, 403 without `research:run`, 429 `limit_reached` when reservation fails, 404 for another user's job, 400 on oversized question; OpenAPI route-coverage test passes.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it); `make test-integration` for store paths
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] `POST /v1/research` with a sample-corpus question yields a job that reaches `awaiting_review` with a valid plan (fake model). `TestStartStoresAValidPlan`.
- [x] Invalid model plans never reach `awaiting_review` unvalidated. `TestStartKeepsAnInvalidPlanInPlanning`.
- [x] Plan contains 3–7 sub-questions, a grounded skeleton, an existing method and strategies per sub-question. `TestValidatePlan`.
- [x] Docs: the research concept page describes create/read. OpenAPI lists `POST /v1/research` and `GET /v1/research/{id}`.
- [x] Tests added or updated for new behavior
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `F07 T47 Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

`make verify` green on S1–S4 via the pre-commit hook (lint 0, Go tests, web tests, web build, `go build`).

Security: `POST` and `GET` require `research:run`. A missing token is 401 and a token without the permission is 403 (`TestRoutePermissions`). Another caller gets 404. The question is length-capped and is not written on the created log line. Filters are checked before the job is created. No new secret or migration.

Observability: a created job logs `research` with `outcome=created`, `job_id`, and `state`. A rejected draft logs `plan_invalid`. A limit logs `limit_reached`. Failures log `error_class`.

Dialectic: nothing to capture — session was routine. The plan is validated in code before `awaiting_review`.

Downstream: `docs/src/content/docs/concepts/research.md` describes the two routes and the closed relation list. OpenAPI matches the router. README does not name the routes. T48's reality note names `GET /v1/research/{id}`.

Feature sweep: not last task.

## Files Modified

- `internal/research/plan.go`, `planner.go`, `service.go`, and their tests
- `internal/research/engine.go` — a step may attach a plan
- `internal/store/research.go`, `queries/research.sql`, `internal/store/db/research.sql.go`
- `internal/api/research.go`, `research_test.go`, `openapi_test.go`
- `cmd/tributary/serve.go`, `routes_test.go`
- `openapi/tributary.yaml`
- `prompts/research_plan.prompt`
- `docs/src/content/docs/concepts/research.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Record the research planner plan. | `7cddbd4` |
| S2 | Validate a research plan before retrieval. | `eae23b8` |
| S3 | Serve a research plan over HTTP. | `e1957f0` |
| S4 | Reject an empty research filter value. | `41e1352` |
| S5 | Record close-out for the research planner. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

The create path needs a signed-in user with `research:run` and a configured utility model. Without a token the route refuses the call:

```bash
go test ./internal/research/ ./internal/api/ -count=1 -run 'TestValidatePlan|TestDraftPlan|TestStart|TestResearch'
curl -s -o /tmp/research-body -w '%{http_code}\n' -X POST http://127.0.0.1:8080/v1/research \
  -H 'content-type: application/json' \
  -d '{"question":"How did the term change?"}'
```

Success: the test line ends in `ok`. The curl prints `401` when `tributary serve` is running and the request has no token. A token with `research:run` and a utility model returns `200` and `"state":"awaiting_review"`.

## Learnings

Nothing to capture — session was routine. Invalid drafts stay in `planning`. Passage retrieval waits until the plan is approved.

## Reality notes

- Methods load through `skills.Load(cfg.ResearchMethodDirs)`. `List` is the planner menu. `Get` returns the body and glossary. An operator file replaces a shipped method of the same name. `research.method_dirs` is a comma-separated string, not a YAML sequence.
- Jobs already exist. `research.Engine` claims `planning` and commits a transition. The planner step should return `awaiting_review` and store the plan JSON on that transition. Budget is `research.job_budget_usd`. There is no HTTP route yet.
