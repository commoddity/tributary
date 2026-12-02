---
title: Chunking
description: How a document becomes citation-sized chunks.
---

A normalized document becomes an ordered list of chunks. Articles, books, and reports are split on their sections. Podcasts, videos, and any other document that has transcript segments are split on those segments. The document kind does not choose the algorithm.

The chunker does not validate and does not normalize. Callers validate, then normalize, then chunk. Stored text is the normalized text.

## Targets

Text chunks pack whole paragraphs up to `chunk.max_tokens` (default 400, allowed 300–500). Transcript chunks pack whole segments into a window of `chunk.transcript_window` (default `90s`, allowed `60s`–`120s`). The window is the time from the first segment's start to the last segment's end, so a gap counts. Chunks do not overlap. There is no overlap setting.

A text chunk never crosses a section. A short section stays one chunk even when it is far below the maximum. An empty section produces no chunk.

A paragraph that exceeds the maximum splits at sentence boundaries. A sentence that still exceeds the maximum splits further. Each piece grows from the left until the first prefix over the maximum, then ends at the last space before that point, or at the longest prefix that fit when there is no space. Every resulting text chunk is at most `chunk.max_tokens`. A long run without spaces is slow to split. Abbreviations such as "Dr." and decimals such as "3.14" stay intact.

A transcript chunk never splits a segment. A segment longer than the window is its own chunk and keeps that segment's full time span. Each transcript chunk keeps `start_ms`, `end_ms`, and the word timings that fall in its span. Missing word timings stay missing.

## Header

Every chunk has a header used only for embedding and keyword search. Readers do not see it. The fields are kind, title, authors, source name, UTC date (`YYYY-MM-DD`), and either the section path or the time range. Fields are joined with ` | `. Authors are joined with `, `. Path items are joined with ` > `. An empty field is still present. An article with an empty section path ends with a space, because the last field is empty.

A book section:

`book | A Sample Book | Ada Lovelace, Grace Hopper | Example Press | 2020-06-15 | Part I > Chapter 1`

A transcript window uses an en dash and `hh:mm:ss` truncated toward zero:

`podcast_episode | A Sample Episode |  | Example Radio | 2021-03-04 | 00:00:00–00:00:02`

The search string is the header, a newline, and the chunk text.

## Counts, version, and hash

Token counts use a fixed cl100k-style tokenizer and are approximate. They count the chunk text, not the header. `chunker_version` is `v1`. The content hash is the SHA-256 of `v1`, a newline, the header, a newline, and the text, written as 64 lowercase hex digits. The same document chunks to the same hashes. A chunker change bumps the version.

## Locators

Ordinals start at 0 in reading order. A text chunk records the section path and half-open character offsets in Unicode code points, in the same coordinates as the normalized section offsets. A transcript chunk records `start_ms` and `end_ms` instead, and has no character offsets.

Configuration keys are on the [configuration](/tributary/reference/configuration/) page. The settled decision is [Chunking](/tributary/decisions/0007-chunking/). The input shape is the [document contract](/tributary/reference/document-contract/).
