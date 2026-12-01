# T05 — Document contract

**Status**: Pending
**Feature**: F01
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T04
**Next**: T06
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

Defines the v1 document contract as Go types plus a committed JSON Schema, with boundary validation that rejects each bad document with a machine code and a message, and pure normalization into a section tree (text) or segment list (transcripts). It is the first pure-core layer: the chunkers (T06), the schema (T07) and the ingest API (T09) all consume validated, normalized documents. No I/O, so it is fully table-testable.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] `internal/contract` Go types for document v1: `provider`, `external_id`, `kind` (`article` | `podcast_episode` | `video` | `book` | `report` | `documentary` | `other`), `title`, `authors[]`, `source` `{id, name, url}`, `published_at` (RFC 3339 or date), `language` (BCP 47, optional), `canonical_url` (nullable), `media_url` (nullable), `duration_s` (nullable), `topics[]` `{slug, name, category}`, `summary` (optional), `updated_at` (F01 D6).
- [ ] Content is exactly one of `sections[]` `{path[], title, text}` (an article may be one section with an empty path) or `segments[]` `{start_ms, end_ms, speaker?, text, words?[{w, start_ms, end_ms}]}` (F01 D6).
- [ ] Validation: required fields, enum values, monotonic non-overlapping segment times, word timings inside their segment, size limit (configurable, default 10 MB per document, key chosen during /task-1-plan via `internal/config`), valid UTF-8, non-empty content (F01 D6, ingest.mdc 4).
- [ ] Each rejection carries a machine code and a human message; the code list is chosen during /task-1-plan (F01 D6). Whether one or all violations are reported, and whether unknown JSON fields are rejected, are chosen during /task-1-plan.
- [ ] Normalization: Unicode NFC, whitespace collapsed inside paragraphs, blank-line paragraph breaks preserved, no lowercasing; sections keep `path`, `title`, `text` and char offsets; segments keep times, speaker, text, words (F01 D10).
- [ ] JSON Schema for the contract committed (path chosen during /task-1-plan; `schemas/document.v1.json` matches the `ingest.mdc` glob) and kept in agreement with the Go validation by a test over shared fixtures (F01 D6).
- [ ] The schema is published on the docs site (F01 D6, D18).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Package: `internal/contract` (types, `Validate`, `Normalize`); fixtures under `internal/contract/testdata/`. Pure functions, no I/O, no config reads inside (limits passed in).
- NFC needs `golang.org/x/text/unicode/norm` (not stdlib); a schema-validation library for the agreement test is optional. Any new dependency needs a reason and a docs spoke or README row (go.mdc 9, security.mdc 5).
- Pitfalls: `published_at` accepts both RFC 3339 and a bare date, so define the parsed form once; char offsets must be computed after normalization; a zero-length or `start_ms == end_ms` segment needs an explicit rule (chosen during /task-1-plan).
- Spokes: `ingest.mdc`, `security.mdc` (one error style; public shape is a commitment) (validate at the boundary), `go.mdc`.
- Reference: F01 D6, D10; `docs.mdc` (contract page).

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

- Proven without T06+: table-driven unit tests — one valid article, book and transcript fixture; one failing case per rule (missing field, bad enum, both/neither content arrays, overlapping or non-monotonic segments, word outside segment, invalid UTF-8, empty content, over size limit) asserting the machine code; normalization cases (NFD → NFC, inner whitespace, paragraph breaks kept, case kept, offsets).
- Schema agreement: every fixture is accepted or rejected identically by the JSON Schema and the Go validator.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it), `go test ./internal/contract/...`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] A valid article, book and transcript fixture validate and normalize to the expected section tree or segment list
- [ ] Each validation rule rejects its fixture with a distinct machine code and a message
- [ ] Normalization yields NFC, collapsed inner whitespace, preserved paragraph breaks and original case, with correct char offsets
- [ ] The committed JSON Schema and the Go validator agree on every fixture
- [ ] Docs site: Concepts → Document contract page and the published schema are updated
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
