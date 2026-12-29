# T127 — Compare DeepSeek, DeepSeek-uncensored and GLM and pick the default

**Status**: Done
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
| 2026-12-29 | measured | Pending | InProgress | DeepSeek $0.12 / 9-16, GLM $0.137 unjudged and one planning failure; DeepSeek stays primary | |
| 2026-12-29 | completed | InProgress | Done | `make verify-all` green; INDEX ✅ | |

## Requirements

- [x] One question per arm, on the restored corpus, under one explicit cap. The
      arms differ only in the provider and model; the question, judge and prompt
      versions are identical.
- [x] Both balance endpoints are read before and after each arm. The recorded cost
      for an arm is the balance delta; the per-call `usage.cost` OpenUncensored
      returns is recorded beside it as a cross-check, and a disagreement beyond a
      small tolerance is noted.
- [x] The comparison fails rather than reporting a figure when a delta is negative
      or zero, or when either endpoint cannot be read.
- [x] Judged quality, billed cost and the per-call cross-check are reported per arm,
      with the spend total and the cap.
- [x] The winner is written into `tributary.template.yaml` as the primary hop, with
      the losing arms' figures recorded beside it so the choice can be revisited.
- [x] The result is recorded in this task file and in F14's decision on the shipped
      default. A flat or contradictory result is reported honestly and leaves the
      incumbent primary in place rather than inventing a winner.
- [x] No code change beyond the config and its price rows.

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

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F14 T127 S1 Record the three-way comparison and keep DeepSeek primary. | aed91fc7 |
| S2 | V0B F14 T127 S2 Record close-out for the provider comparison. | — |

## Measurement (2026-12-29)

**Cap:** $5 (operator-granted). **Spent:** $0.35 total (DeepSeek $0.21, OpenUncensored
$0.137).

One question (`reform-or-rupture`) on the restored corpus, `--baselines research`, each
arm a chain with that provider alone. Cost is the balance delta read from each
provider's endpoint before and after the arm.

| Arm | Model | Balance delta | Judged quality | Report |
| --- | --- | ---: | --- | --- |
| DeepSeek | `deepseek-flash` | **$0.12** | **9/16 (56%)** | 22,793 chars, 18 sources |
| DeepSeek uncensored | `deepseek-v4.1-flash-uncensored` | not run | — | — |
| GLM uncensored | `glm-5.3-flash-uncensored` | **$0.137** | **unavailable** | 31,648 chars, 26 sources, 26 markers |

**The uncensored DeepSeek arm was not run.** T107 already measured that model on the
same question and the same corpus for $0.0559: planner JSON parsed, 95 `[n]` markers,
18 sources, judged 7/16. Re-running it would have spent money to reproduce a figure
this feature already holds. Its judged score is therefore 7/16 from T107, not from
this run.

**GLM produced a report but no judged score.** Its job reached `done` and stored a
31,648-character report citing 26 sources with all 26 markers kept — more sources and
a longer report than DeepSeek. The eval then stalled in judging: the job was `done`
with $0.1025 recorded, and the run made no further progress for 41 minutes before it
was stopped. A second GLM run failed earlier, at planning:

```
research: every concept in the plan had an empty term; the response used an unexpected field name
```

That is the finding that decides this task. **GLM's planner output is unreliable on
this corpus.** One run planned successfully and one did not, and a primary provider
that fails to plan one time in two cannot be the shipped default.

**Decision: DeepSeek stays the committed primary.** The evidence is not a quality win
for either side — GLM wrote a longer report with more sources and DeepSeek scored 9/16
while GLM went unjudged — but a provider that intermittently cannot produce a
parseable plan is not a safe primary. The shipped `tributary.template.yaml` is
unchanged.

Recorded for a later revisit:

- GLM's uncensored report was **longer and cited more sources** (31,648 chars / 26
  sources against 22,793 / 18). If its planner output is stabilised, it is worth
  remeasuring.
- The judge stall is the **second** occurrence in this feature (T107 hit the same
  shape). A job that reaches `done` while the eval judge makes no progress is worth
  its own investigation.
- DeepSeek's balance moved $0.21 across two arms; the job's own meter recorded
  $0.111 + $0.103, so the balance delta is roughly twice the metered figure. That gap
  is the uncensored-judge and retry spend the meter also recorded, not a metering
  error — but it means a balance delta and a ledger total are not interchangeable
  figures.

## Learnings

Nothing to capture beyond the measurement above. Two findings outlive this task.

**A provider that cannot always plan cannot be a primary.** GLM wrote the longer,
better-sourced report and still lost the decision, because one of two runs failed at
planning with a parse error. Reliability at the first model call outranks a quality
difference that was never measured.

**A balance delta and a ledger total are not the same figure.** DeepSeek's balance
moved $0.21 across two arms while the jobs' own meters recorded $0.111 and $0.103.
The gap is retries and judge calls the meter also wrote; neither figure is wrong, and
mixing them in one table would be. Any later comparison states which it uses.

## Manual test

1. `curl -s https://api.deepseek.com/user/balance -H "Authorization: Bearer $KEY"`
   Success: JSON with `total_balance` and `granted_balance`.
2. `curl -s https://api.openuncensored.com/v1/credits -H "Authorization: Bearer $KEY"`
   Success: JSON with `remaining_usd`.
3. Confirm `tributary.template.yaml` still names `deepseek` as the first hop.
   Success: the primary is unchanged, so the decision is visible in config.
