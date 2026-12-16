---
title: Development-token authentication
description: The bearer token used until account tokens replace it.
sidebar:
  order: 6
---

## Context

Every non-health route needs a caller identity before the auth server exists.

## Decision

An authentication middleware protects every non-health endpoint. Until accounts land, it accepts one development token from `TRIBUTARY_AUTH__DEV_TOKEN`, compared in constant time, and attaches a fixed development identity. Account tokens replace that check later. The middleware interface stays.

## Consequences

Health routes stay public. An empty token matches nothing. Tasks that add routes wrap them with this middleware. The accounts task is the one that removes the development token from the running server.

Superseded by [ADR 0019](/tributary/decisions/0019-identity/): the running server validates access tokens and the development token exists only in tests.

Intent: [F01](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F01.md) decision 9.
