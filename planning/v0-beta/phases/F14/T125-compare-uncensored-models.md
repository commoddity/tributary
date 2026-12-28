# T125 — Compare the two uncensored models and choose the refusal hop

**Status**: Pending
**Feature**: F14
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T107
**Next**: T108
**Layer**: L6
**Behavior change**: no
**Irreversible**: no

## Description

Path: two uncensored catalogue models are measured side by side on the restored
corpus, and the better one becomes the refusal hop. Both are 1M-context and both
remove refusals by fine tune, so the choice is quality, not capability:
`deepseek-v4.1-flash-uncensored` (rank #13, score 55.7, $0.12 / $0.03 / $0.45 per
million) and `glm-5.3-flash-uncensored` (rank #6, score 59.3, $0.11 / $0.045 /
$0.45). The provider's own leaderboard favours GLM, but it does not fully honour
`reasoning_effort: none`, and Tributary sends thinking toggles on mechanical calls.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-28 | created | — | Pending | stub from the F14 grilling after the operator created an OpenUncensored key and named two models to compare | |

## Requirements

- [ ] The comparison runs both model ids over the same questions and the same judge,
      under one explicit cap, and records judged quality, per-model spend and the
      residual-thinking observations side by side. Its spend is recorded with the
      result.
- [ ] It measures on the calls that matter for this hop: a planner JSON response, a
      judge pass, and a writer draft — the three shapes F14's success criteria name —
      not one generic completion.
- [ ] `reasoning_effort: none` is exercised on each model and the result recorded:
      whether thinking was actually suppressed, and what that did to a mechanical
      call's latency and token count. A model that keeps thinking is not disqualified
      by that alone; the cost and latency it adds is.
- [ ] The chosen id is recorded in the intent's decision 1 and in the provider row,
      with the losing model's score and price beside it so the choice can be revisited
      when either model changes.
- [ ] The price row for the chosen model is committed with the router caveat
      recorded: OpenUncensored bills whichever upstream answered, so the same id
      ranges from $0.12 to $0.33 input. The row records the cheapest provider meeting
      the router's speed floor, and the divergence is noted.
- [ ] No code change beyond the provider and price rows; the comparison uses the
      existing eval harness.

## Verification

- The recorded comparison exists under a gitignored eval path, with its cap, spend,
  per-model scores and the residual-thinking observations.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `evals.mdc`, `genkit.mdc` and `private-material.mdc`. Question sets and
  bundles live under gitignored paths.
- Re-read both model pages in the implementing session: prices and ranks on that
  catalogue change, and the row committed here is dated.
- `deepseek-v4.1-flash-uncensored` is not `deepseek-v4.1-flash-1214-uncensored`,
  which is a different and dearer build. Do not conflate them.
- This task does not insert the hop; T108 does, using the id chosen here.
