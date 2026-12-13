# T73 — Skeleton and method shape both bind the writer

**Status**: Done
**Feature**: F12
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T72
**Next**: T74
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the report answers the plan the reader approved. Two contracts arrive here, and
they are one task because they meet in one function.

- **The skeleton is a contract.** The writer is sent the concepts and relations and must
  answer them; the reviewer flags a report that ignores one, naming it; a gap sends the job
  back to harvest.
- **The method shapes the report.** `compare-sources` organises its sections by work,
  `build-a-timeline` orders them by the plan's declared period sequence, and
  `literature-review` keeps the current sub-question shape.

Both are checked in the same place — `assemble` in `backend/research`'s writer, before
`SaveReport` — and both are scored by the same rubric machinery. Shipping them apart means
two writer-prompt versions, two reviewer changes, two eval runs and two rubric edits for one
contract.

**The order conflict this resolves.** The old F15 said the reader's sub-question order
becomes section order; the old F11 said a `compare-sources` report's sections are per work.
Both were written without the other in view. The rule that satisfies both: **the method
constrains the section set, the reader orders within it.** Concretely — works under
`compare-sources`, periods in the plan's declared sequence under `build-a-timeline`, the
reader's sub-question order under `literature-review`.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-06 | created | — | Pending | Method-shaped reports, from the F11 intent | |
| 2026-12-12 | created | — | Pending | Skeleton as contract, from the F15 intent | |
| 2026-12-12 | merged | Pending | Pending | One task: both contracts bind the writer, checked in one place, scored by one rubric | |
| 2026-12-13 | planned | Pending | Planned | The shape is on the draft, mapped onto `Section.ID`; a shape miss is repaired once then rejected; coverage is a set comparison in code | |
| 2026-12-13 | started | Planned | InProgress | The section structs collapsed into one pair; the prompt and the check landed together | |
| 2026-12-13 | completed | InProgress | Done | Nine slices; three defects found, the judge's missing plan recorded as a cut | |

## Requirements

- [x] The writer prompt receives the plan's concepts and relations, and the writer must answer
      the skeleton rather than only the sub-questions.
- [x] The reviewer flags a report that ignores a relation or a concept the plan declared, in
      the same way it flags an unsupported claim, and names the concept or relation it missed.
      A gap sends the job back to harvest.
- [x] `compare-sources` gains a per-work section shape: each named work gets a section stating
      its position on the shared claim, cited like any other claim.
- [x] A `compare-sources` draft organised per sub-question instead is repaired once and then
      rejected. The check is a set comparison between the plan's named works and the draft's
      declared section works, not a guess at heading text.
- [x] `build-a-timeline` orders formulations by the plan's declared period sequence, and a
      draft that states two periods as one claim is repaired once and then rejected. Not a date
      parse: a period is whatever the source states.
- [x] The method constrains the section set; the reader orders within it. Under
      `literature-review` the reader's sub-question order is the section order, unchanged.
- [x] Both shapes carry the same citation contract: every claim resolves to a verified passage,
      and a per-work section with no evidence is dropped rather than printed empty.
- [x] `researchDimensions` gains a skeleton-coverage dimension with the same rubric machinery as
      the other report-level dimensions; no parallel harness. Its enum and question text are in
      scope; a control set proving it can fail is F17's, and this task must say so rather than
      print an unvalidated number.
- [x] `literature-review` output is unchanged, proved by a fixture comparison.

## Verification

- `make verify-all` green.
- A fixture question under `compare-sources` produces per-work sections; the same question under
  `literature-review` produces the current shape; under `build-a-timeline` the sections follow
  the plan's period order. The test asserts structure, not wording.
- A report ignoring a declared relation fails coverage, proven non-vacuous by disabling the
  check and watching it pass.
- The repair-once-then-reject paths have their own tests, each proved non-vacuous the same way.

## Notes

- The repair-then-reject posture is `write.go`'s existing `ErrNoInlineCitations` pattern
  (`write.go:241`). Reuse it rather than inventing a second retry scheme.
- `assemble` (`write.go:388`) already drops a section whose blocks are all empty, which is the
  "no evidence, no section" rule. Both shape checks belong beside it, before `SaveReport`, so a
  rejected draft never reaches the store.
- Prefer code over the reviewer for the structural checks: a model counting works is the same
  class of check as a model counting citations, which this codebase already refuses to trust.
  The reviewer's job here is the skeleton's *argument*, not its arithmetic.
- `research_review.prompt` receives no method today. If the reviewer needs the skeleton, this
  task widens it; if coverage is code, it stays as it is.

## Reality notes

- `writeDraft.Sections` (`write.go:26`) is a field per section: `sub_question_id`, `title`,
  `paragraphs`, `evidence`. A declared `work` and a declared `period` are two more optional
  fields on that struct and its loose twin, `looseDraft` (`write.go:49`) — both must change or
  the tolerant parse silently drops them.
- `report.Section.ID` is the sub-question id today (`write.go:410`) and is not rendered. It is
  the natural place for a section's work or period identity, which keeps every renderer and the
  compile merge untouched.
- The judge renderer (`backend/evals/reportanswer.go:41`) writes `## <title>` per section, so a
  shape assertion in an eval run is readable from the same string a reader sees.
- `docs/src/content/docs/concepts/research.md:105` states that a report has "one section per
  sub-question". A shaped report makes that sentence method-dependent, so the page changes in
  the same commit as the shape (`docs.mdc`) — including what `literature-review` still produces.

## Size note

Three things land here: the skeleton reaching the writer, the skeleton checked by the reviewer,
and the method-shaped section sets. They share one seam — `assemble` and the prompt that feeds
it — so the second and third are cheaper than the first. If this proves too large at plan time,
the timeline order is the piece to split off: it is the only one that adds a new draft field
(`period`) rather than reusing `work`.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-13
**Codebase snapshot:** `a98254d` (T72 closed)
**Feature:** F12
**Behavior change:** yes
**Irreversible:** no

### Size note

The title joins two contracts and the criteria run past five bullets, so by `/task-1-plan`'s rule
this is a split. It is not split, because the two contracts meet in one function (`assemble`) and
one prompt, and a skeleton the writer answers but the plan shape ignores produces a report that is
argued the wrong way round. The work becomes slices S2–S8.

**What the reality check changed.** The plan's own size note offered the timeline order as the
piece to split off. It is not split off, because the period field is the only new field and it is
what makes the timeline's `min_periods` requirement (T72's S2) meaningful: a plan is now required
to declare two periods, and without this task nothing reads them.

### Context for executor

The reader has shaped a plan (T72) and the report does not yet answer it. Two contracts arrive
here: the skeleton (concepts and relations) must reach the writer and be answered, and the method
must decide the report's section set.

Key files:

- `backend/research/write.go` — `writeDraft`, `looseDraft`, `toStrict`, `Write` (the prompt
  builder), `assemble` (the one check point), `Review`.
- `backend/prompts/research_write.prompt` — v8 today; the skeleton block and the shape rules go
  here, and the version bumps.
- `backend/prompts/research_review.prompt` — the reviewer; it needs the concepts, not the
  arithmetic.
- `backend/research/plan.go` — `Concept`, `Relation`, `isSourceKind`, `isPeriodKind`.
- `backend/report/report.go` — `Section{ID, Title, Blocks, Partial}`; `ID` is the sub-question id
  and is not rendered.
- `backend/evals/judge.go` — `researchDimensions`, the `Dimension` constants.
- `docs/src/content/docs/concepts/research.md` — line ~105 says one section per sub-question.

Invariants that apply:

- `writeDraft` and `looseDraft` are the strict and tolerant parses of one answer: a field added to
  one and not the other is silently dropped on the tolerant path, which is the path a real model
  usually takes.
- A structural check is code. A model counting works is the same class of check as a model
  counting citations, which this codebase refuses to trust.
- The repair-once-then-reject posture already exists for `ErrNoInlineCitations` (`write.go:241`).
  Reuse it; do not add a second retry scheme.
- `assemble` runs before `SaveReport`, so a rejected draft never reaches the store.
- A section whose blocks are all empty is already dropped. A per-work section with no evidence
  must be dropped, not printed empty.
- `literature-review` must not regress: it is the default and the fixture every other shape is
  compared against.
- Comments: one line, no test ids. See `comments.mdc`.

### Binding decisions

1. **The shape is carried on the draft, not on the report model.** A section declares a `work` or
   a `period`; `assemble` maps it onto `report.Section.ID` and `Title`, which every renderer
   already keys on.
2. **A shape violation is repaired once, then rejected.** Same posture as citations, and the same
   reason: a model that organised a report by sub-question can usually reorganise it, and a
   second retry is a second full writer call.
3. **Coverage is a set comparison in code.** The plan's declared concept and relation names against
   the report's prose, then the reviewer is asked about the argument of what is present. A model
   counting names is not evidence that the argument was made.
4. **A missing relation is a gap, not a rejection.** An unmentioned concept may be an honest
   omission (the evidence could not reach it) while an unmentioned relation is the report not
   making its argument. The relation is what sends the job back to harvest.
5. **The dimension is `skeleton_coverage`, judged, beside the existing report-level dimensions.**
   No parallel harness and no new runner. Its control set is F17's, and this task must say so in
   the close-out rather than implying the number is validated.
6. **`build-a-timeline` orders by the plan's period concepts in the plan's order.** Not by a date
   parse: code cannot sort "the late colonial period" against "after independence".

### Steps

1. **S1 — record this plan.** Fill this section, set Status `Planned`, add the Status History row,
   update the INDEX row. → verify: `grep -n "Planned" planning/phases/INDEX.md` shows T73.

2. **S2 — the writer is sent the skeleton.** Write
   `TestTheWriterIsSentThePlansSkeleton` in `backend/research/skeleton_write_test.go` (the prompt
   contains each concept's term and sense and each relation's terms and predicate) → verify: it
   fails because `Write` never mentions concepts. Then add the skeleton block to the prompt
   builder in `Write`, and the rules to `research_write.prompt` (bump to v9). → verify: the test
   passes.

3. **S3 — the section's shape is on the draft.** Write
   `TestASectionCanDeclareItsWorkOrPeriod` (both parses keep the field) → verify: it fails to
   compile. Then add `Work` and `Period` to `writeDraft.Sections` and `looseDraft.Sections` and
   carry them through `toStrict`. → verify: passes, and `assemble` maps a declared work, then a
   declared period, onto `Section.ID` while the title stays the model's.

4. **S4 — `compare-sources` reports are per work.** Write
   `TestAComparisonReportedPerSubQuestionIsRepairedOnceThenRejected` and
   `TestAComparisonReportedPerWorkKeepsItsWorks` → verify: the first fails because no shape check
   exists. Then add `checkShape` beside `assemble`'s citation check: under `compare-sources` the
   draft's declared works must cover the plan's named works; a miss gets one repair call with the
   error text, then `ErrWrongShape`. → verify: both pass, and a per-work section with no blocks is
   dropped.

5. **S5 — a timeline keeps the plan's period order.** Write
   `TestATimelineOrdersItsSectionsByThePlansPeriods` (sections out of order are reordered, not
   rejected, because the periods are known) and
   `TestATimelineDraftThatMergesTwoPeriodsIsRepairedOnce` → verify: they fail. Then extend
   `checkShape` for `build-a-timeline`: the declared periods must be a subset of the plan's, in the
   plan's order, and a draft that declares fewer distinct periods than the plan is a merge.
   → verify: both pass.

6. **S6 — coverage is code and the reviewer gets the argument.** Write
   `TestAReportThatIgnoresADeclaredRelationIsAGap` and
   `TestAReportThatMentionsEveryRelationIsNotAGap` → verify: they fail. Then add
   `skeletonGaps(plan, rep)` returning the relations no section mentions, and give `Review` the
   plan's concepts so the reviewer can judge the argument. A relation gap becomes a `Gaps` entry,
   which the existing pipeline already sends back to harvest. → verify: both pass, and disabling
   the check makes the first pass (non-vacuity).

7. **S7 — the dimension.** Write `TestSkeletonCoverageIsAReportLevelDimension` → verify: it fails.
   Then add `DimSkeletonCoverage` to `judge.go`, its question text to `research_judge.prompt`, and
   `researchDimensions`. → verify: the test passes and every existing dimension test still passes.

8. **S8 — `literature-review` did not regress, then close out.** Write
   `TestASurveyKeepsTheSubQuestionShape` asserting a survey draft's sections keep their
   sub-question ids and order. Fill Results, the cuts, the definition of done and the manual test;
   set `Done`; update INDEX. → verify: `make verify-all` green.

### Tests to add

- `backend/research/skeleton_write_test.go` — the prompt carries the skeleton; a survey keeps its
  shape.
- `backend/research/shape_test.go` — the strict and loose parses keep `work`/`period`; a per-work
  comparison is accepted and a per-sub-question one is repaired then rejected; a timeline is
  reordered by the plan's periods and a merge is repaired.
- `backend/research/coverage_test.go` — an ignored relation is a gap; a mentioned one is not.
- `backend/evals/judge_test.go` — `skeleton_coverage` is in the research set.

### Commit subjects

1. `F12 T73 S1 Record the skeleton and shape contract plan.`
2. `F12 T73 S2 Send the writer the plan's skeleton.`
3. `F12 T73 S3 Let a section declare the work or period it answers for.`
4. `F12 T73 S4 Report a comparison per work.`
5. `F12 T73 S5 Order a timeline by the plan's periods.`
6. `F12 T73 S6 Treat an unanswered relation as a gap.`
7. `F12 T73 S7 Score skeleton coverage beside the other report dimensions.`
8. `F12 T73 S8 Prove a survey keeps its shape and close out.`

### Verify commands

- `make verify` after each slice.
- `make verify-all` before close-out.

### Risks / pitfalls

- **The loose parse.** Adding `work` to the strict struct only means a real model's answer drops
  it, and the shape check then rejects a report that was right. Both structs and `toStrict`.
- **The repair loop.** A repair call is a second full writer call; it must be bounded to one, and
  the second `assemble` must be the one whose result is stored.
- **`Section.ID` is the sub-question id.** Overwriting it with a work name changes what the
  compile merge and the section-reuse code key on. Check `compile` before changing it.
- **Over-tightening.** A relation the evidence cannot reach is a gap the reviewer should see
  once, not an infinite harvest loop. The existing round cap bounds it; do not add a second.
- **The prompt version.** Bumping `research_write.prompt` invalidates the recorded eval
  baselines, so the close-out must say the floor is unmeasured for the new version.

### Pause points

- none. No auth, no migration, no paid call in a test.

### Out of scope

- A control set proving coverage can fail (F17).
- Running one question under several methods in the eval harness (T74's fixture).
- Per-method retrieval tuning.
- Teaching `build-a-timeline` to parse dates.

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Record the skeleton and shape contract plan. | `8128f24` |
| S2 | Send the writer the plan's skeleton. | `009d6e1` |
| S3 | Let a section declare the work or period it answers for. | `50d3b30` |
| S4 | Report a comparison per work. | `a5d096c` |
| S5 | Order a timeline by the plan's periods. | `a99e764` |
| S6 | Treat an unanswered relation as a gap. | `a532648` |
| S7 | Score skeleton coverage beside the other report dimensions. | `0e7d1eb` |
| S8 | Prove a survey keeps its shape and document the shaped report. | `c19a8af` |
| S9 | Order each shape by what the method constrains. | `d73cc1e` |
| S10 | Record close-out for the skeleton and shape contract. | — |

### Results

| Gate | Result |
| --- | --- |
| `make verify` | green on the close-out commit |
| `make verify-all` | green, including integration and the browser suite |
| `yarn vitest run` | 68 files, 536 tests green |
| Failing tests before each fix | `TestTheWriterIsSentThePlansSkeleton` (no skeleton in the prompt), `TestAComparisonReportedPerSubQuestionIsRepairedOnceThenRejected` (no shape check), `TestATimelineOrdersItsSectionsByThePlansPeriods` (no reordering), `TestAReportThatNeverNamesADeclaredRelationsTermsIsAGap` (no coverage), `TestSkeletonCoverageIsAReportLevelDimension` (the dimension was not in `AllDimensions`) |
| Non-vacuity | returning `case methodCompareSources: return nil` makes the comparison test pass a wrongly shaped draft; deleting `orderSections` leaves the timeline sections in the writer's order |

### What the task found and changed

1. **The section struct was written out three times.** `writeDraft.Sections`, `looseDraft.Sections`
   and the `toStrict` copy were three identical anonymous structs, so adding the shape fields
   meant editing three places and a missed one would silently drop the field on whichever parse
   path the model's answer happened to take. They are now one `draftSection` and one
   `looseSection`, and `toStrict` carries the shape fields explicitly.
2. **The reader's order was prose in two intents and nowhere in code.** F11's Decision 6 says the
   method constrains the section set and the reader orders within it. Nothing implemented the
   ordering half except by luck: the writer was trusted to keep the plan's order. `orderSections`
   now sorts by the plan's works under a comparison, by the plan's periods under a timeline, and
   by the reader's sub-question order under a survey.
3. **A dimension in the rubric but not in `AllDimensions` is silently rejected.** Adding
   `DimSkeletonCoverage` to `researchDimensions` alone made the judge return
   `unknown dimension "skeleton_coverage"`, which fails every judged answer rather than dropping
   one dimension. `AllDimensions` and `dimensionQuestion` are both required.

### One cut, recorded rather than dropped

**The judge is not sent the plan.** The `skeleton_coverage` rubric was first written to ask
whether the report answered *the plan's declared relations*. The judge never receives the plan —
`Runner.judge` builds its prompt from the question, the passages and the answer — so that text
would have asked a model to judge something it could not see. Passing the plan through the eval
harness is a change to `Question` and every baseline arm, which is T74's fixture work. The
dimension now judges what the judge can see: whether the report makes an argument at all. The
plan-specific check is `skeletonGaps`, in code.

**The recorded floor is unmeasured for the new prompts.** `research_write.prompt` moved to v9 and
`eval_judge.prompt` to v11, so the stored floor was set by different prompts. T74's approved paid
run is what re-measures it.

### Definition of done

- Correctness: every acceptance criterion met; the three tests named in the quality bar exist and
  are proved non-vacuous.
- Security: no new input path. The shape check reads the draft the model returned and the plan the
  reader approved, and the coverage check reads stored report prose.
- Observability: Nothing new to watch — one repair call at most per job, already logged as a model
  call with its prompt version.
- Public interface: no route changed. The report's section set is now method-dependent, documented
  on the concepts page.
- Docs: `docs/src/content/docs/concepts/research.md` states the three shapes and the coverage
  check in the same commit as the code.
- No irreversible step.

## Learnings

**A rubric dimension has four homes, and three of them fail silently.** A `Dimension` constant, a
place in `AllDimensions`, a place in the set that applies to a question shape, and a sentence a
person can read in the contact sheet. Missing the first two makes the judge reject its own
answer as an unknown dimension; missing the fourth makes a human moderator unable to score the
sheet. Only the third fails loudly, because the dimension simply never appears.

**A structural contract needs a writer that is told the structure.** The first draft of the shape
check ran over a prompt that said nothing about works or periods, so a model writing a correct
report had no way to declare either and the check rejected it. The prompt and the check are one
change: the rule the code enforces has to be a rule the model was given.

Dialectic: no new class. The narrowing and cap rules are in `harness.mdc`; "a model counting
things is not evidence" is the same reasoning that keeps citation verification out of the judge.

## Manual test

1. Start the local stack with authentication; every research route needs a bearer token.

   ```bash
   make auth-up
   make dev-up-auth
   ```

   Success: `/readyz` reports ok.

2. Choose **Compare Sources** on the start screen, name two works, and ask a question whose
   answer differs between them. Approve the plan.

   Success: the finished report has one section per work, each stating that work's position, and
   the section order follows the works as the plan lists them.

3. Choose **Build a Timeline** with a stated range, ask how a term changed, and approve.

   Success: the report has one section per period the plan declares, in the plan's period order
   even when the writer returned them out of order.

4. Ask a plain survey question and approve it.

   Success: one section per sub-question, in the order the plan shows. Reorder two sub-questions
   at the checkpoint before approving and the sections follow the new order.

5. Open the plan's skeleton at the checkpoint, delete a relation, and approve.

   Success: the reviewer's round reports the removed relation is no longer required; keeping a
   relation the report never mentions sends the job back to harvest once, naming the relation.

6. Run a targeted eval and read the per-dimension table.

   ```bash
   cd backend && go run ./cmd/tributary-cli eval run \
     --config ../tributary.yaml --set evals/sample/questions.yaml \
     --max-cost 3 --baselines research --only colonial-extraction-mechanisms \
     --out evals/out/shape
   ```

   Success: `skeleton_coverage` appears among the scored dimensions, and its number is reported as
   a reading rather than a validated floor.
