# T37 — Admin screen

**Status**: Pending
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

**Date:**
**Codebase snapshot:**
**Feature:** F05
**Execute model:** medium/small (default) | large (only if justified)
**Behavior change:** yes
**Irreversible:** yes

### Context for executor
- …

### Steps
1. … → verify: …
2. Behavior change: failing test → verify: it fails for the intended reason
3. Implementation → verify: the test passes

### Tests to add
- …

### Commit subjects
1. `Fnn Tnn S1 One imperative sentence.`

### Verify commands
- `make verify`

### Risks / pitfalls
- …

### Pause points
- Before granting management scopes to the M2M management client and configuring its credentials (operator step in the auth server's own Compose project; secrets via env only). Wait for an explicit human yes.
- Before the commit enabling admin endpoints that write roles, invitations/users or `app_metadata` to the auth server (authorization change). Name the risk (privilege escalation, lock-out) and wait for an explicit human yes.

### Out of scope
- …

### Execute model recommendation
- medium/small (default) | large — rationale: …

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

## Files Modified

*(Filled by `/task-2-execute`)*

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| | | |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

*(Filled by `/task-3-complete` — runnable commands and what to look for, or
`Nothing to test — <why>`)*

## Learnings

*(Filled by `/task-3-complete` / dialectic — link rule entries)*

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*
