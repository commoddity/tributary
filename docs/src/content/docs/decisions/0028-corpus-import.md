---
title: Corpus import
description: A separate binary fetches and extracts, the server never does, and the manifest is the operator contract.
sidebar:
  order: 28
---

## Context

F01 to F05 assumed a provider that had already extracted text and pushed contract JSON through `/v1/documents`. The operator of a local instance is also the provider of its corpus, so the step before ingest was missing: turn a list of articles, books, podcast episodes and videos into validated documents. Doing that inside the server would give the HTTP process the ability to fetch arbitrary URLs, which the retrieval and security decisions deliberately avoid.

## Decision

Corpus import is a second binary, `backend/cmd/tributary-import`, built from the same module. It shares `backend/contract` and `backend/chunk` with the server and writes documents over HTTP to `PUT /v1/documents`, exactly as the `push` command does. The server never fetches a URL. The importer does, inside the new `backend/corpus` package.

The operator contract is a hand-edited manifest. An item is a locator (`url` or `file`) plus optional metadata overrides. The manifest resolves to a cached normalized intermediate outside the repository, and the intermediate emits contract JSON. One layer is for the operator to edit; the other is for the importer to reuse.

Extraction is an adapter interface, not a per-site scraper. Adapters are chosen per locator kind and content, never per host name. Every adapter is pure Go and CGO-free, so the importer stays a single static binary with no sidecar, container or second runtime:

- **HTML** — `github.com/markusmobius/go-trafilatura/v2` (Apache-2.0), the native Go port of the Python trafilatura the operator already uses elsewhere. It returns the content tree, text and metadata (including JSON-LD, dates and language), and as a library it never fetches, so the importer's guarded client remains the only thing that touches the network.
- **EPUB** — `archive/zip` plus XHTML, ordered by the OPF spine.
- **PDF** — `github.com/go-pdfkit/document` (BSD-3-Clause), which reads a PDF back as a typed document tree with headings, paragraphs, lists and tables. See [0030](/tributary/decisions/0030-pdf-extraction/) for the measurements that chose it over a Python sidecar.
- **Plain text** — one section.

Rejected for this decision, with reasons, so the question does not reopen:

- `github.com/go-shiori/go-readability` — archived 2025-12-30. The maintained fork `codeberg.org/readeck/go-readability/v2` remains a fallback if a second HTML strategy is ever wanted.
- `pdfcpu` — a manipulation and validation tool; text extraction is still unimplemented upstream.
- `ledongthuc/pdf` — extracts nothing from Form XObjects and produces replacement characters on Identity-H fonts, both common in real exports.
- `giraffesyo/pdf` — hardened and dependency-free, but it reports positioned glyphs and labels no headings, so a PDF book would import without chapters.
- `sarek_pdf` — recovered headings on the probe, but it is an untagged pseudo-version with no release history.
- marker-pdf — Apache-2.0 code over OpenRAIL-M weights with revenue, funding and non-compete clauses, plus a GPU for usable throughput.
- docling — the best PDF structure available, but a 4.4 GB Python sidecar with model weights, and no longer necessary once a pure-Go reader recovered headings.
- Firecrawl, LlamaParse, Reducto, Unstructured — hosted parsers. They send the corpus to a third party, cost money per page, and none can run in this local, no-paid-API-in-tests setup. Their output quality is not in question; the deployment model is.

Every item except `kind: other` must resolve a canonical URL, and the importer refuses a `book` whose URL does not serve a downloadable EPUB or PDF. The URL is what makes a citation linkable back to the full original.

Book metadata gains optional `translator` and `edition`. They are filled only when extraction reads them from EPUB or PDF front matter with confidence, or when the manifest overrides them, and they apply to books only: an article's provenance is its own URL. Absent is valid everywhere and nothing is inferred. This is a bonus, not a gate — no success criterion depends on it — because a wrong translator is worse than a missing one, and for a translation-heavy corpus it is actively misleading.

Resume state and the extraction fingerprint are a local file outside the repository, keyed per item. The database schema does not grow for the importer's bookkeeping.

## Consequences

The server keeps its no-fetch property, so the SSRF surface of the HTTP process is unchanged. The importer is the one place that talks to the open web, and its guards (http and https only, private and loopback ranges denied, the outbound deny list, timeouts, bounded bodies, no cross-host redirect) are tested there.

Re-running a manifest is cheap: an unchanged fingerprint skips extraction and embedding, and a killed run resumes. A bad item is reported and skipped, so one dead link does not sink a batch of a thousand.

The manifest is the only place a locator's meaning comes from. Nothing derives a locator from a document's `provider`, and the repository ships a neutral example manifest only. Real manifests, caches and corpus text stay outside tracked files.

The extraction stack adds no second runtime. The Go trafilatura port replaced the Python tool the project originally assumed, and a pure-Go PDF reader replaced the docling sidecar the earlier plan kept for chapter structure. The common case and the book case are both one binary with no container and no version pin that can drift.

Intent: [F06](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F06.md) decisions 1 through 8.
