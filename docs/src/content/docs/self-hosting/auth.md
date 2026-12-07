---
title: Local auth setup
description: Run the Auth0-compatible auth server and configure Tributary to validate its access tokens.
---

Tributary validates access tokens from an Auth0-compatible auth server. It reads
OIDC discovery, caches the JWKS, verifies RS256 signatures, and checks `iss`,
`aud`, `exp` and `nbf`. Every non-health route then requires one permission from
the token. There is no development token: a running server never accepts one,
and setting `TRIBUTARY_AUTH__DEV_TOKEN` fails startup.

## Run it locally

`docker/auth/` runs zeroauthy, an Auth0-compatible server, as its own Compose
project. It is optional: without it the API still serves health and retrieval,
but every authenticated route answers 401 and the web app cannot sign in.

```bash
make auth-up       # start it, copy the generated CA, assign roles
make dev-up-auth   # Tributary with authentication enabled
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

## Create the Single Page Application

The web app signs in with authorization code + PKCE, so the auth server needs a SPA
application:

| Setting | Local value |
| --- | --- |
| Application type | Single Page Application |
| Allowed callback URLs | `http://127.0.0.1:5173/callback` |
| Allowed logout URLs | `http://127.0.0.1:5173/` |
| Granted permissions | `chat:use` |
| Refresh token rotation | on |

Enable an email-link connection and a passkey connection, and leave public sign-up
disabled: an admin invites people. `http://127.0.0.1` and `http://localhost` count as
secure contexts, so PKCE works there; a LAN address does not.

## The admin screen

An operator holding `admin:manage` gets a screen at `/admin`: users with their role and
today's usage, an invite form, a role select, per-user daily limits, month-to-date spend and
the instance cap.

The backend calls the auth server's Management API, so it needs a machine-to-machine client
with these scopes on the Management API (`https://<issuer-host>/api/v2/`):

| Scope | Used for |
| --- | --- |
| `read:users`, `read:roles` | listing users and roles |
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
otherwise. The same keys are environment variables: `TRIBUTARY_IDENTITY__ISSUER`,
`TRIBUTARY_IDENTITY__AUDIENCE`, `TRIBUTARY_IDENTITY__JWKS_CACHE_TTL`,
`TRIBUTARY_IDENTITY__LEEWAY`, `TRIBUTARY_IDENTITY__CA_FILE`.

The browser needs the SPA client id and the callback URLs. They are served publicly at
`GET /v1/auth/config`, so they live in the non-secret `web_auth` section:

```yaml
web_auth:
  issuer: https://auth.example.test/
  client_id: <the SPA application's client id>
  audience: https://api.example.test
  redirect_uri: http://127.0.0.1:5173/callback
  logout_redirect_uri: http://127.0.0.1:5173/
```

Environment names: `TRIBUTARY_WEB_AUTH__ISSUER`, `TRIBUTARY_WEB_AUTH__CLIENT_ID`,
`TRIBUTARY_WEB_AUTH__AUDIENCE`, `TRIBUTARY_WEB_AUTH__REDIRECT_URI`,
`TRIBUTARY_WEB_AUTH__LOGOUT_REDIRECT_URI`. Without them the web app shows
"Sign-in is not configured" and cannot call the API.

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

- **Web app:** press **Sign in**. The browser signs in with authorization code + PKCE and holds
the access token in memory only. It never writes the token to storage.
- **`push`:** export `TRIBUTARY_AUTH__PUSH_TOKEN` with an `ingest:write` token.
  The CLI sends it as a bearer token and does not run client credentials itself.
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
