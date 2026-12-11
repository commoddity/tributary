# T61 — Research further

**Status**: Pending
**Feature**: F10
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T60
**Next**: T62
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: report → research further → new report. Research further creates a new job in
the same thread with **no plan checkpoint**. It plans and harvests in one step,
inherits the previous turn's method and focus works, and writes its report as a new
turn.

The state machine today allows `planning` to move only to `awaiting_review`, and
`awaiting_review` is the only way into `harvesting`. A follow-up therefore needs an
explicit edge, reachable only by a job that was created as one. A plain question
that skips review is the regression this task must not introduce.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-11 | created | — | Pending | No checkpoint, inherited method, same thread | |

## Requirements

- [ ] Migration `00015`: nullable `follow_up_of uuid REFERENCES research_jobs (id)`, so a follow-up's
  parent is a fact the API returns rather than a client convention.
- [ ] `research.Allowed` gains `planning -> harvesting` **only** when the job's `follow_up` is set;
  `planStep` stores the plan and returns `Harvesting` without writing a plan turn. A test proves a
  plain job still cannot reach `harvesting` from `planning`.
- [ ] `POST /v1/research` accepts optional `follow_up_of`, `method`, `focus_works`. `follow_up_of` is
  validated: the parent exists, is the caller's, is `done`, and belongs to the same conversation.
- [ ] The method is inherited from the parent job row. A client-sent `method` is honoured only when
  the panel's control was used, which sends it explicitly; absent both, the parent's stored value
  wins over `literature-review`.
- [ ] Focus works reach the draft prompt, and any the model drops are merged into the plan with
  `added_by_reader: true`. A follow-up that silently omits the work the reader just added answers a
  different question, and there is no checkpoint to catch it.
- [ ] A sub-question is scoped to the plan's named works as it is today; the follow-up's inherited
  works are concepts on the new plan, not a second scope mechanism.
- [ ] The new report lands as a new turn, and its citation numbering continues the conversation's.
- [ ] `reportPayload` gains `method` and `works`, both true forever once the report is written, so
  the panel can show what a follow-up inherits without a second round trip.
- [ ] The panel's Research further action sends the typed question through this path; Clarification
  remains the default.

## Verification

- `make verify` green, plus the live browser spec.
- A test asserts research further creates a job in `harvesting` (or past it) with no
  `awaiting_review` turn, and a plain question still stops at the checkpoint.
- A test asserts the new job inherits the parent's method when the client sends none, and uses the
  client's value when it does.
- A test asserts a focus work the model dropped is present in the stored plan marked
  `added_by_reader`.
- A test asserts a follow-up naming another owner's job, a job that is not `done`, or a job in
  another conversation is refused.

## Notes

- `UpdateResearchPlan` already carries `method` separately from the plan JSON because the column and
  the JSON are separate truths to the API. Inheritance reads the column; the prompt is told the
  name. A draft that renames the method must not overwrite the inherited one silently.
- The plan turn's payload says `awaiting_review` forever; a follow-up job never writes one, so there
  is nothing stale for the panel to misread.
