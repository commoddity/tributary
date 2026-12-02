# T13 — Reading units

**Status**: Done
**Feature**: F02
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T12
**Next**: T14
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

Delivers `internal/reading`: small-to-big expansion of a hit into its readable parent unit (whole article or its section, the book section window, the transcript window), a locator on every unit and hit, and deep links (text fragments, media time offsets, book citation strings) that never point at denied hosts. It follows T12 because it expands T12's hits, and precedes the display policy (T14) because the policy trims the units built here.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-02 | planned | Pending | Planned | execution plan for reading units, locators, and deep links | — |
| 2026-12-02 | started | Planned | InProgress | execution of reading units | task-2-execute |
| 2026-12-02 | completed | InProgress | Done | close-out; push skipped by human override | task-3-complete |

## Requirements

- [x] Article unit: whole article when ≤ 4,000 tokens, else the section containing the hit (F02 D6)
- [x] Book/report unit: deepest-level section containing the hit, capped at 4,000 tokens as a window centred on the hit (F02 D6)
- [x] Transcript unit: 120 s before to 120 s after the hit (configurable), or the provider-supplied chapter when present (F02 D6)
- [x] Locator on every unit and hit: `{document_id, section_path | start_ms/end_ms, char_start/char_end}` (F02 D6)
- [x] Deep links: article canonical URL + `#:~:text=start,end` from the passage's first/last few words; video known-platform `t=`/`start=` (platform list chosen during `/task-1-plan`) else `#t=<seconds>`; podcast `#t=<seconds>`; book citation string (title, section path) plus a reader-view link when policy allows (route chosen during `/task-1-plan`; view lands in T24) (F02 D7)
- [x] Host deny-list (config, e.g. `links.deny_hosts`): no link to a denied host is ever emitted (F02 D7)
- [x] `Retriever.Expand(ctx, chunkID)` returns the reading unit; T12 hits carry `deep_link` and full locator (F02 D11)
- [x] Token counts reuse F01's approximate tokenizer (F01 D11)

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Suggested files: `internal/reading/{unit.go,locator.go,links.go}`, `queries/reading.sql`.
- Deep-link builder is a pure function of (document metadata, locator, passage text, deny-list) — table-test it per kind. Percent-encode fragment terms and escape `-`, `,`, `&` per the text-fragment syntax.
- Read `.cursor/rules/retrieval.mdc`, `.cursor/rules/database.mdc`, `.cursor/rules/go.mdc`.
- Pitfalls: char offsets must index normalized stored text (F01 D10), not provider text; window centring at document start/end must clamp; merged hits from T12 diversity need a locator spanning both chunks.
- Reference: `planning/intents/F02.md` D6, D7; F01 D6 (segments, `canonical_url`, `media_url`).

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-02
**Codebase snapshot:** `8437667` on `T13-reading-units`, branched from `T12-hybrid-search`. Clean tree. No `internal/reading/`, no `queries/reading.sql`, no reading or links config keys.
**Feature:** F02
**Execute model:** medium/small
**Behavior change:** yes
**Irreversible:** no

Size check: the title is one capability. The product acceptance bullets are the unit rules, locators and deep links, the deny-list, and the docs page. Config and docs are slices of this task. No split.

### Binding choices

Later tasks copy these lines.

- Token cap is the constant `reading.MaxTokens = 4000`. It is approximate cl100k via `chunk.Count`. It is not a config key. `reading.transcript_pad` is the only reading knob (default `120s`, allowed `0s`–`600s`).
- `links.deny_hosts` is one comma-separated scalar. A YAML sequence is invalid. Empty string means no denied hosts. Match is lowercase `url.Hostname()` equality, or a subdomain of a listed host (`host == entry` or `strings.HasSuffix(host, "."+entry)`).
- Known video hosts, kind `video` or `documentary` only: `youtube.com`, `www.youtube.com`, `m.youtube.com`, `music.youtube.com`, `youtube-nocookie.com`, and `www.youtube-nocookie.com` with path `/embed` or prefix `/embed/` get query `start=<integer seconds>`. Those hosts on any other path, and host `youtu.be`, get query `t=<integer seconds>`. `start` on embeds is the YouTube player-parameters page opened 2026-12-02. `t=` on watch and `youtu.be` follows F02 D7. Every other host, including Vimeo, uses a `#t=<seconds>` fragment. Podcast episodes always use `#t=<seconds>`, including when the media host is YouTube.
- Book and report deep link is the reader path when `OmitReaderLink` is false. T13 leaves it false. T14 sets it when display policy forbids the reader. The path T24 implements is `/read/{documentID}` with repeated `section` query values in path order, plus either `char_start` and `char_end` or `start_ms` and `end_ms`.
- The v1 contract has no transcript chapter column. `Select` honors a non-nil `*Chapter` in tests. `Expand` always passes nil. A later contract change can plumb a stored chapter through that argument.
- Locator JSON names are `document_id`, `section_path`, `start_ms`, `end_ms`, `char_start`, `char_end`. Go fields stay `StartChar` and `EndChar`. Text units set path and char offsets. Transcript units set `start_ms` and `end_ms`. `cmd/tributary` does not construct `search.Service` in this task.

### Context for executor

`internal/reading` is pure. It chooses the parent text and builds links. `internal/search.Service` loads rows and calls it. `Retriever` gains `Expand`. Search hits keep today's flat locator fields. After `Diversify`, `Search` fills `Locator`, `DeepLink`, and `Citation`.

Article (kind `article`, sections): `chunk.Count` of every section body joined by `"\n\n"` is at most 4000 → return that joined text. Otherwise return only the section that contains the hit, with no further cap. Book, report, and any other sections document: return the chunk's own section when its count is at most 4000; otherwise a window of at most 4000 tokens centred on the hit. Segment documents: whole segments overlapping `[hitStart-pad, hitEnd+pad)`, clamped at 0 and the last segment end. A `Chapter` that contains the hit replaces that window.

Char offsets are Unicode code points in the normalized section stream. `contract.Normalize` inserts a 2-code-point gap between sections (`internal/contract/normalize.go`, unexported `sectionJoin`). Join displayed section text with `"\n\n"`. Chunk `text` is a substring of one section. Passage text for a text fragment is the hit chunk text, or merged chunk texts in ordinal order joined by `"\n\n"`. Unit text is the parent. Headers stay out of both.

Key files:

- `internal/reading/unit.go`, `internal/reading/unit_test.go` — `Select`
- `internal/reading/links.go`, `internal/reading/links_test.go` — `Link`, `Locator`
- `internal/reading/doc.go` — package comment
- `queries/reading.sql`, `internal/store/reading.go`, generated `internal/store/db/*` via `make sqlc`
- `internal/search/search.go`, `internal/search/diversity.go`, `internal/search/assemble.go`, `internal/search/assemble_test.go`, `internal/search/expand_integration_test.go`
- `internal/config/config.go`, `internal/config/config_test.go`, `tributary.example.yaml`
- `docs/src/content/docs/concepts/retrieval.md`, `docs/src/content/docs/reference/configuration.md`, `docs/src/content/docs/architecture.md`

Invariants:

- Tests use `chunk.Count` and in-memory documents. No paid API. Integration tests use `//go:build integration` and the local Compose DB.
- sqlc output is committed in the same commit as `queries/reading.sql`. Do not hand-edit `internal/store/db`.
- Only `internal/config` reads the environment. New keys go through `allowed`, `defaults`, `envKeys`, and a loader. Errors use `config: invalid <key>` and `config: unknown key "<key>"` and do not echo the value.
- `chunk.Count` is the only token counter. Guarded encoder stays in `internal/chunk`.
- Info logs for `Expand` are `took_ms` and `chunk_id` on component `search`. No passage text, fragment, or URL.
- Sample files stay sections-only. The transcript fixture is built inside the integration test.
- Stage named paths. `make verify` is green before each commit. The pre-commit hook runs it, so commit a slice only after its new test passes.

### Reality check

- `Retriever` is `Search` only (`internal/search/search.go`). `Hit` has flat `SectionPath`, `StartChar`, `EndChar`, `StartMS`, `EndMS`, and `ChunkIDs`. Diversity already spans char and ms with min/max and keeps the lowest-ordinal section path (`internal/search/diversity.go`). There is no `deep_link`.
- `ListChunksByIDs` returns locator columns and not `text`. `GetDocumentMeta` has kind, title, `CanonicalURL`, `MediaURL`. No section or segment read query exists.
- Text chunks and transcript chunks are mutually exclusive in the `chunks` CHECK. Offsets are written in `internal/chunk/text.go` from normalized section starts.
- Config values are scalars (`parseYAML` rejects non-scalars). Sections today: `http`, `log`, `ingest`, `chunk`, `embed`, `search`.
- Samples are 10 articles and 3 books. `samples/corpus_test.go` rejects `segments`. Every sample JSON has a Gutenberg `canonical_url` and a null `media_url`.
- `docs/src/content/docs/concepts/retrieval.md` says reading units and deep links are not in the library yet. `configuration.md` reserves Display for T14.
- T12 reality that still matters: chunk ids are not stable across databases. `embed.NewFake` is a hash, not a semantic neighbor. This task adds no migration.

### Steps

1. **S1 — plan only.** Commit this task file and the INDEX row. → verify: `git log -1 --format=%s` equals subject S1, and `make verify` is green.

2. **S2 — pure selection and links.** Add the signatures below with bodies that return `errors.New("reading: not implemented")` and `("", "")`. Add the table tests. → verify: `go test ./internal/reading/ -count=1` fails because `Select` returns `reading: not implemented` and `Link` returns empty strings.

   Then implement `Select` and `Link`. → verify: `go test ./internal/reading/ -count=1` passes. Commit S2.

   ```go
   const MaxTokens = 4000

   type Chapter struct {
       StartMs, EndMs int64
       Text           string
   }

   type Span struct {
       SectionPath    []string
       StartChar      *int
       EndChar        *int
       StartMs        *int64
       EndMs          *int64
   }

   type Locator struct {
       DocumentID  int64    `json:"document_id"`
       SectionPath []string `json:"section_path,omitempty"`
       StartMs     *int64   `json:"start_ms,omitempty"`
       EndMs       *int64   `json:"end_ms,omitempty"`
       StartChar   *int     `json:"char_start,omitempty"`
       EndChar     *int     `json:"char_end,omitempty"`
   }

   func Select(doc contract.Document, ch chunk.Chunk, pad time.Duration, chapter *Chapter) (string, Span, error)

   type LinkInput struct {
       Kind          contract.Kind
       Title         string
       CanonicalURL  string
       MediaURL      string
       DocumentID    int64
       SectionPath   []string
       Passage       string
       StartChar     *int
       EndChar       *int
       StartMs       *int64
       EndMs         *int64
       DenyHosts     []string
       OmitReaderLink bool
   }

   func Link(in LinkInput) (deepLink, citation string)
   func LocatorFrom(documentID int64, span Span) Locator
   ```

   `Select` rules:

   - `doc.Sections != nil` and `doc.Segments != nil` → error `reading: document has both sections and segments`.
   - `doc.Segments != nil`: transcript mode. `pad < 0` → error `reading: invalid pad`.
   - Transcript math: `wantStart = *ch.StartMs - pad.Milliseconds()`, `wantEnd = *ch.EndMs + pad.Milliseconds()`. Clamp `wantStart` to 0. Include every segment with `start_ms < wantEnd && end_ms > wantStart`, in ordinal order. Unit text is those `text` values joined by `"\n\n"`. Span times are the first included `start_ms` and the last included `end_ms`. Section path and char pointers stay nil.
   - When `chapter != nil` and `*ch.StartMs >= chapter.StartMs` and `*ch.EndMs <= chapter.EndMs`, the unit text is `chapter.Text` and the span times are the chapter bounds.
   - Sections mode, kind `article`: let `whole` be section texts in ordinal order joined by `"\n\n"`. When `chunk.Count(whole) <= MaxTokens`, return `whole`. Span path is nil when more than one section has non-empty text; a single section keeps that path (empty path stays a non-nil empty slice). Chars are the first section `StartChar` and the last section `EndChar`.
   - When the article is over the cap, return `doc.Sections[*ch.SectionIndex]` text and that section's path and char bounds. A section over 4000 tokens is still returned whole.
   - Every other sections kind uses the book window on `doc.Sections[*ch.SectionIndex]`. Hit rune range inside the section is `*ch.StartChar - section.StartChar` through `*ch.EndChar - section.StartChar`, clamped to the section. When `chunk.Count(section.Text) <= MaxTokens`, return the whole section.
   - Otherwise split the section on `"\n\n"` using the same 2-code-point gap as `internal/chunk/text.go`. Seed is every paragraph overlapping the hit. Grow one paragraph at a time. When both neighbors fit under `MaxTokens`, take the side whose new window centre is closer to the hit midpoint `(hitStart+hitEnd)/2`; a tie takes the following paragraph. Stop when neither neighbor fits. Return `string([]rune(section.Text)[lo:hi])` with document chars `section.StartChar+lo` and `section.StartChar+hi`.
   - When the seed alone counts over `MaxTokens`, start from the hit rune range when that range counts at most `MaxTokens`, otherwise from the hit midpoint. Binary-search a radius around that centre, clamp to the section, then extend the side that still has runes while the count stays at most `MaxTokens`. The hit midpoint lies inside the result. A hit at the start yields `lo == 0`. A hit at the end yields `hi ==` rune count.
   - Missing `SectionIndex`, an index outside the slice, or a nil char/ms pointer for the active mode → `reading: chunk locator incomplete`. `chunk.Count` errors wrap as `reading: count tokens: %w`.

   `Link` rules:

   - Citation for `book` and `report` is the title. When the path is non-empty, append `" — "` and the path joined by `" > "`. Other kinds cite nothing. Book and report return from `Link` after that citation and the reader path below. They do not also append the canonical URL.
   - `OmitReaderLink == false` for `book` and `report`: deep link is the reader path. `OmitReaderLink == true` leaves the deep link empty. Build it with `net/url`: path `/read/` plus decimal `DocumentID`, query `section` repeated in order (`url.Values.Add`), and `char_start`/`char_end` or `start_ms`/`end_ms` from the set pointers. The string has no scheme or host.
   - `article` and `other`: use `CanonicalURL`. `video` and `documentary`: use `MediaURL`, and when it is empty use `CanonicalURL`. `podcast_episode`: use `MediaURL`, then `CanonicalURL`.
   - Parse with `url.Parse`. Empty, relative, or invalid URLs yield an empty deep link. Hostname compare is `strings.ToLower(u.Hostname())` against `DenyHosts`. A denied host yields an empty deep link. The reader path is not host-checked.
   - Article, other, and any non-media kind that used a canonical URL: delete the fragment and set `#:~:text=` from the passage. `video` and `documentary` on a known host: set the query parameter in the table above and keep other query keys. Replace an existing `t` or `start`. All remaining media links, and every podcast: set fragment `t=<seconds>` and drop any previous fragment.
   - Seconds are `int(*StartMs / 1000)`, and a negative value becomes 0. A nil `StartMs` leaves the URL without `t`, `start`, or `#t`.
   - Text fragment terms use `strings.Fields`. Zero words → URL with no `:~:text`. 1–12 words → one term, unless the encoded term is longer than 300 bytes, in which case use the first 6 and last 6 (or the whole passage when it has fewer than 12). 13 or more words → first 6 and last 6 as `textStart,textEnd`. Encode each term as UTF-8. A byte stays raw only when it is an ASCII letter or digit or one of `! $ ' ( ) * + . / : ; = ? @ _ ~`. Every other byte, including `-`, `,`, `&`, and space, is `%` plus two uppercase hex digits.

3. **S3 — store reads and `Expand`.** Add `queries/reading.sql` and run `make sqlc`. Wrap the rows in `internal/store/reading.go` with plain Go fields (`*int`, `*int64`, `[]string`). Extend `searchStore` with the four methods. `*store.Store` already satisfies the existing three search methods.

   Queries, all ordered by `ordinal` except the id lookup:

   - `GetReadingChunk :one` — `chunks` joined to `documents` on `chunks.id = $1`. Columns: chunk id, document id, ordinal, `text`, `token_count`, `section_path`, `section_index`, `start_char`, `end_char`, `start_ms`, `end_ms`, `segment_start`, `segment_end`, `documents.kind`, `content_kind`, `title`, `canonical_url`, `media_url`.
   - `ListReadingSections :many` — `ordinal, path, title, text, start_char, end_char` for one `document_id`.
   - `ListReadingSegments :many` — `ordinal, start_ms, end_ms, text` for one `document_id`. Words stay unloaded.
   - `ListChunkTexts :many` — `id, ordinal, text, document_id` where `id = ANY($1::bigint[])`, same array style as `ListChunksByIDs`.

   Map `pgx.ErrNoRows` on the chunk lookup to `reading.ErrNotFound` (`errors.New("reading: chunk not found")`) at the `Expand` boundary. Other store errors wrap as `store: <operation>: %w`.

   Add `Expand` on `Service` returning a temporary `errors.New("search: expand not implemented")`, and add `expand_integration_test.go` with the build tag. → verify: `go test -tags integration ./internal/search/ -count=1 -run TestExpandMatchesSelect` fails with `search: expand not implemented`.

   Then implement `Expand`:

   - Load the chunk, the section list or the segment list, and rebuild a `contract.Document` plus the matching `chunk.Chunk` (text and locator fields only). Call `Select` with `s.options.TranscriptPad` and a nil chapter.
   - Call `Link` with the chunk text as `Passage`, `OmitReaderLink: s.options.OmitReaderLink`, and `DenyHosts: s.options.DenyHosts`.
   - Return `reading.Unit{ChunkID, Kind, Title, Text, Locator, DeepLink, Citation}`.
   - Log success and failure as specified above. `New` does not rewrite a zero pad. Callers that want 120 seconds set it.

   Integration test `TestExpandMatchesSelect` uses `openSearchDB` and the `ingest.Pipeline` setup in `ingestFiles` (`internal/search/search_integration_test.go`). `Pipeline.Upsert` takes contract JSON. Pass `samples/articles/pg-6842.json` and `samples/books/pg-549.json` through `loadSample`, plus one marshaled `podcast_episode` whose segments are 0–30s, 100–130s, and 200–230s with distinct sentences. Validate, normalize, and `chunk.Split` that JSON the same way `loadSample` does, with `MaxTokens: 400` and `TranscriptWindow: 90s`. Match stored chunks from `ListChunks` to split chunks by ordinal. For the first and a middle chunk of each document, `Expand` text, span, deep link, and citation equal `Select` and `Link` on that normalized document. Transcript pad in that test is `120 * time.Second`. Nil URL pointers become empty strings on `LinkInput`. A missing id returns `reading.ErrNotFound`. → verify: that test passes. `make verify` stays green. Commit S3.

4. **S4 — hits.** Add `Locator reading.Locator`, `DeepLink string`, and `Citation string` to `Hit`. Add `Assemble(hits []Hit, rows []store.ChunkText, metas map[int64]store.ReadingDoc, deny []string, omitReader bool) ([]Hit, error)` in `internal/search/assemble.go`. It copies each hit, sets `Locator` from the flat fields through `reading.LocatorFrom` (ms set → path and chars nil; chars set → ms nil), joins row texts in `ChunkIDs` order with `"\n\n"`, and calls `reading.Link`. A missing row returns `search: chunk text: %w`.

   Write `assemble_test.go` first against an `Assemble` that returns the hits unchanged. → verify: `go test ./internal/search/ -count=1 -run TestAssemble` fails because `DeepLink` is empty on an article row whose canonical URL is `https://example.com/a` and whose passage contains `alpha-beta`.

   Then implement `Assemble` and call it from `Search` after `Diversify`, loading texts and per-document meta through the new store methods. One missing chunk fails the search. → verify: `TestAssemble` passes and `TestDiversify` still passes. Add `TestSearchHitsCarryLinks` under the integration tag: on the sample corpus, every hit has `Locator.DocumentID == DocumentID`, a text hit has non-nil char offsets, an article deep link contains `#:~:text=`, and a book deep link has prefix `/read/` plus a non-empty citation. → verify: `go test -tags integration ./internal/search/ -count=1 -run 'TestExpandMatchesSelect|TestSearchHitsCarryLinks'` passes. Commit S4.

5. **S5 — config.** Add `ReadingTranscriptPad time.Duration` and `LinksDenyHosts []string` to `Config`, whitelist `reading.transcript_pad` and `links.deny_hosts`, and set defaults `120s` and `""` in the `defaults` map. Leave the loader unwritten, so the struct fields stay zero. Extend the `defaults` composite in `internal/config/config_test.go` with `ReadingTranscriptPad: 120 * time.Second` and add these cases:

   - `reading:\n  transcript_pad: 601s\n` → error contains `config: invalid reading.transcript_pad` and does not contain `601`
   - `reading:\n  transcript_pad: 0s\n` → success, pad 0
   - `links:\n  deny_hosts: "Example.COM, files.example"\n` → `[]string{"example.com", "files.example"}`
   - `links:\n  deny_hosts:\n    - example.com\n` → `config: invalid links.deny_hosts` (the existing scalar check)
   - `links:\n  nope: 1\n` → `config: unknown key "links.nope"`

   → verify: `go test ./internal/config/ -count=1` fails on `empty file` because the pad is `0s`, and fails on `transcript_pad: 601s` because `err` is nil.

   Then load the two keys. Env names are `TRIBUTARY_READING__TRANSCRIPT_PAD` and `TRIBUTARY_LINKS__DENY_HOSTS`. Parse the pad with `time.ParseDuration` and accept 0 through 600 seconds. Split deny hosts on commas, trim, lowercase, and drop empty pieces. Reject a piece that is not a hostname of letters, digits, dots, and hyphens, or that starts or ends with a dot or hyphen, or that contains `..`. An empty string stays a nil slice. Put both keys in `tributary.example.yaml`. The example-file test expects the same defaults. → verify: `go test ./internal/config/ -count=1` passes. Commit S5.

6. **S6 — docs.** In `retrieval.md`, describe article, book/report, and transcript units, the 4000-token approximate count, locators, text fragments, YouTube `t`/`start`, `#t=`, the reader path, and `links.deny_hosts`. State that the HTTP search API is still absent. In `configuration.md`, add `## Reading` and `## Links` after `## Search` with the keys, defaults, env names, and ranges. Leave the Display bullet under `## Later sections`. In `architecture.md`, add reading units and deep links to the sentence that lists what exists today. → verify: `make docs` exits 0, and `rg -n "transcript_pad|deny_hosts|reading unit" docs/src/content/docs/concepts/retrieval.md docs/src/content/docs/reference/configuration.md` shows the new keys. Commit S6.

### Tests to add

- `TestSelect`: short article (both sections), long article (hit section only), book sibling sections (deepest path only), book window in the middle, window clamped at the start, window clamped at the end, transcript pad including the overlapping segments, transcript clamped at 0, chapter override, chapter that does not contain the hit (pad wins).
- `TestLink`: `-`, `,`, and `&` become `%2D`, `%2C`, and `%26`; short passage is one term; long passage is `textStart,textEnd`; YouTube watch and `youtu.be` use `t`; YouTube `/embed/` uses `start`; `vimeo.com` uses `#t=`; a podcast on `youtube.com` uses `#t=`; denied host and its subdomain yield `""`; `notexample.com` still links when `example.com` is denied; book citation plus `/read/{id}`; `OmitReaderLink` leaves the citation and an empty deep link; invalid canonical URL yields `""`.
- `TestAssemble` and the two integration tests named in the steps.
- Config cases named in S5.

Build each long section in a loop that appends a sentence and a blank line until `chunk.Count` crosses 4000. Compare windows with `chunk.Count` and string contains, so the tests do not depend on a magic rune length.

### Commit subjects

1. `F02 T13 S1 Record the reading unit plan.`
2. `F02 T13 S2 Add reading unit selection and deep links.`
3. `F02 T13 S3 Add Expand over stored sections and segments.`
4. `F02 T13 S4 Attach locators and deep links to search hits.`
5. `F02 T13 S5 Add the reading and link configuration keys.`
6. `F02 T13 S6 Document reading units and deep links.`

### Verify commands

- `make verify`
- `go test ./internal/reading/ ./internal/search/ ./internal/config/ -count=1`
- `go test -tags integration ./internal/search/ -count=1 -run 'TestExpandMatchesSelect|TestSearchHitsCarryLinks'`
- `make test-integration`
- `make docs`

### Risks / pitfalls

- `chunk.Count` is not additive. Count the joined string that will be returned.
- Paragraph gaps are two code points. Slice the original section runes; do not rebuild the section by guessing a separator other than the stored text.
- Merged hits keep the T12 locator: lowest-ordinal section path, minimum start, maximum end. The passage is the chunk texts in that order.
- `encodeURIComponent` leaves `-` raw. The fragment encoder still percent-encodes it.
- A book sample has a canonical URL. Its deep link is the reader path. An article sample's deep link is the canonical URL plus the text fragment.
- `TestLoad` compares the whole `Config` value. Every success case picks up the new default pad.
- Generated sqlc names for nullable columns may be `pgtype` values. Convert them in `internal/store/reading.go`.

### Pause points

- none

### Out of scope

- Display policy trimming, `display.full_text`, and any change to quote length (T14).
- HTTP `/v1/expand`, OpenAPI, and MCP (T16, T17).
- The reader page, player seek, and word-level timestamps (T23, T24). This task only emits the path.
- A contract field or migration for transcript chapters.
- Diversity cap changes, reranking, and new sample files.
- Query parameters for Vimeo, Dailymotion, Twitch, or Wistia.
- Wiring `search.New` into `cmd/tributary`.

### Execute model recommendation

- medium/small (default)

## Test Plan

- Without T14: unit table tests for unit selection rules (short/long article, deep book section, window clamping, transcript ± window and chapter override), locators, and deep links per kind (fragment encoding, known vs unknown video platform, denied host → no link). Integration (`//go:build integration`, sample corpus): `Expand` on one article, one book section and one transcript chunk returns correct offsets/timestamps.
- Commands: `make verify`; `make test-integration`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] `Expand` returns the correct parent unit for an article, a book section and a transcript window with correct offsets/timestamps
- [x] Every search hit and unit carries a locator and a deep link appropriate to its kind
- [x] A document whose URL host is on the deny-list yields no link
- [x] Docs site retrieval concept page describes reading units, locators and deep links; configuration reference lists the new keys
- [x] Tests added or updated for new behavior
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `Fnn Tnn Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

- `make verify`: green (golangci-lint, `go test ./...`, build) after the docs edit.
- `go test ./internal/reading/ ./internal/search/ ./internal/config/ -count=1`: green on each slice that touched those packages.
- `go test -tags integration ./internal/search/ -count=1 -run 'TestExpandMatchesSelect|TestSearchHitsCarryLinks'`: green.
- `make test-integration`: green.
- `make docs`: exit 0. `rg` shows `transcript_pad`, `deny_hosts`, and `reading unit` in `docs/src/content/docs/concepts/retrieval.md` and `docs/src/content/docs/reference/configuration.md`.

### Close-out (2026-12-02)

- `make verify` green: golangci-lint 0 issues, `go test ./...` passed, `go build ./...` passed. Toolchain present: Makefile `verify`, `lefthook.yml` invokes `make verify`, `.golangci.yml`.
- Definition of done: acceptance criteria checked; selection, link, assemble, config, and integration tests cover the behavior; the diff stays inside this task; no secrets or debug output; subjects match the machine check; `reading.transcript_pad` and `links.deny_hosts` are in the slice; `Expand` is in-process and has no HTTP caller yet.
- Security: reviewed. Corpus URLs and passage text are untrusted. `Link` drops empty, relative, and non-http(s) URLs. Host denial compares IDNA lookup forms and a subdomain suffix, and never emits a denied host. Config rejects a bad deny-host token and does not echo the value. Reading SQL uses bound parameters. Expand logs `chunk_id` and `took_ms` only. No auth change: the library has no network boundary; the HTTP route is T16. The new module is `golang.org/x/net/idna`, named in `idna.mdc` with its docs URL. No migration. `git revert` undoes the branch.
- Observability: Nothing to observe — Expand is a library call, not a server, daemon, or worker. The call still logs success and failure with `took_ms` and `chunk_id`, and a failure adds `outcome`, `operation`, and `error_class`.
- Dialectic: nothing to capture — session was routine. The code graph is current. `.expand()` calls `Select()` (EXTRACTED). No new rule.
- Downstream: later stubs are not stale. README lists the IDNA dependency. `FUTURE.md` does not state a reading-unit fact. The retrieval, configuration, and architecture pages match the units and keys this task shipped. Feature sweep: not last task.
- Manual integration run: `TestExpandMatchesSelect` and `TestSearchHitsCarryLinks` passed against the local Compose database.
- Push skipped by human override. The branch stays local.

## Files Modified

- `internal/reading/` — `Select`, `Link`, locators, and deep-link encoding
- `queries/reading.sql`, `internal/store/reading.go`, `internal/store/db/` — reading queries
- `internal/search/` — `Expand`, hit locators, deep links, and citations
- `internal/config/`, `tributary.example.yaml` — `reading.transcript_pad` and `links.deny_hosts`
- `docs/src/content/docs/concepts/retrieval.md`, `docs/src/content/docs/reference/configuration.md`, `docs/src/content/docs/architecture.md`
- `.cursor/rules/idna.mdc`, `.cursor/rules/general.mdc`, `README.md`, `go.mod` — IDNA lookup for host denial

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F02 T13 S1 Record the reading unit plan. | 60dbbde |
| S2 | F02 T13 S2 Add reading unit selection and deep links. | c809b38 |
| S3 | F02 T13 S3 Add Expand over stored sections and segments. | 511aff8 |
| S4 | F02 T13 S4 Attach locators and deep links to search hits. | 724c558 |
| S5 | F02 T13 S5 Add the reading and link configuration keys. | c5405e9 |
| S6 | F02 T13 S6 Document reading units and deep links. | 9484b2f |
| S7 | F02 T13 S7 Record close-out for reading units. | a45b6d8 |
| S8 | F02 T13 S8 Record the code graph disposition. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

There is no HTTP expand route yet. The library runs against the local database:

```bash
make stack-up
go test -tags integration ./internal/search/ -count=1 -run 'TestExpandMatchesSelect|TestSearchHitsCarryLinks' -v
```

Success: both tests pass. `TestExpandMatchesSelect` checks an article, a book section, and a transcript window: expand text, span, deep link, and citation match `Select` and `Link`, and a missing chunk id returns `reading: chunk not found`. `TestSearchHitsCarryLinks` checks that every sample hit's locator document matches the hit, a text hit has character offsets, an article deep link contains `#:~:text=`, and a book deep link starts with `/read/` and has a citation.

Without a database, `go test ./internal/reading/ -count=1` covers unit selection and link encoding, including a denied host.

## Learnings

- Dialectic: nothing to capture — session was routine. The code graph is current. `.expand()` calls `Select()` (EXTRACTED). No new rule. Host denial is already in `idna.mdc`. Retrieval already requires a locator on every hit and forbids a link to a denied host.

## Reality notes

Recorded by `/task-1-plan` on 2026-12-02. T12 left flat locator fields on `Hit` and no `Expand`. The schema has no transcript chapter column, samples have no segments, and config values are scalars, so `links.deny_hosts` is a comma-separated string. Char offsets are `start_char`/`end_char` in the database and `char_start`/`char_end` in locator JSON. T12's note still holds: chunk ids are not stable across databases, and `embed.NewFake` is not a semantic neighbor. No migration in this task.

Close-out: shipped host denial runs `idna.Lookup.ToASCII` before equality or a subdomain comparison. The binding line that names raw `url.Hostname()` equality is the plan text, not the code. `OmitReaderLink` stays false for T14. Expand still passes a nil chapter.
