# T39 — Corpus manifest

**Status**: Pending
**Feature**: F06
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T38
**Next**: T40
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

Path: manifest → extracted text → searchable document. This task proves the first
precondition of the path: a hand-edited manifest loads, validates, and resolves
every item to a locator plus a canonical URL. It delivers the manifest types and
loader in `internal/corpus`, plus a neutral example manifest. It comes first
because it is pure core: no network, no database, no UI, and T40 and T41 both read
its output.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-03 | created | — | Pending | stub seeded with the F06 insertion | |

## Requirements

- [ ] Manifest format: a list of items, each with a locator (`url` or `file`), an optional `kind`, and optional metadata overrides `title`, `authors`, `source`, `published_at`, `updated_at`, `topics`, `language`, `summary`, and — for books only — `translator` and `edition` (F06 D2, D7).
- [ ] Locator resolution: `url` keeps the absolute URL; `file` resolves against the manifest's directory and must stay inside it. An unknown locator kind is rejected by name (F06 D2, D3).
- [ ] `provider` and `external_id` derivation rules are deterministic and documented: an explicit override wins, otherwise they derive from the locator in one documented way, and two items that resolve to the same pair are a duplicate error (F06 D2).
- [ ] Canonical URL rule enforced at load time: every item except `kind: other` must resolve a `canonical_url`, and a `book` item's URL must look like a downloadable EPUB or PDF (a `.epub`/`.pdf` path or an explicit download flag); the error names the item (F06 D4).
- [ ] Per-item errors do not abort the whole load: the loader returns the valid items plus an error per rejected item, each naming the item's index and locator (F06 D6).
- [ ] A committed neutral example manifest demonstrates every locator kind and override without naming any real corpus, site, or person (F06 D8).
- [ ] Loader is pure: no network call and no file read of the locators themselves, only of the manifest and any `file` locator's existence check performed later in T40 (F06 D2).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `internal/corpus/manifest.go`, `internal/corpus/manifest_test.go`, an example manifest under `internal/corpus/testdata/` or `samples/`.
- Spokes: `go.mdc`, `ingest.mdc`, `corpus-import.mdc`, `private-material.mdc` (neutral example only), `jsonschema.mdc` if the manifest reuses the document schema shape.
- Reuse `internal/contract` kinds and the contract's URL checks rather than writing a second URL validator.
- Pitfall: never resolve a locator through `provider`; the manifest is the only source of truth for what a locator means.
- Reference: `planning/intents/F06.md` decisions 2, 7, 8.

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

- Table-driven manifest tests with `t.TempDir()` fixtures: valid URL item; valid file item; each missing required field; duplicate `provider` and `external_id`; unknown locator kind; `book` with a non-download URL; missing `canonical_url` on a non-`other` kind; `other` without one accepted.
- Path test: a `file` locator attempting to escape the manifest directory is rejected.
- Determinism test: the same manifest yields the same derived `provider`/`external_id` on repeated loads.
- Example manifest test: it loads with zero errors.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] A manifest with URL and file locators loads and validates without touching the network.
- [ ] A `book` without a downloadable EPUB or PDF URL is rejected with a message naming the item.
- [ ] A non-`other` item without a `canonical_url` is rejected with a message naming the item.
- [ ] Duplicate `provider` and `external_id` pairs are rejected.
- [ ] The committed example manifest loads clean and names nothing real.
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F06 T39 Sn One sentence.`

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
