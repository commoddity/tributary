# Preserve paragraph structure through ingest and render it in the reader

**Status**: Hard maybe for v0-beta (not scheduled, not numbered)

## What

Preserve paragraph breaks (`\n\n`) from extracted HTML articles and PDF/EPUB
books through the ingest pipeline into `sections.text`, and render the reader
panel's passage text as multiple `<p>` paragraphs instead of one contiguous
block.

## Why

The right-side reader panel currently shows a passage as one long paragraph,
even when the original article or book was laid out in several paragraphs.
`ReaderPanel.vue` renders the text inside a single `<p class="whitespace-pre-wrap">`,
so any newline separators that survived ingest would already display — the
problem is that the boundaries were lost before storage.

## What exists today

- `sections.text` is a single `text` column (`backend/database/migrations/00001_schema.sql`);
  the ingest contract (`backend/contract/normalize.go:prose()`) already allows
  `\n\n` between paragraphs.
- HTML articles are extracted with Trafilatura (`backend/corpus/html_strategies.go`,
  `backend/corpus/html_defer.go`); every article section in the live corpus has
  zero newline characters.
- PDF/EPUB books flatten token blocks with
  `strings.Join(strings.Fields(...), " ")` in `backend/corpus/extract_pdf.go`
  and `extract_epub.go`, collapsing paragraph breaks.
- `documents` keeps `canonical_url`, `media_url`, `provider_id`, and
  `external_id`, so originals can be re-fetched.
- `backend/corpus/` extractors and `frontend/src/components/ReaderPanel.vue`
  (word/character highlights are offset-based over the current text).

## Sketch

- Fix extraction to emit `\n\n` between prose blocks in the HTML strategy and
  in the PDF/EPUB richdoc walkers, without changing chunk boundaries or offsets.
- Update `ReaderPanel.vue` to split passage text on `\n\n` into `<p>` elements
  while preserving exact character offsets for citation highlights.
- **No backfill from stored text**: the paragraph boundaries are gone once
  collapsed. Recovering them for an existing corpus requires re-fetching each
  original source and re-ingesting it (sections replaced, chunks re-embedded,
  paid embedding pass over ~12.7k documents). Decide whether v0-beta ships
  extraction + rendering for future ingests only, or also a re-ingest path.

## Open questions

- Ship extraction + reader rendering for new ingests only, or provide a
  re-ingest/refresh command that updates an existing document in place?
- Can a light heuristic (sentence-length line-wrap detection) recover anything
  for already-ingested articles, or is that not worth the quality risk?
- Does the chunker/embedding step change quality or cost when sections contain
  paragraph breaks?
- Do highlights across paragraph boundaries need special handling in
  `ReaderPanel.vue`?

## Related ideas

- [`styling-improvements.md`](styling-improvements.md) — reader panel polish.
