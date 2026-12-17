---
title: Search API
description: Search, document reads, expand, and corpus facets.
---

All routes require `Authorization: Bearer` plus an access token carrying `chat:use`. Health routes stay public.

Errors are JSON `{"error","message"}`. `error` is a stable code. `message` is a short fixed sentence.

Query length uses [`search.max_query_bytes`](/tributary/reference/configuration/) (default 2000). An empty query is 400 `empty_query`. A longer query is 400 `query_too_long`. An omitted `limit` keeps `search.keep` hits. An explicit `limit` outside 1 through `search.keep` is 400 `invalid_limit`. Filter values that fail validation are 400 with the filter's code (`invalid_kind`, `invalid_topic`, `invalid_source`, `invalid_language`, `invalid_provider`, `invalid_document_id`, `invalid_dates`). An unknown query key or a JSON field is 400 `invalid_body`.

POST bodies use `Content-Type: application/json` (or an empty type). A search body over 65536 bytes, or an expand body over 4096 bytes, is 413 `too_large`.

Search snippets, document content, and expand text follow `display.full_text`:

- `quotes_only` returns at most `display.quote_words` words plus the deep link.
- `no_external_original` returns the full text only when the document has no canonical URL, and a quote otherwise.
- `all` returns the full text.

Content paging counts Unicode code points. `next_offset` advances by the untrimmed page, including when the display policy shortens `text`. An omitted `max_chars` is 4000. A value outside 1 through 20000 is 400 `invalid_max_chars`. An omitted `offset` is 0. A negative or non-integer offset is 400 `invalid_offset`. An offset past the end is 200 with empty `text` and no `next_offset`.

`section` is one query value, split on ` / ` into a path. Longer than 256 bytes is 400 `invalid_section`. The path must equal a stored section path. No match is 404 `section not found`. An omitted section joins every section, or every segment, with a blank line. A segment document rejects a section filter with 400 `invalid_section`.

A nil search service is 503 `not_configured` / `search is not configured`. A search that needs embeddings when none are configured is 503 `not_configured` / `embeddings are not configured`. Unknown documents and sections are 404. An unknown chunk is 404 `chunk not found`. A bad `chunk_id` is 400 `invalid_chunk_id`.

## GET /v1/search

Query keys: `q`, `limit`, `kind`, `topic`, `source`, `document_id`, `language`, `provider`, `published_after`, `published_before`. Repeat `kind`, `topic`, `source`, and `document_id` to send more than one value. Dates are RFC3339.

Response: `results[]` with `chunk_id`, `document_id`, `title`, `kind`, `source`, `authors`, `published_at` (omitted or null when the source stated no date), `date_precision`, `snippet`, `locator`, `deep_link`, `score`, and `rank_sources` (`bm25`, `vector`, `rerank`; a missing branch is null). `warnings` is an array (only `rerank_degraded`). `meta` has `took_ms` and `reranked`.

## POST /v1/search

Same filters as GET, in one JSON object: `q`, `limit`, `kinds`, `topics`, `sources`, `document_ids`, `language`, `provider`, `published_after`, `published_before`. `exclude_news` (a boolean, default `false`) drops documents the provider marked as journalism; omitting it keeps them, so an existing caller is unaffected. The response matches GET.

## GET /v1/documents/{id}

Metadata only: `id`, `title`, `kind`, `authors`, `source` (`id`, `name`, `url`), `published_at` (omitted or null when the source stated no date), `date_precision`, `language`, `canonical_url`, `media_url`, `topics` (`slug`, `name`, `category`), and `sections` (titles-only contents list in ordinal order). No passage text. Unknown id is 404 `document not found`.

## GET /v1/documents/{id}/content

Query: `section`, `offset`, `max_chars`. Response: `document_id`, `section` (the path, or null when omitted), `offset`, `text`, `next_offset` (omitted at the end), `truncated`, and `deep_link`. `text`, `truncated`, and `deep_link` follow `display.full_text`. `next_offset` does not.

## POST /v1/expand

Body: `{"chunk_id": N}`. Response: `chunk_id`, `title`, `kind`, `text`, `locator`, `deep_link`, `truncated`. `text` follows `display.full_text`. The body does not include `canonical_url`.

## GET /v1/facets

`topics` (`slug`, `name`, `category`, `count`), `sources` (`id`, `name`, `count`) where `id` is the source external id, `kinds` (`kind`, `count`), `dates` (`month`, `count`) with `month` as `YYYY-MM` in UTC, and `counts.documents`. Counts are documents. An empty corpus is empty arrays and `documents: 0`.

## GET /v1/corpus/stats

Storage and embedding health for the corpus verification panel. Returns `documents`, `chunks`, `embedded_chunks` (vectors in the active embedding set), `pending_embedding`, `database_size_bytes`, `kinds` (`kind`, `count`), and `active_embedding` (`model_id`, `dimensions`, `endpoint_label`, or `null`). An empty corpus is zero counts, empty `kinds`, and `active_embedding: null`.
