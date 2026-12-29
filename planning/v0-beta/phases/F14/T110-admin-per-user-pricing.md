# T110 — Per-user pricing view on the admin modal

**Status**: Done
**Feature**: F14
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T106, T109
**Next**: T111
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: an admin opens the admin modal Spend section and reads each user's
pricing, not only a month-to-date dollar total. The current table keys
subjects by id and shows spend and in-flight reservations. The new view
lists each user by email with month-to-date cost, token split, cost by
usage kind and research method, provider/model mix, and route-reason
counts. Selecting a user shows that user's jobs. The view is
`admin:manage` only and carries no question text or corpus passage.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-27 | created | — | Pending | stub from the confirmed F14 intent | |
| 2026-12-29 | planned | Pending | Planned | two admin reads, the route-reason writer they depend on, the Spend table and its drill-down | |
| 2026-12-29 | started | Planned | InProgress | slice 1, the route reason on the recorded call | |
| 2026-12-29 | executed | InProgress | InProgress | nine slices; verify, integration and 38 browser specs green | |
| 2026-12-29 | completed | InProgress | Done | `make verify-all` green; INDEX ✅ | |

## Requirements

- [x] An admin-only read returns per-user pricing for the current UTC
      month: email, `spend_usd`, outstanding reservations, uncached input
      tokens, cached input tokens, output tokens, reasoning tokens, cost
      by usage kind (`quick`, `research`, `utility`, `eval`), cost by
      research method, cost by provider and model, and counts of route
      reasons `trigger`, `refusal`, `pin` and `provider_error`.
- [x] Selecting a user returns that user's jobs for the month: job id,
      method, corrected `spend_usd`, token split, and whether the job
      was fallback-pinned. The payload has no question text and no
      passage text.
- [x] The admin modal Spend section renders the per-user table and the
      selected user's job list. Empty, loading, error and forbidden
      states are covered. The existing instance total and monthly-cap
      form stay.
- [x] Users are shown by email. A subject id alone is not the label.
- [x] `GET /v1/usage/me` still hides spend, cap and outstanding amounts
      from a non-admin caller.
- [x] OpenAPI and the admin docs describe the new read. Register the
      route family in the spec test.
- [x] Frontend tests cover empty spend, one user with a method split,
      job drill-down, and a non-admin refusal.
- [x] DB integration test joins usage rows to research jobs for the
      method split.

## Verification

- `make verify` green; `go -C backend test ./api/ -run TestRoutesMatchSpec`
  passes.
- `make test-integration` green for `TestMonthPricingFoldsKindMethodProviderAndRouteReason`,
  `TestMonthPricingKeepsAUtilityRowWithNoJob` and `TestMonthJobsForSubjectOmitsTheQuestion`.
- `make test-e2e` green: 38 specs, including the Spend table and its drill-down.
- Admin modal Spend section exercised in the browser: open a user, read
  the method split, confirm no question text is shown.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `vue.mdc`, `accounts.mdc` and `security.mdc`. No new permission:
  the existing `admin:manage` guard stays.
- T110 depends on T106 for the corrected bill and T109 for route
  reasons. If T109 has not landed route reasons, the view still ships
  the cost breakdown and shows route counts as zero.

## Reality notes

- `usage_events.route_reason` (migration `00046`) is written by **nothing**. `InsertUsageEvent`
  carries the column and `ListUsageByJob` reads it, but no call site sets
  `RouteReason`, so the counts this task shows would be a permanent zero and the
  requirement in T109 ("record the route reason on the usage row") is only half met.
  T110 closes that in slice 1, before the view reads it.
- `model.Chain` knows a call failed over (`GenerateResponse.ProviderFallback`) and knows
  why (`ErrRefused` for a refusal, any other error for a provider error), but it does not
  tell the recorder which. The recorder is `usage.Recorder`; the ledger row is built in
  `usage.Handle.Settle` and `research.Engine.costCalls`, both of which drop everything
  except provider, model, tokens and cost.
- The pin (`research_jobs.fallback_pinned`) is set at job creation by a trigger hit
  (`research/service.go`) and later by `persistFallbackHold`. Only the second knows it
  happened inside a step, so the route reason for a trigger-pinned job is read from the
  job row rather than from the hold.
- `GET /v1/admin/spend` already returns a `subjects` map keyed by subject id. The task's
  requirement that users are labelled by email means the new read joins the directory,
  not that the existing route changes shape.
- `research_jobs.method` is a text column, not an enum, and `research_jobs.spend_usd` is
  the job's own settled total. A job with no `usage_events` rows still has `spend_usd`.
- `GET /v1/usage/me` (`backend/api/usage.go`) returns limits and counts only; its test
  already asserts that `spend_usd`, `monthly_cap_usd` and `outstanding_usd` are absent
  from the body. Nothing in this task changes it, and that test is the guard.
- `frontend/src/components/AdminModal.vue` passes every admin call as a prop, so a new
  read is a new prop there and in `frontend/src/lib/admin.ts`.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F14 T110 S1 Plan the per-user pricing view. | ac1e8b12 |
| S2 | V0B F14 T110 S2 Record why a call moved off the primary hop. | 500d227c |
| S3 | V0B F14 T110 S3 Carry the route reason onto the ledger row and the job. | b2d3ce44 |
| S4 | V0B F14 T110 S4 Read the month's bill grouped by kind and method. | c6450423 |
| S5 | V0B F14 T110 S5 Serve the per-user pricing read. | dd2d610c |
| S6 | V0B F14 T110 S6 Record the pricing commits in the task file. | eaf8bd5c |
| S7 | V0B F14 T110 S7 Show the per-user bill in the Spend section. | 045dfa57 |
| S8 | V0B F14 T110 S8 Prove the pricing view in the browser. | 3bbc60d4 |
| S9 | V0B F14 T110 S9 Document the pricing routes. | d01f6dd7 |
| S10 | V0B F14 T110 S10 Record the pricing view's acceptance and files. | cf2a102f |
| S11 | V0B F14 T110 S11 Commit the generated querier for the pricing reads. | 30ba0bd7 |
| S12 | V0B F14 T110 S12 Record close-out for the per-user pricing view. | — |

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-29
**Codebase snapshot:** `f760a403` (T128 merged), branch
`v0b-F14-T110-admin-per-user-pricing`
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F14
**Task:** T110
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Goal: an operator opening Spend reads each user's month-to-date bill broken down by
usage kind, research method, provider/model and route reason, labelled by email, and
can open one user to see that user's jobs. No question text and no passage text leaves
the server.

The bill already exists per call: `usage_events` holds one row per model call with
`kind`, `provider`, `model`, the token split, `cost_usd` and `job_id`. What is missing
is (a) the join that groups those rows by research method, which lives on
`research_jobs.method`, and (b) any writer for `route_reason`, which is declared and
read but never set — so this task writes it first, in slice 1, before the view depends
on it.

Key files:

| Path | Role |
| --- | --- |
| `backend/model/fallback_hold.go` | `FallbackHold`: where a pin and its reason live |
| `backend/model/chain.go` | `hopsFor`, the failover loop, `record` — where a call learns why it moved |
| `backend/model/usage.go` | `UsageRecord`, the record the chain hands the ledger |
| `backend/usage/limiter.go` | `Handle.Settle` builds the ledger row |
| `backend/research/engine.go` | `costCalls` builds the research ledger rows |
| `backend/research/service.go` | `TriggerPinsJob` seeds the pin at job creation |
| `backend/database/queries/pricing.sql` | new: the month's rows, grouped for folding |
| `backend/database/store/pricing.go` | new: the store method and its row types |
| `backend/admin/pricing.go` | new: the two handlers |
| `backend/server/routes.go` | route registration |
| `backend/openapi.yaml` | the spec |
| `frontend/src/lib/admin.ts` | the client calls and types |
| `frontend/src/views/AdminView.vue` | the Spend section |

Invariants:

- `admin:manage` only. No new permission and no change to the auth path.
- The payload carries no `question` and no passage text. A job row names its id,
  method, spend, token split and pin flag — nothing a reader wrote.
- `GET /v1/usage/me` keeps hiding spend, cap and outstanding amounts.
- One query for the month's rows; the handler must not loop over subjects issuing
  queries (N+1).
- No paid call in any test.

### Binding choices

1. **The route reason is written where the call is recorded, not derived later.**
   `model.UsageRecord` gains `RouteReason`. `Chain.hopsFor` returns the reason a call
   started on a later hop (`pin` when the hold was already pinned, `trigger` when the
   pin came from the trigger list), and the failover loop sets `refusal` or
   `provider_error` for the call that answers after a failed hop. An empty value means
   the primary answered. `usage.Handle.Settle` and `research.Engine.costCalls` copy the
   field onto the ledger row.
2. **A trigger pin and a refusal pin are told apart by the hold's own reason.**
   `FallbackHold` gains a `RouteReason` field. `research.Service` seeds it with
   `trigger` when `TriggerPinsJob` fires at creation; `Chain.noteSensitiveFailover` sets
   it to `refusal` when a real refusal pins. A job pinned in an earlier step therefore
   reports the reason it was pinned for, which is what the operator needs to see.
3. **The month's rows come from one grouped query, folded in Go.** The query groups by
   `(subject, kind, method, provider, model, route_reason)` and sums tokens and cost;
   `method` comes from a `LEFT JOIN research_jobs ON research_jobs.id::text =
   usage_events.job_id` so a utility row with no job lands in an empty method. Folding
   in Go keeps the response shape one struct per user instead of one row per
   combination.
4. **Two routes, both `admin:manage`.** `GET /v1/admin/pricing` returns the per-user
   list for the current UTC month; `GET /v1/admin/users/{id}/pricing` returns that
   user's jobs for the same month. Both are registered in `api/openapi_test.go`'s
   committed-spec run and added to `backend/openapi.yaml` in the same commit.
5. **Email comes from the directory, spend comes from the ledger.** A subject the
   ledger knows but the directory does not is listed with an empty email rather than
   dropped, so a deleted user's spend is still visible.
6. **The Spend table replaces the subject-id table.** The existing `subjects` map on
   `GET /v1/admin/spend` stays in the API (other callers and the tests use it) but the
   view stops rendering it; the new table is keyed by email and carries the breakdown.

### Steps

1. Read `fallback_hold.go`, `chain.go` (`hopsFor`, `Generate`, `record`),
   `usage/limiter.go` (`Settle`) and `research/engine.go` (`costCalls`).
   → verify: you can say which function decides the reason and which three call sites
   copy it onto a row.
2. Failing test in `backend/model/`: a chain whose primary refuses and whose fallback
   answers records `RouteReason == "refusal"`; a chain whose primary returns a
   non-refusal error records `provider_error`; a chain answering on the primary records
   an empty reason; a chain whose hold was pinned before the call records the hold's
   reason.
   → verify: the test fails because `UsageRecord` has no such field.
3. Add `RouteReason` to `model.UsageRecord` and `FallbackHold`, set it in `hopsFor` and
   the failover loop, and seed `trigger` in `research.Service`.
   → verify: the new test passes and the existing chain tests still pass.
4. Failing test in `backend/usage/`: `Handle.Settle` writes the reason it was given
   through to the store request.
   → verify: fails before the field is copied.
5. Copy the field in `usage.Handle.Settle` and `research.Engine.costCalls`.
   → verify: green.
6. Integration test in `backend/database/store/`: a settled research call whose record
   carries `refusal` reads back from `UsageByJob` with that reason.
   → verify: fails until the insert carries the column.
7. Pass the column in `InsertUsageEvent`'s three call sites in
   `backend/database/store/research.go` and `usage.go`.
   → verify: `make test-integration` green for the new test.
8. Write `backend/database/queries/pricing.sql` with one `:many` query,
   `MonthPricingRows`, grouping by `(subject, kind, method, provider, model,
   route_reason)` and summing input, cached input, output, reasoning and cost, plus the
   subject's outstanding reservations in a second `:many`, `MonthOutstandingBySubject`.
   → verify: `make sqlc` produces `pricing.sql.go` with typed fields and no `interface{}`.
9. Add `backend/database/store/pricing.go`: `PricingRow`, `UserPricing` (the folded
   per-user struct: email is filled by the handler), `PricingMonth(ctx, since)`, and
   `OutstandingBySubject(ctx, since)`.
   → verify: compiles; no `interface{}` fields.
10. Integration test in `backend/database/store/pricing_integration_test.go`: seed one
   research job with two settled rows on different providers and one utility row, then
   assert the fold gives the right cost per kind, per method (the job's `method`), per
   provider/model and the right route-reason counts, and that a row with no job lands
   under an empty method.
    → verify: fails before the query exists, passes after.
11. Failing handler test in `backend/admin/`: `GET /v1/admin/pricing` returns a user
    labelled by email with `spend_usd`, the token split, `by_kind`, `by_method`,
    `by_provider`, `route_reasons` and `outstanding_usd`; a ledger subject the directory
    does not know is listed with an empty email; a non-admin token is 403 and the store
    is never called.
    → verify: fails because the route does not exist.
12. Implement `backend/admin/pricing.go` and register both routes in
    `backend/server/routes.go`, with the new interface added to `admin.Deps` and
    satisfied by a `PricingAdapter`.
    → verify: handler test passes; `go -C backend test ./api/ -run TestRoutesMatchSpec`
    fails because the spec has no such path yet.
13. Add both paths to `backend/openapi.yaml` and to the committed-spec run's admin deps
    in `backend/api/openapi_test.go`.
    → verify: `go -C backend test ./api/ -run TestRoutesMatchSpec` passes.
14. Failing handler test: `GET /v1/admin/users/{id}/pricing` returns that user's jobs
    for the month with `id`, `method`, `spend_usd`, the token split and `fallback_pinned`,
    and the body contains no `question` key.
    → verify: fails before the handler.
15. Implement the jobs handler over a `MonthJobsForSubject` store method (reuse
    `research_jobs`, filtered by `owner_subject` and `created_at >= since`).
    → verify: green, including the no-question-text assertion.
16. Frontend: add `loadPricing` and `loadUserPricing` to `frontend/src/lib/admin.ts`
    with their types, pass them through `AdminModal.vue`, and render the per-user table
    plus the selected user's job list in the Spend section of `AdminView.vue`.
    → verify: `yarn typecheck` and `make web-lint` green.
17. Frontend tests in `AdminView.test.ts`: empty month shows the empty sentence and no
    table; one user with a method split shows the email, the split and the route counts;
    selecting a user shows that user's jobs; a viewer without `admin:manage` never sees
    the Spend section.
    → verify: the four tests pass.
18. Add a step to `frontend/e2e/admin.spec.ts` that opens Spend, reads a user's method
    split, and asserts the panel text does not contain the stubbed question.
    → verify: `make test-e2e` green.
19. Docs: a row per route in `docs/src/content/docs/reference/configuration.md` and a
    paragraph in `docs/src/content/docs/concepts/web-app.md`.
    → verify: `make verify` green, and no page still says the Spend table lists subjects.
20. `make verify-all` → verify: green.

### Tests to add

- `backend/model/route_reason_test.go` — refusal, provider error, primary answered,
  pinned call, trigger-pinned job.
- `backend/usage/limiter_test.go` — the reason reaches the store request.
- `backend/database/store/pricing_integration_test.go` — the fold across kind, method,
  provider, route reason and a jobless row; `route_reason` round-trips through
  `UsageByJob`.
- `backend/admin/pricing_test.go` — per-user payload, unknown subject, non-admin
  refusal, job list with no question text.
- `frontend/src/views/AdminView.test.ts` — empty, one user with a method split,
  drill-down, non-admin.
- `frontend/e2e/admin.spec.ts` — Spend table and drill-down in a browser.

### Commit subjects

1. `V0B F14 T110 S1 Plan the per-user pricing view.`
2. `V0B F14 T110 S2 Record why a call moved off the primary hop.`
3. `V0B F14 T110 S3 Carry the route reason onto the ledger row.`
4. `V0B F14 T110 S4 Read the month's bill grouped by kind and method.`
5. `V0B F14 T110 S5 Serve the per-user pricing read.`
6. `V0B F14 T110 S6 Serve one user's jobs for the month.`
7. `V0B F14 T110 S7 Show the per-user bill in the Spend section.`
8. `V0B F14 T110 S8 Prove the pricing view in the browser.`
9. `V0B F14 T110 S9 Document the pricing routes.`
10. `V0B F14 T110 S10 Record close-out for the pricing view.`

### Verify commands

- `make verify`
- `make test-integration`
- `go -C backend test ./api/ -run TestRoutesMatchSpec`
- `make test-e2e`
- `make verify-all`

### Risks / pitfalls

- `hopsFor` is called by both `Generate` and `Stream`; a reason returned only from one
  path leaves streamed answers unlabelled. Both must set it, and `chainStream.Complete`
  must record it.
- The `method` join is text-to-text: `usage_events.job_id` is `text` and
  `research_jobs.id` is `uuid`, so the join needs `research_jobs.id::text`, and an index
  on `job_id` is worth checking before shipping. Utility rows have a null `job_id` and
  must fold into an empty method, not be dropped — a `LEFT JOIN` plus `COALESCE`.
- A nil `*float64` in the JSON means "absent", so the fold must not emit `0` for a
  user with no research method: a zero cost and an unknown method are different facts.
- `InsertUsageEvent` is called from three places; missing one leaves that path writing
  an empty reason, and only an integration test that drives the path shows it.
- The e2e stub must answer the two new paths, or the Spend section renders its error
  state and the spec passes for the wrong reason.

### Pause points

- none. No auth change, no destructive migration, no secret, no paid call. The route
  family is additive under the existing `admin:manage` guard.

### Out of scope

- The pricing-model recommendation (T111) and the F14 proof (T112).
- Changing `GET /v1/admin/spend`'s payload, `GET /v1/usage/me`, the cap or the limits.
- Any per-user charge, invoice or payment rail.

## Learnings

**The route reason had no writer.** T109 added `usage_events.route_reason` and a read
path, and the view in this task would have shown a permanent zero. The class is now in
`database.mdc`: a column can be declared, read and never written while every test
passes, because a test that seeds the column in SQL never touches the writer.

**A pin's reason has to survive the step that made it.** The hold lives for one step, so
a job pinned by a trigger hit or a refusal lost the reason the moment the step ended.
`research_jobs.fallback_reason` carries it, and `fallbackHoldFor` seeds the hold from it,
so a later call reports the reason the job was pinned rather than guessing.

**Folding a month's bill in Go keeps the response shape one row per user.** The query
groups by the full combination (kind, method, provider, model, route reason) and the
handler sums into maps. A `GROUPING SETS` query would return every rollup in one result
and need the same fold anyway, with a wider row type to scan.

## Files Modified

- `backend/model/fallback_hold.go`, `backend/model/chain.go`, `backend/model/usage.go` — the route reason.
- `backend/model/route_reason_test.go` — new.
- `backend/usage/limiter.go` — copies the reason onto the ledger request.
- `backend/research/engine.go`, `backend/research/service.go` — the pin's reason.
- `backend/database/migrations/00049_research_fallback_reason.sql` — new.
- `backend/database/queries/research.sql`, `backend/database/queries/pricing.sql` (new),
  `backend/database/sqlc/*`, `backend/database/store/research.go`, `backend/database/store/usage.go`,
  `backend/database/store/pricing.go` (new), `backend/database/store/pricing_integration_test.go` (new).
- `backend/admin/admin.go`, `backend/admin/pricing.go` (new), `backend/admin/pricing_test.go` (new).
- `backend/server/routes.go`, `backend/cmd/tributary/main.go`, `backend/openapi.yaml`,
  `backend/api/openapi_test.go`.
- `frontend/src/lib/admin.ts`, `frontend/src/components/AdminModal.vue`,
  `frontend/src/views/AdminView.vue`, `frontend/src/views/AdminView.test.ts`,
  `frontend/e2e/admin.spec.ts`.
- `docs/src/content/docs/concepts/web-app.md`, `docs/src/content/docs/reference/configuration.md`,
  `docs/src/content/docs/reference/schema.md`.
- `.cursor/rules/database.mdc` — the unwritten-column class.

## Manual test

1. Start the local stack and sign in as an admin, then open the Settings menu.
   Success: the modal shows the **Spend** section in the left nav.
2. Open **Spend** and scroll to **Who spent what**.
   Success: each user who spent this month appears once, by email, with their spend, the
   amount in flight, the token split, and the by-kind, by-method, by-provider and route
   breakdowns. A user with no spend does not appear.
3. Press **Jobs** on a row.
   Success: that user's research jobs for the month appear with method, spend, state and a
   `pinned` note where it applies. No question text appears anywhere in the panel.
4. Run a research job whose question hits `research.trigger_terms`, then reload **Spend**.
   Success: the user's route counts show `trigger 1` and the job's row shows
   `pinned (trigger)`.
5. `curl -s -H "Authorization: Bearer $ADMIN_TOKEN" localhost:8080/v1/admin/pricing | jq '.users[0]'`
   Success: a JSON object with `email`, `spend_usd`, `by_kind`, `by_method` and
   `route_reasons`, and no `question` field.
6. `curl -s -o /dev/null -w '%{http_code}' -H "Authorization: Bearer $READER_TOKEN" localhost:8080/v1/admin/pricing`
   Success: `403`.
