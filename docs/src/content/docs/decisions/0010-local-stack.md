---
title: Local stack
description: The Compose project for the database and the service.
sidebar:
  order: 10
---

**Superseded** by [0037](/tributary/decisions/0037-deployment-outside-repository/):
the repository no longer carries a Compose stack, so the project described below
is a developer's own, outside this repository. This record is kept as history.

## Context

The service needs a local Postgres with the search extensions, and agents need a hard boundary around which containers they may touch.

## Decision

`docker/compose/compose.yaml` defines the project `tributary`: a digest-pinned ParadeDB database on a loopback port with a named volume, and the Tributary service built from `docker/Dockerfile`. The embedding server is external and configured by URL. A gitignored `compose.override.yaml` can attach this project to a shared Docker network and point at that server. Agents may start, stop, and rebuild only this project's services, and may run migrations and tests against its database.

## Consequences

The [local stack](/tributary/self-hosting/) page documents the Compose project and its files. Agents do not operate a deployed instance or another project's containers.

Intent: [F01](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F01.md) decision 16.
