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
pure-Go default adapters (HTML, EPUB, plain text), the optional trafilatura and
PDF sidecar client, and the fetch guards. It follows T39 because it consumes the
manifest's resolved locators, and precedes T41, which sequences extraction per
item.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-03 | created | — | Pending | stub seeded with the F06 insertion | |

## Requirements

- [ ] Extractor interface: given a resolved locator and its metadata, return the document body as either ordered `sections` or timed `segments`, never both, matching the contract's content rule (F06 D3).
- [ ] Pure-Go adapters: HTML to readable article text, EPUB to ordered sections from the spine, plain text to one section. Each is selected by locator kind and content, not by host name (F06 D3).
- [ ] Sidecar client: one configurable base URL serving both web-page extraction (trafilatura) and PDF text extraction; a missing or unreachable sidecar falls back to the pure-Go path or returns a typed error, chosen during `/task-1-plan` (F06 D3).
- [ ] Fetch guards for `url` locators: http and https only, deny private and loopback address ranges, honour the deny-host list already used for outbound citation links, bounded timeout, bounded response size, and no cross-host redirect (F06 D3).
- [ ] A `book` item is accepted only when its canonical URL serves a downloadable EPUB or PDF (content type or extension); anything else is a typed per-item error (F06 D4).
- [ ] Extraction never logs document text; errors name the item and the failure stage only (F06 D7).
- [ ] Every adapter result is normalizable into a contract `Document` with the metadata overrides applied, so T41 can emit JSON without a second transformation (F06 D2, D3).

- [ ] Books may carry optional `translator` and `edition` when the adapter can read them from EPUB or PDF front matter with confidence, or when the manifest overrides them. Never inferred, never required, and never applied to non-book kinds (F06 D7).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `internal/corpus/extract.go`, `internal/corpus/extract_html.go`, `internal/corpus/extract_epub.go`, `internal/corpus/sidecar.go`, `internal/corpus/fetch.go`, with tests beside each.
- Spokes: `go.mdc`, `ingest.mdc`, `corpus-import.mdc`, `epub.mdc`, `security.mdc` (SSRF), `idna.mdc` (host normalization), `local-stack.mdc` if a Compose sidecar profile is added.
- Reuse `internal/reading/links.go` host normalization and deny-list semantics rather than writing a second matcher.
- New dependencies: an EPUB reader and an HTML readability library. Prefer pure Go and no CGO; record the pins in `corpus-import.mdc` and mark them unverified until the docs are opened during execution.
- Pitfall: EPUB spine order is not filename order; read the OPF.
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
- HTML adapter: a fixture page yields readable body text with script and navigation removed.
- EPUB adapter: a fixture EPUB yields sections in spine order with their titles.
- Sidecar client: an `httptest` server returning success, a refusal, and a timeout; each produces the documented outcome.
- Fetch guard tests: private range, loopback, deny-listed host, cross-host redirect, oversized body, and a timeout each rejected.
- Book download test: an EPUB content type accepted; an HTML page rejected.
- Log test: extraction errors and progress contain no document text.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] An article URL, an EPUB file, and a plain text file each extract to a contract-shaped body.
- [ ] The sidecar is optional: with no base URL configured the pure-Go path runs, and the failure mode for an unsupported kind is documented.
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
