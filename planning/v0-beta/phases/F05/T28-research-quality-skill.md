# T28 — Create the research-quality skill and report template

**Status**: Done
**Feature**: F05
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T27
**Next**: T29
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no
## Description

Path: the operator runs one or more research sessions (including all methods:
`literature-review`, `compare-sources`, `build-a-timeline`, and `simple-retrieval`
once F04 lands) against questions selected from the example-question pool under an
explicit cost cap, and gets a human-readable review report. It identifies flaws using
the existing rubric plus live-run checks — failing checks, unsupported or uncited
claims, contradictions between sections or methods, shape/coverage errors, unanswered
sub-questions or works, and whether each cited passage actually supports its sentence —
and records each question's exact text, pool id and method so the same question can be
re-run later and compared. The loop stops there: selecting approved findings leads to a
fix path with tests, with human approval as the only middle step and never an automatic
fix. The loop is a new skill (for example `.cursor/skills/research-quality`)
orchestrating the existing eval/import suites, not a new CLI command that owns the
workflow.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F05 intent | |
| 2026-12-19 | planned | Pending | Planned | plan recorded | |
| 2026-12-19 | started | Planned | InProgress | executing T28 | |
| 2026-12-19 | completed | InProgress | Done | all acceptance criteria met; verify green | |

## Requirements

- [x] A new skill orchestrates research sessions for any method (`literature-review`,
      `compare-sources`, `build-a-timeline`, and `simple-retrieval` once F04 lands),
      drawing questions from the example-question pool (or a private set), under an
      explicit cost cap confirmed at run time.
- [x] The report records each question's exact text, pool id and method and includes a
      before/after comparison section when the same question is re-run, so harness
      changes can be measured.
- [x] The report is written under a gitignored output path from a tracked template and
      lists failing checks, unsupported/uncited claims, inconsistencies, shape/coverage
      errors, unanswered sub-questions or works, and citation-support failures.
- [x] The loop never fixes anything automatically; on explicit approval it helps draft
      and apply fixes with tests, with human approval as the only middle step.
- [x] Findings and reports derived from the live corpus stay under gitignored/private
      paths; no private material in tracked files; tests, lint and CI make no paid call.
- [x] The skill's run is exercised with fakes or a dry run proving the report shape and
      the approval gate; `make verify` green.

## Verification

- `make verify` green on 2026-12-19: golangci-lint 0 issues, lint checks clean, `go test ./...` ok, web lint/typecheck/test/build ok, Go build ok, fixture-term scan clean.
- `go -C backend test ./evals/ -run TestResearchQuality` passes.
- Definition of done: `planning/checklists/definition-of-done.md` applied.
- Security: not applicable — no untrusted input, auth, or secrets changed.
- Observability: skill orchestration and template only; tests use neutral fixtures with no paid API call.
- Docs: `.cursor/rules/general.mdc` lists `/research-quality`; `docs/src/content/docs/evaluation.md` documents the skill, template, output path, cost cap, and approval gate.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-19
**Codebase snapshot:** T27 complete at `78c7e6b0`; `backend/evals/` has
template-pinning tests; `GET /v1/research/suggestions` serves the pools;
`evals.PrivateOutDir` is `backend/evals/out`.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F05 (stage-local id)
**Task:** T28
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- Goal: add the manual `/research-quality` skill and its tracked report template. The
  skill orchestrates existing eval/CLI paths (not a new CLI command): it draws
  questions for any of the four methods (`literature-review`, `compare-sources`,
  `build-a-timeline`, `simple-retrieval`) from the example-question pool
  (`GET /v1/research/suggestions` or `research_suggestions` table) or a private set,
  requires an explicit cost cap confirmed at run time, runs `tributary-cli eval run`
  with `--baselines research` over the questions, inspects reports/debug bundles
  for six finding classes, writes `review.md` under `backend/evals/out/research-quality/<run-id>/`
  from the tracked template, and stops for human approval. No fix is ever applied
  automatically; only human-approved findings go to a fix slice with tests.
- Key files:
  - `.cursor/skills/research-quality/SKILL.md` (new): frontmatter `name`,
    `description`, `disable-model-invocation: true`, `allowed-tools`; procedure;
    finding classes; report-template usage; approval gate; the four required
    anatomy sections (`## Common rationalizations`, `## Red flags`,
    `## Under pressure`, `## Verification`).
  - `.cursor/skills/research-quality/report-template.md` (new): tracked, neutral
    Markdown template with headings pinning session metadata, cost cap, question
    table (exact text, pool id, method), per-question sections, the six finding
    classes (`failing_check`, `unsupported_claim`, `uncited_claim`,
    `inconsistency`, `shape_coverage_error`, `unanswered_subquestion_or_work`,
    `citation_support_failure`), before/after comparison section, and approval
    gate.
  - `backend/evals/research_quality_template_test.go` (new, package `evals_test`):
    reads `../../.cursor/skills/research-quality/SKILL.md` and
    `report-template.md`, asserts frontmatter and the four anatomy headings,
    asserts every required template heading and finding class is present, asserts
    the README/EVALS output path is under `backend/evals/out/`, renders the
    template with a fake dry-run report fixture (no paid call, no DB), verifies
    every finding is classified and has an approval status, and asserts the
    approval gate text forbids automatic fixes.
  - `.cursor/rules/general.mdc`: add `/research-quality` to the `## Skills` list.
  - `.cursor/skills/audit-rules/SKILL.md` (optional only if audit requires): no change
    expected.
  - `docs/src/content/docs/evaluation.md`: add a short "Research-quality skill"
    section pointing to `.cursor/skills/research-quality` and the tracked template,
    with the run path and approval-gate sentence.
- Invariants from rules:
  - `.cursor/rules/evals.mdc`: never in CI, never without explicit cost cap;
    private sets/reports only under `backend/evals/out/`.
  - `.cursor/rules/private-material.mdc`: tracked files neutral; no corpus names or
    private terms; test fixtures neutral.
  - `.cursor/rules/comments.mdc`: test functions and unexported helpers get no doc
    comments; exported comments compact.
  - `.cursor/rules/general.mdc`: skills listed in hub; four anatomy headings;
    feature ids only for not-yet-true facts.

### Steps
1. Open `v0b-F05-T28-research-quality-skill` off `v0b-F05-T27-clarification-eval-arm`
   and write this execution plan; set Status `Planned` and add the Status History
   row. → verify: branch is current; `git log -1 --format=%s` is the T28 S1 subject;
   task file has the plan.
2. Add failing tests in `backend/evals/research_quality_template_test.go` that read
   the two skill files under `../../.cursor/skills/research-quality/` and require:
   frontmatter fields, the four anatomy headings, required template sections
   (session metadata, cost cap line, question table columns `Question`/`Pool id`/
   `Method`, finding classes, before/after comparison, approval gate), a fake
   dry-run render producing a report with an `approval_gate` block, and the
   `backend/evals/out/research-quality/` output path. Also assert no test calls a
   paid API (no model/network imports in the test). → verify:
   `go -C backend test ./evals/ -run TestResearchQuality` fails because the skill
   files and template do not exist yet.
3. Write `.cursor/skills/research-quality/SKILL.md` with frontmatter
   (`name: research-quality`, description, `disable-model-invocation: true`,
   `allowed-tools` limited to read/search/ask), the procedure (pool query via
   `/v1/research/suggestions` or `research_suggestions` SQL, explicit cost cap
   confirmation, `eval run --baselines research --max-cost`, reading `report.json`
   plus `bundles/`, filling the template, writing under
   `backend/evals/out/research-quality/<run-id>/review.md`), the six finding classes,
   before/after rerun procedure, approval gate (stop after report; no automatic
   fix), fix-path steps requiring an explicit human approval on each finding, and
   the four anatomy sections. → verify: the new test's heading/frontmatter checks
   pass.
4. Write `.cursor/skills/research-quality/report-template.md` using the exact headings
   the test pins: a neutral tracked template with placeholders, the question table,
   per-question record (`exact text`, `pool id`, `method`, `harness version`),
   finding list with class labels and required evidence fields, before/after
   comparison table, and an approval-gate section with statuses
   (`pending`, `approved`, `rejected`) and the no-automatic-fix rule. Do not include
   any live corpus text or private terms. → verify: `go -C backend test ./evals/
   -run TestResearchQuality` passes; template contains no private terms.
5. Update `.cursor/rules/general.mdc` `## Skills` to list `/research-quality`, and
   add a concise "Research-quality skill" section to
   `docs/src/content/docs/evaluation.md` describing the manual run, the tracked
   template, the output path, and the approval gate; add a neutral
   `report-template.md` reference in that section. → verify:
   `rg -n 'research-quality' .cursor/rules/general.mdc docs/src/content/docs/evaluation.md`
   finds both.
6. Run `make verify`, fix any comment/lint/fixture-term issues in the touched files,
   and commit the product slice. → verify: `make verify` exits 0 and commit subject
   matches the machine check.

### Tests to add
- `backend/evals/research_quality_template_test.go`:
  - `TestResearchQualitySkillHasAnatomyAndGate` — loads
    `../../.cursor/skills/research-quality/SKILL.md`; asserts YAML frontmatter has
    `name: research-quality` and `disable-model-invocation: true`; asserts the four
    required anatomy headings; asserts the skill names all four methods and the
    explicit cost-cap and no-automatic-fix rules.
  - `TestResearchQualityReportTemplateShape` — loads
    `../../.cursor/skills/research-quality/report-template.md`; asserts required
    headings/labels (question table, six finding classes, before/after comparison,
    approval gate), and renders a neutral fake dry-run fixture through the template
    placeholders, checking the result contains the question text, pool id, method,
    each finding class, and `pending`/`approved` gate states; asserts the output
    path prefix is `backend/evals/out/research-quality/`.
  - Neutral fixture only, no network, no model, no DB, no paid call.

### Commit subjects
1. `V0B F05 T28 S1 Record the execution plan for the research-quality skill and report template.`
2. `V0B F05 T28 S2 Add the research-quality skill and report template.`
3. `V0B F05 T28 S3 Document the research-quality skill and close out.`

### Verify commands
- `go -C backend test ./evals/ -run TestResearchQuality`
- `make verify`
- `scripts/check-fixture-terms.sh --all`

### Risks / pitfalls
- Skill anatomy headings are checked by `/audit-rules`: every `SKILL.md` needs
  `## Common rationalizations`, `## Red flags`, `## Verification`, `## Under pressure`
  in that order (matching the existing skills).
- Do not create a new CLI command or modify `tributary-cli`; the intent explicitly
  requires the skill to orchestrate existing eval commands.
- The test reads repo-root files from `backend/evals`; use relative path
  `../../.cursor/skills/research-quality/...` like existing tests that read
  `../../docs/...` and `../../../tributary.template.yaml`.
- Keep tracked files neutral: no live-corpus text, corpus names, or `.private/`
  contents; tests use synthetic neutral questions only.
- `make verify-all` is not required for T28 (it is not the proof task), but
  `make verify` and fixture-term scan must be green.

### Pause points
- none

### Out of scope
- Implementing the beta-tester feedback intake template (T29).
- Running a paid live-corpus research-quality pass (T30, requires human cap/yes).
- Adding new CLI commands, eval runners, or changing rubric dimensions.
- Editing `planning/completed/`.

### Reality check
- `.cursor/skills/` currently has nine skills and no `research-quality` directory;
  every existing skill carries the four anatomy headings.
- `backend/evals/` has template-pinning tests (`intake_sheet_test.go`,
  `form_guide_test.go`) that read tracked Markdown files and are a good pattern
  for pinning the new template.
- `GET /v1/research/suggestions` is in `backend/api/suggestions.go` and
  `backend/server/routes.go`; the DB query is `ListResearchSuggestions` in
  `backend/database/queries/suggestions.sql`.
- `evals.PrivateOutDir` is `backend/evals/out`; `evals.OutputDir` refuses any other
  path for non-public sets.
- `tributary-cli eval run` supports `--set`, `--out`, `--max-cost`,
  `--baselines`, `--dry-run`, `--only`, and writes `report.json`/`report.md`.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F05 T28 S1 Record the execution plan for the research-quality skill and report template. | 59417357 |
| S2 | V0B F05 T28 S2 Add the research-quality skill and report template. | 47a81367 |
| S3 | V0B F05 T28 S3 Document the research-quality skill and close out. | — |

## Learnings

- The loop stays a skill orchestrating `tributary-cli eval run` rather than a new CLI command, matching the intent (decision 6).
- Pinning tracked Markdown templates with a repo-root-reading test in `backend/evals/` follows the existing `intake_sheet_test.go` / `form_guide_test.go` pattern and works in `make verify` with no DB or model.
- The template's placeholder fixture test proves the report shape and approval gate without recording any live-corpus text.

## Files Modified

- `.cursor/skills/research-quality/SKILL.md`
- `.cursor/skills/research-quality/report-template.md`
- `backend/evals/research_quality_template_test.go`
- `.cursor/rules/general.mdc`
- `docs/src/content/docs/evaluation.md`
- `planning/v0-beta/phases/F05/T28-research-quality-skill.md`
- `planning/v0-beta/phases/INDEX.md`

## Manual test

Nothing to test — the skill's live paid run is T30 and requires a human-confirmed cost cap; the template shape and approval gate are pinned by `go -C backend test ./evals/ -run TestResearchQuality`.

## Notes

- The question set is private and drawn from the production-sized home corpus (F03),
  under gitignored private paths.
- Follow `evals.mdc` and `private-material.mdc`; `research.job_budget_usd: 0.25` stays.
