# T36 — Web sign-in

**Status**: Done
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
| 2026-12-03 | planned | Pending | Planned | /task-1-plan (autonomous): six slices, pause before S5; minimal PKCE client, in-memory tokens, public `/v1/auth/config` | |
| 2026-12-03 | started | Planned | InProgress | /task-2-execute (autonomous) | |
| 2026-12-03 | completed | InProgress | Done | /task-3-complete: 19 commits, verify green, browser sign-in verified end to end, dialectic encoded in `zeroauthy.mdc`, `pkce.mdc`, `accounts.mdc`, `local-stack.mdc` | |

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

**Date:** 2026-12-03
**Codebase snapshot:** `64246af` on branch `T36-web-sign-in`, opened from `T35-usage-metering` (T35 is `✅`).
**Feature:** F05
**Execute model:** medium (default)
**Behavior change:** yes
**Irreversible:** yes. S5 is the pause point: it makes the browser get its token from the auth
server through authorization code + PKCE instead of the pasted field, and it removes the pasted
field. `git revert` restores the code but cannot undo auth-server applications and issued tokens.

### Size note

The title is one capability: browser sign-in. Six behavior bullets and one user path. Autonomous
mode: no split; five slices, with the irreversible commit kept small.

### Binding choices (later tasks copy only the lines they must obey)

1. **A minimal standards client, not an SPA SDK.** `web/src/lib/oidc.ts` implements discovery,
   `authorize` + PKCE S256, the code exchange and token refresh with `fetch`, using
   `crypto.subtle` for the verifier/challenge and `crypto.getRandomValues` for `state` and
   `nonce`. Rejected: `@auth0/auth0-spa-js` (adds a dependency with its own storage, silent-auth
   iframes and analytics-shaped defaults, and the intent forbids trackers). Docs to open during
   S1: https://auth0.com/docs/authenticate/login/oidc-configure-apps/authorization-code-flow-with-pkce
   and https://openid.net/specs/openid-connect-core-1_0.html#CodeFlowAuth.
2. **Tokens live in memory only.** `web/src/lib/auth.ts` holds `{accessToken, expiresAt, profile}`
   in a module-level store. It never writes to `localStorage` or `sessionStorage`. A page reload
   therefore loses the session and must re-login (or use the refresh token, which the auth server
   keeps in an HttpOnly cookie via `refresh_token` rotation). Chosen over persisting the access
   token because the intent forbids it.
3. **The pasted-token path is removed in the same commit that adds PKCE**, not later. Keeping a
   manual field while sign-in exists would leave an unmetered second path into the API, which is
   exactly what T35 was built to prevent. `TokenField.vue` is deleted; a test asserts no component
   imports it.
4. **Public config comes from the API, not the bundle.** `GET /v1/auth/config` (public, added
   through `HandlePublic`) returns `{issuer, client_id, audience, redirect_uri, logout_redirect_uri}`
   from a new non-secret `web_auth` YAML section. It is public because the browser needs it before
   it has a token, and it contains no secret: a SPA client id is public by OIDC design. The five
   values are also what the docs tell the operator to configure, so one source is enough.
5. **The SPA sends the token exactly as today.** `getToken()` reads the in-memory store instead of
   `sessionStorage`, so every existing `fetch`/SSE call site keeps working unchanged. That is the
   whole integration surface on the API side.
6. **Sign-out is two steps.** Clear the in-memory store, then navigate to the auth server's
   `end_session_endpoint` with `client_id` and `post_logout_redirect_uri`, both from discovery and
   the public config. If discovery is unavailable, clear locally and stay signed out.
7. **States are explicit and keyboard operable.** The app renders one of: `loading`, `signed-out`
   (a single **Sign in** button, no sign-up link), `signed-in` (identity and **Sign out**),
   `forbidden` (a valid token without `chat:use`), `expired` (401 from the API → sign-in prompt),
   `limit` (429 `limit_reached` → the notice with `resets_at`). A table test per state.
8. **Callback route is `/callback` on the web origin.** The Go process serves no HTML and gains no
   fallback. The Vite dev server (`web/vite.config.ts` proxy) and the production web image already
   proxy `/v1`, so `/callback` is a client route the web server resolves to `index.html`.

### Stub fixes (intent and decisions win)

- Requirement 1 leaves the client choice open: binding choice 1 answers it.
- Requirement 3 ("sign-out calls the auth server logout endpoint") is binding choice 6.
- Requirement 5 ("public config ... from Tributary config") is binding choice 4, with the exact
  endpoint and section named.

### Context for executor

**Goal.** A reader opens the web app, presses **Sign in**, authenticates at the auth server
(email link or passkey), returns to `/callback`, and the app then calls the API with a bearer
token held in memory. Sign-out clears both sides. The pasted **Access token** field is gone. A
limit refusal renders as a notice with `resets_at`; 401 prompts sign-in; 403 shows "no access".

**Key files today**
- `web/src/lib/api.ts`: `AUTH_TOKEN_KEY`, `getToken()` (`sessionStorage`), `setToken()`, and the
  `fetch`/SSE wrappers that already send `Authorization: Bearer`.
- `web/src/components/TokenField.vue` and `TokenField.test.ts`: the pasted-token field and its
  test; `web/src/components/SettingsMenu.vue:25` mounts it.
- `web/src/lib/sse.ts`: `feedSSE`, already header-capable (not `EventSource`).
- `internal/server/server.go`: `HandlePublic(pattern, h)` is the only public registration path;
  `Routes()` feeds `cmd/tributary/routes_test.go`'s golden map, which must gain the new route.
- `internal/config/config.go`: section-per-loader pattern (`loadIdentity`, `loadUsage`), `allowed`,
  `envKeys`, `defaults`.
- `cmd/tributary/serve.go`: `buildServer` is where a new public route and its config get wired.
- `web/src/main.ts` (or equivalent) and the router: where `/callback` joins.

**Invariants**
- accounts.mdc: every non-health route declares one permission; a *deliberately public* route uses
  `HandlePublic` and says why in code. `/v1/auth/config` is that second public route.
- security.mdc: no secrets in the browser bundle; credentials never logged; validate the callback
  `state` before exchanging the code.
- vue.mdc: Composition API, no analytics or trackers, tests with `@vue/test-utils`.
- zeroauthy.mdc: SPA uses code + PKCE S256 and requests the API `audience`; refresh rotation on;
  HTTPS locally too.
- docs.mdc: the auth page gains the SPA application, callback URLs, connections, and roles.

### Steps

**S1: the public client and its discovery/PKCE helpers (additive).**

1. Write `web/src/lib/oidc.test.ts` first: `challengeFor(verifier)` matches the RFC 7636
   S256 vector; `randomString()` returns 43–128 unreserved characters and two calls differ;
   `authorizeURL(config)` contains `response_type=code`, `code_challenge_method=S256`, the exact
   `redirect_uri` and `audience`, and a `state`/`nonce` pair; `parseCallback(url)` returns the code
   and state, and rejects a mismatched state, a missing code, or an auth-server `error` parameter.
   → verify: `cd web && yarn test oidc` fails (module missing).
2. Implement `web/src/lib/oidc.ts` as binding choice 1 describes. It exposes
   `discover(issuer)`, `authorizeURL(...)`, `exchangeCode(...)`, `refresh(...)` and `parseCallback`.
   Every network call takes a `fetch` so tests inject a fake. → verify: the S1 tests pass and
   `yarn test` is green.
3. Commit: `F05 T36 S1 Add the PKCE and discovery helpers to the web app.`

**S2: the public auth config endpoint.**

4. Failing tests first: `internal/config/config_test.go` cases for a `web_auth` section
   (`issuer`, `client_id`, `audience`, `redirect_uri`, `logout_redirect_uri`) with defaults,
   env overrides, and validation (each must be absolute `https` except the redirect URIs, which may
   be `http://127.0.0.1` or `http://localhost` so local development works). Add a case showing a
   secret-looking key is rejected. Also `cmd/tributary/routes_test.go`: the golden map gains
   `"GET /v1/auth/config": "public"`, and a probe asserts it returns 200 without a token.
   → verify: `go test ./internal/config/ ./cmd/tributary/` fails.
5. Implement: the `web_auth` section and a `GET /v1/auth/config` handler registered through
   `HandlePublic` with a comment saying it is public because the browser needs it before it has a
   token and it holds no secret. Add the block to `tributary.example.yaml`.
   → verify: the S2 tests pass, `make verify` green.
6. Commit: `F05 T36 S2 Serve the public browser auth config.`

**S3: the in-memory session store and the state machine (no UI yet).**

7. Failing tests in `web/src/lib/auth.test.ts`: starting signed-out; `signIn` transitions to
   `loading` then `signed-in` with a fake OIDC module; an expired `expiresAt` yields `expired`;
   a 401 response marks `expired`; a 403 marks `forbidden`; a 429 marks `limit` carrying
   `resets_at`; `signOut` clears memory and calls `endSession`; nothing is written to
   `localStorage`/`sessionStorage` (assert both stubs were never called). → verify: fails.
8. Implement `web/src/lib/auth.ts` as a small reactive store (Vue `reactive`) with the six states
   from binding choice 7, and switch `api.ts`'s `getToken()`/`setToken()` to it.
   → verify: the S3 tests pass; every existing web test still passes.
9. Commit: `F05 T36 S3 Hold the browser session in memory with explicit states.`

**S4: sign-in, callback and sign-out views (still behind the old field).**

10. Failing component tests: `SignInView` renders one **Sign in** button and no sign-up link;
    `CallbackView` exchanges the code and navigates to "/" on success and shows an error on a bad
    state; `SessionMenu` shows the subject and **Sign out**; each state renders its message and is
    reachable by keyboard (assert `tabindex`/focus order). → verify: fails.
11. Implement the three components and the `/callback` route. Leave the **Access token** field in
    place for now so the app still works if the operator has not configured `web_auth`.
    → verify: the S4 tests pass and `make verify` is green.
12. Commit: `F05 T36 S4 Add the sign-in, callback and sign-out views.`

**S5: PAUSE — switch the browser to PKCE and remove the pasted field.**

13. **Pause.** Before this slice, ask the human for an explicit yes. Say: "S5 makes the browser
    get its token from the auth server through PKCE and removes the **Access token** field. Until
    the operator creates the SPA application and sets `web_auth`, the browser cannot sign in and
    the app is unusable. `git revert` restores the field, but the auth-server application and any
    issued tokens remain." Do not continue without yes.
14. Failing tests first: a web test asserts no module imports `TokenField`, and
    `TokenField.vue`/`TokenField.test.ts` are deleted; the app shell renders `SignInView` when
    signed out instead of the chat transcript; a 429 response renders the limit notice with
    `resets_at`. → verify: fails.
15. Implement: delete `TokenField.vue` and its test, mount `SessionMenu` in `SettingsMenu`, gate
    the transcript on `signed-in`, and route 401/403/429 from `api.ts` into the store's states.
    → verify: `cd web && yarn test` and `make verify` are green.
16. Commit: `F05 T36 S5 Sign in from the browser and drop the pasted token field.`

**S6: docs.**

17. Update `docs/src/content/docs/self-hosting/auth.md`: create a **Single Page Application**
    with callback `http://127.0.0.1:5173/callback` and logout `http://127.0.0.1:5173/`, grant it
    `chat:use`, and enable email-link and passkey connections. Document the `web_auth` keys and
    their env names, and that the browser holds tokens in memory only. Replace the "paste the
    token into **Access token**" step in `getting-started.md`, `concepts/web-app.md` and
    `README.md` with "press Sign in". → verify: `make docs` builds; `rg -n "Access token" docs/src
    README.md` finds only historical ADR text.
18. Commit: `F05 T36 S6 Document browser sign-in and the SPA application.`

### Tests to add
- `web/src/lib/oidc.test.ts`: S256 vector, random strings, authorize URL shape, callback parsing
  with good/bad state, missing code, and an `error` parameter.
- `web/src/lib/auth.test.ts`: the six states, sign-out, and the assertion that storage is untouched.
- `web/src/components/SignInView.test.ts`, `CallbackView.test.ts`, `SessionMenu.test.ts`.
- `internal/config/config_test.go`: the `web_auth` section, defaults, env overrides, validation.
- `cmd/tributary/routes_test.go`: `GET /v1/auth/config` is public and answers 200 without a token.

### Commit subjects
1. `F05 T36 S1 Add the PKCE and discovery helpers to the web app.`
2. `F05 T36 S2 Serve the public browser auth config.`
3. `F05 T36 S3 Hold the browser session in memory with explicit states.`
4. `F05 T36 S4 Add the sign-in, callback and sign-out views.`
5. `F05 T36 S5 Sign in from the browser and drop the pasted token field.`
6. `F05 T36 S6 Document browser sign-in and the SPA application.`

### Verify commands
- `make verify` (includes `yarn test` and the web build)
- `cd web && yarn test`
- `make docs`
- `go test ./cmd/tributary/ ./internal/config/ -count=1`

### Risks / pitfalls
- **A `state` that is not checked is a CSRF hole.** `parseCallback` compares it before the
  exchange, and a test covers the mismatch.
- **`localStorage` would satisfy "it works" and break the intent.** The auth test asserts the
  storage stubs were never called.
- **`crypto.subtle` needs a secure context.** `http://127.0.0.1` and `http://localhost` count as
  secure; a LAN address does not. The docs say to use loopback.
- **The pasted field must not survive alongside sign-in** (binding choice 3), or metering has a
  bypass.
- **`GET /v1/auth/config` must stay secret-free.** The config test rejects a secret-shaped key;
  the endpoint returns only the five public values.
- **A 401 loop.** The redirect URI must match the SPA application exactly, including the port.
- **`HandlePublic` is the open door.** Only `/healthz`, `/readyz` and this config route use it, and
  the golden map pins that.
- **Do not add a Go SPA fallback.** `/callback` is resolved by the web server.

### Pause points
- **S5 (step 13):** enabling PKCE sign-in and removing the pasted token. Risk: the browser cannot
  authenticate until the operator creates the SPA application and sets `web_auth`; `git revert`
  restores the code but not auth-server state. Wait for an explicit human yes.
- Creating or changing any auth-server application is an operator step. Agents never run or
  reconfigure the auth server.

### Out of scope
- The admin screen, invites, role changes and quota overrides (T37).
- The end-to-end accounts proof (T38).
- MCP OAuth for consumer clients.
- Persisting the access token across reloads (forbidden by the intent in v1).

### Execute model recommendation
- medium. Three new web modules, one public endpoint, one irreversible commit.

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

All six planned slices landed, then seven more after a real browser session exposed defects
the unit tests could not see. Nineteen commits on `T36-web-sign-in`.

- `make verify` green at `6faded2`: golangci-lint 0 issues, every Go package passes, web 205
  tests in 36 files, web build ok, `go build ./cmd/... ./internal/...` ok.
- `make docs` builds 53 pages.
- Browser sign-in verified end to end in a real Chromium against the local zeroauthy stack:
  Sign in → auth server login page → `/callback?code=…&state=…` → token exchange 200 →
  `/v1/runtime`, `/v1/conversations`, `/v1/facets` all 200 → chat view renders with the
  composer. Before S18 the same run bounced back to the sign-in screen.
- Regression proofs, each reverted after it failed: writing the access token to
  `sessionStorage` fails the storage test; replacing the app gate with a constant fails the
  signed-out gate test; dropping the PKCE persistence fails the reload test; removing the
  in-flight promise cache fails the concurrent-`session()` test.
- `TRIBUTARY_MODELS__DEEPSEEK_API_KEY` confirmed present in the running container and
  `/v1/runtime` reporting `mode: live, provider: deepseek, ready: true` after
  `make dev-up-auth` was fixed to load `.env.local`.
- The irreversible step (removing the pasted token field) paused for and received an explicit
  human yes before the commit.
- Security checklist: no secrets committed (the auth seed holds published local-development
  values only, and `deploy/auth/certs/` is gitignored); access tokens never reach
  `localStorage`/`sessionStorage` (only the transient PKCE challenge does, and it is cleared on
  success); the callback validates `state` and the `id_token` nonce before exchanging; the
  public `/v1/auth/config` route carries no secret and is pinned as public in the golden map.
- Observability: the auth path logs `outcome` for every request, and the identity component logs
  `jwks_refresh` with a key count or an error class. No token text in any line.

All six planned slices are landed on `T36-web-sign-in` across seven commits (the plan's step
numbering and the commit ids diverged slightly; the commits table records what shipped).

- `make verify` green at `6fe9197`: golangci-lint 0 issues, every Go package passes, web 196
  tests in 35 files, web build ok, `go build ./cmd/... ./internal/...` ok.
- `make docs` builds 53 pages.
- Regression proofs, each reverted after it failed: writing the access token to `sessionStorage`
  fails the auth store's storage test; replacing the app gate with a constant `"app"` fails the
  signed-out gate test.
- The PKCE helper is checked against the RFC 7636 appendix B S256 vector, and the discovery client
  rejects an issuer that differs from the configured one.
- The irreversible step (removing the pasted token field) was paused and approved by the human
  before the commit.
- Two Go proof tests that pinned the literal phrase "Access token" in getting-started were
  updated to assert "Sign in", because that UI no longer exists.

## Files Modified

*(Filled by `/task-2-execute`)*

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F05 T36 S1 Record the web sign-in plan. | — |
| S2 | F05 T36 S2 Add the PKCE and discovery helpers to the web app. | — |
| S1 | F05 T36 S1 Record the web sign-in plan. | 52aec84 |
| S2 | F05 T36 S2 Add the PKCE and discovery helpers to the web app. | 04a63c0 |
| S3 | F05 T36 S3 Serve the public browser auth config. | 59ea8c8 |
| S4 | F05 T36 S4 Hold the browser session in memory with explicit states. | 5159978 |
| S5 | F05 T36 S5 Add the sign-in, callback and sign-out views. | 89de906 |
| S6 | F05 T36 S6 Sign in from the browser and drop the pasted token field. | 48e3822 |
| S7 | F05 T36 S7 Document browser sign-in and the SPA application. | 6fe9197 |
| S8 | F05 T36 S8 Record the web sign-in verification. | 35a06d6 |
| S9 | F05 T36 S9 Verify the id_token nonce on the sign-in callback. | 57e4296 |
| S10 | F05 T36 S10 Add an optional local auth server stack. | a757299 |
| S11 | F05 T36 S11 Recover from a failed sign-in start and trust the auth CA. | bb6d4c5 |
| S12 | F05 T36 S12 Document trusting the local auth certificate. | 0e49db0 |
| S13 | F05 T36 S13 Trust the auth CA in the snap Chromium store too. | 1d7cc21 |
| S14 | F05 T36 S14 Name the failing step when sign-in cannot start. | 51eece1 |
| S15 | F05 T36 S15 Serve the local auth server from a stable dev CA. | f9e0213 |
| S16 | F05 T36 S16 Offer system-wide trust for the local dev CA. | 971b1c4 |
| S17 | F05 T36 S17 Publish the local auth server on the IPv6 loopback too. | b64b166 |
| S18 | F05 T36 S18 Complete browser sign-in across the redirect and the session. | 38bbafe |
| S19 | F05 T36 S19 Fix the session menu layout and the offline chat notice. | 6faded2 |
| S20 | F05 T36 S20 Record close-out for web sign-in. | — |

S8–S19 landed after the first close-out attempt because a real browser session exposed
defects the unit tests could not: the PKCE challenge did not survive the auth server's
redirect, the callback route was unreachable behind the sign-in gate, two session
instances were built concurrently, and the access token never reached the API client.
The local auth server stack (S10) was added because the feature could not be verified
without a real issuer.

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

1. Start the local auth server and the stack with authentication:

   ```bash
   make auth-up       # zeroauthy, copies the CA, assigns roles
   make dev-up-auth   # API + Vite with auth wired and .env.local loaded
   ```

   Success: `API ready. UI: http://127.0.0.1:5173/`, and `make auth-status` prints the issuer.

2. Confirm the browser trusts the certificate. Open `https://localhost:8443/healthz` in the
   same browser you will sign in with.

   Success: `{"status":"ok"}` with no security warning. If you see
   `ERR_CERT_AUTHORITY_INVALID`, run `make auth-trust-system` (needs sudo) or accept the
   certificate once; a snap-packaged Chromium cannot read `~/.pki/nssdb`, so
   `make auth-up` writes to `~/snap/chromium/current/.pki/nssdb` too. Restart the browser
   afterwards — it loads the certificate store at startup.

3. Sign in. Open `http://127.0.0.1:5173/` and press **Sign in**.

   Success: you land on the auth server's login page (URL `https://localhost:8443/u/login`),
   then return to `/callback` and the chat view appears with the composer.
   Credentials: `reader@example.test` / `Local-Reader-Password-1`.

4. Confirm the session is real, not just the view:

   ```bash
   curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8080/v1/whoami     # 401 without a token
   ```

   Success: 401. In the browser, open the settings menu — it shows the `auth0|…` subject and
   **Sign out**, and the button sits inside the popover without clipping.

5. Confirm the token is not persisted. Reload the page.

   Success: you are signed out and see the **Sign in** view again. `sessionStorage` holds only
   `tributary.pkce` (cleared after sign-in), never a token.

6. Sign out. Use the settings menu.

   Success: you return to the sign-in view, and the auth server shows its logout confirmation
   (`/oidc/logout?client_id=tributary-web&post_logout_redirect_uri=…`).

7. Confirm the dev token is gone:

   ```bash
   TRIBUTARY_AUTH__DEV_TOKEN=dev go run ./cmd/tributary serve --config tributary.example.yaml
   ```

   Success: exit 1 with `config: TRIBUTARY_AUTH__DEV_TOKEN is not supported; configure identity.issuer and identity.audience`.

## Learnings

Dialectic: Mode A triggered strongly — four defects in one feature, each invisible to unit tests
and only exposed by a real browser against a real issuer.

- Encoded `.cursor/rules/zeroauthy.mdc`: **a container cannot reach another container as
  `localhost`.** glibc reads `/etc/hosts` before Docker's DNS, and `localhost` is that
  container's own loopback. The issuer stays `https://localhost:8443/` for the browser, so the
  API needs an `extra_hosts` entry pointing the name at the auth server's fixed address.
- Encoded `.cursor/rules/zeroauthy.mdc`: **the seed assigns no roles to users.** `internal/seed`
  creates roles and permissions but `applyUser` takes no role field, so a seeded user gets
  `permissions: []` and every route answers 403. Membership is a Management API call.
- Encoded `.cursor/rules/zeroauthy.mdc`: **each start rotates the signing key set**, so an API
  holding the old JWKS answers 503 `auth_unavailable` until it restarts.
- Encoded `.cursor/rules/zeroauthy.mdc`: the published image tag has **no leading `v`**
  (`1.0.0-rc.2`); discovery reports the issuer with a trailing slash.
- New spoke `.cursor/rules/pkce.mdc`: **the PKCE challenge must outlive the redirect.** `verifier`,
  `state` and `nonce` in memory are destroyed by the auth server's redirect back to the app,
  because that is a full page load. They belong in `sessionStorage`; the access token never does.
- New spoke `.cursor/rules/pkce.mdc`: **an async singleton assigned after an `await` is not a
  singleton.** Two callers on one page load each build their own instance; cache the in-flight
  promise, not just the result.
- New spoke `.cursor/rules/pkce.mdc`: **a route that completes sign-in must render before the auth
  gate.** A gate wrapping `router-view` makes `/callback` unreachable exactly when it is needed.
- `.cursor/rules/accounts.mdc`: the dev token is stated in the present tense as test-only, and the
  web app has no autofill.
- `.cursor/rules/local-stack.mdc`: `deploy/auth/` is a separate optional Compose project;
  `deploy/compose/compose.auth.yaml` is the tracked overlay that joins the API to it.
- Process learning worth keeping: **a passing unit suite did not mean the feature worked.** Every
  one of the four defects was invisible to `make verify` and obvious within one browser session.
  The regression tests added at S18 now fail if any of them returns.

## Reality notes

Checked on 2026-12-03 while planning T36, at `64246af` on `T36-web-sign-in` (opened from
`T35-usage-metering`). T35 left no reality notes for this task.

- `web/src/lib/api.ts` holds `AUTH_TOKEN_KEY`, `getToken()` reading `sessionStorage`, and
  `setToken()`. Line 88 is the single place the bearer header is attached, so switching storage
  back-ends is a small edit; every `fetch` and SSE call site already routes through it.
- `web/src/lib/sse.ts` streams with `fetch`, not `EventSource`, so the authorization header works
  on the chat stream.
- `web/src/components/TokenField.vue` is mounted from `web/src/components/SettingsMenu.vue:25`;
  it has its own test and no other importer.
- Routes live in `web/src/router.ts`; the app shell is `web/src/App.vue`. There is no `/callback`
  route yet and no auth state module.
- `web/e2e` mocks every API route with `page.route`, so the Playwright suite keeps working without
  a token; it will need a `web_auth` stub once the transcript is gated on being signed in.
- `internal/server` has exactly two public routes (`/healthz`, `/readyz`); `HandlePublic` exists
  and `cmd/tributary/routes_test.go` pins the golden map, so a new public route must be added there.
- `internal/config` has the section-per-loader pattern already (`loadIdentity`, `loadUsage`); there
  is no `web_auth` section.
- `docs/src/content/docs/self-hosting/auth.md` already documents issuer/audience, permissions and
  minting an M2M token; it has no SPA application or connection section yet.
