# T50 — Report synthesis

**Status**: Done
**Feature**: F07
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T49
**Next**: T51
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: question → plan review → cited report → export. This task proves the
deliverable: stored evidence becomes a structured report whose every footnote
resolves to an exact passage with a validated quote, followed by a bounded
self-review that can trigger at most two targeted harvest rounds. It follows T49
because the writer cites only stored evidence, and precedes T51 because exports
render the stored report. It adds the report view to the research page.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-05 | started | Pending | InProgress | Report model, footnote validation, reviewer loop | operator |
| 2026-12-05 | completed | InProgress | Done | Report model, writer, reviewer loop, report view | operator |

## Requirements

- [x] Writer step produces a report with: summary; one section per sub-question; synthesis; open questions and contradictions (each side cited); sources list (F07 D7).
- [x] Model output cites evidence ids; code renders them as footnotes numbered by first use, each with source, locator and deep link (F07 D7). `TestAssembleDropsUncitedClaimsAndUnpairedContradictions`.
- [x] Footnote validation in code: a cited id must be this job's evidence; the quote is the one stored at harvest, where it was already checked against the passage; a paragraph with no resolvable citation is dropped; a contradiction needs a citation on each side (F07 D7).
- [x] The writer prompt says the evidence is what the argument is checked against and that a disagreement stays open.
- [x] Contradictions are structured `{claim_a, evidence_a, claim_b, evidence_b, note}` and validated before rendering (F07 D14).
- [x] The writer prompt includes the method body and glossary (F07 D11). `TestWriteStoresOneReport` asserts both reach the prompt.
- [x] A footnote whose source section was truncated is marked in the rendered report and in Markdown (F07 D15).
- [x] The report is stored as structured JSON plus canonical Markdown, keyed by revision (F07 D1). The transition commits after the report write rather than with it; a crash between them re-runs the same revision and overwrites it.
- [x] Self-review returns unsupported claims and gaps. Gaps with a round left and budget left send the job to `harvesting` with that list, then `writing` at the next revision; otherwise `done` (F07 D1, D8).
- [x] Budget exhaustion yields a partial report flagged in the API and in the view.
- [x] Research page report view renders sections, footnotes that link to the source entries, contradictions, open questions and the partial notice (F07 D10).
- [x] Prompts are versioned Dotprompt files; the write version is stored on the report, and spend reaches the usage ledger tagged with the job id.

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `internal/research/` (writer step, reviewer step, footnote validator), `internal/report/` (report model + Markdown canonical form, shared with T51), `prompts/research_write.prompt`, `prompts/research_review.prompt` (names chosen during /task-1-plan), `migrations/` + `queries/` (report storage), `web/src/` (report view).
- Spokes: `harness.mdc`, `genkit.mdc`, `database.mdc`, `astro.mdc`, `go.mdc` logging.
- Pitfall: footnote numbers are assigned in code after validation, never trusted from the model.
- Pitfall: a review round must not re-harvest already stored evidence (T49 dedup key) or double-charge usage.
- Consider splitting during /task-1-plan: writer + validator, self-review loop, report view.
- Reference: `planning/intents/F08.md` (D7, D8, D10), `planning/intents/F03.md` (D5, D10).

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-05
**Codebase snapshot:** `bebf88d` on `T50-report-synthesis`
**Feature:** F07
**Behavior change:** yes
**Irreversible:** no

### Context for executor

The writer sees the plan and the job's evidence, and returns sections that cite evidence ids. Code assigns footnote numbers by first use and renders each definition from the stored evidence row, never from the model. A claim with no valid citation is dropped. A contradiction needs a valid citation on each side or it is dropped.

**Binding choices**

- The writer cites `chunk_id` values, which are unique in a job's evidence for the purposes of a footnote after deduplication. Code builds a map from chunk id to the stored row and numbers footnotes by first appearance.
- A claim is a block paragraph. The report is stored as sections of blocks, plus a Markdown rendering, in `research_reports` keyed `(job_id, revision)`.
- Self-review runs at most twice. The reviewer returns `{unsupported[], gaps[]}`. Gaps that are non-empty and rounds remaining send the job back to `harvesting` with the gap list; otherwise `done`.
- A report produced after the budget was exhausted is flagged `partial`.

### Steps

1. `internal/report` model and footnote rendering with tests.
2. Writer step in `internal/research/write.go`, plus the reviewer.
3. Migration and store for `research_reports`.
4. Report view in the web app.
5. Docs.

### Commit subjects

1. `F07 T50 S1 Record the report synthesis plan.`
2. `F07 T50 S2 Render a report with numbered footnotes.`
3. `F07 T50 S3 Write a report from stored evidence.`
4. `F07 T50 S4 Review a report and harvest its gaps.`
5. `F07 T50 S5 Show the report on the research page.`
6. `F07 T50 S6 Record close-out for report synthesis.`

### Verify commands

- `make verify`

### Pause points

- none

### Out of scope

- Exports, which T51 renders from the same model.

## Test Plan

- Fake writer/reviewer models + fixture evidence; no network.
- Footnote validation table: id not in job evidence; paraphrased quote; valid quote with whitespace/quote-style differences; contradiction with one side uncited; claim with no remaining citation.
- Numbering: footnotes numbered by first use; reused evidence keeps one number; every rendered marker has a definition.
- Structure test: all required sections present; one section per sub-question in plan order.
- Self-review loop: gaps → targeted harvest → revision; stops after 2 rounds; stops when budget exhausted; no gaps → `done`.
- Partial report: budget exhaustion produces a report flagged partial with a clear status.
- Idempotency: re-running the writer step after a crash stores one report version.
- Web report view: build passes; renders footnotes and partial notice (component test if a runner exists).
- Commands: `make verify` (lint + tests, and build when the Makefile wires it); `make test-integration`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] A harvested job ends in `done` with a report containing every required section. `TestWriteStoresOneReport` plus the `done` transition in `reviewStep`.
- [x] Every footnote's quote appears in its passage; invalid citations never reach the stored report.
- [x] Self-review runs at most 2 targeted rounds and respects the budget. `reviewStep` refuses a third round and refuses when spend has reached the budget.
- [x] A budget-exhausted job shows a partial report with a clear status.
- [x] Docs: the research concept page has Report and Progress sections.
- [x] Tests added or updated for new behavior
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `F07 T50 Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

`make verify` green on S1–S5 via the pre-commit hook (lint 0, Go tests, web tests, web build, `go build`). `yarn typecheck` clean.

Security: a report is readable only by the job's owner; another caller gets 404. Footnote text is rendered from the stored evidence row, not from the model. A paragraph without a resolvable citation is dropped rather than shown as sourced. The report view interpolates text, so it is not injected as HTML. No secret, migration, or destructive change.

Observability: `research` logs `approved`, `cancelled`, `plan_updated`, and the worker logs each step; a written report emits a `progress` event with its section count. Report text is not logged.

Dialectic: nothing to capture — session was routine. Footnotes are numbered in code and rendered from stored rows, which is the rule that keeps a fabricated source out of the report.

Downstream: the research concept page has Report and Progress sections. OpenAPI has `ResearchReport` and the report route. T51 renders exports from `internal/report`.

Feature sweep: not last task.

## Files Modified

- `internal/report/report.go`, `report_test.go`
- `internal/research/write.go`, `write_test.go`, `service.go`, `planner_test.go`
- `internal/store/research_reports.go`, `queries/research_reports.sql`, `migrations/00010_research_reports.sql`
- `internal/store/db/research_reports.sql.go`, `models.go`, `querier.go`
- `internal/api/research.go`, `research_test.go`
- `cmd/tributary/serve.go`, `routes_test.go`
- `openapi/tributary.yaml`
- `prompts/research_write.prompt`, `prompts/research_review.prompt`
- `web/src/lib/research.ts`, `web/src/components/ResearchReportView.vue` and its test, `web/src/views/ResearchView.vue`
- `docs/src/content/docs/concepts/research.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Record the report synthesis plan. | `a1b4cb0` |
| S2 | Render a report with numbered footnotes. | `baf61f1` |
| S3 | Write a report from stored evidence. | `b04eeb3` |
| S4 | Review a report and harvest its gaps. | `a9d7b45` |
| S5 | Show the report on the research page. | `f1bf50e` |
| S6 | Record close-out for report synthesis. | — |
| S6 | Record close-out for report synthesis. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

The report is covered by tests. A full run needs a model with a utility and chat hop, so the browser step is optional.

```bash
go test ./internal/report/ ./internal/research/ -count=1
```

Success: both lines end in `ok`. Then, on the local stack with a signed-in session, open `/research`, ask a question, approve the plan, and wait for the state to reach `done`. The Report section shows a summary, one section per sub-question, footnote markers that jump to their source entries, and a Sources list with the quoted span and a Read link. A job that ran out of budget shows the Partial report notice.

## Learnings

Nothing to capture — session was routine. Footnote numbers are assigned in code from stored evidence, so a citation the job does not own cannot reach the page.

## Reality notes

- The writer and reviewer prompts take the method body and glossary from `skills.Catalog.Get`, the same catalog the harvest uses. The model emits evidence ids. Footnotes are rendered in code (F07 D17).
