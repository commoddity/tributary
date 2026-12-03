# T39 — Corpus manifest

**Status**: Done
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
| 2026-12-03 | planned | Pending | Planned | execution plan written; 4 slices | agent |
| 2026-12-03 | started | Planned | InProgress | implementation begun | agent |
| 2026-12-03 | completed | InProgress | Done | verify green; 2 commits; library, no binary to run | agent |

## Requirements

- [ ] Manifest format: **JSONL** — one JSON object per line, blank lines and `#` comment lines ignored. Each object is a locator (`url` or `file`, exactly one), a **required `kind`**, and optional metadata overrides `title`, `authors`, `source`, `published_at`, `updated_at`, `language`, `summary`, `topics`, and — for books only — `translator` and `edition`. Unknown fields are rejected by name, not ignored, so a typo cannot silently drop an override (F06 D2, D7).
- [ ] `kind` is **required** and must be one of the contract's seven kinds. There is no default: an item without `kind` is rejected with an error naming the line, so the author states intent and nothing infers it from an extension or a URL (F06 D2).
- [ ] The exact accepted shape is documented in this stub and in the example manifest, field by field, so the operator can write one without reading the loader (F06 D2).
- [ ] A `#` comment line is allowed only at the start of a line; anything else non-blank that is not valid JSON is a per-line error naming the line number (F06 D6).
- [ ] Locator resolution: `url` keeps the absolute URL; `file` resolves against the manifest's directory and must stay inside it. An unknown locator kind is rejected by name (F06 D2, D3).
- [ ] `provider` and `external_id` derivation rules are deterministic and documented: an explicit override wins, otherwise they derive from the locator in one documented way, and two items that resolve to the same pair are a duplicate error (F06 D2).
- [ ] Canonical URL rule enforced at load time: every item except `kind: other` must resolve a `canonical_url`, and a `book` item's URL must look like a downloadable EPUB or PDF (a `.epub`/`.pdf` path or an explicit download flag); the error names the item (F06 D4).
- [ ] Per-item errors do not abort the whole load: the loader returns the valid items plus an error per rejected item, each naming the item's index and locator (F06 D6).
- [ ] A committed neutral example manifest demonstrates every locator kind and override without naming any real corpus, site, or person (F06 D8).
- [ ] Loader is pure: no network call and no file read of the locators themselves, only of the manifest and any `file` locator's existence check performed later in T40 (F06 D2).

## Manifest format (the operator contract)

The manifest is **JSONL**: one JSON object per line, one item per object. Blank
lines and lines beginning with `#` are ignored. Every object must carry `kind`.
This is the input the operator hand-writes; nothing else is required to describe
a corpus.

| Field | Required | Type | Notes |
| --- | --- | --- | --- |
| `url` | one of `url`/`file` | string | Absolute `http`/`https`. Fetched by the importer. |
| `file` | one of `url`/`file` | string | Path relative to the manifest's directory; must stay inside it. |
| `kind` | **yes** | string | `article` · `book` · `podcast_episode` · `video` · `documentary` · `report` · `other`. No default; an item without it is rejected. |
| `title` | no | string | Overrides extracted title. |
| `authors` | no | string[] | Overrides extracted authors. |
| `source` | no | object | `{id, name, url}`. Overrides derived source. |
| `published_at` | no | string | `YYYY-MM-DD` or RFC 3339. |
| `updated_at` | no | string | RFC 3339. |
| `language` | no | string | BCP 47, e.g. `en`, `pt-BR`. |
| `summary` | no | string | Operator-written abstract. |
| `topics` | no | object[] | `[{slug, name, category}]`. |
| `translator` | **book only** | string | Never inferred. Rejected on any other kind. |
| `edition` | **book only** | string | Never inferred. Rejected on any other kind. |
| `canonical_url` | no | string | Usually resolved from the locator. An item may override it, but it must still point at a page, or an EPUB/PDF for a book. |

Rules the loader enforces, each with an error naming the line:

1. `kind` is present and is one of the seven. Absent is an error, not `article`.
2. Exactly one of `url` or `file`. Two or none is an error.
3. `canonical_url` must resolve for every kind except `other`; a `book`'s must be
   a downloadable EPUB or PDF.
4. `translator` and `edition` only on `kind: book`.
5. `provider` and `external_id` derive deterministically from the locator unless
   overridden; two items resolving to the same pair is a duplicate error.
6. An unknown field is an error, not a silent drop.

### Example: a mixed corpus

```jsonl
# Articles
{"url":"https://example.org/articles/river-systems","kind":"article","title":"River Systems","authors":["A. Example"],"topics":[{"slug":"hydrology","name":"Hydrology","category":"science"}]}
{"url":"https://example.org/articles/wetlands","kind":"article","language":"en","summary":"A short operator-written abstract."}

# A book, local EPUB, with provenance that was read and confirmed by hand
{"file":"books/example-novel.epub","kind":"book","title":"Example Novel","authors":["B. Author"],"translator":"C. Translator","edition":"2nd revised","canonical_url":"https://example.org/downloads/example-novel.epub"}

# A book supplied as a PDF download URL
{"url":"https://example.org/downloads/example-monograph.pdf","kind":"book","title":"Example Monograph","published_at":"1998-05-01"}

# A podcast episode and a video, both already transcribed elsewhere later
{"url":"https://example.org/episodes/17","kind":"podcast_episode","title":"Episode 17"}
{"url":"https://www.youtube.com/watch?v=example","kind":"video","title":"A Talk"}

# Anything the contract does not model
{"file":"misc/notes.txt","kind":"other","title":"Working notes"}
```

### Example: a full contract document (after extraction)

The manifest is the *input*. After extraction the importer emits contract JSON,
which is what `PUT /v1/documents` accepts and what `tributary push` already
sends. This is the exact shape validated by `schemas/document.v1.json`:

```json
{
  "provider": "example-corpus",
  "external_id": "example-novel",
  "kind": "book",
  "title": "Example Novel",
  "authors": ["B. Author"],
  "source": {"id": "example", "name": "Example Press", "url": "https://example.org"},
  "published_at": "1998-05-01",
  "updated_at": "2026-12-03T00:00:00Z",
  "language": "en",
  "canonical_url": "https://example.org/downloads/example-novel.epub",
  "sections": [
    {"path": ["Chapter One"], "title": "Chapter One", "text": "The first paragraph of the chapter."},
    {"path": ["Chapter Two"], "title": "Chapter Two", "text": "The second chapter begins here."}
  ]
}
```

Required at the contract level: `provider`, `external_id`, `kind`, `title`,
`authors`, `source`, `published_at`, `topics`, `updated_at`, and exactly one of
`sections` or `segments`. `translator` and `edition` join this shape in T42 as
optional book-only fields.

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `internal/corpus/manifest.go`, `internal/corpus/manifest_test.go`, an example manifest under `internal/corpus/testdata/` or `samples/`.
- Spokes: `go.mdc`, `ingest.mdc`, `corpus-import.mdc`, `private-material.mdc` (neutral example only), `jsonschema.mdc` if the manifest reuses the document schema shape.
- Reuse `internal/contract` kinds and the contract's URL checks rather than writing a second URL validator. `contract.ValidURL` exists for exactly this (exported in this task).
- Pitfall: never resolve a locator through `provider`; the manifest is the only source of truth for what a locator means.
- Reference: `planning/intents/F06.md` decisions 2, 7, 8.

## Learnings

- **Manifest errors are values, not fatals.** Returning `([]Item, ItemErrors, error)` keeps "the file is unreadable" separate from "line 12 is wrong", which is what makes a per-item failure survivable. The `error` return is only for I/O.
- **A second boundary needs the first boundary's predicate.** The manifest and the document contract both judge URLs. Exporting `contract.ValidURL` instead of copying the regex means the two can never drift, and the contract's own tests then cover the manifest's rule.
- **Physical line numbers are part of the error contract**, so `bufio.Scanner` with a counting loop beats a streaming `json.Decoder`: the decoder reports byte offsets, which an operator cannot jump to.
- **A non-object JSON line needs its own message.** Go's unmarshal error for `"string"` into a struct is unreadable in an operator-facing message; check the leading `{` first.

## Reality notes

- The plan proposed four slices; the implementation landed as one code slice plus one verification slice, because the types, loader, identity derivation and example manifest only make sense together and each alone would leave `make verify` unable to compile the tests. Recorded here rather than silently.

## Execution plan (filled by /task-1-plan)

**Date:**
**Codebase snapshot:**
**Feature:** F06
**Execute model:** medium/small (default)
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- Goal: a pure, testable loader for the JSONL manifest described in this stub's **Manifest format** section. It turns a file into `[]corpus.Item`, each resolved to a locator plus a `canonical_url`, with every rejection reported per item and naming its line. No network, no filesystem read of locators, no database.
- New package `internal/corpus`. Nothing exists there yet.
- Key facts verified in the codebase: `contract.Validate([]byte, maxBytes) (Document, *Error)` is the boundary validator; `contract.Kind` already has the seven kinds (`article`, `podcast_episode`, `video`, `book`, `report`, `documentary`, `other`); `internal/reading/links.go` owns URL and deny-host handling, so reuse its `normalizeHost`/denyz semantics rather than writing a second matcher.
- Invariants: `kind` is required with no default; unknown fields are errors, not silent drops; a loader error never aborts the batch; the loader does no I/O beyond reading the manifest file and checking a `file` locator stays inside the manifest directory.

### Reality check
- `internal/corpus` does not exist (confirmed).
- `contract.Validate` takes raw JSON and a byte limit and returns typed `*contract.Error` violations; the manifest is a *narrower* shape, so validate items with a hand-written decoder rather than `contract.Validate` (a manifest has no `provider`/`sections` yet).
- No JSONL helper exists in the repo; use `bufio.Scanner` with an explicit buffer bound instead of `encoding/json.Decoder` streaming, because line numbers are part of the error contract.

### Steps
1. Write `internal/corpus/manifest.go` types: `Item` (URL, File, Kind, Title, Authors, Source, PublishedAt, UpdatedAt, Language, Summary, Topics, Translator, Edition), `Locator` (kind + resolved path or URL), `ItemError` (line, locator, message). → verify: `go build ./internal/corpus/` compiles.
2. Behavior change: write failing tests in `internal/corpus/manifest_test.go` for the loader table below (valid URL item, valid file item, missing `kind`, unknown `kind`, both locators, neither locator, `file` escaping the manifest dir, missing `canonical_url` on a non-`other` kind, `other` without one accepted, `translator` on a non-book rejected, unknown field rejected, duplicate `provider`+`external_id`, `#` comment ignored, blank line ignored, malformed JSON reports its line). → verify: `go test ./internal/corpus/` fails for the intended reason.
3. Implement `LoadManifest(r io.Reader, dir string) ([]Item, []ItemError, error)` and the per-line `parseItem`. → verify: step 2's tests pass.
4. Add `cmd`-free derivation: `provider`/`external_id` from an explicit override, else a documented deterministic function of the locator (host + path for URLs, base name for files), normalised and hashed where needed; duplicate detection across the whole file. → verify: determinism test passes; duplicate test passes.
5. Commit the neutral example manifest at `internal/corpus/testdata/example.jsonl` matching the stub's example block, and a test that it loads with zero errors. → verify: that test passes.
6. Run `make verify`. → verify: green.

### Tests to add
- Table-driven `TestLoadManifest` covering every row in step 2, asserting the returned item or the `ItemError.Line` and message.
- `TestLoadManifestExample` — the committed `testdata/example.jsonl` loads with zero errors and yields the expected count.
- `TestManifestDeterminism` — the same bytes produce identical derived `provider`/`external_id` across repeated loads.
- `TestManifestFileEscape` — `{"file":"../x.epub"}` is rejected and the error names the line.
- `TestManifestPathIndependence` — loading from two different working directories with an absolute manifest path yields identical items.

### Commit subjects
1. `F06 T39 S1 Add the manifest item types and locator resolution.`
2. `F06 T39 S2 Load the JSONL manifest with per-line errors.`
3. `F06 T39 S3 Derive stable provider and external identifiers.`
4. `F06 T39 S4 Commit the neutral example manifest and its test.`

### Verify commands
- `go test ./internal/corpus/`
- `make verify`

### Risks / pitfalls
- Line numbers: a `Scanner` counts physical lines including comments and blanks. Report the physical line so an operator can jump to it.
- Bound the scanner (`scanner.Buffer(make([]byte, 0, 64*1024), maxLineBytes)`) so a pathological line cannot exhaust memory; that is the same bounded-memory constraint the importer carries.
- Do not resolve `file` against the process working directory; always against the manifest's directory.
- Do not validate `canonical_url` with a second regex: reuse the contract's URL acceptance so the two cannot disagree.
- Unknown-field rejection must not fire on `kind` or the locator fields; keep one allow-list derived from the field table.

### Pause points
- none

### Out of scope
- Fetching, extraction, chunking, the intermediate cache, and the export endpoint (`T40`, `T41`, `T43`).
- Any `cmd/` binary; `T41` adds that.
- `translator`/`edition` *contract* validation; `T42` adds the schema rule. This task only accepts and carries them.

## Test Plan

- Table-driven manifest tests with `t.TempDir()` fixtures: valid URL item; valid file item; each missing required field; duplicate `provider` and `external_id`; unknown locator kind; `book` with a non-download URL; missing `canonical_url` on a non-`other` kind; `other` without one accepted.
- Path test: a `file` locator attempting to escape the manifest directory is rejected.
- Determinism test: the same manifest yields the same derived `provider`/`external_id` on repeated loads.
- Example manifest test: it loads with zero errors.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] A manifest with URL and file locators loads and validates without touching the network.
- [ ] The documented field table and both examples in this stub describe exactly what the loader accepts: every field named there is accepted, every rule is enforced, and the examples load clean.
- [ ] A `#` comment line and a blank line are ignored; a malformed line reports its line number.
- [ ] An unknown field is rejected by name rather than ignored.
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

- `make verify` green at `16bdbb5` (lint + Go tests + web tests + web build + Go build).
- `go test ./internal/corpus/ -count=1` green: 9 test functions, 30 cases.
- Failing test seen first: `undefined: LoadManifest` before `load.go` existed.
- `go test ./internal/contract/ -run TestValidURL` green (11 cases) before the loader used it.
- Security: not applicable — no auth, no secrets, no untrusted network input. The one boundary (a file locator escaping the manifest directory) is covered by `TestLoadManifestRejections/file_escapes_dir`.
- Observability: **Nothing to observe** — a pure library with no long-running path and no logger.

## Files Modified

- `internal/contract/validate.go` — exported `ValidURL`; `checkURL` now delegates.
- `internal/contract/url_test.go` — new.
- `internal/corpus/manifest.go`, `internal/corpus/load.go` — new.
- `internal/corpus/manifest_test.go` — new.
- `internal/corpus/testdata/example.jsonl` — new.

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | `F06 T39 S1 Load the JSONL manifest with per-line errors.` | `16bdbb5` |
| S2 | `F06 T39 S2 Record the corpus manifest verification.` | `e521cf2` |
| S3 | `F06 T39 S3 Record close-out for the corpus manifest.` | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

Nothing to test by hand yet — `internal/corpus` is a library with no binary. Its
behaviour is covered by `go test ./internal/corpus/`. A runnable manifest arrives
with the `tributary-import` command in T41.

To see it work now:

```bash
go test ./internal/corpus/ -run TestLoadManifest -v
```

Success looks like every case passing, including `TestLoadManifestRejections`,
which asserts that a missing `kind`, an unknown field and a file locator
escaping the manifest directory are each reported against their line.

## Learnings

*(Filled by `/task-3-complete` / dialectic — link rule entries)*

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*
