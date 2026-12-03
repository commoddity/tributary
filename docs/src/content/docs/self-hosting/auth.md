---
title: Local auth setup
description: Run the Auth0-compatible auth server and configure Tributary to validate its access tokens.
---

Tributary validates access tokens from an Auth0-compatible auth server. It reads
OIDC discovery, caches the JWKS, verifies RS256 signatures, and checks `iss`,
`aud`, `exp` and `nbf`. Every non-health route then requires one permission from
the token. There is no development token: a running server never accepts one,
and setting `TRIBUTARY_AUTH__DEV_TOKEN` fails startup.

The auth server runs in its own Compose project. Tributary never starts, stops or
reconfigures it.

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

A local auth server with its own CA needs `identity.ca_file` pointing at the
certificate inside the container, plus a mount and an `extra_hosts` entry so the
container resolves and trusts the issuer host. Put those in the gitignored
`deploy/compose/compose.override.yaml`; `make dev-up` loads it when it exists.

## Mint a token

Request a client-credentials token for the API:

```bash
curl -s https://<issuer-host>/oauth/token \
  -H 'content-type: application/json' \
  -d '{"grant_type":"client_credentials","client_id":"<client id>","client_secret":"<client secret>","audience":"https://api.example.test"}'
```

## Use the token

- **Web app:** paste the `chat:use` token into **Access token**.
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
