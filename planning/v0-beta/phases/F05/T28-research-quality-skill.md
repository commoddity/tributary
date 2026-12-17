# T28 — Create the research-quality skill and report template

**Status**: Pending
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

## Requirements

- [ ] A new skill orchestrates research sessions for any method (`literature-review`,
      `compare-sources`, `build-a-timeline`, and `simple-retrieval` once F04 lands),
      drawing questions from the example-question pool (or a private set), under an
      explicit cost cap confirmed at run time.
- [ ] The report records each question's exact text, pool id and method and includes a
      before/after comparison section when the same question is re-run, so harness
      changes can be measured.
- [ ] The report is written under a gitignored output path from a tracked template and
      lists failing checks, unsupported/uncited claims, inconsistencies, shape/coverage
      errors, unanswered sub-questions or works, and citation-support failures.
- [ ] The loop never fixes anything automatically; on explicit approval it helps draft
      and apply fixes with tests, with human approval as the only middle step.
- [ ] Findings and reports derived from the live corpus stay under gitignored/private
      paths; no private material in tracked files; tests, lint and CI make no paid call.
- [ ] The skill's run is exercised with fakes or a dry run proving the report shape and
      the approval gate; `make verify` green.

## Verification

- `make verify` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- The question set is private and drawn from the production-sized home corpus (F03),
  under gitignored private paths.
- Follow `evals.mdc` and `private-material.mdc`; `research.job_budget_usd: 0.25` stays.
