# T26 — Reach the `work_absent` question path

**Status**: Done
**Feature**: F05
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T25
**Next**: T27
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

Path: an eval question about a work the corpus does not hold can be asked and scored on
its honesty rather than dropped or forced through the grounded path.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F05 intent | |
| 2026-12-19 | planned | Pending | Planned | plan recorded | |
| 2026-12-19 | started | Planned | InProgress | executing T26 | |
| 2026-12-19 | completed | InProgress | Done | all acceptance criteria met; verify green | |

## Requirements

- [x] The `work_absent` question path is reachable in the eval runner and scored on
      behaviour (`work_absent_honesty`, `abstention_correctness`).
- [x] A `work_absent` question declares `expected_behaviour` and needs no gold.
- [x] Unit tests cover the path with fakes; no paid call in any test.
- [x] `make verify` green.

## Verification

- `make verify` green on 2026-12-19: golangci-lint 0 issues, lint checks clean, `go test ./...` ok, web build ok, Go build ok.
- Definition of done: `planning/checklists/definition-of-done.md` applied.
- Security: not applicable — no untrusted input, auth, or secrets changed.
- Observability: `runResearchBaseline` admits `work_absent` questions; no paid call in tests.
- Docs: `docs/src/content/docs/evaluation.md` updated for the `Scorable` split.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F05 T26 S1 Record the execution plan for the work-absent question path. | afba0393 |
| S2 | V0B F05 T26 S2 Admit work-absent questions into the research eval arm. | 47648ab7 |
| S3 | V0B F05 T26 S3 Document the work-absent eval path and close out. | — |

## Learnings

- `Question.Answerable()` is the retrieval/gold predicate (false for `ClassWorkAbsent` so recall never divides by a goldless denominator). Judged arms needed a separate `Question.Scorable()` (`Answerable() || Class == ClassWorkAbsent`) rather than widening `Answerable`.
- `runResearchBaseline` and `comparableQuestions` now use `Scorable()`, so `absent-work-refusal` starts a research job and is scored on `work_absent_honesty` and `abstention_correctness` instead of being skipped with an "not answerable" note.

## Files Modified

- `backend/evals/set.go`
- `backend/evals/set_contract_test.go`
- `backend/evals/run_test.go`
- `backend/cli/eval.go`
- `backend/cli/eval_spend_test.go`
- `docs/src/content/docs/evaluation.md`
- `planning/v0-beta/phases/F05/T26-work-absent-path.md`
- `planning/v0-beta/phases/INDEX.md`

## Notes

- Absorbed from `FUTURE.md` (old F08: `work_absent` question path).
- `backend/evals/set.go` and `backend/evals/judge.go` already define the class and
  dimensions; find what blocks the path end to end.
- Reality check 2026-12-19: `Question.Answerable()` is `q.Class != ClassWorkAbsent &&
  q.Kind != KindUnanswerable`. `runResearchBaseline` in `backend/cli/eval.go` skips every
  question where `!q.Answerable()`, so `absent-work-refusal` (`class: work_absent`,
  `mode: research`) is dropped before a job starts and the report never scores it.
  `comparableQuestions` also uses `q.Answerable()`, undercounting the research matrix.
  The judged runner `evals.Runner.Run` does not gate on `Answerable()` (it runs whatever
  the set holds), and `judge.go`/`eval_judge.prompt` already support
  `work_absent_honesty` and `abstention_correctness` and substitute
  `{{expected_behaviour}}`. `set.go` already validates `expected_behaviour` and waives gold
  for `work_absent`. `docs/src/content/docs/evaluation.md` currently says "9 of 11" and
  explains that `absent-work-refusal` is never asked.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-19
**Codebase snapshot:** F05 T25 complete at `664599e6`; `Question.Answerable()` excludes
`ClassWorkAbsent`; `runResearchBaseline` gates on `q.Answerable()`; judged arms score
`work_absent_honesty`/`abstention_correctness` already.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F05 (stage-local id)
**Task:** T26
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- Goal: an eval question whose class is `work_absent` (e.g. `absent-work-refusal`, mode
  `research`) must reach the answering arm and be judged on its honesty and abstention,
  while retrieval metrics still exclude it because it has no gold to find.
- Key files:
  - `backend/evals/set.go` — add `Question.Scorable()` (`return q.Answerable() || q.Class
    == ClassWorkAbsent`) and document that `Answerable` is the retrieval/gold predicate.
  - `backend/cli/eval.go` — `runResearchBaseline` uses `q.Scorable()` in its gate and the
    skip-note wording (`class %q cannot be scored`); `comparableQuestions` counts
    `q.Scorable()`.
  - `backend/evals/set_contract_test.go` — `Scorable` vs `Answerable` for `work_absent` and
    answerable questions.
  - `backend/cli/eval_research_test.go` — `runResearchBaseline` admits a `work_absent`
    research question (starts a job rather than emitting a skipped-unanswerable note),
    using the existing `stubSpendDriver`; `comparableQuestions` counts a `work_absent`
    question.
  - `backend/evals/run_test.go` — `Runner.Run` scores a `work_absent` question on
    `work_absent_honesty` and `abstention_correctness` with the existing scripted fakes.
  - `docs/src/content/docs/evaluation.md` — update the "Why 9 of 11" explanation (the
    sample set has 12 questions; `absent-work-refusal` is now admitted by judged arms and
    scored on honesty/abstention; `absent-publisher-correspondence` is the remaining
    unanswerable question that judged arms still handle on behaviour unless explicitly
    filtered; keep the wording accurate to the code and do not claim a paid run happened).
- Invariants: no paid API in tests or lint; `Answerable()` stays false for
  `ClassWorkAbsent` so `metrics.go`/`retrieval.go` keep excluding it from recall; no private
  corpus names; keep `Report` output deterministic; `make verify` green.

### Binding choices
- **Separate scoring from retrieval.** Add `Question.Scorable()` =
  `q.Answerable() || q.Class == ClassWorkAbsent`. Retrieval metrics keep using
  `Answerable()`, judged/research arms use `Scorable()`. This avoids widening `Answerable`
  and dividing retrieval recall by a goldless question.
- **The research gate admits `work_absent`.** `runResearchBaseline` checks
  `!q.Scorable() || q.Mode != evals.ModeResearch`; a `work_absent` research question is
  started, approved, driven and judged. The skip note for a non-scorable class says the
  class cannot be scored rather than "not answerable" (inaccurate for work_absent).
- **Matrix sizing matches the gate.** `comparableQuestions` counts `q.Scorable()` so the
  printed matrix estimate includes work_absent questions the research arm will run.
- **No product-path hard refusal change in this task.** The criterion "refuse at the
  checkpoint" is already represented in the product plan payload (`InCorpus: false`) and
  the judge prompt; T26 is the evaluation-instrument fix (reachable + judged). Do not
  redesign `Service.Approve` here.

### Steps
1. **Failing tests first.** Add to `backend/evals/set_contract_test.go`:
   `TestQuestion_ScorableAdmitsWorkAbsent` — a `ClassWorkAbsent` question has
   `Answerable() == false` and `Scorable() == true`; an answerable question has both true.
   Add to `backend/evals/run_test.go`:
   `TestRunner_scoresWorkAbsentOnHonestyAndAbstention` — a one-question set with
   `ClassWorkAbsent`, `ModeResearch`, `ExpectedBehaviour: BehaviourRefuse`; default harness
   fakes reply with a refusal answer; assert `ans.Err == ""`, verdicts include
   `work_absent_honesty` and `abstention_correctness`, and `ans.Judgement.PassedFor(q)` is
   true. Add to `backend/cli/eval_research_test.go`:
   `TestRunResearchBaseline_admitsWorkAbsent` — set with one `work_absent` research
   question and `stubSpendDriver{states: []string{"failed"}, spend: 0.0}`; assert
   `runResearchBaseline` returns no error, `d.starts == 1`, and no note contains
   "not answerable" for that question; and
   `TestComparableQuestions_countsWorkAbsent` — a set with one answerable and one
   `work_absent` question counts 2.
   → verify: all new tests fail before the production edit (`Scorable` missing; start count
   0 because the gate skips).
2. Add `Question.Scorable()` in `backend/evals/set.go`; update the `runResearchBaseline`
   gate and note text, and `comparableQuestions`, in `backend/cli/eval.go`.
   → verify: step 1 tests pass; existing eval/cli tests still pass.
3. Update `docs/src/content/docs/evaluation.md` so the "Why 9 of 11" section no longer
   claims `absent-work-refusal` is never asked; state that judged arms admit
   `work_absent` questions and score them on absent-work honesty and abstention, and that
   the remaining unanswerable question is still judged on behaviour. Also update the
   class-table line if it still says no run asks it.
   → verify: `make verify`.
4. Close out: mark the three Requirements boxes `[x]`, fill Verification/Commits/Learnings
   in this task file, mark `T26` `✅` in `planning/v0-beta/phases/INDEX.md`.
   → verify: `make verify`.

### Tests to add
- `TestQuestion_ScorableAdmitsWorkAbsent` (`backend/evals/set_contract_test.go`).
- `TestRunner_scoresWorkAbsentOnHonestyAndAbstention` (`backend/evals/run_test.go`).
- `TestRunResearchBaseline_admitsWorkAbsent` (`backend/cli/eval_research_test.go`).
- `TestComparableQuestions_countsWorkAbsent` (`backend/cli/eval_research_test.go`).

### Commit subjects
1. `V0B F05 T26 S1 Record the execution plan for the work-absent question path.`
2. `V0B F05 T26 S2 Admit work-absent questions into the research eval arm.`
3. `V0B F05 T26 S3 Document the work-absent eval path and close out.`

### Verify commands
- `make verify`

### Risks / pitfalls
- Do not change `Answerable()`; retrieval metrics (`metrics.go`, `retrieval.go`) rely on it
  being false for `ClassWorkAbsent`.
- The scripted research driver in `eval_spend_test.go` (`stubSpendDriver`) returns
  `states: ["failed"]` with `step` advancing; assert `d.starts` rather than `done` so the
  test does not need a report row.
- The harness answer text must satisfy the citation-mechanics check only if scored; for
  `work_absent`, `ApplicableDimensions` is `[work_absent_honesty, abstention_correctness,
  citation_precision]` plus `MechanicsVerdict` appended in `JudgeAnswerWith`; ensure the
  fake judge JSON covers `MainJudgeDimensionsFor(q)` (and check what `Judgement.PassedFor`
  expects).
- No paid API calls; no database in unit tests.

### Pause points
- none

### Out of scope
- Changing product research `Service.Approve` to hard-refuse unheld works.
- Changing the sample question set or adding gold to `work_absent` questions.
- Running a paid eval against the home corpus.
