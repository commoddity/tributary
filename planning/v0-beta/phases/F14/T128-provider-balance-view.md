# T128 — Show provider balance and weekly usage in the admin console

**Status**: Pending
**Feature**: F14
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T127
**Next**: —
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: an operator opening the admin Users view can see, per user, their current
OpenUncensored balance and the spend that balance lost over the last seven days,
and can refresh one user's reading on demand. A second block at the top of the Spend
section shows the instance-level DeepSeek balance. Today the card shows only
`Today: N · Month spend: $X` and neither provider's balance is visible anywhere.

Neither provider offers usage history: OpenUncensored's `credits` returns
`remaining_usd`, `balance_usd` and `pending_usage_usd`, and DeepSeek's
`user/balance` returns `total_balance`, `granted_balance`, `topped_up_balance` and
`is_available`. A weekly figure is therefore a delta between two readings this app
stores itself.

DeepSeek is treated as one shared instance account: its balance appears once, at
instance level, and no per-user DeepSeek figure is shown. OpenUncensored keys are
bought per user, so its balance is per user.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-28 | created | — | Pending | stub from the balance-view grilling; balances and a rolling weekly delta in the admin console | |

## Requirements

- [ ] A provider-neutral balance client reads OpenUncensored `GET /v1/credits`
      (`remaining_usd`) and DeepSeek `GET /user/balance` (`total_balance`,
      `granted_balance`, `topped_up_balance`, `is_available`) with the key for that
      provider. A provider with no balance endpoint reports "not supported" rather
      than zero.
- [ ] Migration: a balance-sample table keyed by `(provider, subject, read_at)` with
      the remaining amount and the source of the reading (`read`, `scheduled`,
      `save`). Samples older than 90 days are pruned on write. Down file restores the
      previous shape.
- [ ] Samples are taken three ways: on every balance read, by a daily background loop
      in the API process, and once at key save. The loop is bounded like the
      suggestion refresher and never blocks a request.
- [ ] Weekly usage is a rolling seven-day delta from the stored samples, reported per
      provider. With no sample old enough to compare, the figure reads as unknown
      rather than zero.
- [ ] `GET /v1/admin/users` gains an additive per-user balance field for
      OpenUncensored only, plus the weekly delta. A separate admin-only route returns
      the instance-level DeepSeek balance and its weekly delta.
- [ ] The Users card gains a balance line with a refresh button scoped to that user's
      card. The balance is fetched lazily, never when the list loads. A failed read
      shows the error inline with the button still available, never a zero.
- [ ] A user with no stored key shows no personal balance, notes that their calls use
      the instance key, and keeps their existing spend figure.
- [ ] The Spend section gains an instance-balance block naming the DeepSeek
      `total_balance`, with `granted_balance` called out when non-zero because it
      expires and `topped_up_balance` beside it.
- [ ] Tests: the balance client parses both responses; a failed read surfaces as an
      error not zero; the delta is correct across samples and unknown with one; the
      route refuses a non-admin; component tests for the card line, the refresh, the
      no-key state and the instance block.
- [ ] OpenAPI and the configuration docs updated; `TestRoutesMatchSpec` green.

## Verification

- `make verify` green; DB integration test for the sample table and the delta.
- A local check: open the Users view with one keyed user and see a balance and a
  weekly figure; press refresh and see the reading change.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `vue.mdc`, `security.mdc`, `accounts.mdc` and `database.mdc`.
- Every balance read is an outbound call authenticated with a user's key; the lazy
  fetch and the per-card refresh exist so a Users list does not fan out one call per
  user on open.
- `granted_balance` is DeepSeek's not-yet-expired free credit, not usage and not a
  top-up. A view that showed only `total_balance` would appear to drop for no reason
  when credit expires.
- This task does not change the monthly cap or how spend is metered; it reads
  balances the providers report.
