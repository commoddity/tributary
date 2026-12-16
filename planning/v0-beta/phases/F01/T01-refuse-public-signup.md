# T01 — Refuse public sign-up at startup

**Status**: Done
**Feature**: F01
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: —
**Next**: T02
**Layer**: L3
**Behavior change**: yes
**Irreversible**: yes

Reality notes (2026-12-16): zeroauthy implements `GET /api/v2/connections` returning a list of connections with `name` and `options.disable_signup`; the single-connection `GET /api/v2/connections/{id}` answers 400 on this server (`id` is a `con_...` value, not the name). The seed's `connections:` block currently has only `name` and `enabled_clients`, so the local tenant starts with `disable_signup: false` and the new guard will refuse to start until the seed sets `disable_signup: true`.

## Description

Path: an operator starts the API against a configured auth connection. The startup
guard reads the connection through the auth server's Management API
(`read:connections` is already granted in `docker/auth/seed.yaml`) and **refuses to
start** when public sign-up is enabled on the configured connection. The local seed
sets `disable_signup: true` on `Username-Password-Authentication`, and the self-hosting
auth docs explain the guard and how v1 will deliberately flip sign-up on.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F01 intent | |
| 2026-12-16 | planned | Pending | Planned | plan written; guard in main(), list connections endpoint | |
| 2026-12-16 | started | Planned | InProgress | execution started | |
| 2026-12-16 | completed | InProgress | Done | guard implemented, seed updated with human approval, docs updated | |

## Requirements

- [ ] `identity.Management` can read the configured auth connection and report whether
      sign-up (`disable_signup`) is enabled; the connection name comes from the existing
      admin connection setting.
- [ ] The API's startup path inspects the connection and refuses to start with a clear
      error naming the connection when sign-up is enabled; a missing or unreadable
      connection fails closed (refuses), not open.
- [ ] `docker/auth/seed.yaml` sets `disable_signup: true` on
      `Username-Password-Authentication`, and `docs/src/content/docs/self-hosting/auth.md`
      explains the guard and how v1 flips it on.
- [ ] Tests: unit test against the fake Management API for enabled/disabled/unreadable
      connection; the guard test proves startup is refused when sign-up is enabled.
- [ ] Auth-server configuration change: pause for explicit human yes before editing
      `docker/auth/seed.yaml` or any auth setting.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | `V0B F01 T01 S1 Record the operating files and phase stubs.` | `2fff734` |
| S2 | `V0B F01 T01 S2 Read and guard the auth connection sign-up state.` | `d68dab5` |
| S3 | `V0B F01 T01 S3 Disable public sign-up in the local auth seed.` | `c64a65e` |
| S4 | `V0B F01 T01 S4 Document the startup sign-up guard in the auth guide.` | `e93a385` |
| S5 | `V0B F01 T01 S5 Record close-out for the sign-up guard.` | `ef01177` |

## Verification

- `make verify` green (lint, lint-comments, boundaries, numerals, subject, guard,
  channels, e2e-live lint, sqlc-check, go test, web-lint, web-typecheck, web-test,
  web-build, go build, fixture-terms). `TestManagementConnection`, `TestCheckSignUpDisabled`,
  `TestCheckStartupSignUpRequiresManagement`, and `TestCompose_authSeedDisablesSignUp` pass.
  A transient flake in `backend/corpus` (`TestExportRunSecondPassExtractsNothing`) passed
  on isolation and on the second full verify run.
- Auth-server config change: paused and approved by the human via `AskQuestion` before
  editing `docker/auth/seed.yaml` (approved).
- Definition of done: `planning/checklists/definition-of-done.md` — checked:
  acceptance criteria, failing test first for behavior, verify toolchain present, verify
  green, no secrets/debug output, routes unchanged, docs updated, security checklist
  applied (auth change paused and approved; no secrets logged), observability: startup
  guard refuses with a clear error naming the connection, no new server/log path beyond
  the existing startup error, manual test below.

## Learnings

- zeroauthy's connection single-GET endpoint (`GET /api/v2/connections/{name}`) answers
  400; list `GET /api/v2/connections` and match by `name`. `options.disable_signup`
  reflects the seed's `disable_signup: true` only after the auth stack restarts.
- The startup guard must live in `main()` (not `buildServer`) so existing tests calling
  `buildServer` with an empty identity config keep passing; the guard fails closed when
  the Management API client is unconfigured.
- `docker/auth/seed.yaml` supports `disable_signup: true` directly on a connection
  (`DisableSignup` in zeroauthy's seed schema).

## Manual test

1. Restart the local auth stack (its storage is memory://, the seed applies at start):
   `make auth-down && make auth-up` — success: the bootstrap script prints role
   assignments and the CA trust message.
2. Check the connection now disables sign-up:
   `TOKEN=$(curl -s --cacert docker/auth/certs/ca.pem -X POST https://localhost:8443/oauth/token -H 'content-type: application/x-www-form-urlencoded' --data-urlencode grant_type=client_credentials --data-urlencode client_id=tributary-admin --data-urlencode client_secret=local-admin-secret-not-for-production --data-urlencode audience=https://localhost:8443/api/v2/ | python3 -c 'import sys,json; print(json.load(sys.stdin)["access_token"])'); curl -s --cacert docker/auth/certs/ca.pem -H "Authorization: Bearer $TOKEN" https://localhost:8443/api/v2/connections | python3 -m json.tool | grep -A2 disable_signup`
   — success: `"disable_signup": true`.
3. Start the API against the local auth stack (`make dev-up` or `go -C backend run
   ./cmd/tributary serve` with the auth overlay): success: the API starts and `/healthz`
   answers `{"status":"ok"}`.
4. If you flip the seed back to `disable_signup: false` and restart the auth stack, the
   API refuses to start with an error naming `Username-Password-Authentication`; restore
   `disable_signup: true` afterwards.

## Notes

- This task edits `docker/auth/seed.yaml` and startup behavior, which is an
  irreversible auth change per `.cursor/rules/general.mdc` — stop and ask first.
- `read:connections` is already present on the management client in the seeded tenant,
  so no new permission is needed. Check whether the local ZeroAuthy server implements
  the connection-read endpoint; if it does not, adjust the guard's check to the
  server's actual surface and note it.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-16
**Codebase snapshot:** branch `v0b-F01-T01-refuse-public-signup` off `main` (`36dbf48`)
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F01
**Task:** T01
**Behavior change:** yes
**Irreversible:** yes

### Reality notes
- Local zeroauthy (`1.0.0-rc.2`) implements `GET /api/v2/connections` returning a
  JSON list of `{id, name, strategy, options: {disable_signup: bool, ...}, ...}`.
  `GET /api/v2/connections/{name}` answers 400 (single-GET expects a `con_...` id, not
  the name). The guard therefore lists connections and finds the one whose `name`
  matches `cfg.IdentityConnection`; a missing name or a transport/status error fails
  closed.
- `docker/auth/seed.yaml`'s `connections:` entry has only `name` and `enabled_clients`;
  zeroauthy's seed supports `disable_signup: true` on that entry
  (`internal/seed/seed.go`: `DisableSignup bool \`yaml:"disable_signup"\``). Today the
  seeded tenant reports `options.disable_signup: false`, so the guard will refuse to
  start against the local stack until the seed is updated in the same task.
- `main()` builds the Management API client only inside `buildServer` (when a DB store
  is present). The startup guard needs its own early Management client in `main()`
  after `newAuthenticator` succeeds, before `buildServer` listens.
- `serve_test.go` calls `buildServer` directly with configs that have no identity;
  keeping the guard in a helper called from `main()` leaves those tests untouched.
- `config.IdentityConnection` defaults to empty in `config.go`; `admin.NewWrites`
  defaults an empty connection to `Username-Password-Authentication`. The guard must
  apply the same default (`Username-Password-Authentication`) when the config is empty.

### Context for executor
- Goal: at startup the API reads the configured auth connection through the Management
  API and refuses to start (clear error naming the connection) when
  `options.disable_signup` is false; unreadable/unreachable/missing connection refuses
  (fail closed). Local seed sets `disable_signup: true`; self-hosting auth docs explain
  the guard and that v1 will flip it on.
- Key files:
  - `backend/identity/management.go` — add `Connection(ctx, name) (Connection, error)`
    (type `Connection{Name string; DisableSignUp bool}`), using
    `GET /api/v2/connections`, matching by `name`, returning `errNotFound` when absent.
  - `backend/identity/management_test.go` — fake server route `/api/v2/connections`.
  - `backend/cmd/tributary/main.go` — new startup guard helper (e.g.
    `signUpGuard(ctx, cfg, log)` + `checkSignUpDisabled(ctx, reader, conn)`) called in
    `main()` after `newAuthenticator` and before `buildServer`. If
    `cfg.ManagementClientID`/secret are empty the guard returns an error (fail closed).
  - `backend/cmd/tributary/auth_test.go` (or new `signup_guard_test.go`) — guard tests
    with a fake Management API (`httptest.NewTLSServer` + `ManagementSettings.Client`).
  - `docker/auth/seed.yaml` — add `disable_signup: true` to the
    `Username-Password-Authentication` connection (PAUSE before edit).
  - `docs/src/content/docs/self-hosting/auth.md` — document the guard, that
    unreadable sign-up state fails closed, and that v1 flips sign-up on deliberately.
- Invariants from rules: auth changes are irreversible (pause for human yes before
  commit of the seed/config change); tokens/secrets never logged; config errors never
  echo configured values; `zeroauthy.mdc` notes `read:connections` already granted.

### Steps
1. Add a failing unit test in `backend/identity/management_test.go` for
   `Management.Connection` against the fake server: disabled (`disable_signup: true`),
   enabled (`false`), missing connection, and non-200 status → verify: new test fails
   because `Connection` does not exist yet.
2. Implement `Connection` in `backend/identity/management.go` (`GET /api/v2/connections`,
   match by name, `errNotFound` when absent) → verify: new tests pass.
3. Add failing guard tests in `backend/cmd/tributary/signup_guard_test.go` proving the
   startup guard returns an error naming the connection when sign-up is enabled, returns
   nil when disabled, refuses on unreadable/missing connection, and refuses when the
   Management API client is not configured → verify: tests fail before implementation.
4. Implement the guard helper and wire it into `main()` (default connection
   `Username-Password-Authentication`; fail closed on unreadable/unconfigured) →
   verify: guard tests pass, `TestServeRequiresIdentity` unchanged and green.
5. **Pause point (irreversible auth config):** ask the human for explicit yes before
   editing `docker/auth/seed.yaml`. On yes, add `disable_signup: true` to the
   `Username-Password-Authentication` connection → verify: `make auth-down && make
   auth-up` (or restart local auth) and `GET /api/v2/connections` reports
   `options.disable_signup: true`; `make verify` green.
6. Update `docs/src/content/docs/self-hosting/auth.md` with the startup guard
   behaviour, the fail-closed cases, the seed setting, and how v1 turns sign-up on →
   verify: `make verify` green and the page is accurate.
7. Re-run `make verify` and `make test-integration` if available → verify: green.

### Tests to add
- `backend/identity/management_test.go`: `Connection` disabled / enabled / missing /
  server error; fake server route for `/api/v2/connections`.
- `backend/cmd/tributary/signup_guard_test.go`: guard refuses with error naming
  `Username-Password-Authentication` when sign-up enabled; nil when disabled; refuses
  when connection missing or request fails; refuses when management client unconfigured.
- `docker/auth` seed check: assert `docker/auth/seed.yaml` sets `disable_signup: true`
  on `Username-Password-Authentication` (YAML parse test in
  `backend/cmd/tributary/compose_stack_test.go` or a new test) — no auth server needed.

### Commit subjects
1. `V0B F01 T01 S1 Read connection sign-up state from the Management API.`
2. `V0B F01 T01 S2 Refuse startup when the auth connection allows sign-up.`
3. `V0B F01 T01 S3 Disable public sign-up in the local auth seed.`
4. `V0B F01 T01 S4 Document the startup sign-up guard in the auth guide.`

### Verify commands
- `make verify`
- `make test-integration` (if Docker DB is reachable; task does not change DB code)
- Manual after pause: `make auth-down && make auth-up` then `curl` connections check.

### Risks / pitfalls
- zeroauthy single-connection endpoint returns 400; use the list endpoint and match by
  `name`.
- `buildServer`-only tests have empty identity config; keep the guard in `main()`
  path so they keep passing.
- Fail-closed for an unconfigured Management API client may surprise deployments that
  set identity without admin credentials; document it in the auth guide (intent says
  missing/unreadable connection fails closed).
- Never log the Management secret or token; error messages name only the connection.

### Pause points
- Editing `docker/auth/seed.yaml` and the auth startup behavior (sign-up policy) is an
  irreversible auth change: stop and get an explicit human yes via `AskQuestion`
  before committing the seed edit.

### Out of scope
- Self-service sign-up or v1 changes.
- Admin screen UI changes.
- Changing the management client's scopes (already has `read:connections`).

