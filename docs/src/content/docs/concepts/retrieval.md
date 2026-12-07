---
title: Retrieval
description: How a query becomes a ranked set of passages.
---

A search query is trimmed and checked before any database call. A query with fewer than three Unicode letters or digits uses keyword search only. Any longer query embeds the text with the configured instruction (`embed.query_instruction`) in the form `Instruct: <instruction>\nQuery: <q>`. Documents are stored without that instruction. The active embedding set is the only set queried.

Keyword search (BM25, English stemming) and vector search (cosine distance on `halfvec(1024)`) each return their configured top K and run together. Vector search sets `hnsw.ef_search` to that limit and `hnsw.iterative_scan` to `relaxed_order`, then sorts the page by distance so a selective filter can still fill it. Reciprocal rank fusion uses `search.rrf_k` (default 60): a chunk's score is the sum of `1 / (k + rank)` over the lists that contain it. The fused list is sorted by score descending, then chunk id ascending. When `rerank.provider` is `none`, or the fused list is shorter than 20 rows, diversity walks that full list and stops at `search.keep`, and `reranked` stays false. When a reranker is configured, the first `search.rerank_candidates` fused rows are sent to it. The window is reordered by relevance score descending, then chunk id ascending. Each row's score becomes the relevance score, and `rank_sources.rerank` records the 1-based position and that score. BM25 and vector ranks stay. The window is cut to `search.keep` before diversity, so diversity does not see past that cut and does not backfill from the rest of the fused list. Rows past `search.rerank_candidates` are dropped. A timeout or reranker error keeps the window in fused order, logs degradation `rerank_degraded`, adds the warning `rerank_degraded`, and still cuts to `search.keep`. The search does not fail. At most `search.max_per_document` chunks of one document and `search.max_per_source` chunks of one source remain. Adjacent chunks of one document (ordinals that differ by 1) merge into one hit. The hit keeps the locator of the lowest ordinal and the rank sources of the highest-scoring chunk, including `rank_sources.rerank` when the reranker set it. Each hit records BM25 and vector rank and score when that list produced the chunk.

Filters are kinds, inclusive publication dates, topic slugs (every slug must match), sources, language, provider, and document ids. They are applied inside both candidate queries. Empty filters are omitted. Invalid values are rejected before either query runs. `search.max_query_bytes` caps the trimmed query. The other limits are `search.bm25_limit` and `search.vector_limit` (each 1–500, default 100). `search.rerank_candidates` is how many fused rows are sent when a reranker is configured (20–150, default 40), and a fused list shorter than 20 rows skips the reranker entirely. The keys and their ranges are on the [configuration](/tributary/reference/configuration/) page.

One info log line per search records `took_ms`, candidate counts, `reranked`, and `degradation`. The rerank log records `total_tokens` and does not record the query or the key. The query text is debug only.

## Fusion and reranking, measured

Fusion is local and free: BM25 and vector each return a ranked list and RRF merges them by rank position. Reranking is a paid call that reads the query and each passage together.

Whether reranking earns its cost is a measurement, not an opinion, and `scripts/rerank-probe.sh` makes it:

```bash
export TRIBUTARY_TOKEN=...            # a token with chat:use
scripts/rerank-probe.sh               # built-in questions
scripts/rerank-probe.sh my-questions.txt
```

It runs each question twice — once through the reranker, once with `skip_rerank` on the request — and prints both orderings, the ids each one promoted or dropped, and how many questions changed order at all. `skip_rerank` is a diagnostic field on `POST /v1/search`; it is not a user preference, and it exists so this comparison needs no restart.

Read the output like this: identical orderings mean the reranker is buying nothing on this corpus, so `rerank.provider: none` is the cheaper choice. A different ordering means the second list is what a reader would have got for free — open the promoted chunks and judge whether they are better. If only the tail differs, the window is larger than `search.keep` and the extra passages were paid for and discarded. The two halves can return different numbers of hits even though nothing is dropped: the per-document and per-source caps are applied after ranking, so a reordering changes which passages survive them.

This measures ordering, not answer quality. To score answers, run the theory eval set with the reranker on and off and compare the judge's dimensions.

## Latency

On the 13-document sample corpus, with a fake embedder and no rerank, measured p50 of repeated searches is `p50_ms=34`. A larger proof reuses the scale database `tributary_t18scale` and loads only until a target chunk count. Set `TRIBUTARY_SCALE_PROOF=1` and run `TestScaleCorpusLatency`. The default target is 50,000 chunks (`TRIBUTARY_SCALE_CHUNKS` unset), about twenty minutes on a typical laptop and enough to assert warm p50 ≤ 300 ms without rerank. Set `TRIBUTARY_SCALE_CHUNKS=400000` for the full intent bar (expect hours). A run picks the existing `t18*` provider with the most chunks and resumes document ids from `scale-<n>` instead of reloading from zero.

Measured on 64,447 chunks (`provider=t18884fba`, fake embedder, no rerank, `tributary_t18scale`, x86_64): `scale_chunks=64447`, `p50_cold_ms=4`, `p50_warm_ms=5`, `p50_rerank_warm_ms=4` (fake reranker). The F02 ≤ 1.5 s rerank target applies to Voyage `rerank-3-lite` at operator discretion, not the fake reranker. Set `TRIBUTARY_SCALE_CHUNKS=400000` only after F02 merges for the full intent bar (expect hours).

A hit expands into a reading unit. An article is the whole article when the joined section text is at most 4000 approximate cl100k tokens, and otherwise the section that contains the hit, with no further cap. A book or report is the section that contains the hit. When that section is longer than 4000 tokens, the unit is a window of at most 4000 tokens around the hit. A transcript is every segment that overlaps the hit expanded by `reading.transcript_pad` on each side (default `120s`, from `0s` to `600s`), clamped so the window does not start before 0. A chapter that contains the hit replaces that window when selection is given one. The stored corpus has no chapter column, so expand does not supply one.

Every unit and every search hit carries a locator: `document_id`, plus either `section_path` with `char_start` and `char_end`, or `start_ms` and `end_ms`. Character offsets are Unicode code points in the normalized text. Merged hits keep the lowest-ordinal section path and the span from the earliest start to the latest end. The passage used for a link is the chunk texts in that order, joined by a blank line.

Deep links follow the kind. An article or other document uses its canonical URL and a text fragment (`#:~:text=`) from the passage's first and last words. `-`, `,`, and `&` are percent-encoded. A video or documentary on YouTube uses the query parameter `t` on watch URLs and `youtu.be`, and `start` on an `/embed` path. Any other media host, including Vimeo, uses a `#t=<seconds>` fragment. A podcast uses `#t=<seconds>` even when the media host is YouTube. Seconds are the hit start truncated to a whole second, and a negative start becomes 0. A book or report cites the title and the section path, and its deep link is the reader path `/read/{document id}` with repeated `section` query values and the character or time offsets. That path has no scheme or host. `links.deny_hosts` drops a link whose host equals a listed host or is a subdomain of one. The reader path is not checked against that list.

Passage search is exposed at `GET` and `POST /v1/search` ([search API](/tributary/reference/search-api/)) and at `POST /mcp` for MCP clients ([MCP tools](/tributary/reference/mcp/)).
