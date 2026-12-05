# T50 — Report synthesis

**Status**: InProgress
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

## Requirements

- [ ] Writer step produces a report with: summary; one section per sub-question; synthesis; open questions and contradictions (each side cited); sources list (F08 D7).
- [ ] Model output cites evidence ids; code renders them as footnotes numbered by first use, each with source, locator and deep link (F08 D7; F02 D7).
- [ ] Footnote validation in code: each cited id is evidence of this job; quote re-checked against passage text after normalization; invalid citations dropped and logged; claims left without a valid citation removed or flagged (policy chosen during /task-1-plan); a contradiction entry needs at least one valid citation per side (F08 D7; `harness.mdc`).
- [ ] Writer instructions: attribute claims to sources; label general knowledge; keep tensions open rather than resolving them (F08 D7; F03 D5).
- [ ] Contradictions are structured `{claim_a, evidence_a, claim_b, evidence_b, note}`; code validates each side against this job's evidence before rendering, so "keep tensions open" is enforced rather than instructed (F08 D14).
- [ ] The writer prompt includes the method body and glossary, so a contested term is used in its declared sense (F08 D11).
- [ ] A footnote whose source section was truncated at the context budget is marked as such in the rendered report (F08 D15).
- [ ] Report stored (structured form + canonical Markdown; storage shape chosen during /task-1-plan), versioned per revision; report write + transition in one transaction (F08 D1).
- [ ] Self-review: reviewer prompt returns unsupported claims and gaps as JSON; gaps + round < 2 + budget left → `reviewing → harvesting` (T49 targeted mode) → `writing` revision; else → `done` (F08 D1, D8).
- [ ] Budget exhaustion yields a partial report with a clear status shown to the user; how the writer's own spend is reserved when harvest exhausts the budget chosen during /task-1-plan (F08 D2, Success).
- [ ] Research page report view: rendered sections, footnotes linking to citation cards/deep links (reuse F03 citation components), partial-report notice (F08 D10).
- [ ] Prompts versioned Dotprompt files; versions stored with the report; usage tagged with job id (F03 D4, D6).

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

- [ ] A harvested job ends in `done` with a report containing every required section.
- [ ] Every footnote's quote appears in its passage; invalid citations never reach the stored report.
- [ ] Self-review runs at most 2 targeted rounds and respects the budget.
- [ ] A budget-exhausted job shows a partial report with a clear status.
- [ ] Docs: research mode concept page gains report structure, footnote rules and self-review; SSE research events reference updated for writing/reviewing events.
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F07 T50 Sn One sentence.`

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
| S1 | Record the report synthesis plan. | — |
| S2 | Render a report with numbered footnotes. | — |
| S3 | Write a report from stored evidence. | — |
| S4 | Review a report and harvest its gaps. | — |
| S5 | Show the report on the research page. | — |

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

- The writer and reviewer prompts take the method body and glossary from `skills.Catalog.Get`, the same catalog the harvest uses. The model emits evidence ids. Footnotes are rendered in code (F07 D17).
