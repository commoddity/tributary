# T36 — Web sign-in

**Status**: Pending
**Feature**: F05
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T35
**Next**: T37
**Layer**: L7
**Behavior change**: yes
**Irreversible**: yes — authentication change. Pause point: enabling sign-in in the web app, i.e. the commit that makes the browser obtain tokens via authorization code + PKCE and send them as bearer tokens (removing any interim browser auth). The executing agent waits for an explicit human yes before that commit and before any change to auth server applications.

## Description

Path: browser sign-in. The Vue web app from F04 signs users in with authorization code + PKCE against the auth server (Auth0-SPA-compatible flow; email links and passkeys configured in the auth server), keeps access tokens in memory, rotates refresh tokens per the auth server, and sends the bearer token on chat requests. The callback is a route on the web origin. The Go process does not serve the app or fall back to `index.html`. Sign-out clears both sides. Limit errors from T35 render as a friendly notice. Comes after token validation (T34) and metering (T35) so the first browser session is already authenticated and limited.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] Authorization code + PKCE (S256) from the static web app, `state` and `nonce` checked; audience = Tributary API identifier (F05 D3, D2). SPA client library (Auth0-SPA-compatible SDK vs. minimal standards client) chosen during /task-1-plan; no analytics/trackers (F03 Constraint).
- [ ] Access tokens in memory only (no `localStorage`/`sessionStorage` for access tokens); refresh token rotation per the auth server; silent renewal or re-login on expiry (F05 D3).
- [ ] Sign-out clears in-memory tokens and calls the auth server logout endpoint (F05 D3).
- [ ] All API calls (chat SSE, conversations, reader, search) send `Authorization: Bearer`; 401 → sign-in prompt; 403 → "no access" state; 429 `limit_reached` → friendly notice with `resets_at` (F05 D7, Success).
- [ ] Public config served to the SPA (issuer, SPA client id, audience, callback/logout URLs) from Tributary config; no secrets in the browser bundle (F05 D9).
- [ ] Signed-in state shows user identity and sign-out; unauthenticated users see only a sign-in view (no public sign-up link; sign-up disabled in the auth server per F05 D4).
- [ ] Docs: local auth server setup — SPA application, callback URLs for the local web app, passwordless email link and passkey connections, roles `reader` / `researcher` / `admin` (F05 D9).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `web/src/` (auth module, sign-in/callback/sign-out views, fetch/SSE wrapper adding the bearer token, limit/forbidden/expired states), `internal/api` or `internal/server` (a public JSON config endpoint for issuer, client id, audience and callback URLs — not an HTML fallback), `internal/config`, `docs/` (auth setup page).
- Spokes: `vue.mdc`, `security.mdc`, `accounts.mdc`, `zeroauthy.mdc`, `docs.mdc`. The callback route is served by the web app. Do not add a Go SPA fallback.
- Pitfall: SSE via `EventSource` cannot set headers — chat already uses `POST /v1/chat` (F03 D7) with fetch streaming; keep the bearer header there.
- Pitfall: a view that only covers the happy path — loading, signed-out, expired-session, 403 and 429 states must all be visible and keyboard operable.
- Pitfall: the local auth server requires HTTPS (F05 Constraint); callback URLs and issuer must match exactly.
- Reference: `planning/intents/F05.md` (D3, D4, D7, D9, Success), `planning/intents/F03.md` D7, D9.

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
- Before the commit that enables PKCE sign-in as the web app's only way to obtain tokens (authentication change). Name the risk (browser lock-out if auth server SPA config or callback URLs are wrong) and wait for an explicit human yes.
- Creating/configuring the SPA application, connections and roles in the local auth server is an operator step; the auth server runs in its own Compose project and agents must not start/stop/reconfigure it without explicit human permission (local-stack.mdc inv. 2).

### Out of scope
- …

### Execute model recommendation
- medium/small (default) | large — rationale: …

## Test Plan

- Unit (web, in `make verify`): PKCE verifier/challenge generation, `state` mismatch rejected, token kept in memory only, fetch wrapper adds bearer and maps 401/403/429 to UI states — with a mocked auth endpoint, no live auth server.
- Go handler test: the public auth config endpoint returns issuer, client id and audience, and no secrets. The Go server does not serve the callback page.
- Manual (human-run, documented in the auth setup page): with the local auth server (operator-run, own Compose project, HTTPS), sign in by email link and by passkey → chat works; reload → session restored or re-login per refresh policy; sign out → API calls 401; limit reached → friendly notice.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] An invited user signs in by email link or passkey via PKCE and can chat.
- [ ] Access tokens are never written to persistent browser storage; sign-out clears both sides.
- [ ] Expired/missing tokens, 403 and 429 `limit_reached` each show a visible, keyboard-operable state.
- [ ] The browser bundle and public config contain no secrets.
- [ ] Docs updated: auth/local setup page (SPA app, callbacks, connections, roles), configuration reference (SPA client id, callback/logout URLs).
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F05 T36 Sn One sentence.`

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
