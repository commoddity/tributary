# T06 — Structure-aware chunkers

**Status**: Pending
**Feature**: F01
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T05
**Next**: T07
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

Turns normalized documents into chunks: section-bounded text chunks of ~400 tokens with whole paragraphs, and ~90 s transcript windows of whole segments that keep their time span and word timings. Each chunk gets a deterministic header (embedding and BM25 text only), a token count, `chunker_version` and `content_hash`. It is pure core after the contract (T05) and before storage (T07), whose `chunks` table mirrors this output. Golden files pin boundaries so idempotent re-ingest (T09) can trust the hashes.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] Text chunker: target 400 tokens (configurable 300–500), no overlap by default; never crosses a section boundary; paragraphs kept whole unless one paragraph exceeds the max, then split at sentence boundaries (F01 D11).
- [ ] Transcript chunker: windows of whole segments of ~90 s (configurable 60–120 s); never splits a segment; each chunk keeps `start_ms`/`end_ms` and the word timings of its span (F01 D11).
- [ ] Header per chunk: `kind | title | authors | source | date | section path`, or `| hh:mm:ss–hh:mm:ss` for transcripts; built deterministically; used only for embedding and BM25 (`search_text` = header + text), never shown to users (F01 D11, D13).
- [ ] Token counting: fixed approximate cl100k-style BPE via a pure-Go library (chosen during /task-1-plan; must build with `CGO_ENABLED=0`); counts documented as approximate (F01 D11).
- [ ] Each chunk stores `chunker_version` and `content_hash = sha256(chunker_version + header + text)` (F01 D11).
- [ ] Chunk locators: ordinal, section path + char offsets for text, `start_ms`/`end_ms` for transcripts (ingest.mdc chunking reference).
- [ ] Golden-file tests (document → expected boundaries, headers, locators) for each content kind — article (single section, empty path), book/report (section tree), podcast/video transcript — and edge cases: empty sections, giant paragraphs, transcripts with gaps, missing word timings (F01 Quality bar).
- [ ] Chunking config keys chosen during /task-1-plan, read via `internal/config`.

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Package: `internal/chunk`; goldens in `internal/chunk/testdata/` with an `-update` flag; input fixtures can reuse `internal/contract/testdata/`.
- Tokenizer library is a new dependency: needs a docs spoke or a README Dependencies row (go.mdc 9). Check its licence and the size of any embedded vocabulary.
- Pitfalls: *Re-push re-embeds unchanged content* (hash only `chunker_version + header + text`; no map order, no timestamps in headers) and *Transcript chunk loses its time span* (build windows from segments, carry first start and last end).
- Pitfalls: sentence splitting on abbreviations and decimals; a single sentence longer than the max needs a hard-split rule (chosen during /task-1-plan); empty sections produce no chunk; the header date format must be fixed (e.g. date only); a segment longer than the window becomes its own chunk.
- Reference: F01 D10, D11, D13.

## Execution plan (filled by /task-1-plan)

**Date:**
**Codebase snapshot:**
**Feature:** F01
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

- Proven without T07+: golden-file tests per content kind and per edge case; table-driven tests for header formatting, token-count bounds (every text chunk ≤ max unless a single unsplittable sentence), section-boundary and segment-boundary invariants, and hash stability (chunk twice → identical hashes; change one paragraph → only that chunk's hash changes).
- Commands: `make verify` (lint + tests, and build when the Makefile wires it), `go test ./internal/chunk/...`, `go test ./internal/chunk/... -update` only when a golden change is intended and reviewed
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] Golden files cover article, book/report and transcript inputs plus empty sections, giant paragraphs, transcript gaps and missing word timings
- [ ] No text chunk crosses a section boundary; no transcript chunk splits a segment; transcript chunks carry `start_ms`/`end_ms` and their word timings
- [ ] Headers match the D11 format exactly and are deterministic
- [ ] Chunking the same document twice yields identical `content_hash` values; editing one paragraph changes only the affected chunk hashes
- [ ] Docs site: Concepts → Chunking page (targets, header format, approximate token counts, `chunker_version`) is updated
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `Fnn Tnn Sn One sentence.`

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
