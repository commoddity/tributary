# T42 — Citation source links

**Status**: Pending
**Feature**: F06
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T41
**Next**: T43
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: cited answer → open the full source. This task proves the second half of the
path: every citation can link to the original alongside the in-app preview, and a
book names its title and chapter. It delivers the contract rule that requires a
`canonical_url` for every kind except `other`, a third `sourceLink` return from
`reading.Link`, that field on the citation SSE event, and the "Open original"
control in the Vue app. It follows T41 because imported documents are what make
the rule enforceable on a real corpus.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-03 | created | — | Pending | stub seeded with the F06 insertion | |

## Requirements

- [ ] Contract: `canonical_url` enters the required set for every kind except `other`, in both `schemas/document.v1.json` and the hand-written validator, with a violation at `/canonical_url`; the docs copy of the schema stays byte-identical (F06 D4).
- [ ] Contract: optional `translator` and `edition` join the metadata, accepted only on `kind: book` and rejected on any other kind, with a violation naming the path. Absent stays valid, and nothing infers or defaults them (F06 D7).
- [ ] Versioning: both rules land inside `document.v1.json` with no version bump and no migration (F06 D4).
- [ ] `reading.Link` returns the deep link, the citation and a third `sourceLink`. Books yield the canonical URL; other kinds equal their deep link; a deny-listed host yields empty (F06 D4).
- [ ] The citation SSE event carries the source link; the search, expand, MCP and chat assemblers pass it through (F06 D4).
- [ ] The Vue citation renders "Open original" beside the preview with `rel="noopener noreferrer"`, and a book citation shows `Title — Chapter` derived from the existing section path, with no new server field (F06 D4).
- [ ] The UI never builds an outbound link from a raw document URL; it renders only the server's `sourceLink` (F06 D4).
- [ ] Docs: the document-contract reference flips `canonical_url` to required, documents the optional book-only `translator` and `edition`, and the citations concept page states the always-linkable rule (F06 D4, D7).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `internal/contract/validate.go`, `schemas/document.v1.json` and its `docs/public/schemas/` copy, `internal/reading/links.go`, callers in `internal/search/assemble.go`, `internal/search/search.go`, `internal/mcp/tools.go`, `internal/api/documents.go`, `internal/chat/assemble.go`, `internal/chat/events.go`, `internal/chat/engine.go`, `web/src/lib/api.ts`, `web/src/components/CitationChip.vue`, `web/src/components/CitedAnswer.vue`.
- Fixtures: `internal/contract/testdata/accept/article.json` and `transcript.json` gain a URL; add `testdata/reject/missing-canonical-url.json` and register it in `validate_test.go`. All 15 sample documents already carry a `canonical_url`, so the sample corpus does not break.
- Spokes: `ingest.mdc`, `jsonschema.mdc`, `retrieval.mdc`, `go.mdc`, `vue.mdc`, `security.mdc` (outbound link, `rel`), `docs.mdc`.
- Pitfall: `schema_test.go` asserts the two schema copies are byte-identical; edit both.
- Reference: `planning/intents/F06.md` decisions 4 and 7.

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

- Contract table test: every kind with a `canonical_url` accepted; every kind except `other` without one rejected at `/canonical_url`; `other` without one accepted.
- Contract provenance test: `translator` and `edition` accepted on a `book`; either field rejected on an article, podcast, video or `other`; a book without them accepted unchanged.
- `internal/reading/links_test.go`: a book yields its canonical URL as the source link and a `Title — Chapter` citation; a deny-listed host yields an empty source link; article, podcast and video equal their deep link.
- SSE test: the citation event carries the source link.
- `web/src/components/CitedAnswer.test.ts`: a citation renders "Open original" with the right `href` and `rel`, a book citation shows the chapter, and a citation with an empty source link renders no link.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] A document of any kind except `other` without a `canonical_url` fails validation, and the sample corpus and fixtures still pass.
- [ ] A book carries optional `translator` and `edition`; the same fields on any other kind fail validation; nothing invents them.
- [ ] Every citation in the app is linkable to its full source; a book also shows its title and chapter.
- [ ] A deny-listed host never reaches the UI as an outbound link.
- [ ] The two schema copies stay byte-identical.
- [ ] Docs state the required URL, the optional book provenance, and the always-linkable rule.
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F06 T42 Sn One sentence.`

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
