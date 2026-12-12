# T70 — The method shapes the configuration

**Status**: Pending
**Feature**: F11
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T69
**Next**: T71
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the reader picks a method, and the panel rearranges around what that method
requires. This is the task that makes "a method is a flow" true at the only moment the
reader can still act on it.

Three methods, one set of controls, three obligations:

- **literature-review** — everything optional; the defaults run.
- **compare-sources** — two or more works are required, the works picker is promoted to
  the top of the panel, and the picked works are a **filter**: the search is confined to
  them, not widened by them.
- **build-a-timeline** — the date range is required, **All time** is its default and a
  valid answer, and it bounds publication dates rather than the periods the report argues
  about.

One shared `MethodPicker` component serves three contexts (before the question, at the
checkpoint, on a follow-up) and renders as a select in all three. The panel's body
animates between methods; the composer does not move.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-12 | created | — | Pending | Split out of the F11/F15/F17 merge; method-driven control obligations | |

## Requirements

- [ ] One `MethodPicker` component (`frontend/src/components/MethodPicker.vue`), used by
      the pre-question panel, the checkpoint panel and the follow-up panel. It replaces the
      three separate `<select>` blocks (`ResearchModifyPlan.vue:299`, `FollowUpPanel.vue:254`)
      and the duplicated `methodLabel` calls. It renders as a select in every context.
- [ ] A method declares which controls it requires, which it promotes, and whether its works
      are a filter or an addition. The declaration lives in the method document's front
      matter beside the requirements T66 added, so an operator changes the panel's shape by
      editing a file rather than by editing Go.
- [ ] `compare-sources` requires at least two works and sends them as `focus_only`: the
      chosen works confine the search. The panel will not submit with fewer than two, and
      `POST /v1/research` accepts them for a first question — see the Reality notes, where
      today's handler drops them.
- [ ] `build-a-timeline` requires a stated range; **All time** is preselected and stores
      both bounds null. A range the reader did not touch is distinguishable from one they
      explicitly set to All time, so the requirement is checkable rather than decorative.
- [ ] `literature-review` requires nothing and adds works rather than filtering to them. The
      same works control therefore reads **Compare these** under one method and **Read these
      too** under the other, from the method's own declaration.
- [ ] Switching method re-renders the panel's body: `grid-rows-[0fr]`/`[1fr]` and opacity,
      200ms, honouring `prefers-reduced-motion`. The technique is the one already in
      `ResearchModifyPlan.vue:286`, not a new one.
- [ ] The composer does not move when the method changes. A test samples its position
      across a switch and fails if the value changes.
- [ ] The chosen method reaches the create request, and the panel's requirement text comes
      from the API (T66's field), not from a string in the component.

## Verification

- `make verify-all` green: this is a frontend task, so `verify` alone misses the browser
  suite that proves the animation does not move the composer.
- A vitest case per method asserts which controls are required, which are promoted, and the
  wording of the works control.
- A vitest case asserts `compare-sources` refuses to submit with one work, and that
  `build-a-timeline` submits with All time untouched.
- The position test: mount the panel with two methods, switch, sample the composer's
  `getBoundingClientRect().top` before and after, assert equal.

## Notes

- The lattice this task implements: the job scope is a ceiling nothing may widen; a reader
  instruction narrows inside it, and may narrow to one work; an added work is searched in
  addition; a planner-named narrow needs two or more works. `compare-sources` picking two
  works is the reader-instructed case, which is why it may narrow and why treating it as
  "added" would reproduce the F10 defect.
- The existing hard-coded warning (`ResearchModifyPlan.vue:154`) is deleted here. T66 put
  the requirement on the endpoint; this task renders it. Any leftover comparison against the
  literal `'compare-sources'` in the client is a bug.
- `build-a-timeline` bounding *publication dates* is not the same fact as the periods the
  report argues through. The panel copy has to say so, or a reader will expect the range to
  filter the periods out of the sources.

## Reality notes

- `POST /v1/research` decodes `focus_works` and `focus_only` (`backend/api/research.go:297`)
  and passes them only to `StartFollowUp`. `Start` calls
  `s.start(ctx, owner, conv, attach, question, method, uuid.Nil, nil, false)`
  (`service.go:290`), so on a **first** question both fields are silently dropped. That has
  to be fixed here or before, because this task is the first thing that sends them.
- The checkpoint's method change already re-drafts the plan server-side
  (`EditPlan` → `methodSwitchInstruction`). Widening the plan to satisfy a new method's
  requirement is that same path; the refusal names what is missing and the reader adds it.
- `SearchRequest` already carries `Kinds`, `PublishedAfter`, `PublishedBefore` and
  `DocumentIDs` (`backend/search/filters.go:60`), so none of these controls needs a new
  search field. The work is the declaration, the panel and the plumbing.
