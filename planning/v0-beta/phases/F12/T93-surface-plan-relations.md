# T93 — Surface plan relations explicitly as testable claims in the report

**Status**: Pending
**Feature**: F12
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T98
**Next**: T94
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: every relation in an approved plan appears in the report as a claim the
evidence confirms, refutes, or cannot reach, with the relation's predicate and
evidence ids visible, rather than being alluded to only in prose. The writer
prompt already says "Every relation is a claim this report has to make or refute",
but a review of a real report found only 2 of 6 predicates surfaced explicitly
and `skeletonGaps` only detects a missing term, not an untested relation. A later
literature-review run left four plan relations untested after rewrite notes named
them, and a follow-up planned a relation whose `why` was an inference from a
reported view rather than a predicate a passage stated.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-25 | created | — | Pending | stub from the confirmed F12 intent | |
| 2026-12-27 | amended | Pending | Pending | later run: untested relations survived rewrite; a why-clause inferred from reported speech must be not_reached unless a passage states the predicate | |

## Requirements

- [ ] Writer prompt and plan skeleton block require each relation to receive a
      disposition: `confirmed`, `refuted` or `not_reached` (or equivalent),
      stated with the relation's predicate, its `why`, and evidence ids; a
      `not_reached` relation goes to `open_questions` with what would settle it.
- [ ] Report/draft schema carries the per-relation result (relation, status,
      evidence ids, short note) in an additive optional field; report assembly,
      storage (jsonb/migration if needed), API payload and export render the
      dispositions when present. Reports without the field keep working.
- [ ] `skeletonGaps` detects an unanswered relation (missing disposition), not
      only missing terms, so the review loop can send it back; no false gap when
      evidence genuinely cannot reach a relation recorded as `not_reached`.
- [ ] A relation whose `why` restates a reported view, or whose predicate no
      cited passage states, is dispositioned `not_reached` and lands in
      `open_questions` with what would settle it. The writer may not mark it
      `confirmed` from a commentary that only reports another author's view.
- [ ] Prompt tests and unit tests: relations block includes relation + why +
      required disposition; assembly keeps dispositions; `skeletonGaps` flags an
      unaddressed relation; `not_reached` lands in open questions; existing
      skeleton tests updated. A fixture relation whose why is reported speech
      and whose passages do not state the predicate is stored as `not_reached`.
- [ ] Debug bundle / trace payload records the dispositions so a future evaluation
      can check relation coverage.

## Verification

- `make verify` green; fake model tests and report package tests.
- A fake writer output with a dispositioned relation yields a stored report with
  that relation's status and evidence ids; an omitted relation produces a
  `skeletonGaps` entry.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `harness.mdc` and `security.mdc`. Current hooks: `skeletonBlock` and
  `skeletonGaps` in `backend/research/write.go` / `coverage.go`, prompt
  `backend/prompts/research_write.prompt`, report types in `backend/report/`.
- Keep additive compatibility with existing stored reports and exports.
