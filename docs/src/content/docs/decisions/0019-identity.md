---
title: Identity and sign-in
description: Tokens, permissions, invites, and quota overrides.
sidebar:
  order: 19
---

## Context

Accounts need a provider-neutral identity boundary and a closed set of permissions.

## Decision

`identity.Provider` validates access tokens, reads a profile, manages invitations, assigns roles, and reads or writes quota overrides. The first implementation is an Auth0-compatible Management API. Tributary stores no passwords. Tokens are checked with OIDC discovery and a rotating JWKS cache: RS256, a configured issuer, and a configured audience. Permissions on the access token are `chat:use`, `research:run`, `admin:manage`, `mcp:read`, and `ingest:write`. Roles in the auth server map onto those permissions. Browser sign-in is authorization code with PKCE. Public sign-up is disabled. An admin invites people through the Management API. Quota overrides live in user application metadata and are cached for a short time.

## Consequences

T34 filled the [local auth setup](/tributary/self-hosting/auth/) page and the identity section of the configuration page, and replaced the development token on the running server. T36 covers browser sign-in with PKCE.

Intent: [F05](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F05.md) decisions 1, 2, 3, 4, and 5.
