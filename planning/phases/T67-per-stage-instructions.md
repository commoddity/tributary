# T67 — Per-stage method instructions

**Status**: Planned
**Feature**: F11
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T66
**Next**: T68
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

A method stops being one body paragraph pasted into three prompts and becomes three
sections: what the planner should do, what the harvest should look for, and how the
writer should arrange the result.

Today `compare-sources`'s body says "name the sources and the claim each one is being
asked about before searching" — planning advice — and also "do not put a later
commentary in the earlier author's mouth", which is a writing instruction. The
harvest receives both, and neither tells it what to search for.

Checked against the code on 2026-12-12: the writer and the harvest each receive the
whole body, but **the planner receives nothing but the method's name**
(`planner.go:69`), so its `plan` section is a new input, not a split of an existing
one. The plan prompt carries method-specific prose today (the compare-sources rule at
line 18, the sub-question shape paragraph at line 38), and that is what the first
`plan` section should absorb rather than duplicate.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-06 | created | — | Pending | from the F11 intent | |
| 2026-12-12 | reality-checked | Pending | Pending | The planner never saw the body; the plan prompt already carries method prose | |
| 2026-12-12 | renumbered | Pending | Pending | Was T65; now T67 under the merged F11 | |
| 2026-12-12 | planned | Pending | Planned | Headings in the body rather than front matter; a body with no heading stays the fallback for all three stages | |

## Requirements

- [ ] Method documents gain `plan`, `harvest` and `write` sections in place of the single body.
- [ ] A method that supplies only a body still loads, and its body is used everywhere, so an
      operator's existing files do not break.
- [ ] `DraftPlan` receives only the planning section; `harvest` only the harvest section;
      `Write` only the writing section.
- [ ] The method-specific prose in `backend/prompts/research_plan.prompt` (the compare-sources
      rule at line 18, the sub-question shape paragraph at line 38) moves into the `plan`
      section, so the same instruction is not in the universal prompt and the document at once.
      The prompt keeps only what is true of every method.
- [ ] Tests prove each section reaches its own stage's prompt and not the others'. Asserting a
      section exists in the file is not enough.
- [ ] The three shipped methods are rewritten with all three sections, and each harvest section
      says what to look for rather than how to write.

## Verification

- `make verify` green.
- A test with a method whose three sections are distinct strings asserts each prompt contains
  its own and neither of the other two. The planner case is the new one: it needs a resolver
  argument `DraftPlan` does not take today.

## Notes

- This is the change most likely to improve report quality per unit of work: the harvest has
  been reading writing advice since F07.
- `harness.mdc` requires an eval run for a prompt change, and two prompts change here: the
  three shipped methods and `research_plan.prompt`. That run is manual with a cost cap
  (`evals.mdc`), so T67 records it as an optional operator step rather than as part of the
  proof. Say which case applies in the close-out instead of claiming a run happened.
- The resolver to widen is `Service.methodLookup` (`service.go:277`), which returns
  `(body, glossary)` into `HarvestDeps.Method` and `WriteDeps.Method`. Three sections mean it
  either returns a small struct or three resolvers; prefer the struct, so a stage cannot ask
  for another stage's text by accident.

## Reality notes

- `DraftPlan` is `(ctx, model, loader, facets, question, method, methods, focusWorks, parent)`
  (`planner.go:54`). Nine positional parameters already; adding a section argument is the point
  at which this should take an options struct.
- The plan prompt is v13 and the writer v8 (`metadata.version` in each file). A prompt edit
  bumps its version, and the eval report records the version, so a comparison against an older
  run is attributable.
- `harvest.go` threads the body through five functions (`harvestOne`, `shortlistPrompt`,
  `readPrompt`, `writeContext`, `readAndStore`). `writeContext` is the single place that writes
  the method block, and it serves both the shortlist and the read stage — which is why the
  harvest section should not carry writing advice.
- `docs/src/content/docs/reference/method-documents.md` says the text after the closing `---` is
  "the procedure" and must not be empty. Three sections make that sentence wrong; the page
  changes in the same commit (`docs.mdc`), including what a body-only file still does.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-12
**Codebase snapshot:** `d4ec269` on `T67-per-stage-instructions`
**Feature:** F11
**Behavior change:** yes
**Irreversible:** no

### Context for executor

A method stops being one paragraph pasted into two prompts plus a name in the third, and becomes
three sections: what the planner should do, what the harvest should look for, and how the writer
should arrange the result.

**Binding choices, recorded here because the page and the loader both depend on them:**

1. **The sections are `## Plan`, `## Harvest` and `## Write` headings inside the body**, not
   front-matter keys. Front matter is for fields a program reads and validates; these are prose a
   person writes, and a multi-line YAML block scalar would make the operator's file unreadable.
   A body with no such heading is the fallback: the whole body is used for every stage, so an
   existing operator file keeps working exactly as it did.
2. **A resolver returns a struct**, not three functions, so a stage cannot ask for another
   stage's text: `skills.Sections{Plan, Harvest, Write, Glossary}`.
3. **`DraftPlan` gains the plan section as a parameter** through a small options struct rather
   than a tenth positional argument.

Key files:
- `backend/skills/load.go` (parse the headings), `backend/skills/examples/*.md` (the three methods)
- `backend/research/planner.go`, `harvest.go`, `write.go`, `service.go` (the resolver)
- `backend/prompts/research_plan.prompt` (remove the method prose it duplicates)
- `docs/src/content/docs/reference/method-documents.md`

### Steps

1. **Failing loader tests.** In `backend/skills/sections_test.go`: a body with the three headings
   yields three sections and no fallback; a body with no heading yields the same text for all
   three; a body with only `## Harvest` fills the other two from the body so a stage is never
   empty. → verify: fails, because `Method` has no sections.
2. **Parse the sections.** `Method` gains `Sections`; the parser splits on the three headings,
   trims each, and applies the fallback rule. → verify: step 1 passes.
3. **Failing prompt tests.** In `backend/research/`: a method whose three sections are distinct
   strings puts each section in its own stage's prompt and neither of the other two. → verify:
   fails.
4. **Wire the resolver.** `Service.methodLookup` returns `skills.Sections`; `HarvestDeps` and
   `WriteDeps` take it; `DraftPlan` takes the plan section. → verify: step 3 passes.
5. **Rewrite the three shipped methods** with the three headings, and move the compare-sources
   rule and the sub-question-shape paragraph out of `research_plan.prompt` into
   `compare-sources`'s `## Plan` and a shared note. → verify: the prompt no longer states a
   method-specific rule, and the method document does.
6. **Update the docs page** for the headings and the fallback. → verify: `grep` shows the new
   structure described and no page still calls the body "the procedure".

### Tests to add

- `backend/skills/sections_test.go`: three cases above.
- `backend/research/stage_sections_test.go`: each prompt carries only its own section.
- `backend/research/planner_test.go`: the plan prompt carries the plan section.

### Commit subjects

1. `F11 T67 S1 Record the per-stage instruction plan.`
2. `F11 T67 S2 Split a method body into plan harvest and write sections.`
3. `F11 T67 S3 Give each stage only its own method section.`
4. `F11 T67 S4 Move the method prose out of the plan prompt.`
5. `F11 T67 S5 Document the method sections and their fallback.`

### Verify commands

- `go -C backend test ./skills/ ./research/ -count=1`
- `make verify`

### Risks / pitfalls

- The fallback is what protects an operator's existing file. A body with no heading must behave
  exactly as it did, which means the *whole* body reaches every stage, not a truncated first
  paragraph.
- `harvest.go` threads the body through five functions. Passing a struct is the change; do not
  leave a `method string` parameter behind for one of them, or the two will drift.
- `research_plan.prompt` bumps its version when its text changes, and the eval report records the
  version. That is expected; say so in the close-out.

### Pause points

- none. No auth, no migration, no secrets.

### Out of scope

- The method-shaped report (T73).
- The panel rendering anything new (T70).

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Record the per-stage instruction plan. | `df1bf1f` |
| S2 | Split a method body into plan harvest and write sections. | `91aaecd` |
| S3 | Give each stage only its own method section. | `0aad598` |
| S4 | Move the method prose out of the plan prompt. | `4835580` |
| S5 | Document the method sections and their fallback. | — |
