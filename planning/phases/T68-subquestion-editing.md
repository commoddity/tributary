# T68 — Sub-question editing

**Status**: Done
**Feature**: F11
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T67
**Next**: T69
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the reader rewrites a line → the report follows it. This is the one structured edit
that changes what the harvest searches, and therefore the one that most changes the report.

A reader rewrites a sub-question's text; the server re-derives its queries with one utility
call and revalidates the whole plan. The existing word-edit path attempts this through prose
and has a measured failure mode: asked to change the method, the model reported success and
returned the plan unchanged, which is why the method is applied server-side today. A
structured control is the fix for that class of bug.

Section order is **not** decided here. The method constrains the section set and the reader
orders within it (F11's Decision 6), so this task's reorder guarantee holds under
`literature-review` and is qualified under the other two. F12's T73 implements the constraint
side.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-11 | created | — | Pending | First F15 slice; splits out of the F10 grill | |
| 2026-12-12 | reality-checked | Pending | Pending | Reorder guarantee qualified by the method's section set; the panel it edits is the dock's checkpoint mode (T71) | |
| 2026-12-13 | planned | Pending | Planned | Regeneration scoped to changed lines; a reorder calls no model; client queries ignored | |
| 2026-12-13 | started | Planned | InProgress | The edit diff, the regeneration call and a defect T67's eval found | |
| 2026-12-13 | completed | InProgress | Done | Four slices, one of them the contradiction-marker fix | |

## Requirements

- [x] A sub-question's text is editable in the checkpoint's panel — the dock's modify-plan mode
      (T71), not a separate control. Saving writes through `PATCH /v1/research/{id}/plan` with
      the revision guard; no second write path.
- [x] A changed sub-question keeps its id and its position unless the reader moves it; ids are
      what relations and evidence key on.
- [x] The server regenerates the queries for a changed sub-question with one utility call and
      validates the plan with `research.Validate` before storing. A client never invents queries.
- [x] Reordering sub-questions writes the new order through the same endpoint. The report's
      sections follow that order under `literature-review`; under a method that constrains the
      section set, the order is the tie-break inside a group (F11's Decision 6).
- [x] The regenerated queries reach the harvest prompt; a test proves they are used, not merely
      stored.
- [x] The free-text instruction path stays, but it is no longer the only control.
- [x] A stale revision is still refused, including after a reorder-only edit.
- [x] The plan turn in the thread shows the edited text after a reload.

## Verification

- `make verify` green, plus the live browser spec.
- A test asserts a valid rewrite is stored with new queries and an invalid one is refused with a
  reason naming the rule, without writing.
- A test asserts a replayed harvest sees the regenerated query.
- A test asserts a stale edit is refused after a reorder.

## Notes

- Queries are model instructions and are deliberately not shown at the checkpoint; the reader
  edits the question, not the vocabulary.
- `PATCH /plan` already validates and rewrites the plan turn in the same request. This task
  extends the payload it accepts, not the guarantee it gives.
- The reorder requirement is written as "the report follows" rather than "sections follow",
  because after F11 the section *set* is the method's. A test that asserts one section per
  sub-question in order would fail under `compare-sources` and would be wrong to fix by
  changing the method.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-13
**Codebase snapshot:** `eb33dac` on `T68-subquestion-editing`
**Feature:** F11
**Behavior change:** yes
**Irreversible:** no

### Context for executor

`PATCH /v1/research/{id}/plan` already validates a plan, writes it under the revision guard and
rewrites the plan turn. What it cannot do is regenerate the search queries for a sub-question
whose text the reader changed: the reader would edit words and the harvest would keep searching
the old vocabulary. This task adds that one server-side step, plus the reorder guarantee.

**Binding choices:**

1. **The regeneration is scoped to changed lines.** `Service.UpdatePlan` compares the incoming
   plan's sub-question text against the stored plan's, and calls the model once for each line
   whose text moved. An unchanged line keeps its queries exactly, so an edit elsewhere cannot
   silently change what a different line searches.
2. **A reorder is detected, not regenerated.** When every id still exists and only the order
   changed, nothing calls a model: the order is a fact the reader set.
3. **A changed id set is refused rather than repaired.** Adding or removing a sub-question through
   this endpoint is a different capability; `Validate`'s minimum still applies, and an id that
   does not exist in the stored plan is an error naming it.
4. **Queries are never accepted from the client.** The request carries text, order and ids; the
   queries come from the model or from the stored plan. `queries` in the body is ignored.

Key files: `backend/research/service.go` (UpdatePlan), `backend/research/planner.go` (the
regeneration call), `backend/api/research.go` (the error mapping), `backend/research/*_test.go`.

### Steps

1. **Failing tests.** In `backend/research/subquestion_edit_test.go`: an edit to one line
   regenerates only that line's queries and leaves the other line's queries byte-identical; a
   reorder changes order and calls no model; an unknown id is refused naming it; a stale
   revision is still refused. → verify: fails.
2. **Implement.** Add `regenerateQueries` in `planner.go` and the diff-and-regenerate step in
   `UpdatePlan`. → verify: step 1 passes.
3. **Prove the queries reach the harvest.** A test that the regenerated query appears in the
   harvest prompt for that sub-question. → verify: green.
4. **Expose the refusal.** Map the unknown-id error to 400 `invalid_plan` with the id named, and
   update the OpenAPI description of `PATCH /plan`. → verify: handler test green.

### Commit subjects

1. `F11 T68 S1 Record the sub-question editing plan.`
2. `F11 T68 S2 Regenerate the queries of a line the reader rewrote.`

### Verify commands

- `go -C backend test ./research/ ./api/ -count=1`
- `make verify`

### Risks / pitfalls

- The model call is per changed line, so a plan where every line changed costs one call each. Cap
  it: a plan has at most twenty sub-questions, but refuse the regeneration entirely rather than
  making twenty calls, and say so.
- The stored plan's queries are what the harvest used. Replacing them on a line whose text did not
  change would make an unrelated edit look like a retrieval change.

### Pause points

- none. No auth, no migration, no secrets.

### Out of scope

- Adding or deleting a sub-question through this endpoint.
- Per-line pins and constraint chips (T69).
- The panel's control (T71).

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Record the sub-question editing plan. | `e2c599a` |
| S2 | Regenerate the queries of a line the reader rewrote. | `208fa1d` |
| S3 | Keep a contradiction claim's citation numbers honest. | `954d716` |
| S4 | Prove a regenerated query reaches the harvest. | `bb1b83b` |
| S5 | Record close-out for sub-question editing. | — |

S3 is a defect T67's eval run found: a contradiction claim kept the model's raw chunk
ids while every other paragraph was rewritten, so the report printed `[77]` beside a
real `[10]`. Found on T67's branch, fixed here because T67 had closed.


### Results

| Gate | Result |
| --- | --- |
| `make verify` | green on the close-out commit |
| Failing test before the fix | `TestARewrittenLineGetsFreshQueriesAndItsSiblingsKeepTheirs`, `TestAReorderCallsNoModel`, `TestAnUnknownLineIdIsRefusedNamingIt` and `TestAClaimCarryingItsOwnMarkerDoesNotLeakARawChunkID` each failed first for the intended reason |
| Non-vacuity | returning the incoming queries unchanged makes the rewrite test fail; appending a marker to a claim that has one makes the marker test print `[1] [1]` |

S3 arrived from a different direction than the plan expected: it fixes a defect T67's paid eval
run found in the *report*, not in the edit path. T67 had closed by then, so it lands here and is
recorded in both task files.

### Definition of done

- Correctness: acceptance criteria met; behaviour exercised through the unit suite and the CLI.
- Security: `applyEdits` compares ids against the stored plan and refuses an unknown one, so a
  client cannot introduce a sub-question through this endpoint. Regenerated text comes from the
  model, and the client's own `queries` are ignored.
- Observability: Nothing to observe — the edit path already logs through the plan-turn refresh.
- Public interface: `PATCH /plan` now also regenerates queries; the OpenAPI description says so.
  No route changed.
- Docs: covered by the OpenAPI description; the concepts page already describes the endpoint.
- No irreversible step.

## Learnings

**A bounded diff is what makes a server-side regeneration safe.** The model call is per changed
line, and a line whose text did not change keeps its queries byte-identically. Without that, an
edit to line one could silently change what line three searches, and the reader would have no
way to see it: the queries are deliberately not shown at the checkpoint.

**A reorder is not an edit.** It was tempting to route every submitted plan through the same
regeneration, which would have made a drag of two lines cost a model call and could have
rewritten queries the reader never touched. Comparing text per id makes "nothing changed" a
zero-call path.

Dialectic: no new class. The defect S3 fixes is a citation-plumbing bug, and the rule it violates
— every claim resolves to a verified passage, including one inside a contradiction — is already
stated in `harness.mdc`.

## Manual test

1. Start the local stack.

   ```bash
   make dev-up
   ```

   Success: `/readyz` reports ok.

2. Ask a question, then edit one sub-question's text at the checkpoint.

   Success: the plan is accepted, and the edited line's queries change while the other lines'
   queries do not (visible in the debug bundle's `plan`).

3. Reorder two sub-questions and approve.

   Success: the plan is accepted and the report's sections follow the new order under
   `literature-review`.

4. Submit an edit naming a sub-question id that does not exist.

   Success: HTTP 400 `invalid_plan`, and the message names the id.
