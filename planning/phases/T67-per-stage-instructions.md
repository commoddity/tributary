# T67 — Per-stage method instructions

**Status**: Done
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
| 2026-12-13 | started | Planned | InProgress | The parser, the resolver, the three rewritten methods and the prompt trim | |
| 2026-12-13 | completed | InProgress | Done | Five slices; a targeted paid eval scored 11 of 15 dimensions on one question for $0.3003 | |

## Requirements

- [x] Method documents gain `plan`, `harvest` and `write` sections in place of the single body.
- [x] A method that supplies only a body still loads, and its body is used everywhere, so an
      operator's existing files do not break.
- [x] `DraftPlan` receives only the planning section; `harvest` only the harvest section;
      `Write` only the writing section.
- [x] The method-specific prose in `backend/prompts/research_plan.prompt` (the compare-sources
      rule at line 18, the sub-question shape paragraph at line 38) moves into the `plan`
      section, so the same instruction is not in the universal prompt and the document at once.
      The prompt keeps only what is true of every method.
- [x] Tests prove each section reaches its own stage's prompt and not the others'. Asserting a
      section exists in the file is not enough.
- [x] The three shipped methods are rewritten with all three sections, and each harvest section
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
| S5 | Document the method sections and their fallback. | `3bee3c5` |
| S6 | Record close-out for the per-stage instructions. | — |

### The eval run (approved, $3 cap)

`harness.mdc` requires an eval run for a prompt change, and two prompts changed. The operator
approved a cheap targeted run with a $3 cap. It was one question, not the set:

```bash
tributary-cli eval run --set backend/evals/sample/questions.yaml --max-cost 3 \
  --baselines research --only colonial-extraction-mechanisms --out backend/evals/out/t67b
```

| What | Result |
| --- | --- |
| Cost | **$0.3003** against a $3.00 cap, and the run stopped on its own |
| Scored | 1 question, 0 failed |
| Dimensions | **11 of 15 passed (73%)** |
| Failed | `analytic_depth`, `citation_mechanics`, `citation_precision`, `completeness` |
| Citations counted in code | 8/10 named a section or chapter, 10/10 carried a link, 10/10 had stored text |
| Judge | `deepseek-flash` via `deepseek`, judge prompt `v10` |

**What this does and does not say.** It says the pipeline still runs end to end after the prompt
split: a real job planned, harvested 137 evidence rows, wrote, self-reviewed, harvested its gaps,
rewrote, and was judged — and the report it produced passed two thirds of the rubric. It does
**not** say the per-stage sections improved the writing, because there is no before-and-after:
one question against no baseline is a smoke test with a score attached, not a measurement. The
report says so itself ("Treat a single verdict as a signal rather than a measurement"), and F08's
question set owns the actual comparison.

**A defect the run surfaced.** The report's `answer_prompt_version` is empty. The research
baseline drives a job, so its prompt versions are the research prompts, but the field records
nothing — meaning a later comparison cannot tell which plan or writer prompt produced a report.
That is a pre-existing gap in the eval report, not something this task introduced; recorded here
rather than fixed, because it belongs with the eval harness and not with the method documents.

A first attempt at the same command was killed by a 600-second timeout I set on it, mid-write. The
report it left said "no report object in the answer", which was an artifact of the kill and not a
defect: the same question completed on the rerun with a 40-minute limit. Recording it because the
artifact is indistinguishable from a real failure in the output directory.

### Definition of done

- Correctness: acceptance criteria met; behaviour exercised through the loader, the three stage
  prompts and a real research job; every behaviour change has a test that failed first.
- Security: `sectionsOf` parses an operator-editable file and never reaches a shell or a query.
  No new endpoint, no new input class.
- Observability: Nothing to observe — the split changes what text a prompt contains, not a path.
- Public interface: `Method` gains `Sections`; the resolver's shape changed inside the package
  only. `research_plan.prompt` moves from v13 to v14, which the eval report records.
- Docs: `method-documents.md` states the three headings, the fallback and the `works` and
  `requires` keys; `research.md` already states the scope.
- No irreversible step.

## Learnings

The work was small and the eval was the interesting part, in a way worth writing down.

**A body split by headings keeps an operator file working, and that is the whole design.** The
temptation was front-matter keys (`plan: |`, `harvest: |`), which a program validates more
naturally. A YAML block scalar holding three paragraphs of prose is unreadable in the file the
operator actually edits, and it would have made every existing operator file invalid. Headings
inside the body cost one fallback rule — a stage whose heading is missing uses the whole body —
and buy a file that looks like the Markdown it is.

**The compare-sources rule had three homes and now has one.** Go's `Validate` special case, a
sentence in `research_plan.prompt`, and a warning in the plan panel. The prompt sentence is gone
(its section replaced it), the Go check now reads the declaration, and the panel's copy is T70's.
Each removal was a separate slice, which is why the prompt version moved only once.

**One question is not a measurement.** The run cost 30 cents and produced a 73% score, and the
honest reading of that number is "the pipeline works". Writing it down as an improvement would be
false: with no baseline comparison and one question, the interval around 73% is enormous. The
report's own calibration line says the same thing, which is the harness being right rather than
modest.

Dialectic: no new class. The comment-length and sentinel-error rules the slices tripped were
already enforced, and each was a fix rather than a discovery.

## Manual test

1. Start the local stack.

   ```bash
   make dev-up
   ```

   Success: `/readyz` reports ok.

2. Read one shipped method and check it carries three sections.

   ```bash
   sed -n '/^## Plan/,/^## Harvest/p' backend/skills/examples/compare-sources.md | head -8
   ```

   Success: the file has `## Plan`, `## Harvest` and `## Write`, and the harvest section talks
   about what to look for rather than how to write.

3. Check that an operator file with no headings still loads.

   ```bash
   dir=$(mktemp -d)
   printf -- '---\nname: plain\ndescription: d\nwhen_to_use: w\n---\nRead the section, then cite it.\n' > "$dir/plain.md"
   go -C backend test ./skills/ -run TestABodyWithNoHeadingIsUsedByEveryStage -count=1
   ```

   Success: the test passes, which is the fallback proved rather than asserted.

4. Ask a question and read the plan turn's rationale.

   Success: the plan's sub-questions take the shape the chosen method asks for, and the harvest
   progress names several sub-questions rather than one.

### The defect the eval found, fixed under T68 (S3)

The judge's note on `citation_precision` named the exact fault: *"The contradiction bullets
attach nonexistent [77] and [230] to claims already sourced to [10] and [8]."* Reading the stored
report confirmed it — the contradictions section printed raw chunk ids beside rewritten footnote
numbers.

Two real defects, both in code rather than in a prompt:

1. **A contradiction claim was never rewritten.** `assemble` passed `claim_a` and `claim_b`
   through untouched while every other piece of prose went through `rewriteIDs`. So a claim the
   model wrote with evidence ids kept those ids, and `citedClaim` then appended a footnote
   number: `"... mutual advantage [77] [10]."` The judge is right that `[77]` points at nothing —
   it is an internal chunk id that never reached a footnote.
2. **A claim that already carried a marker got a second one.** With claims now rewritten, a claim
   ending in `[10]` had `[10]` appended by `citedClaim`, printing `[10] [10]`.

The fix rewrites the claims like every other paragraph, tidies the gap a dropped marker leaves,
and makes `citedClaim` keep a marker the claim already carries instead of appending a second.
`TestAClaimCarryingItsOwnMarkerDoesNotLeakARawChunkID` reproduces the stored report's shape and
fails on both counts before the change.

### The second eval run: did the fix work?

Yes on the thing it targeted, and the score did not move — which is the honest result.

| Run | Fixed | Failed | Score |
| --- | --- | --- | --- |
| before the fix | `citation_precision`, `citation_mechanics`, `completeness`, `analytic_depth` | | 11/15 (73%) |
| after the fix | `faithfulness`, `completeness`, `dialectical_structure`, `analytic_depth` | | 11/15 (73%) |

Both citation dimensions moved from fail to pass, which is exactly what the fix targeted: the
report no longer prints raw chunk ids beside rewritten footnote numbers. The judge's note before
the fix named it — *"nonexistent [77] and [230]"* — and the note after it says citations "attach
to relevant passages". `citation_mechanics` (counted in code) also passes now.

Two things this run says that are worth keeping:

**A single question cannot show an improvement in a score.** The total stayed at 11/15 while two
dimensions changed from fail to pass and two others changed from pass to fail. At n=1 that is
noise around the middle, not a regression and not an improvement. The per-dimension movement is
the evidence; the total is not.

**The four remaining failures are prompt-quality, not method-shape.** Their judge notes name
concrete faults in the prose:

- `faithfulness` — the report says officials exploited the "flow of silver" where the cited
  passage says **gold**. A word-level substitution the prompt's "Never invent a specific" list
  does not cover, because it is about a *specific noun* rather than a name, date or figure.
- `analytic_depth` — the mechanism is named but not traced through cited steps.
- `dialectical_structure` — the report relates claims but does not leave the disagreement open.
- `completeness` — one point the question's own notes require is absent.

The first is a one-line prompt fix and should be taken with the next prompt change: say that a
detail restated from a passage keeps the passage's own word. The other three are what the writer
prompt already asks for and the model partly does; they are the kind of finding F08 measures and
F14's peer grading adjudicates, not something a method document can fix. Recorded here so the
next prompt change starts from evidence rather than from a guess.

**What the run could not tell us, and now can.** This run was the first to write a debug bundle
per question (`out/<tag>/bundles/<question>.json`, 284 KB for one question): the plan, the 107
evidence rows with their full chunk text, every report revision, the event log and the whole
trace. The run before it kept only a score and the judge's sentences. Two of the four failures
above could not be investigated at all from the earlier output; both were traced to a specific
sentence and a specific passage from the bundle in minutes.
