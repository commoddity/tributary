---
title: Corpus import
description: A separate binary fetches and extracts, the server never does, and the manifest is the operator contract.
sidebar:
  order: 28
---

## Context

F01 to F05 assumed a provider that had already extracted text and pushed contract JSON through `/v1/documents`. The operator of a local instance is also the provider of its corpus, so the step before ingest was missing: turn a list of articles, books, podcast episodes and videos into validated documents. Doing that inside the server would give the HTTP process the ability to fetch arbitrary URLs, which the retrieval and security decisions deliberately avoid.

## Decision

Corpus import is a second binary, `cmd/tributary-import`, built from the same module. It shares `internal/contract` and `internal/chunk` with the server and writes documents over HTTP to `PUT /v1/documents`, exactly as the `push` command does. The server never fetches a URL. The importer does, inside the new `internal/corpus` package.

The operator contract is a hand-edited manifest. An item is a locator (`url` or `file`) plus optional metadata overrides. The manifest resolves to a cached normalized intermediate outside the repository, and the intermediate emits contract JSON. One layer is for the operator to edit; the other is for the importer to reuse.

Extraction is an adapter interface, not a per-site scraper. Adapters are chosen per locator kind and content, never per host name. Every default adapter is pure Go and CGO-free, so the importer stays a single static binary:

- **HTML** — `github.com/markusmobius/go-trafilatura/v2` (Apache-2.0), the native Go port of the Python trafilatura the operator already uses elsewhere. It returns the content tree, text and metadata (including JSON-LD, dates and language), and as a library it never fetches, so the importer's guarded client remains the only thing that touches the network.
- **EPUB** — `archive/zip` plus XHTML, ordered by the OPF spine.
- **PDF** — `github.com/giraffesyo/pdf` (Apache-2.0, zero dependencies), which reads the text layer with glyph positions. It labels no headings and no paragraphs, so it yields text only.
- **Plain text** — one section.

Docling is an optional sidecar, reached by a configured base URL and absent by default, in the same shape as the embedding server. It is used for PDF books, because it is the only candidate that recovers heading hierarchy from PDF bookmarks, heading numbering and font style, which is what a chapter-level citation needs. Without it a PDF book imports as one flat section and its citation degrades to the title alone. A configured but unreachable sidecar fails that item rather than silently falling back, so extraction quality never changes without the operator knowing.

Rejected for this decision, with reasons, so the question does not reopen:

- `github.com/go-shiori/go-readability` — archived 2025-12-30. The maintained fork `codeberg.org/readeck/go-readability/v2` remains a fallback if a second HTML strategy is ever wanted.
- `pdfcpu` — a manipulation and validation tool; text extraction is still unimplemented upstream.
- `ledongthuc/pdf` — extracts nothing from Form XObjects and produces replacement characters on Identity-H fonts, both common in real exports.
- marker-pdf — Apache-2.0 code over OpenRAIL-M weights with revenue, funding and non-compete clauses, plus a GPU for usable throughput.
- Firecrawl, LlamaParse, Reducto, Unstructured — hosted parsers. They send the corpus to a third party, cost money per page, and none can run in this local, no-paid-API-in-tests setup. Their output quality is not in question; the deployment model is.

Every item except `kind: other` must resolve a canonical URL, and the importer refuses a `book` whose URL does not serve a downloadable EPUB or PDF. The URL is what makes a citation linkable back to the full original.

Resume state and the extraction fingerprint are a local file outside the repository, keyed per item. The database schema does not grow for the importer's bookkeeping.

## Consequences

The server keeps its no-fetch property, so the SSRF surface of the HTTP process is unchanged. The importer is the one place that talks to the open web, and its guards (http and https only, private and loopback ranges denied, the outbound deny list, timeouts, bounded bodies, no cross-host redirect) are tested there.

Re-running a manifest is cheap: an unchanged fingerprint skips extraction and embedding, and a killed run resumes. A bad item is reported and skipped, so one dead link does not sink a batch of a thousand.

The manifest is the only place a locator's meaning comes from. Nothing derives a locator from a document's `provider`, and the repository ships a neutral example manifest only. Real manifests, caches and corpus text stay outside tracked files.

The extraction stack adds no second runtime. The Go trafilatura port replaces the Python tool the project originally assumed, so the common case is one binary with no sidecar, a container, or a version pin that can drift. Docling is the one exception and it is opt-in: a 4.4 GB CPU image that downloads model weights on first run, which is why it can never become a `make verify` dependency and why every extraction test except its own client test runs offline.

Intent: [F06](https://github.com/commoddity/tributary/blob/main/planning/intents/F06.md) decisions 1 through 7.
