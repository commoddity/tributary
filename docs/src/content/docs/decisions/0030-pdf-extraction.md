---
title: PDF text extraction
description: Pure-Go PDF readers now recover text and headings, so no Python PDF tool is needed.
sidebar:
  order: 30
---

## Context

Corpus import accepts a book only when its canonical URL serves a downloadable EPUB or PDF, so PDF is a first-class input. Decision 3 named `giraffesyo/pdf` and kept docling as an optional sidecar for PDF books, because the assumption at the time was that nothing in Go could recover a PDF's chapter structure and that a Python tool was the only route to it.

That assumption was tested rather than assumed. A probe ran four candidate libraries against a real eight-page, two-column, TeX-typeset paper and compared what each recovered:

| Library | Version | Licence | Text | Headings | Paragraphs | Tables |
| --- | --- | --- | --- | --- | --- | --- |
| `go-pdfkit/document` | v0.2.0 | BSD-3-Clause | Yes | Yes, with levels | Yes | Yes |
| `go-pdfkit/latex` | v0.4.1 | BSD-3-Clause | Yes | Yes, `\section`/`\subsection` | Yes | n/a |
| `sarek_pdf` | pseudo-version | unknown | Yes | Yes, all one level | Yes | Yes |
| `giraffesyo/pdf` | v0.9.0 | Apache-2.0 | Yes | No | No | No |

The result reversed the earlier assumption. `go-pdfkit/document` recovered the document's own section numbering and levels from the page geometry, with no Python, no model weights and no CGO.

## Decision

PDF text and structure come from **`github.com/go-pdfkit/document`** (BSD-3-Clause), built on `github.com/go-pdfkit/reader` (BSD-3-Clause). It reads a PDF back as a document rather than as text, returning a neutral typed tree: `richdoc.Heading` with a level, `richdoc.Paragraph`, `richdoc.List`, `richdoc.Table`. Headings are inferred from text set larger than the body size, where the body size is the one the document uses for the most characters across all pages; paragraph breaks from a gap wider than the lines' own leading. Both are judgements, not facts in the file, and both are bounded by a `Limits` struct so a caller can tune them.

The docling sidecar is dropped. There is no Python PDF tool in the stack, no 4.4 GB image, no model weights to download, and no sidecar to configure. `giraffesyo/pdf` is dropped as well: it extracts text but reports only positioned glyphs, so a book imported through it would have no chapters, and a chapter-level citation is a stated requirement.

`go-pdfkit/latex` is kept as a documented alternative, not a dependency. It does the same reconstruction and additionally recovers mathematics, which matters if a corpus ever contains mathematical books, but its output is LaTeX source rather than a document tree.

`sarek_pdf` is rejected. Its API is attractive and it worked on the probe, but it is an unpublished pseudo-version with no module tags and no release history, which is not a dependency to build a feature on.

## Consequences

The importer stays a single static `CGO_ENABLED=0` binary with no external service. A PDF book yields real `sections` with chapter titles, so the citation rule in [0029](/tributary/decisions/0029-source-links/) is satisfiable for books without a sidecar.

The structure is an inference and the package says so. It does not read ruled lines, multi-column reading order, footnotes, or pages whose text was drawn out of order. On the two-column probe, sibling subsection headings on one row collapsed into a single heading, and some heading levels were one step off. This is acceptable for retrieval and for a chapter-level citation: a chapter title is recovered correctly and a wrong level is cosmetic. It would not be acceptable as a faithful reproduction of the book, which the importer does not claim to produce.

Extraction is now pure and offline, so its tests need no server, no container and no network: a fixture PDF goes in and a document tree comes out. That removes the one part of the import pipeline that could not be tested in `make verify`.

Intent: [F06](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F06.md) decision 3.
