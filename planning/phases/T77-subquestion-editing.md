# T77 — Sub-question editing

**Status**: Pending
**Feature**: F15
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T67
**Next**: T78
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: reader rewrites a line → report follows it. This is the one structured edit
that changes what the harvest searches, and therefore the one that most changes the
report. It goes first because it is the cheapest to prove and the most direct answer
to "the plan is the reader's".

A reader rewrites a sub-question's text; the server re-derives its queries with one
utility call and revalidates the whole plan. The existing word-edit path attempts
this through prose and has a measured failure mode: asked to change the method, the
model reported success and returned the plan unchanged, which is why the method is
applied server-side today. A structured control is the fix for that class of bug.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-11 | created | — | Pending | First F15 slice; splits out of the F10 grill | |

## Requirements

- [ ] A sub-question's text is editable in the checkpoint's Modify plan panel. Saving writes through
      `PATCH /v1/research/{id}/plan` with the revision guard; no second write path.
- [ ] A changed sub-question keeps its id and its position unless the reader moves it; ids are what
      relations and evidence key on.
- [ ] The server regenerates the queries for a changed sub-question with one utility call and
      validates the plan with `research.Validate` before storing. A client never invents queries.
- [ ] Reordering sub-questions writes the new order through the same endpoint, and the report's
      sections follow that order.
- [ ] The regenerated queries reach the harvest prompt; a test proves they are used, not merely stored.
- [ ] The free-text instruction path stays, but it is no longer the only control.
- [ ] A stale revision is still refused, including after a reorder-only edit.
- [ ] The plan turn in the thread shows the edited text after a reload.

## Verification

- `make verify` green, plus the live browser spec.
- A test asserts a valid rewrite is stored with new queries and an invalid one is refused with a
  reason naming the rule, without writing.
- A test asserts a replayed harvest sees the regenerated query.
- A test asserts a stale edit is refused after a reorder.

## Notes

- Queries are model instructions and are deliberately not shown at the checkpoint; the reader edits
  the question, not the vocabulary.
- `PATCH /plan` already validates and rewrites the plan turn in the same request. This task extends
  the payload it accepts, not the guarantee it gives.
