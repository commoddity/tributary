# T34 — Token validation

**Status**: Pending
**Feature**: F05
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T33
**Next**: T35
**Layer**: L2
**Behavior change**: yes
**Irreversible**: yes — authentication change. Pause point: switching the running server's request authentication from the dev token (F01 D9) to JWT validation. Code and unit tests may land first; the executing agent waits for an explicit human yes before the commit that wires the JWT validator as the runtime authenticator and removes the dev token from the running server.

## Description

Path: authenticated API call. Replace F01's dev-token middleware (behind the same `auth` interface) with access-token validation against an Auth0-compatible auth server: OIDC discovery, cached JWKS, RS256, issuer/audience/time checks and the `permissions` claim. Every route declares one required permission; a router enumeration test fails on any undeclared route. Machine-to-machine tokens (`mcp:read`, `ingest:write`) unlock MCP and ingest. First in F05 because metering (T35), sign-in (T36) and admin (T37) all need an authenticated subject and permissions.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] `identity.Provider` interface in `internal/identity` (validate access token, read profile, list/create invitations or users, assign roles, read/write quota overrides); T34 implements only validation, other methods stubbed for T35/T37 (F05 D1).
- [ ] Validator: OIDC discovery from `<issuer>/.well-known/openid-configuration`; JWKS cache with refresh on unknown `kid` (rate-limited) and rotation; RS256 only (reject `none`/HS*); `iss` == configured issuer; `aud` contains configured API identifier; `exp`, `nbf` with small configurable leeway (F05 D2, accounts.mdc inv. 3). JWT/JWKS library chosen during /task-1-plan (dependency spoke + docs URL opened per security.mdc inv. 5).
- [ ] Permissions from the access token's `permissions` claim: `chat:use`, `research:run`, `admin:manage`, `mcp:read`, `ingest:write` (F05 D2). Missing/invalid token → 401 (`WWW-Authenticate: Bearer`); valid token lacking permission → 403. Error bodies never echo the token.
- [ ] Route permission declaration: routes register only through a helper that takes the required permission; health/ready routes explicitly marked public; test enumerates the router and fails on any route without a declaration (accounts.mdc inv. 1). Mapping: chat → `chat:use`; search/content/facets HTTP API → `chat:use` (confirm during /task-1-plan); MCP → `mcp:read`; ingest/reconcile → `ingest:write`.
- [ ] Machine-to-machine: client-credentials tokens accepted for MCP (`mcp:read`) and ingest (`ingest:write`); `push` CLI sends a bearer token from env (fetching it via client credentials vs. accepting a ready token: chosen during /task-1-plan) (F05 D8).
- [ ] Dev token only in tests after F05 (build tag or test helper), never in a running server (F05 D8). Resolve against accounts.mdc inv. 4 (`dev_mode` + loopback exception) during /task-1-plan — see Risks.
- [ ] Authenticated subject (`sub`) becomes the owner of conversations/messages (F03 D8); request context carries subject + permissions for T35.
- [ ] Config: issuer URL, audience, JWKS cache TTL, leeway; secrets from env only (F05 D9, Quality bar).
- [ ] Logs: auth outcome (`ok` / `invalid_token` / `forbidden`) with route and subject at info; never token text.

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `internal/auth` (middleware, route-permission helper, dev-token test helper), `internal/identity` (`Provider` interface, OIDC/JWKS validator), `internal/server` (router registration, enumeration test), `internal/config` (auth keys), `cmd/tributary` (`push` bearer token).
- Spokes: `accounts.mdc`, `security.mdc`, `go.mdc` logging, `zeroauthy.mdc` (dependency spoke: discovery, JWKS, permissions claim, M2M token shape, JWT library candidates), `mcp-go-sdk.mdc` (MCP auth hook), `ingest.mdc` (push CLI).
- Pitfall: `Route shipped without a permission` — routes added outside the helper bypass auth; keep the enumeration test.
- Pitfall: JWKS refresh on every unknown `kid` lets an attacker force fetches — rate-limit refresh; fail closed when discovery/JWKS is unreachable and no cached key matches.
- Pitfall: the F04 web app authenticates with the dev token; after the switch the browser path has no token until T36. Planning must state how the local web UI works in between.
- Reference: `planning/intents/F05.md` (D1, D2, D8, D9, Quality bar), `planning/intents/F01.md` D9, `planning/intents/F03.md` D8.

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
- Before wiring the JWT validator as the running server's authenticator and removing the dev token from the runtime path (authentication change). Name the risk (lock-out of web UI, MCP and push until tokens are configured) and wait for an explicit human yes.
- Any step needing the live local auth server (discovery against a real issuer, minting M2M tokens) is an operator step: the auth server runs in its own Compose project; agents must not start/stop it (local-stack.mdc inv. 2).

### Out of scope
- …

### Execute model recommendation
- medium/small (default) | large — rationale: …

## Test Plan

- Unit (table-driven, no network beyond `httptest`): locally generated RSA keys; fake discovery + JWKS server (`httptest.Server`); cases: valid, bad signature, unknown `kid` → refresh then success, rotated key, `alg: none`, HS256 with public key as secret, wrong `iss`, wrong `aud`, expired, not-yet-valid, missing `permissions`, permission absent → 403, no header → 401, malformed header → 401.
- JWKS refresh rate limit: burst of unknown-`kid` tokens triggers bounded fetches (count requests on the fake server).
- Router enumeration test: every registered route has a permission or explicit public mark; a deliberately unregistered fixture route fails it.
- Startup test: running server refuses a configured dev token (per the resolution of the D8 vs. accounts.mdc inv. 4 conflict).
- Manual (operator, after the pause): with the local auth server, mint an M2M token with `mcp:read` → MCP search works; `ingest:write` → `push` works; no token → 401; wrong permission → 403.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] Requests without a valid token get 401; tokens without the route's permission get 403; health endpoints stay open.
- [ ] Router enumeration test fails on any route without a declared permission.
- [ ] Validator rejects bad signature, wrong `iss`/`aud`, expired, not-yet-valid and non-RS256 tokens in table tests with local keys.
- [ ] MCP accepts an M2M token with `mcp:read`; ingest/`push` accepts one with `ingest:write`.
- [ ] The dev token no longer authenticates a running server; it remains only in tests.
- [ ] Docs updated: auth/local setup page (issuer, audience, M2M apps for MCP and ingest), configuration reference (new auth keys and env vars), ingest/MCP reference (bearer token).
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F05 T34 Sn One sentence.`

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
