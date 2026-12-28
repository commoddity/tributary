---
title: Auth
description: The issuer side of an instance, and what the API needs from it.
---

Tributary does not ship an auth server. An instance points at an OIDC issuer, and
the API validates the tokens that issuer signs. The reference implementation is
zeroauthy, an Auth0-compatible server, run as its own Compose project beside the
API.

## What the API needs

`identity` and `web_auth` are non-secret, so they live in `tributary.yaml`:

```yaml
identity:
  issuer: https://auth.example.test/
  audience: https://api.example.test
  management_client_id: tributary-admin
  ingest_client_id: tributary-ingest
  connection: Username-Password-Authentication

web_auth:
  issuer: https://auth.example.test/
  client_id: tributary-web
  audience: https://api.example.test
  redirect_uri: https://app.example.test/v1/auth/callback
  logout_redirect_uri: https://app.example.test/
```

The discovery `issuer` must match the configured value byte-for-byte, trailing
slash included; take `jwks_uri` from discovery. Accept RS256 only. `aud` may be a
string or an array, so require the configured audience in either form.

## Secrets

Credentials come from the environment, never from YAML:

| Variable | Holds |
| --- | --- |
| `TRIBUTARY_WEB_AUTH__CLIENT_SECRET` | The web client's secret, for the code exchange the API performs |
| `TRIBUTARY_IDENTITY__MANAGEMENT_CLIENT_SECRET` | The management client's secret, for invites and admin reads |
| `TRIBUTARY_AUTH__CLIENT_SECRET` | The ingest client's secret, for minting `ingest:write` tokens |

`web_auth` is served to the browser at `GET /v1/auth/config`, so a `client_secret`
in that section is refused in YAML by design.

## Clients

Three clients, each with a job:

| Client | Type | Grant | Purpose |
| --- | --- | --- | --- |
| `tributary-web` | `regular_web` | authorization code + refresh | The browser sign-in; the API is the confidential half |
| `tributary-admin` | `non_interactive` | client credentials | Management API: invites, limits, branding, roles |
| `tributary-ingest` | `non_interactive` | client credentials | Mints the `ingest:write` token the CLI sends |

The browser holds only an `HttpOnly` session cookie; the access token stays in
the Go process. The auth server's client-credentials token needs a grant for the
API audience, or the token endpoint answers
`403 client is not authorized for this audience`.

## Token rules

- RBAC on (`enforce_policies: true`, `token_dialect: access_token_authz`), or
  tokens carry `scope` without `permissions`. A missing claim is 403, not 500.
- `scope` and `permissions` are not interchangeable for users.
- A token with `gty: client-credentials` reads permissions from the
  space-separated `scope`; every other token reads the `permissions` array.
- Unknown `kid` refreshes the JWKS once, rate-limited, and keeps the old set on
  failure.

## The seed

A tenant is bootstrapped once from a seed file, which creates the tenant, the
resource server, the roles, the connection and the three clients. That file
carries client secrets, so it belongs beside the deployment's `.env`, outside
this repository. It is applied once; the database is the source of truth
afterwards, and a client secret changes through the Management API rather than by
re-applying the seed.

## Roles

A user with no role gets `permissions: []`, so every route answers 403. Role
membership is a Management API call, not a seed field: the seed creates roles and
their permissions but assigns none to a user.

## Invites

There is no tenant-level invitation endpoint. An invite is a passwordless user
plus a role, or a user plus a `POST /api/v2/tickets/password-change` ticket whose
URL is sent out of band and treated as a secret.

## Rotating a client secret

`PATCH /api/v2/clients/{client_id}` with `{"client_secret": "..."}` replaces the
stored secret. It needs `update:client_keys`, which the management client does
not hold by default; grant it deliberately, rotate, then decide whether to keep
it. Update the deployment's `.env` in the same change and restart the API so it
reads the new value.
