---
title: MCP tools
description: The read-only tools exposed to MCP clients.
---

The MCP server is a stateless streamable HTTP endpoint at `POST /mcp`. Each request uses a temporary session with JSON responses (`Stateless: true`, `JSONResponse: true`). There is no `Mcp-Session-Id` header.

All tool calls require `Authorization: Bearer` plus an access token carrying `mcp:read`. A missing or invalid token is HTTP 401 `{"error":"unauthorized","message":"missing or invalid token"}`; a valid token without `mcp:read` is 403 `{"error":"forbidden","message":"token lacks the required permission"}`. In both cases the MCP handler never runs, so no tool is called.

The server name and instructions come from [`mcp.name`](/tributary/reference/configuration/) and [`mcp.instructions`](/tributary/reference/configuration/). Initialization returns them to the client.

Send `Content-Type: application/json` on POST. The client should send `Accept` with both `application/json` and `text/event-stream`, as the official Go SDK does.

A tool failure is a JSON-RPC result with `isError: true` and a fixed `message` string in the text content. The HTTP status of a successful POST remains 200. Protocol faults are separate from tool errors.

Search snippets, `fetch` text, and `expand` text follow [`display.full_text`](/tributary/reference/configuration/):

- `quotes_only` returns at most `display.quote_words` words plus the deep link.
- `no_external_original` returns the full text only when the document has no canonical URL, and a quote otherwise.
- `all` returns the full text.

`next_offset` on `fetch` advances by the untrimmed page, even when the policy shortens `text`.

## Limits

| Rule | Error text |
| --- | --- |
| Omitted `max_chars` defaults to 4000. Explicit value outside 1–20000. | `max_chars is out of range` |
| Omitted `offset` is 0. Negative offset. | `offset is invalid` |
| Omitted `limit` uses [`search.keep`](/tributary/reference/configuration/). Explicit limit outside 1–`search.keep` does not call search. | `limit is out of range` |
| `id` must be a canonical base-10 int64 greater than 0. | `document id is invalid` |
| `chunk_id` must be greater than 0. | `chunk id is invalid` |
| `published_after` and `published_before` are empty or RFC3339. | `dates are invalid` |
| Search filter errors match the [search API](/tributary/reference/search-api/) messages (`query is empty`, `kind is invalid`, and so on). | |

Unknown JSON arguments are rejected by the tool input schema before the retriever runs.

A nil search service returns tool error `search is not configured` (not HTTP 503). Missing embeddings return `embeddings are not configured`. Unknown documents and chunks return `document not found` or `chunk not found`.

## search

`Search passages by a natural-language query and optional filters.`

Arguments: `query`, optional `limit`, `kinds`, `topics`, `sources`, `document_ids`, `language`, `provider`, `published_after`, `published_before` (RFC3339).

Structured result: `results[]` with `id` (decimal document id for `fetch`), `chunk_id`, `title`, `url` (deep link after display policy), `snippet`, `locator`, `score`, `kind`, `source`, `date` (RFC3339 UTC, omitted when zero), and `warnings[]` (empty array when none). Same JSON appears in text content.

## fetch

`Read one page of a document by id.`

Arguments: `id`, optional `offset`, optional `max_chars`. No `section` argument; the whole document is paged.

Structured result: `id`, `title`, `text`, `url`, `metadata` (`kind`, `authors[]`, `source` `{id, name, url}`, `published_at`, `language`, `canonical_url`, `media_url`, `topics[]`, `offset`, `truncated`), and `next_offset` (omitted at end). `text` and `truncated` follow `display.full_text`. `next_offset` does not.

## expand

`Read the section or window that contains a chunk.`

Arguments: `chunk_id`.

Structured result: `chunk_id`, `title`, `kind`, `text`, `locator`, `deep_link`, `truncated`. `text` follows `display.full_text`.

## list_facets

`List topics, sources, kinds, and publication months.`

No arguments. Result matches `GET /v1/facets`: `topics`, `sources`, `kinds`, `dates` (`month` as `YYYY-MM` UTC), and `counts.documents`. Empty slices are `[]`, not null.

## Client setup

Example endpoint URL: `http://127.0.0.1:8080/mcp`.

Header: `Authorization: Bearer` plus a machine-to-machine access token granted `mcp:read`. See [local auth setup](/tributary/self-hosting/auth/).

Use the official Go SDK (`github.com/modelcontextprotocol/go-sdk`, v1.9+) with `StreamableClientTransport` and `DisableStandaloneSSE: true` when the server is stateless. Do not hand-roll JSON-RPC.