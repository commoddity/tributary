---
title: Local auth setup
description: Run the Auth0-compatible auth server and configure Tributary to validate its access tokens.
---

Tributary validates access tokens from an Auth0-compatible auth server. It reads
OIDC discovery, caches the JWKS, verifies RS256 signatures, and checks `iss`,
`aud`, `exp` and `nbf`. Every non-health route then requires one permission from
the token. There is no development token: a running server never accepts one,
and setting `TRIBUTARY_AUTH__DEV_TOKEN` fails startup.

## How the browser signs in

The web app is a **confidential client**. It never holds a token: the API performs
the OAuth exchange and keeps the tokens, and the browser receives one `HttpOnly`
session cookie. This is what makes a page refresh free, and it means a script
running in the page has nothing to steal.

```mermaid
sequenceDiagram
    autonumber
    actor You
    participant App as Web app<br/>(no tokens)
    participant API as Tributary API
    participant ZA as Auth server

    You->>App: open the app
    App->>API: GET /v1/auth/session
    API-->>App: 401 (no session yet)
    App->>API: GET /v1/auth/login?return_to=/
    API->>API: state, PKCE verifier and nonce,<br/>signed into an HttpOnly cookie
    API-->>You: 302 to /authorize
    You->>ZA: sign in
    ZA-->>You: 302 to /v1/auth/callback (code, state)
    You->>API: GET /v1/auth/callback
    API->>ZA: POST /token (code, verifier, client secret)
    ZA-->>API: access, refresh and id tokens
    API->>API: check nonce, keep tokens in memory
    API-->>You: 302 to return_to<br/>Set-Cookie tributary_session
    App->>API: GET /v1/whoami
    Note over API: the cookie becomes a Bearer header
    API-->>App: 200, signed in

    Note over You,ZA: a refresh needs no click
    You->>App: reload
    App->>API: GET /v1/auth/session (cookie sent)
    API-->>App: 200, land on the same page

    Note over You,ZA: a long-lived tab
    API->>ZA: POST /token (refresh token)
    ZA-->>API: fresh pair
```

Four things follow from that shape:

- **Refresh costs nothing** because the cookie is the session. There is no
  re-authentication step and no silent iframe.
- **The auth server may live anywhere.** Every call it makes with the API is
  server-to-server; only the two redirects involve the browser.
- **The API is the only entry point.** Routes stay registered against a bearer
  token; one middleware exchanges the cookie for that header, so a browser request
  and a CLI request take the same path through the same permission check.
- **A cookie needs more care than a header.** It is attached automatically, so
  state-changing requests are refused unless they come from this origin, and the
  cookie is `SameSite=Lax` (never `Strict`, which would withhold it on the redirect
  back from the auth server).

Sessions live in the API's memory, so restarting it signs everyone out. That is a
deliberate trade: writing a session down would mean writing down the refresh token,
which is the one thing this design exists to avoid.

## Run it locally

`docker/auth/` runs zeroauthy, an Auth0-compatible server, as its own Compose
project. `make dev-up` starts it for you; `make auth-up` runs it alone when you
want to restart just that piece.

```bash
make dev-up    # database, migrate, auth server, API and Vite
make auth-up   # the auth server alone: start it, copy the generated CA, assign roles
```

`make auth-up` is safe to re-run. Storage is `memory://` and the seed is applied
at every start, so each run begins from the same tenant, applications, roles and
users. Because the server generates a new signing key set on each start,
`make auth-up` also restarts the API when it is already running so the API reloads
the keys; without that, tokens answer 503 `auth_unavailable` until the API
restarts.

| | |
| --- | --- |
| Issuer | `https://localhost:8443/` |
| Audience | `https://api.example.test` |
| Sign-in user | `reader@example.test` / `Local-Reader-Password-1` |
| Admin user | `admin@example.test` / `Local-Admin-Password-1` |

The auth server serves a certificate from a **stable local dev CA** in
`docker/auth/certs/`, created once by `make auth-certs` (a prerequisite of
`make auth-up`). Stability matters: a certificate that changes on every restart
forces a browser re-trust on every restart.

`make auth-up` trusts that CA when `certutil` is installed. It writes to both
stores, because they are not the same file:

| Store | Who reads it |
| --- | --- |
| `~/.pki/nssdb` | Chromium and Chrome installed from a distribution package |
| `~/snap/chromium/current/.pki/nssdb` | Chromium installed as a snap |

A snap-packaged Chromium is confined and cannot read `~/.pki/nssdb`, so a CA
added only there is ignored, and sign-in fails with `ERR_CERT_AUTHORITY_INVALID`.
Restart the browser after the CA is added: it loads the store at startup.

The most reliable fix is to trust the CA **system-wide**, which every browser
and embedded webview reads:

```bash
make auth-trust-system   # sudo; installs the CA and runs update-ca-certificates
```

That also covers the editor's built-in browser, which keeps its own store and
ignores the NSS ones. If the editor still shows `ERR_CERT_AUTHORITY_INVALID`,
accept the certificate once in its dialog: the issuer should read
`tributary local dev CA`, and the certificate is valid for ten years from
creation. Some embedded browsers misread those dates as 1970; the served
certificate is not affected.

The auth server publishes on **both** loopback stacks (`127.0.0.1` and `::1`).
`localhost` resolves to `::1` as well as `127.0.0.1`, and a browser that tries
`::1` first reports "Could not reach localhost:8443" when only IPv4 is published.

If your browser still rejects the certificate, open `https://localhost:8443/healthz`
in it. A security warning names the problem; `{"status":"ok"}` means the CA is
trusted. Import `docker/auth/certs/ca.pem` by hand as a last resort.

Firefox keeps its own store: import `docker/auth/certs/ca.pem` under Settings →
Privacy & Security → Certificates → View Certificates → Authorities, then tick
"Trust this CA to identify websites".

If the browser does not trust the CA, pressing **Sign in** returns to the sign-in
view with "Could not reach the sign-in server." rather than hanging.

`make auth-status` prints the values. `make auth-down` stops it and discards the
data. The generated CA lives in the gitignored `docker/auth/certs/`; the API
trusts it through `docker/compose/compose.auth.yaml`.

The tenant is created from `docker/auth/seed.yaml`, so the console and manual
application setup below are only needed for a different auth server or a real
deployment.

## Create the API

In the auth server, create an API whose identifier is your `identity.audience`
(for example `https://api.example.test`). Configure it to:

- sign with **RS256** (not HS256 or PS256)
- enable **RBAC**
- set `token_dialect: access_token_authz` so tokens carry `permissions`

Define these permissions: `chat:use`, `research:run`, `admin:manage`, `mcp:read`,
`ingest:write`. Define roles that group them:

| Role | Permissions |
| --- | --- |
| `reader` | `chat:use` |
| `researcher` | `chat:use`, `research:run` |
| `admin` | all five |

## Create the applications

Create machine-to-machine applications and grant each only what it needs:

- an MCP client, granted `mcp:read`
- an ingest connector, granted `ingest:write`
- a local web token application, granted `chat:use`, until browser sign-in exists

## Create the web application

The browser app is a **Regular Web Application**, not a SPA. It signs in with
authorization code + PKCE, but the Go API performs the exchange: the API holds the
client secret and the tokens, and the browser only ever receives an `HttpOnly`
session cookie. That is why a page refresh costs nothing and why no token is ever
reachable from JavaScript.

| Setting | Local value |
| --- | --- |
| Application type | Regular Web Application |
| Token endpoint authentication | `client_secret_post` |
| Allowed callback URLs | `http://127.0.0.1:5173/v1/auth/callback` |
| Allowed logout URLs | `http://127.0.0.1:5173/` |
| Granted permissions | `chat:use` |
| Refresh token rotation | on |

The callback goes through the web origin's `/v1` proxy to the API, so the browser and
the API stay same-origin and the session cookie is first-party. The auth server may
live anywhere: every call it makes with the API is server-to-server.

Enable an email-link connection and a passkey connection, and leave public sign-up
disabled: an admin invites people. Only invited accounts exist; there is no open
registration endpoint a visitor can use. `http://127.0.0.1` and `http://localhost` count as
secure contexts, so PKCE works there; a LAN address does not.

## Public sign-up guard

Every v0-beta user is created by an admin. At startup the API reads the configured
auth connection (`identity.connection`, default `Username-Password-Authentication`)
through the Management API and **refuses to start** when that connection allows
public sign-up. The error names the connection. A missing connection, an unreadable
one, or a missing Management API client also refuses to start (fails closed) rather
than starting with sign-up possibly open.

The local seed (`docker/auth/seed.yaml`) sets `disable_signup: true` on
`Username-Password-Authentication`, matching the policy. On a real tenant, leave
sign-up disabled on the connection. When a later stage deliberately turns public
sign-up on, it changes this guard and the tenant setting together; a v0-beta
instance is not meant to accept sign-ups.

The guard needs `read:connections` on the Management API client, already on the local
`tributary-admin` client. Without `identity.management_client_id` and
`TRIBUTARY_IDENTITY__MANAGEMENT_CLIENT_SECRET` the API will not start.


## Onboarding policy and ticket handoff

v0-beta is **admin-only onboarding**: there is no self-service sign-up. A person gets
in because an operator with `admin:manage` invites them from the admin panel (or through
`POST /v1/admin/users`), then the invitee activates the account from the one-time
ticket link.

1. **Invite.** Enter the invitee's email and choose a role (`reader`, `researcher` or
   `admin`), optionally setting a per-user daily limit. The API creates the user in the
   auth server, assigns the role, and returns a one-time password-change ticket URL.
   The generated placeholder password is never shown, logged or stored.
2. **Hand off the ticket.** The operator copies the ticket URL from the invite result
   and sends it to the invitee out of band. Treat the URL as a secret: it is a one-time
   credential that lets the holder set the account password.
3. **Invitee sets password and signs in.** Opening the URL in the browser shows the auth
   server's reset form. After the invitee saves a password meeting the connection's
   password policy, they sign in through the web app ("Sign in"); the browser receives
   only the `HttpOnly` session cookie.

The operator may also attach the invitee's DeepSeek API key in the same admin flow
(optional on invite, replaceable later from the user row). A signed-in user with no
stored key is refused with `400 key_missing` on metered operations (clarify sends an SSE
`key_missing` error event) rather than falling back to an instance key.

## The admin screen

An operator holding `admin:manage` opens the admin panel as a centred modal from the
outlined **ADMIN** button at the bottom of the page, aligned with the right capsule, or the Settings menu (and `/admin` redirects to
`/?admin=1`): users with their role, today's usage, daily quick and research limits
and month-to-date spend, an invite form with an optional DeepSeek API key and label, a
key column showing metadata (`label` and `last4`), a replace-key action per user, a
role select, per-user daily limits, and the per-subject monthly cap. Changing a
role replaces the user's existing role assignment; changing limits stores per-user
overrides that apply to quick chat questions and research runs. The raw key is never
shown again, logged, or returned by any read route.

The backend calls the auth server's Management API, so it needs a machine-to-machine client
with these scopes on the Management API (`https://<issuer-host>/api/v2/`):

| Scope | Used for |
| --- | --- |
| `read:users`, `read:roles` | listing users and roles |
| `read:connections` | reading the configured connection's sign-up setting at startup |
| `create:users`, `update:users` | inviting a user |
| `update:users_app_metadata`, `read:users_app_metadata` | per-user limits |
| `create:user_tickets` | the invite's password-change link |

```yaml
identity:
  management_client_id: tributary-admin   # non-secret
```

```bash
TRIBUTARY_IDENTITY__MANAGEMENT_CLIENT_SECRET=<the client's secret>
```

Without both, the admin routes are not mounted at all and the rest of the service behaves
exactly as before.

**An invite generates a throwaway password.** A database connection's Management API refuses
a user with no password (`400 invalid_body: Missing required property: password`), so the
invite creates the user with a random high-entropy password, assigns the role, and returns a
password-change ticket URL. The generated password is never shown, logged or stored — share
the ticket link and the invitee sets their own.

Default per-user limits seed from the instance defaults (`usage.daily_quick: 20`,
`usage.daily_research: 1`, `usage.monthly_cap_usd: 20`) and can be overridden per user from
the admin screen; the per-subject cap is shown next to spend on the same screen.

## Sign-in limits and password policy

**Sign-in brute-force protection.** The local zeroauthy connection defaults
`options.brute_force_protection: true` on `Username-Password-Authentication`, so the auth
server throttles repeated failed sign-ins itself (zeroauthy also defaults
`security.login_max_attempts` / `login_lockout_seconds` and an Authentication API token
bucket). Tributary adds no separate sign-in rate limiter; on a real tenant leave
brute-force protection on for the database connection.

**Password policy.** The local seed hardens the connection's password options to
`password_options.complexity.min_length: 12` (Auth0 defaults to 8, with
`character_type_rule: all`; dictionary and history checks remain off locally). The
seed's local users already use 20+ character passwords. Changing this policy is an
auth-server config edit: update `docker/auth/seed.yaml` and restart the auth stack
(`make auth-down && make auth-up`), which also resets the in-memory `memory://` store.

## Requiring two-factor authentication

MFA is configured in the auth server, not in Tributary. The local stack ships with it **off**
so that scripted verification can obtain a token. To require an authenticator app, add this to
`docker/auth/seed.yaml` under the tenant and restart (`make auth-down && make auth-up`):

```yaml
    guardian:
      factors:
        otp: true
        recovery-code: true
      policies: [all-applications]
```

`otp` is standard RFC 6238 TOTP, so any authenticator app works. `recovery-code` is the
fallback when a phone is lost — leave it on. `policies: [all-applications]` makes the
challenge mandatory for every login.

With MFA required:

- the **browser** flow prompts for enrolment on first sign-in (scan the QR, enter a code) and
  for a code on every later login. First enrolment shows a recovery code once; store it.
- **the password grant stops issuing tokens** and answers
  `403 {"error":"mfa_required","mfa_token":"…"}`. Any script that obtained a user token that
  way must use the browser instead. Machine-to-machine tokens are unaffected, so MCP, ingest
  and `push` keep working.

Set the same block in a real tenant through **Security → Multi-factor auth**, or the Guardian
Management API.

## Configure Tributary

The identity settings are non-secret, so they may live in YAML. Secrets stay in
the environment.

```yaml
identity:
  issuer: https://auth.example.test/   # must equal discovery's issuer byte for byte
  audience: https://api.example.test
  jwks_cache_ttl: 10m
  leeway: 30s
  ca_file: /etc/tributary/ca.pem       # optional: extra CA for the issuer's TLS
```

`issuer` must match what
`https://<issuer-host>/.well-known/openid-configuration` reports, trailing slash
included. Set both `issuer` and `audience` or neither; `serve` refuses to start
otherwise. These keys are file-only, like every other non-secret setting.

**zeroauthy hosts with a port in the issuer.** zeroauthy matches the request`Host` header *including the port* exactly against the tenant's `domains` list,
and the Management API audience (`identity.management_client_id` token) is derived
from the tenant's first listed domain. When `issuer` is `https://auth.example.test:8443/`,
list that port-qualified host **first** in the seed's `domains` (for example
`["auth.example.test:8443", "auth.example.test"]`) and set the
`tributary-admin` grant audience to `https://auth.example.test:8443/api/v2/`,
matching what the API requests. A domain listed without the port does not match
the port-qualified `Host`, and the client-credentials exchange answers
`401 client authentication failed` / `unknown client`, which surfaces as
`identity: management token: status 401`. Keep `ZEROAUTHY_SERVER__SYSTEM_HOST`
on a separate name (such as `system.localhost:8443`); that exact host is reserved
for zeroauthy's own tenant and shadows any tenant that claims it.

**When a reverse proxy fronts the auth server.** If the issuer carries a port
(`https://auth.example.test:8443/`) the browser is redirected to that port
directly, so the proxy must publish an HTTPS listener on that port as well as 443
and forward it to the auth container with the `Host` header preserved. On a
proxy that shares a Docker network with other Compose stacks, point each upstream
cluster at the container's unique name, never a bare service alias such as `web`
that another stack also defines; otherwise DNS returns several addresses and
roughly half the requests land on an unrelated container and fail with a
connection error.

**Bootstrapping the first administrator.** In v0-beta there is no self-service
sign-up, and the admin invite screen needs an existing `admin:manage` user to
reach. Seed the operator's account under the tenant's `users:` list (the array
is a tenant sub-field, so indent it under `tenants:`) and then assign the `admin`
role with a Management API `POST /api/v2/users/{id}/roles` call using a client
credentials token; the seed creates users but assigns no roles. Persistent auth
storage keeps the role assignment across restarts.

The browser needs the client id and the callback URLs. They are served publicly at
`GET /v1/auth/config`, so they live in the non-secret `web_auth` section:

```yaml
web_auth:
  issuer: https://auth.example.test/
  client_id: <the web application's client id>
  audience: https://api.example.test
  redirect_uri: https://app.example.test/v1/auth/callback
  logout_redirect_uri: https://app.example.test/
```

The client **secret** is the one value here that is not public, and it must not be in
the file: `web_auth` is served to the browser, so `client_secret` is refused in YAML
and comes only from `TRIBUTARY_WEB_AUTH__CLIENT_SECRET`.

Every other `web_auth` key is non-secret and file-only. Without them the web app
shows "Sign-in is not configured" and cannot call the API.

The session cookie is `HttpOnly` and `SameSite=Lax`. Lax is required, not incidental:
the callback arrives as a redirect from the auth server's origin, and `Strict` would
withhold the cookie and fail every sign-in silently. If the web app and the API are
ever served from different *sites* rather than different hosts, the cookie needs
`SameSite=None; Secure` and the API needs CORS with credentials.

A local auth server with its own CA needs `identity.ca_file` pointing at the
certificate inside the container, plus a mount and an `extra_hosts` entry so the
container resolves and trusts the issuer host. Put those in the gitignored
`docker/compose/compose.override.yaml`; `make dev-up` loads it when it exists.

## Mint a token

Request a client-credentials token for the API:

```bash
curl -s https://<issuer-host>/oauth/token \
  -H 'content-type: application/json' \
  -d '{"grant_type":"client_credentials","client_id":"<client id>","client_secret":"<client secret>","audience":"https://api.example.test"}'
```

## Use the token

- **Web app:** press **Sign in**. The browser is redirected to the auth server, which
  returns to `/v1/auth/callback` on the API. The API performs the code exchange and holds the
  tokens; the browser receives one `HttpOnly` session cookie and never a token.
- **`push` and `import`:** either export `TRIBUTARY_AUTH__PUSH_TOKEN` with an
  `ingest:write` token, or set `identity.ingest_client_id` in `tributary.yaml`
  and `TRIBUTARY_AUTH__CLIENT_SECRET`; the CLI then mints and refreshes its own
  token through client credentials, so one command covers a long import.
- **MCP:** send `Authorization: Bearer <mcp:read token>` to `POST /mcp`.

## Permission claim rule

A user token carries permissions in its `permissions` array. A
machine-to-machine token (`gty: client-credentials`) carries them in the
space-separated `scope`. Tributary reads exactly one of the two for a given
token, never mixes them, and drops any value outside the five permissions.

## Status codes

| Status | Body `error` | Meaning |
| --- | --- | --- |
| 401 | `unauthorized` | No token, or a token that fails validation. The response carries `WWW-Authenticate: Bearer`. |
| 403 | `forbidden` | A valid token that lacks the route's permission. |
| 503 | `auth_unavailable` | The issuer or JWKS cannot be reached and no cached key matches. The server fails closed. |

Health routes (`GET /healthz`, `GET /readyz`) stay public so probes work without
a token.

## Secrets

Client secrets, `TRIBUTARY_DB__URL` and `TRIBUTARY_AUTH__PUSH_TOKEN` live only in
the environment. Never put them in YAML, logs or a commit.
