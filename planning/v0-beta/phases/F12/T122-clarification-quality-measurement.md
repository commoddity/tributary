# T122 — Measure clarification quality at the chosen budget

**Status**: Planned
**Feature**: F12
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T121
**Next**: T123
**Layer**: L6
**Behavior change**: no
**Irreversible**: no

## Description

Path: a capped paired measurement on the operator's restored corpus shows whether a
clarification that reads every cited passage keeps answer quality high. The arms are
the budget and the unit T121 made selectable, run over the same questions and the
same judge, with the spend of each arm recorded. The result decides two things that
are still Open: whether `chat.context_budget_tokens` changes, and which disagreement
shape T123 settles on.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-28 | created | — | Pending | stub from F12 Open items 1 and 2; the measurement that settles both | |
| 2026-12-31 | planned | Pending | Planned | reality check: the clarification baseline already reads cited chunks and judges with the shared judge; this task adds the unit/budget arm switch, then runs the capped measurement | agent |

## Requirements

- [ ] The measurement states its cap before it runs, records the spend it used, and
      runs against a full restore of the production database chosen from the
      gitignored `.env.evals`; the eval target refuses a database with no documents.
- [ ] Arms are the same questions and the same judge, differing only in the budget
      and the unit T121 made selectable. Results report judged quality and per-method
      spend side by side, with the meter named.
- [ ] The result is written into T124's proof, including a flat or negative finding.
      A finding that a larger budget does not help is a valid result and is recorded
      as the reason the default stays where it is.
- [ ] The disagreement-shape decision is carried into T123: the measurement records
      which shape the paired runs used, so the choice T123 makes is the one that was
      measured rather than a separate guess.
- [ ] No code change is required by this task beyond what T121 exposes; if the
      measurement needs a flag, it is a documented operator flag, not a new default.

## Verification

- The recorded measurement exists under a gitignored eval path, with its cap, spend,
  arms and result.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `evals.mdc` and `private-material.mdc`. Question sets and bundles live under
  gitignored paths; tracked files never name the corpus.
- `tributary-cli eval compare` is not a paired A/B comparison (F12 Open item, already
  recorded); use the operator script T98 permits or extend it.
- This is the task that makes T123's choice measured rather than asserted.

## Commits

| S | Subject | SHA |
| --- | --- | --- |
| 1 | Record the clarification measurement plan. | 7c15b01d |
| 2 | Let an operator choose the clarification unit and budget. | — |

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-31
**Codebase snapshot:** `v0.11.1` (`82583dba`), T121 merged into the working branch
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F12
**Task:** T122
**Behavior change:** no (a measurement, plus one operator flag it needs)
**Irreversible:** no, but **paid** — the cap is stated before the run and the spend is recorded

### Context for executor

The clarification baseline already exists and already reads the report's cited
chunks. `runClarificationBaseline` (`backend/cli/eval.go` ~line 830) builds a
`clarify.Engine`, sets `engine.Budget` from `cfg.ChatContextBudgetTokens` and
`cfg.ChatMinPassages`, wires `engine.ChunkTexts` from the store, answers each
question from its report, and judges the answer with the same judge every arm
shares. It is reachable today:

```bash
tributary-cli eval regression --set <set.yaml> --baselines clarification --max-cost <cap>
```

What is missing is the arm switch. The budget arm is config-driven
(`--config` with a different `chat.context_budget_tokens`), but the **unit** arm
has no operator control: `assembleBudgeted` decides body-vs-section by whether
`Gather` supplied a body, and there is no way to ask for the section arm from
outside. T121 recorded the unit; this task makes it selectable, runs the
measurement, and records the result.

The two arms:

| Arm | Budget | Unit |
| --- | --- | --- |
| A (today) | `chat.context_budget_tokens` as configured (16,000) | chunk body |
| B (proposed) | a larger budget, decided by this run | chunk body |

A third, exploratory arm C reads the same budget as B but supplies parent
sections. It answers "would expansion have been better after all", which is the
question the older whole-corpus measurement appeared to settle and did not.

Key files: `backend/cli/eval.go` (`runClarificationBaseline`),
`backend/clarify/engine.go`, `backend/clarify/retrieve.go`, `backend/cli/cmd_eval.go`.

Invariants: no test calls a paid API. The measurement is a manual, capped operator
run; its artefacts live under a gitignored path and no corpus name reaches a
tracked file (`private-material.mdc`, `evals.mdc`). `chat.context_budget_tokens`
does not change in this task unless the measurement supports it, and the change
lands with T123 or as its own follow-up — not here.

### Steps

1. Add an operator flag to the regression command in `backend/cli/cmd_eval.go`:
   `--clarify-unit chunk|section` (default `chunk`) and `--clarify-budget-tokens N`
   (default 0, meaning "use the config"). Pass them into the eval options.
   → verify: `tributary-cli eval regression --help` lists both flags.

2. Thread them to `runClarificationBaseline`: when `clarify-budget-tokens > 0`,
   override `engine.Budget.Tokens`; when `clarify-unit` is `section`, set a new
   `clarify.Engine.ForceUnit` field that `assembleBudgeted` honours by expanding
   the cited chunk instead of using its body.
   → verify: a unit test asserts `ForceUnit: SelectionUnitSection` produces
   `Selection.Unit == section` and a `Passage.Truncated` window when the section
   exceeds the allowance.

3. Write the failing test first for step 2, in `backend/clarify/retrieve_test.go`:
   `TestClarifyForcedSectionUnitExpandsTheCitedChunk`. With `ChunkTexts` wired and
   `ForceUnit` set to `section`, the supplied passage must be the expanded section,
   not the chunk body, and `Selection.Unit` must be `section`.
   → verify: the test fails before `ForceUnit` exists.

4. State the cap, run the measurement on the restored corpus, and record it. The
   cap is **$5.00** (confirmed by the operator for this run). Artefacts go under
   the gitignored eval path. The run must:
   - choose a set whose questions produce reports with enough citations to exceed
     a 16,000-token budget (the reduction must actually bite);
   - run arm A and arm B over the same questions and the same judge;
   - record per-arm spend from the usage ledger, and the judged dimensions side by
     side;
   - report the result even when it is flat or negative.
   → verify: a recorded artefact names the cap, the spend, both arms' budgets, the
   judged dimensions, and the question set used.

5. Decide from the measurement: does `chat.context_budget_tokens` move? Record the
   decision and its evidence in this task file and carry the disagreement-shape
   observation forward to T123.
   → verify: the task file states the decision and the number behind it.

### Tests to add

- `backend/clarify/retrieve_test.go`: `TestClarifyForcedSectionUnitExpandsTheCitedChunk`
- `backend/cli/cmd_eval_test.go` (or the existing eval flag test): both new flags
  parse and default correctly.

### Commit subjects

1. `V0B F12 T122 S1 Record the clarification measurement plan.`
2. `V0B F12 T122 S2 Let an operator choose the clarification unit and budget.`
3. `V0B F12 T122 S3 Record the capped clarification measurement and its decision.`
4. `V0B F12 T122 S4 Record close-out for the clarification measurement.`

### Verify commands

- `make verify`
- `make verify-all` before the pull request (Docker required)

### Risks / pitfalls

- The measurement is only meaningful if the reduction bites. A set whose reports
  cite ten short chunks fits in 16,000 tokens and both arms will tie. Choose
  questions whose reports cite enough passages that arm A omits some, and say how
  many were omitted.
- Run-to-run judge variance is large enough to swamp a small difference. If the
  arms land within variance, the honest result is "no measurable difference" and
  the default stays. That is a valid finding, not a failure.
- Do not name the corpus, a work, or a question in any tracked file. The artefact
  stays gitignored; the task file states the shape of the result, never its content.
- `--max-cost` bounds each arm separately in the current runner. Confirm the
  behaviour before running and state the total cap you are willing to spend, not
  twice the per-arm figure.

### Pause points

- **The paid run itself.** The cap is $5.00 and is confirmed. If the projected spend
  exceeds it before the run completes, stop and report rather than continuing.

### Out of scope

- Changing `chat.context_budget_tokens` in the template (T123 or a follow-up, once
  the measurement says so).
- The clarify prompt and the disagreement shape (T123).
- Any vocabulary work.
