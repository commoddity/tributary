# T76 — Per-section attribution

**Status**: Closed
**Feature**: F13
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T75
**Next**: T77
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

A section that reproduces another work records which work it reproduces.

The defect this exists for, measured: the four `Marxist-Leninist Reading Hub Curriculum` books
are stored as `kind=book` with authors empty or the publisher's name, and their section paths
carry **another work's chapter names** — `Chapter 13: Main Cases of Attempts at Raising Wages` —
because the compilation reproduces that work's text under its headings. A writer told "this is a
book, section Chapter 13" concludes, reasonably and wrongly, that it is reading the original.

Worse, the numbering collides. *Capital - Volume I* has its own `Chapter 13: Co-operation`, and
the compilation's chapter 13 is from a different work. Verified: the compilation's chapter text
appears nowhere in the *Capital* volume we hold, so the attribution cannot be recovered by
matching.

The general rule: **a passage inherits the authorship of the text it reproduces, not of the
container it sits in.** A compilation is one instance. So is an article quoting a primary text
for three pages, a review reproducing passages, and an anthology of one author's essays.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-09 | created | — | Pending | from the F13 intent | |
| 2026-12-16 | planned | Pending | Planned | Execution plan written; branch T76-section-attribution opened off T75-epub-structure (0417977) | |
| 2026-12-16 | closed | Planned | Closed | All five slices implemented and verified with make verify, web-test, fixture-terms and lint-comments | |

## Requirements

- [x] A section carries an optional attribution: the work and author whose text it reproduces.
- [x] The writer's evidence block names the reproduced work when a section has one, so a claim
      from a curriculum passage reads as the quoted author's words inside that curriculum.
- [x] The reader-facing citation distinguishes container from source.
- [x] `extractorVersion` is bumped, and a re-import is shown to rewrite the affected rows.
- [x] The attribution is a fact the pipeline can check where possible: a section whose text
      matches another document's text closely is flagged rather than trusted to a manifest.

## Tests to add

- `TestWriterPrompt_namesTheReproducedWork` — an evidence row with an attribution prints it.
- `TestCitation_separatesContainerFromSource` — the rendered citation names both.
- `TestDetectReproduction` — a fixture whose section text is a near-copy of another document is
  flagged.

## Verify commands

```bash
go -C backend test ./research/ ./reading/ ./corpus/ -v
make verify
make fixture-terms
```

## Risks / pitfalls

- A manifest claim is a belief, not a fact. The corpus rules already record this pattern: an
  English-only corpus had to check the body rather than the export's `language` field.
- Do not name the operator's corpus in a test fixture. Public examples are written fresh about
  neutral, public-domain material.
- Detection that flags near-copies will flag quotations too. A long quotation is not a
  compilation, so the threshold has to be a share of the section, not an absolute length.

## Out of scope

- Deleting or merging duplicate documents. A magazine issue and a standalone essay both being
  present is a deduplication question, not an attribution one.
- Retrieval and evaluation.

## Execute model recommendation

A strong model for the attribution design; the detection threshold wants measured fixtures rather
than an invented number.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-16
**Codebase snapshot:** T76-section-attribution (branched from T75-epub-structure at 0417977; T102, T103 and T75 closed on main lineage)
**Feature:** F13
**Behavior change:** yes
**Irreversible:** no

### Context for executor

A section that reproduces another work records the work and author. The defect being fixed: the four curriculum compilations carry another work's chapter names as their section paths, so a writer told "book, Chapter 13" concludes it is reading the original. The general rule is that **a passage inherits the authorship of the text it reproduces, not of the container it sits in**.

The design has five layers, in dependency order:

1. **Contract + schema**: an optional `attribution` object on a section (`work` required, `authors` optional array). Wire encoding, NFC normalization, and validation follow the existing document contract. Both `backend/schemas/document.v1.json` and `docs/public/schemas/document.v1.json` must stay byte-identical (`TestPublishedSchema`).
2. **Detection**: a pure function in `backend/corpus/reproduction.go` that takes a candidate section body and declared candidate works and reports whether the section is a reproduction, using **word 5-gram shingle containment share ≥ 0.60 over sections of substantial prose length (≥ 1,000 characters or ≥ 150 words)**. A long block quotation inside a longer section stays below the share and is not flagged; only a section dominated by another work's text is.
3. **Storage + propagation**: migration `00026_section_attribution.sql` adds `reproduced_work text NOT NULL DEFAULT ''` and `reproduced_authors text[] NOT NULL DEFAULT '{}'` to `sections`, `chunks`, and `research_evidence`. Regenerate with `make sqlc`. `store.NewDocument` / `insertSectionsSegments` and `chunk.Split`/`splitSections` carry the fields; `reading.Locator`/`reading.Span`, `reading.LinkInput`, `search.Hit`, `clarify.Passage`, `store.Evidence`/`EvidenceRow`/`StoredCitation`, and `report.Source` carry them through every read path.
4. **Reader/writer surfaces**: `research` writer's `evidenceProvenance`/`evidenceBlock` names the reproduced work; `reading.citation` renders container and source so a card distinguishes them; `report.Source.Definition()` and frontend `citation-display.ts` / `CitationPopover.vue` show both.
5. **Re-import proof**: bump `extractorVersion` in `backend/corpus/state.go` to `"t76-v1"` so a re-import rewrites affected rows rather than trusting the unchanged counter.

**Key files:**
- Contract: `backend/contract/document.go`, `normalize.go`, `validate.go`, `backend/schemas/document.v1.json`, `docs/public/schemas/document.v1.json`
- Corpus: `backend/corpus/wire.go`, `state.go`, `document.go`, new `reproduction.go`, `reproduction_test.go`
- DB: new `backend/database/migrations/00026_section_attribution.sql`, queries `store.sql`, `reading.sql`, `research_evidence.sql`, `conversations.sql`, regenerate `backend/database/sqlc/`, `backend/database/store/{store,reading,research_evidence,conversations}.go`
- Chunk/reading/search: `backend/chunk/chunk.go`, `backend/chunk/text.go`, `backend/reading/{links,unit}.go`, `backend/search/{diversity,assemble,fetch,search}.go`
- Harness: `backend/research/{write,harvest,compile}.go`, `backend/clarify/{passage,assemble,engine}.go`, `backend/report/report.go`, `backend/api/{conversations,clarify}.go`
- Frontend: `frontend/src/lib/{citation-display.ts,api.ts}`, `frontend/src/components/CitationPopover.vue`
- Tests: `backend/contract/{validate,normalize,schema}_test.go` + fixtures, `backend/corpus/reproduction_test.go`, `backend/reading/links_test.go`, `backend/research/write_provenance_test.go` (add `TestWriterPrompt_namesTheReproducedWork`), integration `backend/database/store` if needed

**Invariants:**
- `make sqlc` regenerates and must be idempotent; never hand-edit `backend/database/sqlc/*.sql.go`.
- A new column must be assigned on every read path; unit fakes that copy structs hide a missing mapping.
- Do not add a comment inside a function body; constraints go into names, constants, or tests.
- Do not name the operator's corpus in Go fixtures; use neutral public-domain examples.
- A chunking change bumps `chunk.Version` and updates goldens; attribution is stored on chunks but does **not** alter the chunk header target hash unless required — keep `chunk.Version` at `v1` and verify existing golden tests pass unchanged.

### Steps

1. **Contract + schema (S1).** Add `Attribution` struct (`Work string`, `Authors []string`) and optional `Attribution *Attribution` to `contract.Section`. Update `backend/contract/validate.go` `section()` to accept optional `attribution` object with required `work` and optional `authors` (reject unknown fields, enforce min/max lengths and maxItems). Update `Normalize` to copy/NFC-normalize. Add `attribution` property to both `document.v1.json` copies and accept/reject fixtures. Write failing tests (`TestValidateAttribution` / `TestSchemaAgrees` fixture) first. → verify: `go -C backend test ./contract/ -run 'TestSchemaAgrees|TestPublishedSchema|TestNormalize' -v` and `make verify`.

2. **Wire encoder.** Add `wireAttribution` and `Attribution *wireAttribution json:"attribution,omitempty"` on `wireSection` in `backend/corpus/wire.go`; round-trip test that a document with attribution encodes and validates. → verify: `go -C backend test ./corpus/ -run TestDocumentFromItem -v`.

3. **Detection (S2).** Create `backend/corpus/reproduction.go` with exported pure `DetectReproduction(section Section, candidates []CandidateWork) (Attribution, bool)` (or equivalent minimal pure signature) using 5-gram shingle containment share ≥ 0.60 and minimum prose length (1,000 chars / 150 words). Write `TestDetectReproduction` first with a near-copy fixture flagged, a long quotation inside a longer section not flagged, and a short section not flagged. → verify: new test fails for the intended reason, then passes; `go -C backend test ./corpus/ -run TestDetectReproduction -v`.

4. **Migration + sqlc + store (S3).** Add `00026_section_attribution.sql` (nullable-safe defaults; no destructive drop). Extend `sections`, `chunks`, `research_evidence` with `reproduced_work` and `reproduced_authors`. Update queries in `store.sql`, `reading.sql`, `research_evidence.sql`, `conversations.sql`; run `make sqlc`; verify idempotency (copy aside, regenerate, diff). Map fields in `store.go`, `reading.go`, `research_evidence.go`, `conversations.go`, and `chunk.Chunk`/`splitSections`/`chunkParams`/`insertSectionsSegments`. → verify: `make sqlc`, `go -C backend test ./database/store/... ./chunk/... ./corpus/... -v`.

5. **Propagation through retrieval and harness (S4).** Add fields to `reading.Locator`, `reading.Span`, `reading.LinkInput`, `search.Hit`, `clarify.Passage`, `store.Evidence`/`EvidenceRow`/`StoredCitation`, `report.Source`; assign them in `reading.selectBook`, `search.Assemble`/`unit`/`attachLinks`, `clarify.assemble`/`retrieve`, `harvest.evidenceOf`, `research.sourcesOf`/`turnOf`/`compile`, `api.presentCitations`/`clarify.go`. Add failing tests:
   - `backend/reading/links_test.go`: `TestCitation_separatesContainerFromSource` — a `LinkInput` with `ReproducedWork` and `ReproducedAuthors` renders both the container and the reproduced source.
   - `backend/research/write_provenance_test.go`: `TestWriterPrompt_namesTheReproducedWork` — an evidence row with attribution prints the reproduced work.
   → verify: those tests fail first, then pass; `go -C backend test ./reading/ ./research/ ./search/ ./clarify/ ./report/ ./api/ -v`.

6. **Writer and report rendering.** Update `research/write.go` `evidenceProvenance`/`evidenceBlock` to print the reproduced work (e.g. `reproduces <Work>` / authors). Update `report.Source.Definition()` to include reproduced attribution. Update `frontend/src/lib/citation-display.ts` `CitationDetails` with `reproducedWork`/`reproducedAuthors` and `CitationPopover.vue` to display container vs source. Add a frontend unit test case. → verify: `make web-test` and `go -C backend test ./research/ ./report/ -v`.

7. **Extractor fingerprint bump (S5).** Bump `extractorVersion` in `backend/corpus/state.go` to `"t76-v1"`. Add/extend a fingerprint test proving a changed version changes the fingerprint (`backend/corpus/state_test.go`) and rely on `TestReimport_rewritesAffectedRows` integration proof. → verify: `go -C backend test ./corpus/ -run TestFingerprint -v` and `make test-integration` (local Compose DB only; do not run against the operator's corpus without explicit approval).

8. **Full gate.** Run `make verify`, `make fixture-terms`, and `go -C backend test ./...`; fix failures. → verify: all green.

### Tests to add

- `TestValidateAttribution` / accept+reject contract fixtures for `attribution` (required `work`, bounded `authors`, unknown field rejection).
- `TestNormalize` case proving attribution strings are NFC-normalized and copied without aliasing.
- `TestDetectReproduction` — near-copy flagged; quotation inside longer section not flagged; short section not flagged; share threshold boundary.
- `TestCitation_separatesContainerFromSource` in `backend/reading/links_test.go`.
- `TestWriterPrompt_namesTheReproducedWork` in `backend/research/write_provenance_test.go` (or new file).
- `TestFingerprint` updated for `t76-v1` / extractorVersion bump.
- Frontend citation-display / CitationPopover case showing reproduced work alongside container.

### Commit subjects

1. `F13 T76 S1 Add the attribution contract, schema and wire encoder.`
2. `F13 T76 S2 Detect section reproduction by shingle containment.`
3. `F13 T76 S3 Store section attribution on sections, chunks and evidence.`
4. `F13 T76 S4 Carry attribution through citations, evidence and reports.`
5. `F13 T76 S5 Bump the extractor fingerprint for attribution re-imports.`

### Verify commands

- `go -C backend test ./contract/ ./corpus/ ./reading/ ./research/ ./search/ ./clarify/ ./report/ ./api/ -v`
- `make sqlc` (idempotency check)
- `make web-test`
- `make verify`
- `make test-integration` (local Compose DB only)
- `make fixture-terms`

### Risks / pitfalls

- A manifest claim is a belief, not a fact; detection must be a share of the section, not an absolute length, or quotations get flagged.
- Do not name the operator's corpus in fixtures; use neutral public-domain examples.
- A new column must be assigned on every read path; unit fakes can hide missing mappings — assert a store round trip.
- `make sqlc` regeneration must be committed with the query/migration edits; never hand-edit generated files.
- Keep `chunk.Version` at `v1` unless a golden diff from `go -C backend test ./chunk/ -update` is intended; attribution rides chunk columns, not the chunk header.
- Do not re-import the operator's corpus as part of this task; a re-import rewrites stored rows and stays a manual step. Integration tests must use the throwaway/local Compose DB only.
- If detection needs a candidate corpus to run against in the pipeline, keep `DetectReproduction` pure and inject candidates; do not call paid APIs or scan the live corpus from unit tests.

### Pause points

- none in the code slices (migration is additive with defaults; no destructive drop).
- Operator-manual re-import of the live corpus is out of scope here and would pause for explicit approval.

### Out of scope

- Deleting or merging duplicate documents.
- Retrieval ranking and evaluation changes.
- T104 contents view and T105 citation-card restyle (follow-on tasks).
- The operator's full-corpus re-import and T77 proof walk.
