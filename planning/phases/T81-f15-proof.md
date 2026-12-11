# T81 — F15 proof

**Status**: Pending
**Feature**: F15
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T80
**Next**: T82
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: one question, a reader-shaped plan, a report that answers that skeleton. This
task proves the whole of F15 end to end on the local stack with the sample corpus
and scripted models: a reader rewrites a sub-question, pins a work to another,
chooses one of two drafted skeletons and edits a relation, and the report that
follows answers the edited skeleton with its citations verified and its sections in
the reader's order.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-11 | created | — | Pending | The reader-shaped plan, proved end to end | |

## Requirements

- [ ] Success 1: a rewritten sub-question is searched with its regenerated queries and its section
      follows the reader's order.
- [ ] Success 2: a pinned work confines that sub-question's search and no other.
- [ ] Success 3: a chosen skeleton with an edited relation is what the writer answers, and the
      reviewer's coverage check passes it.
- [ ] Success 4: an edit that breaks a cap or the enum is refused without writing, and the stored
      plan is unchanged.
- [ ] Success 5: the plan turn and the job's stored plan agree after a reload.
- [ ] Quality bar: every structured edit has a refusal test and an acceptance test; the regenerated
      queries and the skeleton are proved to reach their prompts.
- [ ] Gaps found while walking the path are fixed here rather than deferred.

## Verification

- `make verify-all` green.
- The path is walked by automated tests with fake or scripted models and real retrieval.

## Notes

- The proof needs a corpus that holds two named works, so its fixture includes them rather than
  depending on what a developer has stored.
