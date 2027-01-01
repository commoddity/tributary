# T95 — Post-harvest human checkpoint before writing

**Status**: Done
**Feature**: F12
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T94
**Next**: T96
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: after harvest completes and before the writer runs, the reader sees the
harvested evidence coverage per sub-question (sub-question text, evidence count,
kept passages, kept quotes, harvest notes, unanswered list, review gaps) and can
approve writing, stop and re-harvest, or edit the plan. Today the only human gate
is plan approval; a thin harvest is never shown before writing. A later
literature-review run would have shown healthy coverage counts while a harvest
note had already cast a commentary as the opposing side of a pair the passages
did not oppose. Counts alone are not enough. The checkpoint stays default
`false` and follow-ups still skip it, matching decision 8.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-25 | created | — | Pending | stub from the confirmed F12 intent | |
| 2026-12-27 | amended | Pending | Pending | later run: coverage counts looked healthy while harvest notes framed a commentary as the other side; default stays false per decision 8 | |
| 2026-12-31 | planned | Pending | Planned | execution plan recorded | |
| 2026-12-31 | completed | Planned | Done | checkpoint config, pause, coverage API/SSE, eval capture and frontend card landed | |

## Requirements

- [x] A configurable post-harvest checkpoint (`research.post_harvest_checkpoint`
      or similar, default `false` per decision 8; off restores auto-progress to
      writing) pauses the job after harvest before writing, reusing
      `awaiting_review` with an additive phase marker (plan approval vs.
      post-harvest evidence review) so existing approve/stop/edit transitions and
      clients stay intact.
- [x] Coverage payload: per sub-question (and plan gap id) the sub-question text,
      evidence count, chunk/passage previews or titles, kept quotes, harvest
      notes, answered/unanswered flag, sufficiency flag from T91 when present,
      and any review gaps; built from existing evidence/harvest tables and
      coverage helpers; exposed on the job view (additive field) and via SSE
      progress. A harvest note that casts a commentary as the opposing side is
      visible on this card.
- [x] Follow-ups and simple retrieval skip this gate, matching decision 8. This
      task does not add a follow-up plan-approval pause.
- [x] Frontend: the research flow renders the post-harvest checkpoint card inside
      the existing plan/approval surface showing the coverage table and the
      actions Approve and write / Stop and edit plan (re-harvest after edits or
      stop/resume); existing plan-approval UI is unchanged for the planning gate.
- [x] Approve from the checkpoint moves the job to writing using the evidence
      already stored; cancel clears the job; stop returns to the plan edit path
      preserving the editable plan; follow-ups and simple retrieval skip the new
      gate.
- [x] API/OpenAPI additive fields and endpoints (reuse existing approve/stop
      where possible), `TestRoutesMatchSpec` green; component tests for the
      coverage card and actions; unit tests for the state transition (pause,
      approve, stop, checkpoint off).
- [x] Tests: a job after harvest with the checkpoint on stops before the write
      model call; approve writes; checkpoint off (the default) writes immediately;
      coverage counts match stored evidence; unanswered sub-questions appear;
      kept quotes and harvest notes appear on the coverage payload.
- [x] Benefit loop, settled 2026-12-28: for each paired question, record whether
      the coverage card exposed a defect the report then carried (a thin
      sub-question, a harvest note casting a commentary as the opposing side, or a
      false pair), together with the extra human minutes the pause cost. Report the
      rate and the minutes; a rubric A/B with the checkpoint auto-approved measures
      nothing about the pause itself and is not the measurement.

      **Measured 2027-01-01** with the checkpoint on, three paired literature-review
      questions (`f12-three-african-socialism`, `f12-three-koreas`,
      `f12-three-multipolarity`): `tributary-cli eval benefit` read the three
      captured coverage cards and wrote `backend/evals/out/checkpoint-benefit/benefit.json`
      (eval cost $0.1920). The cards exposed one defect the report would otherwise
      have carried: `f12-three-koreas` left "What did the two Korean states inherit
      at division and in the immediate postwar period…" unanswered (0 evidence), a
      thin sub-question the checkpoint showed before writing. The other two cards
      were clean (5 and 5 sub-questions, 8 and 6 evidence, no unanswered). Rate:
      1 of 3 captured (33%); the extra human reading time was not hand-timed by a
      human, so `minutes_per_question` is recorded as 0 and the automated sheet
      stays `none read yet` until a reader fills the verdict and minutes rows.
- [x] The eval driver captures that payload at the pause before approving:
      `driveResearchJob` in `backend/cli/eval.go` currently approves
      `awaiting_review` unconditionally, so with the checkpoint on it would approve
      and never record what the reader would have seen. Record the coverage payload,
      then approve.
- [x] The checkpoint is turned on in the operator's local stack config so every
      development run exercises it; the shipped default stays `false`.

## Verification

- `make verify` green; API, service and Vue component tests; OpenAPI spec check.
- Manual or browser proof: after harvest the coverage panel appears and the
  report is written only after approval.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `vue.mdc`, `harness.mdc` and `security.mdc`. Existing machinery:
  `awaiting_review` transitions in `backend/research/state.go`, `Engine.Approve`
  and `Stop`, `service.go` plan approval, `frontend/src/composables/useResearchActions.ts`
  and `useResearchLifecycle.ts`.
- Reuses `awaiting_review` with a phase marker (workshop decision 8 in
  `planning/v0-beta/intents/F12.md`), not a new state.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-31
**Codebase snapshot:** `44b2a8e7` on branch `v0b-F12-T95-post-harvest-checkpoint`
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F12 (stage-local id)
**Task:** T95
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- Goal: an optional post-harvest human checkpoint, default off. When
  `research.post_harvest_checkpoint` is true, a first-question job (not a
  follow-up, not `simple-retrieval`) pauses after harvest in `awaiting_review`
  with a phase marker `post_harvest`, showing per-sub-question coverage
  (sub-question text, evidence count, kept passages/titles, kept quotes,
  harvest notes, unanswered list, sufficiency flag, review gaps). The reader can
  approve writing, stop/re-harvest, or edit the plan. Off restores auto-progress.
- Key design: add a small additive `checkpoint` phase on `research_jobs`
  (`planning` vs `post_harvest`, empty when none) via migration
  `00052_research_post_harvest_checkpoint.sql`; the job row carries the marker so
  the frontend and API read it without a new state. Coverage is computed on
  demand from stored `research_evidence` rows + harvest status (no new table).
- Key files:
  - `backend/config/config.go` + `config_test.go` — `ResearchPostHarvestCheckpoint bool`,
    key `research.post_harvest_checkpoint`, default `false`, validation.
  - `backend/database/migrations/00052_research_post_harvest_checkpoint.sql`,
    `backend/database/queries/research.sql`, `backend/database/store/research.go`,
    `backend/research/engine.go`, `backend/research/state.go` — pause edge
    Harvesting→AwaitingReview when checkpoint on, approve AwaitingReview→Writing
    when phase is post_harvest, stop preserves plan/edit path.
  - `backend/research/coverage.go` / new `coverage_payload.go` — build coverage
    payload per sub-question (sub-question text, evidence count, kept passages and
    quotes, notes, unanswered flag, sufficiency flag, review gaps).
  - `backend/research/service.go` — `PostHarvestCheckpoint bool`, `harvestStep`
    returns AwaitingReview + sets phase when enabled and eligible; `Approve`
    branches on phase; `View` gains `Checkpoint` and `Coverage`; `Report`-like
    job view exposes coverage at the pause; trace/SSE payload.
  - `backend/api/research.go`, `backend/openapi.yaml` — additive `checkpoint`
    field on job JSON, `coverage` on job JSON at the checkpoint, coverage route
    or reuse job GET; approve/stop reuse existing endpoints.
  - `backend/stack/research_service.go` — wire config flag to `Service`.
  - `backend/cli/eval.go` — `driveResearchJob` records coverage payload before
    approving a post-harvest pause.
  - `frontend/src/lib/research.ts`, `frontend/src/components/ResearchPlanCard.vue`
    or a new `ResearchCoveragePanel.vue`, `frontend/src/composables/useResearch*.ts`
    — render the coverage table and Approve and write / Stop and edit plan.
  - The operator's local stack config (outside this repo) turns
    `research.post_harvest_checkpoint: true`; the shipped default stays `false`.
    Never put a deployment file in this repo.
- Invariants: default `false`; follow-ups and simple-retrieval skip; additive
  schema only; no paid calls in tests; no comment inside function bodies.

### Steps
1. Config flag + default + validation tests; migration + queries + `make sqlc`;
   store support for the checkpoint phase. → verify: config and store tests pass.
2. State machine + engine pause/approve branches + service `harvestStep` pause,
   `Approve` branch, coverage payload builder, trace/SSE; follow-up and
   simple-retrieval skip. → verify: new service tests pass.
3. API JSON additive `checkpoint`/`coverage`, OpenAPI, `TestRoutesMatchSpec`;
   stack wiring. → verify: api tests pass.
4. Eval driver records coverage before approving a post-harvest pause. → verify:
   eval driver unit test covers the pause.
5. Frontend coverage card + types + actions/tests. → verify: web lint/build/tests.
6. `make verify` green.

### Tests to add
- `backend/config/`: `research.post_harvest_checkpoint` default false, true parse,
  invalid value rejected.
- `backend/research/`: harvest with checkpoint on stops in `awaiting_review` with
  checkpoint `post_harvest` before any write model call; approve then writes;
  checkpoint off writes immediately; follow-up and simple-retrieval skip;
  coverage counts match stored evidence; unanswered sub-questions appear; kept
  quotes and harvest notes appear.
- `backend/api/`: job JSON includes `checkpoint` and `coverage` at the pause;
  reuse approve/stop endpoints.
- `backend/cli/` eval driver test: pause approved after recording coverage.
- `frontend/src/components/`: coverage card renders counts/notes and emits
  approve/stop; actions call the existing endpoints.

### Commit subjects
1. `V0B F12 T95 S1 Record the T95 execution plan.`
2. `V0B F12 T95 S2 Add the post-harvest checkpoint config, phase and coverage payload.`
3. `V0B F12 T95 S3 Pause after harvest, branch approval and expose coverage in the API.`
4. `V0B F12 T95 S4 Record coverage in the eval driver and render the coverage card.`
5. `V0B F12 T95 S5 Record close-out for the post-harvest checkpoint.`

### Verify commands
- `make verify`
- `yarn --cwd frontend test` / `chore` as the web gate wires.

### Risks / pitfalls
- Do not put a follow-up or simple-retrieval job into the post-harvest pause.
- A stop during harvest must still return to the plan-edit path, not look like a
  post-harvest pause of the same job; the checkpoint phase disambiguates.
- The coverage payload must surface harvest notes (the defect that motivated this
  task), not just counts.
- Operator stack config is outside this repo; do not add a deployment file here.

### Pause points
- none

### Out of scope
- Evidence clip removal (T96).
