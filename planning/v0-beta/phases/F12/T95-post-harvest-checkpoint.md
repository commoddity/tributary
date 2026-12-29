# T95 — Post-harvest human checkpoint before writing

**Status**: Pending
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

## Requirements

- [ ] A configurable post-harvest checkpoint (`research.post_harvest_checkpoint`
      or similar, default `false` per decision 8; off restores auto-progress to
      writing) pauses the job after harvest before writing, reusing
      `awaiting_review` with an additive phase marker (plan approval vs.
      post-harvest evidence review) so existing approve/stop/edit transitions and
      clients stay intact.
- [ ] Coverage payload: per sub-question (and plan gap id) the sub-question text,
      evidence count, chunk/passage previews or titles, kept quotes, harvest
      notes, answered/unanswered flag, sufficiency flag from T91 when present,
      and any review gaps; built from existing evidence/harvest tables and
      coverage helpers; exposed on the job view (additive field) and via SSE
      progress. A harvest note that casts a commentary as the opposing side is
      visible on this card.
- [ ] Follow-ups and simple retrieval skip this gate, matching decision 8. This
      task does not add a follow-up plan-approval pause.
- [ ] Frontend: the research flow renders the post-harvest checkpoint card inside
      the existing plan/approval surface showing the coverage table and the
      actions Approve and write / Stop and edit plan (re-harvest after edits or
      stop/resume); existing plan-approval UI is unchanged for the planning gate.
- [ ] Approve from the checkpoint moves the job to writing using the evidence
      already stored; cancel clears the job; stop returns to the plan edit path
      preserving the editable plan; follow-ups and simple retrieval skip the new
      gate.
- [ ] API/OpenAPI additive fields and endpoints (reuse existing approve/stop
      where possible), `TestRoutesMatchSpec` green; component tests for the
      coverage card and actions; unit tests for the state transition (pause,
      approve, stop, checkpoint off).
- [ ] Tests: a job after harvest with the checkpoint on stops before the write
      model call; approve writes; checkpoint off (the default) writes immediately;
      coverage counts match stored evidence; unanswered sub-questions appear;
      kept quotes and harvest notes appear on the coverage payload.
- [ ] Benefit loop, settled 2026-12-28: for each paired question, record whether
      the coverage card exposed a defect the report then carried (a thin
      sub-question, a harvest note casting a commentary as the opposing side, or a
      false pair), together with the extra human minutes the pause cost. Report the
      rate and the minutes; a rubric A/B with the checkpoint auto-approved measures
      nothing about the pause itself and is not the measurement.
- [ ] The eval driver captures that payload at the pause before approving:
      `driveResearchJob` in `backend/cli/eval.go` currently approves
      `awaiting_review` unconditionally, so with the checkpoint on it would approve
      and never record what the reader would have seen. Record the coverage payload,
      then approve.
- [ ] The checkpoint is turned on in the operator's local stack config so every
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
