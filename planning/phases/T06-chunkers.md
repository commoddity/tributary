# T06 — Structure-aware chunkers

**Status**: Done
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
| 2026-12-02 | planned | Pending | Planned | execution plan; chunk record, config keys, tokenizer; size kept in this task as extra slices | task-1-plan |
| 2026-12-02 | started | Planned | InProgress | execute on branch T06-chunkers | task-2-execute |
| 2026-12-02 | completed | InProgress | Done | verify green, docs split wording matched to code, T09 reality note, pushed | task-3-complete |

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

**Date:** 2026-12-02
**Codebase snapshot:** branch `T06-chunkers` opened from `T05-document-contract` at `ee4bfdd`. `main` and `origin/main` are `71de5eb`. `internal/chunk/` is absent. Config keys are `http.listen`, `http.shutdown_timeout`, `log.level`, and `ingest.max_document_bytes`. Contract fixtures are `internal/contract/testdata/accept/{article,book,transcript}.json`. There is no `docs/src/content/docs/concepts/chunking.md`. ADR `docs/src/content/docs/decisions/0007-chunking.md` is the settled decision record. Concepts sidebar items are `concepts/retrieval`, `concepts/display-policy`, `concepts/research`.
**Feature:** F01
**Execute model:** medium/small
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Turn a normalized `contract.Document` into ordered chunks: section-bounded text, transcript windows, a deterministic header, an approximate token count, `chunker_version` `v1`, and a content hash. Pure library. `serve` does not call it. No database, no HTTP, no embedding.

The open choices are closed. Follow the 2026-12-02 entries in `.cursor/rules/decisions.mdc` titled "Chunking configuration", "Chunk record", "Chunking concepts page", and "Approximate token counter". Also follow "Document validation" and "Document normalization". Do not redesign validation order, offsets, or codes. T01–T05 decisions stay as written.

Size check: the requirement list has more than five behavior bullets (text chunks, transcript windows, headers, token counts, hashes, locators, config). The title is one capability, and the work is one package plus its config keys and the concepts page. Autonomous mode keeps it in this task and uses the slices below. Do not ask for a split. Do not start T07.

T05's pre-NFC length note binds T07, not this task. The chunker reads the normalized document. It does not measure raw JSON and it does not re-check string lengths.

Key files:

- `internal/chunk/` — new package (`count.go`, `chunk.go`, `text.go`, `transcript.go`, tests, `testdata/`)
- `internal/config/config.go`, `internal/config/config_test.go`, `tributary.example.yaml` — S2
- `.cursor/rules/tiktoken.mdc`, `.cursor/rules/general.mdc`, `README.md` — S3
- `docs/src/content/docs/concepts/chunking.md`, `docs/astro.config.mjs`, `docs/src/content/docs/reference/configuration.md` — S7
- `planning/phases/T06-chunkers.md` — every slice (the Commits row)
- `planning/phases/INDEX.md`, `.cursor/rules/decisions.mdc` — S1 only. Do not edit the decision file again

Invariants:

- Tests are table-driven. No network, no database, no paid API, no `//go:build integration`.
- `CGO_ENABLED` stays unset. The new module is pure Go. Do not add a `toolchain` line. Keep `go 1.27`.
- Only `internal/config` reads the environment. `internal/chunk` takes `Config` as an argument.
- Do not log document text. This package has no `log/slog` call.
- Do not call `contract.Normalize` or `contract.Validate` inside `Split`. Tests that start from JSON call them, then `Split`.
- Neutral fixture names only. Do not read `.private/`. Reuse the contract accept fixtures; do not copy them.
- Stage named paths. Never `git add -A`, never `--no-verify`, never a commit on `main`.
- Markdown links to this site are `/tributary/<slug>/` with a trailing slash. Sidebar slugs stay unprefixed.
- Do not rewrite `docs/src/content/docs/decisions/0007-chunking.md`.
- Do not mark INDEX `✅`.

S4 and S5 accept document text. For those slices, the reviewer reads `.cursor/rules/security.mdc` and `planning/checklists/security.md`. There is still no HTTP route. Do not pause.

Docs opened 2026-12-02, open again in the execute session before writing the spoke: https://pkg.go.dev/github.com/weaviate/tiktoken-go . Pin `github.com/weaviate/tiktoken-go` v0.0.4 (MIT, pure Go, Go 1.21). `load.go` at that tag embeds `assets/*.tiktoken.gz` and the comment says loading never touches the network. `Encode(text, nil, nil)` does not panic; `Encode` panics only when `disallowedSpecial` is non-empty and the text contains one of those markers. Use `EncodeOrdinary`. `GetEncoding` builds a new core on every call, so cache the `*tiktoken.Tiktoken`. Compressed embeds: `cl100k_base` 775396 bytes, `o200k_base` 1692528, `p50k_base` 366176, `r50k_base` 366039. Transitive `github.com/dlclark/regexp2` is already v1.11.0 in this repo (jsonschema). Do not downgrade it. Do not add `gopkg.in/yaml.v3` or `github.com/stretchr/testify` as direct requires.

### API the tests bind

Package `chunk`. Tests are `package chunk_test`.

```go
const Version = "v1"

type Config struct {
    MaxTokens int
    Window    time.Duration
}

type Chunk struct {
    Ordinal        int
    Header         string
    Text           string
    SearchText     string
    TokenCount     int
    ContentHash    string
    ChunkerVersion string
    SectionPath    []string // nil for transcripts; non-nil, possibly empty, for text
    SectionIndex   *int
    StartChar      *int
    EndChar        *int
    StartMs        *int64
    EndMs          *int64
    SegmentStart   *int // inclusive index into Document.Segments
    SegmentEnd     *int // exclusive
    Words          []contract.Word
}

func Count(text string) (int, error)
func Split(doc contract.Document, cfg Config) ([]Chunk, error)
```

`Count("")` is `0, nil`. `Count` uses `EncodeOrdinary` on the cached `cl100k_base` encoder. A load failure is returned, not a panic. `Split` wraps that as `chunk: count tokens: %w`.

`Split` errors, exact strings, and no chunks:

| Situation | Error |
| --- | --- |
| `MaxTokens` < 300 or > 500 | `chunk: invalid max tokens` |
| `Window` < 60s or > 120s | `chunk: invalid window` |
| both `Sections` and `Segments` non-nil | `chunk: document has both sections and segments` |

Both slices nil, or the chosen slice empty, returns `nil, nil`. A section or segment whose normalized text is `""` produces no chunk. `Kind` is header text only.

No `json` tags on `Chunk`. Golden files use a test-only view.

### Header, hash, search text

```go
strings.Join([]string{kind, title, authors, sourceName, date, tail}, " | ")
```

- `authors` is `strings.Join(doc.Authors, ", ")` in slice order. Nil and empty are both `""`.
- `sourceName` is `doc.Source.Name`.
- `date` is `doc.PublishedAt.UTC().Format("2006-01-02")`.
- Text `tail` is `strings.Join(section.Path, " > ")`. Nil and empty paths are `""`.
- Transcript `tail` is `format(start) + "\u2013" + format(end)` (en dash U+2013, not a hyphen).
- `format` truncates milliseconds toward zero: `sec = ms / 1000`, then hours, minutes, seconds with `%02d`. Hours may exceed 99; the width is a minimum. `0` → `00:00:00`. `2500` → `00:00:02`. `90000` → `00:01:30`.

An empty field stays in the join. The article fixture's header ends with a space:

`article | A Short Article | Ada Lovelace | Example Gazette | 2020-01-02 | `

The book fixture's first header is:

`book | A Sample Book | Ada Lovelace, Grace Hopper | Example Press | 2020-06-15 | Part I > Chapter 1`

The transcript fixture, one window, is:

`podcast_episode | A Sample Episode |  | Example Radio | 2021-03-04 | 00:00:00–00:00:02`

`SearchText` is `Header + "\n" + Text`. `ChunkerVersion` is `Version`. `TokenCount` is `Count(Text)`.

Hash input is the UTF-8 bytes of `Version + "\n" + Header + "\n" + Text`. Hex-encode the SHA-256 with `hex.EncodeToString` (lowercase, 64 characters). Do not hash the speaker, source id, source URL, path as a separate field, timestamps, or `Words`.

### Text algorithm

Walk `doc.Sections` in order. Skip a section whose `Text` is `""`. Never carry a chunk across a section.

Paragraphs are `strings.Split(text, "\n\n")`. After `Normalize`, a non-empty section is one or more non-empty paragraphs. Track each paragraph's half-open rune offset inside the section: paragraph 0 starts at 0; each later paragraph starts two code points after the previous one ends (the `\n\n`, which belongs to neither paragraph). Document offsets are `section.StartChar + local`.

Pack whole paragraphs greedily. The candidate text is the paragraphs joined by `\n\n`. Count that whole string. BPE counts are not additive: never add `Count` results. If the candidate's count is ≤ `MaxTokens`, keep it. Otherwise flush the current chunk and start the next paragraph as its own chunk. A single paragraph whose count is ≤ max is one chunk even if the previous chunk is short.

The `\n\n` between two chunks is not part of either chunk's `Text`. Offsets leave a gap of 2 there. Inside one chunk, the `\n\n` between its paragraphs is part of `Text`. Chunks of one section do not overlap. Each chunk's text equals the section substring for `[StartChar, EndChar)`.

When one paragraph's count exceeds `MaxTokens`, split that paragraph into sentences, then pack those sentences the same way. Sentence pieces are contiguous substrings of the paragraph (no gap). Their concatenation equals the paragraph.

Sentence scan, on the paragraph's runes. A terminator run is one or more of `.`, `!`, `?`, then zero or more closing quotes from `"`, `'`, U+201D, U+2019, U+00BB. A boundary sits after that run when the next rune is Unicode space and the next non-space rune exists and `unicode.IsUpper` is true. The boundary index is the first non-space rune, so the spaces stay on the earlier sentence. The earlier sentence is `[start, boundary)`.

Suppress that boundary only when every terminator in the run is `.` (no `!` or `?`) and the word immediately before the run is a suppression. The word is the maximal run of Unicode letters touching the run. Suppress when that word's rune count is 1, or when `strings.ToLower(word)` is one of: `mr`, `mrs`, `ms`, `miss`, `dr`, `prof`, `sr`, `jr`, `st`, `vs`, `etc`, `fig`, `eq`, `al`, `ie`, `eg`, `approx`. A digit before a period does not suppress by itself: `1999. Then` splits; `3.14` does not, because the next rune is not a space.

Hard-split a sentence whose `Count` still exceeds `MaxTokens`. Do not binary-search: a longer prefix can have fewer tokens than a shorter one. Scan runes from the left, keep the longest prefix whose `Count` is ≤ max, and remember the longest of those prefixes that ends on a Unicode space. Return the space-ending prefix when it is non-empty; otherwise the longest fitting prefix; otherwise the first rune, so the loop always advances. Repeat on the remainder. Concatenation equals the sentence. Every piece's `Count` is ≤ max.

Copy `SectionPath` into a new slice. A nil path becomes an empty non-nil slice. Set `SectionIndex` to a new `int`, not the loop variable's address. `StartMs`, `EndMs`, `SegmentStart`, `SegmentEnd`, and `Words` stay nil.

### Transcript algorithm

If `Segments` is non-nil, do not look at `Sections`. Consider only segments whose `Text` is not `""`, but keep their original indexes. A window is a contiguous run of those segments in slice order. Start at the first. Add the next while `next.EndMs - first.StartMs <= window.Milliseconds()`. A span equal to the window is included. Always keep at least the first segment, even when that segment alone is longer than the window. Then start the next window after the last included segment. Do not sort. Do not split a segment.

`StartMs` is the first included segment's `StartMs`. `EndMs` is the last included segment's `EndMs`. `SegmentStart` is the original index of the first included segment. `SegmentEnd` is the original index of the last included segment plus one. An empty-text segment that sits between them falls inside that index span and is not its own chunk.

`Text` joins the included segments' texts with `\n\n`. `Words` is nil when every included segment has nil `Words`. Otherwise concatenate the non-nil word slices, copying each `contract.Word`. Section fields and character offsets stay nil. The header tail uses the chunk's `StartMs` and `EndMs`.

### Steps

S1 is the plan commit. S2 through S7 are the product. Each product step that changes behavior starts from a failing test. Do not commit red. The hook runs `make verify`.

1. S1. Commit the plan files already in the worktree. Do not edit the decision entries. Append the Commits row, then stage `planning/phases/T06-chunkers.md`, `planning/phases/INDEX.md`, and `.cursor/rules/decisions.mdc`. → verify: `git log -1 --format=%s` is `F01 T06 S1 Record the chunking plan.` `git status --short` is empty.

2. S2. In `internal/config/config_test.go`, add cases before changing `Load`. A file `chunk:\n  max_tokens: 350\n  transcript_window: 75s\n` should yield `MaxTokens` 350 and `TranscriptWindow` 75s. Accept `300`, `500`, `60s`, and `120s`. `1m30s` yields 90s. `2m` yields 120s. Reject `299`, `501`, `0`, `-1`, `59s`, `121s`, `0s`, and an unparsable duration. The environment names are `TRIBUTARY_CHUNK__MAX_TOKENS` and `TRIBUTARY_CHUNK__TRANSCRIPT_WINDOW`. A bad value's error contains the key and does not contain a canary value. → verify: `go test ./internal/config/ -run TestLoad -count=1` fails because `chunk` is an unknown key.

3. S2 continued. Add `MaxTokens int` and `TranscriptWindow time.Duration` to `Config` after `MaxDocumentBytes`. Extend `allowed`, `envKeys`, and `defaults` (`400` and `90s`). Parse with `strconv.ParseInt` and `time.ParseDuration`. Add the `chunk:` block to `tributary.example.yaml` with those defaults. Update every existing `want: Config{...}` literal, including the `defaults` composite, so equality still holds. → verify: `go test ./internal/config/ ./internal/server/ -count=1` passes. `make verify` passes.

4. S3. Add `internal/chunk/count_test.go` in package `chunk_test`. `Count("hello")` is > 0. `Count("")` is 0. `Count` of the same string twice is equal. `Count("say <|endoftext|> now")` returns a count and a nil error. `Count("hello hello")` is not required to equal `2 * Count("hello")`. → verify: `go test ./internal/chunk/ -count=1` fails to compile because `chunk.Count` is missing.

5. S3 continued. `go get github.com/weaviate/tiktoken-go@v0.0.4`, then `go mod tidy`. Keep `golang.org/x/text` v0.44.0 and `github.com/dlclark/regexp2` v1.11.0. Cache the encoder behind `sync.Once`. Hold a `sync.Mutex` around `EncodeOrdinary` (concurrent use of the library was not verified). Do not call `SetBpeLoader`. Write `.cursor/rules/tiktoken.mdc` with the text in **Spoke text** below, and add the README Dependencies row directly under the jsonschema row. In `.cursor/rules/general.mdc`, replace the combined chunk/ingest row with two rows: `internal/chunk/**` → `ingest.mdc`, `tiktoken.mdc`; `internal/ingest/**`, `samples/**` → `ingest.mdc`. → verify: `CGO_ENABLED=0 go test ./internal/chunk/ -count=1` passes. `go.mod` requires `github.com/weaviate/tiktoken-go v0.0.4`. `make verify` passes.

6. S4. Add `internal/chunk/chunk_test.go`. Load each contract accept fixture with `contract.Validate(raw, 10_000_000)` then `contract.Normalize`. Use `chunk.Config{MaxTokens: 400, Window: 90 * time.Second}` unless a case says otherwise. Write the article and book assertions first. → verify: the new test fails because `Split` is missing, or, once a stub returns `nil, nil`, because the article produced no chunks.

7. S4 continued. Add the remaining text cases in the order listed under **More text cases**. For each group, run the test and see it fail for that group's reason, then extend `Split` until that group passes. Do not commit between groups. Leave a segments-only document returning `nil, nil` until S5. → verify: `go test ./internal/chunk/ -count=1` passes. `make verify` passes.

8. S5. Add the transcript cases. → verify: they fail because a segments-only document returns no chunks. Then implement the transcript algorithm. → verify: `go test ./internal/chunk/ -count=1` passes. `make verify` passes.

9. S6. Add the input fixtures and `TestGolden`. → verify: `go test ./internal/chunk/ -run TestGolden -count=1` fails because a golden file is missing. Run `go test ./internal/chunk/ -run TestGolden -update -count=1`. Read the written JSON. It must match the structural notes in **Golden files**. Then run the test again without `-update`. → verify: that second run passes. `make verify` passes.

10. S7. Add the concepts page, the sidebar slug, and the configuration section, using the page text below. → verify: `make docs` exits 0 with no `broken link` line. The link check from T04 (the Python script in `planning/phases/T04-docs-skeleton.md` under Verify commands) prints `links ok`. `docs/dist/concepts/chunking/index.html` contains `chunk.max_tokens`, `v1`, `cl100k`, and `href="/tributary/reference/configuration/"`, and does not contain `Status: planned`. `docs/dist/reference/configuration/index.html` contains `TRIBUTARY_CHUNK__MAX_TOKENS` and `href="/tributary/concepts/chunking/"`. `make verify` passes.

Article assertions (one chunk):

- `Header` is the article string above, including the final space.
- `Text` is `Hello world.\n\nSecond paragraph.`
- `SearchText` is header, newline, that text.
- `TokenCount` equals `Count(Text)` and is ≤ 400.
- `ContentHash` equals the hash of `v1\n` + header + `\n` + text, and matches `^[0-9a-f]{64}$`.
- `ChunkerVersion` is `v1`. `Ordinal` is 0.
- `SectionPath` is non-nil and empty. `SectionIndex` is 0. `StartChar` is 0. `EndChar` is 31.
- Time fields, segment indexes, and `Words` are nil.
- `Split` of the same document again returns the same hash.

Book assertions (two chunks):

- Ordinals 0 and 1. Headers are the first-header string above, and the same string with `Part I > Chapter 2`.
- Texts are `The ship left the harbor.` and `The sea was calm.`
- Chunk 0 offsets are 0 and 25. Chunk 1 offsets are 27 and 44. `SectionIndex` matches.
- Paths are `["Part I", "Chapter 1"]` and `["Part I", "Chapter 2"]`. Replacing `chunk.SectionPath[0]` does not change the document's path.

More text cases, each its own `t.Run`:

- Two short sections `Hi.` and `There.` at max 400 are two chunks. Their texts are those strings. Offsets do not include the other section or the join.
- A document with section 0 `Text: ""` and section 1 `Hi.` yields one chunk, ordinal 0, `SectionIndex` 1. `Normalize` still inserts the two-code-point join before section 1, so `StartChar` is 2 and `EndChar` is 5.
- Build two paragraphs by appending `The ship left the harbor.` one sentence at a time until `Count` is at least 200. If another sentence would pass 280, keep the previous value. `Count` of the join with `\n\n` must be greater than 300. `Split` at max 300 returns two chunks. Replacing the second paragraph changes only chunk 1's hash. Replacing the first changes only chunk 0's hash. At max 500, if the join's count is ≤ 500, they are one chunk whose text contains both.
- `Dr. Smith went home. ` plus repeats of `He left the harbor. ` until the paragraph's count exceeds 300, split at max 300. One chunk contains `Dr. Smith` and `went home`. No chunk's text is `Dr` or `Dr.`.
- `The value is 3.14 exactly. ` plus the same padding. One chunk contains `3.14`.
- `A. B. Carter wrote it. ` plus the same padding. One chunk contains `A. B. Carter`.
- One paragraph of `word ` repeated until `Count` exceeds 400, no period, split at max 400. At least two chunks, each `TokenCount` ≤ 400, concatenation equals the paragraph, and the section's chunk ranges cover it without overlap.
- The same for `strings.Repeat("a", n)` once `Count` exceeds 400.
- `Kind` `report` with the book's sections yields the same texts and offsets as the book, and the header starts with `report |`. `Kind` `podcast_episode` with sections uses the text path. `Kind` `book` with segments uses the transcript path (assert this in S5).
- Changing only `PublishedAt`'s clock time, same UTC date, does not change the header. Changing `Source.ID` does not. Changing `Source.Name` does.
- Both content slices non-nil returns the both-content error. `MaxTokens` 299 and `Window` 59s return the config errors.
- For every text chunk in these cases, `TokenCount` ≤ the max used, `TokenCount` equals `Count(Text)`, and the hash matches the formula.

Transcript cases:

- The accept fixture is one chunk. Header is the transcript string above. Text is `Hello world.\n\nA second line.` `StartMs` 0, `EndMs` 2500. `SegmentStart` 0, `SegmentEnd` 2. `Words` has `Hello` 0–400 and `world.` 400–900. Section fields are nil. `Words` is a copy: mutating the chunk's word text does not change the document.
- Segments 0–30000 `First.` and 80000–100000 `Second.` at 90s are two chunks, spans 0–30000 and 80000–100000. At 120s they are one chunk, span 0–100000, text `First.\n\nSecond.`
- One segment 0–150000 `Long.` at 90s is one chunk with `EndMs` 150000.
- A segment with nil `Words` yields nil `Words`. The fixture's second segment staying nil does not drop the first segment's words.
- Two segments that abut, 0–40000 and 40000–80000, at 90s are one chunk. 0–50000 and 50000–100000 at 90s are two chunks.
- A segment with `Text: ""` between two short segments is not its own chunk. When the neighbors fit in one window, the index span includes the empty segment's index and the text joins the two non-empty texts.
- Speaker is not in the header or the text. Two documents that differ only in speaker have the same hash.
- `Kind` `video` with the fixture's segments matches the podcast chunk except the header starts with `video |`.

### Golden files

Inputs under `internal/chunk/testdata/input/`. Start each file from `internal/contract/testdata/accept/article.json` or `transcript.json` and change only the fields the table names, so `Validate` accepts it:

| File | What it is |
| --- | --- |
| `empty-section.json` | Valid contract JSON. Section 0 text empty, section 1 text `Hi.` |
| `giant-paragraph.json` | One section, one paragraph of `The ship left the harbor. ` repeated until `Count` exceeds 400 |
| `report.json` | Kind `report`, two sections, same shape as the book fixture |
| `transcript-gap.json` | Two segments, 0–30000 and 80000–100000 |
| `transcript-long.json` | One segment, 0–150000 |
| `transcript-no-words.json` | One segment, no `words` key |

`TestGolden` also reads the three contract accept fixtures. For each input, `Validate` at 10 MB, `Normalize`, `Split` at 400 and 90s. Compare pretty JSON of a test-only view, keys in this order, no `omitempty`: `ordinal`, `header`, `text`, `search_text`, `token_count`, `content_hash`, `chunker_version`, `section_path`, `section_index`, `start_char`, `end_char`, `start_ms`, `end_ms`, `segment_start`, `segment_end`, `words` (`text`, `start_ms`, `end_ms`). Null for nil pointers. `-update` rewrites `internal/chunk/testdata/golden/<name>.json`. The default mode fails if the file is missing or differs.

After `-update`, check before committing: the article golden has one chunk and the article header; the book golden has two chunks and `Part I > Chapter 2`; the report golden's header starts with `report |`; the empty-section golden has one chunk and `section_index` 1; the giant-paragraph golden has more than one chunk and every `token_count` ≤ 400; the gap golden has two chunks; the long golden has one chunk and `end_ms` 150000; the no-words golden has `"words": null`.

### Docs page

Create `docs/src/content/docs/concepts/chunking.md` with this body. In `docs/astro.config.mjs`, insert `'concepts/chunking'` as the first slug in the Concepts `items` array.

```markdown
---
title: Chunking
description: How a document becomes citation-sized chunks.
---

A normalized document becomes an ordered list of chunks. Articles, books, and reports are split on their sections. Podcasts, videos, and any other document that has transcript segments are split on those segments. The document kind does not choose the algorithm.

The chunker does not validate and does not normalize. Callers validate, then normalize, then chunk. Stored text is the normalized text.

## Targets

Text chunks pack whole paragraphs up to `chunk.max_tokens` (default 400, allowed 300–500). Transcript chunks pack whole segments into a window of `chunk.transcript_window` (default `90s`, allowed `60s`–`120s`). The window is the time from the first segment's start to the last segment's end, so a gap counts. Chunks do not overlap. There is no overlap setting.

A text chunk never crosses a section. A short section stays one chunk even when it is far below the maximum. An empty section produces no chunk.

A paragraph that exceeds the maximum splits at sentence boundaries. A sentence that still exceeds the maximum splits further, on a space when it can, and every resulting text chunk is at most `chunk.max_tokens`. Abbreviations such as "Dr." and decimals such as "3.14" stay intact.

A transcript chunk never splits a segment. A segment longer than the window is its own chunk and keeps that segment's full time span. Each transcript chunk keeps `start_ms`, `end_ms`, and the word timings that fall in its span. Missing word timings stay missing.

## Header

Every chunk has a header used only for embedding and keyword search. Readers do not see it. The fields are kind, title, authors, source name, UTC date (`YYYY-MM-DD`), and either the section path or the time range. Fields are joined with ` | `. Authors are joined with `, `. Path items are joined with ` > `. An empty field is still present. An article with an empty section path ends with a space, because the last field is empty.

A book section:

`book | A Sample Book | Ada Lovelace, Grace Hopper | Example Press | 2020-06-15 | Part I > Chapter 1`

A transcript window uses an en dash and `hh:mm:ss` truncated toward zero:

`podcast_episode | A Sample Episode |  | Example Radio | 2021-03-04 | 00:00:00–00:00:02`

The search string is the header, a newline, and the chunk text.

## Counts, version, and hash

Token counts use a fixed cl100k-style tokenizer and are approximate. They count the chunk text, not the header. `chunker_version` is `v1`. The content hash is the SHA-256 of `v1`, a newline, the header, a newline, and the text, written as 64 lowercase hex digits. The same document chunks to the same hashes. A chunker change bumps the version.

## Locators

Ordinals start at 0 in reading order. A text chunk records the section path and half-open character offsets in Unicode code points, in the same coordinates as the normalized section offsets. A transcript chunk records `start_ms` and `end_ms` instead, and has no character offsets.

Configuration keys are on the [configuration](/tributary/reference/configuration/) page. The settled decision is [Chunking](/tributary/decisions/0007-chunking/). The input shape is the [document contract](/tributary/reference/document-contract/).
```

In `docs/src/content/docs/reference/configuration.md`, add this section after `## Ingest` and before `## Secrets`. Do not put the keys in `## Later sections`.

```markdown
## Chunking

| Key | Default | Environment override |
| --- | --- | --- |
| `chunk.max_tokens` | `400` | `TRIBUTARY_CHUNK__MAX_TOKENS` |
| `chunk.transcript_window` | `90s` | `TRIBUTARY_CHUNK__TRANSCRIPT_WINDOW` |

`chunk.max_tokens` is an integer from 300 to 500. `chunk.transcript_window` is a Go duration from `60s` to `120s`. `1m30s` is the same window as `90s`. Any other value fails startup. The error names the key and does not include the value. The [chunking](/tributary/concepts/chunking/) page describes what these control. Token counts are approximate.
```

`architecture.md` stays. It does not state a chunk size or a config key. ADR 0007 stays. The README sentence that `tributary.example.yaml` lists every key stays true because S2 adds the keys there. The only README edit is the Dependencies row.

### Spoke text

`.cursor/rules/tiktoken.mdc`:

```markdown
---
description: Approximate cl100k token counts for chunking
globs:
  - "internal/chunk/**"
alwaysApply: false
---

# tiktoken

Docs: https://pkg.go.dev/github.com/weaviate/tiktoken-go

- Module `github.com/weaviate/tiktoken-go` v0.0.4, MIT, pure Go. `CGO_ENABLED=0` stays valid.
- Call `GetEncoding("cl100k_base")` once and cache the value. `GetEncoding` builds a new core on every call. Count with `EncodeOrdinary`. Do not call `Encode` with a non-empty disallowed-special list; that panics. Do not call `SetBpeLoader`.
- Guard `EncodeOrdinary` with a mutex. Concurrent use of one encoder was not verified.
- Vocabularies are gzip embeds. `cl100k_base` is 775396 bytes; all four encodings are about 3.2 MB compressed. Loading does not use the network.
- Counts are approximate cl100k counts, not Qwen3 counts. `chunk.Count` is the only local counter.
- Keep transitive `github.com/dlclark/regexp2` at v1.11.0 or newer. Do not import `gopkg.in/yaml.v3`.

<!-- last-verified: 2026-12 -->
```

README row, under the jsonschema row:

`| github.com/weaviate/tiktoken-go | Approximate cl100k token counts for chunks | https://pkg.go.dev/github.com/weaviate/tiktoken-go | [tiktoken.mdc](.cursor/rules/tiktoken.mdc) |`

### Tests to add

- Config: defaults 400 and 90s, file override, env override, `1m30s`, boundaries 300, 500, 60s, 120s, and the rejects listed in S2. The example file still loads as the defaults.
- `Count`: empty, stable, special-marker string does not error.
- `Split`: every case in S4 and S5.
- Goldens: the eight inputs in **Golden files**, compared without `-update` in `make verify`.

### Commit subjects

1. `F01 T06 S1 Record the chunking plan.`
2. `F01 T06 S2 Add the chunking configuration keys.`
3. `F01 T06 S3 Add the approximate token counter.`
4. `F01 T06 S4 Add the section text chunker.`
5. `F01 T06 S5 Add the transcript window chunker.`
6. `F01 T06 S6 Pin chunk boundaries with golden files.`
7. `F01 T06 S7 Document the chunking rules.`

S2 stages `internal/config/config.go`, `internal/config/config_test.go`, `tributary.example.yaml`, and this task file. S3 also stages `go.mod`, `go.sum`, `internal/chunk/count.go`, `internal/chunk/count_test.go`, `.cursor/rules/tiktoken.mdc`, `.cursor/rules/general.mdc`, and `README.md`. S4 and S5 stage `internal/chunk/` and this task file. S6 stages `internal/chunk/testdata/` and the golden test. S7 stages the three docs paths and this task file. Each slice stages this task file because the Commits row lands in that commit.

### Verify commands

- `make verify`
- `CGO_ENABLED=0 go test ./internal/chunk/ ./internal/config/ -count=1`
- `make docs`, then the T04 link-check script, for S7

### Risks / pitfalls

- Token counts are not additive. Count the candidate string.
- A longer prefix can have fewer tokens than a shorter one. The hard split scans forward.
- `Encode` panics on a disallowed special marker. `EncodeOrdinary` does not. Cache the encoder.
- The article header ends with a space. Do not trim headers.
- The transcript dash is U+2013.
- Allocate new pointers for indexes and offsets. Copy path and word slices.
- `1m30s` must be accepted. It is 90s.
- Do not downgrade `regexp2` or `x/text`.
- `-update` is not part of `make verify`.
- Empty sections are legal next to non-empty ones. They produce no chunk.

### Pause points

- none

### Out of scope

- T07 schema, store, migrations, and column types
- T08 embeddings and any second header
- T09 ingest routes, `serve` calling `Split`, and hash comparison at write time
- Overlap, a second tokenizer, and rewriting ADR 0007
- Changing when `Validate` checks string lengths
- Sample corpus files and paid APIs

### Execute model recommendation

- medium/small — the config keys, tokenizer, header strings, split rules, fixtures, and page text are fixed above.


## Test Plan

- Proven without T07+: golden-file tests per content kind and per edge case; table-driven tests for header formatting, token-count bounds (every text chunk's token count is ≤ the configured max, including after a hard split), section-boundary and segment-boundary invariants, and hash stability (chunk twice → identical hashes; change one paragraph → only that chunk's hash changes).
- Commands: `make verify` (lint + tests, and build when the Makefile wires it), `go test ./internal/chunk/...`, `go test ./internal/chunk/... -update` only when a golden change is intended and reviewed
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] Golden files cover article, book/report and transcript inputs plus empty sections, giant paragraphs, transcript gaps and missing word timings
- [x] No text chunk crosses a section boundary; no transcript chunk splits a segment; transcript chunks carry `start_ms`/`end_ms` and their word timings
- [x] Headers match the D11 format exactly and are deterministic
- [x] Chunking the same document twice yields identical `content_hash` values; editing one paragraph changes only the affected chunk hashes
- [x] Docs site: Concepts → Chunking page (targets, header format, approximate token counts, `chunker_version`) is updated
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

*(Filled by `/task-2-execute`; re-confirmed by `/task-3-complete`)*

- Presence check passed before every commit (`Makefile` `verify`, `lefthook.yml`, `.golangci.yml`). `make verify` exit 0 before S2–S7 (golangci-lint 0 issues, `go test ./...` ok, `go build ./...`); the pre-commit hook re-ran it.
- S2 red: `go test ./internal/config/ -run TestLoad` failed with `config: unknown key "chunk"` and `unknown environment variable "TRIBUTARY_CHUNK__MAX_TOKENS"`. Green: `go test ./internal/config/ ./internal/server/ -count=1` ok.
- S3 red: `go test ./internal/chunk/` failed to build (no `chunk.Count`). Green: `CGO_ENABLED=0 go test ./internal/chunk/ -count=1` ok. `go.mod` requires `github.com/weaviate/tiktoken-go v0.0.4`; `golang.org/x/text` v0.44.0 and `github.com/dlclark/regexp2` v1.11.0 kept; no `toolchain` line. Docs URL opened this session.
- S4 red: article and book got 0 chunks from the stub; then the giant-paragraph and hard-split groups failed with `TokenCount > max` and one chunk. Green after the sentence scan and hard split. The boundary test for "Dr." and "A. B." fails with suppression disabled and passes with it.
- S5 red: every transcript case got 0 chunks. Green after the window algorithm.
- S6 red: `TestGolden` failed reading missing golden files. `-update` wrote nine goldens; structural checks hold (article 1 chunk; book 2 with `Part I > Chapter 2`; report header `report |`; empty-section 1 chunk, `section_index` 1; giant-paragraph 2 chunks, token counts 397 and 24; gap 2 chunks; long 1 chunk, `end_ms` 150000; no-words `"words": null`). Second run without `-update` ok.
- S7: `make docs` exit 0, no `broken link` line; T04 link check `links ok`; `docs/dist/concepts/chunking/index.html` has `chunk.max_tokens`, `v1`, `cl100k`, `href="/tributary/reference/configuration/"`, no `Status: planned`; `docs/dist/reference/configuration/index.html` has `TRIBUTARY_CHUNK__MAX_TOKENS` and `href="/tributary/concepts/chunking/"`.
- Reviewer passes on S4 and S5 (with `security.mdc` and `planning/checklists/security.md`): no bugs; test-strength and table-style findings folded in before each commit.
- Close-out (2026-12-02): presence check ok; `make verify` exit 0 (golangci-lint 0 issues, `go test ./...` ok including `internal/chunk`, web build skipped, `go build ./...`). `make docs` and the T04 link check re-run after the chunking-page edit.
- Definition of done: all items checked. Security checklist: no secrets; the chunker trusts a validated, normalized document and the caller validates at the boundary; no route, so no authn; no shell or query; tiktoken-go has `tiktoken.mdc` with its Docs URL; nothing destructive; revertible. The hard-split CPU cost on spaceless input is recorded on T09. Observability: Nothing to observe — pure library with no server, worker, or log call; `serve` does not call it.
- Docs check: `concepts/chunking.md` said a long sentence splits "on a space when it can"; it now states the v1 split (grow to the first prefix over the max, end at the last space before it, else the longest fitting prefix) and that spaceless runs are slow. `reference/configuration.md` matches the keys, defaults, and env names in `internal/config`. README Dependencies row present. `FUTURE.md` states no changed fact.

## Files Modified

*(Filled by `/task-2-execute`)*

- `internal/config/config.go`, `internal/config/config_test.go`, `tributary.example.yaml`
- `go.mod`, `go.sum`
- `internal/chunk/count.go`, `internal/chunk/count_test.go`, `internal/chunk/chunk.go`, `internal/chunk/text.go`, `internal/chunk/transcript.go`, `internal/chunk/chunk_test.go`, `internal/chunk/golden_test.go`
- `internal/chunk/testdata/input/*.json` (6), `internal/chunk/testdata/golden/*.json` (9)
- `.cursor/rules/tiktoken.mdc` (new), `.cursor/rules/general.mdc` (routing rows), `README.md` (Dependencies row)
- `docs/src/content/docs/concepts/chunking.md` (new), `docs/astro.config.mjs`, `docs/src/content/docs/reference/configuration.md`
- `planning/phases/T06-chunkers.md`, `planning/phases/INDEX.md`, `.cursor/rules/decisions.mdc` (S1 only)

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F01 T06 S1 Record the chunking plan. | 6296271 |
| S2 | F01 T06 S2 Add the chunking configuration keys. | ea5dea4 |
| S3 | F01 T06 S3 Add the approximate token counter. | 25078db |
| S4 | F01 T06 S4 Add the section text chunker. | e3110cf |
| S5 | F01 T06 S5 Add the transcript window chunker. | 306c6f3 |
| S6 | F01 T06 S6 Pin chunk boundaries with golden files. | f71dec4 |
| S7 | F01 T06 S7 Document the chunking rules. | a1d6297 |
| S8 | F01 T06 S8 Record close-out for the structure-aware chunkers. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

No server path calls the chunker yet (ingest is T09). The library is exercised from tests:

```bash
CGO_ENABLED=0 go test ./internal/chunk/ ./internal/config/ -count=1 -v -run 'TestGolden|TestSplit|TestCount|TestLoad'
```

Success: every subtest passes. Open `internal/chunk/testdata/golden/book.json`: two chunks, headers ending `Part I > Chapter 1` and `Part I > Chapter 2`, offsets 0–25 and 27–44. Open `giant-paragraph.json`: more than one chunk, each `token_count` ≤ 400. Config: `TRIBUTARY_CHUNK__MAX_TOKENS=299 go run ./cmd/tributary serve -config tributary.example.yaml` exits 1 with `tributary: config: invalid chunk.max_tokens`. Docs: `make docs`, then open `docs/dist/concepts/chunking/index.html`.

## Learnings

- Dialectic: no debugging triggers in close-out; the execute session's external-docs trigger is already encoded in `.cursor/rules/tiktoken.mdc` (Docs URL opened that session). Mode B added a map pointer to the `chunker_version` bullet in `.cursor/rules/ingest.mdc`: the goldens lock the version, so a golden diff is a chunking change.
- BPE counts are not additive and not monotonic in prefix length; the plan's rule to count the whole candidate and scan prefixes forward held, and no test needed weakening.
- The v1 hard split is quadratic in one chunk's length on spaceless input; bounding it belongs to the ingest route (T09 reality note).

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*

Recorded by `/task-1-plan` on 2026-12-02. `internal/chunk/` does not exist. `contract.Document`, `Validate`, and `Normalize` do. Section `StartChar`/`EndChar` are Unicode code points after normalization. A mix of empty and non-empty section text is valid, so an empty section is a real input and produces no chunk. Kind does not have to match the content array. T05's pre-NFC length note is on T07: this plan does not size stored strings and does not change validation order. The concepts chunking page was not in the T04 information-architecture list; the new decision names `concepts/chunking.md`. ADR 0007 already states D11 and is left as written. Tokenizer docs opened this session: `github.com/weaviate/tiktoken-go` v0.0.4, MIT, embedded vocabularies, `EncodeOrdinary` for counts.

Recorded by `/task-2-execute` on 2026-12-02. The hard split scans prefixes from the left and stops at the first prefix over the max; it keeps the longest fitting prefix seen before that point (space-ending preferred). It does not rescan the rest of the sentence, so cost stays bounded by one chunk's length. The golden files pin this as `v1`. Cost note for T09: a spaceless run is about 1.2 s per 1,000 code points (one `Count` per rune, each up to one chunk long), so a multi-megabyte spaceless sentence is slow. Bound it at the ingest route or record a decision before `v2`.
