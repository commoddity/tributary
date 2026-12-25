# T67 — Paired A/B mode in the research-quality skill and comparison report

**Status**: Pending
**Feature**: F10
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T66
**Next**: T62
**Layer**: L6
**Behavior change**: no
**Irreversible**: no
## Description

Path: the operator explicitly asks the research-quality skill for a paired A/B
comparison (for example writer or reviewer thinking on versus off). The skill runs
the same question set under each arm through the forced-override path (T66), under
one confirmed cost cap and the same judge prompt, reads the automatic beta telemetry
(T65) and any tester feedback, and writes one comparison report that keeps scores,
reviewer findings, token cost and human preference side by side per arm. The default
for a changed setting is decided from this comparison, not from one unpaired run.
Without the explicit A/B argument, the skill behaves exactly as it does today.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-21 | created | — | Pending | stub from the confirmed F10 intent grilling | |

## Requirements

- [ ] `.cursor/skills/research-quality` gains an explicit paired mode (an `--ab`
      argument naming the arms, e.g. `--ab writer_thinking=on,off`); paired mode is
      refused or not entered when the argument is absent, and no paid run starts
      without the human confirming the cost cap.
- [ ] The skill runs the same questions for every arm through the forced-override
      path, keeping the judge prompt and rubric identical across arms, and records in
      the report which arm produced each run.
- [ ] A `tributary-cli` export/report subcommand produces per-variant comparison data
      (scores, reviewer findings, per-stage reasoning tokens, wall time, human survey
      and citation ratings when present) from telemetry and feedback, and the skill
      consumes it to write the human-readable comparison report.
- [ ] The comparison keeps human preference separate from rubric scores and never
      pools them; it reports "inconclusive" rather than naming a winner when the arms
      overlap or an arm has fewer than the minimum responses; the minimum is recorded
      in the report.
- [ ] A fixture/dry-run test proves the paired-mode invocation, the forced-override
      wiring, the comparison report shape and the approval gate; `make verify` green.
- [ ] T62's proof is updated to cover telemetry, experiments and the paired mode.

## Verification

- `make verify` green; dry run against a synthetic neutral fixture with no paid call.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `evals.mdc` and `private-material.mdc`: neutral fixtures, no paid API calls
  in tests; reports under the gitignored output path.
- Builds on T65 (telemetry), T66 (experiments/forced override) and the F05 T64
  per-call policy; re-read the F05 skill at implementation time.
- The paired mode is opt-in per invocation; never turns A/B on by default.
