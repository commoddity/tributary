---
title: Usage limits and machine tokens
description: The usage ledger, daily limits, the monthly cap, and machine clients.
sidebar:
  order: 20
---

## Context

Answers cost money, and machine clients need a token that is not the browser session.

## Decision

`usage_events` records subject, kind, conversation or job, provider, model, token counts, estimated cost, and status. Before an answer or a report, the service checks the person's daily count and the instance's month-to-date spend plus a reservation against the cap (default US$20); the reservation for a clarification is estimated from the assembled prompt (the report's gathered passages plus the question), not the raw question. A breach returns HTTP 429 with `code`, `message`, and `resets_at`, and an SSE error. An admin can raise a person's limits and the global cap. [ADR 0034](/tributary/decisions/0034-per-subject-monthly-cap/) supersedes the cap scope: it applies per subject, not to the instance. Machine clients use client-credentials tokens with `mcp:read` or `ingest:write`. The development token remains only for tests, not in a running server.

## Consequences

Task T35 fills the limits section of the configuration page and the limit event on the SSE page. The ledger is the source for daily and monthly totals.

Intent: [F05](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F05.md) decisions 6, 7, and 8.
