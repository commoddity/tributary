# T69 — Scope and constraints

**Status**: Pending
**Feature**: F11
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T68
**Next**: T70
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: reader aims a line. Today one `DocumentIDs` list applies to every
sub-question, derived from the plan's named works, and the composer's deleted Filters
control never reached research at all. This task makes aiming a reader's action: a
work can be pinned to one line of inquiry, and structured constraints are chips that
map to filters the search request already accepts.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-11 | created | — | Pending | Per-sub-question scope, structured constraint chips | |

## Requirements

- [ ] A focus work can be pinned to one sub-question, and only that sub-question's searches are
      confined to it. The rest keep the plan-wide scope they have today.
- [ ] A pinned work survives a reload: it is stored on the plan, not in page state.
- [ ] Structured constraints replace the deleted composer filters: "only this author", "exclude this
      work", "after 1970" are chips that map to filters `search.SearchRequest` already accepts. A
      date chip narrows inside the job's scope from T65 and never widens it.
- [ ] A constraint is visible in the report's provenance when it shaped the search, so a reader can
      see the corpus was narrowed deliberately.
- [ ] The narrow rules follow F11's Decision 7: the job scope is a ceiling nothing here may
      widen; a per-line pin is a reader instruction and may narrow to one work; a planner-named
      narrow still needs two held works, so `planIsScoped` is unchanged.
- [ ] Validation refuses a pinned work that is not in the plan's concepts, with a reason.

## Verification

- `make verify` green, plus the live integration test.
- A test asserts one sub-question's search carries its pinned `DocumentIDs` while another's does not.
- A test asserts a constrained search is what the harvester asks for, and an unconstrained one is
  unchanged.

## Notes

- The plan-wide scope floor exists because scoping to one work answers a narrower question than the
  one asked (see `harness.mdc`). A per-sub-question pin is the reader saying they want that
  narrower question for this line, which is a different decision.
- The constraints are chips rather than free text because the free-text path is the one with a
  measured "reported success and changed nothing" failure.
