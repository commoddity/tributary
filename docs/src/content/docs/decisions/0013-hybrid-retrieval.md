---
title: Hybrid retrieval
description: The query path from text to a diversified candidate set.
sidebar:
  order: 13
---

## Context

Keyword and vector search find different passages. The merge has to be deterministic and configurable.

## Decision

A query with fewer than three letters or digits uses BM25 only. Otherwise BM25 and vector search each return the top 100, using the active embedding set and cosine distance. Reciprocal rank fusion uses k = 60, followed by a deterministic sort. The top 100 (configurable 50–150) are reranked, the top 12 (configurable 10–20) are kept, and a per-source diversity cap is applied. Query embeddings use a configurable Qwen3-Embedding instruction. Documents carry no instruction. Filters cover kinds, publication dates, topics (all slugs must match), sources, language, provider, and document ids. Filtered vector search uses iterative HNSW scans. After reranking, the result holds at most 3 chunks per document and 4 per source, and adjacent chunks of one document merge into one hit.

## Consequences

Task T12 fills the [retrieval](/tributary/concepts/retrieval/) page and the search configuration section. Limits are configuration, not constants buried in callers.

Intent: [F02](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F02.md) decisions 1, 2, 3, and 4.
