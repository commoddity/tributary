# T72 — Skeleton alternatives and editing

**Status**: Pending
**Feature**: F12
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T71
**Next**: T73
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: reader shapes the argument. The planner offers two or three skeletons — the
concepts and relations the report will argue through — and the reader picks one,
then adds, edits, reorders and deletes its concepts and relations within the caps the
validator already enforces.

Choosing between drafted structures is authorship with no risk of an invalid plan,
and it costs two utility calls at the point where they are cheapest.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-11 | created | — | Pending | Skeleton choice and editing | |
| 2026-12-12 | reality-checked | Pending | Pending | Under the merged F11 the method's requirement must still hold after a skeleton is chosen, e.g. a timeline needs its periods | |

## Requirements

- [ ] Two or three skeletons are drafted for a plan (one extra utility call per alternative) and the
      reader picks one at the checkpoint. The unchosen alternatives are discarded.
- [ ] A chosen skeleton still satisfies the method's declared requirement — a `build-a-timeline`
      skeleton declares at least two periods, a `compare-sources` one names its works — and a
      skeleton that does not is not offered as a choice rather than being refused after the pick.
- [ ] A concept can be added (term, kind, gloss), edited and deleted while the job is
      `awaiting_review`. Its `AddedByReader` flag is set for concepts the reader added, matching the
      existing work convention.
- [ ] A relation can be added from the closed enum of seven predicates with its `why`, and edited or
      deleted. An unknown predicate is refused with a reason.
- [ ] Concepts and relations reorder, and the order is what the diagram and the list render.
- [ ] The caps do not change: 8 ideas, 12 sources, 6 relations. An edit that breaks one is refused
      with the rule named and nothing written.
- [ ] A duplicate term and sense is refused, as `Validate` already does for a drafted plan.
- [ ] The free-text instruction path still works and the structured edits take precedence when both
      are staged.

## Verification

- `make verify` green, plus the live browser spec.
- A test asserts a valid concept and relation edit is stored and an invalid one is refused without
  writing.
- A test asserts the chosen skeleton is the stored plan and the alternatives are not retained.
- A test asserts the revision guard refuses a stale structured edit.

## Notes

- The plan's caps and the enum are the guardrails; more freedom has to buy a different decision, not
  a bigger form.
- The graph is generated from the skeleton and does not become a free-form canvas.
