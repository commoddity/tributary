# T53 — Eval runner

**Status**: Pending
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
1. `F08 T53 S1 One imperative sentence.`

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

- Metric functions table-tested against hand-computed values (perfect, empty, partial, duplicate ids, k larger than results, doc vs chunk level, unanswerable exclusion).
- Loader table tests: valid set, unknown kind, duplicate id, missing gold, bad mode.
- Runner tested with a fake retriever: no network, no paid calls; cost guard stops at the cap; dry-run makes zero retrieval calls.
- Determinism test: same fake results → byte-identical `report.md` and `report.json` across runs.
- Path-guard test: a set outside `backend/evals/sample/` with an output dir inside the tracked tree (e.g. `docs/`, repo root) is refused; `backend/evals/out/` accepted.
- Manual (operator): `tributary eval run --set backend/evals/sample/questions.yaml --dry-run`, then a real run against the local stack only after the operator's explicit yes and cost cap when a paid reranker is configured. The executing agent must not run a paid eval itself.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] `eval run --set backend/evals/sample/questions.yaml` on the local stack writes `report.md` + `report.json` with recall@5/10/20, nDCG@10, MRR (doc + chunk level) and per-kind/per-content-type breakdowns
- [ ] `--dry-run` prints a cost estimate and makes no retrieval or paid calls; a real run never exceeds `--max-cost` (default 2.00)
- [ ] A private set path yields output only under `backend/evals/out/`; attempts to write elsewhere in the tracked tree fail with a clear error
- [ ] Two runs over the same retrieved ids produce identical reports
- [ ] Public set is neutral and passes the private-term scan
- [ ] Docs Evaluation page (method + question format) added in this task
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F08 T53 Sn One sentence.`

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

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*
