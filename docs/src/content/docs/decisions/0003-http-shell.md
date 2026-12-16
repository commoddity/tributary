---
title: HTTP service shell
description: The Go HTTP server, health routes, and error JSON.
sidebar:
  order: 3
---

## Context

The process has to serve health checks before the database and the product routes exist.

## Decision

The server is `net/http` with Go 1.22 routing patterns and a graceful shutdown. `GET /healthz` reports that the process is up. `GET /readyz` reports that the database is reachable and migrations are applied. Errors are JSON objects with `error` and `message`.

## Consequences

Later HTTP APIs mount on this server and reuse the error object. Readiness stays 503 until the database check passes. The current check is documented on the configuration page.

Intent: [F01](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F01.md) decision 5.
