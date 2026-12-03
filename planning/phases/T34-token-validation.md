# T34 — Token validation

**Status**: Done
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
| 2026-12-03 | planned | Pending | Planned | /task-1-plan (autonomous): nine slices, pause before S7; golang-jwt v5.4.0 + own JWKS cache; push reads `TRIBUTARY_AUTH__PUSH_TOKEN` | |
| 2026-12-03 | started | Planned | InProgress | /task-2-execute (autonomous) | |
| 2026-12-03 | resumed | InProgress | InProgress | resumed after a paused run; S3 was an operating-file commit (skills), so product slices continue at S4 | |
| 2026-12-03 | completed | InProgress | Done | /task-3-complete: thirteen commits, verify green, dialectic encoded in `accounts.mdc`, `zeroauthy.mdc`, `local-stack.mdc`, new `jwt.mdc` | |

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

**Date:** 2026-12-03
**Codebase snapshot:** `851796e` (main after PR #10) on branch `T34-token-validation`, opened from `main`. F04 is merged (PR #9).
**Feature:** F05
**Execute model:** large (justified below)
**Behavior change:** yes
**Irreversible:** yes. S7 switches the running server from the dev token to JWT validation. Pause before it.

### Size note

The title is one capability. There are five behavior acceptance bullets. The work spans `internal/auth`, a new `internal/identity`, `internal/server`, `internal/config`, `cmd/tributary`, the dev scripts, one web component and the docs. It is still one path: an authenticated API call. Autonomous mode: no split. The work is cut into nine slices so the paused commit (S7) stays small enough to review.

### Binding choices (later tasks copy only the lines they must obey)

1. **JWT library.** `github.com/golang-jwt/jwt/v5` v5.4.0 checks signatures and claims. Tributary's own `internal/identity` does OIDC discovery and the JWKS cache, using `golang.org/x/time/rate`, which is already in `go.mod`. Rejected: `keyfunc/v3` + `jwkset` (two more modules, a background goroutine, and refresh behavior we would have to verify); `lestrrat-go/jwx/v3` (too large); `coreos/go-oidc/v3` (built for ID tokens). Docs opened this session: https://pkg.go.dev/github.com/golang-jwt/jwt/v5. Parser options were checked in the v5.3.1 source: `WithValidMethods`, `WithIssuer`, `WithAudience` (accepts a string or an array and requires `aud`), `WithLeeway`, `WithExpirationRequired` and `WithTimeFunc`. `nbf` is checked whenever it is present.
2. **Permission claim rule.** Source: zeroauthy `docs/rbac.md`, opened this session. It says M2M scopes come from client grants and never from user assignments, and that the non-RFC dialects keep `gty`. Rule: if the token has `gty == "client-credentials"`, read permissions from the space-separated `scope`. Otherwise read them from the `permissions` array and ignore `scope`. Drop strings outside the closed set. A missing claim gives an identity with no permissions, which means 403, never 500. The API must use `token_dialect: access_token_authz` (the `rfc9068_*` dialects omit `gty`).
3. **Route → permission map.** `GET /healthz`, `GET /readyz` → public. `chat:use`: `GET /v1/whoami`, `GET /v1/runtime`, `POST /v1/chat`, `GET /v1/conversations`, `GET|PATCH|DELETE /v1/conversations/{id}`, `GET|POST /v1/search`, `GET /v1/documents/{id}`, `GET /v1/documents/{id}/content`, `POST /v1/expand`, `GET /v1/facets`. `ingest:write`: `PUT|DELETE /v1/documents`, `POST /v1/providers/{provider}/reconcile`, `GET /v1/ingest/runs/{id}`. `mcp:read`: `POST /mcp`. Later tasks add rows. They never leave a route without a permission.
4. **Route helper.** `(*server.Server).Handle(pattern string, perm auth.Permission, h http.Handler)` is the only way to register a protected route. `HandlePublic(pattern, h)` is the only open path. `Routes()` lists `{Pattern, Permission, Public}`. A golden map test in `cmd/tributary/routes_test.go` must list every route.
5. **Error shapes.** No token or an invalid one → 401 `{"error":"unauthorized","message":"missing or invalid token"}` with `WWW-Authenticate: Bearer` (unchanged). A valid token without the permission → 403 `{"error":"forbidden","message":"token lacks the required permission"}`. Keys cannot be loaded and no cached key matches → 503 `{"error":"auth_unavailable","message":"token validation is unavailable"}` (fail closed, and no 401, so a future SPA does not loop on re-login).
6. **Config.** A new non-secret YAML section `identity` holds `issuer`, `audience`, `jwks_cache_ttl` (default `10m`, 1m–24h), `leeway` (default `30s`, 0–5m) and `ca_file` (default empty). Env names: `TRIBUTARY_IDENTITY__<KEY>`. `auth` stays an env-only secret namespace. `issuer` must be an absolute `https` URL and must match discovery byte for byte. `issuer` and `audience` are set together or both left empty. `serve` refuses to start without them. `TRIBUTARY_AUTH__DEV_TOKEN` now fails `config.Load` with a named message.
7. **Push token.** `tributary push` sends a ready bearer token from `TRIBUTARY_AUTH__PUSH_TOKEN`. It does not run client credentials itself, so no client secret goes into the CLI env. The operator mints an `ingest:write` token, and the docs show the `curl`. M2M tokens last long enough for one push.
8. **Dev token.** It survives only as `internal/auth/authtest` (`authtest.Token`, `authtest.DevToken`), a regular package that `_test.go` files import. A depguard rule in `.golangci.yml` stops any non-test file from importing it. `auth.NewDevToken` is deleted in S7.
9. **Web UI before browser sign-in (T36).** The existing **Access token** field stays, and the `dev` autofill is removed. Locally, the operator pastes an access token carrying `chat:use`. The docs page shows how to mint one from an M2M application granted `chat:use`. Conversations are then owned by that client's `sub` (`<client_id>@clients`). T36 replaces the field with PKCE sign-in.
10. **`identity.Provider`.** T34 ships `identity.Validator`, which implements `auth.Authenticator`. No Provider interface with stubbed methods yet (go.mdc says consumers declare small interfaces, and Karpathy says no speculation). The first task that adds a Management API method (T35 quota overrides) introduces `identity.Provider` with the methods it implements. ADR 0019 still describes the target boundary.

### Stub fixes (intent and decisions win)

- Requirement 1 (Provider with stubbed methods) is replaced by binding choice 10.
- Requirement 6 (accounts.mdc inv. 4 "dev_mode + loopback exception"): accounts.mdc already says "How the web UI authenticates before web sign-in exists is written in that task's plan, not a dev-token exception". Resolved by binding choices 8 and 9. No loopback exception.
- Requirement 5: push uses a ready token (binding choice 7).
- Requirement 4: search, content and facets go to `chat:use`, as confirmed.

### Context for executor

**Goal.** Every non-health route needs a bearer access token issued by the configured Auth0-compatible issuer: RS256 via discovered JWKS, exact `iss`, `aud` containing the configured audience, `exp` required, `nbf` honored, with leeway. Every route also needs the one permission declared when it was registered. M2M tokens (`mcp:read`, `ingest:write`) unlock MCP and ingest. The running server no longer accepts a dev token. Tests use `authtest`. The request context carries `auth.Identity{Subject, Name, Permissions}`, which T35 uses for metering. Conversation ownership already reads `Identity.Subject` (`internal/api/conversations.go`, `chat.go`), so no change is needed there.

**Key files today**
- `internal/auth/auth.go`: `Identity{Subject, Name}`, `Middleware` interface (`Wrap`), `IdentityFromContext`, `NewDevToken` (constant-time bearer compare, 401 body). `internal/auth/auth_test.go`: `TestDevToken` (package `auth`).
- `internal/server/server.go`: `Options.Auth auth.Middleware`, `Handle(pattern, h)`, `HandlePublic`, which has no callers. `/healthz` and `/readyz` sit directly on the mux. `whoami` is registered via `Handle`. `Patterns()`. Errors go through `writeError`/`writeJSON`.
- Route registration call sites: `internal/ingest/handler.go:42-45`, `internal/api/register.go:41-46`, `internal/api/chat.go:64-68`, `internal/api/runtime.go:19-24` (takes an inline `interface{ Handle(pattern string, h http.Handler) }`, so update that interface too), `internal/mcp/server.go:66`, `internal/server/server.go:68`.
- `cmd/tributary/serve.go`: `buildServer(cfg, handler, st, checks)` builds `auth.NewDevToken(cfg.DevToken)`. `cmd/tributary/main.go` `serve()` loads config, builds ready checks, calls `buildServer`, then `Run`.
- `cmd/tributary/push.go`: reads `cfg.DevToken` (lines 45, 72).
- `internal/config/config.go`: `Config.DevToken`; env `TRIBUTARY_AUTH__DEV_TOKEN` (line 287); `secretSections{"db","auth"}`; `allowed`, `envKeys`, `defaults`; `load*` helpers return `config: invalid <key>`.
- Test call sites of `auth.NewDevToken` (all switch to `authtest.DevToken` in S2): `internal/api/{runtime_test,openapi_test,conversations_test(2),chat_test,search_test(2),documents_test}.go`, `internal/api/{chat_integration_test,f02_proof_integration_test,search_integration_test}.go` (build tag `integration`), `internal/mcp/http_test.go`, `internal/mcp/mcp_integration_test.go` (integration), `internal/server/server_test.go`, `internal/ingest/handler_test.go`. `cmd/tributary/serve_test.go` sets `cfg.DevToken` (lines 70, 86, 117).
- Dev stack: `deploy/compose/compose.dev.yaml` (sets `TRIBUTARY_AUTH__DEV_TOKEN: dev`), `scripts/dev-up.sh` (exports the dev token, curls `/readyz` with it, runs `make samples-push`, prints `Token: dev`), `Makefile` `samples-push` (checks `TRIBUTARY_AUTH__DEV_TOKEN`), `.env.local.example`, `tributary.dev.yaml` line 2 comment, `tributary.example.yaml` line 5 comment.
- Web: `web/src/components/TokenField.vue` (autofills `dev` through `web/src/lib/dev-token.ts`), `web/src/components/TokenField.test.ts`, `web/src/lib/dev-token.test.ts`. Other web tests that use the string `'Bearer dev'` are just token values. Leave them.
- Docs that mention the dev token: `README.md` (64, 71, 77), `docs/src/content/docs/getting-started.md` (38, 41, 43, 55), `reference/configuration.md` (138, 155, 166), `reference/cli.md` (13, 71), `reference/mcp.md` (8, 74), `reference/ingest-api.md` (6), `reference/search-api.md` (6), `reference/sse.md` (10), `self-hosting/auth.md` (placeholder), ADR `decisions/0006-development-token.md`. `internal/api/f03_proof_test.go` requires the phrase `Access token` in getting started. Keep it.

**Invariants**
- accounts.mdc: every non-health route declares exactly one permission through the helper. Permissions are the closed set. RS256 via cached JWKS (refetch on unknown `kid`), `iss`, `aud`, `exp`, `nbf`. Auth changes pause for a human yes.
- zeroauthy.mdc: issuer must equal discovery `issuer` byte for byte. Take `jwks_uri` from discovery. RS256 only. `aud` may be a string or an array. Unknown `kid` → refresh once, rate-limited, keeping the old set on failure. A missing permissions claim is 403, not 500. HTTPS with a configured CA file, never `InsecureSkipVerify`. Unit tests sign with local RSA keys served by `httptest`.
- security.mdc: validate the token at the boundary. One error shape per surface. Credentials never reach logs.
- go.mdc: table-driven tests, `t.Context()`, no network beyond `httptest`. Only `internal/config` reads env. `ctx` comes first. slog JSON with `component`. Never log tokens.
- local-stack.mdc: agents never start, stop or reconfigure the auth server (its own Compose project). Operator wiring goes in gitignored `deploy/compose/compose.override.yaml`.
- Never `git add -A`. Stage named paths.

### Steps

**S1: auth core: permissions, authenticator, middleware (additive).**

1. Write `internal/auth/require_test.go` (`package auth_test`) before any production change. Use a local fake `Authenticator`: a map from token to `auth.Identity`, an error for unknown tokens, and a token `"down"` that returns `auth.ErrUnavailable`. Table cases for `auth.Require(fake, auth.ChatUse, "GET /x", logger, next)`:
   - no header → 401 with the body above, `WWW-Authenticate: Bearer`, next not called
   - `Basic x`, `Bearer`, `Bearer ` and `Bearer a b` → 401
   - a token longer than 8192 bytes → 401, and the fake is not called
   - unknown token → 401
   - `down` → 503 `{"error":"auth_unavailable","message":"token validation is unavailable"}` with no `WWW-Authenticate`
   - a token whose identity lacks `chat:use` → 403 `{"error":"forbidden","message":"token lacks the required permission"}`
   - a token with `chat:use` → next runs, and `auth.IdentityFromContext` returns the subject and permissions
   - lowercase `bearer` → accepted
   
   Log assertions use a JSON handler into a buffer: one line per request with `component=auth`, `msg=auth` and `outcome` ∈ `ok|invalid_token|forbidden|unavailable`, plus `route`. `subject` and `permission` appear on `ok` and `forbidden`. `reason` appears on `invalid_token`, taken from `*auth.TokenError` when there is one, else `missing`/`malformed`. No line contains the token text (use a canary token). Also add `TestPermission`: `Valid()` is true for each of the five and false for `""` and `"chat:write"`. `auth.All` is sorted and has five entries. `Identity.Has` works. `Require` panics on an invalid permission. → verify: `go test ./internal/auth/ -run 'TestRequire|TestPermission' -count=1` fails to compile on the missing `auth.Require`, `auth.Permission` and related symbols.
2. In `internal/auth/auth.go`, add the following and keep `Middleware`, `NewDevToken` and `TestDevToken` unchanged for now:
   - `type Permission string` with constants `AdminManage`, `ChatUse`, `IngestWrite`, `MCPRead`, `ResearchRun`
   - `var All = []Permission{...}`, sorted
   - `func (p Permission) Valid() bool`
   - `Identity.Permissions []Permission` and `func (id Identity) Has(p Permission) bool`
   - `type Authenticator interface { Authenticate(ctx context.Context, token string) (Identity, error) }`
   - `var ErrInvalidToken`, `var ErrUnavailable`
   - `type TokenError struct{ Reason string }`, where `Error()` returns `"invalid token: "+Reason` and `Is(target)` is true for `ErrInvalidToken`
   - `func Require(a Authenticator, perm Permission, route string, log *slog.Logger, next http.Handler) http.Handler`, which panics when `!perm.Valid()`. Bearer parsing reuses the existing rules: case-insensitive scheme, non-empty token, no spaces, and a new length cap of `maxTokenBytes = 8192`.
   
   `ok`, `invalid_token` and `forbidden` log at Info. `unavailable` logs at Warn with `operation=authenticate` and `error_class=unavailable`. → verify: the S1 tests pass, and `make verify` is green.

**S2: route helper with permissions, route map test, authtest.**

3. Create `internal/auth/authtest/authtest.go` with package comment `// Package authtest provides fixed-token authenticators for tests. Only _test.go files import it.` It holds `func Token(token string, perms ...auth.Permission) auth.Authenticator` (constant-time sha256 compare, as in today's `devToken.valid`; an empty configured token rejects everything; the identity is `{Subject:"dev", Name:"Development", Permissions: a sorted copy of perms}`; a mismatch returns `auth.ErrInvalidToken`) and `func DevToken(token string) auth.Authenticator { return Token(token, auth.All...) }`. Add `authtest_test.go`: match, wrong, empty configured, and returned permissions. In `.golangci.yml` under `linters`, add `depguard` to `enable` and under `settings` add:
   ```yaml
   depguard:
     rules:
       authtest:
         files: ["!$test"]
         deny:
           - pkg: github.com/commoddity/tributary/internal/auth/authtest
             desc: fixed-token authentication is for tests only
   ```
   (Syntax checked this session at https://golangci-lint.run/docs/linters/configuration/#depguard. The default list-mode `original` with an empty allow list permits everything else.) → verify: `golangci-lint config verify` passes. Temporarily add `_ "github.com/commoddity/tributary/internal/auth/authtest"` to `cmd/tributary/serve.go`, run `make lint`, and confirm it fails with the depguard message. Revert. `make lint` is green.
4. Write the failing tests:
   - `cmd/tributary/routes_test.go`. Define `wantRoutes map[string]string`, which is binding choice 3 with exactly 20 entries; `"public"` marks the two health routes. Add `checkRoutePermissions(routes []server.Route, want map[string]string) error`. It errors when a route is missing from `want`, when a `want` entry is never registered, when a permission differs, or when a route is neither public nor holds a valid permission. Add a table test of that helper with fixtures: an extra `Route{Pattern:"GET /fixture"}` with no permission → error; a mismatched permission → error; a public route that is not in `want` → error; an exact match → nil. Add `TestRoutePermissions`: `buildServer(cfg, handler, &store.Store{}, nil, authn)` with `cfg := config.Config{HTTPListen:"127.0.0.1:8080", SearchKeep:12, MCPName:"tributary", MCPInstructions: defaultMCPInstructions, MaxDocuments:1, MaxRequestBytes:1, MaxDocumentBytes:1}`. `authn` is a local `tokenTable` fake that maps `"all"` → `auth.All` and `"without:<perm>"` → `auth.All` minus that permission. Assert `checkRoutePermissions(srv.Routes(), wantRoutes) == nil`. For each non-public route, build a request from the pattern (`{id}` → `1`, `{provider}` → `p`; a body of `{}` for POST, PUT and PATCH). No header → 401 with `WWW-Authenticate: Bearer`. `Bearer without:<perm>` → 403 with the forbidden body. `GET /healthz` without a token → 200.
   - `internal/server/server_test.go`. `Handle` with permission `""` or `"chat:write"` panics. `Routes()` holds `GET /healthz` and `GET /readyz` as `Public` and `GET /v1/whoami` as `chat:use`. `whoami` with `authtest.Token(token)` (no permissions) → 403.
   - `internal/mcp/http_test.go`. `authtest.Token("chat-only", auth.ChatUse)` on `POST /mcp` → 403 and `sc.called == 0`.
   
   → verify: `go test ./cmd/tributary/ ./internal/server/ ./internal/mcp/ -count=1` fails to compile on `server.Route`, `Routes` and the five-argument `buildServer`.
5. Implement:
   - `server.Options.Auth` becomes `auth.Authenticator`. Add `type Route struct{ Pattern string; Permission auth.Permission; Public bool }`.
   - `Handle(pattern string, perm auth.Permission, h http.Handler)` panics when `Auth` is nil, records the route, and mounts `auth.Require(s.opts.Auth, perm, pattern, s.authLog, h)`, where `s.authLog = logx.WithComponent(opts.Handler, "auth")`.
   - `HandlePublic` records `Public: true`. `New` registers `/healthz` and `/readyz` through `HandlePublic` (keep the comment saying why they are open), and `whoami` through `Handle(..., auth.ChatUse, ...)`. Drop the "T34 attaches" comment.
   - `Routes()` returns a copy. `Patterns()` is derived from routes and still used by the OpenAPI test.
   - Update every `srv.Handle` call site with its permission from binding choice 3, including the inline interface in `api.RegisterRuntime` (`Handle(pattern string, perm auth.Permission, h http.Handler)`).
   - Delete the `Middleware` interface and `Wrap`. Turn `auth.NewDevToken(token)` into an `Authenticator` that grants `auth.All`; until S7 only `serve` uses it. Rewrite `TestDevToken` against `Authenticate`.
   - `buildServer(cfg, handler, st, checks, authn auth.Authenticator)`. `main.go` `serve()` passes `auth.NewDevToken(cfg.DevToken)`.
   - Switch every test listed under Key files from `auth.NewDevToken(x)` to `authtest.DevToken(x)`, including the three `integration` files and `mcp_integration_test.go`. `serve_test.go` passes `authtest.DevToken("canary-token")` (or `"dev-token"`) as the fifth argument. Replace `cfg.DevToken` there.
   
   → verify: `go test ./... -count=1` is green. `go vet -tags integration ./cmd/... ./internal/...` compiles the integration files. `make verify` is green.

**S3: JWKS cache and discovery.**

6. `go get github.com/golang-jwt/jwt/v5@v5.4.0` (it is only used from S4; `go mod tidy` keeps it once S4 imports it, so you may defer the `go get` to S4). Write `internal/identity/keys_test.go` (`package identity`) against an `httptest.NewTLSServer`, with its `ts.Client()` injected. The fake serves `/.well-known/openid-configuration` → `{"issuer": ts.URL+"/", "jwks_uri": ts.URL+"/jwks"}` and `/jwks` → a set the test can swap. Request counters sit behind a mutex. RSA keys come from `rsa.GenerateKey(rand.Reader, 2048)`, created once per package through a `sync.OnceValue` helper. Cases:
   - discovery `issuer` differs (missing trailing slash) → error, no keys
   - `jwks_uri` is `http://` → error
   - a JWKS entry with `kty:"EC"`, `use:"enc"`, `alg:"HS256"`, a 1024-bit modulus, or no `kid` is skipped while a valid entry loads
   - a set with zero usable keys → error, and the previous set is kept
   - non-200 → error
   - a body over 1 MiB → error
   - an unknown `kid` refreshes once and then finds a key added to the set
   - 20 unknown-`kid` lookups with `MinRefreshInterval: time.Hour` → exactly one JWKS fetch after the first load
   - the refresh fails (the server returns 500) while the `kid` is cached → the cached key is returned
   - the refresh fails, nothing has ever loaded, and the `kid` is unknown → `errors.Is(err, auth.ErrUnavailable)`
   - refresh rate-limited and `kid` unknown → `*auth.TokenError{Reason:"unknown_key"}`
   - with an injected `Now` past `CacheTTL`, the next lookup refetches and sees a rotated set
   
   Also `client_test.go`: `NewHTTPClient(caFile)` with the PEM of `ts.Certificate()` written to `t.TempDir()` can GET from `ts`. A file with no certificate → error. A missing file → error. `""` → a client that uses the system pool. → verify: `go test ./internal/identity/ -count=1` fails to compile (package missing).
7. Implement `internal/identity/keys.go`:
   - type `keySet` with `mu sync.Mutex`, `jwksURL`, `keys map[string]*rsa.PublicKey`, `loaded bool`, `fetchedAt`, `limiter *rate.Limiter` (`rate.NewLimiter(rate.Every(MinRefreshInterval), 1)`, where `MinRefreshInterval == 0` means `rate.Inf`), and the settings
   - `func (k *keySet) key(ctx, kid string) (*rsa.PublicKey, error)`: under the lock, a fresh hit returns. Otherwise, when `limiter.Allow()`, call `refreshLocked`; on failure log and keep the old set. Then look up again. Not found: if the refresh just failed or nothing has ever loaded, return `auth.ErrUnavailable`; else return `&auth.TokenError{Reason:"unknown_key"}`.
   - `func (k *keySet) refresh(ctx) error` for startup, which bypasses the limiter
   - `refreshLocked`: when `jwksURL` is empty, GET `strings.TrimSuffix(issuer,"/")+"/.well-known/openid-configuration"`, require `doc.Issuer == issuer` and an absolute `https` `jwks_uri`, and store it. Then GET the JWKS. Every GET uses a 10 s context timeout, status 200, and `io.LimitReader(body, 1<<20+1)` (reject when the body is larger).
   - Parse the JWKS: keep entries with `kty=="RSA"`, `use` in {"", "sig"}, `alg` in {"", "RS256"}, a non-empty `kid`, `n`/`e` decoded with `base64.RawURLEncoding`, a modulus of at least 2048 bits, and an exponent between 3 and 2^31-1 that fits in an int. Zero keys → error.
   - Log line: component `identity`, msg `jwks_refresh`, `outcome` success with `keys` count, or error with `error_class` (`discovery`, `issuer_mismatch`, `jwks_fetch`, `jwks_parse`). Never log bodies.
   
   `internal/identity/client.go`: `NewHTTPClient(caFile string) (*http.Client, error)` clones `x509.SystemCertPool()` (a nil pool falls back to `x509.NewCertPool()`), appends the PEM (an error when nothing is added), and sets TLS `MinVersion: tls.VersionTLS12` and `Timeout: 10s`. Never `InsecureSkipVerify`. → verify: `go test ./internal/identity/ -count=1 -race` passes. `make verify` is green.

**S4: token validator.**

8. Write `internal/identity/validator_test.go`. Its helper signs `jwt.MapClaims` with `jwt.SigningMethodRS256` and header `kid`, against the S3 fake issuer, with `Settings{Issuer: ts.URL+"/", Audience: "https://api.example.test", Leeway: 30*time.Second, CacheTTL: 10*time.Minute, MinRefreshInterval: 0, Client: ts.Client(), Now: fixed}`. Table cases and expected results:
   - user token `permissions:["chat:use","bogus"]` → `Identity{Subject, Permissions:[chat:use]}`
   - bad signature (another key, same `kid`) → `TokenError` `bad_signature`
   - `kid` unknown at first, then added to the served set → success
   - rotated set (old `kid` removed) → a token on the old `kid` gets `unknown_key`
   - `alg:none` (`jwt.SigningMethodNone` with `jwt.UnsafeAllowNoneSignatureType`) → `bad_alg`
   - HS256 signed with the public key's PEM bytes as the secret → `bad_alg`
   - wrong `iss` → `bad_issuer`
   - wrong `aud` → `bad_audience`
   - `aud` array that includes the audience → success
   - `aud` array that does not → `bad_audience`
   - missing `aud` → `bad_audience`
   - `exp` 10 s in the past (inside leeway) → success
   - `exp` 1 min in the past → `expired`
   - missing `exp` → `expired`
   - `nbf` 1 min ahead → `not_yet_valid`
   - missing `sub` → `missing_subject`
   - user token with `scope:"chat:use"` and no `permissions` → success with no permissions
   - M2M `gty:"client-credentials"`, `scope:"mcp:read ingest:write"`, no `permissions` → `[ingest:write, mcp:read]`
   - M2M with `permissions:["chat:use"]` and `scope:"mcp:read"` → `[mcp:read]`
   - an 8193-byte token → `malformed`
   - `"not.a.jwt"` → `malformed`
   - JWKS server down with no cache → `errors.Is(err, auth.ErrUnavailable)`
   - JWKS server down after a good load → success for the cached `kid`
   
   Every error case also asserts `errors.Is(err, auth.ErrInvalidToken)` except the unavailable one. → verify: `go test ./internal/identity/ -run TestValidator -count=1` fails to compile on `identity.New` and `Authenticate`.
9. Implement `internal/identity/validator.go`. Package comment: `// Package identity validates access tokens from an Auth0-compatible issuer.` Add:
   - `type Settings struct{ Issuer, Audience string; CacheTTL, Leeway, MinRefreshInterval time.Duration; Client *http.Client; Now func() time.Time; Log *slog.Logger }`
   - `func New(s Settings) (*Validator, error)`, which errors on an empty issuer or audience or a nil client, and defaults `Now` to `time.Now` and `Log` to a discard logger
   - `func (v *Validator) Refresh(ctx) error` (startup load)
   - `func (v *Validator) Authenticate(ctx, token string) (auth.Identity, error)`
   
   `Authenticate`:
   - Reject a token over 8192 bytes as `malformed`.
   - Parser: `jwt.NewParser(jwt.WithValidMethods([]string{"RS256"}), jwt.WithIssuer(iss), jwt.WithAudience(aud), jwt.WithLeeway(l), jwt.WithExpirationRequired(), jwt.WithTimeFunc(v.now))`.
   - Claims struct: `jwt.RegisteredClaims` plus `Permissions []string \`json:"permissions"\``, `Scope string \`json:"scope"\``, `GrantType string \`json:"gty"\``.
   - The keyfunc reads the header `kid` (a missing or non-string `kid` → `unknown_key`) and calls `keySet.key`. Store any key error in a closure variable `keyErr`, and after `ParseWithClaims` check `keyErr` first: return `auth.ErrUnavailable` or the `TokenError` as is.
   - Map the other errors with `errors.Is` to fixed reasons: `jwt.ErrTokenMalformed` → `malformed`; `jwt.ErrTokenSignatureInvalid` → `bad_signature`; `jwt.ErrTokenUnverifiable` (alg not allowed) → `bad_alg`; `ErrTokenExpired` or `ErrTokenRequiredClaimMissing` on `exp` → `expired`; `ErrTokenNotValidYet` → `not_yet_valid`; `ErrTokenInvalidIssuer` → `bad_issuer`; `ErrTokenInvalidAudience` or a missing `aud` → `bad_audience`; anything else → `invalid`. Check the expected reason per case in the test, and adjust the mapping order until every case gets its reason.
   - Require a non-empty `sub`.
   - Permissions follow binding choice 2, sorted.
   - Never put token text into an error.
   
   → verify: `go test ./internal/identity/ -count=1 -race` passes. `make verify` is green, and `go.mod` lists `github.com/golang-jwt/jwt/v5 v5.4.0`.

**S5: identity settings.**

10. Add cases to `internal/config/config_test.go` first:
    - defaults: issuer and audience empty, `IdentityJWKSCacheTTL == 10*time.Minute`, `IdentityLeeway == 30*time.Second`, `IdentityCAFile == ""`
    - YAML `identity: {issuer: https://auth.example.test/, audience: https://api.example.test}` loads
    - env `TRIBUTARY_IDENTITY__ISSUER` overrides
    - each of these fails with `config: invalid identity.issuer` and the message does not contain the value: issuer `http://auth.example.test/`, `https://user@auth.example.test/`, `https://auth.example.test/?a=b`, `not a url`, or audience set with issuer empty
    - issuer set with audience empty → `config: invalid identity.audience`
    - `jwks_cache_ttl` `30s` or `25h` → invalid
    - `leeway` `-1s` or `6m` → invalid
    
    → verify: `go test ./internal/config/ -count=1` fails (unknown key `identity`, missing fields).
11. In `config.go`:
    - Add `"identity": {"issuer","audience","jwks_cache_ttl","leeway","ca_file"}` to `allowed`, plus five `TRIBUTARY_IDENTITY__*` entries in `envKeys` and defaults (`""`, `""`, `"10m"`, `"30s"`, `""`).
    - Add fields `IdentityIssuer`, `IdentityAudience`, `IdentityJWKSCacheTTL`, `IdentityLeeway`, `IdentityCAFile`.
    - Add `loadIdentity(&cfg, values)`, called after `loadMCP`, with constants `minJWKSCacheTTL = time.Minute`, `maxJWKSCacheTTL = 24*time.Hour`, `maxIdentityLeeway = 5*time.Minute`. Issuer check: `url.Parse` gives scheme `https`, a non-empty `Host`, `User == nil`, empty `RawQuery` and `Fragment`, and no whitespace. Audience: at most 2048 bytes.
    
    Add a commented `identity:` block to `tributary.example.yaml` (keys with their defaults, and a note that `issuer` must match discovery byte for byte, trailing slash included). The example must still load: `TestRun`, `config_test` example case. → verify: `go test ./internal/config/ ./cmd/tributary/ -count=1` passes. `make verify` is green.

**S6: push token.**

12. Change `cmd/tributary/push_test.go` first: replace `t.Setenv("TRIBUTARY_AUTH__DEV_TOKEN", …)` with `TRIBUTARY_AUTH__PUSH_TOKEN`. The empty case expects stderr `tributary: push token is not configured`. → verify: `go test ./cmd/tributary/ -run Push -count=1` fails.
13. config: add a case `"TRIBUTARY_AUTH__PUSH_TOKEN"` → `cfg.PushToken`. `push.go` uses `cfg.PushToken` and the new message. In `Makefile` `samples-push`, check `TRIBUTARY_AUTH__PUSH_TOKEN` with the message `samples-push: export TRIBUTARY_AUTH__PUSH_TOKEN (an access token with ingest:write)`. In `scripts/dev-up.sh`, add `export TRIBUTARY_AUTH__PUSH_TOKEN="${TRIBUTARY_AUTH__PUSH_TOKEN:-$TRIBUTARY_AUTH__DEV_TOKEN}"` right after the dev-token export, so the dev stack keeps working until S7. In the `tributary.example.yaml` header, add `#   TRIBUTARY_AUTH__PUSH_TOKEN bearer token that tributary push sends (ingest:write)`. Add a config_test case. → verify: `go test ./cmd/tributary/ ./internal/config/ -count=1` passes. `make verify` is green.

**S7: PAUSE, then switch the running server to JWT validation.**

14. **Pause.** Before any S7 edit, ask the human for an explicit yes. Say: "S7 makes `serve` validate JWTs from `identity.issuer`/`identity.audience`, and the dev token stops working. Until an operator configures the auth server (API with RBAC and `access_token_authz`, M2M apps for `mcp:read`, `ingest:write` and an interim `chat:use` token), the web UI, MCP clients and `push` against a running server get 401 or 503, and `serve` refuses to start without the identity settings. `git revert` restores the code, but any operator setup and issued tokens remain." Do not continue without yes.
15. Failing tests first:
    - `internal/config/config_test.go`: environ `TRIBUTARY_AUTH__DEV_TOKEN=x` → error exactly `config: TRIBUTARY_AUTH__DEV_TOKEN is not supported; configure identity.issuer and identity.audience` (replace the case at line ~206).
    - `cmd/tributary/serve_test.go`: `TestNewAuthenticator`, a table over `newAuthenticator(cfg config.Config, log *slog.Logger) (*identity.Validator, error)`: empty issuer → error `identity.issuer is not configured`; `IdentityCAFile` pointing at a non-PEM temp file → error containing `identity.ca_file`; valid settings with no CA file → non-nil validator.
    - `cmd/tributary/main_test.go`: `run([]string{"serve","--config", writeConfig(t)})` with no identity env → exit 1, stderr `tributary: identity.issuer is not configured`. This must return without listening. Add it after `newAuthenticator` exists, because the current serve would block.
    
    → verify: the config case fails, and `go test ./cmd/tributary/ -run TestNewAuthenticator` fails to compile.
16. Implement:
    - In `cmd/tributary/serve.go`, add `newAuthenticator`. It errors when `IdentityIssuer` or `IdentityAudience` is empty, builds `identity.NewHTTPClient(cfg.IdentityCAFile)` (wrapping the error as `identity.ca_file: %w`), and calls `identity.New(identity.Settings{Issuer, Audience, CacheTTL: cfg.IdentityJWKSCacheTTL, Leeway: cfg.IdentityLeeway, MinRefreshInterval: jwksMinRefresh, Client, Log: log})` with `const jwksMinRefresh = 30 * time.Second`.
    - In `main.go` `serve()`, after config load, call `newAuthenticator`. On error, print `tributary: <err>` and return 1. Call `v.Refresh(ctx)`; a failure is only logged (the identity component already logs it) and serving continues. Pass `v` to `buildServer`.
    - Delete `NewDevToken`, `devToken` and `devIdentity` from `internal/auth/auth.go`, and `TestDevToken` from `auth_test.go` (delete the file if it is empty; `authtest_test.go` covers the behavior).
    - In config, remove `DevToken` and make `TRIBUTARY_AUTH__DEV_TOKEN` return the error above.
    - Dev stack:
      - `deploy/compose/compose.dev.yaml`: remove `TRIBUTARY_AUTH__DEV_TOKEN` and add `TRIBUTARY_IDENTITY__ISSUER: ${TRIBUTARY_IDENTITY__ISSUER:-}`, `TRIBUTARY_IDENTITY__AUDIENCE: ${TRIBUTARY_IDENTITY__AUDIENCE:-}`, `TRIBUTARY_IDENTITY__CA_FILE: ${TRIBUTARY_IDENTITY__CA_FILE:-}`. Header comment: the fake embedder stays here, and identity values come from `.env.local`.
      - `scripts/dev-up.sh`: remove the dev-token export and the push-token fallback. Add `-f deploy/compose/compose.override.yaml` to `COMPOSE` when that file exists (it carries CA mounts and `extra_hosts` for the auth host). Curl `/readyz` without an `Authorization` header. On readiness failure, print `"${COMPOSE[@]}" logs --tail 20 tributary` and a hint naming `identity.issuer`, `identity.audience` and the docs page `self-hosting/auth`. Run `make samples-push` only when `TRIBUTARY_AUTH__PUSH_TOKEN` is non-empty, else print `→ samples-push skipped (set TRIBUTARY_AUTH__PUSH_TOKEN to an ingest:write token)`. Banner: replace `Token: dev` with `Token: paste an access token with chat:use into Access token (docs: self-hosting/auth)`.
      - `.env.local.example`: add commented `TRIBUTARY_IDENTITY__ISSUER=`, `TRIBUTARY_IDENTITY__AUDIENCE=`, `TRIBUTARY_IDENTITY__CA_FILE=` and `TRIBUTARY_AUTH__PUSH_TOKEN=` with one-line comments.
      - `tributary.dev.yaml` line 2: the secrets comment names `TRIBUTARY_DB__URL` and `TRIBUTARY_AUTH__PUSH_TOKEN`.
      - `tributary.example.yaml`: delete the `TRIBUTARY_AUTH__DEV_TOKEN` comment line.
    
    → verify: the S7 tests pass. `go test ./... -count=1` and `go vet -tags integration ./cmd/... ./internal/...` are clean. `rg -n "NewDevToken|DevToken\b|AUTH__DEV_TOKEN" --glob '!planning/**' --glob '!docs/**' --glob '!README.md' .` finds only the config refusal and its test. `make verify` is green.

**S8: web token field without the dev autofill.**

17. Rewrite `web/src/components/TokenField.test.ts` first. On `127.0.0.1` an empty store stays empty. A stored token is kept. Typing into the field calls `setToken`. Help text contains `chat:use`. → verify: `cd web && yarn test TokenField` fails (it still autofills `dev`).
18. In `TokenField.vue`, remove the `onMounted` autofill and the import. Help text: `Paste an access token with chat:use. Empty clears it.` Delete `web/src/lib/dev-token.ts` and `web/src/lib/dev-token.test.ts` (now unused). → verify: `cd web && yarn test` passes and `make verify` is green.

**S9: docs and OpenAPI.**

19. Docs:
    - Rewrite `docs/src/content/docs/self-hosting/auth.md` (keep the title; drop the "Status: planned" line). It covers:
      - the auth server runs in its own Compose project (zeroauthy, or Auth0, using HTTPS)
      - create an API whose identifier is `identity.audience`: RS256, RBAC on, `token_dialect: access_token_authz`, the five permissions, and roles `reader` (chat), `researcher` (chat and research) and `admin` (all)
      - M2M applications: an MCP client granted `mcp:read`, an ingest connector granted `ingest:write`, and a local web token app granted `chat:use` until browser sign-in exists
      - minting a token: `curl -s https://<issuer-host>/oauth/token -H 'content-type: application/json' -d '{"grant_type":"client_credentials","client_id":"…","client_secret":"…","audience":"<identity.audience>"}'` with placeholders only
      - Tributary settings: `identity.issuer` exactly as in discovery, trailing slash included; `identity.audience`; `identity.ca_file` (container path, mounted through `deploy/compose/compose.override.yaml` together with `extra_hosts` so the container resolves the issuer host); `TRIBUTARY_AUTH__PUSH_TOKEN` for `push`
      - pasting the `chat:use` token into **Access token**
      - status codes: 401, 403 and 503 `auth_unavailable`
      - the permission claim rule (user tokens read `permissions`; client-credentials tokens read `scope`)
      - the dev token is gone, and `TRIBUTARY_AUTH__DEV_TOKEN` fails startup
      - secrets stay in env
    - `reference/configuration.md`: add a `## Identity` table (five keys, defaults, env names) and validation sentences matching the S5 errors. In Secrets, drop the dev-token row, add `TRIBUTARY_AUTH__PUSH_TOKEN`, and add a sentence about the `TRIBUTARY_AUTH__DEV_TOKEN` startup error. In the routes table, add a Permission column with binding choice 3, and change the `whoami` and `/mcp` cells (no "dev token").
    - Replace the dev-token sentences in `reference/cli.md` (13: serve example with identity env; 71: push token), `reference/mcp.md` (8, 74: M2M token with `mcp:read`, 403 when it is missing), `reference/ingest-api.md` (6: `ingest:write`), `reference/search-api.md` (6: `chat:use`) and `reference/sse.md` (10: `chat:use`).
    - `getting-started.md` 38, 41, 43, 55: identity env and the `chat:use` token. Keep the phrase `Access token`.
    - README 64, 71, 77. Keep it short and link the auth page. No feature or task ids.
    - ADR 0006: add a final Consequences sentence: `Superseded by [ADR 0019](/tributary/decisions/0019-identity/): the running server validates access tokens and the development token exists only in tests.`
    
    OpenAPI `openapi/tributary.yaml`: every operation that lists `"401"` also gets `"403": {description: Token lacks the route's permission., content: application/json schema Error}`. → verify: `make docs` builds. `go test ./internal/api/ -count=1` (OpenAPI route check, F03/F04 docs proofs) passes. `rg -n -i "dev token|development token|DEV_TOKEN" docs/src README.md` finds only ADR 0006 and the auth page's removal sentence. `make verify` is green.

### Tests to add
- `internal/auth/require_test.go`: the 401/403/503/ok table, header parsing, length cap, logs without the token, `Permission.Valid`, `All`, `Has`, and the panic on an invalid permission.
- `internal/auth/authtest/authtest_test.go`: match, mismatch, empty configured token, permissions.
- `internal/server/server_test.go`: the `Handle` panic, `Routes()`, `whoami` 403.
- `cmd/tributary/routes_test.go`: the golden route→permission map, the `checkRoutePermissions` fixtures (an undeclared fixture route fails), and 401/403 probes on every protected route.
- `internal/mcp/http_test.go`: `POST /mcp` 403 with a `chat:use`-only token, no tool called.
- `internal/identity/keys_test.go`, `client_test.go`, `validator_test.go`: every case in S3 and S4, including the refresh rate limit (counted fetches), rotation, fail closed and cached-on-failure.
- `internal/config/config_test.go`: identity keys and errors, `PUSH_TOKEN`, the dev-token refusal.
- `cmd/tributary/serve_test.go` / `main_test.go`: `newAuthenticator` table; `serve` exits 1 without identity settings.
- `cmd/tributary/push_test.go`: the push token variable.
- `web/src/components/TokenField.test.ts`: no autofill.

### Commit subjects
1. `F05 T34 S1 Add permissions and a bearer middleware behind an authenticator.`
2. `F05 T34 S2 Register every route with its required permission.`
3. `F05 T34 S3 Add the discovered JWKS cache with rate-limited refresh.`
4. `F05 T34 S4 Validate RS256 access tokens and read their permissions.`
5. `F05 T34 S5 Add the identity issuer and audience settings.`
6. `F05 T34 S6 Send the push token from its own variable.`
7. `F05 T34 S7 Authenticate the running server with access tokens instead of the dev token.`
8. `F05 T34 S8 Stop autofilling the dev token in the web app.`
9. `F05 T34 S9 Document access tokens, permissions and the local auth setup.`

### Verify commands
- `make verify` (lint with the depguard rule, `go test`, web test, web build, build)
- `go vet -tags integration ./cmd/... ./internal/...` (compiles the integration-tagged files touched in S2/S7)
- `go test -race ./internal/identity/ ./internal/auth/... -count=1`
- `make docs` (S9)
- Optional, if the local DB is up: `make test-integration` (the integration files only changed their authenticator)

### Risks / pitfalls
- **A route ships without a permission.** The `Handle` signature forces a declaration, and the golden map in `routes_test.go` fails on any new or unlisted route. Never register on the mux directly.
- **`scope` must never grant users anything.** Only `gty == "client-credentials"` reads `scope`. A test proves a user token with `scope: chat:use` gets no permissions.
- **JWKS refresh storm.** All refreshes go through one limiter under the mutex. The count test pins it. Startup `Refresh` bypasses the limiter once.
- **jwt error wrapping.** Keyfunc errors come back inside `ErrTokenUnverifiable`. Use the `keyErr` closure variable instead of relying on `errors.Is` through the jwt error.
- **The existing serve blocks.** Never write a test that runs `serve` with valid settings. The `main_test` case must fail before listening.
- **Integration-tagged files** do not compile in `go test ./...`. Run `go vet -tags integration` after S2 and S7.
- **Issuer trailing slash.** Discovery must match byte for byte. Test the mismatch case, and put the slash in the docs.
- **RSA key generation is slow.** Generate keys once per package (`sync.OnceValue`), not per case.
- **The auth server is not ours.** Never start, stop or configure it, and never call a real issuer from a test. Manual checks against it belong to the operator (Manual test).
- **`HandlePublic` is the open door.** Only `/healthz` and `/readyz` use it, and the golden map pins that.

### Pause points
- **S7 (step 14):** switching the running server from the dev token to JWT validation, and making `TRIBUTARY_AUTH__DEV_TOKEN` fatal. Risk: the web UI, MCP and `push` are locked out, and `serve` will not start, until the operator configures the auth server and identity settings. `git revert` restores the code but not the operator's auth-server setup or the tokens already issued. Wait for an explicit human yes.
- Anything that needs the live local auth server (discovery against a real issuer, minting M2M tokens) is an operator step. The auth server runs in its own Compose project, and agents never start, stop or reconfigure it.

### Out of scope
- Browser PKCE sign-in and removing the **Access token** field (T36).
- The Management API client, `identity.Provider` management methods, quota overrides, the usage ledger and limits (T35, T37).
- MCP OAuth (Protected Resource Metadata, dynamic client registration), which is deferred.
- `push` running client credentials itself.
- An `/readyz` check for the identity provider.
- Changing `whoami`'s response shape (it still returns `subject` and `name`, and `name` is empty for JWTs).

### Close-out notes for /task-3-complete (rules edits belong there)
- `zeroauthy.mdc`: replace the candidates line with the choice (golang-jwt v5.4.0 plus Tributary's own JWKS cache). Mark the M2M `permissions` question resolved: client-credentials tokens read `scope`.
- `accounts.mdc`: rewrite "Dev token until F05…" in the present tense (the dev token exists only in `internal/auth/authtest`; depguard enforces it) if close-out rules allow before T38.
- `local-stack.mdc` "Operator sample load": `TRIBUTARY_AUTH__DEV_TOKEN unset` → `TRIBUTARY_AUTH__PUSH_TOKEN unset`, and serve needs the identity settings.
- `yaml.mdc`: still true (`identity` is non-secret, `auth` stays env-only). No edit.

### Execute model recommendation
- large. Rationale: this is the security boundary. A wrong claim rule, a missing `exp` requirement or a route left out of the map ships an auth bypass. The nine slices also cross config, server, CLI, scripts and web, with one human pause.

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

Progress on `T34-token-validation`: all nine plan slices (S1–S11) are landed. S3 was an
operating-file commit (skills) recorded by the human, so product slices run S1, S2, S4–S11.

- `make verify` green at `90ae326`: golangci-lint 0 issues, `go test ./cmd/... ./internal/...`
  ok on every package, web 165 tests pass across 31 files, web build ok,
  `go build ./cmd/... ./internal/...` ok.
- `go vet -tags integration ./cmd/... ./internal/...` clean after S10 (the integration-tagged
  files only changed their authenticator).
- `make docs` builds 53 pages.
- `golangci-lint config verify` passes. The depguard rule was proven to bite: adding
  `_ "github.com/commoddity/tributary/internal/auth/authtest"` to `cmd/tributary/serve.go`
  fails lint with `fixed-token authentication is for tests only`, then reverted.
- Regression proofs (each reverted after it failed): `POST /mcp` set to `auth.ChatUse` fails
  `TestHTTPForbidden` (400, not 403); dropping the JWKS size limit fails the oversized-body
  case with a JSON parse error instead of the size message; allowing `HS256` fails the
  algorithm case in `TestValidator`.
- Security checklist: no secrets committed; the token never reaches a log line (canary
  assertions in `require_test.go` and `server_test.go`); every non-health route declares
  exactly one permission and `cmd/tributary/routes_test.go` fails on any new or unlisted
  route; `golang-jwt/jwt/v5 v5.4.0` is a named dependency with its own spoke (`.cursor/rules/jwt.mdc`)
  and a Docs URL opened this session; the S10 auth switch paused for the human's yes, which
  was given before the slice started.
- `go mod tidy` cannot complete in this environment: it walks the tree and hits the
  operator's `deploy/compose/data/postgres` bind mount (mode 0700, owned by `postgres`),
  which agents must not touch. `go build`, `go mod verify` and `make verify` are green with
  the require moved to the direct block by hand.

Close-out re-ran the gate at `082b017`: `make verify` green (golangci-lint 0 issues, every
package ok, web 165 tests in 31 files, web build ok, `go build ./cmd/... ./internal/...` ok).
- Definition of Done: every item checked. Security checklist applied for an auth change.
  Observability: the auth path logs `auth` lines with `outcome` in
  `ok|invalid_token|forbidden|unavailable`, route, subject and permission, and the identity
  path logs `jwks_refresh` with a key count or an `error_class`; no token text in any line.
- `go test -race ./internal/identity/ ./internal/auth/...` green.

## Files Modified

- `internal/auth/auth.go`, `auth_test.go`, `require_test.go`, `authtest/authtest.go`, `authtest/authtest_test.go`
- `internal/identity/keys.go`, `client.go`, `validator.go` and their tests (new package)
- `internal/server/server.go`, `server_test.go` (route helper, `Route`, `Routes`, `Handle` permission)
- `internal/api/register.go`, `runtime.go`, `chat.go`; `internal/ingest/handler.go`; `internal/mcp/server.go`
- `internal/config/config.go`, `config_test.go` (identity section, push token, dev-token refusal)
- `cmd/tributary/serve.go`, `main.go`, `routes_test.go`, `auth_test.go`, `serve_test.go`, `push.go`, `push_test.go`
- `go.mod`, `go.sum` (golang-jwt v5.4.0)
- `.golangci.yml` (depguard), `.cursor/rules/jwt.mdc` (new), `general.mdc`, `accounts.mdc`, `zeroauthy.mdc`, `local-stack.mdc`
- `deploy/compose/compose.dev.yaml`, `scripts/dev-up.sh`, `.env.local.example`, `tributary.dev.yaml`, `tributary.example.yaml`, `Makefile`
- `web/src/components/TokenField.vue`, `TokenField.test.ts` (deleted `web/src/lib/dev-token.*`)
- `openapi/tributary.yaml` (403 responses), `README.md`, `docs/src/content/docs/getting-started.md`, `reference/{configuration,cli,mcp,ingest-api,search-api,sse}.md`, `self-hosting/auth.md`, `decisions/{0006,0019}`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F05 T34 S1 Record the token validation plan. | 7a99b87 |
| S2 | F05 T34 S2 Add permissions and a bearer middleware behind an authenticator. | 9fabc05 |
| S3 | F05 T34 S3 Keep phase skills in the current chat. | 3eef7c8 |
| S4 | F05 T34 S4 Add a fixed-token authenticator for tests only. | 7fafd21 |
| S5 | F05 T34 S5 Register every route with its required permission. | 52bd75e |
| S6 | F05 T34 S6 Add the discovered JWKS cache with rate-limited refresh. | b92bad7 |
| S7 | F05 T34 S7 Validate RS256 access tokens and read their permissions. | 19a5e3b |
| S8 | F05 T34 S8 Add the identity issuer and audience settings. | ec204da |
| S9 | F05 T34 S9 Send the push token from its own variable. | d49e846 |
| S10 | F05 T34 S10 Authenticate the running server with access tokens instead of the dev token. | 16ac02f |
| S11 | F05 T34 S11 Document access tokens and stop autofilling the dev token. | 90ae326 |
| S12 | F05 T34 S12 Record the token validation verification. | c97af6d |
| S14 | F05 T34 S14 Record close-out for token validation. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

Needs the local auth server (its own Compose project) with an API whose identifier is your
audience, RBAC on, `token_dialect: access_token_authz`, and a machine-to-machine application
granted `chat:use` and `ingest:write`.

1. Start the stack with the identity settings from `.env.local`:

   ```bash
   TRIBUTARY_IDENTITY__ISSUER='https://<issuer-host>/' \
   TRIBUTARY_IDENTITY__AUDIENCE='https://api.example.test' \
     docker compose -f deploy/compose/compose.yaml -f deploy/compose/compose.dev.yaml up -d tributary
   ```
   Success: the container stays up, and `docker compose ... logs tributary` shows a
   `jwks_refresh` line with `"outcome":"success"` and a `keys` count.

2. Mint a token:

   ```bash
   curl -s https://<issuer-host>/oauth/token -H 'content-type: application/json' \
     -d '{"grant_type":"client_credentials","client_id":"<id>","client_secret":"<secret>","audience":"https://api.example.test"}'
   ```
   Success: JSON with `access_token`.

3. No token → 401, permission missing → 403:

   ```bash
   curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8080/v1/whoami      # 401
   curl -s -D- http://127.0.0.1:8080/v1/whoami | grep -i www-authenticate          # Bearer
   curl -s -H "Authorization: Bearer $MCP_ONLY_TOKEN" http://127.0.0.1:8080/v1/whoami  # 403 forbidden
   ```
   Success: exactly those statuses and `{"error":"forbidden","message":"token lacks the required permission"}`.

4. Valid `chat:use` token → 200 with `subject`:

   ```bash
   curl -s -H "Authorization: Bearer $CHAT_TOKEN" http://127.0.0.1:8080/v1/whoami
   ```
   Success: `{"subject":"...","name":""}`.

5. Health stays open:

   ```bash
   curl -s http://127.0.0.1:8080/healthz   # {"status":"ok"}
   ```

6. `push` with an `ingest:write` token:

   ```bash
   TRIBUTARY_AUTH__PUSH_TOKEN="$INGEST_TOKEN" TRIBUTARY_DB__URL='postgres://tributary:tributary@127.0.0.1:5432/tributary?sslmode=disable' \
     go run ./cmd/tributary push samples/
   ```
   Success: one JSON line per document, exit 0. With the variable unset, stderr is
   `tributary: push token is not configured` and the exit code is 1.

7. The dev token is gone:

   ```bash
   TRIBUTARY_AUTH__DEV_TOKEN=dev go run ./cmd/tributary serve --config tributary.example.yaml
   ```
   Success: exit 1 with `config: TRIBUTARY_AUTH__DEV_TOKEN is not supported; configure identity.issuer and identity.audience`.

8. Web app: open `http://127.0.0.1:5173/`, confirm **Access token** is empty (no `dev`
   autofill), paste the `chat:use` token, ask a question. Success: streamed answer with
   citations; clearing the field and reloading returns a 401 banner.

## Learnings

Dialectic: Mode A had triggers (multiple corrective attempts on the JWKS cache semantics and
on the jwt reason mapping), so one recognition class was encoded; Mode B was otherwise
routine.

- Encoded `.cursor/rules/accounts.mdc`: **Refresh must not outrank a known key.** The cache
  served a known key past its TTL, so a rotated-out key still verified; and an early version
  dropped a known key after an unreachable issuer. The rule now states: serve a cached key
  while fresh, refetch on TTL or unknown `kid` under the limiter, a successful refresh is
  authoritative, and only a failed refresh falls back to the key already held.
- Encoded `.cursor/rules/zeroauthy.mdc`: the M2M claim question is resolved (client-credentials
  reads `scope`, everything else reads `permissions`), and the JWT library choice replaces the
  candidate list.
- New spoke `.cursor/rules/jwt.mdc` (golang-jwt v5): bound the parser with `WithValidMethods`
  and `WithExpirationRequired`; algorithm failures share a sentinel with signature failures
  and must be told apart by message; a keyfunc error arrives wrapped in
  `ErrTokenUnverifiable`, so capture it in a closure.
- `.cursor/rules/accounts.mdc` and `.cursor/rules/local-stack.mdc` now state the dev token as
  test-only in the present tense, and name `TRIBUTARY_AUTH__PUSH_TOKEN`.

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*

Checked on 2026-12-03 while planning T34, at `851796e` on `T34-token-validation` (opened from `main`). Upstream T33 left no reality notes for this task.

- `internal/identity` does not exist. `internal/auth` has only the dev-token `Middleware`. `server.Handle` takes no permission, and `HandlePublic` has no callers (the embedded UI went away in F04). Health routes are mounted straight on the mux.
- There are 20 protected routes (see binding choice 3). `api.RegisterRuntime` takes an inline interface with the old `Handle` signature.
- The YAML `auth` namespace is secret-only, so the new non-secret keys go in an `identity` section.
- `golang.org/x/time` is already a direct dependency. `golang-jwt/jwt/v5` is not in `go.mod`, though v5.3.1 sits in the module cache as an indirect download.
- The Playwright e2e suite (`web/e2e`) mocks every API route with `page.route`, so it needs no token. CI does not run `serve`, so it needs no auth server.
- `scripts/dev-up.sh`, `compose.dev.yaml` and `make samples-push` all depend on `TRIBUTARY_AUTH__DEV_TOKEN`. The web `TokenField` autofills `dev` on loopback.
- `docs/src/content/docs/self-hosting/auth.md` is a placeholder. ADR 0019 already says this change replaces the development token.
- `planning/phases/INDEX.md` lists T39 as Pending although `main` has a commit `F06 T39 S1 …` (PR #10). That is outside this task. It does not block F05, because F04 is merged.
