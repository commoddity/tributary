# T67 — Per-stage method instructions

**Status**: Pending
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
