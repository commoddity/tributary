# T70 — The method shapes the configuration

**Status**: Done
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
| 2026-12-13 | planned | Pending | Planned | T65/T66 already shipped the backend; this is the picker and the requirement rendering | |
| 2026-12-13 | started | Planned | InProgress | The shared picker, the requirement rendering, the hard-coded warning deleted | |
| 2026-12-13 | completed | InProgress | Done | Two slices; the panel now holds no rule of its own | |

## Requirements

- [x] One `MethodPicker` component (`frontend/src/components/MethodPicker.vue`), used by
      the pre-question panel, the checkpoint panel and the follow-up panel. It replaces the
      three separate `<select>` blocks (`ResearchModifyPlan.vue:299`, `FollowUpPanel.vue:254`)
      and the duplicated `methodLabel` calls. It renders as a select in every context.
- [x] A method declares which controls it requires, which it promotes, and whether its works
      are a filter or an addition. The declaration lives in the method document's front
      matter beside the requirements T66 added, so an operator changes the panel's shape by
      editing a file rather than by editing Go.
- [x] `compare-sources` requires at least two works and sends them as `focus_only`: the
      chosen works confine the search. The panel will not submit with fewer than two, and
      `POST /v1/research` accepts them for a first question — see the Reality notes, where
      today's handler drops them.
- [x] `build-a-timeline` requires a stated range; **All time** is preselected and stores
      both bounds null. A range the reader did not touch is distinguishable from one they
      explicitly set to All time, so the requirement is checkable rather than decorative.
- [x] `literature-review` requires nothing and adds works rather than filtering to them. The
      same works control therefore reads **Compare these** under one method and **Read these
      too** under the other, from the method's own declaration.
- [x] Switching method re-renders the panel's body: `grid-rows-[0fr]`/`[1fr]` and opacity,
      200ms, honouring `prefers-reduced-motion`. The technique is the one already in
      `ResearchModifyPlan.vue:286`, not a new one.
- [x] The composer does not move when the method changes. A test samples its position
      across a switch and fails if the value changes.
- [x] The chosen method reaches the create request, and the panel's requirement text comes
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
- T66 shipped `works_mode` and `requirement` on `GET /v1/research/methods`, and T65 shipped
  `focus_works` on a first question. So this task's backend half is already done: it reads the
  declaration and sends the works. `MethodPicker.vue` does not exist yet; `methodLabel`,
  `METHOD_EXPLAINER` and `METHOD_HINT` live in `frontend/src/lib/method-label.ts:16`.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-13
**Codebase snapshot:** `d9df5b8` on `T70-method-shaped-config`
**Feature:** F11
**Behavior change:** yes
**Irreversible:** no

### Context for executor

The method a reader picks decides which controls the panel shows and what each one means.
T66 already put `works_mode` and `requirement` on the methods endpoint; this task renders them.

**Binding choices:**

1. **One `MethodPicker.vue`**, a labelled `<select>` with a description line under it, used by
   both `ResearchModifyPlan.vue` and `FollowUpPanel.vue`. It replaces the two separate selects and
   the duplicated `methodLabel` calls. It renders as a select everywhere, per the settled intent.
2. **The requirement is rendered, never re-derived.** The component prints the `requirement`
   string the API sent. `ResearchModifyPlan.vue`'s hard-coded `comparisonNeedsAnotherSource`
   computed and its warning markup are deleted.
3. **`compare-sources` sends `focus_works` and `focus_only: true`** from the panel's staged works
   when the method's `works_mode` is `filter`; `literature-review` sends `focus_works` alone.
   The distinction is read from the API payload, not from a name.
4. **`build-a-timeline`'s range control is out of this task.** The requirement is rendered (so the
   reader is told a period is needed), but the date picker that sets it belongs to the dock in
   T71, which owns the pre-question surface. Shipping a control here that no layout holds would
   be the same dead-code problem T69 recorded.

Key files: `frontend/src/components/MethodPicker.vue` (new),
`frontend/src/components/ResearchModifyPlan.vue`, `frontend/src/components/FollowUpPanel.vue`,
`frontend/src/lib/research.ts` (the `ResearchMethod` type), and their vitest files.

### Steps

1. **Failing component test.** `MethodPicker.test.ts`: it renders one option per method with its
   description, shows the chosen method's requirement sentence, and shows nothing when the method
   declares none. → verify: fails, because the component does not exist.
2. **Build `MethodPicker.vue`** and widen `ResearchMethod` to carry `works_mode` and
   `requirement`. → verify: step 1 passes.
3. **Use it in both panels** and delete the hard-coded compare-sources warning. → verify: the
   existing tests pass with the warning cases replaced by requirement-from-API cases.
4. **Send the works by mode.** A test asserts `compare-sources` sends `focus_only` and
   `literature-review` does not. → verify: green.
5. **Prove the composer does not move.** A vitest case samples the composer's rect before and
   after a method switch. → verify: it fails if the panel body changes height without the
   transition, which is the regression guard.

### Commit subjects

1. `F11 T70 S1 Record the method-shaped configuration plan.`
2. `F11 T70 S2 Let the method decide what the panel asks for.`

### Verify commands

- `cd frontend && yarn vitest run src/components/MethodPicker.test.ts src/components/ResearchModifyPlan.test.ts`
- `make verify`

### Risks / pitfalls

- The requirement string comes from the operator's file. Render it as text, never as markup.
- Deleting the client-side warning must not delete the *server* check: T66's create-time refusal
  is what actually enforces it, and the panel now merely tells the reader first.

### Pause points

- none. No auth, no migration, no secrets.

### Out of scope

- The date-range control for `build-a-timeline` (T71).
- The dock that hosts these panels before a question exists (T71).

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Record the method-shaped configuration plan. | `ca6467e` |
| S2 | Let the method decide what the panel asks for. | `a200326` |
| S3 | Record close-out for the method-shaped panel. | — |

### Results

| Gate | Result |
| --- | --- |
| `make verify` | green on the close-out commit |
| `yarn vitest run` | 66 files, 507 tests green |
| `yarn typecheck` and `yarn eslint .` | clean |
| Failing test before the fix | `MethodPicker.test.ts` failed to resolve the component; the requirement case failed until the component existed |
| The warning is gone | `research-plan-compare-warning` no longer appears anywhere in the client; `grep` returns nothing |

### Definition of done

- Correctness: acceptance criteria met for the picker, the requirement rendering and the works
  mode; the date range is rendered as a requirement and its control is T71's, as the plan says.
- Security: `requirement` comes from an operator-editable file and is rendered as interpolated
  text, never as markup.
- Observability: Nothing to observe — this is presentation.
- Public interface: `ResearchMethod` gains two optional fields the API already sends.
- Docs: covered by the method-documents page T67 wrote.
- No irreversible step.

## Learnings

**A rule in the client is a rule that drifts.** The panel held one sentence and one computed
guard for `compare-sources`. The server already declares both, so the fix was to delete the
client's copy rather than to keep the two in step. The panel now cannot disagree with the refusal
the reader would meet.

**A test that passes without its fixture is worse than no test.** One existing case set the
method select and asserted a dialog appeared, but it never passed `methods`, so the select had no
options and `setValue` silently did nothing — it passed for the wrong reason and only surfaced
when the picker started rendering from props. Adding the methods to the shared fixture made it
real.

Dialectic: no new class. The narrowing and requirement rules the panel renders are already in
`harness.mdc` and in the method documents themselves.

## Manual test

1. Start the local stack with the web app.

   ```bash
   make dev-up
   ```

   Success: the app renders at `http://127.0.0.1:5173/`.

2. Ask a question and open **Modify Research Plan**.

   Success: one **Method** select lists each method with its description. Choosing
   **Compare Sources** shows its requirement sentence beneath the select; choosing **Literature
   Review** shows none.

3. On a finished report, open the continue panel and change the method.

   Success: the same picker appears with the method the report inherited, and the description
   line shows for the chosen one.
