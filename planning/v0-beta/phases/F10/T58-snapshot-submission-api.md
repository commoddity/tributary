# T58 — Done snapshot and feedback-submission API

**Status**: Pending
**Feature**: F10
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T57
**Next**: T59
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no
## Description

Path: a signed-in user holding `beta:feedback` marks a report done. The server freezes
the conversation's complete state at that moment — originating plan and report, every
follow-up question and answer, citations, evidence, revisions, events and trace — and
records the report survey and citation ratings as one immutable submission. Missing
trace or bundle data is recorded in an `unavailable` list and never blocks submission.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-18 | created | — | Pending | stub from the confirmed F10 intent | |

## Requirements

- [ ] `POST` done for a conversation/report freezes a snapshot from stored rows only:
      the full conversation including follow-ups, jobs, reports, citations, evidence,
      events and trace, plus the debug bundle shape where available.
- [ ] The service records which fields were unavailable (`unavailable` list) instead of
      failing when trace capture or bundle data is missing.
- [ ] Beta test mode turns `research.post_harvest_checkpoint` on for the tester's
      research runs (the shipped global default stays `false`), so every beta run
      pauses at the post-harvest checkpoint before writing.
- [ ] A checkpoint-feedback submit endpoint accepts the tester's post-harvest
      feedback (verdict per sub-question, free text, action taken: approve / stop-edit)
      and persists it with the coverage payload the tester saw, sub-question ids, user
      id, conversation id and job id, joined to the same response/snapshot as the report
      survey; it makes no paid model call and never blocks the job on missing feedback.
- [ ] Submission records the typed report survey and any number of citation ratings in
      one transaction; a bad rating requires a valid active lookup category and `other`
      requires free text.
- [ ] Every feedback route is guarded by both the `beta.feedback` flag and the
      `beta:feedback` permission; flag-off or missing permission returns the documented
      4xx/404.
- [ ] A second submit for the same frozen snapshot is refused as immutable; a frozen but
      unsubmitted done state can be discarded.
- [ ] No paid model call is made by snapshot assembly or submission.
- [ ] OpenAPI spec and route registration tests are updated in the same change.
- [ ] `make verify` green.

## Verification

- `make verify` green, plus integration tests for snapshot contents, follow-up
  inclusion, partial capture, permission/flag refusal, immutability and category
  validation.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `security.mdc` and `retrieval.mdc`: validate at the boundary, register the
  route family in `backend/api/openapi_test.go` and `backend/openapi.yaml`.
- `beta.feedback` turns on trace capture; traces are also recorded for admin debug export.
