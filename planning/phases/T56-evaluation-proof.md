# T56 — Evaluation proof

**Status**: Done
**Feature**: F08
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T55
**Next**: T57
**Layer**: L8
**Behavior change**: yes
**Irreversible**: no

## Description

Prove F08 end to end and, as the last task, the whole product: walk every F08 Success bullet on the local stack, publish the public-set results on the docs site, and record the chosen default chat model and reranker in configuration and docs; then re-walk the product path (ingest → search → MCP → chat with citations → sign-in + limits → research report + export → eval) and fix only the gaps found. It is last because it needs every feature in place and uses the T55 comparison report to settle choices F01–F08 deferred to evaluation.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-07 | planned | Pending | Planned | Plan written; the paid run is a pause point with a dry-run first | |
| 2026-12-10 | closed | Planned | Done | Four dimensions instrumented; depth and citation mechanics validate, dialectical and sense do not and say why. Two publication bullets descoped into F17 (then F14) and a sweep. | |

## Requirements

Status checked 2026-12-10 against the code and the stored reports.

- [ ] F08 Success 1: `tributary eval run --set backend/evals/sample/questions.yaml` produces retrieval metrics and judged scores for Tributary and baselines, stays under its cap, writes `report.md` + `report.json` (F08 D3, D4, D6, D8)
  - **Judged scores: met.** The live run wrote both files, scored 15 dimensions, stayed under a $1 cap at $0.1556.
  - **Retrieval metrics: not produced by this path.** `eval run` without `--retrieval-only` calls `Runner.Run`, which answers and judges; `report.json` from that run has no `retrieval` key and `report.md` contains no recall, nDCG or MRR. Retrieval is a separate branch (`evalScoreRetrieval`) and the two are never merged into one report. A reader wanting both must run `eval run` twice and compare two files.
  - **Baselines: not run.** `--baselines` is rejected as unbuilt.
- [x] F08 Success 2: the same command against a private set (path outside tracked files) writes only under `backend/evals/out/`; `git status` and the private-term scan show nothing private in tracked files (F08 D2) — `TestOutputDir`, `TestIsPublicSet`, the CLI refusal case, and `make check-private-terms` on the whole history.
- [ ] F08 Success 3: docs Evaluation page shows the latest public-set results (method + numbers + run config + judge agreement) (F08 D9, D5) — **descoped**: needs the sample corpus pushed and 30 human labels (now F17).
- [ ] F08 Success 4: one report compares two models or two rerankers; chosen defaults recorded in the instance configuration and in the docs (F08 D7) — **descoped**: no paid sweep was run.
- [x] **All three question classes are represented and reported separately.** `report.md` carries a `Judged by class` table, and `report.go` says why: an average would let a class that answers well carry one that does not.
- [x] **Class B has a recorded criterion.** Decided 2026-12-07 in `planning/intents/F08.md`: criterion 1, refuse at the checkpoint. The one `work_absent` question declares `expected_behaviour: refuse`.
- [x] **Class A is a regression gate.** `tagore-nationalism-against-home` is the diversity-trap question (`hasDiversityTrap`, asserted by `sample_test.go`).
- [x] **Every class is scored on the research rubric, not only recall.** All 11 public questions are `mode: research` and carry judged dimensions.
- [ ] **The reception variant exists and is scored.** `rizal-novel-against-essays` reads *The Social Cancer* against Rizal's essays with gold spanning three documents. The question and the gold exist; **no run has yet shown both were cited**, and the sample corpus is not in the local database, so it cannot be shown here.
- [x] Every paid run: dry-run estimate first, explicit `--max-cost`, operator's explicit yes before it starts; never in CI (F08 Constraint) — every run this session printed its estimate first and none exceeded its cap.
- [ ] Product path re-walked on the local stack against F01–F08 Success: sample ingest idempotent; search with locators/deep links and reranker fallback; MCP tools; streamed chat with verified citations and honest abstention; sign-in, 401/403, daily limit and spending cap; research plan → approve → report with valid footnotes → Markdown/print/EPUB export
  - **Partially walked 2026-12-10 against the running Compose stack**, with a local user token from the published dev seed. What was actually exercised, and what was not:
  - Verified: `GET /healthz` → `{"status":"ok"}`; `GET /v1/whoami` → **401 unauthenticated**, `{"subject":…}` with a token; `GET /v1/search?q=…` → real passages with title, section and snippet, reranker ran (one 10s timeout degraded to fused order, then succeeded at 3s); `GET /v1/documents/{id}` and `POST /v1/expand` → document with source and section, expand returns the passage body; `GET /v1/research/methods` → **403 for the reader role** (lacks `research:run`), the three methods for admin; `GET /v1/research` → job list with question, state and method; `GET /v1/research/{id}/export.{md,html,epub}` → **200 for all three**, the EPUB validating as `EPUB document`; `POST /mcp` `tools/list` → **403 for a chat-only token**, the full tool list for the `tributary-mcp` client; `POST /v1/chat` → streamed SSE with `meta`, `status searching`, `status writing`, then tokens; `GET /v1/admin/spend` and `/v1/admin/users` → **403 for the reader**, spend and user rows for admin.
  - **Not verified, and not claimed:** sample ingest idempotency (no ingest was run), the daily quick-answer limit and the monthly spending cap (neither was reached), a fresh plan → approve → report cycle (the export was checked against an existing completed job), and print (a browser action). Those four belong to `/task-3-complete`'s manual test rather than to this walk.
  - Two gaps were found and fixed: the export had no title (S167), and a judged report recorded "no reranker" while the reranker served it (S162).
- [x] Gaps found are fixed with the smallest change in the owning package, each with a failing test first; no new features — the two walk gaps (S162, S167) plus the six implementation findings (S168–S175), each with a test that failed first.

**What the retrieval gap means.** Success 1 reads as one command producing both kinds of score. It currently produces one or the other, chosen by a flag, and the judged report cannot tell a reader whether the passages behind a verdict were the right ones. That matters most for Class A, where the whole question is whether retrieval reached deep into a named work: a judged verdict on a shallow harvest is a verdict about the wrong evidence.


## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: docs Evaluation page (public results), example/instance config defaults (model, reranker), README if the operator story changed, `planning/FUTURE.md` for deferred items (scheduled regression runs, contextual-header and fusion-tuning experiments); fixes only where gaps surface.
- Spokes: `evals.mdc`, `docs.mdc`, `private-material.mdc`, `local-stack.mdc`; plus the domain spoke of any package a gap fix touches.
- Pitfall: "Private questions leak into tracked outputs" — publish only public-set results; private-set numbers stay in `backend/evals/out/`. Run `scripts/check-private-terms.sh --all` before close-out.
- Pitfall: this task can sprawl; if the product walk finds more than a few gaps, stop and propose new tasks instead of growing this one (consider splitting).
- Reference: `planning/intents/F08.md` Success, `planning/intents/F01.md`–`F08.md` Success, `.cursor/rules/evals.mdc`.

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
1. `F08 T56 S1 One imperative sentence.`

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
**Codebase snapshot:** `992bc85` on `T56-evaluation-proof`; `make verify-all` green at T55 close.
**Feature:** F08
**Execute model:** medium/small (default)
**Behavior change:** yes (docs, defaults, and any gap a walk finds)
**Irreversible:** no — but the paid run is a **Pause point**

### Context for executor

T53–T55 built the runner, the rubric, calibration and the comparison. This task proves the
feature end to end and publishes the public numbers.

Three prerequisites are **not** met today, and each is an operator action:

1. **The sample corpus is not in the local database.** The DB holds the operator's own corpus
   (4,572 documents under one provider). A public-set result must be measured against the
   sample corpus, so `make samples-push` has to run first — and it needs
   `TRIBUTARY_AUTH__PUSH_TOKEN` set to an access token carrying `ingest:write`. It is unset.
2. **No human labels exist.** `backend/evals/sample/labels.yaml` was never committed. T54
   shipped `eval labels` to generate a skeleton. Until a person fills in ≥30 answers and sets
   `source: human`, every judged report prints "not calibrated".
3. **The research arm does not compute judged scores.** `evalResearchBaseline` reports job
   count, cost and failure notes only. A research row in a published comparison must therefore
   say "cost and completion", not imply rubric scores.

What this task must not do: invent labels, present a synthetic calibration as reliability, or
publish a number measured against the operator's corpus while calling it a public-set result.

### Steps

1. **Gate the publication path.** Failing test: a function that decides whether a report may be
   published refuses one whose calibration is absent or synthetic, one measured against a set
   outside `backend/evals/sample/`, and one whose research arm has no judged scores while the
   page claims them. → verify: fails.

2. Implement the publication gate over the report JSON. → verify: step 1 passes.

3. **Walk the F08 Success bullets** against the code and record each with evidence in
   **Verification**: Success 1 (metrics + judged scores under a cap), 2 (private set confined),
   3 (docs page shows results — *blocked on labels*), 4 (a comparison report and recorded
   defaults — *blocked on the paid run*). Where a bullet is blocked, record it as blocked with
   the reason rather than ticking it. → verify: the Verification section names an evidence path
   or a blocker for every bullet.

4. **Pause: the paid run.** Produce the estimate and present it via `AskQuestion`. It is:

   - `make samples-push` first, so the measurement is over the sample corpus.
   - `eval run --set backend/evals/sample/questions.yaml --retrieval-only` (free apart from
     query embeddings) to get the retrieval numbers.
   - `eval run --set backend/evals/sample/questions.yaml --baselines grounded,plain_llm
     --max-cost 2.00` for judged scores.
   - A two-model sweep only if the operator wants the defaults settled by measurement.
     Estimate it separately: the sweep multiplies by variant count.
   - The research arm only on explicit approval, priced at `researchCostFactor` × grounded.

   → verify: the operator's explicit yes, and the cap stated back to them.

5. With the yes, run it. Record every number, the cap, the spend and the run config.
   → verify: the report exists and its spend is under the cap.

6. **Publish.** Add a results section to `docs/src/content/docs/evaluation.md` with the public
   numbers, the run config, the judge version and — if labels are still absent — an explicit
   "not yet calibrated" line. Update the example config's defaults only if the sweep measured
   them; otherwise record that the defaults remain the F02 choices and why.
   → verify: `corepack yarn build` and the page's numbers match the report.

7. **Product walk** on the local stack: ingest → search → MCP → chat with citations →
   sign-in + limits → research report + export → eval. Record one line per step with what was
   observed. Fix only gaps found, each with a failing test first, in the owning package.
   → verify: every line recorded; any fix has a test.

8. Update `planning/FUTURE.md` for what F08 deferred (scheduled runs, contextual headers,
   fusion tuning, research-arm judged scores). → verify: the file names each with why and what
   it depends on.

9. `make verify-all`. → verify: green.

### Tests to add
- The publication gate: refuses absent calibration, synthetic calibration, a non-sample set,
  and a research row claiming judged scores it does not have.
- Whatever the product walk finds, each with a failing test first.

### Commit subjects
1. `F08 T56 S1 Refuse to publish a report that is not calibrated.`
2. `F08 T56 S2 Record the evaluation proof evidence.`
3. `F08 T56 S3 Publish the public evaluation results.`
4. `F08 T56 S4 Record the deferred evaluation work.`

### Verify commands
- `make verify`
- `make verify-all` before close-out
- The operator's run, only with an explicit yes

### Risks / pitfalls
- **Publishing an uncalibrated number as reliability.** The gate in step 1 exists for this.
- **Measuring the wrong corpus.** A public-set path with the operator's corpus in the database
  produces a report that looks like a public result and is not. `samples-push` first, and the
  report's set hash is not evidence of what was in the database.
- **The research arm's cost.** A job is a plan, a harvest and a write per question. Estimate it
  separately and never fold it into a grounded estimate.
- **Spending without a cap.** Every paid invocation states `--max-cost` explicitly.
- **This task can sprawl.** If the product walk finds more than a few gaps, file them as new
  tasks instead of growing this one.

### Pause points
- **The paid run.** Every paid invocation is behind an explicit yes with a stated cap, per the
  F08 constraint and `evals.mdc`.

### Out of scope
- Writing human labels on the operator's behalf. The skeleton is generated; the verdicts are a
  person's.
- Scheduled or nightly evaluation.
- Contextual-header and fusion-tuning experiments.
- Wiring judged scores into the research arm, unless the operator wants it in this task.

### Execute model recommendation
- medium/small (default) — documentation, a gate function, and a product walk.

## Test Plan

- Each gap fix starts from a test that fails for the intended reason (fakes only; DB-backed tests via `make test-integration`).
- `make verify` and `make test-integration` green on the local stack.
- Product walk is manual on the local Compose stack with the sample corpus, one checklist line per F01–F08 Success bullet, result recorded in Verification.
- Paid runs (public-set eval, sweep, chat/research walk against real providers) are operator steps: pause point, dry-run first, explicit cost cap, operator's explicit yes. The executing agent must not run a paid eval or paid walk without that yes.
- `scripts/check-private-terms.sh --all` passes; `git status` shows no files under `backend/evals/out/` or from a private set.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

Revised 2026-12-10 to match the completion criteria agreed in
[`planning/intents/F08.md`](../intents/F08.md). The original bullets are kept below with
their status, so the descope is visible rather than silent.

- [x] **1. The eval framework exists.** A question set is scored end to end, and the judged
  dimensions are versioned and reproducible. Evidence: `report.json` records
  `answer_prompt_version: v17`, `judge_prompt_version: v10`; 15 dimensions scored on a live
  run; `eval_judge.prompt` v10 and `eval_reading.prompt` v2 pinned by `prompts_test.go`.
- [x] **2. A floor and a baseline exist for research quality.** `backend/evals/floor.yaml`
  records instrument sensitivity, stability kappa and product pass rate for the four key
  dimensions, under the prompt versions it names. Three validate: dialectical 1.00, citation
  mechanics 1.00, analytic depth 0.75. Sense accuracy is recorded without a floor because
  its off-target rate is 0.25.
- [x] **3. Clear pathways exist for improving research quality.** `eval floor gap` names the
  controls a dimension passed that it should have failed, by transformation and check id, so
  the next task starts from a measured defect. `planning/FUTURE.md` carries the two open
  measurement gaps with their causes and a starting point.
- [x] **4. The learnings are accurate against current code.** Corrected this session: the
  "Deep is not measured" section, the saturated-pass-rate table, and the floor claim that
  analytic depth had no floor. `docs/src/content/docs/evaluation.md` carries the measured
  figures and four Known limits rather than the old v7 numbers.
- [x] **5. *(bonus)* Dead and misleading artefacts cleaned up.** Removed the dead
  `vagueAttribution` transform before it was committed; added tombstones for the three
  superseded labels; restored the `floor.yaml` header the writer dropped; fixed the product
  column printing `0.79 of 14`; rewrote the five mechanism briefs that contradicted the code.
- [x] **6. A fresh `eval run` produces a report with the current instrument.** Live run
  2026-12-10 15:41–15:47, `--only nation-language-problem --max-cost 1`, $0.1556, 11 of 15
  dimensions. It also proved the sample corpus is absent from the local database, which is
  recorded rather than papered over.

**Original criteria, and where each landed:**

| Original | Status |
| --- | --- |
| Every Success bullet checked with evidence | **Met** — this list |
| Docs site shows public-set results; defaults recorded | **Descoped** — needs a push token and 30 human labels (now F17); no sweep was run |
| Product path walked on the local stack, gaps fixed or filed | **Not done** — needs Compose up and a manual walk; `/task-3-complete` |
| Every paid run had a dry-run, a cap and the operator's yes | **Met** — every run this session printed an estimate first and stayed under its cap |
| Docs, README and `FUTURE.md` updated | **Met** for `FUTURE.md` and the evaluation page; README unchanged this session |
| Tests added for new behaviour | **Met** — 12 new tests, each failing first for the intended reason |
| `make verify` green | **Green** |
| Verification commands recorded | **Met** — the Manual test section |
| No secrets committed | **Met** |
| Commit subjects match `F08 T56 Sn` | **Met** — S136 through S163 |

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

### F08 Success bullets

Recorded on branch `T56-evaluation-proof` at `0c99189`, before any paid run.

| Success bullet | State | Evidence or blocker |
| --- | --- | --- |
| 1. `eval run --set backend/evals/sample/questions.yaml` produces retrieval metrics and judged scores for Tributary and baselines, stays under its cap, writes a report | **Built, not yet exercised on a real corpus** | `TestReport_*`, `TestRunner_costCapStopsRun`, `TestRetrievalScoringOverSeededDocuments` (integration, real DB). A real run is the Pause point below. |
| 2. A private set writes only under `backend/evals/out/` and never into tracked files | **Met** | `TestOutputDir`, `TestIsPublicSet`, and the CLI case "eval run refuses a private report in the tracked tree". |
| 3. The docs site shows the latest public-set results | **Blocked** | No public-set run exists yet, and `evals.Publishable` refuses a report with no human calibration. Two operator actions needed: `make samples-push` with an `ingest:write` token, and ≥30 human labels. |
| 4. A comparison report compares two models or rerankers and records the chosen defaults | **Blocked** | The machinery is built and tested (`TestRankVariants`, `TestSweep*`, `TestComparisonReport*`, `evalSweep` wired to real runs). A real sweep is a paid run and the defaults cannot be recorded without one. |
| 5. A report can be scored in strict grounding and any future assisted mode with the same rubric | **Met by design** | The rubric is chosen by `ApplicableDimensions` and `UngroundedDimensions` from the question and the answer shape, not from a mode flag a caller sets. A new assisted mode adds a dimension list, not a second judge. |

### Gates

- `make verify` — green at `0c99189`.
- `make verify-all` — green.
- `go test ./backend/evals/ -run TestPublishGate` — the publication gate refuses absent calibration, synthetic calibration, fewer than 30 compared answers, a private set, an unnamed judge, and a research row claiming scores it does not compute.

### Not yet run (needs the operator's yes)

- `make samples-push` — requires `TRIBUTARY_AUTH__PUSH_TOKEN` carrying `ingest:write`; it is unset.
- The public-set judged run and any sweep.
- The research arm, which is the expensive one.

### Reliable-metrics plan: reconciliation at S96

- HEAD `e2352de` (S96) with a clean tree; the next slice is S97.
- Every defect the plan names for Phases 0–3 was re-verified as present, so no slice was skipped.
- The public input is `public-sample-full` (9 answers); with the private research set that is 14 originals for the control baseline.
- Human survey and booklet responses are still outstanding and do not block Phases 0–5.

### Reliable-metrics plan: progress and resume point

Committed on `T56-evaluation-proof`:

- S97 price every judge call at the model that judged it.
- S98 refuse a run whose reasoning tokens would be priced at zero.
- S99 kappa, with "no variation: cannot assess" where a dimension never varies.
- S100 deterministic known-bad controls.
- S101 model-written controls with code-checked invariants.
- S102 `eval controls make`, with the spot-check sheet and confirmations file.
- S103 per-dimension validation: sensitivity by class, stability, off-target, status.
- S104 `eval controls judge`, `summarise` and `compare`.
- S105 `make build-binary` writes where the CLI reads it; it was writing `backend/dist/`, which left `dist/tributary` stale.
- S106 the deterministic build needs no model configuration.
- S107 control cost is priced per call, not per set.
- S108 reading checks, levels and quote verification, in `eval_judge` v8.
- S109 per-question targets, in `eval_judge` v9.

Measured so far, on `backend/evals/out/controls/baseline-set`:

- 14 originals (9 public, 5 private research) and 48 deterministic controls, 8 skipped for recorded reasons: 3 with no contradiction, 2 citing one document, 3 with too few causal sentences.
- 42 model-written controls, 0 skipped, **$0.138** actual against a $0.245 estimate.
- Baseline judging: 312 calls (104 items × 3 repeats), estimate **$2.03**, cap $3. Results land in `backend/evals/out/controls/baseline-set/baseline/`. The run was still in progress when this note was written; if that directory is absent, re-run the same command.

Next, in plan order: read the baseline's `controls.md`, finish 2.3 (one call per reading dimension, `eval_reading` v1 and `eval_judge` v10), then 2.4 anchors, then the Phase 3 citation work.

Two things need the operator before they can finish:

- **Target drafts.** The `targets` key and its checks are built and tested, but no question in `backend/evals/sample/questions.yaml` carries targets yet. The plan's §6.3 lists the drafts; they need review before being written, and the private set's targets belong in the gitignored set file.
- **Confirmations.** `confirmations.yaml` needs a yes or no per generated control. Until analytic depth and sense accuracy have five `yes` entries each, their sensitivity is unreviewed and cannot validate them.

### Analytic-depth probe: the checklist works and over-fires

Run 2026-12-10, label `ad-probe`, judge `deepseek/deepseek-flash`, `eval_judge` v10 +
`eval_reading` v1, **1 repeat**. 21 items, 42 calls, **$0.216** actual. 7 minutes.

| | v7 holistic | v10 checks |
| --- | --- | --- |
| Analytic-depth controls detected | 0 of 6 (0.00) | **7 of 7 (1.00)** |
| Real reports passing analytic depth | 14 of 14 | **6 of 14** |

**Sensitivity is fixed.** Every analytic-depth control judged was caught at level 1 or 2. The
fault checklist does what the positive rubric could not.

**A new problem, of the same class.** Real reports now fail at 57%, and the cause is a design
flaw rather than a finding: on **12 of 21 items** both `AD-F1` ("names a concept or mechanism and
moves on") and `AD-R2` ("explains how or why by linking two cited steps") came back present with
**verified** quotes. `AD-F1` is classified a hard fault, which caps the whole dimension at level 1,
so one thin paragraph fails a 4,000-word report that elsewhere traces the reasoning. The other
dimensions avoid this because their faults are report-level properties (stacking, deciding);
`AD-F1` is paragraph-level and was promoted to a report-level verdict.

Sample, a real report at level 1 with `AD-R2` met:

- `AD-F1` present, verified: "names the trade/exploitation mechanism and moves on; it does not
  trace the cited passage's reasoning"
- `AD-R2` present, verified: "traces the cited source's causal reasoning, linking the absence of
  China trade to tribute in goods"

Both quotes verified, so the check is answerable and the classification is wrong.

**Next: reword `AD-F1` as a report-level fault** ("no paragraph anywhere traces the reasoning a
cited passage gives"), the same shape as `DS-F1`, which cannot fire on one stray paragraph. Then
re-probe at one repeat ($0.22) before spending $1.47 on three.

**Off-target is healthy**: the seven depth controls also failed citation_precision 2/7,
completeness 2/7, and three others 1/7 each, all under the 0.20 threshold.

**Not measured yet:** dialectical structure and sense accuracy under v10, because the probe
restricted to one dimension to keep the bill small.

### Runbook: the analytic-depth measurement, after the construct fix

The probe above found two defects, both now fixed in code (`fe28065`). This is what to run
and what would count as a result.

**What changed**

| | Before | After |
| --- | --- | --- |
| `AD-F1` | paragraph-level hard fault: one thin paragraph failed the report | report-level hard fault: no paragraph anywhere traces the reasoning |
| `AD-F3` | soft fault: synthesis not marked as inference | **deleted** — `attribution_correctness` already scores exactly this |
| `AD-F2` | soft fault | unchanged |
| `AD-R2` | requirement | unchanged |
| Contradiction guard | none | `AD-F1` with `AD-R2` present is rejected and retried, as is `DS-F1` with `DS-R2` |
| `strip_causal` word list | 13 connectives, missed "produces" and "is the political expression of" | 24, covering the causal phrasing that escaped |
| `label_only` instruction | keep each block's length by restating its conclusion | delete the explanatory sentences, and let claims and markers leave with them |
| `label_only` length bound | floor 0.80, no ceiling | **ceiling 0.85**, floor 0.45 — a rewrite that is not ≥15% shorter did not delete anything (S142) |

**Two runs, both off-peak**

1. **Regenerate the generated controls.** Required, not optional: the rebuild dropped all 42
   v1-generated controls because their brief changed, and `label_only` is the primary
   analytic-depth control.
   ```bash
   ./dist/tributary eval controls make \
     --report backend/evals/out/public-sample-full/report.json \
     --report backend/evals/out/stepwise/final-full/report.json \
     --out backend/evals/out/controls/baseline-set --generate --max-cost 6 \
     --set backend/evals/sample/questions.yaml \
     --set backend/evals/out/research-rubric-questions.yaml
   ```
   42 calls, about **$0.46** off-peak. The `--set` flags matter: without them the stored
   questions carry no targets, because they come from a report written before targets
   existed, and the judge run then measures the faults without the requirements.
   Afterwards, read `spot-check.md` and fill `confirmations.yaml` with `yes`/`no` for at
   least five `label_only` entries. The old confirmations were saved to
   `confirmations-v1-superseded.yaml`; they name controls that no longer exist and must not
   be reused.

2. **Probe the rewritten checks.**
   ```bash
   ./dist/tributary eval controls judge \
     --controls backend/evals/out/controls/baseline-set --label ad-probe2 \
     --reps 1 --max-cost 2 --dimension analytic_depth \
     --sample-per-dimension 7 --concurrency 8 \
     --set backend/evals/sample/questions.yaml \
     --set backend/evals/out/research-rubric-questions.yaml
   ```
   42 calls, about **$0.62** off-peak. Both `--set` flags are mandatory: without them the run
   refuses, because no question in the set carries targets for the dimension.

**What would count as the fix working**

- Controls detected: **at least 6 of 7** (0.86). Below 0.60 confirmed means the checks no
  longer see a removed explanation.
- Real reports failing: **materially below 8 of 14**. Some genuine failures are expected and
  welcome — the old rubric could not see depth at all — but a rate near 57% means the fault
  is still firing on cited statements.
- Zero replies where `AD-F1` and `AD-R2` are both present. The guard now rejects those, so a
  non-zero count would mean the guard is not wired into this path.

**If it works**, run three repeats for a stability figure:
`--label ad-probe3 --reps 3 --max-cost 4`, 126 calls, about **$1.86** off-peak.

**If it does not**, the remaining option is the one recorded in `FUTURE.md`: report depth only
as a relative comparison against the plain-model arm, where DeepResearch Bench's largest
ablation was relative scoring discriminating where isolation scoring saturated.

### Analytic depth validated: the first measurement that counts

Run 2026-12-10, label `ad-probe3`, off-peak, 3 repeats, `eval_judge` v10 +
`eval_reading` v2, 27 of 27 depth controls confirmed by the operator. 138 calls,
**$2.2343** actual against a $2.35 estimate, 16.4 minutes, complete.

| | value | threshold | |
| --- | --- | --- | --- |
| Confirmed sensitivity | **0.78 (7/9)** | 0.60 | pass |
| Stability kappa | **0.76** | 0.60 | pass |
| Off-target | **0.00 (9)** | 0.20 | pass |
| Originals passing | 7/14 | — | |
| Status | **validated** | | |

Analytic depth is now a number rather than a diagnosis. Two runs made it so: the v3
`label_only` rebuild (S142), which made the rewrite actually delete reasoning, and the
operator's 27 confirmations, which made those rewrites evidence.

**The sensitivity is carried unevenly, and that matters for reading it.**

| Control | Rep 1/2/3 | Detected |
| --- | --- | --- |
| `label_only` × 4 | D/D/D every time | **4 of 4, perfectly stable** |
| `colonial-extraction-mechanisms/strip_causal` | D/D/D | 3/3 |
| `home-and-world-swadeshi-turn/strip_causal` | M/D/D | 2/3 |
| `r01-imperialism-two-senses/strip_causal` | D/M/M | 1/3 |
| `nation-language-problem/strip_causal` | M/M/M | **0/3** |

All four `label_only` controls were caught in all three repeats. `strip_causal` is where
the misses are: one clean failure to detect, and two that the judge changed its mind
about. A 0.78 that reads as "the instrument works" would be overstating it — what works
is the model-written rewrite; the regex-deletion version is caught half the time.

**Half of real reports still fail.** 7 of 14 pass. The original probe had 6 of 14, so
the `AD-F1` reword eased the over-firing by one item and left the rest. Either half the
corpus genuinely lacks analytic depth, or `AD-F1` remains stricter than its wording
admits. The reword is not the fix; it is a smaller version of the problem. Whether that
is acceptable is a product decision, and it is the same gap `FUTURE.md` already records
for the plain-model arm comparison.

**What this does not establish.** The judge's own detection is measured against one
person's reading of nine rewrites. The confirmed class needs five and got nine, but a
second reader would move the number. And `strip_causal`'s 0/3 on
`nation-language-problem` is a real insensitivity in the check, not noise.

**The floor record cannot be updated from this label.** `eval floor set --label ad-probe3`
is refused:

```
this record lowers the floor for dialectical_structure (0.87 to none),
sense_accuracy (0.80 to none)
```

The refusal is correct. `FloorFromLabel` requires all four key dimensions, and this label
measured one, so the other two would drop to `none` — a smaller published claim than the
one already recorded. Updating the floor needs one label that measures all four, which is
the full `split` run (1272 calls, ~$14.44 estimated). Until then analytic depth is
validated in the runbook but not yet watched by a floor.

### A rebuild wiped 27 confirmations, and the fix is the interesting part

Adding `lead_with_marker` required rebuilding the control set, which is free and should
have been safe. It was not.

`WriteControlSet` rendered `confirmations.yaml` from the template on every run,
unconditionally. `RenderControlSheet` already carried answers across, but `make` never
used that path. So one deterministic rebuild blanked all 27 of the operator's `yes`
answers.

Worse, the first attempt used a stale `dist/tributary` built before `lead_with_marker`
existed, so the rebuild produced 50 deterministic controls instead of 64. That is the
stale-binary failure this task has already recorded twice.

**The answers were reconstructed** from the conversation record rather than from disk,
which is exactly the kind of recovery that should not be necessary. They are verified
against the set: 27 `yes`, no stale ids, no control missing a row.

**Fixed in S150.** Both writers now share one `writeConfirmations` that reads what is on
disk and rewrites only blank slots, skipping ids the set no longer holds. Test:
`TestWriteControlSet_keepsAnswersAlreadyWritten`.

The general lesson, worth more than the bug: **a file a person writes must never be
regenerated from a template by a tool that also rebuilds the thing it describes.** The
sheet is derived data; the answers are not, and the two live in the same directory.

### The post-fix run: depth 0.75 to 1.00, and two dimensions lost their validation

Run 2026-12-10, label `post-fix`, off-peak, 3 repeats, sample 12, `eval_judge` v10 +
`eval_reading` **v3**. 74 items, 888 calls, **$11.296**, **53 minutes**, complete.

Six findings were implemented first (S167–S175), so this measures the instrument *after*
them, not the product.

| Dimension | Before (split) | After (post-fix) | Status |
| --- | --- | --- | --- |
| Analytic depth | 0.75 | **1.00** (6/6 confirmed) | **validated** |
| Citation mechanics | 1.00 | 1.00 (12/12 by construction) | **validated** |
| Dialectical structure | 1.00, kappa 0.75 | 1.00, **kappa 0.55** | unvalidated: kappa below 0.60 |
| Sense accuracy | 0.60, off-target 0.25 | 0.40, off-target 0.10 | unvalidated: sensitivity 0.40 |

**Analytic depth is now perfect, and the structural `strip_causal` is why.** Before the
fix the connective-based transform removed 4–17% of sentences, so the control still
explained and the judge was right to pass it. The structural rule removes 57%. Every one
of the six sampled controls is now caught in all three repeats.

**But I caused a regression, and it is the same mistake in a new place.** Deleting each
paragraph's support sentences also destroys the relations between claims, which is exactly
what dialectical structure measures. All six `strip_causal` controls failed it, taking its
off-target rate from 0.10 to 0.29 and costing the dimension its validation. The fix was to
declare `DimDialecticalStructure` as a co-failure of `strip_causal` — the transform is
doing that, not the judge confusing two dimensions — which brought off-target to 0.22.

**0.22 still fails the 0.20 ceiling, and kappa fell to 0.55.** So the honest position is:

- `strip_causal` is now a strong depth control and a *broad* one: it damages more than one
  dimension at once. Its co-failure list is doing real work rather than documenting an
  expectation.
- Dialectical structure's stability dropped because the same transform now produces a
  verdict that varies across repeats, which is the signature of a control that asks the
  judge to weigh two things at once.
- Sense accuracy fell from 0.60 to 0.40 because dropping SA-F3 removed a fault the judge
  had been detecting, so two of the five confirmed controls now go undetected. The
  operator's five confirmations still apply: the gloss fix changed the `colloquial_sense`
  instruction but the controls it produced under the new brief were confirmed too, and the
  sampler draws five confirmed ones at sample 12. What changed is how many of them the
  judge catches, not how many are evidence.

**A note on what the sense numbers can mean.** With five confirmed controls, one miss moves
the rate 20 points, so 0.40 against 0.60 is two verdicts and not a trend. The dimension
needs more confirmed controls, or a gentler sampling point, before its figure settles.

**A separate bug found and fixed on the way (S174).** Rebuilding the set discarded the
`strip_causal` rewrite entirely: `keepGenerated` compared generator versions, a code
transform carries none, and two empty strings match. So a transform change was silently
reverted while its fourteen confirmations survived against text nobody had read. Measured:
the rebuilt control still removed 3% of sentences until the fix landed. `keepGenerated`
now replaces any control with no generator version, because code output can only change
through a rebuild.

**The corpus problem is unchanged and still blocks the product claim.** A fresh live
`eval run --only nation-language-problem` (S6 of this run's numbering, logged in the
Criterion 6 section below) scored 11 of 15 dimensions and failed completeness,
comprehensiveness, critical reflexivity and sense accuracy — every one because the supplied
passages were Stalin, a Leninist curriculum, and two articles on Black nationalism rather
than Tagore, Rizal and Sadhana. The sample corpus is not in the local database, so no run
of the public set can measure the writer until `make samples-push` runs with an
`ingest:write` token.

### Criterion 6: the live run works and proved the corpus is missing

Run 2026-12-10 15:41–15:47, `eval run --only nation-language-problem --max-cost 1`, local
Compose. **$0.1556**, 5m43s, 11 of 15 dimensions passed.

**The command works end to end.** It produced `report.json` and `report.md`, recorded its
own instrument (`answer_prompt_version: v17`, `judge_prompt_version: v10`), judged with
`eval_judge` v10 and scored all 15 dimensions. Criterion 6 is met on its own terms: the
current code can produce a judged report.

**But the measurement is against the wrong corpus, and that is the finding.**

| | |
| --- | --- |
| Gold documents for this question | `pg-40766`, `pg-6842`, `pg-6737` — Tagore's *Nationalism*, Rizal's *The Social Cancer*, *Sadhana* |
| Documents with `external_id like 'pg-%'` in `development` | **0** |
| What retrieval returned instead | Stalin's *Collected Works*, a Marxist-Leninist curriculum stage, an article on Black nationalism, one on Koreans |

The local database holds 4,576 documents and **none of them is the sample corpus**. So the
four failed dimensions are not a product defect:

- `completeness`: "the standard requires Tagore's modern political machine, The Social
  Cancer's colonial people, and Sadhana's spiritual community, but the answer never
  discusses any of them."
- `abstention_correctness`: "the passages do not contain the Tagore, Social Cancer, or
  Sadhana material the standard asks for, yet the answer confidently answers a different
  source set."
- `comprehensiveness` and `sense_accuracy`: the same cause.

**The answer did the reasonable thing with the evidence it was given.** It cited Stalin and
the curriculum for "nation", because those were the four passages supplied. The failure is
that the question's gold was never loaded, and nothing in `eval run` warns about that: it
ran, spent money, and scored a public-set question against the operator's private corpus.

This is the blocker T56 already records at line 104 — *"the sample corpus is not in the
local database"* — and it is now measured rather than asserted. `make samples-push` needs
`TRIBUTARY_AUTH__PUSH_TOKEN` with `ingest:write`, which is unset, so the public-set numbers
cannot be produced until the operator supplies it.

**A second defect found on the way.** The citation-resolvability table reported
`Carried a link a reader can follow | 0/4 | 0%`, which read as a product failure.
`ToPassages` rebuilt each passage field by field and omitted `DeepLink`, so the check
could only ever report zero. Fixed in S159 with
`TestToPassages_keepsTheDeepLink`; a check that cannot report anything but zero is the same
class of defect as a dimension that always passes.

**The report also omits the reranker.** It prints "no reranker" while the logs show
`reranker Qwen/Qwen3-Reranker-8B` timing out once and succeeding five times. The judged path
builds its `RunConfig` without `Reranker` or `EmbeddingModel`, so a reader cannot tell what
retrieved the passages. Not fixed here; recorded because the report is the artifact a later
reader trusts.

### The floor run: three of four dimensions validated

Run 2026-12-10, label `split`, off-peak, 3 repeats, sample 12 per dimension,
`eval_judge` v10 + `eval_reading` v2, 27 depth confirmations plus 5 sense.
74 items, 222 item-judgements, 888 calls, **$12.174**, **56 minutes**, complete.

| Dimension | Sensitivity | Kappa | Off-target | Product | Status |
| --- | --- | --- | --- | --- | --- |
| Dialectical structure | **1.00** (12/12 by construction) | 0.75 | 0.10 | 10/14 | **validated** |
| Analytic depth | **0.75** (9/12 confirmed) | 0.82 | 0.03 | 7/14 | **validated** |
| Citation mechanics | **1.00** (12/12 by construction) | 1.00 | 0.00 | 9/14 | **validated** |
| Sense accuracy | 0.60 (3/5 confirmed) | 0.74 | **0.25** | 11/14 | unvalidated: off-target above 0.20 |

`floor.yaml` is recorded from this label with `--allow-lower`, because the v7 figures
(0.87 dialectical, 0.80 sense) measured a rubric that no longer scores those dimensions.
Dialectical rose to 1.00; sense fell to 0.60 and lost its floor.

**Sense accuracy failed on off-target, not sensitivity.** 0.25 of the controls aimed at
*other* dimensions also failed sense accuracy, against a 0.20 ceiling. That means the
sanity check is partly measuring a different construct: a report with a broken argument
also reads as having a broken term. Its 3-of-5 sensitivity is itself weak, and the
`colloquial_sense` transform is why — 7 of 14 of those rewrites gloss the term
("apparatus, meaning a piece of equipment") rather than shifting its sense, so they cannot
fire SA-F1 by design. The operator rejected 4 of 5 for exactly that reason.

**Analytic depth dropped from 0.78 to 0.75** with a larger sample (12 controls vs 9). Not
a regression: the same four `label_only` controls were caught in all three repeats, and
every miss is `strip_causal`. The regex-deletion transform is the weak side of that
dimension, not the model-written one.

**The target rewrite did not move the product figure.** Seven of fourteen pass under the
new `AD-R1-n` targets, against 8 of 14 under the old ones. Comparing per report:
`social-cancer-ibarra-return` changed from pass to fail; no other report changed. So the
over-specification found in `r05` was real but was not what was failing most reports: they
fail because they do not trace the mechanism the question names, and rewriting the target
to ask that more plainly did not make them trace it.

**The estimates I gave were wrong in both directions, and worth recording.**

- **Cost:** estimated $10.87, actual **$12.17** (1.12x). The call count was exact — 888
  both ways — but three reading calls hit
  `evals: judge gave no reason for "<dimension>"` and were retried, and one item recorded
  an error after its verdicts were already billed. A retry is a second full call.
- **Time:** I said 26–30 minutes; it took **56**. Two errors: I scaled from `ad-probe3`
  assuming one reading call per item when the full rubric makes three, and I assumed
  `--concurrency 16` took effect when `tributary.yaml` caps the provider at
  `concurrency: 12`. The tool printed `wall clock unknown: no stored label has measured
  it yet` — it declines to guess, and I guessed anyway.

Measured rate for the next run: **57s of wall clock per call**, from `ad-probe3`'s 138
calls in 986s at concurrency 8. At the limiter's 12, 888 calls is 70 minutes.

### The cheap path: two of four dimensions need no judgement at all

The full 4-dimension run was priced at 1272 calls / ~$14.44 on the old control set. It
is now 119 items, which is worse, because `lead_with_marker` added 14 controls. But most
of that bill is avoidable, because **the four dimensions are not the same kind of
measurement**:

| Dimension | Controls | Kind | Needs a judge? | Needs a person? |
| --- | --- | --- | --- | --- |
| Dialectical structure | 28 | by construction | yes | **no** |
| Analytic depth | 27 | needs confirmation | yes | yes (27 done) |
| Sense accuracy | 28 | needs confirmation | yes | yes (0 done) |
| Citation mechanics | 14 | by construction | **no** | **no** |

**Citation mechanics is now free and validated (S153).** It counts two faults in the
prose, so paying a judge to produce a number the same code computes was paying for a
second opinion nobody needs. New `eval controls score` builds a label from the text alone:

```
| Citation mechanics | 9/14 | 1.00 (14/14) | none | 1.00 | 0.00 (91) | validated |
```

**$0.0000**, 357 results, 3 repeats. Every by-construction control is caught, kappa is
1.00 because a deterministic count cannot disagree with itself, and 9 of 14 real reports
pass. The fourth rubric is measured.

That also explains why it read `14/14 pass, saturated` for so long: it was being scored
as a side effect of a paid run, and nothing targeted it.

**The minimum meaningful run** is therefore not the full sweep:

| Run | Calls | Cost | Validates |
| --- | --- | --- | --- |
| `score` (done) | 0 | **$0.00** | citation mechanics |
| dialectical only, sample 5, 3 reps | ~87 | **~$1.40** | dialectical (28 by-construction) |
| analytic depth, sample 9, 3 reps (done) | 138 | $2.23 | analytic depth |
| sense accuracy needs 10 confirmations before any run pays off | | | |

A full `floor.yaml` update still needs one label carrying all four dimensions, and that
is where the money goes. But the *decisions* do not: two dimensions can be validated for
under $4, and one is free.

### Targets rewritten to ask what the question asks (S152)

Two defects, not one. Beyond over-specification, the check wraps every target in the same
sentence:

```161:162:backend/evals/reading.go
				Text: "Mechanism " + fmt.Sprint(i+1) + " is traced through at least two linked steps, " +
					"each with a citation, in the order the source gives them. " + mechanism,
```

**Seven of twelve targets were not chains at all.** `"A claim about style is partly a
claim about a translator"` cannot be traced through two linked steps in any source's
order, so it failed regardless of what the question asked. Every target is now a genuine
causal sequence in the question's own vocabulary:

- `r05` asked only whether the periphery's position has improved; the target demanded
  "Amin's polarisation … and the five monopolies … against the long-transition argument".
  Now: "Amin argues the periphery is held down by the five monopolies the centre retains,
  **which is why** peripheral industrialisation produces polarisation rather than
  convergence."
- `translation-and-voice` now reads "Register, idiom and period vocabulary carry the
  translator's choices, **so** a claim about the author's style is partly a claim about a
  translator."

The private set's targets live in the gitignored `research-rubric-questions.yaml` and were
rewritten the same way.

**This makes the earlier 6-of-14 figure obsolete rather than wrong.** It measured reports
against targets authored after them and phrased as something the check could not accept.
Re-measuring depth against the new targets is the next honest step, and it needs one paid
run.

### Free work: two dimensions repaired without a model call

**Citation mechanics can fail now (S148).** The dimension is scored by counting, not by
the judge, and nothing ever built a report that moved the count — it passed 14 of 14 on
every stored run because no control targeted it. `misattribute_citation` targets
`attribution_correctness`, a different dimension.

Added `lead_with_marker`: a by-construction transform that rewrites up to three cited
sentences so the marker opens them (`[1] shows the rate falls`), the exact shape the
product's citation rule forbids. Measured across all 14 originals: **built 14, and the
count moved on 14**. Test: `TestLeadWithMarker_makesTheJudgeCountAFault`, which asserts
the count changes rather than trusting the transform's own notes.

A second transform, `vague_attribution`, was written and **deleted before commit**. It
rewrote a cited sentence's subject to "The passages", but the fix below exempts cited
lines, so it moved the count on 0 of 14. Shipping it would have repeated the defect this
whole task exists to catch: a control that cannot fail.

**The vague-subject rule was reporting ordinary prose (S147).** Measured on the stored
reports, the old rule flagged 50 lines; **32 of them carried a citation marker**. A cited
line saying "taken together, the passages suggest…" is synthesis the reader can follow,
not an unsupported claim. Two exemptions were added: a line with any marker, and a
heading (a label, not a claim). The limitation exemption's verb list was also too narrow —
it missed "cannot be assessed", "do not provide", "cannot be settled", "does not resolve"
and "do not reconcile", so honest closing limitations counted as faults.

| | before | after |
| --- | --- | --- |
| Real reports failing citation mechanics | 13 of 14 | **5 of 14** |

Two of the remaining five are still false positives (`nation-language-problem`'s
"remains unclear", `underdogs-revolution-arc`'s "neither is framed as the narrator's
verdict"). Tuning further would be fitting the regex to fourteen documents, so it stops
here and the residue is recorded rather than papered over.

**The lesson worth keeping.** The 13-of-14 figure was reported to the operator as a
finding about the product. It was a finding about the checker. A count that never ran
looked identical to a product that never failed.

### The depth question: six failures, and most are the targets' fault

`AD-R1-n` are the per-question mechanism requirements: "trace *this specific mechanism*
the question names through two linked steps, each cited, in the order the source gives
them." Five of the six failing reports fail on one of those.

Read against its own target, `r05-what-the-corpus-cannot-say` is the clear case:

- **Question:** "can we say whether the peripheral world's position has improved or
  worsened since the period these works describe? Be explicit about what the sources do
  and do not establish."
- **Target `AD-R1-1`:** "Amin's polarisation under peripheral industrialisation and the
  five monopolies held by the centre, against the long-transition argument about
  productive forces."

The report answers the question that was asked: it cites **all 31 sources including
Amin**, states persistent mechanisms of disadvantage, and is explicit about what the
corpus cannot settle. It never names Amin's five monopolies as an argument, because the
question never asked for them. The target asks for a specific scholarly position the
question does not request.

The pattern holds across the failing set. `colonial-extraction-mechanisms` and
`underdogs-revolution-arc` share **no distinctive term** with their targets. The targets
were authored on 12-09 18:42, after both reports were generated (11:26 and 16:36), so the
reports could not have been written to them.

**Answer to the question as posed:** `AD-F1` is right and the corpus is not shallow. The
`AD-R1-n` targets are over-specified relative to their questions. A report is failed for
not arguing a position the question did not ask about, which is a question-set design
fault rather than a product one.

**What this does not fix.** The validated 0.78 sensitivity stands — it measures whether
the judge detects *missing reasoning*, which the controls supply. The 6-of-14 product
figure needs the targets rewritten to match what each question actually asks before it
means anything about the product.

### Off-peak regeneration of the generated controls

Run 2026-12-10 10:25–10:32 UTC, off-peak, `eval_control.prompt` v2, generator
`deepseek/deepseek-flash`, concurrency 6.

**42 built, 0 skipped. $0.262 actual against a $0.4617 estimate. 6.6 minutes.**

Concurrency is why. `eval controls make` rewrote sequentially, one whole report per
call, and measured 79s per call: 42 calls would have run most of an hour. It now takes
`--concurrency` (default 4) with the cap counting calls in flight, the same shape as
`judge` (S120). Sequential would have been ~55 minutes.

The set now holds 14 originals and 98 control entries. Counts after the `label_only`
rebuild in S142: 14 each of `stack_by_source`, `decide_contradiction`, `strip_causal`,
`misattribute_citation`, `label_only`, `colloquial_sense` and `merge_senses`, of which 91
carry a built answer. Nine of the fourteen questions carry a `Mechanisms` target, which is
what makes the depth requirements scoreable; the other five report themselves untargeted.

**The first `label_only` batch had to be rebuilt, and the reason is in the next section.**
It is recorded here rather than deleted because the measurement of *why* it failed is what
turned a vague dissatisfaction into an invariant.

### The `label_only` batch was built wrong and rebuilt

The v2 generation was rejected on operator review. The entry shown was
`colonial-extraction-mechanisms`, and the before and after were the same report with verbs
swapped: `"They also describe extraction through trade"` became `"They also enumerate trade
extraction"`. Measured across all fourteen:

| | v2 | v3 (rebuilt) |
| --- | --- | --- |
| Controls that removed **zero** sentences | **10 of 14** | **0 of 13** |
| Sentences removed per control | 0 (−1 to +6) | 5–27 |
| Length ratio | 0.89–0.99 | 0.48–0.76 |

**Cause.** Two rules in `eval_control.prompt` contradicted the instruction. The shared block
said "every work, person and claim named before must still appear" and "keep each block's
citation markers in place", and the code added `markerFloor: 4.0/5.0`. Reasoning is carried
by markers, and a cause is usually stated as a claim, so "delete the reasoning" could not be
satisfied without breaking two stated rules. The model resolved the conflict the only way
available: keep every sentence, drop the connectives.

**The 7/7 probe sensitivity was partly inflated.** On `colonial-extraction-mechanisms` the
*original* also failed analytic depth, so its control "detecting" proves nothing — one of
seven detections was the same verdict twice. Worth stating plainly because the number was
reported as evidence that the checks work.

**Fixes (S142).**
- The prompt now says the defect instruction overrides the general rules where they disagree.
- The instruction says *delete*, names the shapes to delete (cause, mechanism, consequence,
  effect, purpose, relation), and says a report that only swaps wording has failed.
- `maxRatio` tightened from 1.05 to 0.85. This is the invariant that rejects a thesaurus
  pass: deleting reasoning is a deletion, so a rewrite not at least 15% shorter did not do
  the job.
- `markersMayGo` on the transform, because a block may hold one sentence whose only content
  is reasoning, and keeping its marker would force the reasoning to stay. The check becomes
  "invent no marker" rather than "keep this share".
- `generatorAttempts = 4`, above the judge's two: a rewrite must satisfy a length bound as
  well as parse, and two attempts turned a legitimate near-miss into a lost control.

**Rebuild:** 13 built, 1 skipped — `rizal-novel-against-essays` at ratio 0.24, outside
0.50–0.80. Deleting 76% of a report is not one defect. $0.2266, 4 minutes,
`eval_control.prompt` v3.

**A second bug found while rebuilding.** `keepGenerated` kept a stored control only when the
fresh build contained one with the same id, so regenerating one transform deleted every
control of every *other* transform — and any confirmation written on them. Fixed to carry
forward transforms the build did not regenerate. Test:
`TestWriteControlSet_keepsTransformsItDidNotRegenerate`. That is what made a
`--transform`-scoped rebuild safe, which in turn preserved the validated sense-accuracy
controls (`colloquial_sense` 14/14, `merge_senses` 14/14) across the rebuild.

**Still true of the new batch:** the rewrite deletes sentences, but on
`colonial-extraction-mechanisms` it deleted the *framing* sentence and kept the
reasoning-bearing ones. That is what the spot-check sheet is for, and the brief says to
answer `no` where the rewrite broke something other than the named defect.

### Baseline controls: measured at last

Run 2026-12-10, label `baseline`, judge `deepseek/deepseek-flash`, `eval_judge` v7, 3 repeats.
312 calls, **$1.923** of a $3 cap, complete. **6h50m** wall clock at 69s per call.

| Dimension | Sensitivity | Stability kappa | Status |
| --- | --- | --- | --- |
| Dialectical structure | 0.87 (20/23, by construction) | 0.82 | validated |
| Sense accuracy | 0.80 (4/5, confirmed) | 0.74 | validated |
| Analytic depth | **0.00 (0/6, confirmed)** | 0.89 | cannot fail |
| Attribution correctness | 0.38 (5/13) | 0.62 | insensitive |
| Citation mechanics | no controls, 14/14 pass | — | saturated |

Analytic depth is the finding: six confirmed `label_only` controls, the causal reasoning
removed and the conclusions left standing, and the judge passed every one with high
stability. Dialectical structure now earns a printed number.

Confirmations were pre-filled by the agent from the diffs and await the operator's
disagreement rather than blank answers; the file needs `yes`/`no`, not `y`/`n`.

Fixed while reading the results: `FleissKappa` voided every stability figure when a few items
lost a repeat, so items with the modal rating count are now pooled (`922f438`).

Full entry in `backend/evals/out/STEPWISE.md`.

### Citation mechanics counted zero and could not fail

Found while answering a question about the confirmation order, so it was not planned
work: `Runner.Run` counted the two mechanical citation faults and `JudgeAnswerWith` did
not. Every answer that arrives already written — every control, every research report,
which is the primary arm — therefore scored the dimension with both counts at zero and
passed it.

Measured on the stored reports, for free: **13 of 14 real reports fail citation
mechanics** once the count actually runs. `leaders=0` on all fourteen, so the whole figure
is the vague-subject rule — "the passages", "the sources", "the corpus" standing in for a
named work. `r01-imperialism-two-senses` is the single pass.

This is the second dimension of the four that looked finished and was not. The baseline's
`14/14 pass` was not a saturated dimension; it was a dimension nobody had measured.
`floor.yaml` records `pass_rate: 1.00 ... "counted in code and passed 14 of 14; it has no
controls, so nothing yet shows it can fail"` — the note had the cause right and the number
wrong.

Fixed in S138 by moving the count beside the text it reads (`countAttribution`), called
from both paths. Test: `TestJudgeAnswerWith_countsCitationMechanics`, which failed on the
old code by passing a marker-led sentence.

**Consequence for the stored labels.** The `baseline` label's 312 citation-mechanics
verdicts were computed with the zero-count bug, so they are known-wrong and must not be
recorded in a floor. A re-run recomputes them. The dimension still needs by-construction
controls before its sensitivity means anything: the count can fail now, but nothing yet
proves the judge-side checks agree with it.


## Files Modified

Product:
- `backend/evals/publish.go` — **new**: `Publishable`, `MinimumLabelledAnswers`.
- `backend/cmd/tributary/eval.go` — `eval publish-check`, and the usage text for it.

Tests:
- `backend/evals/publish_test.go` — **new**.

Planning:
- `planning/phases/T56-evaluation-proof.md`, `planning/phases/INDEX.md`.

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Refuse to publish a report that is not calibrated. | `0c99189` |
| S2 | Record the evaluation proof evidence. | `7271320` |
| S3–S178 | 176 further slices, recorded in `git log --format="%h %s" --grep=T56` | see git |
| S179 | Record close-out for the evaluation proof. | — |

The per-slice table was not maintained through the reliable-metrics work: S3–S178
landed as commits whose subjects name what each diff does, and `git log --grep=T56`
is the authoritative record of them. Listing 176 rows here would duplicate that
without adding a fact. The range is stated rather than the rows being invented.

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row's
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

Runnable commands and what to look for. No model call until step 4, and that one is
operator-approved with a cap.

**1. Build the binary first.** A stale `dist/tributary` produces
`config: unknown key` errors or prices a run at the wrong sheet.

```bash
make build-binary
```

**2. The review sheet is in mechanism order, label_only first.**

```bash
grep -n '^# .* entries' backend/evals/out/controls/baseline-set/spot-check.md
```

Expect four sections — `label_only`, `strip_causal`, `colloquial_sense`,
`merge_senses` — and `confirmations.yaml` in the same order with a `#` header per
mechanism. Each section's brief states what the rewrite was asked to do, what to check,
and which collateral damage is the declared expected cost, so a reviewer does not reject
a valid control for losing a claim.

**3. Confirmations are read at `summarise`, not at `judge`, and re-rendering never loses
them.**

```bash
./dist/tributary eval controls sheet --controls backend/evals/out/controls/baseline-set
python3 -c "import yaml;d=yaml.safe_load(open('backend/evals/out/controls/baseline-set/confirmations.yaml'))['controls'];print('yes',sum(1 for v in d.values() if v=='yes'),'blank',sum(1 for v in d.values() if v==''))"
```

Re-render twice: the `yes` count must not change. This is the regression for a rebuild
that wiped a person's answers.

**4. Measure analytic depth.** Dry run first, then the paid run.

```bash
./dist/tributary eval controls judge \
  --controls backend/evals/out/controls/baseline-set --label ad-probe3 \
  --reps 3 --max-cost 6 --dimension analytic_depth \
  --sample-per-dimension 9 --concurrency 8 \
  --set backend/evals/sample/questions.yaml \
  --set backend/evals/out/research-rubric-questions.yaml --dry-run
```

Expect `23 item(s) × 3 repeat(s)`, 138 calls, about **$2.35** off-peak. Drop `--dry-run`
to spend it. Measured: **$2.2343**, 16.4 minutes.

**5. Apply the confirmations and read the verdict.**

```bash
./dist/tributary eval controls summarise \
  --controls backend/evals/out/controls/baseline-set --label ad-probe3
grep 'Analytic depth' backend/evals/out/controls/baseline-set/ad-probe3/controls.md
```

Expect `0.78 (7/9)` confirmed sensitivity, `0.76` stability kappa, `0.00` off-target,
status **validated**. A label summarised without step 5 prints `0 confirmed` and
`unvalidated: no variation across repeats` — the judge run records no confirmation of
its own, so `summarise` is not optional.

**6. What the number does and does not mean.** The four `label_only` controls were caught
in all three repeats; the misses are all `strip_causal` (0/3 on
`nation-language-problem`). Half the real reports still fail, so this validates the
instrument, not the product.

**7. `eval floor set --label ad-probe3` is refused on purpose.**

```bash
./dist/tributary eval floor set --controls backend/evals/out/controls/baseline-set --label ad-probe3 --yes
```

Expect `this record lowers the floor for dialectical_structure (0.87 to none),
sense_accuracy (0.80 to none)`. The label measured one dimension and a floor needs all
four, so recording it would shrink two published claims. Do not pass `--allow-lower` to
get past this: update the floor from a label that measures all four.

## Learnings

The problem classes from this task are in `.cursor/rules/evals.mdc` under **Controls and
floors**: a control that produces no defect measures nothing, a rebuild that keeps stored
output discards a code change, a stored answer describes text rather than an identifier, a
drift guard must fingerprint what was measured, a structural transform damages more than
its target, and a check must be falsifiable by a quote.

The narrative record is `planning/learnings/F08.md`. It carries the measured findings —
"A metric that cannot fail, measured", "What two paid runs taught", "What a dimension's
number is, and what it is not" — and it was corrected against the current code at S161.

The one lesson that applies beyond this feature: **a metric that cannot fail looks exactly
like a product that never fails.** Every defect this task found was of that shape —
`label_only` rewriting rather than deleting, citation mechanics never running its count,
`sense` and `attribution` both scoring the same fault, a rebuild silently keeping the old
transform. Each one read as a good result until something was measured against a known-bad
case.

## Reality notes

Amended by T53 close-out.

- The public set is `backend/evals/sample/questions.yaml`: 11 questions, 4 `work_in_corpus`, 1 `work_absent`, 6 `general`, all seven kinds present. Its composition is asserted by `TestPublicSet`, so changing the shares means changing that test deliberately.
- The reception variant exists and is honest: `rizal-novel-against-essays` reads *The Social Cancer* against Rizal's own essays, with gold spanning three documents. The corpus has no separate review document, so this is the seam the requirement is met through.
- The diversity-trap question is `tagore-nationalism-against-home`, recognised by `hasDiversityTrap` because Tagore appears in four sample documents.
- The Class B criterion is decided and recorded in `planning/intents/F08.md`: refuse at the checkpoint. A run that answers about an unheld work fails.
- `backend/evals/theory/questions.yaml` is `judging_only: true` and names no corpus, so it can be run anywhere. It is not the set to publish results from.
- Retrieval-only runs are free apart from query embeddings, so the public numbers can be regenerated without a cost decision. A judged public run and any sweep are paid, and the operator sets the cap.
- Publishing requires the sample corpus to be in the database being measured: `make samples-push`. A report generated against a different corpus is not a public-set result, even if the set is public.

Amended by T54 close-out.

- **The ≥ 30 human labels are an operator step and do not exist yet.** T54 shipped `eval labels` and made the report distinguish `source: human` from `source: synthetic`. Publishing results requires a real labels file: generate the skeleton, fill it in before reading any judge report, set `source: human`, and commit it as `backend/evals/sample/labels.yaml`. A report whose calibration says "not human labels" cannot be published as judge reliability.
- **The rubric is scored by answer shape.** `mode` is `grounded` or `research`; the research rubric is the one that matters because research is the only typed path. A proof that shows only grounded scores has not proved the product.
- Calibration marks section fidelity, sense accuracy, dialectical structure, comprehensiveness and critical reflexivity as lower confidence. The published page must carry that caveat rather than presenting one agreement figure.
- The judge prompt is `v7`, and the ungrounded rubric is a separate `v1` prompt; a report's `judge_prompt_version` must match what the page claims it measured with.

Amended by T55 close-out.

- **There are three baselines, not four.** `research`, `grounded`, `plain_llm`. An external-search arm was built and removed: the evaluation must be agnostic to the loaded corpus, so no arm may depend on a corpus-specific service. The proof must not reintroduce one.
- **Research is the primary arm and the expensive one.** `research` drives a real job per question (plan, harvest, write), priced at `researchCostFactor` × a grounded answer in the estimate. Budget accordingly: a research run over the public set is the largest single line in any paid run.
- **The research arm's judged scores are not computed yet.** `evalResearchBaseline` reports the job count, cost and any failure notes, but it does not read the finished report back through the judge. Either wire that here or state plainly in the published page that the research arm's comparison is cost-and-completion only. Do not present a research row as though it carried rubric scores.
- **A sweep's dry run prices cells, not prompt length.** The per-question cost is unknown before retrieval, so the estimate is a cell count. Say so in any run the operator approves.
- **The operator must supply ≥30 human labels** (from T54) before judged numbers are published as calibrated.

