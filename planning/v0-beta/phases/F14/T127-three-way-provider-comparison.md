# T127 — Compare DeepSeek, DeepSeek-uncensored and GLM and pick the default

**Status**: Pending
**Feature**: F14
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T126
**Next**: —
**Layer**: L6
**Behavior change**: no
**Irreversible**: no

## Description

Path: one capped measurement runs the same research question through three arms —
DeepSeek `deepseek-flash`, uncensored DeepSeek `deepseek-v4.1-flash-uncensored`, and
uncensored GLM `glm-5.3-flash-uncensored` — and reports billed cost beside judged
quality. The winner becomes the committed primary hop in
`tributary.template.yaml`. This is an offline decision run: the shipped chain
carries one primary provider afterwards, and no live job pays for a comparison call.

Cost is read from each provider's own balance endpoint, not estimated from tokens:
OpenUncensored `GET /v1/credits` (`remaining_usd`) and DeepSeek
`GET /user/balance`. Both are read before and after each arm, and the comparison
fails if a delta is negative or zero, because a delta is the only figure that is a
bill rather than an estimate.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-28 | created | — | Pending | stub from the provider-neutrality grilling; decides the shipped default | |

## Requirements

- [ ] One question per arm, on the restored corpus, under one explicit cap. The
      arms differ only in the provider and model; the question, judge and prompt
      versions are identical.
- [ ] Both balance endpoints are read before and after each arm. The recorded cost
      for an arm is the balance delta; the per-call `usage.cost` OpenUncensored
      returns is recorded beside it as a cross-check, and a disagreement beyond a
      small tolerance is noted.
- [ ] The comparison fails rather than reporting a figure when a delta is negative
      or zero, or when either endpoint cannot be read.
- [ ] Judged quality, billed cost and the per-call cross-check are reported per arm,
      with the spend total and the cap.
- [ ] The winner is written into `tributary.template.yaml` as the primary hop, with
      the losing arms' figures recorded beside it so the choice can be revisited.
- [ ] The result is recorded in this task file and in F14's decision on the shipped
      default. A flat or contradictory result is reported honestly and leaves the
      incumbent primary in place rather than inventing a winner.
- [ ] No code change beyond the config and its price rows.

## Verification

- The recorded comparison exists under a gitignored eval path, with its cap, spend,
  per-arm balance deltas and judged quality.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Manual test

1. `curl -s https://api.openuncensored.com/v1/credits -H "Authorization: Bearer $OU_KEY"`
   Success: JSON with `remaining_usd`.
2. `curl -s https://api.deepseek.com/user/balance -H "Authorization: Bearer $DEEPSEEK_KEY"`
   Success: JSON with the account balance.

## Notes

- Follow `evals.mdc`, `genkit.mdc` and `private-material.mdc`.
- The price comparison that motivated this task is recorded in F14: OpenUncensored
  GLM is cheaper for research-shaped work because output and uncached input
  dominate, while DeepSeek's 15× cheaper cache only wins on cache-heavy,
  output-light traffic. This measurement tests that conclusion on real jobs rather
  than on a token model.
- T125 stays the comparison of the two uncensored ids; this task is the
  provider-level decision.
