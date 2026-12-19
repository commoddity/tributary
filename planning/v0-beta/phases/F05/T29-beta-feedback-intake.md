# T29 — Add the beta-tester feedback intake template

**Status**: Done
**Feature**: F05
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T28
**Next**: T30
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no
## Description

Path: a beta tester's free-form report enters the same intake as the automated loop. A
tracked markdown template (paired with the F07 docs feedback page) maps free-form tester
reports into the finding list shape the research-quality report produces.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F05 intent | |
| 2026-12-19 | planned | Pending | Planned | plan recorded | |
| 2026-12-19 | started | Planned | InProgress | executing T29 | |
| 2026-12-19 | completed | InProgress | Done | tracked beta-feedback template, parser/validator and tests; make verify green | |

## Requirements

- [x] A tracked markdown beta-tester feedback template exists and matches the F07 docs
      feedback page's description.
- [x] A tester report maps into the same finding list the automated loop produces, with
      fields for the method/question, failing check, cited evidence and the tester's
      words.
- [x] The template stays neutral and generic; no private material or corpus specifics.
- [x] Tests or a parser/validator prove a filled template maps to the finding shape;
      `make verify` green.

## Verification

- `make verify` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

### Verification recorded

- `go -C backend test ./evals/ -run TestBetaFeedback` — passed (5 tests).
- `make verify` — passed (golangci-lint, comment/boundary/commit-subject/e2e checks,
  `go test ./...`, web lint/build, `go build ./...`, fixture-term scan clean).
- `scripts/check-fixture-terms.sh --all` — clean.

## Outcomes

- Tracked template `backend/evals/sample/beta-feedback.md` and neutral filled example
  `backend/evals/sample/beta-feedback.example.md` (public-domain sample corpus only).
- `backend/evals/betafeedback.go` defines `BetaFinding`, `BetaFeedbackReport`,
  `ParseBetaFeedback`, `BetaFinding.Valid`, `FindingClass` and `RenderBetaFeedback`;
  finding classes match `.cursor/skills/research-quality/report-template.md`.
- `backend/evals/betafeedback_test.go` pins the template shape, blank parse, example
  mapping, validation failures and rendered round-trip.
- `docs/src/content/docs/evaluation.md` references the template and the gitignored
  `backend/evals/out/` path for filled reports.

## Learnings

- The rendered report bullet shape needs single-line values, since a newline inside a
  `- **Label**: value` line would break the field when parsed back; `RenderBetaFeedback`
  collapses whitespace before emitting.
- Parsing both the `**Label.**` fenced blocks and the rendered `- **Label**:` bullets in
  one parser makes the template-to-report mapping round-trip testable without a second
  format.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-19
**Codebase snapshot:** T28 complete at `2f2e1fca`; `.cursor/skills/research-quality/`
holds `SKILL.md` and `report-template.md`; `backend/evals/` has the tracked
question-intake templates (`sample/question-intake.md`,
`sample/question-intake.example.md`, `sample/question-form-fields.md`) and their
pinning tests (`intake_sheet_test.go`, `form_guide_test.go`). No F08 beta-feedback
code exists yet (F08 starts at T45).
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F05 (stage-local id)
**Task:** T29
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- Goal: add a **tracked, neutral** beta-tester feedback template that maps free-form
  tester reports into the same finding list shape the automated research-quality
  report uses, plus a pure Go parser/validator that produces a structured finding
  list (and can render it as Markdown matching the report-template finding block),
  with tests. The docs feedback page (F07 T42) will link to this template, so it
  must be stable and self-describing.
- Key files:
  - `backend/evals/sample/beta-feedback.md` (new, tracked template): neutral,
    generic Markdown with a per-report header (`Method`, `Question`, `Pool id`,
    `Tester words`) and repeated numbered finding blocks (`Class`, `Evidence`,
    `Cited passage`, `Tester's words`, optional `Approval status` left `pending`).
    Class list reuses the report-template vocabulary exactly:
    `failing_check`, `unsupported_claim`, `uncited_claim`, `inconsistency`,
    `shape_coverage_error`, `unanswered_subquestion_or_work`,
    `citation_support_failure`. Keep the public-domain sample-corpus example path
    beside it, like the intake pair: `betafeedback.example.md` (optional but
    preferred for parity with `question-intake.example.md`) filled over neutral
    sample material.
  - `backend/evals/betafeedback.go` (new): exported types `BetaFinding` and
    `BetaFeedbackReport`; `ParseBetaFeedback(template string) (BetaFeedbackReport,
    []string, error)` that parses the field blocks; `BetaFinding.Valid() error` /
    `FindingClasses()` validation; `RenderBetaFeedback(rep BetaFeedbackReport)
    string` that emits the finding block in the research-quality report-template
    shape so a tester report maps into the same finding list. Validation reports
    problems for missing method/question, unknown class, empty evidence or empty
    tester words.
  - `backend/evals/betafeedback_test.go` (new, package `evals_test`): pins the
    tracked blank template headers and class names, parses the neutral filled
    example into findings, validates a missing-field block reports a problem, verifies
    the rendered finding shape round-trips and carries the class/evidence fields.
  - `docs/src/content/docs/evaluation.md`: add a short paragraph under the
    research-quality section naming the tracked template path and the feedback
    intake channel (tester reports carrying corpus text stay under
    `backend/evals/out/`). Do not publish the full F07 page here.
- Invariants from rules:
  - `private-material.mdc`: tracked template generic and neutral; no corpus names,
    private terms, or real tester data.
  - `evals.mdc`: no paid call, no DB, no network in tests.
  - `comments.mdc`: no doc comments on test functions or unexported helpers; compact
    exported docs.
  - `general.mdc`: fixture-term scan clean (`scripts/check-fixture-terms.sh --all`).

### Steps
1. Confirm `.cursor/skills/research-quality/report-template.md` finding classes and
   copy the exact class names into the new template/parser. → verify: the class
   list in both files matches.
2. Read the intake pattern in `backend/evals/sample/question-intake.md` and
   `backend/evals/intake.go`; draft the neutral feedback template
   `backend/evals/sample/beta-feedback.md` with per-report fields and numbered
   finding blocks. → verify: template parses with no errors and no findings on the
   blank sheet.
3. Add `betafeedback.example.md` filled over neutral sample material (same
   public-domain sample corpus, NOT the operator's corpus), containing at least
   two findings across different classes. → verify: parsing the example yields the
   expected method, exact question, and findings.
4. Write the failing tests in `backend/evals/betafeedback_test.go` first (template
   headers/classes, blank parse, example parse, missing-field validation, rendered
   shape round-trip). → verify: `go -C backend test ./evals/ -run TestBetaFeedback`
   fails because parser/types do not exist yet.
5. Implement `backend/evals/betafeedback.go` with `BetaFinding`,
   `BetaFeedbackReport`, `ParseBetaFeedback`, validation and `RenderBetaFeedback`.
   → verify: `go -C backend test ./evals/ -run TestBetaFeedback` passes.
6. Update `docs/src/content/docs/evaluation.md` referencing the tracked template
   path; run `make verify`; commit the slice.

### Tests to add
- `backend/evals/betafeedback_test.go`:
  - `TestBetaFeedbackTemplateShape` — reads `sample/beta-feedback.md`, asserts the
    required headings/labels and every finding class name.
  - `TestBetaFeedbackBlankTemplateParsesEmpty` — blank template yields zero findings
    and no error (or a clear "no findings" state as designed).
  - `TestBetaFeedbackExampleMapsToFindingList` — reads
    `sample/beta-feedback.example.md`, asserts parsed report has method, exact
    question text, and findings covering at least two classes; asserts every finding
    validates.
  - `TestBetaFeedbackRejectsIncompleteFinding` — missing class/evidence/tester words
    produces a problem naming the field.
  - `TestBetaFeedbackRendersReportShape` — `RenderBetaFeedback` output contains the
    finding block fields and round-trips through the parser.
  - Neutral fixtures only; no network, no DB, no paid call.

### Commit subjects
1. `V0B F05 T29 S1 Record the execution plan for the beta-feedback intake template.`
2. `V0B F05 T29 S2 Add the beta-feedback intake template and parser.`
3. `V0B F05 T29 S3 Document the beta-feedback template and close out.`

### Verify commands
- `go -C backend test ./evals/ -run TestBetaFeedback`
- `make verify`
- `scripts/check-fixture-terms.sh --all`

### Risks / pitfalls
- Do not duplicate the F07 docs page (T42) or create the F08 JSONL export/UI; this
  task is the tracked template + parser/validator only.
- The tracked template must stay neutral; put any filled tester example only over
  the public-domain sample corpus in `sample/`, and any real tester report under
  gitignored `backend/evals/out/`.
- Class names must exactly match `.cursor/skills/research-quality/report-template.md`;
  a test should catch drift.
- Parser should reuse the fenced-block style of `ParseQuestionIntake` so testers can
  paste prose or quoted passages without breaking parsing.

### Pause points
- none

### Out of scope
- F08 beta-feedback UI, schema, API and JSONL export (T56–T62).
- F07 docs feedback page (T42).
- Running the live research-quality pass (T30).

### Reality check
- `backend/evals/sample/` holds `question-intake.md`,
  `question-intake.example.md`, `question-form-fields.md`.
- T28 created `.cursor/skills/research-quality/report-template.md` with the seven
  finding class labels.
- No beta-feedback code or docs page exists yet.

## Notes

- `private-material.mdc`: the template is tracked and generic; tester reports carrying
  corpus text live under gitignored/private paths.
