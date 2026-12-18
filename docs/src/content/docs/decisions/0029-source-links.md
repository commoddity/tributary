---
title: Source links
description: Every item carries a canonical URL, and every citation can open the full original.
sidebar:
  order: 29
---

## Context

The reader preview shows a cited passage in the app. That is enough to judge an answer, but not enough to see the work it came from. A reader who wants the rest of the article, the chapter around a passage, or the episode a timestamp points into had no way out of the app. A book is the hard case: the preview is in-app text, while the citable original is a downloadable EPUB or PDF.

## Decision

`canonical_url` is required for every document whose kind is not `other`. An article's value is its page. A book's is a URL that serves a downloadable EPUB or PDF. A podcast's is the episode URL. A video's is the YouTube watch URL. The rule lives in `document.v1.json` and the hand-written validator, with no version bump: the project is local-only and no corpus existed when it landed.

The server, not the UI, decides every outbound link. `reading.Link` returns three values: the deep link into the in-app reader or player, the human citation string, and a `sourceLink` to the original. For a book the source link is the canonical download URL and the deep link is the reader. For the other kinds the two coincide. A deny-listed host yields an empty source link. The citation SSE event carries the field, and the UI renders an **Open Original** button from it and never builds a URL from a raw document URL.

A book citation always shows its title and chapter. The chapter is derived in the UI from the existing `locator.section_path`; no new server field is added.

## Consequences

Every citation is linkable to its full source next to the in-app preview, so a reader can always see the whole work. The importer enforces the file rule for books at ingestion, where a URL can actually be fetched and its content type checked; the contract enforces presence for everything else.

The deny list and outbound policy stay in one place, so a blocked host is blocked in every surface. Adding a new content kind means deciding what its canonical URL is, which is the point.

Intent: [F06](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F06.md) decision 4.
