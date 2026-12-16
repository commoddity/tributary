---
title: Document contract and normalization
description: The v1 document shape and how text is stored.
sidebar:
  order: 4
---

## Context

Every provider has to push the same document shape, and the stored text has to be stable enough to hash and cite.

## Decision

A document has provider, external id, kind, title, authors, source, publication time, optional language, canonical URL, media URL, duration, topics, summary, and updated time. Content is either `sections` (plain text with a heading path) or `segments` (transcript times, optional speaker, optional word timings). Validation covers required fields, enums, monotonic non-overlapping segments, a configurable size limit, UTF-8, and non-empty content. A JSON Schema is committed and published with the contract page. Stored text is Unicode NFC, with whitespace collapsed inside paragraphs and paragraph breaks kept. Text is not lowercased.

## Consequences

Task T05 fills the [document contract](/tributary/reference/document-contract/) page and the schema. Providers convert HTML, EPUB, and PDF to text before the push. Search case-folding belongs to the BM25 tokenizer.

Intent: [F01](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F01.md) decisions 6 and 10.
