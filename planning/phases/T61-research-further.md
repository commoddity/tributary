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
| 2026-12-11 | planned | Pending | Planned | Persistence, state edge, service, API and client in five slices | |
| 2026-12-11 | completed | InProgress | Done | Follow-up goes straight to harvest; verify and integration green | operator |

## Execution plan

**Date:** 2026-12-11
**Codebase snapshot:** `8fd5906` on `T61-research-further`
**Feature:** F10
**Behavior change:** yes
**Irreversible:** no

Binding choices:

- **`follow_up_of` is a column, not a request flag.** The state machine needs it on the
  claimed row, so a worker knows the job may skip the checkpoint.
- **`focus_works` is a column too.** The planner runs in a step, not in the request, so an
  in-memory value cannot reach it; and a planner retry would otherwise drop the reader's
  works silently.
- **The merge happens after drafting, capped at `maxSources`,** so the stored plan always
  names the pinned works even when the model ignored them.
- **The parent's thread is the continuation's thread**, taken from the parent row rather
  than from the request, so a reloaded job and a fresh one agree.
- **`ErrNotFollowable` is 409 and a foreign parent is 404**, matching every other research
  route's "not yours is not there" rule.

Slices: `8271788` (schema and store), `29f89dd` (state edge and service), `16b4cea` (API and
client), `fb1fd18` (focus works on the read paths), `8d324ce` (planner prompt).

Note: `8271788` changes the store signature before its callers, so it does not compile on
its own; the tip is green. History is not rewritten for that, per `general.mdc`.

## Requirements

- [x] Migration `00015`: nullable `follow_up_of uuid REFERENCES research_jobs (id)`, so a follow-up's
  parent is a fact the API returns rather than a client convention.
- [x] `research.Allowed` gains `planning -> harvesting` **only** when the job's `follow_up` is set;
  `planStep` stores the plan and returns `Harvesting` without writing a plan turn. A test proves a
  plain job still cannot reach `harvesting` from `planning`.
- [x] `POST /v1/research` accepts optional `follow_up_of`, `method`, `focus_works`. `follow_up_of` is
  validated: the parent exists, is the caller's and is `done`; the continuation writes into the
  parent's conversation, which is how "the same thread" is guaranteed rather than checked.
- [x] The method is inherited from the parent job row. A client-sent `method` is honoured when the
  panel's control sends it explicitly; absent both, the parent's stored value wins over
  `literature-review`.
- [x] Focus works reach the draft prompt, and any the model drops are merged into the plan with
  `added_by_reader: true`. A follow-up that silently omits the work the reader just added answers a
  different question, and there is no checkpoint to catch it.
- [x] A sub-question is scoped to the plan's named works as it is today; the follow-up's inherited
  works are concepts on the new plan, not a second scope mechanism.
- [x] The new report lands as a new turn, and its citation numbering continues the conversation's.
- [x] `reportPayload` gains `method` and `works`, both true forever once the report is written, so
  the panel can show what a follow-up inherits without a second round trip.
- [x] The panel's Research further action sends the typed question through this path; Clarification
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

## Verification record

`make verify` green at `8d324ce`; `make test-integration` green for `api`, `database/store` and
`research`, including the new `TestFollowUpOfRoundTrips`, which proved a defect the unit tests could
not: the read paths set the parent but not the focus works, so a claimed job lost them.

Tests added: `TestFollowUpSkipsTheCheckpoint`, `TestFollowUpInheritsTheParentsMethod`,
`TestFollowUpMergesTheFocusWorksTheModelDropped`, `TestFollowUpRefusesAnUnfinishedOrForeignParent`,
`TestStartStoresAFocusWorklessFirstQuestion`, `TestFollowUpMaySkipTheCheckpoint`,
`TestDraftPlanNamesTheReadersPinnedWorks`, `TestResearchFollowUpUsesTheParent`,
`TestResearchFollowUpRefusals`, `TestFollowUpOfRoundTrips` (integration).
