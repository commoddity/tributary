---
title: Local auth server and the admin screen
description: The local identity server and the admin views.
sidebar:
  order: 21
---

## Context

Local development needs a real auth server, and an admin needs a screen for invites and limits.

## Decision

The auth server is its own Compose project. The docs describe the tenant, API identifier, the SPA application, machine-to-machine applications for MCP, ingest, and management, roles, and passwordless or passkey connections. Tributary configuration holds the issuer URL, audience, and client ids. Secrets stay in the environment. The admin screen, behind `admin:manage`, invites a person, lists people with role and today's usage, changes a role, sets per-person limits, and shows and changes the month-to-date cap.

## Consequences

Tasks T37 and T38 finish the auth setup page and add the [admin](/tributary/reference/admin/) page. The auth server is not the Tributary Compose project.

Intent: [F05](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F05.md) decisions 9 and 10.
