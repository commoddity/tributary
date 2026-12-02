---
title: Retrieval
description: How a query becomes a ranked set of passages.
---

A search query is trimmed and checked before any database call. A query with fewer than three Unicode letters or digits uses keyword search only. Any longer query embeds the text with the configured instruction (`embed.query_instruction`) in the form `Instruct: <instruction>\nQuery: <q>`. Documents are stored without that instruction. The active embedding set is the only set queried.

Keyword search (BM25, English stemming) and vector search (cosine distance on `halfvec(1024)`) each return their configured top K and run together. Vector search sets `hnsw.ef_search` to that limit and `hnsw.iterative_scan` to `relaxed_order`, then sorts the page by distance so a selective filter can still fill it. Reciprocal rank fusion uses `search.rrf_k` (default 60): a chunk's score is the sum of `1 / (k + rank)` over the lists that contain it. The fused list is sorted by score descending, then chunk id ascending. The top `search.keep` chunks are kept. At most `search.max_per_document` chunks of one document and `search.max_per_source` chunks of one source remain. Adjacent chunks of one document (ordinals that differ by 1) merge into one hit. The hit keeps the locator of the lowest ordinal and the rank sources of the highest-scoring chunk. Each hit records BM25 and vector rank and score when that list produced the chunk. Reranking is not applied yet.

Filters are kinds, inclusive publication dates, topic slugs (every slug must match), sources, language, provider, and document ids. They are applied inside both candidate queries. Empty filters are omitted. Invalid values are rejected before either query runs. `search.max_query_bytes` caps the trimmed query. The other limits are `search.bm25_limit` and `search.vector_limit` (each 1–500, default 100). `search.rerank_candidates` is stored for the later reranker and does not shorten this list. The keys and their ranges are on the [configuration](/tributary/reference/configuration/) page.

One info log line per search records `took_ms`, candidate counts, that reranking did not run, and any degradation. The query text is debug only.

On the 13-document sample corpus, with a fake embedder and no rerank, measured p50 of repeated searches is `p50_ms=34`. A separate measurement at about 400,000 chunks is not part of this figure.

Reading units, deep links, and the HTTP search API are not part of this library yet.
