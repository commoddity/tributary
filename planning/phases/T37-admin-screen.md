# T37 — Admin screen

**Status**: Done
**Feature**: F05
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T36
**Next**: T38
**Layer**: L7
**Behavior change**: yes
**Irreversible**: yes — authorization change. Pause points: (1) granting management scopes to the machine-to-machine management client in the auth server and configuring its credentials (operator step, secrets via env); (2) enabling the admin endpoints that write to the auth server (create invitations/users, change roles, write `app_metadata.tributary`). The executing agent waits for an explicit human yes before each.

## Description

Path: admin invites and limits. Web views behind `admin:manage` let the operator invite users (public sign-up off), list users with role and today's usage, change roles, set per-user daily limits, view month-to-date spend and change the global cap. Backend calls the auth server's Management API through `identity.Provider` with a client-credentials management client. Last building block before the holistic proof: it needs sign-in (T36) for the admin's own session and metering (T35) for usage and spend figures.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-03 | planned | Pending | Planned | /task-1-plan (autonomous): six slices, pause before the write paths; narrow consumer interfaces, app_metadata overrides, grouped usage query | |
| 2026-12-03 | started | Planned | InProgress | /task-2-execute (autonomous) | |
| 2026-12-03 | completed | InProgress | Done | /task-3-complete: ten commits, verify green, all endpoints verified against the live auth server, dialectic encoded in `zeroauthy.mdc` | |

## Requirements

- [ ] `identity.Provider` Management API implementation (Auth0-compatible; works with zeroauthy and Auth0): list users, create invitation/user, assign/remove roles, read/write `app_metadata.tributary` `{"daily_quick", "daily_research"}` (F05 D1, D4, D5).
- [ ] Management client via client credentials; token cached until expiry; client id from config, secret from env only (F05 D4, D9, Quality bar).
- [ ] Admin HTTP endpoints, each declared `admin:manage` through the route helper: invite user, list users (role + today's usage from the ledger), change role, set per-user limits, get month-to-date spend, set global cap (F05 D10, accounts.mdc inv. 1).
- [ ] Input validation at the boundary: email format, role ∈ {`reader`, `researcher`, `admin`}, limits non-negative integers with an upper bound, cap non-negative currency (security.mdc inv. 1).
- [ ] Writing an override invalidates the 5-minute override cache for that user so the next request uses the new limit (F05 D5, Success: "admin raises the limit and the next request succeeds").
- [ ] Global cap change takes effect without restart (storage per T35 decision).
- [ ] Web views (`admin:manage` only; hidden and 403 for others): invite form, users table, role select, limits form, spend panel with cap form; empty/loading/error states; keyboard operable.
- [ ] Audit log line per admin action (actor subject, action, target subject, outcome) at info; no secrets or tokens.

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `internal/identity` (Management API client), `internal/admin` (handlers, validation), `internal/usage` (today's usage per user, month-to-date spend, cap setter), `internal/server` (routes), `web/src/` (admin views), `docs/` (management client setup).
- Spokes: `accounts.mdc`, `security.mdc`, `astro.mdc`, `go.mdc` logging, `zeroauthy.mdc` (dependency spoke — Management API endpoints and scopes; open its Docs URL before relying on endpoint shapes).
- Pitfall: Management API rate limits and pagination when listing users — page through; do not N+1 per-user usage (one grouped ledger query).
- Pitfall: an admin removing their own `admin` role locks the instance out — guard or confirm (decide in /task-1-plan).
- Pitfall: role names in the auth server must map to the permission sets in F05 D2; drift breaks authorization silently.
- Reference: `planning/intents/F05.md` (D1, D4, D5, D7, D9, D10, Success).

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-03
**Codebase snapshot:** `4afe3df` on branch `T37-admin-screen`, opened from `T36-web-sign-in` (T36 is `✅`).
**Feature:** F05
**Execute model:** medium (default)
**Behavior change:** yes
**Irreversible:** yes. Two pause points: (1) granting management scopes to the Management API client
and configuring its credentials (operator step; secrets via env); (2) enabling the admin endpoints that
write to the auth server (create user, change roles, write `app_metadata.tributary`).

### Size note

One capability: the admin screen. Eight behavior bullets, one vertical path. Autonomous mode: no
split; eight slices with the read-only half landing before the first pause so that most of the work
is verifiable before anything irreversible happens.

### Binding choices (later tasks copy only the lines they must obey)

1. **Management API client is `internal/identity/management.go`.** It implements the `identity.Provider`
   interface F05 D1 names. Auth0-compatible paths only: `GET/POST /api/v2/users`,
   `PATCH /api/v2/users/{id}`, `GET/POST /api/v2/users/{id}/roles`, `DELETE /api/v2/users/{id}/roles`,
   `GET /api/v2/roles`, `POST /api/v2/tickets/password-change`. Client credentials with audience
   `<issuer>/api/v2/` (the tenant's first domain, trailing `/api/v2/`), token cached in memory until
   `expires_in` minus a 60s margin. Client id from config, secret from env only.
2. **Provider interface is narrow and consumer-declared.** `internal/admin` declares the three
   interfaces it needs (`UserDirectory`, `UserWriter`, `RoleAssigner`) rather than importing a wide
   provider type (go.mdc: consumers declare small role-interfaces). `identity.Management` satisfies
   all three. This keeps F05 D1's target boundary while obeying "no speculation".
3. **Invites are a passwordless user plus a role plus a password-change ticket.** Public sign-up is off,
   so an invite is: `POST /api/v2/users` on the configured connection with `email`, `email_verified:
   false`, `app_metadata.tributary` defaults; `POST /api/v2/users/{id}/roles` with the chosen role; then
   `POST /api/v2/tickets/password-change` and return the ticket `ticket` URL to the admin, who sends it.
   No email is sent by Tributary itself. Rejected: relying on the auth server's own invitation emails,
   which need a mail provider Tributary does not configure.
4. **Role is the only role axis, and roles come from the auth server, read at request time.** The admin
   screen lists `GET /api/v2/roles` and maps `reader` / `researcher` / `admin` to F05 D2's permission
   sets. An unknown role name in a request is a 400. Tributary never stores roles.
5. **Quota overrides live in `app_metadata.tributary` and are read through a cached provider.**
   `{"daily_quick": n, "daily_research": n}`; absent keys mean "use the instance default". The cache is
   5 minutes per subject (F05 D5), invalidated on write by the same process. T35's `usage.Overrides`
   gets its second implementation here: `identity.Overrides` wrapping the Management read, falling back
   to config on error (which T35's limiter already handles).
6. **Today's usage per user is one grouped query, never N+1.** A new store method
   `DailyCountsBySubject(ctx, since) map[string]int` returns every subject's count for today from
   `usage_events` in one statement; the handler joins it to the user list in memory. F07's pitfall about
   N+1 is respected from the start.
7. **The global cap is written to `usage_settings` (T35's table), not to config.** `PUT
   /v1/admin/settings` updates the row and the limiter's 10-second cache picks it up (F05 D5, T35
   binding choice 7). No restart.
8. **An admin cannot remove their own admin role.** The handler compares the target subject to the
   caller's and refuses with 403 `cannot_change_own_role`. Prevents the instance lockout the stub names.
9. **Every admin mutation writes one audit line at info.** Fields: `component=admin`, `action`,
   `actor`, `target`, `outcome`. No email addresses at info (they are personal data); the target is the
   `user_id`. Read endpoints log at debug only.
10. **Web views are gated on the `admin:manage` permission carried by the access token**, decoded
    client-side for rendering only; the API is the authority and every admin route declares the
    permission through the route helper (accounts.mdc inv. 1). A non-admin gets a 403 page, not a hidden
    control that fails later.

### Stub fixes (intent and decisions win)

- Requirement 1's "read/write `app_metadata.tributary`" is binding choice 5.
- Requirement 2's "token cached until expiry" is binding choice 1.
- The stub does not name how an invite reaches the user; binding choice 3 answers it (ticket URL,
  operator sends it).

### Context for executor

**Goal.** An operator holding `admin:manage` can list users with their role and today's usage, invite a
user, change a role, set a user's daily limits, see month-to-date spend, and change the instance cap —
all against the real auth server's Management API, with per-user overrides read by the limiter.

**Key files today**
- `internal/identity/keys.go`, `client.go`, `validator.go`: the OIDC side. `client.go`'s
  `NewHTTPClient(caFile)` is reused for the Management client so the local dev CA works.
- `internal/usage/overrides.go` (in `estimate.go`): `Overrides` interface and `ConfigOverrides`. T37
  adds the second implementation.
- `internal/usage/limiter.go`: already falls back to configured limits when `Overrides.For` errors.
- `internal/store/usage.go:82-230`: `Settings`, `DailyQuickRequests`, `MonthlySpend`,
  `OutstandingReservations`. `db.UpdateUsageSettingsParams` exists from T35.
- `internal/server/server.go`: `Handle(pattern, perm, h)` and `HandlePublic`. `Routes()` feeds the
  golden map in `cmd/tributary/routes_test.go`.
- `internal/api/authconfig.go`: the pattern for a small handler file with its own router interface.
- `web/src/lib/session.ts`, `web/src/lib/api.ts`: `authHeaders()` and the `setAuthStatusHandler` seam.
- `deploy/auth/seed.yaml`: the `tributary-admin` client already carries the management scopes for
  local development; `scripts/auth-bootstrap.sh` assigns roles.

**Invariants**
- accounts.mdc: every route declares one permission; `admin:manage` for all of these; 401 vs 403
  distinct; never 500 for a limit refusal.
- security.mdc: validate at the boundary (email format, role in the closed set, limits non-negative
  with an upper bound, cap non-negative currency); one error shape per surface; credentials never in
  logs.
- go.mdc: `ctx` first, table-driven tests, no network beyond `httptest` in unit tests, slog JSON with
  `component`.
- zeroauthy.mdc: the Management API identifier is the tenant's first domain + `/api/v2/`; `PATCH`
  merges `app_metadata` at the top level, so a write must GET-modify-PATCH the full object.

### Steps

**S1: the Management API client (read-only half).**

1. `go get` nothing new: use `net/http` and `encoding/json` (already present). Write
   `internal/identity/management_test.go` against an `httptest.NewTLSServer` that serves
   `/oauth/token` and `/api/v2/users`, `/api/v2/roles`. Cases: client-credentials token is requested
   once and cached for a second call; a token older than `expires_in - 60s` is re-requested; a 401 from
   the API triggers exactly one token refresh and one retry, then a typed error; `ListUsers` returns
   users with `app_metadata`; `ListUsers` follows `include_totals` paging to the end; a 429 returns a
   typed `ErrRateLimited` rather than a raw error; a non-JSON body returns a typed error naming the
   status.
   → verify: `go test ./internal/identity/ -run TestManagement` fails to compile.
2. Implement `internal/identity/management.go`: `Management` struct with `Settings`, `ListUsers`,
   `CreateUser`, `SetRoles`, `ListRoles`, `UpdateAppMetadata`, `PasswordChangeTicket`. Token cache
   guarded by a mutex; `NewManagement(...)` takes issuer, client id, secret, `*http.Client`, logger.
   → verify: the S1 tests pass; `make verify` green.

**S2: usage reads for the admin list, and the overrides implementation.**

3. Failing tests first. `internal/store/usage_integration_test.go`: `DailyCountsBySubject` returns one
   entry per subject with today's distinct `quick` request count, and excludes yesterday's rows
   (`//go:build integration`). `internal/identity/overrides_test.go`: `Overrides.For` reads
   `app_metadata.tributary.daily_quick`/`daily_research`; a missing key yields the configured default;
   a cached value is served without a second provider call within the TTL; a provider error returns
   the config default (so the limiter never breaks chat).
   → verify: both fail for the right reason.
4. Implement `Store.DailyCountsBySubject` (one grouped query over `usage_events`) and
   `identity.Overrides` with a 5-minute per-subject cache and an explicit `Invalidate(subject)`.
   → verify: tests pass; `make verify` green.

**S3: admin HTTP endpoints (read-only).**

5. Failing handler tests with a fake `UserDirectory`: `GET /v1/admin/users` returns users with `role`,
   `daily_quick_used`, `daily_quick_limit`, and no email at info level in logs; 401 without a token;
   403 without `admin:manage`; `GET /v1/admin/settings` returns the cap and daily defaults;
   `GET /v1/admin/spend` returns month-to-date spend and outstanding reservations. Add the routes to
   `cmd/tributary/routes_test.go`'s golden map with `admin:manage`.
   → verify: tests fail; routes are reported missing by the golden map.
6. Implement `internal/admin/` with the three consumer interfaces, the handlers, and
   `Register(srv, Deps)`. Wire in `cmd/tributary/serve.go`.
   → verify: tests pass; `make verify` green.

**S4: admin HTTP endpoints (mutating) — first pause.**

7. **Pause 1.** Before any write path, confirm with the human: the `tributary-admin` client needs
   `create:users`, `update:users`, `read:users`, `read:roles`, `create:user_tickets`, `update:users_app_metadata`
   on the Management API, and `TRIBUTARY_IDENTITY__MANAGEMENT_CLIENT_SECRET` must be set. For the local
   stack, `deploy/auth/seed.yaml` already grants these to `tributary-admin` with a published dev secret.
   Ask before enabling writes. Do not continue without a yes.
8. Failing tests first, with a fake `UserWriter`/`RoleAssigner`: `POST /v1/admin/users` validates the
   email and role before any call, returns the ticket URL, and writes one audit line; a duplicate email
   (409 from the provider) maps to 409 `user_exists`; `PUT /v1/admin/users/{id}/roles` refuses to change
   the caller's own role; `PUT /v1/admin/users/{id}/limits` validates bounds and invalidates the override
   cache; `PUT /v1/admin/settings` updates the cap and the limiter sees it without a restart.
   → verify: tests fail.
9. Implement the mutating handlers, then wire `identity.Overrides` into the limiter in `serve.go`.
   → verify: tests pass; `make verify` green.

**S5: admin web views.**

10. Failing component tests: the users table renders role, today's usage and a limit form per row; the
    invite form validates an email client-side and shows the ticket URL on success; the spend panel
    shows month-to-date and a cap form; every control is keyboard operable; a non-admin session renders
    the 403 state, not the controls.
    → verify: tests fail.
11. Implement `web/src/views/AdminView.vue` plus its components and a route gated on `admin:manage`
    (decoded from the access token for rendering only).
    → verify: web tests pass; `make verify` green.

**S6: docs.**

12. Update `docs/src/content/docs/self-hosting/auth.md` with the Management API client, its scopes and
    env var; add an admin section to `reference/configuration.md` (the admin routes and their
    permission); note in `reference/*.md` that per-user limits come from `app_metadata.tributary` with a
    5-minute cache. → verify: `make docs` builds.

### Tests to add
- `internal/identity/management_test.go`: token cache/refresh, one retry on 401, paging, typed errors,
  429.
- `internal/identity/overrides_test.go`: app_metadata read, missing key → default, cache TTL,
  provider error → default.
- `internal/store/usage_integration_test.go`: `DailyCountsBySubject` (`//go:build integration`).
- `internal/admin/*_test.go`: every handler's 401/403/400/409/200 paths, the self-role guard, the
  audit line, the cap update reaching the limiter.
- `cmd/tributary/routes_test.go`: the new admin routes in the golden map.
- `web/src/views/AdminView.test.ts` and components: rendering, validation, 403 state, keyboard.

### Commit subjects
1. `F05 T37 S1 Add the Management API client with a cached token.`
2. `F05 T37 S2 Read per-user usage and quota overrides.`
3. `F05 T37 S3 Serve the admin read endpoints.`
4. `F05 T37 S4 Invite users and change roles, limits and the cap.`
5. `F05 T37 S5 Add the admin screen to the web app.`
6. `F05 T37 S6 Document the admin screen and the management client.`

### Verify commands
- `make verify`
- `make test-integration` (the new store query)
- `go vet -tags integration ./cmd/... ./internal/...`
- `make docs`

### Risks / pitfalls
- **PATCH replaces `app_metadata` wholesale at the top level.** Always GET the user, merge
  `tributary`, then PATCH the complete object (zeroauthy.mdc).
- **N+1 on the user list.** One grouped ledger query, joined in memory.
- **An admin removing their own role locks the instance out.** Guarded and tested.
- **A Management API outage must not break chat.** The override read falls back to config; T35's
  limiter already degrades on error.
- **The ticket URL is a credential.** Return it once, never log it.
- **Token audience is the tenant's first domain + `/api/v2/`**, which for the local stack is
  `https://localhost:8443/api/v2/`. The seed pins this.

### Pause points
- **S4 step 7:** enabling writes to the auth server and configuring management credentials. Risk:
  Tributary can create and modify users in the auth server; `git revert` restores the code but not the
  users created or roles changed. Wait for an explicit human yes.
- Creating or changing auth-server applications and scopes is an operator step.

### Out of scope
- Deleting users (destructive; F05 D10 lists invite, list, role, limits, spend, cap only).
- The accounts proof (T38).
- MCP OAuth, public hosting.

### Execute model recommendation
- medium. One new client against a documented API, one store query, one handler package, one view.

## Test Plan

- Unit: Management API client against an `httptest` fake (client-credentials token fetch + cache, list users with pagination, create invitation, assign role, patch `app_metadata`, error mapping, rate-limit response) — no live auth server.
- Handler tests (table-driven): non-admin → 403; invalid inputs rejected; set limit → cache invalidated → next limit check uses new value; set cap → limiter uses new cap.
- Integration (`//go:build integration`): today's usage per user and month-to-date spend queries against the local Compose DB.
- Web unit tests for admin view states (empty, loading, error, forbidden).
- Manual (human-run, operator's local auth server): invite a user, change role, raise limit after the 21st quick answer is refused → next request succeeds; change global cap.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it); `make test-integration`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] Admin invites a user through the screen; public sign-up stays off.
- [ ] Admin changes a user's role; permissions follow on the user's next token.
- [ ] Admin raises a user's daily limit and the user's next request succeeds without waiting for cache expiry.
- [ ] Admin sees month-to-date spend and changes the global cap; non-admins get 403 on every admin endpoint.
- [ ] Docs updated: auth/local setup page (management M2M client, required scopes, role definitions), configuration reference (management client id, secret env var), admin screen guide.
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F05 T37 Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

*(Filled by `/task-2-execute`; re-confirmed by `/task-3-complete`)*

- `make verify` green at `acf6556`: golangci-lint 0 issues, every package passes, web 221
  tests in 38 files, web build ok, `go build ./cmd/... ./internal/...` ok. `make docs` builds
  53 pages. `go test -tags integration ./internal/store/` green.
- **Every endpoint verified against the live local auth server**, not only fakes:
  - `GET /v1/admin/users` returned real users with real roles (`admin`, `reader`) and today's
    usage.
  - `POST /v1/admin/users` created `invited@example.test` with role `reader` and returned a
    ticket URL; a repeat correctly answered 409 `user_exists`.
  - `PUT /v1/admin/users/{id}/limits` with `{"daily_quick":3}` read back as
    `limit=3, limit_is_override=true`.
  - `PUT /v1/admin/users/{id}/roles` against the caller's own subject answered 403
    `cannot_change_own_role`.
  - `PUT /v1/admin/settings` with `{"monthly_cap_usd":12.5}` read back through both
    `/v1/admin/settings` and `/v1/admin/spend`, then restored to 20.
- **The admin view renders in a real browser** (snap Chromium, signed in as `admin@example.test`,
  client-side navigation to `/admin`): the invite form with its role select, and a users table
  showing `admin@example.test | admin | 0 | 20` and `reader@example.test | reader | 0 | 20` from
  the live Management API. A full page load of `/admin` correctly shows the sign-in view instead,
  because the access token is in memory only (T36) — that is the intended behaviour, not a fault.
- Regression proofs, each reverted after it failed: removing the self-role guard makes
  `TestSetRolesRefusesSelf` return 400 instead of 403.
- Two real defects found only by running against the live server rather than documentation:
  a database connection's Management API refuses a user with no password
  (`400 invalid_body: Missing required property: password`), which forced the throwaway-password
  invite; and the seed silently ignores a `strategy: email` connection. Both recorded in
  `zeroauthy.mdc`.
- Security checklist: the Management client secret is env-only; the ticket URL is returned once
  and never logged; audit lines carry actor, action and user id but no email or token; every
  route declares `admin:manage` and the golden map pins them; no secrets committed (the local
  compose overlay interpolates a published dev value with an env override).
- Observability: one audit line per admin mutation (`component=admin`, `action`, `actor`,
  `target`, `outcome`); reads log at debug.

## Files Modified

- `internal/identity/management.go`, `management_test.go`, `overrides.go`, `overrides_test.go`
- `internal/admin/admin.go`, `writes.go`, `admin_test.go`, `writes_test.go`
- `internal/store/usage.go`, `usage_integration_test.go` (`DailyCountsBySubject`, `SaveSettings`)
- `internal/usage/limiter.go` (`Config.Overrides`)
- `internal/config/config.go` (management client id/secret, connection)
- `cmd/tributary/serve.go`, `routes_test.go`
- `web/src/lib/admin.ts`, `web/src/lib/auth.ts` (`hasPermission`), `web/src/router.ts`
- `web/src/views/AdminView.vue`, `AdminPage.vue`, `AdminView.test.ts`
- `docs/src/content/docs/self-hosting/auth.md`, `reference/configuration.md`
- `deploy/auth/seed.yaml`, `deploy/compose/compose.auth.yaml`
- `planning/intents/F05.md`, `F07.md`, `F08.md`, `F06.md`, `FUTURE.md`,
  `planning/learnings/dialectical-research-methodology.md`,
  `planning/phases/{T38,T40,T44,T46,T48,T49}*.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F05 T37 S1 Record the admin screen plan. | fd7b921 |
| S2 | F05 T37 S2 Add the Management API client with a cached token. | 59c9947 |
| S3 | F05 T37 S3 Read per-user usage and quota overrides. | 5834069 |
| S4 | F05 T37 S4 Record the dialectical-research methodology assessment. | 3f57856 |
| S5 | F05 T37 S5 Require dialectical reading structure in research mode. | 44c7c7b |
| S6 | F05 T37 S6 Serve the admin read endpoints. | 04a27d9 |
| S7 | F05 T37 S7 Invite users and change roles, limits and the cap. | f02cabf |
| S8 | F05 T37 S8 Generate a throwaway password when inviting a user. | 193648b |
| S9 | F05 T37 S9 Add the admin screen to the web app. | 01e2676 |
| S10 | F05 T37 S10 Document the admin screen and the management client. | acf6556 |
| S11 | F05 T37 S11 Record close-out for the admin screen. | — |

S4 and S5 are the dialectical-research methodology work (intents, task stubs, FUTURE.md),
carried on this branch at the human's request rather than as admin-screen code.
| S1 | F05 T37 S1 Record the admin screen plan. | — |
| S2 | F05 T37 S2 Add the Management API client with a cached token. | — |
| S3 | F05 T37 S3 Read per-user usage and quota overrides. | — |
| S4 | F05 T37 S4 Record the dialectical-research methodology assessment. | — |
| S5 | F05 T37 S5 Require dialectical reading structure in research mode. | — |
| S6 | F05 T37 S6 Serve the admin read endpoints. | — |
| S7 | F05 T37 S7 Invite users and change roles, limits and the cap. | — |
| S8 | F05 T37 S8 Generate a throwaway password when inviting a user. | — |
| S9 | F05 T37 S9 Add the admin screen to the web app. | — |
| | | |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

Needs the local stack with auth (`make auth-up`, `make dev-up-auth`) and an admin user.

1. Get an admin token and open the screen:

   ```bash
   curl -s --cacert deploy/auth/certs/ca.pem https://localhost:8443/oauth/token \
     -d grant_type=password -d username=admin@example.test \
     -d password=Local-Admin-Password-1 -d client_id=tributary-local-user \
     -d client_secret=local-user-secret-not-for-production \
     -d audience=https://api.example.test -d 'scope=openid profile'
   ```

   In the browser, sign in as `admin@example.test` and open `http://127.0.0.1:5173/admin`.

   Success: the users table lists both seeded users with their roles, today's count and daily
   limit; the spend panel shows `$0.00 of $20.00`. Signed in as `reader@example.test` the page
   says you do not have permission.

2. Invite a user:

   ```bash
   curl -s -X POST -H "Authorization: Bearer $ADMIN_TOKEN" -H 'content-type: application/json' \
     -d '{"email":"someone@example.test","role":"reader"}' http://127.0.0.1:8080/v1/admin/users
   ```

   Success: `201` with `{"id":"auth0|…","ticket":"https://localhost:8443/lo/reset?…"}`. The
   ticket is a one-time password-change link. Repeating the same call answers
   `409 {"error":"user_exists"}`.

3. Raise a user's limit and confirm the next answer uses it:

   ```bash
   curl -s -o /dev/null -w '%{http_code}\n' -X PUT -H "Authorization: Bearer $ADMIN_TOKEN" \
     -H 'content-type: application/json' -d '{"daily_quick":3}' \
     "http://127.0.0.1:8080/v1/admin/users/<user id>/limits"
   ```

   Success: `204`, and `GET /v1/admin/users` shows that user with `"limit_is_override": true`
   and `"daily_quick_limit": 3`.

4. Try to change your own role:

   ```bash
   curl -s -X PUT -H "Authorization: Bearer $ADMIN_TOKEN" -H 'content-type: application/json' \
     -d '{"role":"reader"}' "http://127.0.0.1:8080/v1/admin/users/<your subject>/roles"
   ```

   Success: `403 {"error":"cannot_change_own_role"}`. This is what stops the instance locking
   itself out.

5. Change the cap and confirm it applies without a restart:

   ```bash
   curl -s -o /dev/null -w '%{http_code}\n' -X PUT -H "Authorization: Bearer $ADMIN_TOKEN" \
     -H 'content-type: application/json' -d '{"monthly_cap_usd":5}' \
     http://127.0.0.1:8080/v1/admin/settings
   curl -s -H "Authorization: Bearer $ADMIN_TOKEN" http://127.0.0.1:8080/v1/admin/spend
   ```

   Success: `204`, then `"cap_usd": 5`. Set it back to `20` when done.

## Learnings

Dialectic: Mode A triggered twice, both times because the live server disagreed with the
documentation.

- Encoded `.cursor/rules/zeroauthy.mdc`: **creating a user on a database connection requires a
  password.** `400 invalid_body: Missing required property: password`. An invite therefore
  generates a throwaway high-entropy password and immediately issues a password-change ticket;
  the value is never shown or stored.
- Encoded `.cursor/rules/zeroauthy.mdc`: **MFA seeds; a passwordless connection does not.** A
  `guardian:` block applies and enforces (`403 mfa_required`), while a `connections:` entry
  with `strategy: email` is accepted without error and never appears. Creating a connection
  needs `create:connections`, which the local management client lacks.
- Encoded `.cursor/rules/zeroauthy.mdc`: role membership is one call per role
  (`GET /api/v2/roles/{id}/users`), not one per user, so the admin table never becomes N+1.
- Design note worth keeping: the admin handlers declare three narrow consumer interfaces
  (`UserDirectory`, `UserWriter`, `SettingsWriter`) instead of importing a wide provider type.
  That kept the fakes tiny and the tests fast, and it is what made the live verification a
  matter of swapping one implementation.

## Reality notes

Checked on 2026-12-03 while planning T37, at `4afe3df` on `T37-admin-screen` (opened from
`T36-web-sign-in`). T36 left no reality notes for this task.

- `internal/identity` has the OIDC side only (`keys.go`, `client.go`, `validator.go`). There is no
  Management API client and no `identity.Provider`.
- `internal/usage` already exposes `Overrides`, `ConfigOverrides` and `Limits`; the limiter falls back
  to configured limits when `Overrides.For` errors, so a Management outage cannot break chat.
- `internal/store/usage.go` has `Settings`, `DailyQuickRequests`, `MonthlySpend` and
  `OutstandingReservations`; `db.UpdateUsageSettingsParams` exists. There is no per-subject grouped
  daily count, which the admin user list needs.
- `internal/admin` does not exist. `internal/api/authconfig.go` is the closest pattern for a small
  handler package with its own router interface.
- `deploy/auth/seed.yaml` already grants the `tributary-admin` client the management scopes for local
  development, and `scripts/auth-bootstrap.sh` assigns user roles, so the local stack needs no console
  work to exercise this task.
- The running local stack was verified end to end during T36: discovery, JWKS, a signed-in user token
  and `/v1/whoami` all work, so the Management client can be exercised against a real issuer.
- `web/src/lib/session.ts` holds the session; the access token is not exposed to the admin view yet, so
  S5 needs a small accessor for the decoded claims (rendering only).
