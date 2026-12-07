# T53 — Eval runner

**Status**: Done
**Feature**: F08
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T52
**Next**: T54
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

Deliver the evaluation core: the YAML question-set format and loader, pure retrieval metric functions (recall@5/10/20, nDCG@10, MRR at document and chunk level with per-kind and per-content-type breakdowns), the neutral public set `backend/evals/sample/questions.yaml` over the sample corpus, and a first `tributary eval run` that runs retrieval for every question, enforces the cost cap and dry-run estimate, and writes deterministic `report.md` + `report.json`. It comes first in F08 because judging (T54) and baselines (T55) reuse its format, runner, output guard and report; it is retrieval-only so it needs nothing beyond F02 (INDEX note: may start after T18 with human approval).

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-07 | closed | Planned | Done | Execution plan written; ten reality notes recorded (existing `backend/evals` treated as a head start, no metrics, unpriced cap, unignored default output, no commentary docs in the sample corpus) | |
| 2026-12-07 | complete | Planned | Done | Ten product slices plus close-out; `make verify-all` green including integration and e2e | |

## Requirements

- [ ] Question-set YAML per question: `id`, `question`, `kind` (`lookup` | `multi_hop` | `temporal` | `comparative` | `theory` | `attribution` | `unanswerable`), `class` (`work_in_corpus` | `work_absent` | `general`), `content_types[]`, `gold` (`{provider, external_id}` list, optional `chunk_ids`/locators), `notes`, `difficulty`, `flags[]`, `mode` (`quick` | `research`); `class` is a separate axis from `kind` because the same question shape measures different things depending on whether the corpus holds the work it names (F08 D1, Question classes); loader validates and rejects unknown kinds/classes/modes, duplicate ids, missing gold on answerable questions
- [ ] `work_absent` questions carry `expected_behaviour` (`refuse` | `answer_from_secondary` | `abstain`), so a run records which criterion it was scored against. The criterion itself is decided before any such question is written (F08 Class B)
- [ ] Public set `backend/evals/sample/questions.yaml` committed, covers only the public-domain sample corpus, every kind represented, and **every class represented at roughly the intended share: ~30% `work_in_corpus`, ~10% `work_absent`, ~60% `general`** (F08 Question classes, "How the set is composed")
- [ ] The set includes at least one `work_in_corpus` question whose named work's terms also appear in many short articles about it, because that is the case that separates a useful diversity policy from one that hides the answer (F08 Retrieval parameters)
- [ ] The set includes at least one `work_in_corpus` question that must read the named work **against commentary** the corpus holds about it, with gold spanning both, so the class exercises contradiction integrity and secondary attribution rather than recall alone (F08 Class A, "Which classes exercise which rubric dimensions")
- [ ] Private sets read from a path given on the command line or in config, outside tracked files; reports for any set outside `backend/evals/sample/` go only under `backend/evals/out/` (gitignored); runner refuses any other output dir for them and never writes private questions, answers or ids into tracked files (F08 D2)
- [ ] Pure metric functions: recall@5/10/20, nDCG@10, MRR at document level and chunk level where gold chunks exist; breakdowns per `kind`, per `class` and per `content_type`; `unanswerable` and `work_absent` questions excluded from recall (scored on judged behaviour later) (F08 D3, Question classes)
- [ ] `tributary eval run --set <path> [--max-cost 2.00] [--dry-run]` runs retrieval per question via the internal retrieval interface; flags `--baselines`/`--models` parsed and rejected as not-yet-supported until T54/T55 (F08 D8)
- [ ] Cost cap: default US$2; dry-run prints the estimate (reranker/embedding query calls) and exits; a real run stops before exceeding the cap and marks the report partial (F08 Constraint)
- [ ] Outputs `report.md` + `report.json`; deterministic given the same retrieved ids (sorted keys/rows, fixed rounding); report records run config: retrieval settings, reranker, embedding model, set path hash, versions (F08 D8, Quality bar)
- [ ] Docs Evaluation page skeleton: method (what an eval set is for: retrieval, answer quality, abstention, comparison, regression) and question format; results section placeholder (F08 D9)

## Planned follow-on: planning against the real corpus

Found while running live synthesis questions. The planner names works from model
memory, so a plan about a topic the corpus covers well still names books the
library does not hold — a six-work plan had one held work, and the card listed
that one under "Sources it will read". The reader's question then was "why is
there always only one main source?". Two mitigations shipped: a plan's held works
are scoped when there are at least two, and the corpus preview is addable from the
Modify panel. Neither fixes the cause.

The cause is that `DraftPlan` receives only facet topics, never the works the
corpus holds. A candidate fix is to pass a short list of relevant held titles —
from the same search that produces the plan card's preview — so the planner names
books that can be read. **This belongs here rather than in F10 or F11** because it
changes plan quality and its effect is only knowable by measurement: the question
"does seeding the planner with held titles produce better plans?" needs an eval
set, a rubric for plan quality, and a before/after comparison. Shipping it on
intuition risks a planner that names plausible-looking local titles to please the
prompt, which would be harder to notice than the current mismatch.

Record it as an eval dimension when the judging task lands (T54): plan quality
over a corpus the question clearly covers, scored on whether the named works exist
and whether the sub-questions would find evidence.

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `backend/evals/` (set loader, metrics, runner, report, output guard), `backend/evals/sample/questions.yaml`, `backend/cmd/tributary` `eval run` subcommand, docs Evaluation page.
- Spokes: `evals.mdc`, `private-material.mdc` (`backend/evals/**`), `go.mdc`, `docs.mdc`, `retrieval.mdc` (retriever interface) logging (`cmd/**`).
- Pitfall: "Private questions leak into tracked outputs" — default output `backend/evals/out/`, guard rejects tracked dirs for non-public sets; the private-term scan is the backstop only.
- Pitfall: "Order assumed from a map" — breakdowns are maps; sort before rendering.
- Pitfall: the INDEX Layer is L3 (pure core) but this task also ships the CLI runner and cost guard; keep metrics pure and the runner thin over a consumer-declared `Retriever` interface.
- Reference: `planning/intents/F08.md` (D1–D3, D8, D9), `.cursor/rules/evals.mdc`.

## Reality notes (recorded by `/task-1-plan`, 2026-12-07)

Read against `main` at `600cab8` on branch `T53-eval-runner`. These differ from what
the stub assumed.

1. **`backend/evals/` already exists and is not part of this task's commit trail.**
   It was built outside the task system (PR #13, plus the repo move in `15ac99c`)
   and has no `F08` commit. It ships: `set.go` (kind taxonomy, strict-ish loader),
   `judge.go` (8 judged dimensions + code-scored citation mechanics),
   `report.go` (report.md/report.json writer), `run.go` (answer → judge loop with
   a per-question cost cap), `cmd/tributary/eval.go` (`eval run` with `--set`,
   `--out`, `--max-cost`, `--judge-role`, `--dry-run`) and
   `backend/evals/theory/questions.yaml` (8 questions). Per decision Q2 this is
   treated as a genuine head start: F08 extends it, and every acceptance
   criterion gets its own test regardless of what already passes.
2. **`class`, `gold`, `content_types`, `difficulty`, `mode` and
   `expected_behaviour` are absent from the loader.** `yaml.Unmarshal` is not
   strict, so a set declaring them parses and silently drops them (verified by a
   throwaway test in this session). The docs page already documents `class` and
   `expected_behaviour` as working, so it currently overstates the code.
3. **There are no retrieval metrics anywhere in the tree.** No `recall`, `nDCG`
   or `MRR` symbol exists outside `backend/corpus/html_strategies.go` (unrelated).
   The docs page says so under "Known limits".
4. **The cost cap can be silently disabled.** `model.Usage.WithCost` returns
   `Cost{}` for a model with no `PriceRow`, and `--max-cost` is only a
   *stop-before-next-question* check. `tributary.local.yaml` (preferred by
   `scripts/dev-up.sh`) and `tributary.example.yaml` both have **no `prices:`
   block**; only the untracked `tributary.yaml` prices `deepseek/deepseek-flash`.
   On the dev stack every question costs `$0.00` and the cap never fires. Per
   decision Q4 this becomes a hard error.
5. **`--out` defaults to `evals/out`, which is not gitignored.** Only
   `backend/evals/out/` is (`.gitignore:70`). A private report written with the
   default lands in tracked space. The default becomes `backend/evals/out`.
6. **`--dry-run` makes no retrieval call**, so it cannot estimate answer cost —
   prompt cost depends on retrieved section length. It currently prints only
   `2 × questions` calls.
7. **The public sample corpus has no separate commentary document.** 15 files:
   three translated novels, nine short stories/essays, one podcast episode, one
   video. So the stub's "at least one `work_in_corpus` question that must read the
   named work *against commentary* the corpus holds" cannot mean a review
   document. It **is** satisfiable honestly: *The Social Cancer* (Rizal, novel) and
   *The Indolence of the Filipino* / *The Philippines a Century Hence* (Rizal's own
   essays, the latter citing Blumentritt) are distinct documents by one author
   about one colonial condition. That is a real "work against its reception"
   seam without inventing data. No sample file is added or edited by this task.
8. **`search.Hit` carries `Provider` and `DocumentID` but not `external_id`.**
   `store.FindDocument(ctx, provider, externalID) (int64, error)` resolves gold
   `{provider, external_id}` to a document id before scoring, and
   `ListChunksByDocument` returns `(id, ordinal)` so chunk-level gold can be
   written as ordinals rather than database ids.
9. **`Limit` is capped at the configured `keep` (12).** Recall@20 measured through
   the default request would report the diversity cap, not retrieval. The metric
   path must raise `Limit` and lift `MaxPerDocument`.
10. **Numbering note.** `F07 T53` is claimed by 79 commits of F07 polish work; the
    INDEX has always meant `T53` for this task. `T54–T57` cannot absorb F08
    because `T57` belongs to F09. F08 therefore stays `T53–T56` and this file's
    commits are the first genuine `F08 T53` ones. Recorded as a naming decision,
    not a defect.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-07
**Codebase snapshot:** `600cab8` on `T53-eval-runner`; `make verify` green.
**Feature:** F08
**Execute model:** medium/small (default) — pure functions and thin wiring.
**Behavior change:** yes
**Irreversible:** no (no paid call is made by this task; see Pause points)

### Context for executor

Goal: extend `backend/evals` from "answers and judgments" into a **retrieval
evaluation** with a strict question-set contract, and make the cost cap and output
path safe. This task makes **no paid call and needs no database except where a test
says `integration`**. Judging already exists and stays; this task does not add
rubric dimensions (that is T54).

Key files:
- `backend/evals/set.go` — add `Class`, `Gold`, `ExpectedBehaviour`,
  `ContentTypes`, `Difficulty`, `Mode`; validate strictly.
- `backend/evals/metrics.go` — **new**, pure: recall@k, nDCG@10, MRR, doc + chunk.
- `backend/evals/retrieval.go` — **new**, the retrieval-only loop over a
  consumer-declared `Retriever`.
- `backend/evals/report.go` — add metric sections and run config; keep determinism.
- `backend/evals/paths.go` — **new**, the output-path guard.
- `backend/evals/sample/questions.yaml` — **new**, the public set.
- `backend/cmd/tributary/eval.go` — default `--out`, price preflight, reject
  `--baselines`/`--models`, `--retrieval-only`.
- `docs/src/content/docs/evaluation.md` — correct the two claims the code does not
  meet, then document the set format and metrics.

Invariants:
- Metric functions are pure, table-tested against hand-computed values, and never
  iterate a map for ordered output (`go.mdc`).
- No test calls a paid API; fakes only. DB-backed assertions carry
  `//go:build integration`.
- Private material never reaches tracked files; the guard is the enforcement, the
  scan is the backstop (`private-material.mdc`).
- Examples stay neutral (`private-material.mdc`).

Binding decisions from the planning session:
- **Q3:** `work_absent` criterion is **refuse at the checkpoint**, recorded in
  `planning/intents/F08.md` Class B. A pass must name the work.
- **Q4:** a model with no price row is a **hard error** before any call.
- **Q6:** metrics read the retriever directly with `Limit` raised; the chat path is
  only for judged answers.

### Steps

1. Record the Q3 decision in `planning/intents/F08.md` Class B (choose criterion 1,
   refuse at the checkpoint, and say why), and correct the two docs claims that the
   code does not meet (`class`/`expected_behaviour` are not loaded; no retrieval
   metrics). → verify: `git diff` shows the intent and page changed, no code touched.

2. **Failing test:** `backend/evals/set_test.go` table case — a set whose question
   declares `class: work_absent`, `expected_behaviour: refuse` and a `gold` list
   loads with those fields populated; a set with `class: nonsense`, a missing
   `class`, a `work_absent` question with no `expected_behaviour`, or an answerable
   question with no `gold` is rejected naming the question id. → verify: fails now,
   because the fields do not exist and unknown ones are dropped.

3. Implement the contract in `set.go`: `Class`, `ExpectedBehaviour`, `ContentTypes`,
   `Difficulty`, `Mode`, `Gold` (`Provider`, `ExternalID`, `ChunkOrdinals`), closed
   sets for each enum, and strict decoding (`KnownFields(true)`) so an unknown key
   is a load error rather than a silent drop. → verify: step 2's test passes.

4. **Failing test:** `backend/evals/metrics_test.go`, pure table tests —
   perfect/empty/partial retrieval, duplicate ranks, `k` larger than the result
   list, doc-level vs chunk-level, and `unanswerable`/`work_absent` excluded from
   recall. Hand-computed expected values in the table. → verify: fails (no
   `metrics.go`).

5. Implement `metrics.go`: `RecallAt(ranked, gold, k)`, `NDCGAt10`,
   `MRR`, returning sorted breakdown structs keyed by kind, class and content type.
   → verify: step 4 passes.

6. **Failing test:** `backend/evals/retrieval_test.go` with a fake retriever —
   the retrieval loop requests `Limit >= 20` and lifted `MaxPerDocument`, scores
   every answerable question, records `work_absent`/`unanswerable` as
   `not scored`, and makes zero model calls. → verify: fails (no `retrieval.go`).

7. Implement `retrieval.go` over a consumer-declared `Retriever` interface and wire
   `--retrieval-only` in `eval.go`. Resolve gold `{provider, external_id}` through a
   small `DocumentResolver` interface so the pure loop stays database-free and is
   faked in tests. → verify: step 6 passes; `make verify` green.

8. **Failing test:** `backend/evals/paths_test.go` — a set under
   `backend/evals/sample/` may write to any explicit dir; a set outside it is
   allowed only under `backend/evals/out/`; `docs/`, the repo root, and `evals/out`
   are refused with an error naming the reason. → verify: fails.

9. Implement `paths.go` and move the `--out` default to `backend/evals/out`.
   → verify: step 8 passes.

10. **Failing test:** cost preflight — a runner whose models have no price row
    refuses to start with an error naming the provider/model; with rows present it
    starts, and `--dry-run` prints the rows and makes zero retrieval and zero model
    calls. → verify: fails.

11. Implement the preflight in the runner and the dry-run estimate that includes
    retrieval calls. → verify: step 10 passes.

12. Write `backend/evals/sample/questions.yaml` over the existing 15 sample
    documents: every `kind` represented, classes at roughly 30/10/60
    `work_in_corpus`/`work_absent`/`general`, one question naming a work whose terms
    also fill the essays about it (the diversity trap), and one `work_in_corpus`
    question reading *The Social Cancer* against Rizal's own essays so gold spans
    both. Gold uses `{provider: sample, external_id}` only. Also add a loader test
    asserting the committed set parses and meets the class-share and
    every-kind-present requirements. → verify: `go test ./backend/evals/ -run TestPublicSet` passes.

13. Add the report's metric and run-config sections (`report.go`): retrieval
    scores per class/kind/content type, and a run block naming embedding model,
    reranker, retrieval settings, set path hash and prompt versions. Add the
    byte-identical determinism test across two runs of the same fake results.
    → verify: determinism test passes and a second run produces the same bytes.

14. Reject `--baselines` and `--models` as not-yet-supported (clear error, exit 2)
    and document the retrieval-only invocation, the set format and the metrics on
    `docs/src/content/docs/evaluation.md`. → verify: a test asserts the flags exit
    non-zero with the "not supported until …" message; docs page builds.

15. Run `make verify`. → verify: green.

### Tests to add
- `set_test.go`: enum validation, strict unknown-key rejection, gold required on
  answerable classes, `expected_behaviour` required on `work_absent`, duplicate ids,
  and the committed public set's shape (every kind, class shares, reception pair).
- `metrics_test.go`: hand-computed recall@5/10/20, nDCG@10, MRR; doc vs chunk;
  duplicates; `k` larger than results; empty gold; exclusion of unanswerable.
- `retrieval_test.go`: query widening (`Limit`, `MaxPerDocument`), zero model calls,
  not-scored classes recorded as such.
- `paths_test.go`: public vs private output guard, including the `evals/out` trap.
- `cost_test.go`: missing price row is an error; dry-run makes no calls.
- Determinism test: same fake results twice → identical bytes.

### Commit subjects
1. `F08 T53 S1 Record the absent-work criterion and the evaluation facts.`
2. `F08 T53 S2 Load the question class and the gold items.`
3. `F08 T53 S3 Reject a question set that omits its class or its gold.`
4. `F08 T53 S4 Score recall, nDCG and MRR over ranked ids.`
5. `F08 T53 S5 Run retrieval alone without calling a model.`
6. `F08 T53 S6 Confine a private report to the ignored output directory.`
7. `F08 T53 S7 Refuse to start when a model has no price.`
8. `F08 T53 S8 Commit the public question set over the sample corpus.`
9. `F08 T53 S9 Report the retrieval scores and the run configuration.`
10. `F08 T53 S10 Say which evaluation flags are not built yet.`
11. `F08 T53 S11 Document the question format and the retrieval scores.`

### Verify commands
- `make verify`
- `go test ./backend/evals/ -count=1`
- `go test -tags integration -p 1 -count=1 ./backend/evals/` (only if any integration
  test is added; the resolver path may need one)

### Risks / pitfalls
- **Silent field drop.** The current loader accepts anything; strict decoding is the
  fix and must be proven by a test, or a typo'd `class` measures nothing.
- **Recall measuring the diversity cap.** Without raising `Limit` and lifting
  `MaxPerDocument`, recall@20 reports the configured `keep: 12`.
- **`$0.00` run.** A missing price row is indistinguishable from a free call. This is
  the single most expensive possible bug in a paid feature.
- **The `evals/out` trap.** The old default is untracked-but-not-ignored; a private
  report there becomes a staged file.
- **Order from maps.** Breakdowns are maps; sort every rendered row.
- **Do not edit the sample corpus.** The reception variant is satisfied by the Rizal
  novel-plus-essays seam; adding files would require `PROVENANCE.md` and
  `wantFiles` edits and is out of scope here.

### Pause points
- None for this task: no paid call, no schema change, no auth change. A real paid run
  is T54/T56 and is a human step with its own cap.

### Out of scope
- Rubric dimensions for completeness, citation precision, abstention and
  `work_absent` honesty — T54.
- Judge calibration and the human-labelled subset — T54.
- Baselines (`plain_llm`, `external_search`, quick, research) and model/reranker
  sweeps — T55.
- Research-mode evaluation runs and the auto-approve path — T55.
- Adding documents to the sample corpus.
- Publishing results on the docs site — T56.

### Execute model recommendation
- medium/small (default) — the hard parts are pure functions with hand-computed
  expectations and a path guard; no design invention is required.

## Test Plan

- Metric functions table-tested against hand-computed values (perfect, empty, partial, duplicate ids, k larger than results, doc vs chunk level, unanswerable exclusion).
- Loader table tests: valid set, unknown kind, duplicate id, missing gold, bad mode.
- Runner tested with a fake retriever: no network, no paid calls; cost guard stops at the cap; dry-run makes zero retrieval calls.
- Determinism test: same fake results → byte-identical `report.md` and `report.json` across runs.
- Path-guard test: a set outside `backend/evals/sample/` with an output dir inside the tracked tree (e.g. `docs/`, repo root) is refused; `backend/evals/out/` accepted.
- Manual (operator): `tributary eval run --set backend/evals/sample/questions.yaml --dry-run`, then a real run against the local stack only after the operator's explicit yes and cost cap when a paid reranker is configured. The executing agent must not run a paid eval itself.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] `eval run --set backend/evals/sample/questions.yaml` on the local stack writes `report.md` + `report.json` with recall@5/10/20, nDCG@10, MRR (doc + chunk level) and per-kind/per-content-type breakdowns
- [x] `--dry-run` prints a cost estimate and makes no retrieval or paid calls; a real run never exceeds `--max-cost` (default 2.00)
- [x] A private set path yields output only under `backend/evals/out/`; attempts to write elsewhere in the tracked tree fail with a clear error
- [x] Two runs over the same retrieved ids produce identical reports
- [x] Public set is neutral and passes the private-term scan
- [x] Docs Evaluation page (method + question format) added in this task
- [x] Tests added or updated for new behavior
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `F08 T53 Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

Run in this chat on branch `T53-eval-runner`.

- `make verify` — green after every commit. Includes `golangci-lint run ./backend/...` (0 issues), `go test ./backend/...`, `sqlc` drift check, ERD check, web build, and the fixture/private term scans.
- `go test ./backend/evals/ -count=1` — green. Covers the strict set contract, the metric tables, the retrieval loop, the output guard and the price preflight.
- `go test -tags integration -run TestRetrievalScoringOverSeededDocuments ./backend/evals/` — green against the local database. Seeds two documents, resolves gold from `{provider, external_id}`, runs the real `search.New` pipeline, and asserts recall@5 = 1 and MRR = 1.
- `go run ./backend/cmd/tributary eval run --set backend/evals/sample/questions.yaml --retrieval-only` — the reported default is `backend/evals/out`, no model is called.
- `go run ./backend/cmd/tributary eval run --set … --baselines plain_llm` — exits 2 with "not supported yet".
- `scripts/check-private-terms.sh --all` — clean, including the new public set.
- `corepack yarn build` in `docs/` — 56 pages built.
- `./scripts/check-private-terms.sh --all` — clean.

No paid call was made by this task. The retrieval-only path costs only query embeddings, and the integration test uses the fake embedder.

## Files Modified

Product:
- `backend/evals/set.go` — `Class`, `ExpectedBehaviour`, `Mode`, `Difficulty`, `GoldItem`, `JudgingOnly`, strict decoding, gold/behaviour validation.
- `backend/evals/metrics.go` — **new**: recall, nDCG, MRR, `ScoreQuestions`, stable document/chunk keys.
- `backend/evals/retrieval.go` — **new**: the retrieval-only runner, gold resolver seam, run filters.
- `backend/evals/paths.go` — **new**: the public/private output guard.
- `backend/evals/cost.go` — **new**: the unpriced-model refusal.
- `backend/evals/report.go` — retrieval scores, per-class/kind/content-type breakdowns, `RunConfig`.
- `backend/evals/sample/questions.yaml` — **new**: the public set, 11 questions.
- `backend/evals/theory/questions.yaml` — declared `judging_only` and a `class` per question; removed a dead top-level `flags` key.
- `backend/cmd/tributary/eval.go` — `--retrieval-only`, rejected `--baselines`/`--models`, price preflight, resolved output dir, honest dry-run.
- `backend/cmd/tributary/build.go` — `newRetrieverWithKeep` so recall@20 is measurable.

Tests:
- `backend/evals/set_contract_test.go`, `metrics_test.go`, `metrics_rank_test.go`, `retrieval_test.go`, `paths_test.go`, `cost_test.go`, `report_metrics_test.go`, `sample_test.go` — **new**.
- `backend/evals/retrieval_integration_test.go` — **new**, `//go:build integration`.
- `backend/evals/evals_test.go`, `backend/cmd/tributary/main_test.go`, `backend/config/config_test.go` — updated to the new contract.

Config and docs:
- `tributary.example.yaml` — `models.prices` block.
- `docs/src/content/docs/evaluation.md` — two kinds of run, retrieval metrics, the set format, corrected limits.
- `docs/src/content/docs/reference/cli.md` — corrected the evaluation line.

Planning:
- `planning/intents/F08.md` — the Class B criterion, decided.
- `planning/phases/T53-eval-runner.md`, `planning/phases/INDEX.md`.

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Record the absent-work criterion and the evaluation facts. | `b713543` |
| S2 | Load the question class and the gold items. | `9bf8de3` |
| S3 | Score recall, nDCG and MRR over ranked ids. | `73a0908` |
| S4 | Run retrieval alone without calling a model. | `386530c` |
| S5 | Confine a private report to the ignored output directory. | `93b8bf7` |
| S6 | Refuse to start when a model has no price. | `6dbd645` |
| S7 | Commit the public question set over the sample corpus. | `fca85ba` |
| S8 | Report the retrieval scores and the run configuration. | `75b9136` |
| S9 | Say which evaluation flags are not built yet. | `6255a27` |
| S10 | Prove retrieval scoring against the local database. | `0bf9f1b` |
| S11 | Record close-out for the evaluation runner. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

Retrieval scoring is free apart from query embeddings, so it can be run without a cost decision.

1. Start the database and migrate.

   ```bash
   make stack-db
   make migrate
   ```

   Success: `migrate` exits 0.

2. Dry-run the public set. This makes no call at all.

   ```bash
   go run ./backend/cmd/tributary eval run --set backend/evals/sample/questions.yaml --dry-run
   ```

   Success: it prints `Out: backend/evals/out`, a retrieval line naming how many questions are searched and how many have nothing to find, and ends `No model was called.`

3. Run retrieval scoring for real.

   ```bash
   export TRIBUTARY_DB__URL='postgres://tributary:tributary@127.0.0.1:5432/tributary?sslmode=disable'
   go run ./backend/cmd/tributary eval run --set backend/evals/sample/questions.yaml --retrieval-only
   ```

   Success: a line like `retrieval: 8 scored, 3 excluded; recall@5 …, nDCG@10 …, MRR …`, then `report: backend/evals/out/report.md`. Recall is low if the local database does not hold the sample corpus; that is a fact about the database, not a fault. Push the samples first with `make samples-push` if you want the public numbers.

4. Open `backend/evals/out/report.md`.

   Success: a `## Retrieval` section with recall at 5/10/20, nDCG@10, MRR, and three breakdown tables — by class, by kind and by content type. The class table lists `work_in_corpus` before `work_absent` before `general`, and the run config line above names the embedder, the reranker and the set.

5. Confirm a private set cannot write into the tracked tree.

   ```bash
   cp backend/evals/sample/questions.yaml /tmp/private.yaml
   go run ./backend/cmd/tributary eval run --set /tmp/private.yaml --out docs --retrieval-only
   ```

   Success: exit 2, with `is private, so its report may only be written under backend/evals/out`.

6. Confirm an unpriced model stops a judged run before it spends anything. Remove every `models.prices` row from a copy of the config and point `--config` at it.

   Success: exit 1, with `no price for <provider>/<model>, so the cost cap could not be enforced`.

## Learnings

The lesson worth carrying is the **prose-length floor**, recorded in `.cursor/rules/evals.mdc`: a fixture shorter than `chunk.MinProseChars` is legitimately excluded from a prose-only search, so a retrieval test with a short body asserts against filtering rather than retrieval. It cost three debug cycles here and will cost the same to anyone who repeats it. Two related facts went in at the same time: recall@20 needs the retriever's `keep` raised or the request is rejected, and `search.Hit` identifies a document by `DocumentID` alone — `Provider` echoes the request filter.

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*
