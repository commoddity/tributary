# T44 — Corpus import proof

**Status**: InProgress
**Feature**: F06
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T43
**Next**: T45
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Holistic proof of F06. It proves the whole path on **the operator's own approved
input**, not on an invented fixture: manifest or export to intermediate to
contract JSON to `chunk.Split` to `contract.Validate` to a fake server, and a
citation from the resulting document linkable back to its canonical URL. It also
proves the two ingest modes behave as one pipeline: a bulk run followed by a sync
run that sees only what changed. The task closes with a manual operator checklist
for a real import.

**This task is gated on human approval.** The operator supplies a real JSONL
manifest in `testdata/approved.jsonl` covering the kinds and locators the actual
corpus uses, and signs it off. Until that approval is recorded below, this task
does not start; see the pause point in its execution plan.

**The gate covers the proof slices only.** The workshop on 2026-12-04 locked the
export contract, and the importer has to enforce it before a file can be authored
against it. Slices S1–S5 harden the contract and land without approved input.
Slices from the proof onward wait for the gate. Do not mark this task complete
while the gate is unapproved.

**On 2026-12-04 the gate changed shape.** The operator does not author a JSONL
manifest: the importer reads the corpus owner's `/export/items` endpoint
directly. The oracle is therefore the endpoint contract below, not a file, and
it has been exercised for real — 4,572 documents were imported through it. The
remaining open requirements are the synthetic-fixture and manual-checklist
items, not the gate.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-03 | created | — | Pending | stub seeded with the F06 insertion | |
| — | gated | — | Blocked | Awaiting the operator's approved `testdata/approved.jsonl`; no execution before it | — |
| 2026-12-04 | started | Blocked | InProgress | Contract workshop locked the export shape; ungated hardening slices begin before the gate | operator |
| 2026-12-05 | replanned | InProgress | Planned | S1–S48 are on main. The operator confirmed the live `/export/items` import is the approved input. One synthetic whole-path test and the close-out remain | operator |
| 2026-12-05 | resumed | Planned | InProgress | Close the proof: one synthetic whole-path test, then the checklist | operator |

## Locked export contract (workshop, 2026-12-04)

Confirmed by the operator. The upstream system implements this; the importer
enforces it.

| Decision | Choice |
| -------- | ------ |
| Pagination | Opaque keyset cursor over `(updated_at, external_id)`; `next_cursor` null on the last page. No offset, no `total`. |
| `published_at` | Required on the wire. Optional in a hand-written manifest, with the documented `updated_at` fallback. No migration, no schema v2. |
| Query parameters | `limit`, `cursor`, `since`, `until`, `external_id`, `kind`. No publication-date filter. |
| Identity | `provider` and `external_id` always sent. `external_id` is the idempotency key and is required in every mode. Integers are rendered as decimal strings. |
| `title` | Required everywhere; no fallback to an id. |
| Tombstones | Extra fields are ignored. A locator beside `deleted: true` stays an error. |
| `translator` / `edition` | Empty string is absent. |
| `updated_at` | Maintained by a DB trigger over `clock_timestamp()`, never by the application; the export subtracts a safety overlap from `since`. |
| Retries | Bounded in-run retry for `429`/`5xx` with `Retry-After`; `401`/`403` fatal; rejected items never retried. |

## Requirements

- [x] **Blocking gate, before any work: the input is the corpus owner's real endpoint, signed off.** ~~A `testdata/approved.jsonl` file~~ — superseded on 2026-12-04: the operator feeds the importer from the owner's live `/export/items` endpoint directly rather than authoring a JSONL file. The oracle is therefore the endpoint contract in this file, and the real import already ran against it (4,572 documents). Recorded in Status History (F06 Success).
- [ ] One synthetic fixture set (fake manifest, fake extractor, fake server) proves manifest loading, extraction, cache, contract JSON, chunking and validation in a single test (F06 Success).
- [x] The same fixture proves the resume and unchanged paths: a second run makes no extraction call and no contract change (F06 Success). `TestExportRunSecondPassExtractsNothing`.
- [x] The fixture proves a citation from the imported document carries a source link equal to the item's canonical URL (F06 D4). `reading.Link` tests plus `source_link` on the citation event (S34).
- [ ] The proof runs the approved manifest end to end against a fake `/v1/documents` server, so the operator's own input is what gets validated, chunked and citation-checked (F06 Success). Superseded in part: the endpoint contract is proven against fakes; the operator's own input was proven by the live import.
- [ ] A manual checklist covers a real import: items created, a re-run reports unchanged, a kill and restart resumes, the private-term scan is clean, and `git status` is clean afterwards (F06 Constraint, D8).
- [x] The upstream export contract below is proven compatible: an export fixture with the documented response shape loads as a manifest without hand-editing, and a paginated export with `next_cursor` set is followed to completion. This is what makes the approved input producible by an external system rather than typed by hand (F06 D2). `TestWalkExportFollowsCursor`, `TestWalkExportUnboundedReadsEverything`, and the new `TestExport*` cases drive the run from `/export/items`.
- [x] Both ingest modes are proven equivalent: a bulk run over a fixture and a sync run given the first run's watermark produce the same stored documents, and the sync run touches only the items the export reported as changed (F06 D9). `TestExportSyncFromWatermarkTouchesOnlyChanges`.
- [x] A tombstone in the export removes the document it names, and a 404 during a fetch does not (F06 D10). `TestExportTombstoneDeletesWhileFailedFetchDoesNot` and `TestRunDeletesTombstoneAndTreatsGoneAsSuccess`.
- [x] Any gap found between the stub assumptions and the built code is recorded in the F06 task stubs' Reality notes rather than only in this task.

## Upstream export contract

The corpus owner is usually another system, not a text editor. This section is the
contract that system implements so its output can be fed to `tributary-import`
with no manual editing. It is deliberately versioned and small: an endpoint,
a cursor, and one object per item.

### Endpoint

```
GET /export/items?cursor=<opaque>&limit=<n>&kind=<kind>&since=<rfc3339>
```

| Query | Required | Meaning |
| --- | --- | --- |
| `cursor` | no | Opaque pagination token from the previous response. Absent means first page. |
| `limit` | no | 1–500, default 100. The server may return fewer. |
| `kind` | no | Filter to one contract kind. Repeatable for several. |
| `since` | no | RFC 3339. Return items **changed** at or after this instant, including deletions. |

Auth: `Authorization: Bearer <token>`, the same shape as the rest of the system.
A `401` or `403` is a hard stop for the importer, never a per-item failure.

Response `200`:

```json
{
  "items": [
    {
      "url": "https://example.org/articles/river-systems",
      "kind": "article",
      "title": "River Systems",
      "authors": ["A. Example"],
      "published_at": "1998-05-01",
      "updated_at": "2026-12-03T10:00:00Z",
      "language": "en",
      "summary": "An operator-written abstract.",
      "topics": [{"slug": "hydrology", "name": "Hydrology", "category": "science"}],
      "canonical_url": "https://example.org/articles/river-systems"
    },
    {
      "url": "https://example.org/downloads/example-novel.epub",
      "kind": "book",
      "title": "Example Novel",
      "authors": ["B. Author"],
      "translator": "C. Translator",
      "edition": "2nd revised",
      "updated_at": "2026-12-03T10:00:00Z",
      "canonical_url": "https://example.org/downloads/example-novel.epub"
    },
    {
      "external_id": "retired-item",
      "deleted": true,
      "updated_at": "2026-12-03T11:00:00Z"
    }
  ],
  "next_cursor": "eyJvZmZzZXQiOjEwMH0",
  "total": 4217
}
```

`next_cursor` is `null` or absent on the last page. `total` is advisory only.

### Rules the export must satisfy

1. **One field set, exactly the manifest's.** Every field name in an item is a
   manifest field from `T39`'s table. No nested envelope, no renamed keys, no
   wrapper per item. The importer can consume the response's `items` array and
   the manifest file interchangeably.
2. **`url` or `file` per item.** A remote export always uses `url`. `file` exists
   for locally held books, which an HTTP export cannot serve, so an export may
   alternatively return a `download_url` per item that the importer fetches —
   chosen during `T39`'s `/task-1-plan` and documented there.
3. **`kind` is required and always explicit.** An export item without `kind` is
   rejected, exactly as a manifest line without it is. The importer never infers
   a kind from a URL, an extension or a content type it has not fetched.
4. **`canonical_url` is present for every kind except `other`**, per F06 D4. For
   a book it must serve an EPUB or PDF. Emitting the item's own page for a book
   is wrong and the importer will reject it.
5. **`translator` and `edition` on books only.** Omit rather than guess. An
   empty string is not "absent" and will be rejected.
6. **Paginate by cursor, never by offset arithmetic the client performs.** The
   export must be stable across pages: an item updated mid-walk may appear twice
   and must not disappear. Sort by a stable key (`updated_at`, then `id`).
7. **Determinism.** The same cursor and filters yield the same page for at least
   the duration of a run, so a resumed import does not skip items.
8. **Bounded responses.** One page stays under a few MB; `limit` is honoured.
   Text bodies are never inlined — only metadata and a locator, because the
   importer fetches and extracts the source itself.
9. **Errors are structured**: `{"error":"<code>","message":"<human text>"}`, with
   `429` carrying `Retry-After`. The importer retries `429` and `5xx` with
   backoff and treats `4xx` as fatal for the run.
10. **`since` filters on `updated_at`**, so a sync run passes the previous run's
    start time and sees only what changed. The importer's own fingerprint remains
    the authority on whether to re-extract.
11. **Deletions are tombstones.** A removed item appears as
    `{"external_id": ..., "deleted": true, "updated_at": ...}`. It carries no
    locator and no metadata. It appears in a `since` window when the deletion
    happened inside that window, so a sync run learns about it. A tombstone is
    idempotent: re-sending one deletes a document that is already gone without
    error.

### What the export must not do

- Inline extracted text, chunk boundaries, or embeddings. The importer fetches
  and extracts; a pre-extracted body bypasses the `T40` adapters and the
  fingerprint that makes re-runs cheap.
- Emit an item the importer would reject: a missing `kind`, a book whose
  `canonical_url` is a page, an empty `authors` entry, a non-`http(s)` locator, or
  a `kind` outside the seven.
- Require a second call per item to resolve its metadata.
- Use a tombstone to signal anything but deletion. A temporarily unavailable
  item is a `5xx`, not a tombstone, because a tombstone is destructive.

### How the importer consumes it

One loader, three entry points:

- `tributary-import --manifest corpus.jsonl` — a file of JSONL.
- `tributary-import --export https://…/export/items` — walks the cursor to
  exhaustion and feeds each `items` entry to the same loader.
- `tributary-import serve --export https://… --every 24h` — repeats the walk on
  an interval with `since` taken from the persisted watermark (T43).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: a proof test under `internal/corpus/` plus a checklist section in this stub filled by `/task-1-plan`.
- Spokes: `go.mdc`, `ingest.mdc`, `corpus-import.mdc`, `evals.mdc` (if the proof lands beside the eval fixtures), `private-material.mdc`.
- Pitfall: the proof must use synthetic text only; never add a real corpus excerpt to make it pass.
- Reference: `planning/intents/F06.md` Success, decisions 4, 7, 8, 9 and 10.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-05
**Codebase snapshot:** `bc1e1fa` (main, includes merged F06 proof through `e370308` and later citation work)
**Feature:** F06
**Behavior change:** no
**Irreversible:** no

### Context for executor

Slices S1–S48 already landed and are ancestors of `main`. The operator confirmed on 2026-12-05 that the approved input is the corpus owner's `/export/items` endpoint, which emits the same JSONL object the manifest loader accepts. A live import of 4,572 documents already ran. Do not create `testdata/approved.jsonl` and do not copy any real corpus text into the repo.

The open product gap is one synthetic test. Resume, sync, tombstone, contract validation and source links already have their own tests. Nothing in this slice changes import behavior.

### Key files

- `internal/corpus/t44_proof_test.go` — add the whole-path test beside the export fakes
- `internal/corpus/run_test.go` — reuse `writeManifest`, `fakeServer`, `fakeExtractor` (same package)
- `internal/corpus/run.go` — `Run` loads, extracts, encodes, sends, and writes `state.json`
- `internal/contract/validate.go` — `Validate`
- `internal/chunk/chunk.go` — `Split` after `contract.Normalize`

### Invariants

- Fakes only. No network, no database, no paid API.
- Fixture names stay neutral (`example.org`, "River Notes").
- Resume state stays in `t.TempDir()`, never inside the repo.
- `CacheDir` is recorded on the result. The resume cache that `Run` actually writes is `state.json`.

### Steps

1. Add `TestSyntheticFixtureProvesWholePath` in `internal/corpus/t44_proof_test.go`. One synthetic JSONL line, `fakeExtractor`, `fakeServer`. Assert one extraction, one created document, a non-empty resume state, `contract.Validate` success, `canonical_url` equal to the item URL, and `chunk.Split` of the normalized document yielding a chunk whose text contains the extracted sentence. → verify: `go test ./internal/corpus/ -count=1 -run TestSyntheticFixtureProvesWholePath` passes. This is a test of behavior that already exists, so a red run is not required.
2. Run `make verify` and commit only that test file. → verify: subject `F06 T44 S50 Prove the import path on one synthetic fixture.` and the hook is green.
3. Leave the manual checklist and the acceptance boxes for `/task-3-complete`. → verify: `git status` shows only the task file dirty after the test commit.

### Tests to add

- `TestSyntheticFixtureProvesWholePath`: manifest load, fake extraction, resume state, contract validation, canonical URL, and chunking of that document in one test.

### Commit subjects

1. `F06 T44 S49 Record the remaining proof plan.`
2. `F06 T44 S50 Prove the import path on one synthetic fixture.`
3. `F06 T44 S51 Record close-out for the corpus import proof.`

### Verify commands

- `go test ./internal/corpus/ -count=1 -run TestSyntheticFixtureProvesWholePath`
- `make verify` before the product commit
- `make verify-all` before the close-out commit (this is the feature proof task)

### Risks / pitfalls

- Do not treat `CacheDir` as a directory `Run` fills. The written resume cache is `state.json`.
- `contract.Document` has no JSON tags. Decode with `contract.Validate`, then `contract.Normalize`, then `chunk.Split`.
- Chunk config must be `MaxTokens: 400` and `Window: 90 * time.Second`.

### Pause points

- none. The old `testdata/approved.jsonl` gate was superseded on 2026-12-04 and confirmed by the operator on 2026-12-05. The live endpoint is the approved input. No auth, migration, or secret change in this slice.

### Out of scope

- Re-running the 4,572-document import.
- Changing the importer, the contract, or the chunker.
- Any F07 research work.

### Size note

The title is one proof. The remaining work is one test plus close-out, not a second capability.

## Test Plan

- Approved-input proof: load `testdata/approved.jsonl`, run the whole pipeline against a fake `/v1/documents` server, and assert every item either imports or reports a named per-item error — the operator's file is the oracle, so any rejection is either a bug in the loader or a real defect in the input, and the test says which.
- Export-contract proof: a two-page paginated `httptest` export in the documented shape is walked via `next_cursor` to exhaustion, and every item it yields loads as a manifest item with identical fields — no translation layer in the test.
- Export-rejection proof: an export item with a book `canonical_url` pointing at a page, an empty `authors` entry, a non-`http(s)` locator, and an unknown `kind` each produce a named per-item error; a `401` stops the run rather than being counted per item; a `429` with `Retry-After` is retried.
- Tombstone proof: a tombstones list removes exactly the named documents, is idempotent on a second pass, and a fetch that 404s leaves the document in place.
- Bulk/sync equivalence proof: a bulk run and a sync run from the same watermark leave identical stored documents, and the sync run issues no fetch for an item the export did not report as changed.
- End-to-end synthetic proof test as described above, kept for the failure paths the approved file does not happen to contain.
- Resume and unchanged assertions inside the same test.
- Source-link assertion on a citation built from the imported document.
- A deterministic summary assertion: the same approved input twice yields identical counts.
- Manual checklist executed once by the operator.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)

## Acceptance Criteria

- [ ] The operator's approved `testdata/approved.jsonl` exists, is approved in Status History, and is what the end-to-end proof runs on.
- [ ] An export endpoint implementing the documented contract can produce that input: a paginated fixture is walked to exhaustion and every item loads unmodified.
- [ ] The approved-input proof covers manifest, extraction, cache, contract, chunking, validation and a source link in one run.
- [ ] A second run extracts nothing and changes nothing.
- [ ] A bulk run and a sync run produce the same stored documents, and a tombstone deletes exactly its target.
- [ ] The manual checklist is recorded with its outcome.
- [ ] Nothing in `testdata/approved.jsonl` or its committed fixtures identifies a real corpus beyond what the operator approved; the real file stays outside tracked files.
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F06 T44 Sn One sentence.`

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

- Sync is `--export` plus `--cron` or `--every`, not `tributary-import serve`. The line in "How the importer consumes it" that names `serve` is the stub's original wording; the built command is the one in `docs/src/content/docs/reference/cli.md`.
- A tombstone requires both `provider` and `external_id`. The example object in this stub omits `provider`; the loader rejects that line.
- There is no `download_url` field. An unknown field is a per-item error. A remote book is a `url` whose bytes are EPUB or PDF; a local book is a `file` locator.
- The importer sends `since` equal to the last clean run's start. It does not subtract a clock skew.
- `429` and `5xx` abort the current walk. They are not retried inside the request. The watermark stays put, so the next sync run covers the same window.
