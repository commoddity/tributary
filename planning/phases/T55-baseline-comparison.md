# T55 — Baseline comparison

**Status**: Pending
**Feature**: F08
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T54
**Next**: T56
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Make one `eval run` compare Tributary against baselines and against itself across components: plain LLM with no retrieval, a generic external search API adapter, Tributary quick mode, and Tributary research mode on a subset; plus sweeps over lists of chat models and rerankers ranked by quality per cost in a single report. It follows T54 because comparisons rank judged scores and T53 retrieval metrics, and precedes T56, which uses these reports to pick and record defaults.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] `--baselines` accepts `plain_llm`, `external_search`, `quick`, `research`; unknown names rejected (F08 D6, D8)
- [ ] `plain_llm`: same model as Tributary, no retrieval; judged on the quick rubric (citation dimensions score as absent) (F08 D6a)
- [ ] `external_search`: configurable HTTP endpoint returning item ids, mapped to `{provider, external_id}`; retrieval metrics only; endpoint URL and credentials from config, never logged or written to reports (F08 D6b)
- [ ] `quick` and `research` (subset: `mode: research` questions) run through Tributary; research runs proceed without a human checkpoint in eval mode and stay inside the research budget (F08 D6c–d)
- [ ] `--models` and a reranker list sweep components; report ranks variants by quality per cost and shows side-by-side retrieval and judged scores (F08 D7)
- [ ] Combined dry-run estimate across all baselines × variants; one `--max-cost` cap for the whole run, default US$2 (F08 Constraint, D8)
- [ ] Reports stay deterministic (stable variant and baseline order, fixed rounding) and record every variant's model, provider, reranker, prompt and config versions; private-set comparisons only under `backend/evals/out/` (F08 Quality bar, D2)

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `backend/evals/` (baseline interface + adapters, sweep runner, ranking, report comparison tables), config keys for the external search adapter and sweep lists, `backend/cmd/tributary` eval flags.
- Spokes: `evals.mdc`, `harness.mdc` (research job engine, checkpoint), `retrieval.mdc` + `reranker.mdc` (per-run reranker override), `genkit.mdc` (per-run model override), `security.mdc`/ not needed unless the adapter grows an inbound surface; `private-material.mdc`, `go.mdc`.
- Pitfall: "Private questions leak into tracked outputs" — the external search endpoint likely identifies the operator's existing search; keep it in private config only and out of reports' tracked copies.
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

- [ ] One report compares `plain_llm`, `external_search`, `quick` and `research` (subset) on the same set
- [ ] One report compares two chat models or two rerankers and ranks them by quality per cost
- [ ] Dry-run shows the full-matrix estimate; a real run never exceeds `--max-cost`
- [ ] External search endpoint and credentials never appear in logs or tracked files
- [ ] Docs Evaluation page and CLI/configuration reference updated (baselines, sweep flags, adapter config)
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F08 T55 Sn One sentence.`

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

