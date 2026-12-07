# T54 — Answer judging

**Status**: Planned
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

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-07
**Codebase snapshot:** `be678c9` on `T54-answer-judging`; `make verify-all` green at T53 close.
**Feature:** F08
**Execute model:** medium/small (default) — prompt work plus pure aggregation.
**Behavior change:** yes
**Irreversible:** no (no paid call in this task)

### Context for executor

T53 shipped retrieval scoring. Judging already exists from before the task system and scores **eight** dimensions. The intent requires nine judged concepts that the current rubric partly lacks, and it requires calibration, which does not exist at all.

What is missing, concretely:

| Intent requirement | Now |
| --- | --- |
| Quick-mode completeness against `notes` | absent — no dimension compares the answer to the notes' required claims |
| Quick-mode citation precision | absent — faithfulness is per-claim, not per-citation |
| Quick-mode attribution correctness | partly `citation_scholarship` |
| Abstention correctness for `unanswerable` | ad hoc: the prompt says an abstention passes for kind `unanswerable` and fails every other dimension otherwise. There is no scored dimension, so the report cannot show it |
| Research comprehensiveness | absent |
| Research terminological precision | `sense_accuracy` covers it |
| Research critical reflexivity | absent |
| Five dialectical dimensions | present |
| `work_absent` honesty | absent — nothing scores the three acceptable behaviours, and the Class B criterion (refuse) is unenforced |
| Secondary-attribution hard fail | partly `citation_scholarship`, but no class-aware hard fail |
| Calibration against human labels, ≥30 answers, agreement printed | absent |
| Judge output JSON validated, retried once, recorded as an error | validated; **no retry** — a malformed judgement fails the question on first attempt |
| Judge prompt versioned | present (`v6`) |
| Cost cap covers answer + judge | present, priced per call |
| Determinism | report writer is deterministic; no judged-run determinism test |

Binding decisions:
- **Q7 (accepted):** extend the rubric with the missing dimensions. Completeness, citation precision, abstention correctness, comprehensiveness, reflexivity and `work_absent_honesty` are judged. `citation_mechanics` stays code-counted and unchanged.
- The rubric is scored for **every class**, not only `general`. The judge decides applicability from the class and the question, never from an assumption that `general` means the research one.
- **No new paid API call type.** The judge is one call per answer as today; the extra dimensions ride the same call, so the cost model does not change.

### Steps

1. **Failing test:** `backend/evals/judge_test.go` — `ParseJudgement` accepts a judgement carrying the new dimensions and rejects one that omits any of them; `AllDimensions` contains every required dimension exactly once; a `work_absent` question's judgement must carry `work_absent_honesty`. → verify: fails, because the dimensions do not exist.

2. Add the dimensions to `judge.go` with report labels, in the intent's order, and update `JudgeDimensions`. Add `ApplicableDimensions(q Question) []Dimension` returning the dimensions a given question is scored on: the quick set for `mode: quick`, the research set for `mode: research`, and `work_absent_honesty` only for `class: work_absent`. → verify: step 1 passes.

3. **Failing test:** `backend/evals/judge_test.go` — a judge reply wrapped in a code fence parses (it already does); a reply with one dimension missing is retried exactly once and, if still invalid, recorded as an error whose message names the missing dimension; a reply that is valid on the retry is accepted and the retry is counted. → verify: fails, because there is no retry.

4. Implement the single retry in `run.go`'s judge call: retry once on a parse error, never on a provider error (a provider error is already the chain's to fall over). Record the attempt count on the answer so the report can show it. → verify: step 3 passes.

5. **Failing test:** `backend/evals/calibration_test.go` — pure table test for an agreement function: full agreement, none, partial, a label missing for an answer, a judgement missing for a label. Agreement is per dimension, and the aggregate is reported alongside a count of how many answers were labelled. → verify: fails.

6. Implement `calibration.go`: read a labels file beside the set (`labels.yaml`, same directory, optional), score agreement per dimension, and expose it for the report. A labels file that names a question the set does not contain, or a dimension that is not scored, is a load error. → verify: step 5 passes.

7. **Failing test:** `backend/evals/report_judged_test.go` — a report with judgements and calibration prints, per dimension, the pass rate and the agreement; it records the judge model, provider, role and prompt version in `RunConfig`; a report with no labels prints that calibration is absent rather than showing zero agreement. Determinism: two runs over the same answers and judgements produce identical bytes. → verify: fails.

8. Implement the report sections and extend `RunConfig` with judge fields. → verify: step 7 passes.

9. **Failing test:** the cost cap covers answer **and** judge calls, including a retried judge call. A run whose cap is reached after the answer but before the judge marks the question skipped, not half-scored. → verify: fails.

10. Fix the cap accounting so a judge call that happens after a retry is still priced and the question is recorded honestly. → verify: step 9 passes.

11. Extend the CLI: `--labels PATH` (default: the set's directory `labels.yaml` when present), and dry-run reports the judge model and how many questions will be judged. → verify: a CLI test asserts the dry-run line and the labels path resolution.

12. Update the judge prompt to `v7`: add the new dimensions with failure descriptions, state that `mode` and `class` arrive in the prompt, and state the `work_absent` rule (a confident answer about an unheld work is a hard fail; naming the work and declining passes). → verify: `go test ./backend/prompts/` still pins the version and the new one is asserted.

13. Write a human-labelled subset of ≥ 30 verdicts for the public set (labels for the public answers). This is operator judgement data, so it goes in `backend/evals/sample/labels.yaml` and is committed. → verify: the calibration loader test passes over it and `TestPublicSet` gains an assertion that labels cover enough answers.

14. Update `docs/src/content/docs/evaluation.md`: the new dimensions, the calibration method, the judge configuration and the retry rule. → verify: `corepack yarn build` in `docs/`.

15. `make verify`. → verify: green.

### Tests to add
- `judge_test.go`: new dimensions, applicability by mode and class, retry-once behaviour, error naming the missing dimension.
- `calibration_test.go`: agreement table cases and labels-file validation.
- `report_judged_test.go`: judged report sections, judge config record, absent-calibration message, byte determinism.
- `run_test.go`: cap across answer + judge + retry.
- `sample_test.go`: the public labels cover ≥30 verdicts and name only questions the set has.
- CLI: `--labels` resolution and the dry-run judge line.

### Commit subjects
1. `F08 T54 S1 Score completeness, abstention and the absent-work behaviour.`
2. `F08 T54 S2 Retry a malformed judgement once before recording it.`
3. `F08 T54 S3 Measure judge agreement against the labelled subset.`
4. `F08 T54 S4 Report the judged scores and the judge configuration.`
5. `F08 T54 S5 Price a retried judgement inside the same cap.`
6. `F08 T54 S6 Label thirty public answers for calibration.`
7. `F08 T54 S7 Document the rubric and the calibration method.`

### Verify commands
- `make verify`
- `go test ./backend/evals/ -count=1`
- `make verify-all` before close-out

### Risks / pitfalls
- **A rubric that grows without bound.** Every dimension is a token cost and a chance for the judge to skip one. Nine to eleven judged dimensions is already a lot for one call; do not add a twelfth without removing one.
- **Applicability decided in code, not by the judge.** If the judge decides which dimensions apply, a report cannot compare two runs whose judge disagreed about the rubric. `ApplicableDimensions` is the single authority.
- **Calibration must not flatter.** Agreement over a set the same person labelled after seeing the judge's verdict is worthless. The labels must be written from the answer and the notes, before reading the judgement; the file gets a header saying so.
- **Labels are answers about a corpus.** Public labels only for public answers. A private set's labels live beside the private set, outside the tree.
- **Retry doubles a judge call on failure.** The cap must count it, or a run of malformed judgements overshoots by the number of questions.
- **Do not weaken `citation_mechanics`.** It stays code-counted; a judge scoring it is still a parse error.

### Pause points
- None: no paid call is made by this task. The labelled subset is human work written against the public set, and running a judged eval is T56's operator step.

### Out of scope
- Baselines and sweeps — T55.
- Research-mode answering inside the eval run. This task scores research-mode **dimensions**; running a research job per question is T55.
- Publishing results — T56.
- Rewriting answers or the chat engine.

### Execute model recommendation
- medium/small (default) — the work is a versioned prompt, a pure agreement function, and report rendering.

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

- [ ] A judged run writes per-question and aggregate rubric scores (quick dimensions; research dimensions for `mode: research`) to `report.md` + `report.json`
- [ ] Every judged report prints judge agreement with the human-labelled subset and records judge model and prompt versions
- [ ] `--dry-run` shows the answer + judge cost estimate; a real run never exceeds `--max-cost`
- [ ] `unanswerable` questions are scored on abstention, with fabricated citations failing
- [ ] Docs Evaluation page updated with the rubric, calibration method and judge configuration
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F08 T54 Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

*(Filled by `/task-2-execute`; re-confirmed by `/task-3-complete`)*

## Files Modified

*(Filled by `/task-2-execute`)*

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Score completeness, abstention and the absent-work behaviour. | `d6a88d3` |
| S2 | Retry a malformed judgement once before recording it. | `c3171b2` |
| S3 | Measure judge agreement against the labelled subset. | `dfa5bdb` |
| S4 | Report the judged scores and the judge configuration. | `0d80e92` |
| S5 | Price a failed or retried judgement inside the same cap. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

*(Filled by `/task-3-complete` — runnable commands and what to look for, or
`Nothing to test — <why>`)*

## Learnings

*(Filled by `/task-3-complete` / dialectic — link rule entries)*

## Reality notes

Amended by T53 close-out.

- The set contract already ships: `class`, `gold`, `expected_behaviour`, `mode`, `content_types`, `difficulty`, strict decoding. Do **not** re-add them. The loader rejects an unknown key, so extending `Question` needs the matching `yaml` tag or every committed set breaks.
- A judging-only set declares `judging_only: true` and may omit gold. The shipped `theory/questions.yaml` is one, and every question in it already carries `class: general`.
- `evals.RequirePrices` already refuses a run whose model has no price row, and it is wired into `eval run` before any call. Extend it to the judge role if judging uses a model the chat chain does not list.
- `RunConfig` in `report.go` is where a run's reproducibility record lives. Recording judge model and prompt version belongs there.
- The cost cap is checked before each question in `Run.runOne`'s caller, not inside a step. Judge and answer calls are both priced through `Usage.WithCost`, so a new call type must return `Usage` or the cap silently misses it.
- The report's breakdown ordering is `groupRank` in `report.go`, not alphabetical. Add a new dimension's rendering there rather than sorting inline.

