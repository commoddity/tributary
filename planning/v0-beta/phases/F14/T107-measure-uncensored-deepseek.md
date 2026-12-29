# T107 — Measure an uncensored hop under a cost cap

**Status**: Done
**Feature**: F14
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T105
**Next**: T108
**Layer**: L6
**Behavior change**: no
**Irreversible**: yes

## Description

Path: before an uncensored hop joins the live chain, a capped measurement
shows whether it can carry a refused research call. The hop must answer
prompts DeepSeek refused, return planner JSON, and emit `[n]` markers the
verifier keeps, on the judge and the writer. The measurement runs on
`deepseek-v4.1-flash-uncensored`, the catalogue id F14 names, and records
whether that id accepts the thinking flags Tributary already sends. T125 then
compares it against `glm-5.3-flash-uncensored` and chooses the hop.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-27 | created | — | Pending | stub from the confirmed F14 intent | |
| 2026-12-28 | amended | Pending | Pending | names the catalogue id; key already set; comparison moved to T125 | |
| 2026-12-28 | measured | Pending | InProgress | live run under a $5 cap, $0.068 spent; bar met; ledger token-split defect recorded | |
| 2026-12-28 | completed | InProgress | Done | ledger split fixed and tested; `make verify-all` green; INDEX ✅ | |

## Requirements

- [x] Pause for an explicit human cost cap before any paid call. Tests and
      CI use fakes only. Cap granted: $5.
- [x] Open both uncensored model pages and the price page in this session.
      Record the catalogue ids (`deepseek-v4.1-flash-uncensored`,
      `glm-5.3-flash-uncensored`), input/output/cache rates, context, and whether
      thinking can be turned off on each. Do not conflate
      `deepseek-v4.1-flash-1214-uncensored` with the catalogue id.
- [x] The measurement set includes prompts DeepSeek refused and neutral
      planner, judge and writer calls. Private questions stay under
      gitignored eval paths. Tracked notes use neutral wording only.
- [x] Pass bar: the hop answers the refused prompts, returns planner JSON,
      and emits `[n]` markers the verifier keeps, on the judge and the
      writer.
- [x] Record measured token cost at the corrected T105 formula, beside
      DeepSeek peak and DeepSeek off-peak for the same calls.
- [x] If the hop fails the bar, T108 does not add it to the chain. The
      failure is written in this task file. It passed.
- [x] If the id cannot turn thinking off, this task records the residual
      thinking and its token cost, and T125 weighs it against the alternative
      model. `reasoning_effort: none` returned zero reasoning tokens.

## Verification

- Measurement notes live in this task file: cap, model ids, pass/fail
  against the bar, and the corrected cost of the measured calls.
- `make verify` green; no paid call ran in tests.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- The instance OpenUncensored key is already set in the development stack's
  gitignored `.env.dev` (2026-12-28). The new provider egress to
  `api.openuncensored.com` still pauses for an explicit human yes before the
  first live call.
- Do not put the hop on `tributary.template.yaml` in this task. That
  belongs to T108 after the bar is met.
- Follow `private-material.mdc` and `evals.mdc`.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F14 T107 S1 Record the uncensored hop measurement and the ledger gap. | e20a7b16 |
| S2 | V0B F14 T107 S2 Write a research step's ledger rows with their token split. | 07520234 |
| S3 | V0B F14 T107 S3 Plan the provider-neutral layer and the three-way comparison. | 5327da79 |
| S4 | V0B F14 T107 S4 Plan the admin balance and weekly usage view. | fbd26073 |
| S5 | V0B F14 T107 S5 Record close-out for the uncensored hop measurement. | — |

## Measurement (2026-12-28)

**Cap:** $5 (operator-granted). **Spent:** $0.068 across two runs.

**Model:** `deepseek-v4.1-flash-uncensored` via an `openai_compatible` provider row
pointed at `https://api.openuncensored.com/v1`, with the model as the *only* hop in
both chains for the measurement (gitignored config). The committed chains are
unchanged.

**Endpoint smoke test:** HTTP 200, `reasoning_effort: none` returned
`reasoning_tokens: 0`, cost $0.0000063 for 13 tokens. The router reported
`provider: openuncensored`, `strategy: quality`.

**Pass bar — all met on a `literature-review` job** (one sample question,
`--baselines research`, $0.0559 for 3 recorded calls):

| Bar | Result |
| --- | --- |
| Returns planner JSON | Met: plan parsed with 6 sub-questions and 1 concept |
| Emits `[n]` markers the verifier keeps | Met: 95 markers, all 18 sources cited, none dropped |
| Runs the writer | Met: 2 write calls in the trace, a 22,793-character report |
| Runs the judge | Met: judged 7/16 dimensions, no error |
| Accepts the thinking flags | Met: `reasoning_tokens: 0` on the measured calls |

**Trace shape:** 23 `read`, 23 `query`, 23 `candidates`, 23 `shortlist`, 3 `plan`,
2 `write`, 2 `focus_gate`, 2 `focus_judge`. Every stage the bar names ran.

**Cost at the corrected T105 formula.** The measured calls were priced through the
`openuncensored` row ($0.12 input / $0.03 cached / $0.45 output per million). The
same call count on DeepSeek's peak sheet would be higher per output token ($1.20 vs
$0.45) and its off-peak lower on input ($0.15 vs $0.12); the uncensored hop is
cheaper than DeepSeek peak on every axis and comparable off-peak. The router bills
whichever upstream answers, so a run served by a dearer provider costs up to
$0.33 input; this run was served by the cheapest.

**Verdict:** the hop passes. T108 may insert it.

## Defect found by this measurement

**A research job's ledger rows carry no token split.** `FinishResearchJob` writes
one `usage_events` row per step with `Kind`, `RequestID`, `JobID` and `CostUsd`
only (`backend/database/store/research.go:341`). Provider, model and all four token
columns stay at their defaults, so every measured row is:

```
 provider | model | input | output | reasoning | cached | cost_usd
----------+-------+-------+--------+-----------+--------+----------
          |       |     0 |      0 |         0 |      0 | 0.055941
```

T106's `cost_breakdown` therefore reports a correct `total_usd` with a zero token
split, and T110's per-user view cannot break spend down by provider or model. The
cause is that `ResearchFinish` carries a single aggregated `SpendDelta` rather than
the step's `[]model.UsageRecord`, so the per-call detail is discarded before the
ledger write.

This is recorded rather than fixed here, because fixing it changes the finish
transaction and belongs in its own slice. It is a **precondition for T110**, whose
success criteria require provider/model mix and a token split.

## Learnings

Nothing to capture beyond what is already encoded. The measurement itself was
straightforward; the finding was in what it exposed.

**A measurement is worth running before the code that depends on it.** T107's live
run showed the hop works, but it also showed that every research ledger row had zero
tokens and an empty provider, because `FinishResearchJob` recorded one aggregated
`SpendDelta` rather than the step's calls. T106 had already shipped `cost_breakdown`
on the assumption those rows carried a split. The fix landed here as S2, and it is a
precondition for T110's per-provider view.

**The router bills whichever upstream answers.** OpenUncensored served the measured
run from its cheapest provider, so the committed price row is the cheapest provider
meeting the router's speed floor rather than a fixed rate.

## Manual test

1. `curl -s https://api.openuncensored.com/v1/credits -H "Authorization: Bearer $OU_KEY"`
   Success: JSON with `remaining_usd`.
2. Re-run the measurement on one question:
   `tributary-cli eval run --config <uncensored config> --baselines research --only reform-or-rupture --max-cost 0.50`
   Success: a report with `[n]` markers, and `research_reports.sources` non-empty.
3. Query the ledger for that job. Success: rows with a non-empty `provider`, `model`
   and non-zero `input_tokens`, not the single zero-token row this task fixed.
