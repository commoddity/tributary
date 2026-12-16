# T31 — Create the research-quality skill and report template

**Status**: Pending
**Feature**: F04
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T30
**Next**: T32
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the operator runs the three research methods against the private question set
under an explicit cost cap and gets a human-readable review report listing failing
checks, unsupported or uncited claims, inconsistencies between sections or methods,
shape/coverage errors, and unanswered sub-questions or works. The loop stops there:
selecting approved findings leads to a fix path with tests, with human approval as the
only middle step and never an automatic fix. The loop is a new skill (for example
`.cursor/skills/research-quality`) orchestrating the existing eval suites, not a new CLI
command that owns the workflow.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F04 intent | |

## Requirements

- [ ] A new skill orchestrates the three methods (`literature-review`,
      `compare-sources`, `build-a-timeline`) against the private question set, under an
      explicit cost cap confirmed at run time.
- [ ] The report is written under a gitignored output path from a tracked template and
      lists failing checks, unsupported/uncited claims, inconsistencies, shape/coverage
      errors, and unanswered sub-questions or works.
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

- The question set is private and drawn from the production-sized home corpus (F02),
  under gitignored private paths.
- Follow `evals.mdc` and `private-material.mdc`; `research.job_budget_usd: 0.25` stays.
