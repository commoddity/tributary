---
title: Chunking
description: How documents become citation-sized chunks.
sidebar:
  order: 7
---

## Context

Search and citations need stable chunks that respect document structure.

## Decision

Text chunks target 400 tokens (configurable 300–500), do not overlap, and do not cross a section boundary. Paragraphs stay whole unless one paragraph exceeds the maximum, and then it splits on sentences. Transcripts use windows of whole segments of about 90 seconds (configurable 60–120) and keep start and end times plus the word timings in the window. Each chunk has a header used only for embedding and keyword text: kind, title, authors, source, date, and either the section path or the time range. The header is not shown to readers. Token counts use a fixed approximate tokenizer and are documented as approximate. Each chunk stores a chunker version and a SHA-256 of that version, the header, and the text. Re-ingest skips a chunk whose hash is unchanged.

## Consequences

A chunker change bumps the version so existing hashes miss and the chunk is rewritten. The header is a search aid, not a citation.

Intent: [F01](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F01.md) decision 11.
