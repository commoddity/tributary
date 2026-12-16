# T54 — Answer judging

**Status**: Done
**Feature**: F08
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T53
**Next**: T55
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Add answer-quality scoring to the T53 runner: generate Tributary quick-mode answers per question, score them with a configurable, cheap-by-default LLM judge using a versioned rubric (quick and research dimensions, JSON output), check judge reliability against a human-labelled subset and print agreement in every judged report, and extend the cost cap and dry-run estimate to answer and judge calls. It follows T53 because it reuses the set format, runner, output guard and report, and precedes T55 because baselines are compared on these judged scores.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-07 | planned | Pending | Planned | Plan written: six missing rubric dimensions, judge retry, calibration against a labelled subset, judged report and judge config | |
| 2026-12-07 | corrected | Planned | Planned | `mode: quick` named a UI path F07 removed; `mode` now names the answer shape (`grounded` / `research`), and `UngroundedDimensions` covers the plain-model baseline | |
| 2026-12-07 | complete | Planned | Done | Rubric aligned to the intent, retry, calibration, judge config, cap fix; `make verify-all` green | |

## Requirements

- [ ] Quick-mode rubric: faithfulness (claims supported by cited text), citation precision, completeness against `notes`, attribution correctness, abstention correctness (`unanswerable`); pass/fail per dimension plus overall score (F08 D4)
- [ ] Research-mode rubric adds: comprehensiveness, representation of contradictions, terminological precision, critical reflexivity, analytic depth (F08 D4)
- [ ] **The research-mode rubric is scored for every class, not only `general`.** A single-work question can require dialectical structure, section fidelity, sense accuracy and provenance just as a corpus-wide one can, and the rubric must not skip them based on `class`. Which dimensions apply to which class is in F08's "Which classes exercise which rubric dimensions" table; the judge reads that table rather than assuming `general` means "the research one" (F08, that section)
- [ ] **Section fidelity is tested hardest on Class A.** A single long book is where quote-matching and argument-matching diverge: a cited claim can contain the passage's quote and still misstate its argument. The judge's section-fidelity dimension must be exercised by at least one `work_in_corpus` question (F08, that section)
- [ ] **`work_absent` scoring.** A rubric dimension that scores the three acceptable behaviours (refuse, answer from secondary material labelled, abstain) as passes so long as they are honest, and treats a confident answer about a book that was never read as a hard fail. This is the one dimension where the failure mode is worse than any of the acceptable behaviours, and it is the reason the class exists (F08 Class B)
- [ ] **Secondary-attribution check.** For `work_absent` questions answered from reviews or commentary: a citation whose quote comes from about-the-book material while the prose attributes it to the book is a hard fail, not a precision deduction. Scored by comparing the cited chunk's document against the work the prose names (F08 Class B)
- [ ] Judge output is JSON, validated against a schema; malformed output is retried once then recorded as a judge error, never silently scored (F08 D4)
- [ ] Judge prompts are versioned files under `backend/prompts/`; judge model configurable, cheap by default; report records judge model, provider and prompt versions (F08 Constraint, Quality bar)
- [ ] Calibration: human labels for ≥ 30 answers in a labels file (public labels under `backend/evals/sample/`, private labels beside the private set outside tracked files); report prints per-dimension agreement; context-relevance-style dimensions flagged as less reliable than faithfulness (F08 D5)
- [ ] Cost cap covers answer generation + judge calls: dry-run estimate first, default US$2, run stops before exceeding the cap and marks the report partial (F08 Constraint, D8)
- [ ] Reports stay deterministic given the same answers and judge outputs; private-set answers and judgments only under `backend/evals/out/` (F08 Quality bar, D2)

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `backend/evals/` (judge, rubric types, calibration/agreement, cost estimator), `backend/prompts/` judge Dotprompt files (quick, research) with a version field, `backend/evals/sample/` labels file, report sections.
- Spokes: `evals.mdc`, `harness.mdc` + `genkit.mdc` (model layer, quick-chat engine, citation verification), `private-material.mdc`, `go.mdc` logging.
- Pitfall: "Private questions leak into tracked outputs" — answers and judge rationales for private sets are as sensitive as the questions.
- Pitfall: the judge must see the cited passage text, not only the answer, or faithfulness degrades to trusting the model ("citation checks trusted the model's quote").
- Pitfall: eval answer calls go through the model layer and may hit the F05 usage ledger / spending cap; `/task-1-plan` decides how eval usage is attributed.
- Reference: `planning/intents/F08.md` (D4, D5, D8), `.cursor/rules/evals.mdc`.

## Reality notes (recorded 2026-12-07, corrected after F10 review)

1. **`mode: quick` named a product path that no longer exists.** F07 removed Chat; every
   question a reader types becomes a research job. `POST /v1/chat` and `backend/chat` were
   deleted by F10's T60, which replaced them with the report-scoped clarification; the
   `grounded` baseline is produced by that answerer, not by the deleted engine. The field
   is `grounded | research` and names the **shape of answer** a question is scored against,
   not a route through the UI. Any remaining "quick mode" language in this task or its docs
   is stale.
2. **F10 makes research the only path.** That reverses the emphasis the original F08 stub
   implied. `mode: research` is the path that matters for the product's value; `grounded`
   exists to measure the answer machinery a clarification uses, which is a single retrieval
   and one generation. The judged runner should therefore default to research scoring and
   treat a grounded question as the narrower rubric, not the other way round.
3. **A baseline answer is not a failed cited answer.** T55's `plain_llm` baseline produces
   an answer with no retrieval, so the citation dimensions do not apply to it at all.
   `UngroundedDimensions` returns a rubric without them. Scoring it on citation precision
   would report a guaranteed zero, which reads as a retrieval fault when it is the design.
4. **The rubric is scored by answer shape, not by class.** The intent's correction stands:
   a single-work research question is scored on dialectical structure and section
   fidelity. The mistake to avoid is the adjacent one — treating `general` as "the research
   one" and `work_in_corpus` as recall-only.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-07
**Codebase snapshot:** `be678c9` on `T54-answer-judging`; `make verify-all` green at T53 close.
**Feature:** F08
**Execute model:** medium/small (default) — prompt work plus pure aggregation.
**Behavior change:** yes
**Irreversible:** no (no paid call in this task)

### Context for executor

T53 shipped retrieval scoring. Judging already existed from before the task system and
scored **eight** dimensions. This task aligns the rubric with the intent, which asks for
a superset, and adds calibration.

The rubric is now split by **answer shape**:

| Shape | When | Rubric |
| --- | --- | --- |
| `mode: grounded` | The short cited answer the clarification answerer produces | faithfulness, citation precision, attribution, completeness, abstention, citation scholarship, mechanics |
| `mode: research` | The multi-source report a research job writes — the product's only typed path | the grounded set plus provenance, section fidelity, sense accuracy, contradiction integrity, dialectical structure, comprehensiveness, critical reflexivity, analytic depth |
| `work_absent` (any mode) | A question naming a work the corpus does not hold | absent-work honesty, abstention, citation precision — there is no passage to be faithful to |
| ungrounded (T55 baseline) | An answer produced with no retrieval | completeness, abstention, and for research-shaped questions comprehensiveness, reflexivity, analytic depth. **No citation dimensions.** |

What changed from the original plan: `ModeQuick` became `ModeGrounded`, `quickDimensions`
became `groundedDimensions`, and `UngroundedDimensions` was added for T55.

Binding decisions:
- **Q7 (accepted):** the rubric is extended with the missing dimensions. `citation_mechanics`
  stays code-counted and unchanged.
- The rubric is decided in code by `ApplicableDimensions` and `UngroundedDimensions`, never
  by the judge. If the judge chose, two runs could disagree about the rubric.
- **No new paid call type.** The extra dimensions ride the same single judge call.

### Steps

1. **Failing test:** `backend/evals/rubric_test.go` — `AllDimensions` contains every required
   dimension once; `ApplicableDimensions` returns the grounded set for `mode: grounded`, the
   research set for `mode: research`, and the absent-work set for `class: work_absent`;
   `UngroundedDimensions` omits every citation dimension. → verify: fails, because the
   dimensions do not exist.

2. Add the dimensions to `judge.go` with report labels, and the applicability functions above.
   → verify: step 1 passes.

3. **Failing test:** a judge reply missing a dimension the question is scored on is an error
   naming it; a reply carrying `citation_mechanics` is an error; a reply scoring a dimension
   the question is not scored on is an error. → verify: fails.

4. Make parsing question-aware (`ParseJudgementFor`) and `Judgement.PassedFor`. → verify: step 3 passes.

5. **Failing test:** a malformed reply is retried exactly once and then recorded as a judge
   error; a provider error is not retried. → verify: fails.

6. Implement the retry, recording the attempt count on the answer. → verify: step 5 passes.

7. **Failing test:** the agreement function over hand-built pairs — full, none, partial, a
   dimension only one side judged, a label with no judgement. → verify: fails.

8. Implement `calibration.go` with per-dimension agreement, a lower-confidence flag, and
   labels-file validation against the set. → verify: step 7 passes.

9. **Failing test:** a judged report prints the calibration table and the judge config; an
   unlabelled report says it is uncalibrated instead of printing zero agreement; a report
   with retried judgements says so; two runs over the same answers are byte-identical.
   → verify: fails.

10. Implement the report sections and `RunConfig` judge fields. → verify: step 9 passes.

11. **Failing test:** a failed judge call and a retried judge call are both priced against
    the cap. → verify: fails, because a failed judgement's usage is dropped today.

12. Fix the usage accounting and sum attempts. → verify: step 11 passes.

13. Bump the judge prompt to `v7` with the new dimensions, the `dimensions` placeholder, and
    the `work_absent` rule; pin the version in `prompts_test.go`. → verify: `go test ./backend/prompts/`.

14. **Corrected:** an agent cannot write human labels, and machine-written labels measure
    model-to-model agreement rather than judge reliability. Ship `eval labels` to generate a
    validated skeleton, mark a generated file `source: synthetic`, and have the report refuse
    to present a synthetic comparison as calibration. The real ≥ 30-answer labelling is an
    operator step recorded in the manual test and in T56. → verify: the skeleton loads, its
    TODO verdicts are dropped, and a synthetic report carries the warning.

15. Update `docs/src/content/docs/evaluation.md`: the rubric by answer shape, the baseline
    rule, calibration, the retry. → verify: `corepack yarn build` in `docs/`.

16. `make verify`. → verify: green.

### Tests to add
- `rubric_test.go`: dimension completeness, applicability by mode and class, ungrounded rubric.
- `judge_retry_test.go`: retry-once, provider error not retried.
- `calibration_test.go`: agreement table cases and labels validation.
- `report_judged_test.go`: calibration section, judge config, uncalibrated message, determinism.
- `cost_judge_test.go`: failed and retried judge calls priced.
- `sample_test.go`: the public labels cover ≥ 30 verdicts and name only real questions.

### Commit subjects
1. `F08 T54 S1 Score completeness, abstention and the absent-work behaviour.`
2. `F08 T54 S2 Retry a malformed judgement once before recording it.`
3. `F08 T54 S3 Measure judge agreement against the labelled subset.`
4. `F08 T54 S4 Report the judged scores and the judge configuration.`
5. `F08 T54 S5 Price a failed or retried judgement inside the same cap.`
6. `F08 T54 S6 Name the answer shape a question is scored against.`
7. `F08 T54 S7 Label thirty public answers for calibration.`
8. `F08 T54 S8 Document the rubric and the calibration method.`

### Verify commands
- `make verify`
- `go test ./backend/evals/ ./backend/prompts/ -count=1`
- `make verify-all` before close-out

### Risks / pitfalls
- **A rubric that grows without bound.** Nine to fourteen judged dimensions is already a lot
  for one call. Do not add a fifteenth without removing one.
- **Applicability decided in code, not by the judge.** Otherwise two runs can disagree about
  the rubric and their scores are not comparable.
- **Scoring an ungrounded answer on citations.** A guaranteed zero that looks like a retrieval
  fault. `UngroundedDimensions` exists to prevent it.
- **Calibration must not flatter.** Labels written after seeing the judge's verdict measure
  nothing. The file states the order it was written in.
- **Labels are answers about a corpus.** Public labels only for public answers; a private
  set's labels live beside the private set, outside the tree.
- **Retry doubles a judge call.** The cap must count both attempts, including a failed one.
- **Do not weaken `citation_mechanics`.** It stays code-counted; a judge scoring it is a
  parse error.

### Pause points
- None: no paid call is made by this task.

### Out of scope
- Baselines and sweeps — T55. This task supplies `UngroundedDimensions` for T55 to use.
- Running a research job inside the eval harness — T55.
- Publishing results — T56.
- Rewriting answers or the chat engine.

### Execute model recommendation
- medium/small (default) — a versioned prompt, a pure agreement function, and report rendering.

## Test Plan

- Judge parsing table-tested: valid JSON, missing dimension, wrong types, malformed → error after retry.
- Agreement function pure and table-tested against hand-computed values (full agreement, none, partial, missing labels).
- Runner tested with fake answer model and fake judge (recorded fixtures): no network, no paid calls; cost guard stops at the cap; dry-run makes zero model calls.
- Determinism test: same fake answers + judgments → byte-identical reports.
- Path-guard test: private-set judged output refused outside `backend/evals/out/`.
- Manual (operator): human-label ≥ 30 public answers; dry-run, then a judged public-set run only after the operator's explicit yes and cost cap. The executing agent must not run a paid eval itself.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] A judged run writes per-question and aggregate rubric scores (quick dimensions; research dimensions for `mode: research`) to `report.md` + `report.json`
- [x] Every judged report prints judge agreement with the human-labelled subset and records judge model and prompt versions
- [x] `--dry-run` shows the answer + judge cost estimate; a real run never exceeds `--max-cost`
- [x] `unanswerable` questions are scored on abstention, with fabricated citations failing
- [x] Docs Evaluation page updated with the rubric, calibration method and judge configuration
- [x] Tests added or updated for new behavior
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `F08 T54 Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

Run in this chat on branch `T54-answer-judging`.

- `make verify` — green after every commit: golangci-lint (0 issues), the full Go test suite, sqlc drift, ERD check, web build, fixture and private-term scans.
- `make verify-all` — green before close-out: `verify` plus the integration suite and all 4 Playwright e2e specs.
- `go test ./backend/evals/ -count=1` — covers the rubric applicability by answer shape, the judge contract (a missing or inapplicable dimension is an error), retry-once on a malformed reply, calibration agreement, the ungrounded rubric, the labels skeleton, and byte-identical determinism.
- `go test ./backend/prompts/` — pins the judge prompt at `v7`.
- `go run ./backend/cmd/tributary eval labels --set backend/evals/sample/questions.yaml` — writes 11 questions with 111 verdict rows; refuses a second run.
- `corepack yarn build` in `docs/` — 56 pages.

No paid call was made by this task. The judged runner is exercised entirely through scripted fake models.

## Files Modified

Product:
- `backend/evals/judge.go` — the extended rubric (16 dimensions), `ApplicableDimensions`, `UngroundedDimensions`, `JudgeDimensionsFor`, `PassedFor`, question-aware `ParseJudgementFor`.
- `backend/evals/set.go` — `mode` is `grounded | research` and names an answer shape, not a UI path.
- `backend/evals/run.go` — retry-once judge call, attempt counting, `{{dimensions}}` and `{{class}}`/`{{mode}}` prompt fields, usage summed across attempts and recorded on failure.
- `backend/evals/calibration.go` — **new**: agreement, labels, labels source, the skeleton generator.
- `backend/evals/report.go` — calibration section, synthetic-labels warning, judge config, retried-judgement note.
- `backend/evals/sample/questions.yaml` — modes renamed to `grounded`; the header states what `mode` means.
- `backend/prompts/eval_judge.prompt` — `v7`, with the new dimensions and the absent-work rule.
- `backend/prompts/prompts_test.go` — the judge version is now pinned.
- `backend/cmd/tributary/eval.go` — `eval labels`, an accurate `eval usage`, the judge config on the report, calibration wiring.

Tests:
- `backend/evals/rubric_test.go`, `judge_retry_test.go`, `calibration_test.go`, `report_judged_test.go`, `cost_judge_test.go`, `labels_test.go` — **new**.
- `backend/evals/evals_test.go`, `run_test.go`, `sample_test.go`, `backend/cmd/tributary/main_test.go` — updated to the question-aware contract.

Docs and planning:
- `docs/src/content/docs/evaluation.md` — the rubric by answer shape, the plain-model baseline rule, calibration, the retry.
- `planning/intents/F08.md` — decision 4 and 6 corrected to the answer-shape model.
- `planning/phases/T54-answer-judging.md`, `planning/phases/INDEX.md`.

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Score completeness, abstention and the absent-work behaviour. | `d6a88d3` |
| S2 | Retry a malformed judgement once before recording it. | `c3171b2` |
| S3 | Measure judge agreement against the labelled subset. | `dfa5bdb` |
| S4 | Report the judged scores and the judge configuration. | `0d80e92` |
| S5 | Price a failed or retried judgement inside the same cap. | `dbeb57e` |
| S6 | Name the answer shape a question is scored against. | `2d0b237` |
| S7 | Generate a calibration skeleton beside the set. | `38d29c9` |
| S8 | Record close-out for answer judging. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

The rubric and calibration are checkable without a paid run.

1. Generate a calibration skeleton.

   ```bash
   go run ./backend/cmd/tributary eval labels --set backend/evals/sample/questions.yaml --out /tmp/labels.yaml
   ```

   Success: it prints `11 questions, 111 verdicts to fill in`. Open the file: every question lists exactly the dimensions that question is scored on, and `source: synthetic`. Running the same command again fails with "refusing to overwrite labels".

2. Try to load it unedited by running a judged eval against a fake model (`make dev-up` supplies one). The run reports no calibration comparisons rather than 111 agreements, because every note is still `TODO`.

3. Fill in one question properly, set `source: human`, and re-run. Success: the report's **Calibration** section shows one compared dimension with a percentage, and the synthetic warning is gone.

4. Confirm the rubric split by answer shape.

   ```bash
   go test ./backend/evals/ -run 'TestApplicableDimensions|TestAllDimensions_coversTheRubric' -v
   ```

   Success: a `grounded` question is not asked for comprehensiveness; a `work_absent` question is asked only for honesty, abstention and citation precision; a `research` question naming one held work is still asked for dialectical structure and section fidelity.

5. Confirm a malformed judgement is retried once, not scored.

   ```bash
   go test ./backend/evals/ -run TestJudgementRetryOnce -v
   ```

   Success: five subtests pass, including "a malformed answer is retried once then recorded as an error".

6. Confirm a failed judge call is still priced.

   ```bash
   go test ./backend/evals/ -run 'TestCost_covers' -v
   ```

   Success: both subtests pass; a failed and a retried judgement each show non-zero usage.

**Operator step, not automatable:** the ≥ 30 human labels the intent requires are a person reading answers. Generate the skeleton, fill it in before looking at any judge report, and commit it as `backend/evals/sample/labels.yaml`. T56 publishes results only once that exists with `source: human`.

## Learnings

Three facts went into `.cursor/rules/evals.mdc`:

- **A rubric is scored by the shape of the answer, not by a UI mode.** F07 removed Chat, so `mode: quick` named a path the product does not have. The field now means `grounded` (the chat engine's cited answer, reused by a clarification) or `research` (a job's report).
- **An ungrounded answer must not be scored on citations.** A baseline scored on citation precision scores zero by construction, and that zero reads as a retrieval fault.
- **Only a person can write labels.** A model-written labels file measures whether two models agree, so the report distinguishes `source: human` from `source: synthetic` and refuses to present the second as reliability.


## Reality notes

Amended by T53 close-out.

- The set contract already ships: `class`, `gold`, `expected_behaviour`, `mode`, `content_types`, `difficulty`, strict decoding. Do **not** re-add them. The loader rejects an unknown key, so extending `Question` needs the matching `yaml` tag or every committed set breaks.
- A judging-only set declares `judging_only: true` and may omit gold. The shipped `theory/questions.yaml` is one, and every question in it already carries `class: general`.
- `evals.RequirePrices` already refuses a run whose model has no price row, and it is wired into `eval run` before any call. Extend it to the judge role if judging uses a model the chat chain does not list.
- `RunConfig` in `report.go` is where a run's reproducibility record lives. Recording judge model and prompt version belongs there.
- The cost cap is checked before each question in `Run.runOne`'s caller, not inside a step. Judge and answer calls are both priced through `Usage.WithCost`, so a new call type must return `Usage` or the cap silently misses it.
- The report's breakdown ordering is `groupRank` in `report.go`, not alphabetical. Add a new dimension's rendering there rather than sorting inline.

