# T06 — Enforce the monthly cap per subject

**Status**: Done
**Feature**: F01
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T05
**Next**: T07
**Layer**: L4
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a subject hits their own monthly cap without affecting another subject. The
monthly cap is evaluated per subject per month instead of the instance-wide sum.
`ReserveUsage` filters settled spend and outstanding reservations by the request's
subject, research job creation checks the owner's own spend and outstanding
reservations, and the admin spend view reports per-subject spend. The limits UI is
reviewed with no new pages.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F01 intent | |
| 2026-12-16 | planned | Pending | Planned | execution plan filled on v0b-F01-T06-per-subject-monthly-cap | |
| 2026-12-16 | started | Planned | InProgress | execution started | |
| 2026-12-16 | closed | InProgress | Done | S1-S5 committed; make verify green; make test-integration green | |

## Requirements

- [x] `SumMonthlySpend`, `SumOutstandingReservations` and the `ReserveUsage` guard filter
      on the request's subject; two subjects each get their own monthly cap and one
      subject's spend never counts against another's.
- [x] Research job creation checks the owner subject's own monthly spend and outstanding
      reservations rather than the instance-wide sum.
- [x] Admin spend read returns per-subject spend (and instance totals where the screen
      already shows them), and the limits UI is reviewed without adding pages.
- [x] A concurrency test proves two concurrent over-cap requests for the same subject
      cannot both pass a cap that admits one; `make sqlc` regenerates any changed query.
- [x] Existing ledger behavior tests updated for per-subject semantics; `make verify` and
      `make test-integration` green.

## Verification

- `make verify` green (golangci-lint, comment/boundary/subject/e2e checks, go test ./..., web lint/build, build).
- `make test-integration` green against the local Compose DB, including `TestMonthlySpendAndReservationsArePerSubject`, `TestReserveGuardIsPerSubjectAndConcurrent`, `TestCreateResearchJobChecksOwnerSpend` and `TestFinishedJobReleasesItsReservation` in `backend/database/store/usage_integration_test.go`.
- `make sqlc` regenerated `backend/database/sqlc/usage.sql.go` and `querier.go` from `usage.sql`; ERD matches.
- Definition of done: `planning/checklists/definition-of-done.md` — accepted. Security: not applicable (no untrusted input, auth or secret change; parameterized queries only). Observability: Nothing to observe — existing limit counter/logging paths unchanged; refusal reads are logged by the limiter as before.

## Manual test

Nothing to test — covered by unit tests (`TestLimiterReserveFiltersBySubject`, `backend/admin` spend/users tests, `AdminView.test.ts`) and DB integration tests (`backend/database/store/usage_integration_test.go`); no paid API is called.

## Learnings

Nothing to capture — session was routine.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F01 T06 S1 Record the per-subject monthly cap plan. | `bcb332c` |
| S2 | V0B F01 T06 S2 Enforce the monthly cap per subject in the ledger. | `a390c12` |
| S3 | V0B F01 T06 S3 Show each user's monthly spend in the admin view. | `28bc99f` |
| S4 | V0B F01 T06 S4 Document the per-subject monthly cap. | `fe9ef1a` |
| S5 | V0B F01 T06 S5 Document the per-subject admin spend fields. | `eb3cf39` |
| S6 | V0B F01 T06 S6 Record close-out for the per-subject monthly cap. | — |

## Notes

- `backend/database/queries/usage.sql` has the three subject-unscoped sums; changing
  their signatures ripples through `sqlc`, `store/usage.go`, `store/research.go` and the
  admin `UsageReader` adapter.
- Keep the row-level guard atomic in `ReserveUsage` — the check and insert stay in one
  statement so the concurrency guarantee holds after the subject filter is added.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-16
**Codebase snapshot:** after T05 (`2b60c92`), branch `v0b-F01-T06-per-subject-monthly-cap`. `usage.sql` has `SumMonthlySpend`, `SumOutstandingReservations` and the `ReserveUsage` guard CTE without subject filters on the spend and outstanding sums. `store/usage.go` `MonthlySpend(ctx, monthStart, subject)` takes a subject but only filters in a raw fallback when non-empty; `OutstandingReservations(ctx, monthStart)` takes no subject; limiter calls `MonthlySpend(ctx, monthStart, "")`. `store/research.go` `CreateResearchJob` calls both generated sums without a subject. `admin.SettingsAdapter.MonthlySpend(ctx, since)` passes `""`; `GET /v1/admin/spend` returns instance `spend_usd`, `outstanding_usd`, `cap_usd`; admin users table has no spend column. `admin.UsageReader` is implemented by `SettingsAdapter`, `admin_test.go` `fakeUsage` and `api/openapi_test.go` `adminFakeUsage`. `usage.Store` is faked in `usage/limiter_test.go` and `stack/suggestion_meter_test.go`. Docs state the cap is an instance monthly cap (`docs/reference/configuration.md` lines 197/203, `docs/decisions/0020-usage-limits.md` line 14, `docs/concepts/research.md` lines 49/67, `docs/self-hosting/auth.md` line 227). No migration is needed; `usage_events.subject` and `usage_reservations.subject` exist and are indexed (`usage_events_subject_created_idx`).
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F01 (stage-local id)
**Task:** T06
**Behavior change:** yes
**Irreversible:** no

### Context for executor

A subject's monthly cap is per subject per month. Another subject's settled spend and in-flight reservations must never count against it; `system:suggestions` utility work is its own subject, so it no longer blocks users once the filter is added (record this consequence in docs). Keep the `ReserveUsage` guard atomic in one SQL statement so two concurrent requests for one subject cannot both pass a cap that admits one. The admin spend view reports per-subject spend inline on the existing users rows plus a `subjects` map on `/v1/admin/spend`; no new pages.

**Binding design choices:**

1. **SQL queries (`backend/database/queries/usage.sql`)** — add `subject = sqlc.arg(subject)` to:
   - `SumMonthlySpend`: `WHERE subject = sqlc.arg(subject) AND created_at >= sqlc.arg(since)::timestamptz` → params `{Subject string, Since pgtype.Timestamptz}`.
   - `SumOutstandingReservations`: `WHERE subject = sqlc.arg(subject) AND created_at >= sqlc.arg(since)::timestamptz AND created_at >= now() - make_interval(secs => sqlc.arg(max_age_seconds)::int)` → params `{Subject string, Since pgtype.Timestamptz, MaxAgeSeconds int32}`.
   - `ReserveUsage` guard CTE: add `AND subject = sqlc.arg(subject)` to both spend and outstanding subqueries (daily already filters). Run `make sqlc` to regenerate `backend/database/sqlc/usage.sql.go` and the ERD. No migration.
2. **Store (`backend/database/store/usage.go`, `research.go`)**:
   - `MonthlySpend(ctx, monthStart, subject)` keeps its signature and always filters by subject (remove the raw-query fallback; empty subject returns 0). Update its doc comment.
   - `OutstandingReservations` gains a subject: `OutstandingReservations(ctx context.Context, monthStart time.Time, subject string) (float64, error)`.
   - Add `MonthlySpendBySubject(ctx, monthStart) (map[string]float64, error)` and `OutstandingReservationsBySubject(ctx, monthStart) (map[string]float64, error)` raw grouped queries using `reservationMaxAgeSeconds` for the window (like `DailyCountsBySubject`).
   - `CreateResearchJob` calls `q.SumMonthlySpend` and `q.SumOutstandingReservations` with `Subject: owner`.
3. **Limiter (`backend/usage/limiter.go`)** — `usage.Store` interface: `OutstandingReservations(ctx, monthStart, subject)`; `Reserve` calls `MonthlySpend(ctx, monthStart, in.Subject)` and `OutstandingReservations(ctx, monthStart, in.Subject)`.
4. **Admin per-subject spend** — `admin.UsageReader` gains `MonthlySpendBySubject(ctx, since) (map[string]float64, error)` and `OutstandingReservationsBySubject(ctx, since) (map[string]float64, error)`; `SettingsAdapter` implements them. `admin.userRow` gains `SpendUSD float64 json:"spend_usd"`; `listUsers` fills it from `MonthlySpendBySubject` (default 0). `getSpend` builds `subjects: map[string]spendJSON{spend_usd, outstanding_usd}` from both maps, sums them for the instance `spend_usd`/`outstanding_usd`, keeps `cap_usd`.
   - `backend/openapi.yaml`: `AdminUser` adds `spend_usd`; `/v1/admin/spend` response adds `subjects` (object of `{spend_usd, outstanding_usd}`) and description says per-subject.
5. **Frontend** — `frontend/src/lib/admin.ts`: `AdminUser.spend_usd: number`, `AdminSpend.subjects?: Record<string, {spend_usd: number; outstanding_usd: number}>`. `AdminView.vue`: add a **Spend** column to the users table showing `${{ u.spend_usd.toFixed(2) }}` and keep the instance spend line. Update `AdminView.test.ts` fixtures (`AdminUser.spend_usd`, `AdminSpend.subjects`) and add a test for the per-user spend cell. No new pages; `AdminPage.vue` props unchanged.
6. **Docs** — `docs/reference/configuration.md`: cap is per subject per UTC month, utility work has its own `system:suggestions` subject, `/v1/admin/spend` returns `subjects`; `docs/concepts/research.md`: "instance monthly cap" → "that subject's monthly cap"; `docs/self-hosting/auth.md`: users table shows per-user month-to-date spend; new ADR `docs/src/content/docs/decisions/0034-per-subject-monthly-cap.md` superseding the cap sentence of `0020-usage-limits.md`, with `0020` linking to it.

### Steps

1. Write `TestLimiterReserveFiltersBySubject` in `backend/usage/limiter_test.go` (fake records subjects) and see it fail; then update `usage.sql`, run `make sqlc`, update `store/usage.go`/`store/research.go`/`usage/limiter.go`, add the two grouped store queries, and update all fakes (`usage/limiter_test.go`, `stack/suggestion_meter_test.go`, `admin/admin_test.go`, `api/openapi_test.go`). → verify: `go -C backend test ./usage/... ./stack/... ./api/... ./admin/...` passes and `go -C backend build ./...` compiles.
2. Add failing integration tests in `backend/database/store/usage_integration_test.go` (`TestMonthlySpendAndReservationsArePerSubject`, `TestReserveGuardIsPerSubjectAndConcurrent`, `TestCreateResearchJobChecksOwnerSpend`) and make them pass; run `make test-integration` against the local Compose DB. → verify: `make test-integration` green (if Docker unavailable, return `NEEDS_HUMAN: integration not run`).
3. Admin per-subject spend: add failing assertions in `backend/admin/admin_test.go` (`spend_usd` per user, `subjects` map on `/v1/admin/spend`), implement `UsageReader` additions/adapter/handlers, update `backend/openapi.yaml`, `frontend/src/lib/admin.ts`, `AdminView.vue`, `AdminView.test.ts`. → verify: `make verify` green.
4. Docs updates and ADR 0034. → verify: grep shows no stale "instance" monthly-cap wording; `make verify` green.

### Tests to add

- `backend/usage/limiter_test.go`: `TestLimiterReserveFiltersBySubject` — both spend and outstanding lookups receive the input subject.
- `backend/database/store/usage_integration_test.go`: per-subject spend/outstanding isolation; concurrent same-subject cap guard admits exactly one and another subject is unaffected; research creation checks owner's own spend/outstanding.
- `backend/admin/admin_test.go`: users list includes `spend_usd`; `/v1/admin/spend` includes instance totals and `subjects`.
- `frontend/src/views/AdminView.test.ts`: per-user spend cell renders.

### Commit subjects

1. `V0B F01 T06 S1 Filter the usage ledger sums by subject.`
2. `V0B F01 T06 S2 Enforce the monthly cap per subject in reservations.`
3. `V0B F01 T06 S3 Report per-subject spend in the admin view.`
4. `V0B F01 T06 S4 Document the per-subject monthly cap.`

### Verify commands

- `make verify`
- `make test-integration`

### Risks / pitfalls

- `ReserveUsage` must keep the guard CTE and insert in one statement; only add the subject predicates.
- `usage.Limiter.Reserve` does a pre-check (`Decide`) and the store re-checks atomically; both must use the subject.
- Every fake of `usage.Store` and `admin.UsageReader` must be updated or builds break; grep `OutstandingReservations` and `MonthlySpend` after edits.
- `admin.UsageReader` fake `api/openapi_test.go` `adminFakeUsage` needs the two new map methods.
- `system:suggestions` spend becomes its own subject row; note it in docs so operators know the cap is per subject.
- `store.MonthlySpend` with empty subject was the instance total; `getSpend` must now sum the per-subject maps instead.
- Integration tests share the DB: use unique owner names (`uuid.NewString()`) and clean their `usage_events`/`usage_reservations` rows in `t.Cleanup`.

### Pause points

- none (no auth-server change, no migration, no secret change)

### Out of scope

- Per-user adjustable monthly caps, billing, new admin pages, changing `daily_*` limits, migration changes.
