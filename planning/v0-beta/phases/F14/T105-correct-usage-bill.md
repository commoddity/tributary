# T105 — Price a call as the provider bills it

**Status**: Pending
**Feature**: F14
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T06
**Next**: T106
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

Path: every settled usage row stores the provider bill for that call. Today
`Usage.WithCostAt` multiplies `InputTokens` by the full input rate and then
adds `CachedInputTokens` at the cache rate. Genkit's `InputTokens` already
includes cached tokens, so a cache hit is charged twice. A missing price row
returns cost zero, so the monthly cap never sees that spend. Peak and
off-peak sheets, and the call-start instant, stay as they are.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-27 | created | — | Pending | stub from the confirmed F14 intent | |

## Requirements

- [ ] `WithCostAt` charges uncached input at the input rate and cached input
      at the cache rate. Uncached input is `InputTokens - CachedInputTokens`,
      floored at zero. Output and reasoning keep their current rates.
- [ ] A fixture with known input, cache, output and reasoning tokens matches
      a hand-computed DeepSeek off-peak bill. The previous double-count
      formula fails that test.
- [ ] A call whose model has no `models.prices` row is refused at settle
      time rather than stored as `$0`. Startup refuses a configured chain
      hop that has no price row.
- [ ] Each call is still priced at the sheet in force when that call
      started. A job that crosses a peak boundary keeps per-call windows.
- [ ] Existing monthly-cap and job-budget tests use the corrected formula.
- [ ] Docs that describe the cost formula or the zero-cost missing row are
      updated in this task.

## Verification

- `make verify` green; a unit test fails on the old double-count formula
  and passes on the corrected bill.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `harness.mdc`. `evals.RequirePrices` already refuses an unpriced
  eval; this task brings the live ledger to the same rule.
- Do not reprice historical `usage_events` rows in this task. The proof
  records that older rows used the previous formula.
- Re-read the DeepSeek price page in the implementing session before
  changing any committed rate.
