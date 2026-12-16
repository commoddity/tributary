---
title: Embeddings
description: The OpenAI-compatible embedding client and embedding sets.
sidebar:
  order: 8
---

## Context

Vectors have to be reproducible, and a model change has to be reversible.

## Decision

The client posts embeddings in batches (default 32) with bounded concurrency (default 4), retries on 429 and 5xx, and uses timeouts. `embed.base_url` stops at the version prefix and the client appends `/embeddings`, as [Embedding endpoint](/tributary/decisions/0026-embedding-endpoint/) records. Documents are embedded with no instruction. Queries use the Qwen3-Embedding instruction format. Each vector belongs to an embedding-set row (model, dimensions, endpoint label, time, active flag) so a new model can be backfilled and switched atomically. A compatibility check embeds the same sample texts through the local server and the bulk host and requires cosine similarity of at least 0.99 before those vectors share a set. Unit tests use a fake embedder of deterministic hash vectors.

## Consequences

Task T08 fills the embedding section of the configuration page and the self-hosting page. Tests do not call a paid embedding API. Mixed endpoints stay out of one set until the check passes.

Intent: [F01](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F01.md) decision 12.
