# T105 — Price a call as the provider bills it

**Status**: Done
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
| 2026-12-28 | planned | Pending | Planned | execution plan written on `v0b-F14-T105-correct-usage-bill`; settle-time `Bill` and startup `RequirePrices` recorded as binding choices | |
| 2026-12-28 | started | Planned | InProgress | executing the plan | |
| 2026-12-28 | executed | InProgress | InProgress | four slices committed; acceptance met; awaiting close-out | |
| 2026-12-28 | completed | InProgress | Done | `make verify` green; DoD applied; dialectic encoded in `harness.mdc`; INDEX ✅ | |

## Requirements

- [x] `WithCostAt` charges uncached input at the input rate and cached input
      at the cache rate. Uncached input is `InputTokens - CachedInputTokens`,
      floored at zero. Output and reasoning keep their current rates.
- [x] A fixture with known input, cache, output and reasoning tokens matches
      a hand-computed DeepSeek off-peak bill. The previous double-count
      formula fails that test.
- [x] A call whose model has no `models.prices` row is refused at settle
      time rather than stored as `$0`. Startup refuses a configured chain
      hop that has no price row.
- [x] Each call is still priced at the sheet in force when that call
      started. A job that crosses a peak boundary keeps per-call windows.
- [x] Existing monthly-cap and job-budget tests use the corrected formula.
- [x] Docs that describe the cost formula or the zero-cost missing row are
      updated in this task.

## Verification

- `make verify` green; a unit test fails on the old double-count formula
  and passes on the corrected bill.
- Definition of done: `planning/checklists/definition-of-done.md`.

**Result (2026-12-28):** `make verify` green at `eec47b8d`. `TestBillChargesCachedInputOnceAtTheCacheRate`
fails on the old formula and passes on `bill()`; `TestBillUsesTheSheetInForceWhenTheCallStarted`
pins per-call windows; `TestBillFloorsUncachedInputAtZero`; `TestBillRefusesAnUnpricedModel`;
`TestRequirePricesSkipsAFakeHop`; `TestSettleRefusesAnUnpricedCallAndWritesNoRow`;
`TestAnUnpricedStepFailsRatherThanSpendingNothing` (replaces the test that asserted an
unpriced model costs nothing).

## Files Modified

- `backend/model/price.go` — `bill()`, `PriceTable.Bill`, `WithCostAt` delegates
- `backend/model/prices.go` — `ModelRef`, `RequirePrices`, `ChainRefs`
- `backend/model/errors.go` — `ErrUnpriced`
- `backend/model/price_bill_test.go` — new formula and refusal tests
- `backend/usage/limiter.go` — `Settle` bills strictly
- `backend/usage/settle_price_test.go` — new
- `backend/research/engine.go` — `costOf` returns an error
- `backend/research/service.go` — `recordPlanSpend` skips and logs an unpriced row
- `backend/research/spend_test.go` — unpriced step now fails
- `backend/cmd/tributary/main.go` — startup `RequirePrices`
- `docs/src/content/docs/reference/configuration.md` — the formula and the refusal

## Notes

- Follow `harness.mdc`. `evals.RequirePrices` already refuses an unpriced
  eval; this task brings the live ledger to the same rule.
- Do not reprice historical `usage_events` rows in this task. The proof
  records that older rows used the previous formula.
- Re-read the DeepSeek price page in the implementing session before
  changing any committed rate.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F14 T105 S1 Record the settled feature order and the two-hop model chain. | 6dee57e3 |
| S2 | V0B F14 T105 S2 Plan the corrected bill and the unpriced-hop refusal. | 6ce51176 |
| S3 | V0B F14 T105 S3 Name the uncensored catalogue ids and add the model comparison. | beb9055c |
| S4 | V0B F14 T105 S4 Clear the ambient Tributary secrets before the CLI tests run. | a80faffc |
| S5 | V0B F14 T105 S5 Bill a call's uncached input at the input rate. | 79dc9e1d |
| S6 | V0B F14 T105 S6 Refuse an unpriced hop at startup and at settle. | dc73ff02 |
| S7 | V0B F14 T105 S7 Document the corrected cost formula. | eec47b8d |
| S8 | V0B F14 T105 S8 Record the T105 acceptance and verification. | b8d4f35f |
| S9 | V0B F14 T105 S9 Record close-out for the provider bill. | — |

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-28
**Codebase snapshot:** `9512a3f2` (`main` after the dependency bumps), on branch
`v0b-F14-T105-correct-usage-bill`
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F14
**Task:** T105
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Goal: every settled usage row stores the provider's actual bill. Two defects today:

1. **Double-counted cache.** `Usage.WithCostAt` (`backend/model/price.go:144`) bills
   `InputTokens` at the full input rate and then adds `CachedInputTokens` at the cache
   rate. The provider's `InputTokens` already includes cached tokens, so a cache hit is
   charged twice.
2. **A missing price row is silent zero.** `WithCostAt` returns `Cost{}` when the
   table has no row (`price.go:146-148`), so an unpriced hop spends money the monthly
   cap never sees. `evals.RequirePrices` already refuses an unpriced eval; the live
   ledger has no such rule.

Key files:

| Path | Role |
| --- | --- |
| `backend/model/price.go` | `WithCostAt` — the formula and the missing-row branch |
| `backend/model/usage.go` | `Usage` (`InputTokens`, `CachedInputTokens`, …) and `UsageRecord.At` |
| `backend/model/price_test.go`, `price_window_test.go`, `price_resolve_test.go` | Formula tests |
| `backend/research/service.go:387` | Plan-spend settle path |
| `backend/research/engine.go:379` | `Engine.costOf` — job spend |
| `backend/usage/limiter.go:209` | `Handle.Settle` — the user ledger |
| `backend/evals/run.go:272`, `backend/evals/controlcost.go:66`, `backend/cli/eval_controls.go:333` | Eval spend (already covered by `RequirePrices`) |
| `backend/usage/estimate.go:47` | Reservation estimate — a *bound*, not a bill |
| `backend/cmd/tributary/main.go:377`, `backend/stack/research_service.go:82` | Startup wiring for the live price table |
| `backend/model/wire.go:12` | `NewChainFromConfig` — where hop model ids are known at startup |

Invariants:

- Each call is priced at the sheet in force when it started (`UsageRecord.At`); a job
  crossing a peak boundary keeps per-call windows. Do not change that.
- Do not reprice historical `usage_events` rows.
- No paid API call in tests: use `model.NewPriceTable` fixtures and fake models.
- The corrected formula must make the old double-count arithmetic *fail* a test.

### Binding choices (recorded here; the intent does not settle them)

1. **A missing price row is an error at settle, not at startup, for the ledger
   paths.** `WithCostAt` keeps its zero-cost return so `Estimator.Estimate` (a
   reservation *bound*) and a caller with no time still behave; a new
   `PriceTable.Bill(u, provider, model, at) (Cost, error)` is the settle-time entry
   point and returns a named error when no row exists. Rationale: a reservation that
   cannot be priced should not block a reader's answer, but a settled bill that
   cannot be priced must be visible rather than silently free.
2. **Startup refuses a configured hop with no price row.** Add a check beside the
   existing chain construction in `backend/cmd/tributary/main.go`, reusing
   `evals.UnpricedModels`'s shape but in `model` (the `model` package must not import
   `evals`). Name the check `model.RequirePrices(prices, refs) error`; the chain is
   the ref source, read from `cfg.Models.ChatChain` and `cfg.Models.UtilityChain`.
   Skip a `kind: fake` provider, because a dev stack has no price sheet.
3. **The three settle call sites use `Bill` and surface its error**, each in its own
   way: `Handle.Settle` returns the error (the ledger row must not be written
   unpriced); `Engine.costOf` returns `(float64, error)` and the engine treats an
   unpriced call as a step failure with a named reason; `recordPlanSpend` logs a
   warning naming the provider/model and skips the row, because the plan step has
   already succeeded and failing the job there would lose work.
4. **The formula is one function.** Both `Bill` and `WithCostAt` call a shared
   unexported `bill(usage, rates) float64` so there is exactly one arithmetic site.

### Steps

1. Read `backend/model/price.go` in full and the four call sites in the table above.
   → verify: you can state which paths settle a bill and which only estimate.
2. Add the failing test first: `backend/model/price_bill_test.go` with a
   hand-computed DeepSeek off-peak fixture — `InputTokens: 1_000_000`,
   `CachedInputTokens: 400_000`, `OutputTokens: 100_000`, `ReasoningTokens: 50_000`,
   off-peak `$0.15` input / `$0.60` output / `$0.60` reasoning / `$0.003` cache.
   Expected `600_000*0.15/1e6 + 400_000*0.003/1e6 + 100_000*0.60/1e6 +
   50_000*0.60/1e6`. Add a second case asserting the *old* formula (full rate on all
   1,000,000 input plus cache) gives a different number, so the test would have failed
   before the fix. → verify: `go -C backend test ./model/ -run TestBill` fails with the
   current code, naming the double count.
3. Implement `bill`, rewrite `WithCostAt` to call it, and add `PriceTable.Bill`
   returning a named `ErrUnpriced` error. → verify: the new test passes and the old
   formula case now asserts the corrected number.
4. Add `model.RequirePrices` and call it at startup for both chains, skipping fake
   providers. → verify: a unit test proves a configured non-fake hop with no row
   refuses, and a fake hop is allowed.
5. Move the three settle call sites to `Bill`, each handling the error per binding
   choice 3. → verify: `go -C backend test ./research/ ./usage/` passes, and a new test
   proves `Handle.Settle` returns an error and writes no row for an unpriced call.
6. Update the monthly-cap and job-budget tests that assumed the old formula.
   → verify: `go -C backend test ./research/ ./usage/ ./evals/ ./cli/` passes.
7. Re-read the DeepSeek price page and confirm the committed `tributary.template.yaml`
   rows still match; change nothing unless a rate is wrong.
   → verify: the rates in the template equal the page you read, and the plan records
   the URL and date.
8. Update the docs that state the cost formula or the zero-cost missing row
   (`docs/src/content/docs/reference/configuration.md` and the pricing/reference page
   that names `models.prices`). → verify: no doc still says a missing row costs zero.
9. `make verify` → verify: green.

### Tests to add

- `backend/model/price_bill_test.go` — the hand-computed off-peak bill; the same
  tokens at the peak sheet; `CachedInputTokens > InputTokens` floors uncached at zero;
  `Bill` returns `ErrUnpriced` for a missing row while `WithCostAt` still returns
  zero; a fake-kind hop passes `RequirePrices`.
- `backend/usage/limiter_test.go` — `Settle` with an unpriced record returns an error
  and writes nothing.
- `backend/research/` — `costOf` surfaces an unpriced call as a named step failure.
- Existing `price_window_test.go` / `price_resolve_test.go` / `estimate_test.go` cases
  updated to the corrected arithmetic where they encode the old formula.

### Commit subjects

1. `V0B F14 T105 S2 Bill a call's uncached input at the input rate.`
2. `V0B F14 T105 S3 Refuse an unpriced hop at startup and at settle.`
3. `V0B F14 T105 S4 Move the settle paths onto the priced bill.`
4. `V0B F14 T105 S5 Document the corrected cost formula.`

(`S1` is already used on this branch by the planning commit.)

### Verify commands

- `make verify`
- `go -C backend test ./model/ ./usage/ ./research/ ./evals/ ./cli/`

### Risks / pitfalls

- `Estimator.Estimate` must keep returning zero for an unpriced model: it sizes a
  reservation before a call exists, and refusing there would block a reader's answer
  for a config mistake. Only the *settled* bill is strict.
- `Engine.costOf` gaining an error return touches every caller; check
  `maxAttemptsFor`/`recordFailure` still report the existing reasons and add the new
  one rather than reusing `internal`.
- `RequirePrices` at startup must not break the dev stack, whose providers are
  `kind: fake` with no prices.
- `CachedInputTokens > InputTokens` is possible in a bad provider response; floor at
  zero rather than producing a negative bill.

### Pause points

- none. No auth, migration, secret or payment change; a formula change is fully
  revertible.

### Out of scope

- Repricing historical `usage_events` rows.
- The `WithCost`-only paths (evals, controls) beyond making them agree with the new
  arithmetic.
- Per-stage cost reporting on jobs, dumps and eval reports — that is T106.
- The uncensored hop and its OpenUncensored price row — T107/T108.

## Learnings

Nothing to capture beyond the dialectic entry — the slice was a formula correction
plus a strictness change at three settle sites. The encoded class lives in
`harness.mdc`: a cost formula that charges a token twice hides the spend it was
meant to cap.

Two facts a later task should not rediscover:

- `PriceTable.Bill` is the strict settle-time entry point; `WithCostAt` stays
  lenient only because `Estimator.Estimate` sizes a reservation before a call
  exists. Do not make the estimator strict — it would refuse a reader's answer
  over a config mistake.
- `Engine.costOf` now returns an error, so an unpriced call fails the step with a
  named reason instead of spending zero. `recordPlanSpend` deliberately logs and
  skips rather than failing the job, because the plan step has already succeeded.

## Manual test

1. `cd backend && go test ./model/ -run 'TestBill|TestRequirePrices' -v`
   Success: every case passes, including `TestBillRefusesAnUnpricedModel` and
   `TestRequirePricesSkipsAFakeHop`.
2. `cd backend && go test ./usage/ -run TestSettle -v`
   Success: `TestSettleRefusesAnUnpricedCallAndWritesNoRow` passes and reports no
   settled row for the unpriced call.
3. Remove one `models.prices` row from a local config copy, then start the server
   against it. Success: startup fails naming the unpriced `provider/model`; restore
   the row and it starts.
4. On the local stack, ask one quick question. Success: the answer streams and
   `GET /v1/usage/me` shows a non-zero month-to-date cost for the turn.
