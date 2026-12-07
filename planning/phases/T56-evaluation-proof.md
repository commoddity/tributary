# T56 — Evaluation proof

**Status**: Pending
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

## Requirements

- [ ] F08 Success 1: `tributary eval run --set backend/evals/sample/questions.yaml` produces retrieval metrics and judged scores for Tributary and baselines, stays under its cap, writes `report.md` + `report.json` (F08 D3, D4, D6, D8)
- [ ] F08 Success 2: the same command against a private set (path outside tracked files) writes only under `backend/evals/out/`; `git status` and the private-term scan show nothing private in tracked files (F08 D2)
- [ ] F08 Success 3: docs Evaluation page shows the latest public-set results (method + numbers + run config + judge agreement) (F08 D9, D5)
- [ ] F08 Success 4: one report compares two models or two rerankers; chosen defaults recorded in the instance configuration and in the docs, docs citing public-set results only (F08 D7)
- [ ] **All three question classes are represented and reported separately.** The public report shows `work_in_corpus`, `work_absent` and `general` as their own rows, not pooled into one number. A pooled score hides the only failure the product actually had — a fully ingested book reported as having no usable passage — behind a healthy average (F08 Question classes)
- [ ] **Class B has a recorded criterion.** By the time F08 closes, the `work_absent` expectation (refuse, answer from secondary material labelled, or abstain) is decided and written in `planning/intents/F08.md`, and every `work_absent` question in the set declares which one it is scored against. The set cannot be scored while this is undefined (F08 Class B)
- [ ] **Class A is a regression gate.** The set contains at least one question about a held work whose terms also appear in many articles about it, and a run where that question reports "no usable passage" fails the proof regardless of its other scores (F08 Retrieval parameters)
- [ ] **Every class is scored on the research rubric, not only recall.** Class A questions carry judged dimensions including dialectical structure, section fidelity and provenance; a report showing Class A scored on retrieval alone is incomplete (F08, "Which classes exercise which rubric dimensions")
- [ ] **The reception variant exists and is scored.** At least one Class A question requires the named work *and* the commentary about it, and the run's report shows both were cited. A Class A report that only ever cites the book on such a question fails, because the corpus held the commentary and the plan did not read it
- [ ] Every paid run: dry-run estimate first, explicit `--max-cost` (default US$2), operator's explicit yes before it starts; never in CI (F08 Constraint)
- [ ] Product path re-walked on the local stack against F01–F08 Success: sample ingest idempotent; search with locators/deep links and reranker fallback; MCP tools; streamed chat with verified citations and honest abstention; sign-in, 401/403, daily limit and spending cap; research plan → approve → report with valid footnotes → Markdown/print/EPUB export
- [ ] Gaps found are fixed with the smallest change in the owning package, each with a failing test first; no new features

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

## Test Plan

- Each gap fix starts from a test that fails for the intended reason (fakes only; DB-backed tests via `make test-integration`).
- `make verify` and `make test-integration` green on the local stack.
- Product walk is manual on the local Compose stack with the sample corpus, one checklist line per F01–F08 Success bullet, result recorded in Verification.
- Paid runs (public-set eval, sweep, chat/research walk against real providers) are operator steps: pause point, dry-run first, explicit cost cap, operator's explicit yes. The executing agent must not run a paid eval or paid walk without that yes.
- `scripts/check-private-terms.sh --all` passes; `git status` shows no files under `backend/evals/out/` or from a private set.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] Every F08 Success bullet checked with evidence (report paths, docs page, config diff)
- [ ] Docs site shows public-set results; chosen default model and reranker recorded in config and docs
- [ ] Product path (ingest → search → MCP → chat → sign-in + limits → research + export → eval) walked on the local stack; every gap fixed or filed as a new task
- [ ] Every paid run had a dry-run, an explicit cap and the operator's yes; none exceeded its cap
- [ ] Docs, README and `planning/FUTURE.md` updated for the final operator story and deferred F08 items
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F08 T56 Sn One sentence.`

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
| | | |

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

