---
title: Search API and MCP
description: The HTTP search API and the read-only MCP tools.
sidebar:
  order: 15
---

## Context

People and agents need the same retrieval behaviour, whether they call HTTP or MCP.

## Decision

The HTTP API provides search, document metadata, paged policy-aware content, expand, and facets. The OpenAPI document lives at `backend/openapi.yaml` and is published into the search page. MCP is the official Go SDK on stateless streamable HTTP at `POST /mcp`, with read-only tools `search`, `fetch`, `expand`, and `list_facets`. The server name and instructions are configuration. Auth is the shared bearer middleware. The in-process retrieval interface has the same four operations, so a later split is a transport change. Each search logs timing, candidate counts, and whether reranking ran or degraded. Query text is debug-only.

## Consequences

Tasks T16 and T17 fill the [search API](/tributary/reference/search-api/) and [MCP](/tributary/reference/mcp/) pages. Consumer OAuth is deferred and listed in `planning/FUTURE.md`.

Intent: [F02](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F02.md) decisions 9, 10, 11, and 12.
