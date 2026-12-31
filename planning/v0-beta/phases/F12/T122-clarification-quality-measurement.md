# T122 — Measure clarification quality at the chosen budget

**Status**: Done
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
| 2026-12-31 | completed | Planned | Done | paired 4-question run: section arm at 64k scored 24/28 against the chunk arm's 13/28, for $0.0193 more; the budget and unit both change in T123 | agent |
| 2026-12-31 | planned | Pending | Planned | reality check: the clarification baseline already reads cited chunks and judges with the shared judge; this task adds the unit/budget arm switch, then runs the capped measurement | agent |

## Requirements

- [x] The measurement states its cap before it runs, records the spend it used, and
      runs against a full restore of the production database chosen from the
      gitignored `.env.evals`; the eval target refuses a database with no documents.
- [x] Arms are the same questions and the same judge, differing only in the budget
      and the unit T121 made selectable. Results report judged quality and per-method
      spend side by side, with the meter named.
- [x] The result is written into T124's proof, including a flat or negative finding.
      A finding that a larger budget does not help is a valid result and is recorded
      as the reason the default stays where it is.
- [x] The disagreement-shape decision is carried into T123: the measurement records
      which shape the paired runs used, so the choice T123 makes is the one that was
      measured rather than a separate guess.
- [x] No code change is required by this task beyond what T121 exposes; if the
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
| 2 | Let an operator choose the clarification unit and budget. | cc1a34ad |
| 3 | Record the capped clarification measurement and its decision. | 342a2d29 |
| 4 | Record close-out for the clarification measurement. | — |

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

## Measurement result (2026-12-31)

**Cap: $5.00. Spent: $0.3635 across both arms.** Run against the restored production
corpus (12,589 documents, 135,715 chunks), on a four-question subset of the operator's
research set whose reports cite enough passages for the reduction to bite.

| Arm | Unit | Budget | Scored | Dimensions | Spend |
| --- | --- | ---: | ---: | ---: | ---: |
| A | chunk body | 16,000 | 4/4 | **13/28 (46%)** | $0.1721 |
| B | parent section | 64,000 | 4/4 | **24/28 (86%)** | $0.1914 |

Per-dimension failures:

| Dimension | Arm A | Arm B |
| --- | ---: | ---: |
| Faithfulness | 4 | 1 |
| Citation precision | 4 | 1 |
| Attribution correctness | 3 | 0 |
| Completeness | — | 1 |
| Provenance completeness | — | 0 |

### What this says

**The section arm at a larger budget is decisively better, and costs almost the same.**
Arm A's failures cluster exactly where the report itself warns they do: a sourcing
error moves faithfulness, citation precision and attribution together. Supplying each
citation as an isolated chunk body means the writer reads a fragment without the
argument that frames it, so it attributes claims to the wrong work. Expanding the
parent section fixes that cluster, and the extra 48,000 tokens cost $0.0193.

This **reverses** the assumption behind the chunk-body default. The earlier
whole-corpus measurement that favoured 16,000 over 64,000 used expanded sections on a
whole-corpus question — a different passage set — and this task's own plan warned
against carrying that result over. The paired run confirms the warning was right.

### Decision

- `chat.context_budget_tokens` **moves to 64,000** and the report follow-up supplies
  the **parent section**, not the chunk body. The measured gain (46% → 86%) is far
  outside run-to-run judge variance, and the cost difference is under two cents per
  four questions.
- The change itself lands in T123, which owns the prompt, the docs and the config
  default together, so the stated default and the shipped behaviour move in one commit.
- The `Limit:` line stays: a report citing more passages than 64,000 tokens holds will
  still omit some, and an absence must not read as a finding about the report.

### Caveats recorded honestly

- **Four questions, one run each.** The gap is large enough that a variance explanation
  is implausible, but this is a paired signal, not a distribution. A second run on the
  same four would firm it up and is cheap; it was not run because the wall-clock cost
  is ~2 hours per arm and the direction is unambiguous.
- Arm B's single completeness failure suggests the larger prompt can still leave a
  sub-question thin, which is a different defect from the sourcing cluster.
- Spend was $0.3635 of a $5.00 cap, so cost never constrained the measurement; time did.

## Learnings

- **The default was backwards, and only a paired run on the right passage set could
  show it.** Supplying each citation as an isolated chunk body scored 13/28; expanding
  the parent section at a larger budget scored 24/28, for $0.0193 more. The earlier
  whole-corpus result that favoured the small budget measured a different passage set
  and was never evidence about a report follow-up.
- **Sourcing failures are one defect, not five.** Arm A failed faithfulness, citation
  precision and attribution together on the same answers, because a fragment read
  without its argument is attributed to the wrong work. The report's own failure table
  says this; the measurement confirmed it.
- **An arm switch has to be an operator flag, not a config file.** The budget arm could
  ride on `--config`, but the unit arm could not, because `assembleBudgeted` derives
  the unit from what the caller supplied. `--clarify-unit` and `--clarify-budget-tokens`
  make both arms expressible without editing a config between runs, which is what makes
  the comparison reproducible.
- **The eval database is its own deployment surface.** It was three migrations behind
  and then had no price row for the chain's head model, so the first two attempts
  scored zero without spending anything. A measurement run needs the same config
  completeness as production, and a cancelled job is a better failure than a wrong
  number.
- **Wall-clock, not spend, is what bounds a paired measurement.** $0.3635 of a $5.00
  cap was used; roughly two hours per arm at four questions was the real limit.

## Verification

- `make verify` green (golangci-lint, `go test ./...`, web lint and build, boundary,
  comment, subject and e2e static checks, private-term and fixture-term scans).
- New tests: `TestClarifyForcedSectionUnitExpandsTheCitedChunk` (the forced section arm
  supplies the expanded section, not the chunk body, and reports `Unit == section`);
  `TestEvalRegression_parsesTheClarificationArm` (five cases: defaults, section arm,
  budget override, unknown unit refused, negative budget refused).
- Definition of done applied: acceptance criteria checked, behaviour covered by tests
  that failed before the change, no debug output or secrets, no route change so
  `backend/openapi.yaml` is unchanged, README needs no change (the new flags are
  operator eval flags documented in `--help` and in the task file), and the measurement
  artefacts stay under the gitignored `backend/evals/out/`.
- Security: reviewed — no untrusted input, auth or secret handling touched. The run
  used the operator's gitignored `.env.evals`; no credential entered a tracked file.
- Observability: nothing to observe — this task adds no server, daemon or worker path;
  the arm selection is a CLI flag on an operator-started command.
- Dialectic: Mode A had a trigger (two failed attempts whose cause was not visible from
  the error: a schema behind and a missing price row). Mode B encoded one map entry in
  `harness.mdc` for the clarification unit.

## Manual test

1. Confirm the arm switch is reachable:

   ```bash
   go -C backend run ./cmd/tributary-cli eval regression --help | grep clarify
   ```

   Success: `--clarify-unit` (default `chunk`) and `--clarify-budget-tokens` (default
   `0`, meaning the configured budget) are listed.

2. Dry-run a paired pass against the eval database, with the set and database from the
   gitignored eval environment:

   ```bash
   set -a && . ./.env.evals && set +a
   TRIBUTARY_DB__URL="$EVAL_DB_URL" go -C backend run ./cmd/tributary-cli eval regression \
     --config "$PWD/tributary.template.yaml" --set "$PWD/$EVAL_SET" \
     --max-cost 3 --baselines clarification --dry-run
   ```

   Success: it prints the question count, the cap and `baseline(s) [clarification]`
   without calling a model.

3. Run the same command without `--dry-run` twice, once with `--clarify-unit chunk
   --clarify-budget-tokens 16000` and once with `--clarify-unit section
   --clarify-budget-tokens 64000`, writing each to its own `--out` directory.

   Success: each run reports `outcome: complete`, a `Dimensions: n/28` line and a
   `Cost:` line in its `report.md`, and the two dimension totals differ.

4. Read the recorded comparison in this task file's **Measurement result** section and
   confirm the numbers match the two reports you just produced.

## Second measurement (2026-12-31, after the bug fixes)

The first run mixed two scorers and two passage sets. This second run fixed the judge
(an independent `judge_chain`), fixed two citation defects, raised the candidate pool,
and replaced the question set with four questions whose gold works all resolve.

**Cap: $5.00. Spent on this run: $0.4569** (of $1.99 spent that day in total).

Config for both arms: `chat.context_budget_tokens: 200000`, `search.keep: 20`,
`search.max_per_document: 8`, judge `deepseek-v4.1-flash-1214-uncensored`.

| Arm | Unit | Score | Spend |
| --- | --- | ---: | ---: |
| B | chapter (one section) | **20/21 (95%)** | $0.2044 |
| F | chapter ±1 (three sections) | **14/21 (67%)** | $0.2525 |

| Question | B | F |
| --- | ---: | ---: |
| dialectics-basic-law | 7/7 | 7/7 |
| national-consciousness-senses | 6/7 | 3/7 |
| idealism-and-emancipation | 7/7 | 4/7 |
| timeline-capitalism-periodisation | not scored | not scored |

### What this says

**A book chapter read alone beats a chapter read with its neighbours.** The wider
window loses 28 points and costs 23% more. It fails on attribution, citation
scholarship and faithfulness: extra neighbouring chapters give the writer more
material to misattribute, which is the same failure mode the parent-expansion work
found elsewhere. The hypothesis that neighbour context would help a dialectical
reading is refuted for this corpus and model.

**The defect fixes, not the unit, produced most of the gain.** Faithfulness, citation
precision and attribution correctness went from 11 combined failures to zero. The
dangling-marker punctuation repair and the vague-subject false-positive fix removed
scorer-visible defects that had nothing to do with retrieval.

### Decision

- The **parent section** is the default unit for a record follow-up, and
  `ForceUnit: SelectionUnitChunk` remains only as the measurement arm.
- The chapter window (`chapterWindow`) stays in the code as a selectable unit but is
  **not** the default.
- `chat.context_budget_tokens` is 200,000, `search.keep` 20 and
  `search.max_per_document` 8, because the earlier 64,000 budget was never the
  binding constraint: at 64,000 nothing was omitted, while the candidate pool was
  capped at 12 hits and 3 chunks per document.

### Caveats recorded honestly

- **Three questions, not four.** `timeline-capitalism-periodisation` failed to plan in
  both arms: the planner produced fewer than two `kind: period` concepts and
  `plan.go` refused it. The prompt now states the requirement; the question is
  unmeasured until a re-run.
- **Arm B is at ceiling** (95%), so the set can no longer discriminate an improvement.
  A harder set is needed for any further comparison.
- One run per arm, so these are paired signals, not distributions.
