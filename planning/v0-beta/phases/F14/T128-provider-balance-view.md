# T128 — Show provider balance and weekly usage in the admin console

**Status**: InProgress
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
| 2026-12-29 | planned | Pending | Planned | six slices; balance client, sample table, live and stored reads, admin routes, Users card and Spend block, docs | |
| 2026-12-29 | started | Planned | InProgress | slice 1, the balance endpoint table | |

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

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-29
**Codebase snapshot:** `admin-console-settings-main` + S29 (`main` after #130), Go 1.27, Postgres ParadeDB, Vue 3.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F14
**Task:** T128
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Goal: an operator can read each user's OpenUncensored balance and its rolling
seven-day drop, plus the instance DeepSeek balance, in the admin console. Nothing
here charges, caps or meters: it reads a number the provider reports and stores the
reading so a delta can exist at all.

Key files:

- `backend/keys/check.go` — already resolves a balance URL per provider kind
  (`balanceURL`). The new client reuses that mapping rather than inventing a second
  one, so a provider that can be verified is exactly a provider that can be read.
- `backend/model/providers.go` — `providers` declares each kind's wire and base URL.
- `backend/admin/admin.go` — `Deps`, `UsageReader`, `handler`, `NewRead`,
  `ReadHandlers`, `userRow`, `listUsers`, `getSpend`.
- `backend/admin/provider_keys.go` — `ProviderKeyAdapter`, `defaultKeyProvider`.
- `backend/admin/writes.go` — `storeProviderKey` (the save-time sample goes here).
- `backend/server/routes.go` — admin route mounting, all under `auth.AdminManage`.
- `backend/database/queries/provider_keys.sql`, `backend/database/migrations/00045_*`.
- `backend/stack/suggestions.go` — `SuggestionRefresher.Run`, the bounded background
  loop shape to copy (wait helper, retry interval, never stops on error).
- `backend/cmd/tributary/main.go` — `srv.SetBackground` is where a loop is registered.
- `frontend/src/lib/admin.ts`, `frontend/src/views/AdminView.vue`,
  `frontend/src/views/AdminView.test.ts`, `frontend/e2e/admin.spec.ts`.

Invariants that apply:

- A failed read is an error, never a zero (intent, F14 Decisions 8).
- No paid API call in tests: the balance client's tests use `httptest` servers.
- Generated sqlc code is never hand-edited: edit `backend/database/queries/*.sql`
  and `backend/database/migrations/*.sql`, then `make sqlc`.
- Every non-health route declares exactly one permission through the route helper;
  the enumeration test in `backend/cmd/tributary/routes_test.go` fails otherwise.
- No question text, corpus passage or key material in the admin payload. Only a
  last-four tail and dollar figures.
- A provider with no balance endpoint reports "not supported". DeepSeek is
  instance-level: one figure, no per-user DeepSeek row.

**Binding choices recorded here (a later task copies only these lines):**

1. The client lives in a new package `backend/balance`. `balanceURL` moves there
   from `keys` and `keys.CheckKey` calls it, so one table maps a provider kind to
   its balance endpoint.
2. The sample table is `provider_balance_samples (id bigserial, provider text,
   subject text, remaining_usd numeric(14,6), source text, read_at timestamptz)`,
   with `CHECK (source IN ('read','scheduled','save'))` and an index on
   `(provider, subject, read_at DESC)`. `subject` is `''` for an instance-level
   reading (DeepSeek).
3. The delta is `oldest sample at or before now-7d` minus `newest sample`, clamped
   at zero for a balance that was topped up. Fewer than two samples, or none old
   enough, is `null` in JSON and "unknown" in the UI.
4. `GET /v1/admin/users` carries only **stored** readings, so the list costs one
   query and no outbound calls. The live read is its own route:
   `GET /v1/admin/users/{id}/balance`, which reads live, stores a `read` sample, and
   returns the figure plus the delta.
5. `GET /v1/admin/balance` returns the instance DeepSeek balance, its
   `granted_balance`/`topped_up_balance` split and its weekly delta.

### Steps

1. Move the balance-endpoint table into `backend/balance/url.go` as
   `Endpoint(kind, baseURL string) (string, bool)`; `keys.balanceURL` becomes a call
   to it. Add `openuncensored` and `openai_compatible` → `<base>/credits`, `deepseek`
   → `https://api.deepseek.com/user/balance`.
   → verify: `go -C backend test ./keys ./balance` green, `make lint` clean.
2. **Failing test first.** `backend/balance/client_test.go` with two `httptest`
   servers: one answering the OU shape (`{"data":{"remaining_usd":12.5,...}}`) and
   one the DeepSeek shape (`{"is_available":true,"balance_infos":[{"currency":"USD",
   "total_balance":"113.11","granted_balance":"0.00","topped_up_balance":"113.11"}]}`).
   Assert the parsed figures; assert a 500 and a malformed body each return an error
   and no zero; assert an unknown kind returns `ErrNotSupported`.
   → verify: the test fails because `balance.Read` does not exist.
3. Implement `balance.Read(ctx, Request{ProviderKind, BaseURL, Key, Client})
   (Reading, error)` with `Reading{Provider, RemainingUSD, TotalUSD, GrantedUSD,
   ToppedUpUSD, Available, At}` and `ErrNotSupported`.
   → verify: step 2's test passes.
4. Migration `00048_provider_balance_samples.sql` (up: table, check, index; down:
   drop table) plus `backend/database/queries/balance.sql` with `InsertBalanceSample`,
   `LatestBalanceSample`, `BalanceSampleAtOrBefore`, `LatestBalanceSamples` (per
   subject), `PruneBalanceSamples`. Run `make sqlc`.
   → verify: `make sqlc` leaves no diff, `go -C backend build ./...` green.
5. Store methods in `backend/database/store/balance.go`:
   `RecordBalanceSample`, `LatestBalanceSample`, `WeeklyBalanceDelta`,
   `LatestBalanceBySubject`, `PruneBalanceSamples`. Pruning runs on write.
   → verify: `backend/database/store/balance_integration_test.go` (build tag
   `integration`) asserts insert → latest, two samples seven days apart give the
   delta, one sample gives `ok=false`, and a 91-day-old row is pruned by the next
   write. Run `TEST_DATABASE_URL=… make test-integration`.
6. **Failing test first.** `backend/admin/balance_test.go`: the users list carries
   `balance` for an OU-keyed user and not for a user with no key; a user with no key
   has `balance_note` saying the instance key is used; `GET /v1/admin/users/{id}/balance`
   refuses a non-admin (403) and returns the live figure plus delta for an admin;
   `GET /v1/admin/balance` returns the DeepSeek figure and its split. Fakes only.
   → verify: the tests fail because the fields and routes do not exist.
7. Implement `admin.BalanceReader` (`Read(ctx, provider, baseURL, key)`) and
   `admin.BalanceStore` (`Record`, `Latest`, `Delta`, `LatestBySubject`) interfaces,
   adapters over `balance` and `store`, the `userRow` fields
   (`balance_usd *float64`, `balance_delta_usd *float64`, `balance_note string`),
   `getUserBalance`, `getInstanceBalance`, and their `ReadHandlers` entries.
   → verify: step 6 passes.
8. Mount `GET /v1/admin/users/{id}/balance` and `GET /v1/admin/balance` in
   `backend/server/routes.go` under `auth.AdminManage`; add both to
   `backend/cmd/tributary/routes_test.go` and `backend/openapi.yaml`.
   → verify: `go -C backend test ./cmd/tributary ./server` green and
   `TestRoutesMatchSpec` passes.
9. Wire it in `backend/cmd/tributary/main.go`: build the balance client, pass it and
   the store adapter to `admin.Deps`, and register a daily
   `BalanceSampler` background loop (copy `SuggestionRefresher`'s shape; `Every` 24h,
   `Retry` 1h, skips when there is no key or the provider is unsupported).
   Record a `save` sample from `storeProviderKey` after a successful save.
   → verify: `go -C backend build ./...` and a unit test for the sampler's
   skip-on-unsupported and skip-on-no-key paths.
10. **Failing test first.** `frontend/src/views/AdminView.test.ts`: the Users card
    shows the balance and the weekly drop for a keyed user; the refresh button calls
    `refreshBalance` and shows the new figure; a failed refresh shows the error and
    leaves the button enabled; a user with no key shows the instance-key note and no
    balance line; the Spend section shows the instance DeepSeek block with
    `granted_balance` only when non-zero.
    → verify: the tests fail because the controls do not exist.
11. Implement `frontend/src/lib/admin.ts` types and calls
    (`UserBalance`, `InstanceBalance`, `refreshUserBalance`, `loadInstanceBalance`)
    and the `AdminView.vue` card line, refresh button, no-key note and Spend block.
    → verify: step 10 passes, `make web-lint web-typecheck` clean.
12. Extend `frontend/e2e/admin.spec.ts` with the balance line, the refresh and the
    instance block; add the two new routes to its `**/v1/**` fulfil map.
    → verify: `yarn test:e2e e2e/admin.spec.ts` green.
13. Docs: `docs/src/content/docs/reference/configuration.md` (the admin routes and
    the two balance endpoints), and the admin section of
    `docs/src/content/docs/concepts/web-app.md`.
    → verify: `rg -n 'admin/balance|weekly delta' docs/` finds both pages;
    `make lint-comments` clean.

### Tests to add

- `backend/balance/client_test.go`: OU shape, DeepSeek shape, 500, malformed body,
  unknown kind, a missing key refused before any request.
- `backend/database/store/balance_integration_test.go`: insert/latest, seven-day
  delta, single-sample unknown, 90-day prune, per-subject latest.
- `backend/admin/balance_test.go`: list fields for a keyed and an unkeyed user,
  live route, instance route, 403 for a non-admin, a failed read as an error.
- `backend/stack` or `backend/cmd/tributary`: sampler skip paths.
- `frontend/src/views/AdminView.test.ts`: five cases above.

### Commit subjects

1. `V0B F14 T128 S1 Read a provider balance from its own endpoint.`
2. `V0B F14 T128 S2 Store a balance sample and prune the old ones.`
3. `V0B F14 T128 S3 Report each user's balance and seven-day drop.`
4. `V0B F14 T128 S4 Sample every balance once a day in the background.`
5. `V0B F14 T128 S5 Show the balances in the admin console.`
6. `V0B F14 T128 S6 Document the balance routes and their delta.`

### Verify commands

- `make verify`
- `TEST_DATABASE_URL=postgres://tributary:tributary@127.0.0.1:5433/test_evals?sslmode=disable make test-integration`
- `cd frontend && yarn test run src/views/AdminView.test.ts && yarn test:e2e e2e/admin.spec.ts`

### Risks / pitfalls

- `usage_events` and this table both key on `subject`; a deleted auth user leaves
  orphan samples. Pruning by age is the only cleanup, which the stub allows.
- Numeric columns scan as `pgtype.Numeric`; convert once in the store, not in the
  handler, so the JSON stays a float.
- The Users list must not call out per user. A stored-only read is the whole point of
  binding choice 4; a test asserts the fake client saw zero calls during the list.
- DeepSeek's `balance_infos` is an array of currencies. Read the `USD` entry and treat
  a missing one as an error rather than zero.
- A top-up makes the delta negative. Clamp at zero and say "no drop" rather than
  showing a negative spend.

### Pause points

- none. No auth change, no destructive migration (a new table), no secret written to
  a tracked file, no paid call in a test.

### Out of scope

- Changing the monthly cap, the job budget or how spend is metered.
- Per-user DeepSeek balances: DeepSeek is one shared account.
- Historical charts beyond the single rolling seven-day delta.
- Reading balances for a provider the chain does not name.
