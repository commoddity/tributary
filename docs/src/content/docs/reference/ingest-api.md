---
title: Ingest API
description: Batch upsert, delete, reconcile, and run status over the document contract.
---

All routes require `Authorization: Bearer` plus an access token carrying `ingest:write`. Health routes stay public.

Batch limits come from `ingest.max_documents` (default 100) and `ingest.max_request_bytes` (default 25 MB). A request over either limit is HTTP 413 `too_large` before any document is decoded. Each document must be at most `ingest.max_document_bytes`.

Embedding runs synchronously after each document's database transaction commits. Upsert responses include `"embedding":"synchronous"`. A failed embed stores the document as `pending_embedding` with reason `embed_failed`; the next PUT of the same document retries embedding for chunks that still lack vectors.

## PUT /v1/documents

Body: `{"documents":[...]}` where each element is a raw contract document. Unknown fields are rejected.

Response HTTP 200 with `run_id`, `embedding`, and `documents[]`. Per-document `status` is one of `created`, `updated`, `unchanged`, or `rejected`. Reasons use `code`, `path`, and `message` (contract validation plus `embed_failed` and `chunk_failed`). Counts include `sections`, `segments`, `chunks`, and `embedded`.

Request errors: `invalid_body` (400), `too_large` (413), `embedding_set_mismatch` (409 when the active embedding set differs from the configured model), `not_configured` (503 when the database or embed settings are missing), `unavailable` (503).

## DELETE /v1/documents

Body: `{"documents":[{"provider","external_id"},...]}`. Status per item: `deleted`, `not_found`, or `rejected`. Delete does not require embed settings.

## POST /v1/providers/{provider}/reconcile

Body: `{"external_ids":["..."],"allow_empty":false}`. Documents for that provider whose ids are absent from the list are deleted. An empty `external_ids` without `"allow_empty":true` is HTTP 400 and deletes nothing.

## GET /v1/ingest/runs/{id}

Returns run `status` (`running`, `completed`, or `completed_with_errors`), timestamps, and per-item outcomes. Unknown id is 404.