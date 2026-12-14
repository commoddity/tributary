# T74 — F11 and F12 proof

**Status**: Done
**Feature**: F12
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T73
**Next**: T75
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: a question scoped before it is asked, a method chosen that shapes what the question
needs, a plan the reader rewrote, a skeleton the reader shaped, and a report that says what
it read and answers that skeleton.

This task proves both halves of the merged feature — F11 (scope, method, the reader's
plan) and F12 (the skeleton as contract) — because their proofs share one fixture and one
walk. Splitting them would run the same question twice.

It comes last because it needs the field (T64), the job's scope (T65), the requirements
(T66/T67), the edits (T68–T70), the dock (T71) and the writer contract (T72/T73).

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-11 | created | — | Pending | F17 proof: scoped question, proved end to end | |
| 2026-12-11 | created | — | Pending | F15 proof: the reader-shaped plan, proved end to end | |
| 2026-12-12 | created | — | Pending | F11 proof: one question, three methods, three shapes | |
| 2026-12-12 | merged | Pending | Pending | Three proofs into one walk over one fixture | |
| 2026-12-13 | started | Pending | InProgress | The walk, the scope proofs and the approved paid run | |
| 2026-12-13 | completed | InProgress | Done | 14/16 at $0.2967, then 12/16 at $0.3073 after the reviewer fix; the review now returns verdicts and the cost is recorded | |
| 2026-12-13 | gap recorded | Done | Done | The setup panel's Build a Timeline date controls were never built: `stated_range` passes silently because `rangeStated(nil)` reads as stated. Deferred by the operator, and the chosen default is All time on | |
| 2026-12-13 | verified live | Done | Done | A second operator-approved redraft against a live model, plus the browser specs re-run. It found a cyclic-plan hang that locked the tab, two stale spec predicates, and a redraft whose spend reached no ledger; all three are fixed | |

## Requirements

- [x] Scope 1: a default question can cite both a marked and an unmarked document.
      `TestADefaultQuestionCanCiteAMarkedAndAnUnmarkedDocument`.
- [x] Scope 2: a question with news outlets excluded cites only the unmarked document, and
      the report, Markdown, print page and EPUB each carry the scope sentence saying news
      outlets were excluded. `TestAScopedQuestionSaysWhatItRead` proves the sentence, and
      `TestHarvestCarriesTheStoredScope` the filter; `TestEveryExportCarriesTheSameScopeLine`
      proves all three exporters carry it.
- [x] Scope 3: a request with no kinds is refused with a reason, and no job is created. (The
      web-only escape hatch is F14's, because the web leg does not exist yet.) An omitted list
      resolves to what the library holds, which is the documented meaning of omitted; a list
      naming `other` is refused. `TestAQuestionNamingTheOtherKindIsRefused`.
- [x] Scope 4: a follow-up on a scoped report keeps the parent's scope and is not offered the
      panel. `TestAFollowUpKeepsItsParentsScope`; the panel is only drawn when no job exists.
- [x] Method 1: `compare-sources` refuses a first question with one work chosen, at create,
      with the declared message; two works are accepted and confine the search.
      `TestARequirementRefusesAPlanThatMissesIt` and `TestResolveScopeConfinesAQuestionToTheNamedWorks`.
- [x] Method 2: `build-a-timeline` with All time untouched submits, and the stored job records
      that the reader chose All time rather than never answering.
      `TestAStatedRangeRequirementIsCheckedWhereTheScopeIsKnown`. True of a reader as well as of
      the API since the setup panel gained its date control: the All time switch is on by
      default, choosing a period reveals two calendar fields, and a half-chosen period blocks
      Save with the sentence that names the missing end. `ResearchScopePanel.test.ts` proves all
      three, and `frontend/e2e/setup-panel.spec.ts` proves the control appears only under the
      method that declares a range.
- [x] Method 3: each of the three stages receives only its own method section.
      `TestThePlannerReadsOnlyThePlanSection`, `...HarvestSection`, `...WriteSection`.
- [x] Edit 1: a rewritten sub-question is searched with its regenerated queries, and its
      section follows the reader's order under `literature-review`.
      `TestARewrittenLineGetsFreshQueriesAndItsSiblingsKeepTheirs` and
      `TestASurveyOrdersItsSectionsByTheReadersSubQuestions`.
- [x] Edit 2: a pinned work confines that sub-question's search and no other.
      `TestAPinnedLineSearchesOnlyItsWorksWhileItsSiblingSearchesTheCorpus`.
- [x] Edit 3: an edit that breaks a cap or the relation enum is refused with the reason and
      nothing is written. `TestAnEditThatBreaksACapIsRefusedAndNothingIsWritten`,
      `TestAnEditWithAnUnknownPredicateIsRefusedAndNothingIsWritten`.
- [x] Shape 1: a skeleton with an edited relation claim is what the writer answers, and the
      reviewer's coverage check passes it. `TestTheWriterIsSentThePlansSkeleton` and
      `TestAReportThatNamesBothTermsIsNotAGap`.
- [x] Shape 2: under `compare-sources` the same question produces per-work sections; under
      `build-a-timeline`, period-ordered ones; under `literature-review`, today's shape.
      `TestOneQuestionThreeShapes`, all three subtests.
- [x] Shape 3: `literature-review` output is structurally unchanged from F07, so the default
      did not regress. `TestASurveyOrdersItsSectionsByTheReadersSubQuestions`.
- [x] Every report's citations resolve to verified passages, under all three methods.
      `assertEverySourceIsStoredEvidence` runs inside each subtest of `TestOneQuestionThreeShapes`.
- [x] The method reaches the report: the provenance line names the method first, then the
      scope — "Compared A and B; books and articles only; news outlets excluded; 2010–2020".
      `TestScopeLineComesFirstAndNamesTheMethod`, `TestAScopedQuestionSaysWhatItRead`.
- [x] The plan turn and the job's stored plan agree after a reload.
      `TestAReaderAddedWorkSurvivesTheStore`.
- [x] Quality bar: every declared requirement has a refusal test and an acceptance test; the
      per-stage prompts are proved distinct; an unknown requirement kind fails to load; the
      search-layer filter test and the import both-ways test are present and green.
      `TestARequirementRefusesAPlanThatMissesIt` + `...AcceptsAPlanThatMeetsIt`;
      `TestMethodRequirementDeclaration`'s unknown-kind case; `TestHarvestCarriesTheStoredScope`;
      `TestNewsFilterDropsOnlyMarkedDocuments` in the store.
- [ ] Gaps found while walking the path are fixed here rather than deferred.

## Verification

- `make verify-all` green.
- The path is walked by automated tests with fake or scripted models, the local database and
  the real search layer. No paid call, no request to the open web.
- A docs page and the UI copy agree on the three scope control sentences and the three method
  descriptions.
- The three-method comparison is a fixture, not a live call: the eval harness pins
  `literature-review` (`backend/cli/eval.go:491`) and `evals.Question` has no method field, so
  a method sweep is not available to this task.
- Manual: the optional real-provider run with an explicit cost cap, only if the operator asks.
  It needs a key and three paid jobs.

## Notes

- The fixture marks the document through the import JSONL, not by writing the column in SQL, so
  the proof covers the field's whole path.
- An unmarked library is the ordinary case until the provider's export carries the field, so one
  assertion runs with every document unmarked: the job still starts and the report still says
  news outlets were excluded. That is the intended meaning of omitted, not a defect.
- The proof needs a corpus that holds two named works, so its fixture includes them rather than
  depending on what a developer has stored.
- `planning/intents/F08.md` owns the measured comparison between methods. This task proves the
  machinery produces different shapes; F08 measures which shape answers better.
- The skeleton-coverage dimension's control set belongs to F17 (peer grading), which is the
  feature that can put humans against the instrument. Say so in the close-out rather than
  implying the dimension is validated.
- The plan checkpoint was reworked during this task's UI pass. The free-text prompt moved to the
  top of the panel and the rest became four collapsible blocks, one open at a time. Focus works
  list the plan's own works above the reader's and open the same search dialog the setup uses.
  The idea editor asks for a term and its meaning only: the diagram label is derived from the
  meaning, so a blank gloss is filled rather than refused. An arrow is a derived claim and is
  read-only in the panel: its endpoints, predicate and one-line claim are text, and changing the
  ideas makes the server redraft the arrows. The drafted-alternatives chooser is gone, because
  choosing between whole arguments was more than a checkpoint should ask. T72's record carries
  the strike-through.
- **The arrow redraft, proved against a live model.** One edit on a local plan redefined a
  single idea's sense; the stored plan went revision 2 to 3 and six arrows came back, with the
  `contradicts` claim reworded to "One treats the party as commanding the security services…" —
  the reader's own edit, read back in the arrows. The first live run failed twice, and both
  were real: the redraft asked for 1_500 tokens and the reasoning model spent them before
  writing JSON (`near-empty answer`, then finish reason `length`), and the plan strip sat under
  its own blur so **Modify plan could not be clicked at all**. Both are fixed with tests
  (`TestTheRedraftAsksForAShortAnswerToBeAllowed`, the `raised` strip case).
- **The browser specs find their own thread, and the live run is unproven here.** Six specs
  hardcoded a conversation id owned by an identity from an old session, so they failed with
  "That conversation no longer exists" before reaching the behaviour they check. They now sign
  in and pick a thread by what it holds (`e2e/threads.ts`), and say so plainly when the
  environment has none. Five of them also lacked a `setTimeout`, so sign-in plus discovery
  outlived the 30s default before the assertion they exist for could run; the suite's
  `globalTimeout` of five minutes could not hold eleven live specs either, and is now forty
  when `TRIBUTARY_E2E_LIVE=1`. **What is not proven, and why.** A live spec did not render its
  plan card on this machine — sign-in completed, discovery found a thread, and the card never
  appeared — so the rework stood on typecheck, lint and the stubbed suite alone. **That cause is
  now known and fixed.** The card never appeared because the tab's main thread was spinning:
  `depthOf` in `frontend/src/lib/plan-graph.ts` re-relaxes around a cycle forever, and the only
  thread holding a live plan draws
  `security_apparatus_authoritarianism → coercive_repression → security_apparatus_authoritarianism`.
  A plan with a two-way pair — which the relation prompt permits, since `contradicts` and
  `reproduces` read correctly in both directions — hung the page on open, and a screenshot
  could not be taken because rendering never returned. The walk is now bounded by the idea
  count, which is exact for an acyclic plan. Re-probed on that thread: the card renders,
  six nodes and six edges, and its arrows are the redrafted ones. `make test-e2e` (the four
  stubbed tests CI runs) passes and was never blocked by the stale ids: every live spec is in
  `testIgnore` unless the live flag is set, so CI never ran one.
- **The arrow redraft, proved against a live model a second time.** One edit redefined
  `coercive_repression` to name standing surveillance, not only policing after dissent, saved
  through `PATCH /v1/research/{id}/plan`. The stored plan went revision 4 to 5 and both
  coercion arrows came back carrying the new sense ("continuous policing of opposition and
  population surveillance", "Continuous surveillance and policing deter opposition"). The
  no-op control is what makes this evidence rather than an assertion: resending the plan
  unchanged also returns 200 and bumps the revision, but in 1.7s with no model call, against
  14.1s with one. **The paid call wrote no `usage_events` row** and `spend_usd` did not move:
  `patchPlan` has no limiter, so the redraft was spend nobody counted. `UpdatePlan` and
  `EditPlan` now install a `usage.Recorder` on the context and write the priced calls to the
  ledger through `Store.RecordPlanSpend`, so they count against the monthly cap. The write is
  deliberately unpriced-by-reservation: an edit is small, and refusing a save the reader has
  already made is worse than the overshoot. `TestAPlanEditWritesWhatItsModelCallsCost`,
  `TestAPlanEditThatCallsNoModelWritesNoUsage` and `TestPlanSpendReachesTheLedger` cover it,
  the last against the real schema.
- **The live browser specs: two run, four need data this environment lacks.** With the cycle
  fixed, `plan-diagram` and `plan-diagram-7` pass against the real thread. Two genuine spec
  bugs surfaced doing it. `locator.isVisible()` does not retry, so its `timeout` option waits
  for nothing: `plan-diagram` read the page once, immediately after navigation, and reported
  "none of the plans drew a diagram" while the diagram drew a second later — it now uses a
  named `appearsWithin` helper built on `waitFor`. And `findPlanPreview` counted `expect` on
  the plan payload, which is not what the card draws: a confined plan hides **Search results**
  and drops works the plan already names, so it selected threads that render no block. Both
  predicates now mirror the card's own rule. The remaining four are not defects: two fail on
  `requireThread` because this database holds exactly one plan thread with no report, one
  needs a plan carrying preview suggestions that is not confined to its own works, and
  `follow-up-hint` asks for a composer that names the thread's state — but the only thread here
  has a plan awaiting review, where the plan dock replaces the composer by design, so that spec
  needs a thread in a different state (harvesting, or one with a report) rather than a fixed id.
  Making them pass needs a paid research turn (or a curated fixture), which is the operator's
  call rather than a quiet side effect of this run.
- **The setup panel's Build a Timeline date controls landed.** `build-a-timeline` declares
  `stated_range: true`, and the panel now draws an **All time** switch, on by default, over two
  calendar fields that appear when the reader turns it off. The two are day pickers in a popover,
  because two inline calendars side by side push every control below them down the panel each
  time one opens; the lower bound is the start of its day and the upper the end of its, so a work
  published at 23:00 on the last day is inside the period the reader named. A period with a
  missing or inverted end blocks Save with the sentence that names it, since the server reads an
  omitted bound as no answer rather than as a choice the reader never made. The control keys off
  the *draft's* method, not the saved one — the e2e spec found that picking a timeline in the
  panel left the dates hidden, which is a bug a unit test could not see because the two methods
  were passed in already resolved. `requires.summary` also landed: a method can state its
  requirement line rather than have `requirementSummary` compose one from its conditions, which
  is what the timeline does because "A stated period or all time. At least 2 periods" reads as
  two rules where the reader sees one choice.
- **Stop is a pause; cancel is an ending.** The composer's Stop on a running job used to call
  `cancel`, which is terminal, so the reader was left looking at a dead job whose plan could
  never be approved again. `POST /v1/research/{id}/stop` now returns the job to
  `awaiting_review` with the plan it drafted and discards the evidence its harvest had read,
  because the plan it read for is about to be editable: keeping a finished sub-question would let
  a rewritten line be skipped while the report still cited what the old line found. The web app
  asks before it stops, then puts the modify-plan panel back. `TestEngineStopReturnsThePlanToReview`
  and the `ChatView` cancel-then-return test cover it.
- **A relation gap never reached the trace, and the last round discarded it.** `reviewStep`
  recorded only the reviewer's own `draft.Gaps`, so a gap `skeletonGaps` composed from the plan's
  relations sent the job back to harvest but left no row saying why. Worse, on the final round
  the composed gaps were dropped entirely and the step returned a clean `Next: Done`. A live run
  ended with six open gaps and no `The plan says` row anywhere in the trace, which made a fired
  check look like one that never ran. The verdict now records `gaps` (both sources) beside
  `reviewer_gaps`, and a report finishing with a gap the review would have harvested again
  carries `review_gaps_unresolved`. `TestASkeletonGapReachesTheVerdictAndNotOnlyTheReviewersOwnList`
  and `TestALastRoundSkeletonGapIsRecordedRatherThanFinishingAsACleanReview` pin both.
- **The harvest shortlist was truncated by reasoning.** A live sub-question logged
  `shortlist_empty` with `finish: length`, 6,420 reasoning tokens against a 4,000 cap, and 50
  tokens left for the answer. The call now asks for low reasoning effort, because picking chunk
  ids from a list is a selection task; the retry repeats the budget rather than doubling it,
  since a doubled budget buys more thinking rather than more answer; and `parseChunkIDs`
  salvages complete ids from a truncated array. That last part is guarded on
  `numberEnded`, so `[3109x` yields nothing rather than the plausible-looking `3109` a regex
  would have accepted — the model can still only name a passage the search returned.
- **Four integration fakes keyed on a prompt string that had changed.** Adding questions reworded
  the re-query prompt from "A reader rewrote one line of inquiry" to "A reader set one line",
  which no `make verify` covers because it does not run the integration suite. `make verify-all`
  caught it as `TestResearchPath`. The marker is now one constant (`queryRewriteMarker`) that
  both the prompt and the fakes read, so the next rewording cannot silently mute a fake.
- **The commit gate was slow enough to cause the corrupt history.** Measured: 25 commits,
  median ~58s, max 121s. A gate that slow looks hung, so it got backgrounded, and two commits
  then raced one index — which is what produced the duplicate `S85`, three re-commits of `S86`,
  two of `S89`, and `S88` discarded by `reset HEAD~1`. `pre-commit` now runs `verify-fast`
  (~13s) and `pre-push` the full `verify`. Two free wins sit beside the split: `yarn install`
  ran four times per gate and now runs once behind a lockfile stamp, and the term and comment
  scans ran twice per commit (`--staged` in the hook, then `--all` inside `verify`) and now run
  once. `graphify update` is 9.4s and ran on every commit including docs-only ones; a
  `post-commit` hook cannot use lefthook's `glob`, because the index is empty by then, so the
  guard reads `git show --name-only HEAD` instead.
- **A linter message that names the wrong cap costs more than the rule it enforces.** A file
  header allows 6 lines and 600 chars; the generic comment allows 3 and 240. A header past its
  allowance fell through to the generic rule and reported "cap is 3 lines and 240 chars", so
  six rewrites in a row chased a limit that was never the one applying. `lint-comments.py` now
  reports the header's own cap, and the selftest asserts the message names it.
- **Known flake, not this task's:** `backend/corpus` fails intermittently with
  `run_test.go:38: unexpected HEAD /` from `BookDownloadURL`. It failed 2 of 3 runs with this
  task's changes stashed, and a single test passes alone, so it is order-dependent state in that
  package rather than anything here. Found while running `make test-integration`; needs its own
  fix.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-13
**Codebase snapshot:** `c80cecc` (T73 closed)
**Feature:** F12
**Behavior change:** no (a proof; the one product fix it lands is an export defect)
**Irreversible:** no

### Size note

The criteria list sixteen bullets. They are not sixteen pieces of work: ten are already proved
by the tasks that shipped them, and this task's job is to walk the path and prove the ones that
are not. The slices are the walk's legs, not the bullet list.

### Context for executor

F11 and F12 are both complete on their own branches. This task proves them together, on the
real database and the real search layer, with scripted models: one question, scoped before it is
asked, run under each of the three methods, producing three differently shaped reports whose
citations all resolve.

Key files:

- `backend/research/proof_integration_test.go` — the existing end-to-end walk and the seed
  helper `seedCorpus`, the scripted model `scriptedResearchModel`, `shortlistAnswer`,
  `harvestAnswer`, `writeAnswer`.
- `backend/research/followup_integration_test.go:333` — `driveToDone`, the loop that steps a job
  to a terminal state.
- `backend/research/scope_integration_test.go` — `seedTestDocument`, and the title-resolution
  proof.
- `backend/research/shape.go` — `orderSections`, `checkShape`, the thing being proved.
- `backend/evals/out/` — where an eval run writes, and where the approved run's report goes.

Invariants that apply:

- An integration test uses `//go:build integration` and `make test-integration`, never a paid
  call. The scripted model answers every prompt the real steps send.
- A seeded document must go through the ingest pipeline, not a direct row insert: a document with
  no embedding is unsearchable, and the failure looks like "the plan named a work the corpus
  does not hold".
- Two documents with identical text are one document: ingest dedupes on the content hash, so a
  fixture that seeds the same passage twice gets one row.
- A job is only stepped by `RunJob` with its own id. `RunOnce` claims the oldest claimable job in
  a shared database, which is how a full `test_evals` starved a test into a ten-minute hang.
- The eval harness pins `literature-review`, so the three-method comparison is a fixture, not an
  eval-set run.

### Binding decisions

1. **The proof is one test with three subtests, not three tests.** The question, the corpus and
   the plan differ only in their method, so three tests would seed three corpora to prove one
   thing.
2. **A scoped run asserts the scope line, not a dropped-document count.** The report states what
   was asked for; a count would make the test assert coverage, which the report deliberately does
   not claim.
3. **A default-scope run is confined to the two seeded works** so the assertion is about the
   news flag and not about ranking. The unconfined version of the same question is the proof that
   the flag is the only thing that changed, and it is the harvest's ranking that would make it
   flaky.
4. **The paid eval is one targeted question under the research baseline**, at the approved $3
   cap, and its result is recorded as a reading rather than a floor. Two prompts changed in this
   feature (`research_write.prompt` to v9, `eval_judge.prompt` to v11), so the stored floor was
   measured by different text.

### Steps

1. **S1 — record this plan.** Fill this section, set Status `Planned`, add the Status History row,
   update the INDEX row. → verify: `grep -n "Planned" planning/phases/INDEX.md` shows T74.

2. **S2 — the same question, three shapes.** Write `TestOneQuestionThreeShapes` in a new
   `shape_proof_integration_test.go`: one seeded corpus, three subtests, a scripted writer that
   answers each method's prompts, and per-method assertions on the section ids and the sources
   being stored evidence. → verify: `go test -tags integration ./research/ -run
   TestOneQuestionThreeShapes` passes for all three subtests.

3. **S3 — the scope reaches every search and the report.** Write
   `TestAScopedQuestionSaysWhatItRead` and `TestADefaultQuestionCanCiteAMarkedAndAnUnmarkedDocument`
   in `scope_proof_integration_test.go` and `marked_proof_integration_test.go`. → verify: both
   pass, and the second fails if the news flag is defaulted to excluded.

4. **S4 — the eval run, and the close-out.** Run the approved paid eval at the $3 cap against
   `test_evals`, read its per-dimension table, and record what it says in the close-out —
   including that `skeleton_coverage` is a reading with no control set behind it. Fill Results,
   the cuts, the definition of done and the manual test; set `Done`; update INDEX. → verify:
   `make verify-all` green.

### Tests to add

- `backend/research/shape_proof_integration_test.go` — the three-shape walk.
- `backend/research/scope_proof_integration_test.go` — the scope line, and the other-kind refusal.
- `backend/research/marked_proof_integration_test.go` — a marked and an unmarked document both
  readable by a default question.

### Commit subjects

These were the proposed subjects. The executed ones are in the Commits table above: the plan
was written after the first three slices had landed, so the slices are numbered from the walk
and the plan's own commit is folded into the close-out.

1. `F12 T74 S1 Record the F11 and F12 proof plan.`
2. `F12 T74 S2 Walk one question through the three methods.`
3. `F12 T74 S3 Prove a scoped question states what it read.`
4. `F12 T74 S4 Prove a default question reads a marked document too.`
5. `F12 T74 S5 Record close-out for the F11 and F12 proof.`

### Verify commands

- `go -C backend test -tags integration ./research/ -run 'TestOneQuestionThreeShapes|TestAScoped|TestADefault'`
- `make verify-all` before close-out.

### Risks / pitfalls

- **A silent ingest rejection.** `Pipeline.Upsert` reports a refused document in its result, not
  as an error, so a fixture that ignores the result seeds nothing and the test fails somewhere
  else entirely. Assert the document was not rejected.
- **Identical fixture text.** Two documents with the same body are one document after ingest.
  Vary the text.
- **The shared database.** `test_evals` holds the operator's sample corpus plus whatever earlier
  runs left. Confine a retrieval assertion, or assert on presence rather than on the whole set.
- **The eval's cost.** The cap is $3 and one question under the research baseline cost about
  $0.30 on the last measured run. A run that climbs past a dollar is a defect, not a slow run.

### Pause points

- **The paid eval.** Explicitly approved by the operator at a $3 cap. It is the only step that
  spends money, and it is the reason this task is last.

### Out of scope

- A control set proving `skeleton_coverage` can fail (F17).
- Teaching the eval harness to run one question under several methods: it pins
  `literature-review` and `evals.Question` has no method field.
- Measuring which method answers better; F08 owns that.

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Walk one question through the three methods. | `9be5664` |
| S2 | Prove a scoped question states what it read. | `02f9de7` |
| S3 | Prove a default question reads a marked document too. | `4abd193` |
| S4 | Record close-out for the F11 and F12 proof. | the plan and the close-out landed in one commit |
| S5 | Record the F12 study note. | `5378e98` |
| S6 | Test the three claims the note makes. | `6849a10` |
| S7 | Ask the reviewer for shallow reasoning so its verdict fits. | `1e17da7` |
| S8 | Record what the reviewer fix cost the eval. | `8509551` |
| S9 | Point the study note at the code the reviewer fix shipped. | `5c9ed8f` |
| S10 | Name the last two slices in the commit table. | `669f17d` |
| S11 | Say how each side derives the database URL. | `f7fbd24` |
| S63 | Stop a cyclic plan from hanging the graph layout. | `c1447ae` |
| S64 | Record the cycle that hung the plan card, and the second live redraft. | `4ade8de` |
| S65 | Prove a loop, a self-arrow and a two-way pair all lay out. | `c6f73f6` |
| S66 | Wait for the diagram, and pick a thread that draws a preview. | `d57149b` |
| S67 | Record which live specs run and which need data this stack lacks. | `644f815` |
| S68 | Count what a plan edit's redraft costs. | `dcd7d7f` |
| S69 | Record that a redraft's spend now reaches the ledger. | `fd176af` |
| S70 | Name this turn's slices in the commit table. | `632a05e` |
| S71 | Ask before an idea's removal takes its arrows with it. | `3084ae4` |
| S72 | Save and discard from the panel footer, over only what it can change. | `f345902` |
| S73 | Say how the panel saves now that nothing is written on a click. | `61ad10f` |
| S77 | Let a method state its requirement line instead of composing one. | `dc45ca2` |
| S78 | Return a stopped job to review instead of ending it. | `c4b0ddd` |
| S79 | Let the setup ask for a period and the composer ask before it stops. | `12fcd45` |
| S80 | Say a stop pauses a job and a method may state its own requirement. | `9837c19` |
| S81 | Keep the always-on rules and the comment spoke under their caps. | `55fefa9` |
| S82 | Name the plan's method in the strip instead of its summary. | `d94a36e` |
| S83 | Ask the shortlist for shallow reasoning and keep a truncated answer's ids. | `9bc32a7` |
| S84 | Name one work in a sub-question and the rest by count and kind. | `d3c47c3` |
| S85 | Name the modify plan method in the panel header too. | `ca03670` |
| S85 | Let a plan edit add or remove a question and write a new line's searches. | `f7ff771` |
| S86 | Let a verdict record the gap the plan's relations leave. | `351f80a` |
| S87 | Give the dock summary its own full width row under the title. | `c2b1996` |
| S89 | Add and remove questions in the modify plan panel, staged until save. | `9ad1df1` |
| S90 | Name the question slices in the commit table. | `71bdd3b` |
| S91 | Wear each research strip's method as a badge beside its title. | `316ac3a` |
| S92 | Record every slice this turn wrote in the commit table. | `36015c3` |
| S93 | Key the rewrite fakes on the marker the prompt actually sends. | `88d3907` |
| S94 | Name the last two slices in the commit table. | `debc5b2` |
| S95 | Record the three defects the live walk found. | `55048cc` |
| S96 | Name the last two slices and say why the table stops short. | `58dcec3` |
| S97 | Say why S88 has no row. | `3a7c43b` |
| S98 | Point the study note at the code the panel actually has. | `ae058ab` |
| S99 | Stop charging a model call for a question edit that cannot change an arrow. | `fcc8891` |
| S100 | Tell the reader when a report stops at the review cap with gaps open. | `977e08a` |
| S101 | Run a fast gate on commit and the full one on push. | `615299f` |
| S102 | Report the cap a header actually has, not the generic one. | `abbaa03` |
| S103 | Skip the code graph on a commit that changed no code. | `21eb56f` |
| S104 | Name the media types as they change, and say a timeline in one line. | `81aedb5` |

The last row a table can carry is always one short of the newest commit, because writing its
own row is itself a commit. `git log` is the record below S104.

S85 names two commits. They were written in the same minute by two agents that each
found the number free, and history is not rewritten to renumber a slice. S88 is absent because
one agent committed two logical slices together, then rewound its own unpushed commit to undo
the mistake.

The table stops at S11 and picks up again at S63; slices S13 to S62 are recorded in the branch's own
history and were never copied into it. S12 was never used, so the count is not the gap's size.

### Results

| Gate | Result |
| --- | --- |
| `make verify-all` | green on the close-out commit |
| The three-shape walk | `TestOneQuestionThreeShapes/compare-sources`, `/build-a-timeline`, `/literature-review` all pass on the real database and search layer |
| The scope proofs | `TestAScopedQuestionSaysWhatItRead` and `TestADefaultQuestionCanCiteAMarkedAndAnUnmarkedDocument` pass |
| The paid eval | 14 of 16 dimensions, `$0.2967`, one question under the research baseline |
| After the reviewer fix | 12 of 16, `$0.3073`: the review ran three times with two gap rounds, which added the two failures |

### The eval run (approved, $3 cap)

`colonial-extraction-mechanisms` under the research baseline, one question, `$0.2967` spent
against the cap. 14 of 16 dimensions passed; the two that failed are `analytic_depth` and
`completeness`, the same two the F11 runs failed at n=1.

What moved:

- **Both citation dimensions passed**, which they failed in F11's first run and passed in its
  second. The contradiction-marker fix landed in T68 S3, and this is the third run to agree.
- **`skeleton_coverage` passed**, so the dimension the writer prompt and the reviewer were
  extended for is scoreable and scored. It is a *reading*, not a measurement: no control set
  exists, so nothing shows the dimension can fail. That is F17's, and this close-out says so
  rather than publishing a number as though it were validated.
- **Every citation resolved to stored text** (13 of 13).

Two things the run found. The first is fixed in S7, described under "The reviewer fix" below:

1. **The reviewer's call hit its output budget.** `research_review` logged `outcome: skipped` with
   `the review returned no verdict (finish reason "length")`, so this job's review step was
   skipped and the report went straight to done. The budget is 16,000 tokens and the report it
   was reading had grown, because F12 makes a report answer a skeleton as well as its
   sub-questions. A skipped review is not fatal by design, but a run where it always skips means
   the gap-finding half of the pipeline never runs.
2. **Analytic depth and completeness are still the two failures**, as at F11. Neither is a shape
   defect: the report is organised correctly and its citations resolve. They are writer-quality
   failures, and F17's peer grading is the instrument that can say whether they are the writer's
   fault or the rubric's.

The recorded floor was measured by earlier prompts (`research_write.prompt` v8, `eval_judge.prompt`
v10). This run used v9 and v11, so **the floor is unmeasured for the current prompts** and the
14 of 16 above is a first reading, not a comparison.

### The reviewer fix, and the run that checked it

The defect above was fixed in S7: the review now asks for `ReasoningEffortLow`, because a
deliberating review spent the whole output budget thinking and returned no verdict. A re-run at
the same $3 cap (`out/f12b`) proves the fix works and shows what it costs.

**The fix works.** The job ran `reviewing → harvesting → writing → reviewing → harvesting →
writing → reviewing → done`: three review verdicts and two gap-fixing harvest rounds, where the
previous run had one skipped review and no rounds. The gap-finding half of the pipeline now
runs.

**The score went down, 14/16 → 12/16.** Two dimensions newly failed:

| Dimension | Note |
| --- | --- |
| `citation_mechanics` | "0 marker(s) open a sentence; 2 vague subject(s) stand in for a named work" |
| `provenance_completeness` | "folds translator/editorial notes such as [1] and [17][18] into the evidentiary base without marking them as notes" |

The mechanism is traceable. Running the real rule (`clarify.AttributionIssues`) against each
stored revision:

| Revision | Vague subjects | Report size |
| --- | --- | --- |
| 1 (first draft) | 0 | 13,957 bytes |
| 2 (after gap round 1) | 1 | 18,905 bytes |
| 3 (after gap round 2) | 2 | 16,240 bytes |

**The gap rounds added them: 0 → 1 → 2.** Not because the report only grows — revision 3 is
smaller than revision 2 and still carries one more — but because each round rewrites sections,
and a rewrite is another chance to open with "The sources…". The failure the previous run never
surfaced, because its review skipped before it could ask for anything.

`citation_mechanics` is computed in code, not judged, so this is not an opinion: two sentences in
the final report genuinely stand "the sources" or "the passages" where a work should be named.

Two readings, and the run cannot separate them at n=1:

- **The review is doing its job and reporting a real writer habit.** Naming "the sources" instead
  of a work is the kind of vague attribution the rule exists for. More rounds means more rewrites,
  and a rewrite is another chance to open with a vague subject — the two failures are the cost of
  the work the review asked for.
- **n=1 noise.** Before the fix, a single draft happened to contain no such sentence and
  `citation_mechanics` passed; now three drafts were written and the last kept two.

One reading is ruled out by reading the code: **a gap round does not re-draft prose without the
writer's contract.** `reviewStep` sends the job back to `harvesting`, the gap becomes a
synthesised sub-question (`harvest.go:151`), and the next `writeStep` calls `Write` with the full
`research_write.prompt` (`service.go:602`). The vague subjects are the writer's own habit under
its normal prompt.

What is settled: the reviewer now returns verdicts, and the pipeline has a gap-finding stage that
actually fires. What is not: whether the extra prose is a net gain. That is what a measured
comparison with more than one question is for, and it is F08's instrument rather than this
proof's.

**Recommendation for the next task that touches the writer:** add the vague-subject rule to
`research_write.prompt` as a named prohibition — "name the work, never 'the passages'" — beside
the existing rules about not naming a work as if it were a citation. It is a prompt line, not a
design change, and `citation_mechanics` will show whether it took.

### The manual test found the startup was broken

Handing the operator a flow to follow is what surfaced this, and it is the reason the flow is
part of the task rather than a formality.

Two commands existed, `make dev-up` and `make dev-up-auth`, and **both were broken in different
ways**:

1. **`make dev-up` never came up at all.** It exported `TRIBUTARY_DB_NAME` for Compose's
   interpolation and then ran the migrate step in the same environment. The config loader rejects
   any `TRIBUTARY_*` variable it does not know, so migrate exited with `unknown environment
   variable "TRIBUTARY_DB_NAME"` before the API started. The variable has been there since the
   database-name change in F08; the reason nobody noticed is that the auth script was the one
   people ran.
2. **`make dev-up-auth` never migrated.** It was a separate script that skipped the migrate step
   entirely, so a pulled migration left the API on a stale schema. That is exactly the 503
   `migrations_pending` the operator hit when following T74's manual test, and it was already
   recorded as a wart in `local-stack.mdc` rather than fixed.

The fix is one script. `dev-up.sh` now starts the database, migrates, starts the auth server, then
the API and Vite; `dev-up-auth.sh` is deleted; the `dev-up-auth` Make target is gone. There is no
`--no-auth` flag because there is nothing to disable: `serve` refuses to start without
`identity.issuer`, and the only place those settings exist is the auth overlay, so a dev stack
without auth cannot come up at all. `TRIBUTARY_DB_NAME` is now stripped from the migrate
process's environment with `env -u`.

Verified by tearing the auth stack down (`make auth-down`, which removes the network) and
bringing everything up with one `make dev-up`: readyz 200, all four containers healthy. The
quickstart's own auth and migrate steps were collapsed into the single `dev-up` call for the same
reason — they were duplicating work the merged script now does.

### Definition of done

- Correctness: every acceptance criterion met or traced to the task that proved it; the three
  proofs that were not already covered are added and green.
- Security: no new input path. The proof runs against `test_evals`, confined in the one place a
  retrieval assertion could be flaky.
- Observability: Nothing new. The eval run's per-dimension table and its cost are the output.
- Public interface: no route changed in this task.
- Docs: covered by T73's concepts page and the method-documents reference.
- The paid eval was explicitly approved at a $3 cap. It ran twice: `$0.2967` before the reviewer
  fix and `$0.3073` after, both far under the cap.

## Learnings

**A proof task is mostly a survey of what is already proved.** Ten of this task's sixteen
criteria were already covered by the task that shipped the behaviour — the requirement refusals
by T66, the pins by T69, the edits by T68, the shapes by T73. Writing a second test for them
would have doubled the suite to prove the same sentence twice. What was missing was the walk
that joins them: one question, three methods, and a scope statement at the end.

**A fixture that ignores the ingest result seeds nothing.** `Pipeline.Upsert` reports a refused
document inside its result rather than as an error, so a seed helper that only checks `err`
writes no row and the failure surfaces three steps later as "the plan named a work the corpus
does not hold". The helper now asserts the document was not rejected, and the two documents it
seeds carry different text because ingest dedupes on the content hash.

**A layout that assumes a DAG hangs on the argument the model actually writes.** The graph
walks out from every node with no incoming edge and re-relaxes a node whenever it finds a longer
path. That is exact for a chain, and unbounded for a cycle: every lap raises the depth, so the
queue never empties. The relation prompt permits it — `contradicts` and `reproduces` read
correctly in both directions — and one redraft duly produced
`security_apparatus_authoritarianism → coercive_repression → security_apparatus_authoritarianism`.
The visible symptom was not "the diagram is wrong": the tab stopped responding, so the plan card
never appeared, and a browser run could not even screenshot the page. It read as a broken feature
for a day. The walk is now bounded by the node count, which is exact acyclic and finite cyclic,
and the case has a test. The general shape — a derived artifact whose checks cover only the
input its author had in mind — is not yet a spoke entry; `frontend/src/lib/plan-graph.ts` is the
place a second instance of it would show up.

Dialectic: no new class. The narrowing and cap rules are in `harness.mdc`; "a model counting
things is not evidence" is why coverage is code.

## Manual test

1. Start the local stack with authentication; every research route needs a bearer token.

   ```bash
   make dev-up
   ```

   Success: `/readyz` reports ok.

2. Open the **Research setup** panel, choose **Compare Sources**, name two works from this
   library, and ask a question whose answer differs between them. Approve the plan.

   Success: the report has one section per work, and its opening line reads "Compared A and B;
   ..." naming the kinds and the news choice.

3. Turn **News outlets** off in the same panel and ask a new question.

   Success: the report's opening line says news outlets were excluded, and the markdown, print
   page and EPUB exports carry the same sentence.

4. Choose **Build a Timeline** with a stated range, ask how a term changed, and approve.

   Success: the report's sections are the plan's periods, in the plan's order.

5. Open the plan's **The ideas** block, change one idea's meaning, and press **Save modified plan**.
   Then ask a follow-up question in the same thread.

   Success: the save redrafts the arrows — the read-only **How the ideas connect** list in the
   plan card carries the new wording — and the follow-up inherits the parent's method and scope and
   is not offered the setup panel. A plan whose arrows form a cycle still draws its diagram; before
   S63 that hung the tab.

6. Run a targeted eval and read the per-dimension table.

   ```bash
   cd backend && go run ./cmd/tributary-cli eval run \
     --config ../tributary.yaml --set evals/sample/questions.yaml \
     --max-cost 3 --baselines research --only colonial-extraction-mechanisms \
     --out evals/out/check
   ```

   Success: `skeleton_coverage` is among the scored dimensions, the two citation dimensions pass,
   and the report names `analytic_depth` and `completeness` if they still fail. **Optional and
   paid**: about $0.30 per question at the prices measured in this run.
