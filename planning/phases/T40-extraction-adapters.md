# T40 — Extraction adapters

**Status**: Planned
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
four pure-Go adapters (HTML via the Go trafilatura port, EPUB via ZIP plus XHTML,
PDF via a document-tree reader, plain text), the optional book provenance the
adapters may read from front matter, and the fetch guards. It follows T39
because it consumes the manifest's resolved locators, and precedes T41, which
sequences extraction per item.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-03 | created | — | Pending | stub seeded with the F06 insertion | |
| 2026-12-03 | planned | Pending | Planned | extraction plan written; 4 slices; toolchain bump approved | agent |

## Requirements

- [ ] Extractor interface: given a resolved locator and its metadata, return the document body as either ordered `sections` or timed `segments`, never both, matching the contract's content rule (F06 D3).
- [ ] Pure-Go adapters: HTML to readable article text, EPUB to ordered sections from the spine, PDF to text, plain text to one section. Each is selected by locator kind and content, not by host name (F06 D3).
- [ ] HTML adapter uses `github.com/markusmobius/go-trafilatura/v2` for main-content extraction plus metadata (`title`, `author`, `date`, `language`, JSON-LD); it takes bytes the guarded fetcher already downloaded and never fetches a URL itself (F06 D3).
- [ ] PDF adapter uses `github.com/go-pdfkit/document` to read a PDF back as a typed document tree and map its blocks to `sections`: `richdoc.Heading` with a level becomes a section boundary, `richdoc.Paragraph` and `richdoc.List` become section text, `richdoc.Table` becomes text in place (F06 D3).
- [ ] PDF heading inference is treated as what it is — a judgement from font size and spacing, not a fact in the file. `document.Limits` is left at its defaults unless a fixture proves otherwise, and the adapter records nothing that claims more structure than the package provides (F06 D3, 0030).
- [ ] A PDF with no text layer (a scan) yields an empty result that the caller can distinguish from a failure, rather than plausible-looking noise; it is a per-item error naming the item as scanned (F06 D3).
- [ ] Fetch guards for `url` locators: http and https only, deny private and loopback address ranges, honour the deny-host list already used for outbound citation links, bounded timeout, bounded response size, and no cross-host redirect (F06 D3).
- [ ] A `book` item is accepted only when its canonical URL serves a downloadable EPUB or PDF (content type or extension); anything else is a typed per-item error (F06 D4).
- [ ] Extraction never logs document text; errors name the item and the failure stage only (F06 D8).
- [ ] Every adapter result is normalizable into a contract `Document` with the metadata overrides applied, so T41 can emit JSON without a second transformation (F06 D2, D3).

- [ ] Books may carry optional `translator` and `edition` when the adapter can read them from EPUB or PDF front matter with confidence, or when the manifest overrides them. Never inferred, never required, and never applied to non-book kinds (F06 D7).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `internal/corpus/extract.go`, `internal/corpus/extract_html.go`, `internal/corpus/extract_epub.go`, `internal/corpus/extract_pdf.go`, `internal/corpus/fetch.go`, with tests beside each.
- Spokes: `go.mdc`, `ingest.mdc`, `corpus-import.mdc`, `epub.mdc` (writing EPUB only — reading is decided here), `security.mdc` (SSRF), `idna.mdc` (host normalization).
- Reuse `internal/reading/links.go` host normalization and deny-list semantics rather than writing a second matcher.
- Dependencies, all pure Go and `CGO_ENABLED=0`: `github.com/markusmobius/go-trafilatura/v2` v2.2.6 (Apache-2.0, Go 1.26.0) and `github.com/go-pdfkit/document` v0.2.0 (BSD-3-Clause) with its `go-pdfkit/reader` and `go-richdoc/richdoc` transitives. Re-confirm pins and licences during `/task-1-plan`, then record them with their `Docs:` URLs in `corpus-import.mdc`.
- Decided by measurement, not reputation: a probe on a real eight-page two-column paper is in [0030](/tributary/decisions/0030-pdf-extraction/). `go-pdfkit/document` recovered 12 headings with levels and 12 paragraphs; `giraffesyo/pdf` recovered text only; `sarek_pdf` also worked but is an untagged pseudo-version.
- Recorded as rejected in 0028 and 0030: `go-shiori/go-readability` (archived), `pdfcpu` (no text extraction), `ledongthuc/pdf` (Form XObject and Identity-H failures), `giraffesyo/pdf` (text only, no headings), `sarek_pdf` (unpublished pseudo-version), marker-pdf (OpenRAIL-M weights), docling (4.4 GB sidecar, no longer needed once a pure-Go reader recovered headings), and the hosted parsers Firecrawl, LlamaParse, Reducto and Unstructured (corpus leaves the machine, paid API).
- Toolchain: `github.com/go-pdfkit/reader` declares `go 1.27.4`, above this repo's `go 1.27`. The first sub-commit raises `go.mod` to `go 1.27.4` so the automatic toolchain switch applies, and the build step must run with `CGO_ENABLED=0` (verified: it builds and runs a real PDF). Check the CI matrix and the `golang:1.27` Docker pin still resolve before committing, since the image tag is digest-pinned.
- Pitfall: EPUB spine filename order is not reading order; read the OPF.
- Pitfall: PDF structure is inferred, so tests assert section boundaries and titles, never exact heading levels. A fixture with a two-column layout and numbered sections is the realistic case; do not tune on a single-column synthetic file.
- Reference: `planning/intents/F06.md` decisions 3, 4, 7 (book provenance), 8.

## Execution plan (filled by /task-1-plan)

**Date:**
**Codebase snapshot:**
**Feature:** F06
**Execute model:** medium/small (default) | large (only if justified)
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- Goal: a pure adapter layer in `internal/corpus` that turns a resolved `Item` into a contract `Document` body (ordered `sections` xor timed `segments`). Includes the guarded HTTP fetcher for `url` items. No database, no `cmd/` binary.
- Depends on `T39`'s `Item` (from `internal/corpus/load.go`). Read it first.
- New files: `internal/corpus/extract.go` (interface + dispatch), `extract_html.go`, `extract_epub.go`, `extract_pdf.go`, `extract_text.go`, `fetch.go`, and tests beside each, plus fixtures under `internal/corpus/testdata/`.
- Reuse, do not reinvent: `contract.ValidURL` (T39) for URL rules, `internal/reading/links.go`'s `normalizeHost` for host comparison, and `cfg.LinksDenyHosts` as the deny list the guards honour.

### Reality check
- `internal/corpus` exists with the loader only (confirmed). No extractors.
- `contract.Document` has `Sections []Section` and `Segments []Segment`, exactly one non-nil; `contract.Normalize` fills char offsets. Build the body, then let `contract.Validate` judge it — never hand-roll a body the contract would reject.
- `go-trafilatura/v2` v2.2.6 returns `*ExtractResult{ContentNode, ContentText, Metadata{Title, Author, Date, Language, …}}`. It does **not** fetch.
- `go-pdfkit/document` v0.2.0 returns `*richdoc.Document` with `Blocks []richdoc.Block`; concrete types are **values** (`richdoc.Heading`, not `*richdoc.Heading`) — a pointer type switch silently matches nothing. Established the hard way in the probe.
- Toolchain: `go-pdfkit/reader` needs `go >= 1.27.4`; this repo declares `go 1.27`. The bump is approved. `go.mod` goes to `go 1.27.4`.

### Steps
1. Raise `go.mod` to `go 1.27.4` and add the two modules (`go get`); confirm `CGO_ENABLED=0 go build ./...`. → verify: build succeeds and `go test ./internal/contract/` still passes.
2. Write dependency spokes: extend `.cursor/rules/corpus-import.mdc` with the two verified pins (already recorded from the probe) and confirm the Docs URLs were opened (they were, this session). → verify: `wc -l .cursor/rules/corpus-import.mdc` stays under ~60 lines; if not, compress.
3. Behavior change: write failing tests for the extractor interface and each adapter's happy path (HTML fixture → sections with text; EPUB fixture → spine-ordered sections; PDF fixture → sections from headings; text → one section). → verify: tests fail with "undefined: Extract".
4. Implement `Extract` dispatch on `Item.Kind` + locator: HTML (URL or file), EPUB (file), PDF (file or URL), text (file), `other` passthrough. → verify: step 3 passes.
5. Behavior change: failing tests for the fetch guards (`http`/`https` only, private range, loopback, deny-listed host, oversized body, timeout, cross-host redirect, book content type not EPUB/PDF). → verify: each fails for the intended reason.
6. Implement `fetch.go` with those guards; wire the book content-type check. → verify: step 5 passes.
7. Behavior change: failing test for a scanned PDF (no text layer) producing a typed error, distinguishable from a parse failure. → verify: fails first.
8. Implement the empty-text check; return a `ScannedPDFError`. → verify: it passes.
9. Behavior change: failing test that the built body passes `contract.Validate` for one fixture per kind, including `translator`/`edition` carried from the manifest item onto the book document. → verify: fails first.
10. Implement the manifest-item → `contract.Document` mapping (metadata overrides applied, provenance carried). → verify: passes, and `make verify` green.

### Tests to add
- `TestExtractHTML` — fixture HTML with nav and script; assert body text excludes them and sections are non-empty.
- `TestExtractEPUB` — fixture EPUB whose OPF spine order differs from filename order; assert reading order follows the spine.
- `TestExtractPDF` — fixture PDF with numbered sections; assert a section exists per heading title, in order, `level >= 1` and never an exact level.
- `TestExtractPDFScanned` — a PDF with no text layer returns `ScannedPDFError`.
- `TestExtractText` — plain file becomes exactly one section.
- `TestFetchGuards` — table over the seven guard cases.
- `TestBookContentType` — EPUB content type accepted, `text/html` rejected.
- `TestDocumentFromItem` — each kind's body validates via `contract.Validate`, and a book carries `translator`/`edition`.

### Commit subjects
1. `F06 T40 S1 Raise the toolchain for the PDF reader.`
2. `F06 T40 S2 Extract article and book bodies with pure-Go adapters.`
3. `F06 T40 S3 Guard outbound fetches and reject non-book downloads.`
4. `F06 T40 S4 Build contract documents from resolved items.`

### Verify commands
- `CGO_ENABLED=0 go build ./...`
- `go test ./internal/corpus/`
- `make verify`

### Risks / pitfalls
- Pointer vs value type switch on `richdoc.Block` matches nothing; use value cases.
- `go-trafilatura` is a library; never call its CLI downloader. Feed it bytes the guard already fetched.
- Do not assert exact PDF heading levels — the level is inferred from font size. Assert title and order only.
- The deny list comes from config, so the fetcher takes it as an argument; do not read the environment here (`go.mdc`: only `internal/config` reads env).
- Bound the response body with `io.LimitReader` **and** check `Content-Length` when present; a missing length must still be bounded.
- EPUB reading is not `epub.mdc`'s subject (that is writing); read the OPF directly and say so in a comment.
- The PDF adapter must not log or return page text in an error message (`D8`).

### Pause points
- none — the toolchain bump is approved by the human and `git revert` handles it.

### Out of scope
- `cmd/tributary-import` and the cache/resume state (`T41`).
- Contract schema changes for provenance (`T42`).
- Any export endpoint (`T43`).
- OCR. A scanned PDF is a named failure, not an OCR job.

## Test Plan

- Fake extractor tests for the interface contract (sections xor segments, ordered, non-empty).
- HTML adapter: a fixture page yields readable body text with script and navigation removed, plus title and language metadata.
- EPUB adapter: a fixture EPUB yields sections in spine order with their titles.
- PDF adapter: a fixture PDF with a text layer and numbered sections yields `sections` whose titles match the document's own headings; a scanned PDF with no text layer yields a distinguishable empty result rather than garbage.
- PDF heading levels are asserted loosely (a section exists with the right title and order, `level >= 1`), because the package infers levels from font size.
- Fetch guard tests: private range, loopback, deny-listed host, cross-host redirect, oversized body, and a timeout each rejected.
- Book download test: an EPUB content type accepted; an HTML page rejected.
- Log test: extraction errors and progress contain no document text.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] An article URL, an EPUB file, a PDF file, and a plain text file each extract to a contract-shaped body.
- [ ] An article page yields clean main text through the Go trafilatura port, with no Python runtime in the stack.
- [ ] A PDF book yields `sections` with its own chapter titles, so a chapter-level citation works with no sidecar, container or model download.
- [ ] A scanned PDF with no text layer fails that item with a clear reason instead of importing an empty document.
- [ ] Every dependency builds with `CGO_ENABLED=0`, and `make verify` needs no network, container or external service.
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
