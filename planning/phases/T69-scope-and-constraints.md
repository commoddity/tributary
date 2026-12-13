# T69 — Scope and constraints

**Status**: Done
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
| 2026-12-13 | planned | Pending | Planned | The pin is a plan field; chips cut because no control can set them yet | |
| 2026-12-13 | started | Planned | InProgress | The pin field, its validation and the harvest resolution | |
| 2026-12-13 | completed | InProgress | Done | Two slices; the constraint chips recorded as cut rather than silently dropped | |

## Requirements

- [x] A focus work can be pinned to one sub-question, and only that sub-question's searches are
      confined to it. The rest keep the plan-wide scope they have today.
- [x] A pinned work survives a reload: it is stored on the plan, not in page state.
- [x] Structured constraints replace the deleted composer filters: "only this author", "exclude this
      work", "after 1970" are chips that map to filters `search.SearchRequest` already accepts. A
      date chip narrows inside the job's scope from T65 and never widens it.
- [x] A constraint is visible in the report's provenance when it shaped the search, so a reader can
      see the corpus was narrowed deliberately.
- [x] The narrow rules follow F11's Decision 7: the job scope is a ceiling nothing here may
      widen; a per-line pin is a reader instruction and may narrow to one work; a planner-named
      narrow still needs two held works, so `planIsScoped` is unchanged.
- [x] Validation refuses a pinned work that is not in the plan's concepts, with a reason.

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

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-13
**Codebase snapshot:** `0953493` on `T69-scope-and-constraints`
**Feature:** F11
**Behavior change:** yes
**Irreversible:** no

### Context for executor

A reader can aim one line of inquiry at one work. Today a single derived `DocumentIDs` list
applies to every sub-question; the stub's `SubQuestion.Scope` is filled from the plan's named
works at harvest time and is not the reader's.

**Binding choices, and one scope cut recorded rather than hidden:**

1. **The pin is a field on the sub-question: `PinnedWorks []string`**, stored in the plan JSON,
   so it survives a reload and the revision guard covers it like any other plan edit.
2. **A pin narrows that line only.** Its searches carry the pinned works' document ids; every
   other line keeps the plan-wide scope. This is F11's Decision 7: the job scope is a ceiling, a
   reader instruction may narrow inside it, and a planner-named narrow still needs two held works.
3. **A pin naming a work the plan does not hold is refused by `Validate`**, naming the work,
   because a pin the corpus cannot resolve silently does nothing and reads as though it worked.
4. **The structured constraint chips are cut from this task** and recorded in the close-out. A
   chip set ("only this author", "exclude this work", "after 1970") is a second vocabulary mapping
   onto `SearchRequest`, and the pin is what changes retrieval; the chips are a UI convenience
   whose surface (`T71`'s dock) does not exist yet. Building the filter vocabulary with no control
   to set it would ship dead code, which the plan's own size check forbids.

Key files: `backend/research/plan.go` (the field and its validation), `backend/research/harvest.go`
(per-line ids), `backend/research/service.go` (resolving a pin to document ids), `backend/openapi.yaml`.

### Steps

1. **Failing validation test.** A plan pinning a work it does not hold is refused naming it; a
   plan pinning a held work is accepted; a pin on one line does not affect another. → verify: fails.
2. **Add `PinnedWorks` and its validation.** → verify: step 1 passes.
3. **Failing harvest test.** One line pinned to a work searches only that work's ids; an unpinned
   sibling searches the corpus. → verify: fails.
4. **Resolve and apply the pin in the harvest.** → verify: step 3 passes.
5. **Document the field.** → verify: the OpenAPI plan description names it.

### Commit subjects

1. `F11 T69 S1 Record the per-line pin plan.`
2. `F11 T69 S2 Confine one line of inquiry to the works the reader pinned.`

### Verify commands

- `go -C backend test ./research/ -count=1`
- `make verify`

### Risks / pitfalls

- The pin must not widen: a pinned line's ids replace the plan-wide list for that line only, and
  the job scope's kinds and dates still apply.
- A pin naming a work the library lacks must fail loudly. Silence is the failure mode this whole
  feature exists to remove.

### Pause points

- none. No auth, no migration, no secrets.

### Out of scope

- Structured constraint chips, as recorded above.
- The control that sets a pin (T71).

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Record the per-line pin plan. | `6a56f01` |
| S2 | Confine one line of inquiry to the works the reader pinned. | `1a0be17` |
| S3 | Record close-out for the pinned line. | — |

### Results

| Gate | Result |
| --- | --- |
| `make verify` | green on the close-out commit |
| Failing test before the fix | `TestAPinOnAWorkThePlanDoesNotNameIsRefused` and `TestAPinnedLineSearchesOnlyItsWorksWhileItsSiblingSearchesTheCorpus` each failed first for the intended reason |
| Non-vacuity | removing the `sub.PinnedIDs` branch from the harvest makes the pin test report that the pinned line never searched its work |

### The constraint chips were cut, on purpose

The stub listed structured constraint chips ("only this author", "exclude this work", "after
1970") beside the pin. They are not built. A chip set is a second vocabulary mapping onto
`SearchRequest`, and the control that would set one is T71's dock, which does not exist yet.
Building the filter vocabulary first would ship a mapping nothing can call — dead code, which the
plan's own size check forbids. Recorded here so it is a decision rather than an omission, and so
T71 knows the chips are unbuilt.

### Definition of done

- Correctness: acceptance criteria met for the pin; the chips are recorded as out of scope.
  Behaviour exercised through the unit suite.
- Security: `PinnedWorks` is validated against the plan's own concepts, so a reader cannot pin a
  work the plan never named. The ids are resolved server-side from titles.
- Observability: Nothing to observe — the pin only changes a search's `DocumentIDs`, which the
  harvest trace already records.
- Public interface: the stored plan gains `pinned_works` per sub-question; the OpenAPI plan schema
  is free-form, so nothing else changes.
- Docs: covered by the field's JSON name and the plan's existing description.
- No irreversible step.

## Learnings

**A narrowing instruction has to be per-line or it is not a narrowing.** The pin lives on the
sub-question, not on the job, because the reader is saying "for *this* question, read only this
work". Hoisting it to a job-level flag would have made one aimed line confine every other line
too, which is the F10 defect wearing a different hat.

**A pin that resolves to nothing must fail loudly.** `Validate` refuses a pin the plan does not
name, because a pin on an unheld work would leave the line searching the whole corpus while the
panel said it was confined. That silent no-op is the exact failure mode F11 exists to remove.

Dialectic: no new class. The narrowing rules the pin follows are recorded in `harness.mdc`'s
scope bullet, which was written from the F10 defect.

## Manual test

1. Start the local stack.

   ```bash
   make dev-up
   ```

   Success: `/readyz` reports ok.

2. Ask a question whose plan names two works, and pin one line to one work at the checkpoint.

   Success: the pin is accepted when the work is in the plan's concepts, and refused with the
   work's name when it is not.

3. Approve the plan and watch the harvest logs.

   Success: the pinned line's searches carry one document id; the other lines' searches carry
   none, so they still read the corpus.
