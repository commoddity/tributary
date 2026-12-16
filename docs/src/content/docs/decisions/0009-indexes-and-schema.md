---
title: Indexes and schema v1
description: BM25, HNSW, and the first database schema.
sidebar:
  order: 9
---

## Context

Keyword and vector search share one Postgres database, and the schema has to cite a passage precisely.

## Decision

BM25 uses a ParadeDB `pg_search` index on chunk header plus text, with an English stemming tokenizer and phrase queries. Vectors are HNSW on `halfvec(1024)` with cosine distance, and iterative scans are enabled for filtered queries. Index build parameters are documented, and the index is rebuilt after a bulk load. Schema v1 stores providers, sources, documents, sections, segments, chunks, embeddings, embedding sets, topics, and ingest runs. A document is unique per provider and external id. Deleting a document cascades.

## Consequences

`tributary migrate` creates this schema from embedded goose migrations. English stemming is the v1 tokenizer. A second embedding set can exist beside the active one.

Intent: [F01](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F01.md) decisions 13, 14, and 15.
