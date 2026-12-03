# T40 — Extraction adapters

**Status**: Pending
**Feature**: F06
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T39
**Next**: T41
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: manifest → extracted text → searchable document. This task proves the
extraction step: a resolved locator becomes structured `sections` or `segments`
text under a narrow adapter interface. It delivers the extractor interface, the
three pure-Go adapters (HTML via the Go trafilatura port, EPUB via ZIP plus
XHTML, PDF via a glyph reader), the optional docling client for PDF books, and the
fetch guards. It follows T39 because it consumes the manifest's resolved locators,
and precedes T41, which sequences extraction per item.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-03 | created | — | Pending | stub seeded with the F06 insertion | |

## Requirements

- [ ] Extractor interface: given a resolved locator and its metadata, return the document body as either ordered `sections` or timed `segments`, never both, matching the contract's content rule (F06 D3).
- [ ] Pure-Go adapters: HTML to readable article text, EPUB to ordered sections from the spine, PDF to text, plain text to one section. Each is selected by locator kind and content, not by host name (F06 D3).
- [ ] HTML adapter uses `github.com/markusmobius/go-trafilatura/v2` for main-content extraction plus metadata (`title`, `author`, `date`, `language`, JSON-LD); it takes bytes the guarded fetcher already downloaded and never fetches a URL itself (F06 D3).
- [ ] PDF adapter uses the pure-Go `giraffesyo/pdf` text layer to emit a single flat section, because it reports glyphs and labels no headings. It supplies text only; chapter structure comes from the docling path below (F06 D3).
- [ ] Docling sidecar client: one configurable base URL (default: unset) used **only** for PDF books, requesting Markdown or HTML output, mapping its heading hierarchy to `sections`. Unset means the PDF adapter's flat section. Configured but unreachable, or a non-success status, is a typed per-item error and never a silent fallback to lower-quality extraction (F06 D3).
- [ ] Sidecar responses are bounded like any other fetch: timeout, size cap, and no redirect off the configured host; the API key, when set, comes from the environment and is never logged (F06 D3, D7).
- [ ] Fetch guards for `url` locators: http and https only, deny private and loopback address ranges, honour the deny-host list already used for outbound citation links, bounded timeout, bounded response size, and no cross-host redirect (F06 D3).
- [ ] A `book` item is accepted only when its canonical URL serves a downloadable EPUB or PDF (content type or extension); anything else is a typed per-item error (F06 D4).
- [ ] Extraction never logs document text; errors name the item and the failure stage only (F06 D7).
- [ ] Every adapter result is normalizable into a contract `Document` with the metadata overrides applied, so T41 can emit JSON without a second transformation (F06 D2, D3).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `internal/corpus/extract.go`, `internal/corpus/extract_html.go`, `internal/corpus/extract_epub.go`, `internal/corpus/extract_pdf.go`, `internal/corpus/docling.go`, `internal/corpus/fetch.go`, with tests beside each.
- Spokes: `go.mdc`, `ingest.mdc`, `corpus-import.mdc`, `epub.mdc` (writing EPUB only — reading is decided here), `security.mdc` (SSRF), `idna.mdc` (host normalization), `local-stack.mdc` if a Compose docling profile is added.
- Reuse `internal/reading/links.go` host normalization and deny-list semantics rather than writing a second matcher.
- Dependencies, all pure Go and `CGO_ENABLED=0`: `github.com/markusmobius/go-trafilatura/v2` v2.2.6 (Apache-2.0, Go 1.26.0) and `github.com/giraffesyo/pdf` v0.9.0 (Apache-2.0, zero dependencies, Go 1.27.3). Re-confirm both pins and licences during `/task-1-plan`, then record them with their `Docs:` URLs in `corpus-import.mdc`.
- Rejected for this task, recorded in ADR 0028: `github.com/go-shiori/go-readability` (archived 2025-12-30; the maintained fork is `codeberg.org/readeck/go-readability/v2` v2.1.3 if a second HTML strategy is ever wanted), `pdfcpu` (no text extraction), `ledongthuc/pdf` (breaks on Form XObjects and Identity-H fonts), marker-pdf (OpenRAIL-M weights with revenue and non-compete clauses), and the hosted parsers Firecrawl, LlamaParse, Reducto and Unstructured (corpus leaves the machine, paid API).
- Pitfall: EPUB spine order is not filename order; read the OPF.
- Pitfall: docling is a 4.4 GB CPU image that downloads model weights on first run, so it stays an opt-in operator choice and never a `make verify` dependency. Tests use an `httptest` fake.
- Reference: `planning/intents/F06.md` decisions 3, 4, 7.

## Execution plan (filled by /task-1-plan)

**Date:**
**Codebase snapshot:**
**Feature:** F06
**Execute model:** medium/small (default) | large (only if justified)
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- …

### Steps
1. … → verify: …
2. Behavior change: failing test → verify: it fails for the intended reason
3. Implementation → verify: the test passes

### Tests to add
- …

### Commit subjects
1. `Fnn Tnn S1 One imperative sentence.`

### Verify commands
- `make verify`

### Risks / pitfalls
- …

### Pause points
- none

### Out of scope
- …

### Execute model recommendation
- medium/small (default) | large — rationale: …

## Test Plan

- Fake extractor tests for the interface contract (sections xor segments, ordered, non-empty).
- HTML adapter: a fixture page yields readable body text with script and navigation removed, plus title and language metadata.
- EPUB adapter: a fixture EPUB yields sections in spine order with their titles.
- PDF adapter: a fixture PDF with a text layer yields one flat section, and a PDF with no text layer yields an empty, detectable result rather than garbage.
- Docling client: an `httptest` server returning success with Markdown headings, a non-success status, a timeout, and an oversized body; each produces the documented outcome, and the unreachable case is an error rather than a fallback.
- Fetch guard tests: private range, loopback, deny-listed host, cross-host redirect, oversized body, and a timeout each rejected.
- Book download test: an EPUB content type accepted; an HTML page rejected.
- Log test: extraction errors and progress contain no document text.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] An article URL, an EPUB file, a PDF file, and a plain text file each extract to a contract-shaped body.
- [ ] An article page yields clean main text through the Go trafilatura port, with no Python runtime in the stack.
- [ ] With no docling base URL configured a PDF book imports with one flat section; with docling configured it imports with chapters from the heading hierarchy, and an unreachable docling fails that item loudly instead of degrading.
- [ ] Both new dependencies build with `CGO_ENABLED=0`, and `make verify` never needs the network or a sidecar container.
- [ ] Private and loopback addresses and deny-listed hosts are refused before any body is read.
- [ ] A `book` whose URL does not serve an EPUB or PDF is a per-item error.
- [ ] No log line contains extracted text.
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F06 T40 Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

*(Filled by `/task-2-execute`; re-confirmed by `/task-3-complete`)*

## Files Modified

*(Filled by `/task-2-execute`)*

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| | | |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

*(Filled by `/task-3-complete` — runnable commands and what to look for, or
`Nothing to test — <why>`)*

## Learnings

*(Filled by `/task-3-complete` / dialectic — link rule entries)*

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*
