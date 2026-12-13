# T72 — Skeleton alternatives and editing

**Status**: Planned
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
| 2026-12-13 | planned | Pending | Planned | Requirements gain `min_periods`; alternatives are a skeleton validated as the plan it would become; the panel's sub-question control T68 claimed is added | |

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

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-13
**Codebase snapshot:** `26c3b9a` (F11 closed, `main` at the same tree through PR #43)
**Feature:** F12
**Behavior change:** yes
**Irreversible:** no

### Size note

The title joins two capabilities and the acceptance criteria run past five bullets, so by
`/task-1-plan`'s rule this is a split. It is not split: the skeleton editor and the
alternative chooser write through one endpoint and one staging model, and the second is the
first with a different source for the array. The extra work becomes slices S2–S7 instead.

Two gaps the reality check found, both recorded rather than silently widened:

- **T68 claimed a control it did not ship.** Its requirement says a sub-question's text is
  editable "in the checkpoint's panel", and that panel (`ResearchModifyPlan.vue`) takes
  `subQuestions` only to reset its staging: no input writes it. The server half is real and
  tested. S4 adds the control, because this is the panel and the endpoint is already there.
- **No requirement can say "a timeline needs periods".** `skills.Requirements` has `MinWorks`
  and `StatedRange`, and the task wants a skeleton that "declares at least two periods" — so
  the declaration kind has to exist before the chooser can filter on it. S2 adds it.

### Context for executor

The reader reaches the checkpoint with a plan the planner drafted. This task makes the plan's
skeleton — its concepts and relations — something the reader can choose, replace and edit, and
makes each method's requirement cover the skeleton it needs.

Key files:

- `backend/skills/load.go` — `Requirements`, `decodeRequires`, the front-matter whitelist.
- `backend/skills/examples/*.md` — the shipped declarations.
- `backend/research/plan.go` — `ValidateAgainst`, `isSourceKind`, the caps and the enum.
- `backend/research/planner.go` — `DraftPlanScoped`, the pattern a skeleton draft copies.
- `backend/research/service.go` — `MethodRequirements`, `MethodSummaries`, `requirementSummary`.
- `backend/api/research.go` + `backend/server/routes.go` + `backend/openapi.yaml` — any new route
  needs all three, plus `backend/cmd/tributary/routes_test.go` for the permission binding.
- `frontend/src/components/ResearchModifyPlan.vue` — the panel this task extends.
- `frontend/src/views/ChatView.vue` — `applyPlanChange`, `applyDiff`, the panel's wiring.

Invariants that apply:

- An unknown front-matter key is an error today, so a new key must be added to the switch that
  accepts it — otherwise every method file with the new key fails to load.
- `ValidateAgainst` clips and filters in place on slices it shares with its caller. Build a
  candidate with its own `concepts` slice before validating it, or a rejected alternative
  corrupts the stored plan.
- The revision guard is the only write path: a picked skeleton is written through
  `PATCH /v1/research/{id}/plan`, never a second route.
- Caps and the relation enum are already enforced by `ValidateAgainst`; the client adds no rule
  of its own and renders the server's refusal sentence.
- Comments: one line, no test ids, no restatement. See `comments.mdc`.

### Binding decisions

1. **An alternative is a skeleton, not a plan.** The response carries concepts and relations
   only. Sub-questions belong to the method and the reader already approved them; shipping two
   more sets of them would make the reader re-read the whole plan to compare a diagram.
2. **One call drafts two alternatives, not one call each.** The task's parenthetical prices the
   call per alternative; asking once for two skeletons that differ is cheaper than two calls
   that can collide, and the "two or three" in the requirement counts the current skeleton plus
   these two.
3. **An alternative is validated as the plan it would become.** The candidate is the stored
   plan with its skeleton swapped, so an alternative is filtered by exactly the rules the pick
   would have to pass — no second, weaker validator.
4. **A skeleton edit and prose can both be staged.** The structured edit is written first, then
   the instruction runs against the updated plan, which is what "takes precedence" has to mean
   if the instruction is not to be silently dropped.
5. **`min_periods` counts concepts of kind `period`.** The plan already has that kind; the
   `Concept.Period` string field is unused and stays unused, because Decision 3 of the F12
   intent puts order in the list sequence rather than in a parsed date.

### Steps

1. **S1 — record this plan.** Fill this section, set Status `Planned`, add the Status History
   row, update the INDEX row's status. → verify: `grep -n "Planned" planning/phases/INDEX.md`
   shows T72, and `make lint-comments` is clean.

2. **S2 — the timeline declares its periods.** Write
   `TestATimelineNeedsTwoPeriodsBeforeItCanBeEdited` in `backend/research/requirement_test.go`
   (a timeline plan with one period concept is refused, naming the declared message; two
   accepted) → verify: it fails because no such check exists. Then add
   `MinPeriods` to `skills.Requirements`, `case "min_periods"` to `decodeRequires`, `Empty()`
   and `requirementSummary` covering it, `isPeriodKind` beside `isSourceKind`, and the count in
   `ValidateAgainst`. Add `min_periods: 2` to `build-a-timeline.md` and a row to
   `docs/src/content/docs/reference/method-documents.md`. → verify: the test passes,
   `TestShippedMethodsDeclareWhatTheyNeed` asserts the new declaration, and every other
   timeline fixture still validates because it declares two periods.

3. **S3 — the reader can ask for other skeletons.** Write
   `TestAlternativesAreValidatedAsThePlanTheyWouldBecome` (a candidate that breaks
   `min_periods` is dropped, one that passes is returned) and
   `TestAnAlternativeIdenticalToTheStoredSkeletonIsNotOffered` → verify: both fail to compile.
   Then add `research_skeleton_alternatives.prompt`, `DraftAlternatives` in a new
   `backend/research/skeleton.go`, `Service.DraftAlternatives`, the
   `POST /v1/research/{id}/alternatives` route, its `ResearchRunner` method, the fake's method
   in `backend/api/research_test.go`, the route in `routes_test.go`, and the path + schema in
   `openapi.yaml`. → verify: `make verify` green, `TestRoutesMatchSpec` and the permission test
   pass.

4. **S4 — the reader can rewrite a sub-question at the checkpoint.** Write the component test
   in `ResearchModifyPlan.test.ts` (typing in a line's field and applying emits that line's new
   text, and the other lines are untouched) → verify: it fails because no field exists. Then add
   the staging array and the textarea per line to the panel, carry it through
   `PlanModification`, and have `applyDiff` apply it by id. → verify: the test passes,
   `yarn typecheck` and `yarn eslint` clean.

5. **S5 — the reader can shape the skeleton.** Write the component test (add a concept, edit its
   sense, delete a relation, move a concept up, and the emitted skeleton carries the change in
   order) → verify: it fails. Then add the skeleton section: one row per concept with term, kind
   and sense, one row per relation with from, predicate and to, add/remove buttons and up/down
   moves. Emit the staged skeleton; `applyDiff` replaces concepts and relations and drops the
   relations whose endpoints went. Render the caps as sentences taken from the server's refusal
   when a submit comes back 400 `invalid_plan`. → verify: the test passes, and a staged skeleton
   that breaks a cap shows the server's sentence rather than a client-side rule.

6. **S6 — the reader can pick an alternative.** Write the component test (pressing the chooser
   emits `draftSkeletons`; the alternatives arrive; pressing one replaces the staged skeleton
   and marks the panel dirty) → verify: it fails. Then add the chooser, the props for
   `skeletonAlternatives` and `skeletonDrafting`, `draftSkeletons` in `frontend/src/lib/research.ts`,
   and the parent handler in `ChatView.vue`. Apply the structured edit before the instruction
   when both are staged. → verify: the test passes.

7. **S7 — close out.** Fill Results, the cuts, the definition of done and the manual test; set
   `Done`; update INDEX. → verify: `make verify-all` green.

### Tests to add

- `backend/research/requirement_test.go` — a timeline needs two periods; the refusal is the
  declared message.
- `backend/skills/requirements_test.go` — the shipped timeline declares `min_periods`, and an
  unknown requirement key still fails to load.
- `backend/research/skeleton_test.go` — an alternative is filtered by the plan's own rules; an
  identical skeleton is not offered.
- `backend/api/research_test.go` — the new route answers 400 on a bad body and 409 on a job that
  is not awaiting review.
- `frontend/src/components/ResearchModifyPlan.test.ts` — a sub-question rewrite; a concept edit;
  a relation delete; a reorder; picking an alternative.

### Commit subjects

1. `F12 T72 S1 Record the skeleton alternatives and editing plan.`
2. `F12 T72 S2 Let a timeline declare the periods its skeleton needs.`
3. `F12 T72 S3 Draft alternative skeletons for a plan awaiting review.`
4. `F12 T72 S4 Let the reader rewrite a sub-question in the panel.`
5. `F12 T72 S5 Let the reader shape the plan's skeleton.`
6. `F12 T72 S6 Let the reader pick another skeleton.`
7. `F12 T72 S7 Record close-out for skeleton editing.`

### Verify commands

- `make verify` after each slice.
- `make verify-all` before close-out.
- `yarn --cwd frontend vitest run src/components/ResearchModifyPlan.test.ts` for the panel slices.

### Risks / pitfalls

- **A shared slice.** `ValidateAgainst` filters `plan.Concepts[:0]`, which writes through the
  caller's array. A candidate built by field assignment alone would corrupt the stored plan on
  a rejection. Copy the slice first; assert the stored plan is unchanged after a rejected
  alternative.
- **The front-matter whitelist.** Adding `min_periods` only to the struct and the decoder's
  `switch` is not enough if `frontMatter` rejects unknown keys elsewhere — check how `requires`
  is reached and that an operator file with the new key loads.
- **`build-a-timeline` fixtures.** Every existing timeline plan in the tests declares periods
  loosely. If one declares fewer than two period concepts it now fails, and the fixture is what
  is wrong, not the check.
- **Two writes, one button.** When a skeleton edit and an instruction are both staged, both
  calls must run and the second must not be skipped on the first's error.
- **The panel is 600 lines already.** Extract the skeleton section into its own component rather
  than growing the file past the point where the existing tests can find their controls.

### Pause points

- none. No auth, no migration, no deletion, no paid call in a test.

### Out of scope

- A control set proving coverage can fail (F17).
- Method-shaped section sets and the writer contract (T73).
- Running one question under several methods in the eval harness (T74's fixture).
- A period-ordering check that parses dates: the order is the plan's declared sequence.

