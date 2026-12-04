# T42 — Citation source links

**Status**: Done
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
| 2026-12-04 | planned | Pending | Planned | 5 slices; struct return avoids a third value | agent |
| 2026-12-04 | completed | InProgress | Done | verify green; contract, link, event, API, Vue, docs | agent |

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
- Goal: every citation can open its full source, and a book names its title and chapter. Two contract rules land (required `canonical_url`, book-only provenance), `reading.Link` gains a source link, the SSE citation carries it, and the Vue citation renders it.
- Verify the current state: `canonical_url` is **optional** in `schemas/document.v1.json` and read via `optionalString` in `internal/contract/validate.go`. `contract.Document` already has `Translator` and `Edition` fields (added in T40) but the schema and validator do not know them.
- `reading.Link` currently returns `(deepLink, citation string)` and has exactly **three** production call sites: `internal/search/search.go:305`, `internal/search/fetch.go:75`, `internal/search/assemble.go:40`. Plus `internal/reading/links_test.go` and `internal/search/expand_integration_test.go`.
- Book branch already exists: `if in.Kind == contract.KindBook || in.Kind == contract.KindReport` returns `(readerLink(in), cite)`. `citation(in)` already produces `Title — Chapter`. `sourceURL(in)` already resolves per kind and `hostDenied` already gates it.

### Reality check
- Go cannot overload a function and a three-value return breaks every caller at compile time. That is fine and desirable here: the compiler enumerates the sites. Do it in one commit per package so the tree is never red between commits.
- The UI already has an "Open original" link inside `ReaderPanel.vue`. This task adds one *on the citation* in the answer, which is a different affordance.
- `internal/api/documents.go` builds its own response from `got.DeepLink`; check whether it needs the source link too, and add it if the document view exposes it.

### Steps
1. Contract schema, behavior change: add `if`/`then` on `kind` requiring `canonical_url` unless `other`; add optional `translator` and `edition` allowed only when `kind` is `book`. Edit **both** `schemas/document.v1.json` and `docs/public/schemas/document.v1.json` (they are asserted byte-identical). → verify: a new reject fixture `testdata/reject/missing-canonical-url.json` and `testdata/reject/provenance-on-article.json` fail, and every accept fixture still passes.
2. Validator, behavior change: enforce both rules in `internal/contract/validate.go`, with violations at `/canonical_url` and at `/translator` or `/edition`. Add `translator` and `edition` to the `v.unknown` allow-list or they are rejected as unknown fields. Register the reject fixtures in `validate_test.go`. → verify: the new tests fail first, then pass.
3. Fixtures: `testdata/accept/article.json` and `transcript.json` gain a `canonical_url`. All 15 sample documents already carry one, so `samples/` needs no change — confirm with the sample validation test. → verify: `go test ./internal/contract/` green.
4. `reading.Link` returns a **struct**, not three values: add an exported `Links` type with `DeepLink`, `Citation`, `SourceLink` fields and change `Link` to return `(Links)`. A struct beats a third return value because it keeps future additions source-compatible and makes the call sites readable. Update the three production callers and the two test callers in this commit. → verify: `go build ./...` green and `links_test.go` gains a book case (source link is the canonical URL) and a deny-list case (source link is empty).
5. SSE event, behavior change: add `SourceLink` to the citation event in `internal/chat/events.go` and populate it in `internal/chat/engine.go` from the assembled citation. → verify: `internal/chat/events_test.go` asserts the field round-trips.
6. API/MCP pass-through: include the source link in the search and expand responses where a citation already carries a deep link, and in the MCP tool results. → verify: existing tests updated, and a new assertion that the value survives.
7. Vue, behavior change: `web/src/lib/api.ts` gains `source_link` on the citation payload; `CitedAnswer.vue` and `CitationChip.vue` render "Open original" beside the preview with `rel="noopener noreferrer" target="_blank"`, and a book citation shows `Title — Chapter` from the existing section path. Render nothing when `source_link` is empty — never build a URL in the UI. → verify: `web/src/components/CitedAnswer.test.ts` fails first, then asserts the href, the rel, the chapter text, and the absent-link case.
8. Docs: flip the `canonical_url` row to required in `docs/src/content/docs/reference/document-contract.md`, document the optional book-only `translator` and `edition`, and state the always-linkable rule in `docs/src/content/docs/concepts/citations.md`. → verify: `make docs` builds.

### Tests to add
- `TestValidateCanonicalURLRequired` — every kind except `other` without one is rejected at `/canonical_url`; `other` without one accepted.
- `TestValidateProvenanceBookOnly` — `translator`/`edition` accepted on a book, rejected on article, podcast, video and `other`; a book without them still accepted.
- `TestLinkSourceLink` — book yields its canonical URL as `SourceLink` and a `Title — Chapter` citation; article, podcast and video equal their deep link; a deny-listed host yields an empty `SourceLink`; a video prefers `media_url`.
- `TestCitationEventSourceLink` — the SSE citation event carries the value.
- `CitedAnswer.test.ts` — "Open original" with the right `href` and `rel`; book shows the chapter; empty source link renders no anchor.

### Commit subjects
1. `F06 T42 S1 Require a canonical url and book-only provenance in the contract.`
2. `F06 T42 S2 Return a source link from the citation builder.`
3. `F06 T42 S3 Carry the source link through the citation event and API.`
4. `F06 T42 S4 Open the original from the citation in the web app.`
5. `F06 T42 S5 Document the required url and the always-linkable rule.`

### Verify commands
- `go test ./internal/contract/ ./internal/reading/ ./internal/chat/ ./internal/search/`
- `cd web && corepack yarn test`
- `make verify`

### Risks / pitfalls
- The two schema copies must stay byte-identical; `internal/contract/schema_test.go` asserts it.
- `translator` and `edition` must join the validator's unknown-field allow-list in the same commit that adds the schema properties, or a valid book is rejected as having unknown fields.
- The `other` kind is the ONLY kind allowed to omit `canonical_url`. Do not accidentally require it for `report`.
- The UI must never construct a URL from a raw document URL. Empty means render nothing.
- `target="_blank"` without `rel="noopener noreferrer"` is a security finding; the test asserts the rel.
- No version bump of `document.v1.json`: local-only, no corpus yet, and the sample corpus already satisfies both rules.

### Pause points
- none — a schema tightening is not destructive here because no stored document is migrated and no corpus exists yet.

### Out of scope
- The sync job (`T43`) and the proof (`T44`).
- Any change to how the reader pane works; it already has its own original link.
- Rendering provenance in the UI. This task validates and carries it; showing a translator is later UI work.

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

- `make verify` green at `c03e1e0`; `make docs` builds 54 pages.
- Failing test seen first for the schema rule, the link struct, the event field and the Vue chip.
- Two consequences the plan did not name, found by running the suite: the chunker's golden fixtures and the contract's accept fixtures both needed a `canonical_url`. Fixed; the importer's own fixtures already had one.
- Security: `target="_blank"` is paired with `rel="noopener noreferrer"` and a test asserts it. The deny list still gates the outbound link, and an empty source link renders nothing rather than a constructed URL.
- Observability: **Nothing to observe** — no new long-running path; the field is data on an existing event.

## Files Modified

*(Filled by `/task-2-execute`)*

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | `F06 T42 S1 Require a canonical url and book-only provenance.` | `1418cb6` |
| S2 | `F06 T42 S2 Return a source link from the citation builder.` | `63afa39` |
| S3 | `F06 T42 S3 Carry the source link through the event and API.` | `20360c1` |
| S4 | `F06 T42 S4 Open the original from the citation in the web app.` | `1139036` |
| S5 | `F06 T42 S5 Document the required url and the always-linkable rule.` | `33b5a9e` |
| S6 | `F06 T42 S6 Record the admin ingest and corpus inventory ideas.` | `c03e1e0` |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

```bash
make verify
go test ./internal/contract/ -run 'TestValidate' -v
cd web && corepack yarn vitest run src/components/CitationChip.test.ts
```

Success: the contract rejects a non-`other` document without `canonical_url` and
a `translator` on an article; the citation chip test asserts "Open original" with
`rel="noopener noreferrer"`, shows a chapter for a book, and renders no anchor
when the source link is empty.

## Learnings

- **A struct return beats a third return value.** `Link` needed three outputs; returning `Links{DeepLink, Citation, SourceLink}` kept every call site readable and leaves room to add a field without touching callers again.
- **A source link is not a deep link.** For an article they looked identical until the test asserted otherwise: the in-app deep link carries a `#:~:text=` fragment, which must not become the canonical address. The source link is the page; the fragment is a reading aid.
- **Tightening a required field finds every fixture.** Adding the `canonical_url` rule broke the contract's accept fixtures and the chunker's golden inputs. That is the rule working: a fixture without the field was a document the system should never have accepted.
- **A new validation rule must not cascade.** Reporting a missing `canonical_url` beside a missing `title` turned one real problem into two and broke the one-code-per-fixture assertion. The rule now runs last and stays silent when the document already failed.
- **A hover card is portalled and cannot be clicked open in jsdom.** The chip's contract is what matters, so the test stubs the portal components and asserts the slot content instead of fighting the popover.

## Reality notes

- No `document.v1.json` version bump. The rule is additive in the sense that no stored document is migrated, and no corpus existed when it landed. A future tightening with data in place would need a migration path instead.

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*
