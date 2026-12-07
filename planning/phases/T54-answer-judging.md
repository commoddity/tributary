# T54 — Answer judging

**Status**: Pending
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
1. `F08 T54 S1 One imperative sentence.`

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

- The set contract already ships: `class`, `gold`, `expected_behaviour`, `mode`, `content_types`, `difficulty`, strict decoding. Do **not** re-add them. The loader rejects an unknown key, so extending `Question` needs the matching `yaml` tag or every committed set breaks.
- A judging-only set declares `judging_only: true` and may omit gold. The shipped `theory/questions.yaml` is one, and every question in it already carries `class: general`.
- `evals.RequirePrices` already refuses a run whose model has no price row, and it is wired into `eval run` before any call. Extend it to the judge role if judging uses a model the chat chain does not list.
- `RunConfig` in `report.go` is where a run's reproducibility record lives. Recording judge model and prompt version belongs there.
- The cost cap is checked before each question in `Run.runOne`'s caller, not inside a step. Judge and answer calls are both priced through `Usage.WithCost`, so a new call type must return `Usage` or the cap silently misses it.
- The report's breakdown ordering is `groupRank` in `report.go`, not alphabetical. Add a new dimension's rendering there rather than sorting inline.

