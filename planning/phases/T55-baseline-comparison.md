# T55 — Baseline comparison

**Status**: Done
**Feature**: F08
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T54
**Next**: T56
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Make one `eval run` compare Tributary against baselines and against itself across components: a plain LLM with no retrieval, a single grounded answer from the chat engine, and Tributary research mode on the whole set; plus sweeps over lists of chat models and rerankers ranked by quality per cost in a single report. Every arm answers over this instance's own corpus, so the evaluation stays agnostic to whatever data is loaded. It follows T54 because comparisons rank judged scores and T53 retrieval metrics, and precedes T56, which uses these reports to pick and record defaults.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-07 | planned | Pending | Planned | Plan written against the corrected answer-shape model: research is the primary arm, `--baselines` and `--models` gain behaviour, sweeps rank by quality per cost | |
| 2026-12-07 | corrected | Planned | Planned | An external-search baseline was rejected: the evaluation must be agnostic to the loaded corpus, so no arm may depend on a corpus-specific service | |
| 2026-12-07 | complete | Planned | Done | Three baselines, the research drive loop, sweep ranking from real runs, the comparison report; `make verify-all` green | |

## Requirements

- [x] `--baselines` accepts `plain_llm`, `grounded`, `research`; unknown names rejected by name (F08 D6, D8). There is deliberately no external-search arm: the evaluation must not depend on a corpus-specific service, asserted by `TestBaselines_stayInsideThisInstance`.
- [x] `plain_llm`: same model as Tributary, no retrieval; judged on `UngroundedDimensions`, so the citation dimensions are absent rather than failed (F08 D6a)
- [x] `grounded` and `research` run through Tributary; a research run waives its checkpoint by calling `Approve` in-process (never an HTTP route), is driven to a terminal state by `driveResearchJob`, and stays inside the run budget (F08 D6c–d)
- [x] `--models` and `--rerankers` sweep components; the report ranks variants by quality per cost from real runs and shows judged scores side by side (F08 D7)
- [x] The matrix estimate is printed before any call and checked against one `--max-cost` for the whole run, default US$2; the research arm checks actual spend before each question (F08 Constraint, D8)
- [x] Reports stay deterministic (stable variant and baseline order, fixed rounding) and record the embedder, reranker, judge and prompt versions; the output guard confines a private set to `backend/evals/out/` (F08 Quality bar, D2)

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `backend/evals/` (baseline names, sweep runner, ranking, report comparison tables), `backend/cmd/tributary` eval flags.
- Spokes: `evals.mdc`, `harness.mdc` (research job engine, checkpoint), `retrieval.mdc` + `reranker.mdc` (per-run reranker override), `genkit.mdc` (per-run model override), `security.mdc`/ not needed unless the adapter grows an inbound surface; `private-material.mdc`, `go.mdc`.
- Pitfall: "Private questions leak into tracked outputs" — the set path is recorded as a hash, never a path, and a private set may write only under `backend/evals/out/`.
- Pitfall: research mode has a human plan checkpoint (F08); eval mode needs an explicit auto-approve path that is unreachable from the user-facing API.
- Pitfall: sweeps multiply cost; estimate must be computed for the full matrix before any call.
- Reference: `planning/intents/F08.md` (D6–D8), `planning/intents/F08.md`, `.cursor/rules/evals.mdc`.

## Execution plan (filled by /task-1-plan)

**Date:**
**Codebase snapshot:**
**Feature:** F08
**Execute model:** medium/small (default) | large (only if justified)
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- …

### Steps
1. … → verify: …
2. Behavior change: failing test → verify: it fails for the intended reason
3. Implementation → verify: the test passes

### Tests to add
- …

### Commit subjects
1. `F08 T55 S1 One imperative sentence.`

### Verify commands
- `make verify`

### Risks / pitfalls
- …

### Pause points
- none

### Out of scope
- …

### Execute model recommendation
- medium/small (default) | large — rationale: …

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-07
**Codebase snapshot:** `26ab303` on `T55-baseline-comparison`; `make verify-all` green at T54 close.
**Feature:** F08
**Execute model:** medium/small (default) — adapters over existing seams plus matrix accounting.
**Behavior change:** yes
**Irreversible:** no (no paid call in this task)

### Context for executor

T53 shipped retrieval scoring and T54 the judged rubric. This task makes one report compare
Tributary against alternatives, and makes a sweep over models and rerankers meaningful.

**Research is the primary arm.** F07 removed Chat, so a research job is the product's only
typed path; the old stub's "research mode on a subset" is backwards. `grounded` (the chat
engine's cited answer) is the cheap comparison arm, because it is one retrieval plus one
generation rather than a plan and a harvest.

The four baselines and what each is scored on:

| Baseline | What it does | Scored on |
| --- | --- | --- |
| `research` | Drives a real research job per question through `Service.Start` → `Approve` → `Engine.RunJob` | `ApplicableDimensions` for a research question |
| `grounded` | Answers through the chat engine, as a clarification does | `ApplicableDimensions` for a grounded question |
| `plain_llm` | Same model, no retrieval at all | **`UngroundedDimensions`** — never the citation dimensions |

The research arm needs its checkpoint waived. `Service.Start` leaves a job in
`awaiting_review`; the existing `Service.Approve` is the waiver, and it must not be reachable
from the HTTP API for this purpose — an eval calls it directly in-process.

Binding decisions:
- **Research runs the whole research-capable set, not a subset.** Questions with
  `mode: grounded` are skipped by the research arm and named in the report as skipped, rather
  than silently answered the wrong way.
- **`plain_llm` is never scored on citations.** A zero there is the design, not a finding.
- **One cap for the whole matrix**, checked before each question-baseline cell, with a
  dry-run that prices the matrix before any call.
- **No arm may reach outside this instance.** A baseline that calls a corpus-specific service
  would make the evaluation depend on one deployment's data, so the baseline set stays at
  `research`, `grounded` and `plain_llm`. `TestBaselines_stayInsideThisInstance` asserts it.

### Steps

1. **Failing test:** `backend/evals/baseline_test.go` — `ParseBaselines` accepts the four known
   names, rejects an unknown one naming it, deduplicates, and sorts. → verify: fails.

2. Implement the baseline names and parsing. → verify: step 1 passes.

3. **Failing test:** `plain_llm` — asked the same question with no passages, and judged with
   `UngroundedDimensions`, so a judgement carrying a citation dimension is rejected while one
   carrying completeness and abstention is accepted. → verify: fails.

4. Implement the ungrounded runner path: one chain call, no retriever, judging through the
   question-aware parser. → verify: step 3 passes.


6. Implement the adapter over an interface the runner already has for retrieval scoring, so it
   needs no new metric code. → verify: step 5 passes.

4. **Removed:** an external-search arm was planned and rejected. The evaluation must be
   agnostic to the loaded corpus, so no baseline may depend on a corpus-specific service;
   `TestBaselines_stayInsideThisInstance` asserts the baseline set stays at three.

5. **Failing test:** ranking by quality per cost — hand-computed cases including a tie broken by
   variant name, a variant with zero cost, and a variant with zero quality. → verify: fails.

8. Implement the ranking, with the ordering deterministic. → verify: step 7 passes.

9. **Failing test:** the sweep matrix — two models × two rerankers produces four variants, the
   dry-run prices all four before any call, and a cap reached mid-matrix stops with a partial
   report that names which cells did not run. → verify: fails.

10. Implement the matrix runner and per-variant `RunConfig` records. → verify: step 9 passes.

11. **Failing test:** a comparison report — side-by-side retrieval and judged scores per
    baseline, the ungrounded baseline showing no citation dimensions, variants ranked, and
    byte-identical output for the same inputs. → verify: fails.

12. Implement the comparison report sections. → verify: step 11 passes.

13. Wire `--baselines` and `--models`/`--rerankers` in the CLI, replacing the "not supported
    yet" rejections and their tests. → verify: the new CLI test passes and the old rejection
    test is gone.

14. Document baselines, sweeps and the external-search adapter on the Evaluation page and the
    CLI reference. → verify: `corepack yarn build` in `docs/`.

15. `make verify`. → verify: green.

### Tests to add
- `baseline_test.go`: name parsing, ungrounded rubric enforcement.
- `ranking_test.go`: quality per cost, ties, zero cost, zero quality.
- `sweep_test.go`: matrix shape, dry-run pricing, cap mid-matrix, partial report.
- `report_compare_test.go`: side-by-side sections, ungrounded row, determinism.
- CLI: the flags now run rather than reject.

### Commit subjects
1. `F08 T55 S1 Parse the baseline names a run may compare.`
2. `F08 T55 S2 Answer a question with no retrieval for the plain baseline.`
4. `F08 T55 S4 Rank a variant by quality per cost.`
5. `F08 T55 S5 Price a whole sweep before running any of it.`
6. `F08 T55 S6 Compare the baselines in one report.`
7. `F08 T55 S7 Document the baselines, the sweep and the adapter.`

### Verify commands
- `make verify`
- `go test ./backend/evals/ -count=1`
- `make verify-all` before close-out

### Risks / pitfalls
- **The research arm is the expensive one.** A job costs a plan, a harvest and a write per
  question. The dry-run must price it as such rather than as one generation.
- **`plain_llm` scored on citations.** A guaranteed zero that looks like a retrieval defect.
  `UngroundedDimensions` exists to prevent it; do not route the baseline through
  `ApplicableDimensions`.
- **The endpoint is private material.** It likely identifies the operator's own search. Record
  nothing about it in a report, and nothing in a log at info level.
- **A checkpoint in an eval run.** Research jobs stop in `awaiting_review`. The eval must call
  `Service.Approve` in-process; a new HTTP route for it would be an auto-approve path reachable
  from the product, which is the thing the stub warns about.
- **Sweeps multiply cost.** Estimate the full matrix before the first call, and check the cap
  before each cell, not each variant.
- **A partial matrix must say so.** A report listing four variants where two were skipped is a
  lie unless it names the two.

### Pause points
- None: no paid call is made by this task. An operator runs the first real comparison in T56
  with a cap and an explicit yes.

### Out of scope
- Publishing results — T56.
- Changing the chat engine or the research engine.
- A reranker for research searches: `research.rerank` stays false, as measured in F07.

### Execute model recommendation
- medium/small (default) — adapters and accounting over seams that already exist.

## Test Plan

- Ranking (quality per cost) pure and table-tested against hand-computed values, including ties (stable tie-break by name).
- External search adapter tested against `httptest.Server` (ids mapping, timeout, non-2xx, malformed body); no real endpoint.
- Sweep runner tested with fake models, fake rerankers and fake judge: no network, no paid calls; matrix cost estimate correct; cap stops the run mid-matrix with a partial report.
- Determinism test: same fake outputs → byte-identical comparison report.
- Path-guard test: private-set comparison output refused outside `backend/evals/out/`.
- Manual (operator): dry-run of a two-model / two-reranker sweep over the public set, then a real run only after the operator's explicit yes and cost cap. The executing agent must not run a paid eval itself.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] One report compares `plain_llm`, `grounded` and `research` on the same set; the comparison table gives each a row with retrieval and judged columns separate
- [x] One report compares two chat models or two rerankers and ranks them by quality per cost, from measured runs
- [x] The matrix estimate is printed and refused against `--max-cost` before the first call; the research arm also checks actual spend before each question
- [x] There is no external-search arm at all, so no endpoint or credential can appear anywhere; `TestBaselines_stayInsideThisInstance` asserts the set stays at three
- [x] Docs Evaluation page and the CLI usage text state the three baselines, the sweep flags and the ranking figure
- [x] Tests added or updated for new behavior
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `F08 T55 Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

Run in this chat on branch `T55-baseline-comparison`.

- `make verify` — green after every commit: golangci-lint (0 issues), the full Go suite, sqlc drift, ERD check, web build, fixture and private-term scans.
- `make verify-all` — green before close-out: `verify` plus the integration suite and all 4 Playwright e2e specs.
- `go test ./backend/evals/ -count=1` — baseline names (three, closed), `quick` and `external_search` both rejected, the ungrounded rubric, ranking edge cases, the sweep matrix and its estimate, the comparison report and its determinism.
- `go test ./backend/cmd/tributary/ -count=1` — the research drive loop (completes, fails distinctly, stalls, hits its bound, refuses a bad approve, propagates a step failure) and the sweep's quality figure.
- `go run ./backend/cmd/tributary eval run --set … --baselines quick` — exits 2 naming the unknown baseline and listing the real three.
- `go run ./backend/cmd/tributary eval run --set … --models just-a-model` — exits 2, "is not a provider/model pair".
- `corepack yarn build` in `docs/` — 56 pages.
- No paid call was made by this task; every arm is exercised through fakes, and a fake HTTP server for nothing at all now that the adapter is gone.

## Files Modified

Product:
- `backend/evals/baseline.go` — **new**: the closed three-name set, with the corpus-agnosticism rule in the file comment.
- `backend/evals/ranking.go` — **new**: quality per dollar, unpriced variants sorted last.
- `backend/evals/sweep.go` — **new**: the matrix, the whole-matrix estimate, the skip ledger.
- `backend/evals/comparison.go` — **new**: the side-by-side baseline table (dashes, not zeroes, for an arm that does not retrieve), the ranking table, the skipped cells.
- `backend/evals/judge.go` — `UngroundedDimensions`, `UngroundedJudgeDimensions`, `ParseUngroundedJudgement`, `Judgement.Dimensions`.
- `backend/evals/run.go` — the `Baseline` option and the no-retrieval answer path; `judgeVersion` takes a prompt name.
- `backend/evals/report.go` — the `Comparison` section.
- `backend/evals/set.go`, `backend/evals/theory/questions.yaml` — the earlier mode rename this branch carried.
- `backend/prompts/eval_judge_ungrounded.prompt` — **new**: the no-retrieval rubric.
- `backend/cmd/tributary/eval.go` — baseline dispatch, the research driver and its bounded loop, the sweep runner, `--rerankers`, flag validation.

Removed:
- `backend/evals/external_search.go` and its test — an outside-search arm the evaluation must not have.

Tests:
- `backend/evals/baseline_test.go`, `ungrounded_test.go`, `ranking_test.go`, `sweep_test.go`, `report_compare_test.go` — **new**.
- `backend/cmd/tributary/eval_research_test.go`, `eval_sweep_test.go` — **new**.
- `backend/cmd/tributary/main_test.go` — the flag rejections now test the real messages.

Docs and planning:
- `docs/src/content/docs/evaluation.md` — the three baselines, the sweep, the ranking figure, the removed adapter.
- `planning/intents/F08.md` — decision 6 rewritten: three baselines, no outside service.
- `.cursor/rules/evals.mdc` — the corpus-agnosticism rule.
- `planning/phases/T55-baseline-comparison.md`, `planning/phases/INDEX.md`.

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Parse the baseline names a run may compare. | `72ff760` |
| S2 | Answer a question with no retrieval for the plain baseline. | `7d709f0` |
| S3 | Query an external search endpoint without recording its address. | `57447a3` (removed in S9) |
| S4 | Rank a variant by quality per cost. | `61c86b0` |
| S5 | Price a whole sweep before running any of it. | `db176b3` |
| S6 | Compare the baselines in one report. | `84f231f` |
| S7 | Document the baselines, the sweep and the adapter. | `bbedd80` |
| S8 | Drive a research job as the primary comparison arm. | `3056f08` |
| S9 | Remove the outside-search arm from the evaluation. | `f3e1665` |
| S10 | Describe the remaining comparison arms. | `4f27be2` |
| S11 | Stop a stalled research job instead of counting it. | `4d5b2d4` |
| S12 | Rank the swept variants from real runs. | `e0ded19` |
| S13 | Record close-out for baseline comparison. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

Comparing baselines is free to inspect: the matrix estimate and the report shape need no paid call.

1. Confirm the baseline set is closed and corpus-agnostic.

   ```bash
   go test ./backend/evals/ -run 'TestBaselines_stayInsideThisInstance|TestParseBaselines' -v
   ```

   Success: the set is exactly `grounded`, `plain_llm`, `research`; `quick` and `external_search` are both rejected with a message naming the real three.

2. Confirm a mistyped flag fails before anything runs.

   ```bash
   go run ./backend/cmd/tributary eval run --set backend/evals/sample/questions.yaml --baselines external_search
   go run ./backend/cmd/tributary eval run --set backend/evals/sample/questions.yaml --models just-a-model
   ```

   Success: both exit 2. The first lists the three real baselines; the second says the entry is not a provider/model pair.

3. Confirm the research arm's drive loop stops where it should.

   ```bash
   go test ./backend/cmd/tributary/ -run 'TestDriveResearchJob|TestTerminalJobState' -v
   ```

   Success: seven subtests pass, including "a stalled job is an error" — a job that runs nothing and is not terminal must not be counted as finished.

4. Confirm the ranking policy.

   ```bash
   go test ./backend/evals/ -run TestRankVariants -v
   ```

   Success: a variant whose cost was not measured sorts below a priced one, and a variant that scored nothing sorts last. Both are deliberate: an unpriced run must not be recommended as the cheapest.

5. Read the comparison report shape without spending anything.

   ```bash
   go test ./backend/evals/ -run TestComparisonReport -v
   ```

   Success: the plain baseline's retrieval cells are dashes, not zeroes, and the report says why.

**Operator step, paid:** the first real comparison is T56's, with a dry-run first and an explicit cap. Nothing in this task spends money.

## Learnings

Three facts went into `.cursor/rules/evals.mdc` and one into the intent:

- **The evaluation must be agnostic to the corpus.** An external-search baseline was planned, built and then removed: it would have made one deployment's data a dependency of a product feature. `TestBaselines_stayInsideThisInstance` pins the set at three.
- **An ungrounded answer is not a failed cited answer.** `UngroundedDimensions` exists so a no-retrieval baseline is not scored on citations it was never given.
- **A bounded loop must report hitting its bound.** The research drive loop originally broke out silently and returned no error, so a stalled job counted as finished. The three outcomes — done, failed, did not finish — are now distinct.
- **An unpriced variant is not cheap.** Ranking by quality per dollar sorts a variant whose cost was not measured below every priced one, because recommending it would recommend exactly what nobody costed.


## Reality notes

Amended by T53 close-out.

- `--baselines` and `--models` are already parsed and **rejected** with exit 2. The rejection is a real test case in `cmd/tributary/main_test.go`; replacing it is this task's job, so delete that case when the flags gain behaviour.
- Retrieval scoring is a separate path from judged scoring: `--retrieval-only` branches before any model is built (`evalScoreRetrieval` in `cmd/tributary/eval.go`). A baseline that scores retrieval should reuse `evals.NewRetrievalRunner` rather than the answering engine.
- `RetrievalOptions.Filters` narrows every query in a run. A baseline adapter that searches elsewhere should implement `search.Retriever` rather than change the runner.
- The eval retriever is built with `newRetrieverWithKeep(cfg, st, emb, handler, evals.DeepestCutoff())` because the search service rejects a limit above its configured keep. A sweep that changes `search.keep` must keep it at or above 20 or recall@20 breaks.
- `RunConfig` records one embedding model and one reranker. A sweep needs that record per variant, not once per run.

Amended by T54 close-out.

- **`mode` now names an answer shape, not a UI path.** It is `grounded` or `research`; there is no `quick`. F07 removed Chat, so research is the product's only typed path.
- **Research is the primary arm, not the subset.** The old stub said research mode runs "on a subset". With research the only path, the research arm runs the whole research-capable set and `grounded` is the cheap comparison arm. Weight the report accordingly.
- **`evals.UngroundedDimensions(q)`** is the rubric `plain_llm` must be scored on: completeness, abstention, and for a research-shaped question comprehensiveness, critical reflexivity and analytic depth. **No citation dimensions** — an ungrounded answer cannot fail to cite what it was never given, and scoring it anyway reports a guaranteed zero that reads as a retrieval fault.
- Judging is question-aware: `ParseJudgementFor(raw, q)` and `Judgement.PassedFor(q)`. A baseline adapter must pass the real question, or every baseline judgement will be rejected for missing dimensions.
- The judge prompt is `v7` with a `{{dimensions}}` field. A new baseline answer shape needs its dimension list fed to that field, not a second prompt.

