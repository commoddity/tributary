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

Extraction is an adapter interface, not a per-site scraper. A pure-Go default covers HTML, EPUB and plain text. An optional sidecar reached by a configured base URL, mirroring the embedding server, supplies trafilatura-grade web extraction and PDF text. Adapters are chosen per locator kind and content, never per host name.

Every item except `kind: other` must resolve a canonical URL, and the importer refuses a `book` whose URL does not serve a downloadable EPUB or PDF. The URL is what makes a citation linkable back to the full original.

Resume state and the extraction fingerprint are a local file outside the repository, keyed per item. The database schema does not grow for the importer's bookkeeping.

## Consequences

The server keeps its no-fetch property, so the SSRF surface of the HTTP process is unchanged. The importer is the one place that talks to the open web, and its guards (http and https only, private and loopback ranges denied, the outbound deny list, timeouts, bounded bodies, no cross-host redirect) are tested there.

Re-running a manifest is cheap: an unchanged fingerprint skips extraction and embedding, and a killed run resumes. A bad item is reported and skipped, so one dead link does not sink a batch of a thousand.

The manifest is the only place a locator's meaning comes from. Nothing derives a locator from a document's `provider`, and the repository ships a neutral example manifest only. Real manifests, caches and corpus text stay outside tracked files.

Intent: [F06](https://github.com/commoddity/tributary/blob/main/planning/intents/F06.md) decisions 1 through 7.
