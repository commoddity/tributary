# T05 — Document contract

**Status**: Done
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
| 2026-12-02 | planned | Pending | Planned | execution plan; validation, normalization, and byte-limit decisions | task-1-plan |
| 2026-12-02 | started | Planned | InProgress | execution began on T05-document-contract | task-2-execute |
| 2026-12-02 | completed | InProgress | Done | verify green, definition of done applied, close-out pushed | task-3-complete |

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

**Date:** 2026-12-02
**Codebase snapshot:** branch `T05-document-contract` opened from `T04-docs-skeleton` at `c762c73`. `main` and `origin/main` are `71de5eb`. `internal/contract/` and `schemas/` are absent. Config keys are `http.listen`, `http.shutdown_timeout`, and `log.level`. The document-contract docs page is the T04 stub.
**Feature:** F01
**Execute model:** medium/small
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Build the v1 document contract: Go types, `Validate`, `Normalize`, a committed JSON Schema, the config key for the size limit, and the reference page that publishes them. No HTTP route, no database, no chunker. `serve` does not call `Validate`.

The open choices in the requirements are closed. Follow the 2026-12-02 entries in `.cursor/rules/decisions.mdc` titled "Document byte limit", "Document validation", and "Document normalization". Do not redesign codes, limits, or offsets. T01–T04 decisions stay as written.

Key files:

- `internal/contract/` — new package (`document.go`, `validate.go`, `normalize.go`, tests, `testdata/`)
- `schemas/document.v1.json` — new, the only schema source
- `internal/config/config.go`, `internal/config/config_test.go`, `tributary.example.yaml`
- `docs/src/content/docs/reference/configuration.md` — S2
- `docs/src/content/docs/reference/document-contract.md` — S5, replace the stub
- `docs/public/schemas/document.v1.json` — S5, byte-for-byte copy of the schema
- `.cursor/rules/text.mdc`, `.cursor/rules/jsonschema.mdc`, `.cursor/rules/general.mdc`, `README.md` — S4
- `planning/phases/T05-document-contract.md` — every slice
- `planning/phases/INDEX.md`, `.cursor/rules/decisions.mdc` — S1 only. Do not edit the decision file again

Invariants:

- Tests are table-driven. No network, no database, no paid API, no `//go:build integration`.
- `CGO_ENABLED` stays unset. Both new modules are pure Go. Do not add a `toolchain` line. Keep `go 1.27`.
- Only `internal/config` reads the environment. `internal/contract` takes `maxBytes` as an argument.
- Do not log document text. This package has no `log/slog` call.
- Neutral fixture names only. Do not read `.private/`.
- Stage named paths. Never `git add -A`, never `--no-verify`, never a commit on `main`.
- Markdown links to this site are `/tributary/<slug>/` with a trailing slash. The schema file link is `/tributary/schemas/document.v1.json` with no trailing slash. Sidebar slugs stay unprefixed.
- The acceptance line "Concepts → Document contract" means this page. The information-architecture decision already put it at `reference/document-contract.md`. Do not add `concepts/document-contract.md`.
- Size check passed. Do not start T06. Do not mark INDEX `✅`.

S3 accepts untrusted document JSON. For that slice, the reviewer reads `.cursor/rules/security.mdc` and `planning/checklists/security.md`. There is still no authenticated route. Do not pause.

Docs opened 2026-12-02, open again in the execute session before writing either spoke: https://pkg.go.dev/golang.org/x/text/unicode/norm and https://pkg.go.dev/github.com/santhosh-tekuri/jsonschema/v6 . Pin `golang.org/x/text` v0.44.0 and `github.com/santhosh-tekuri/jsonschema/v6` v6.0.3. `go.mod` must show `golang.org/x/text v0.44.0` even though jsonschema's own module line is older. Versions before v0.39.0 loop inside `norm` on invalid UTF-8 (GO-2026-5970). Do not import `golang.org/x/text/secure/precis`.

### API the tests bind

Package `contract`. Tests are `package contract_test`.

```go
type Kind string

const (
	KindArticle         Kind = "article"
	KindPodcastEpisode  Kind = "podcast_episode"
	KindVideo           Kind = "video"
	KindBook            Kind = "book"
	KindReport          Kind = "report"
	KindDocumentary     Kind = "documentary"
	KindOther           Kind = "other"
)

type Code string

const (
	CodeTooLarge        Code = "too_large"
	CodeInvalidUTF8     Code = "invalid_utf8"
	CodeInvalidJSON     Code = "invalid_json"
	CodeUnknownField    Code = "unknown_field"
	CodeRequired        Code = "required"
	CodeInvalidType     Code = "invalid_type"
	CodeInvalidEnum     Code = "invalid_enum"
	CodeInvalidTime     Code = "invalid_time"
	CodeInvalidLanguage Code = "invalid_language"
	CodeInvalidURL      Code = "invalid_url"
	CodeEmptyContent    Code = "empty_content"
	CodeBothContent     Code = "both_content"
	CodeInvalidSegment  Code = "invalid_segment"
	CodeInvalidValue    Code = "invalid_value"
	CodeInvalidLimit    Code = "invalid_limit"
)

type Violation struct {
	Code    Code
	Path    string
	Message string
}

type Error struct {
	Violations []Violation
}

func (e *Error) Error() string

type Source struct {
	ID, Name, URL string
}

type Topic struct {
	Slug, Name, Category string
}

type Section struct {
	Path               []string
	Title, Text        string
	StartChar, EndChar int
}

type Word struct {
	Text           string
	StartMs, EndMs int64
}

type Segment struct {
	StartMs, EndMs int64
	Speaker        *string
	Text           string
	Words          []Word
}

type Document struct {
	Provider, ExternalID, Title string
	Kind                         Kind
	Authors                      []string
	Source                       Source
	PublishedAt, UpdatedAt       time.Time
	Language, CanonicalURL       *string
	MediaURL, Summary            *string
	DurationS                    *int
	Topics                       []Topic
	Sections                     []Section
	Segments                     []Segment
}

func Validate(raw []byte, maxBytes int) (Document, *Error)
func Normalize(doc Document) Document
```

`Error()` joins the violation messages with `"; "` in slice order. A nil `*Error` is success. `Validate` does not normalize. `Normalize` does not validate. On success exactly one of `Sections` and `Segments` is non-nil. JSON object keys are the snake_case names in the schema (`external_id`, `published_at`, `start_ms`, word key `w`). The exported struct has no `json` tags. `Word.Text` is the JSON string `w`.

`Config` gains `MaxDocumentBytes int` after `LogLevel`. Default `10000000`. Ceiling `50000000`.

### Validation algorithm

1. If `maxBytes < 1`, return only `invalid_limit`, path empty, message `invalid document byte limit`.
2. If `len(raw) > maxBytes`, return only `too_large`, message `document exceeds %d bytes` with `maxBytes`. Do not inspect the bytes.
3. If `!utf8.Valid(raw)`, return only `invalid_utf8`, message `document is not valid UTF-8`.
4. Decode a JSON object into `map[string]json.RawMessage`. A syntax error, a second value, or a non-object (array, string, number, `null`) is only `invalid_json`, message `document is not a JSON object`. Duplicate keys follow `encoding/json` (last wins) and have no code.
5. Unknown keys, sorted by key, are `unknown_field` at `/<key>`, message `unknown field /<key>`. Then still check the known keys.
6. Walk known fields in this order. Append every problem. Do not stop at the first.

Field order: `provider`, `external_id`, `kind`, `title`, `authors`, `source`, `published_at`, `language`, `canonical_url`, `media_url`, `duration_s`, `topics`, `summary`, `updated_at`, then content.

Messages, with the path filled in:

| Situation | Code | Message |
| --- | --- | --- |
| required key absent, or JSON `null` where a value is required | `required` | `missing <path>` |
| JSON type does not match | `invalid_type` | `invalid type at <path>` |
| `kind` not in the enum | `invalid_enum` | `invalid kind` |
| time does not parse | `invalid_time` | `invalid time at <path>` |
| language present and rejected | `invalid_language` | `invalid language` |
| URL present and rejected | `invalid_url` | `invalid url at <path>` |
| both content keys present, including when the value is `null` | `both_content` | `document has both sections and segments` |
| neither content key present | `empty_content` | `document has no content` |
| segment or word time rule fails | `invalid_segment` | `invalid segment at <path>` |
| any other value rule | `invalid_value` | `invalid value at <path>` |
| text normalizes to empty | `empty_content` | `document has no content` |

Value rules, all limits in Unicode code points:

- `provider`: `^[a-z0-9]+(?:-[a-z0-9]+)*$`, length 1–64.
- `external_id`: length 1–512, no ASCII control (`< 0x20` or `0x7F`), not only Unicode space, no leading or trailing Unicode space.
- `title`: length 1–1024, same control and space rule as `external_id`.
- `authors`: array, 0–64 items. Each item length 1–256, same control and space rule. Order kept.
- `source.id`: length 1–128, same control and space rule. `source.name`: length 1–256, same rule. `source.url`: absolute `http` or `https`, host non-empty, no userinfo, port empty or 1–65535, length 1–2048.
- `published_at`: `time.Parse` of `time.RFC3339Nano`, then `time.RFC3339`, then `2006-01-02`. A date-only value is midnight UTC. Store `t.UTC()`.
- `updated_at`: `RFC3339Nano` then `RFC3339` only. Store `t.UTC()`.
- `language`: absent or `null` is nil. Otherwise the pattern `^[A-Za-z]{2,3}(?:-[A-Za-z0-9]{2,8}){0,3}$` and `language.Parse` both succeed, and the tag is not `language.Und`. Keep the raw string on the `Validate` result. `Normalize` replaces it with `tag.String()`.
- `canonical_url`, `media_url`, `summary`: absent or `null` is nil. A present string uses the URL rule (URLs) or length 1–4000 and the control/space rule (`summary`).
- `duration_s`: absent or `null` is nil. Otherwise an integer 1–604800.
- `topics`: array, 0–32 items. `slug` uses the provider pattern, length 1–64. `name` length 1–128. `category` length 1–64. Both strings use the control/space rule. Duplicate slugs are `invalid_value` at the later `/topics/<n>/slug`.
- Content: if both keys exist, `both_content` and do not walk the arrays. If neither exists, `empty_content`. Otherwise walk the one array.
- Section `path`: array, 0–16 items, each length 1–256, control/space rule. `title` length 1–256, same rule. `text` is a string. Empty path is legal.
- Segment: `start_ms` and `end_ms` are integers `>= 0` and `start_ms < end_ms`. Each next `start_ms` is `>=` the previous `end_ms`. `speaker` absent or `null` is nil; a string uses length 1–128 and the control/space rule. `text` is a string. `words` absent is nil. An empty array is `invalid_segment` at `/segments/<n>/words`. Each word `w` maps to `Word.Text`, length 1–64, control/space rule. Word `start_ms < end_ms`, `start_ms >=` the segment start, `end_ms <=` the segment end, and each next word `start_ms` is `>=` the previous word `end_ms`.
- After the shape is clean, run the prose normalizer on every section and segment text. If every one is empty, append `empty_content`. A mix of empty and non-empty is valid.

Integers: decode with `json.Number`. `Int64()` success is the value. If that fails, `Float64()` must be finite and equal to its truncation and fit in `int64`. That accepts `1`, `1.0`, and `1e2`, and rejects `1.5`, matching jsonschema v6.0.3. A non-integer is `invalid_type`. An integer outside the field's range is `invalid_value`.

Do not parse `encoding/json` error strings. Classify from the raw value yourself.

### Normalization algorithm

`Normalize` copies the document, then:

1. `norm.NFC.String` on `Provider`, `ExternalID`, `Title`, each author, `Source.ID`, `Source.Name`, `Source.URL`, each URL and `Summary`, each topic field, each section `Path` item and `Title`, each segment `Speaker` and each `Word.Text`.
2. If `Language != nil`, replace it with `language.MustParse(*Language).String()` only when `Parse` succeeds. `en-us` becomes `en-US`.
3. Section and segment `Text` go through the prose function below. No other field collapses whitespace.
4. Assign section offsets. Segments do not get char offsets.

Prose function:

1. NFC, then `\r\n` to `\n`, then `\r` to `\n`.
2. Split on `\n`. A line whose runes are all `unicode.IsSpace` (or empty) is blank.
3. A paragraph is a maximal run of non-blank lines, separated by one or more blank lines.
4. Inside a paragraph, turn every run of `unicode.IsSpace` into one ASCII space `U+0020`, then trim Unicode space from both ends.
5. Drop a paragraph that is empty after that.
6. Join paragraphs with `\n\n`. Do not lowercase.

Offsets, in code points (`utf8.RuneCountInString`), not bytes:

- Section 0 starts at 0 and ends at its rune count.
- The `\n\n` between sections advances the cursor by 2 and belongs to neither section.
- One section `"Café"` (U+00E9) has `EndChar` 4. The byte length is 5. A test must fail if `EndChar` equals `len(text)`.
- Input NFD `"e\u0301"` in `"Caf"` + combining acute becomes `"Café"` and `EndChar` 4.

Exact prose results:

| Input | Output |
| --- | --- |
| `Hello   world` | `Hello world` |
| `Hello\nworld` | `Hello world` |
| `Hello\n\nworld` | `Hello\n\nworld` |
| `Hello\n\n\n\nworld` | `Hello\n\nworld` |
| `  Hello \r\n\r\n  World  ` | `Hello\n\nWorld` |
| `Hello\n \nWorld` | `Hello\n\nWorld` |
| `Hello WORLD` | `Hello WORLD` |
| `A\tB` | `A B` |

A title `Hello  World` stays `Hello  World`. A title NFD `Cafe` + combining acute becomes `Café`.

### Schema and fixtures

Write `schemas/document.v1.json` as the JSON below. It was checked offline against the fixtures: every `accept` file validates and every `reject` file does not. Do not add `sections` or `segments` to the root `required` array. Do not enable format assertions. Patterns are RE2 (`(?:...)` is fine; no lookahead). `$ref` targets only `#/$defs/...`.

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://commoddity.github.io/tributary/schemas/document.v1.json",
  "title": "Tributary document v1",
  "type": "object",
  "additionalProperties": false,
  "required": ["provider", "external_id", "kind", "title", "authors", "source", "published_at", "topics", "updated_at"],
  "properties": {
    "provider": {"type": "string", "minLength": 1, "maxLength": 64, "pattern": "^[a-z0-9]+(?:-[a-z0-9]+)*$"},
    "external_id": {"type": "string", "minLength": 1, "maxLength": 512},
    "kind": {"enum": ["article", "podcast_episode", "video", "book", "report", "documentary", "other"]},
    "title": {"type": "string", "minLength": 1, "maxLength": 1024},
    "authors": {"type": "array", "maxItems": 64, "items": {"type": "string", "minLength": 1, "maxLength": 256}},
    "source": {
      "type": "object",
      "additionalProperties": false,
      "required": ["id", "name", "url"],
      "properties": {
        "id": {"type": "string", "minLength": 1, "maxLength": 128},
        "name": {"type": "string", "minLength": 1, "maxLength": 256},
        "url": {"type": "string", "maxLength": 2048, "pattern": "^https?://[A-Za-z0-9.-]+(?::[0-9]{1,5})?(?:/[^\\s]*)?$"}
      }
    },
    "published_at": {"type": "string", "pattern": "^(?:[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]+)?(?:Z|[+-][0-9]{2}:[0-9]{2})|[0-9]{4}-[0-9]{2}-[0-9]{2})$"},
    "language": {"anyOf": [{"type": "null"}, {"type": "string", "pattern": "^[A-Za-z]{2,3}(?:-[A-Za-z0-9]{2,8}){0,3}$"}]},
    "canonical_url": {"anyOf": [{"type": "null"}, {"type": "string", "minLength": 1, "maxLength": 2048, "pattern": "^https?://[A-Za-z0-9.-]+(?::[0-9]{1,5})?(?:/[^\\s]*)?$"}]},
    "media_url": {"anyOf": [{"type": "null"}, {"type": "string", "minLength": 1, "maxLength": 2048, "pattern": "^https?://[A-Za-z0-9.-]+(?::[0-9]{1,5})?(?:/[^\\s]*)?$"}]},
    "duration_s": {"anyOf": [{"type": "null"}, {"type": "integer", "minimum": 1, "maximum": 604800}]},
    "topics": {
      "type": "array",
      "maxItems": 32,
      "items": {
        "type": "object",
        "additionalProperties": false,
        "required": ["slug", "name", "category"],
        "properties": {
          "slug": {"type": "string", "minLength": 1, "maxLength": 64, "pattern": "^[a-z0-9]+(?:-[a-z0-9]+)*$"},
          "name": {"type": "string", "minLength": 1, "maxLength": 128},
          "category": {"type": "string", "minLength": 1, "maxLength": 64}
        }
      }
    },
    "summary": {"anyOf": [{"type": "null"}, {"type": "string", "minLength": 1, "maxLength": 4000}]},
    "updated_at": {"type": "string", "pattern": "^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]+)?(?:Z|[+-][0-9]{2}:[0-9]{2})$"},
    "sections": {"$ref": "#/$defs/sections"},
    "segments": {"$ref": "#/$defs/segments"}
  },
  "oneOf": [
    {"required": ["sections"], "properties": {"segments": false}},
    {"required": ["segments"], "properties": {"sections": false}}
  ],
  "$defs": {
    "sections": {
      "type": "array",
      "minItems": 1,
      "items": {
        "type": "object",
        "additionalProperties": false,
        "required": ["path", "title", "text"],
        "properties": {
          "path": {"type": "array", "maxItems": 16, "items": {"type": "string", "minLength": 1, "maxLength": 256}},
          "title": {"type": "string", "minLength": 1, "maxLength": 256},
          "text": {"type": "string", "minLength": 1}
        }
      }
    },
    "segments": {
      "type": "array",
      "minItems": 1,
      "items": {
        "type": "object",
        "additionalProperties": false,
        "required": ["start_ms", "end_ms", "text"],
        "properties": {
          "start_ms": {"type": "integer", "minimum": 0},
          "end_ms": {"type": "integer", "minimum": 0},
          "speaker": {"anyOf": [{"type": "null"}, {"type": "string", "minLength": 1, "maxLength": 128}]},
          "text": {"type": "string", "minLength": 1},
          "words": {
            "type": "array",
            "minItems": 1,
            "items": {
              "type": "object",
              "additionalProperties": false,
              "required": ["w", "start_ms", "end_ms"],
              "properties": {
                "w": {"type": "string", "minLength": 1, "maxLength": 64},
                "start_ms": {"type": "integer", "minimum": 0},
                "end_ms": {"type": "integer", "minimum": 0}
              }
            }
          }
        }
      }
    }
  }
}
```

`internal/contract/testdata/accept/article.json`:

```json
{
  "provider": "example-press",
  "external_id": "article-1",
  "kind": "article",
  "title": "A Short Article",
  "authors": ["Ada Lovelace"],
  "source": {"id": "example-gazette", "name": "Example Gazette", "url": "https://example.com/gazette"},
  "published_at": "2020-01-02",
  "canonical_url": null,
  "media_url": null,
  "duration_s": null,
  "topics": [],
  "updated_at": "2020-01-02T03:04:05Z",
  "sections": [
    {"path": [], "title": "A Short Article", "text": "Hello world.\n\nSecond paragraph."}
  ]
}
```

`accept/book.json`:

```json
{
  "provider": "example-press",
  "external_id": "book-1",
  "kind": "book",
  "title": "A Sample Book",
  "authors": ["Ada Lovelace", "Grace Hopper"],
  "source": {"id": "example-press", "name": "Example Press", "url": "https://example.com/press"},
  "published_at": "2020-06-15T12:00:00Z",
  "language": "en-US",
  "canonical_url": "https://example.com/books/sample",
  "media_url": null,
  "duration_s": null,
  "topics": [{"slug": "navigation", "name": "Navigation", "category": "Science"}],
  "summary": "A short public-domain sample.",
  "updated_at": "2020-06-16T08:30:00Z",
  "sections": [
    {"path": ["Part I", "Chapter 1"], "title": "Departure", "text": "The ship left the harbor."},
    {"path": ["Part I", "Chapter 2"], "title": "Open water", "text": "The sea was calm."}
  ]
}
```

`accept/transcript.json`: two segments. First `start_ms` 0, `end_ms` 1000, speaker `Narrator`, words `Hello` 0–400 and `world.` 400–900. Second `start_ms` 1500, `end_ms` 2500, speaker `null`, no `words`, text `A second line.`. The gap is valid. Other fields: provider `example-audio`, external id `episode-1`, kind `podcast_episode`, title `A Sample Episode`, authors `[]`, source id `example-radio` / `Example Radio` / `https://example.com/radio`, `published_at` `2021-03-04T15:04:05Z`, language `en`, `canonical_url` null, `media_url` `https://example.com/audio/episode-1.mp3`, `duration_s` 5, topics `[]`, summary null, `updated_at` `2021-03-04T16:00:00.5Z`.

Reject files use the article skeleton and change one thing. Each must be rejected by both the schema and `Validate`:

| File | Change | Go code |
| --- | --- | --- |
| `missing-title.json` | delete `title` | `required` |
| `bad-kind.json` | `kind` `essay` | `invalid_enum` |
| `both-content.json` | also a one-segment array | `both_content` |
| `neither-content.json` | no content key | `empty_content` |
| `unknown-field.json` | `"extra": true` | `unknown_field` |
| `bad-time.json` | `published_at` `not-a-date` | `invalid_time` |
| `bad-url.json` | source url `javascript:alert(1)` | `invalid_url` |
| `empty-sections.json` | `"sections": []` | `empty_content` |
| `empty-text.json` | section text `""` | `empty_content` |
| `negative-duration.json` | `duration_s` `-1` | `invalid_value` |
| `bad-language.json` | `language` `not a language` | `invalid_language` |
| `bad-provider.json` | provider `Example Press` | `invalid_value` |
| `nested-unknown.json` | source `"extra": 1` | `unknown_field` |

An empty section string is a string, so it is not `invalid_type`. It normalizes to empty and the only code is `empty_content`. The schema still rejects it because `minLength` is 1. Every reject file has one violation.

Go-only cases live in the test table, not under `testdata/`. The schema would accept some of them. Do not put them in `accept/` or `reject/`.

| Case | Body change | Code |
| --- | --- | --- |
| too large | `maxBytes` 16 and a longer body | `too_large` only |
| bad utf-8 | bytes `0xff` | `invalid_utf8` only |
| broken json | `{` | `invalid_json` only |
| top-level array | `[]` | `invalid_json` only |
| limit | `maxBytes` 0 | `invalid_limit` only |
| overlap | segments 0–1000 and 500–1500 | `invalid_segment` |
| zero length | `start_ms` 5, `end_ms` 5 | `invalid_segment` |
| word outside | word `end_ms` past the segment | `invalid_segment` |
| whitespace text | text `"   "` | `empty_content` |
| duplicate slug | two topics slug `navigation` | `invalid_value` |
| month 13 | `published_at` `2020-13-40` | `invalid_time` |
| abutting | segments 0–1000 and 1000–2000 | success |
| gap | the transcript fixture | success |
| two faults | `kind` `essay` and source url `javascript:alert(1)` | `invalid_enum` then `invalid_url` |

Article success checks: `PublishedAt` is `2020-01-02 00:00:00 UTC`, `CanonicalURL` and `MediaURL` and `DurationS` are nil, `Sections` has one item, `Segments` is nil, path length 0. Book success: two sections, language `en-US`, one topic. Transcript success: two segments, first speaker `Narrator`, second speaker nil, two words, gap kept.

### Steps

1. Commit this plan as S1. This is the operating-file commit. Use the subject below, not "Record the operating files and phase stubs." Stage only `planning/phases/T05-document-contract.md`, `planning/phases/INDEX.md`, and `.cursor/rules/decisions.mdc`. Status stays `Planned`. Do not stage product code. → verify: `git log -1 --format=%s` is `F01 T05 S1 Record the document contract plan.` `git status --short` does not show those three paths. INDEX T05 is `Planned`, not `✅`.

2. Add the byte limit. Set Status and the INDEX row to `InProgress` in this same commit. In `config_test.go`, set `MaxDocumentBytes: 10000000` on the `defaults` composite and on every successful `Config{...}` literal. Add a case whose YAML is `ingest:\n  max_document_bytes: 2000000\n` and whose want is `2000000`, plus cases for the env override `TRIBUTARY_INGEST__MAX_DOCUMENT_BYTES`, for `0`, `-1`, `50000001`, and for a non-integer whose text includes `canary-bytes`. The error contains `ingest.max_document_bytes` and does not contain `canary-bytes`. Run `go test ./internal/config/ -run TestLoad -count=1` before editing `config.go`. → verify: the empty-file case fails because the value is `0`, and the `2000000` case fails with an unknown-key error that names `ingest`. Then implement. Add `ingest` / `max_document_bytes` to the allow-list, `TRIBUTARY_INGEST__MAX_DOCUMENT_BYTES` to `envKeys`, and the default `10000000`. Parse with `strconv.ParseInt` base 10. Reject `< 1` and `> 50000000`. Put the key in `tributary.example.yaml`. In `configuration.md`, add an `## Ingest` section with the key, default `10000000`, and the env name, and say the value is a positive integer of at most `50000000` (10 MB is `10000000` bytes). Say T09 adds the batch limits under this heading. Delete the "Ingest. Task T09." bullet from Later sections. Link the contract page as `/tributary/reference/document-contract/`. → verify: `go test ./internal/config/ -count=1` passes. `make verify` passes. The example file contains `max_document_bytes: 10000000`. The configuration page no longer says the Ingest heading is only a later task.

3. Add validation and normalization. Write the accept and reject fixtures and `validate_test.go` / `normalize_test.go` first. Run `go test ./internal/contract/ -count=1`. → verify: it fails to compile because `contract.Validate` is undefined, or it fails the new assertions, and the failure is not an existing package. Then add the package. `Validate` on each accept file with `maxBytes` `10000000` returns a nil error. `Normalize` of the article keeps both paragraphs and sets `StartChar` 0. `Normalize` of the book sets the second section's `StartChar` to the first section's `EndChar` plus 2. The Café case uses code points. The prose table matches exactly. `Hello WORLD` is unchanged. → verify: `go test ./internal/contract/ -count=1` passes and `make verify` passes.

4. Add the schema agreement test and the library. Write `schema_test.go` first. It compiles `../../schemas/document.v1.json` with `jsonschema.NewCompiler().Compile` on the absolute path, decodes each fixture with `jsonschema.UnmarshalJSON`, and calls `Schema.Validate`. Every accept file is valid for both. Every reject file is invalid for both. Do not call `AssertFormat`, `AssertContent`, or `UseRegexpEngine`. Do not install an HTTP loader. Run the test before the schema file exists. → verify: it fails because the schema file is missing. Then add the schema, `go get golang.org/x/text@v0.44.0` and `go get github.com/santhosh-tekuri/jsonschema/v6@v6.0.3`, and the two spokes. `go.mod` requires `golang.org/x/text v0.44.0`. Open the two Docs URLs in this session before writing the spokes. Spoke text:

`.cursor/rules/text.mdc` globs `internal/contract/**`. Docs line `https://pkg.go.dev/golang.org/x/text/unicode/norm`. State the v0.44.0 pin, BSD-3-Clause, pure Go, `norm.NFC.String`, the v0.39.0 floor because of GO-2026-5970, `language.Parse` plus `tag.String()` (`en-us` → `en-US`), and do not import `precis`.

`.cursor/rules/jsonschema.mdc` globs `internal/contract/**` and `schemas/**`. Docs line `https://pkg.go.dev/github.com/santhosh-tekuri/jsonschema/v6`. State v6.0.3, Apache-2.0, pure Go, indirect `github.com/dlclark/regexp2`, the direct `x/text` require stays v0.44.0, compile with `NewCompiler` and `Compile`, instances via `UnmarshalJSON`, do not call `AssertFormat`, and segment order stays in Go.

In `.cursor/rules/general.mdc`, replace the single ingest routing row with these three rows:

| `internal/contract/**` | `ingest.mdc`, `text.mdc`, `jsonschema.mdc` |
| `internal/chunk/**`, `internal/ingest/**`, `samples/**` | `ingest.mdc` |
| `schemas/**` | `ingest.mdc`, `jsonschema.mdc` |

Add two README Dependencies rows, directly under the `go.yaml.in/yaml/v4` row:

| golang.org/x/text | Unicode NFC and BCP 47 language tags | https://pkg.go.dev/golang.org/x/text/unicode/norm | [text.mdc](.cursor/rules/text.mdc) |
| github.com/santhosh-tekuri/jsonschema/v6 | JSON Schema draft 2020-12 agreement test | https://pkg.go.dev/github.com/santhosh-tekuri/jsonschema/v6 | [jsonschema.mdc](.cursor/rules/jsonschema.mdc) |

→ verify: `go test ./internal/contract/ -count=1` passes. `grep 'golang.org/x/text v0.44.0' go.mod` matches. `make verify` passes.

5. Publish the page. Write a test that the bytes of `schemas/document.v1.json` equal `docs/public/schemas/document.v1.json`. Run it. → verify: it fails because the public file is missing. Then copy the file and replace `docs/src/content/docs/reference/document-contract.md` with:

```md
---
title: Document contract
description: The v1 document shape pushed into Tributary.
---

A provider pushes one JSON object per document. Tributary does not fetch the original page, media, or transcript. The machine-readable schema is [document v1](/tributary/schemas/document.v1.json). The Go package `internal/contract` is what the server runs. Where they differ, the server is stricter, and this page says so.

## Fields

| Field | Required | Rule |
| --- | --- | --- |
| `provider` | yes | Slug, 1–64 characters: lowercase letters, digits, single hyphens. |
| `external_id` | yes | 1–512 characters. Stable for that provider. |
| `kind` | yes | `article`, `podcast_episode`, `video`, `book`, `report`, `documentary`, or `other`. |
| `title` | yes | 1–1024 characters. |
| `authors` | yes | Array of 0–64 names. |
| `source` | yes | `id`, `name`, and `url`. The url is absolute `http` or `https`. |
| `published_at` | yes | RFC 3339, or a calendar date `YYYY-MM-DD` (midnight UTC). |
| `language` | no | BCP 47 tag such as `en` or `en-US`. `en-us` is stored as `en-US`. |
| `canonical_url` | no | Absolute `http` or `https`, or `null`. |
| `media_url` | no | Absolute `http` or `https`, or `null`. |
| `duration_s` | no | Integer seconds from 1 to 604800, or `null`. |
| `topics` | yes | Array of 0–32 objects `{slug, name, category}`. Slugs are unique. |
| `summary` | no | 1–4000 characters, or omit, or `null`. |
| `updated_at` | yes | RFC 3339. A bare date is rejected. |

`kind` does not choose the body. Content is exactly one of `sections` or `segments`.

A section is `{path, title, text}`. `path` is an array of heading strings and may be empty. `text` is plain text. The provider converts HTML, EPUB, and PDF before the push.

A segment is `{start_ms, end_ms, speaker, text, words}`. `speaker` may be omitted or `null`. `words` is optional. A word is `{w, start_ms, end_ms}`. Times are integers in milliseconds. Each span has `start_ms < end_ms`. The next span may start at the previous end or later. An overlap is rejected.

## Validation

The raw JSON must be valid UTF-8 and at most `ingest.max_document_bytes` bytes. The default is 10000000 (10 MB). The ceiling is 50000000. The key is on the [configuration](/tributary/reference/configuration/) page.

Unknown fields are rejected. A document that fails several rules returns every failure, in field order. `too_large` and `invalid_utf8` are reported alone.

| Code | When |
| --- | --- |
| `too_large` | Larger than the configured byte limit. |
| `invalid_utf8` | Not UTF-8. |
| `invalid_json` | Not a JSON object. |
| `unknown_field` | A field the contract does not define. |
| `required` | A required field is missing or `null`. |
| `invalid_type` | A field has the wrong JSON type. |
| `invalid_enum` | `kind` is not one of the seven values. |
| `invalid_time` | `published_at` or `updated_at` does not parse. |
| `invalid_language` | `language` is not a BCP 47 tag. |
| `invalid_url` | A url is not absolute `http` or `https`. |
| `both_content` | Both `sections` and `segments` are present. |
| `empty_content` | Neither body is present, or the text is empty after normalization. |
| `invalid_segment` | A segment or word time is zero-length, overlapping, or outside its span. |
| `invalid_value` | Some other value is out of range or blank. |
| `invalid_limit` | The caller passed a byte limit below 1. |

The published schema checks types, required fields, enums, string lengths, the url and time patterns, and that exactly one content array is present. The server also rejects a calendar date the pattern allows (for example month 13), a whitespace-only required string, text that is only space, a repeated topic slug, and bad segment or word times. `1`, `1.0`, and `1e2` are integers. `1.5` is not.

## Normalization

Stored text is Unicode NFC. Inside section and segment text, a run of whitespace becomes one space, and a blank line stays a paragraph break (`\n\n`). Case is kept. Titles, names, and speaker labels are not collapsed. Each section records `start_char` and `end_char`, counted in Unicode code points, over the sections joined by a blank line. Those two characters belong to neither section. Segments keep their times, speaker, text, and words, and they have no character offsets.

The decision record is [Document contract and normalization](/tributary/decisions/0004-document-contract/).
```

→ verify: the byte test passes. `make docs` exits 0 and the log has no `broken link` line. The link check below prints `links ok`. `docs/dist/schemas/document.v1.json` exists and matches the source. `docs/dist/reference/document-contract/index.html` contains `href="/tributary/schemas/document.v1.json"`, `ingest.max_document_bytes`, and `10000000`, and does not contain `Status: planned`. `make verify` passes.

### Tests to add

- Config: default `10000000`, YAML `2000000`, env override, zero, negative, above `50000000`, non-integer canary that must not appear in the error.
- `TestValidateAccept`: the three accept files, including date-only midnight UTC, null URLs, the transcript gap, and word bounds.
- `TestValidateReject`: one code per reject file, plus the Go-only table, including the two-code order `invalid_enum` then `invalid_url`.
- `TestNormalize`: the prose table, case kept, title spaces kept, `en-us` → `en-US`, book offsets, Café code points rather than bytes.
- `TestSchemaAgrees`: schema and `Validate` give the same accept or reject for every file in `testdata/accept` and `testdata/reject`.
- `TestPublishedSchema`: `docs/public/schemas/document.v1.json` matches `schemas/document.v1.json` byte for byte. Added in S5, not before the copy exists.

### Commit subjects

1. `F01 T05 S1 Record the document contract plan.`
2. `F01 T05 S2 Add the document byte limit.`
3. `F01 T05 S3 Add document validation and normalization.`
4. `F01 T05 S4 Add the document JSON Schema.`
5. `F01 T05 S5 Publish the document contract page.`

Do not reuse an S id. Stage only the paths that sentence names, plus this task file.

### Verify commands

- `make verify`
- `go test ./internal/contract/ ./internal/config/ -count=1`
- `make docs`, then the link check:

```bash
python3 - <<'PY'
import pathlib, re, sys
root = pathlib.Path("docs/dist")
bad = []
for path in root.rglob("*.html"):
    text = path.read_text(errors="replace")
    for match in re.finditer(r'(?:href|src)="([^"]*)"', text):
        ref = match.group(1)
        if ref.startswith("#") or ref.startswith("https://") or ref.startswith("http://"):
            continue
        if ref == "/tributary" or ref.startswith("/tributary/"):
            if "/tributary/tributary" in ref:
                bad.append(f"{path}: double base {ref}")
            continue
        bad.append(f"{path}: {ref}")
if bad:
    print("\n".join(bad[:80]))
    print("link check failed", len(bad))
    sys.exit(1)
print("links ok")
PY
```

### Risks / pitfalls

- `encoding/json` rejects `1.0` and `1e2` into `int64`. The schema library accepts both. Use the `json.Number` rule above or the agreement fixtures will not be the only place the two disagree.
- JSON Schema `pattern` is unanchored unless the pattern has `^` and `$`. The patterns above include both.
- Root `required` must not list `sections` or `segments`. Exclusivity is the `oneOf` with a `false` schema. A probe of jsonschema v6.0.3 rejected a document that contains both keys.
- `2020-13-40` matches the time pattern and must still fail `time.Parse`. Keep it out of the shared fixtures.
- Whitespace-only text passes `minLength: 1` and must fail `empty_content`. Keep it out of the shared fixtures.
- Char offsets are code points. `"Café"` is 4, not 5.
- Starlight does not prefix Markdown links with `base`. The link check does. A `broken link` line does not.
- `make docs` prints empty-`i18n` and `docs → 404` warnings. Those are expected. A `broken link` line is not.
- Do not call the network from a test. The draft 2020-12 metaschema is embedded in the library. If `Compile` tries to fetch, stop. Do not add an HTTP loader.
- `norm` before v0.39.0 loops on invalid UTF-8. Check `utf8.Valid` before `norm`, and keep v0.44.0.
- Adding the config field makes existing `TestLoad` wants compare unequal until `MaxDocumentBytes` is set on them.

### Pause points

- none

### Out of scope

- Chunking, headers, and hashes (T06). T06 calls `Normalize` and does not define a second offset.
- Database columns (T07). Use the lengths in the validation decision when that task plans the schema.
- The ingest HTTP API, batch caps, and `push` (T09).
- Rewriting ADR 0004. A changed decision would be a new ADR. This task fills the reference page the ADR already points at.
- Wiring `Validate` into `serve`, and any log line. Nothing in this task observes a request.

### Execute model recommendation

- medium/small — the types, codes, schema, fixtures, and page text are fixed above.

## Test Plan

- Proven without T06+: table-driven unit tests — one valid article, book and transcript fixture; one failing case per rule (missing field, bad enum, both/neither content arrays, overlapping or non-monotonic segments, word outside segment, invalid UTF-8, empty content, over size limit) asserting the machine code; normalization cases (NFD → NFC, inner whitespace, paragraph breaks kept, case kept, offsets).
- Schema agreement: every fixture is accepted or rejected identically by the JSON Schema and the Go validator.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it), `go test ./internal/contract/...`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] A valid article, book and transcript fixture validate and normalize to the expected section tree or segment list
- [x] Each validation rule rejects its fixture with a distinct machine code and a message
- [x] Normalization yields NFC, collapsed inner whitespace, preserved paragraph breaks and original case, with correct char offsets
- [x] The committed JSON Schema and the Go validator agree on every fixture
- [x] Docs site: Concepts → Document contract page and the published schema are updated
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

2026-12-02, `/task-2-execute`:

- `make verify` green before every commit (golangci-lint 0 issues, `go test ./...`, `go build ./...`).
- `go test ./internal/contract/ ./internal/config/ -count=1` passes: `TestLoad` (default `10000000`, YAML `2000000`, env override, `0`, `-1`, `50000001`, non-integer canary not echoed), `TestValidateAccept`, `TestValidateRejectFixtures`, `TestValidateReject` (Go-only table), `TestValidateMessages`, `TestValidateDoesNotNormalize`, `TestNormalizeProse`, `TestNormalize`, `TestSchemaAgrees`, `TestPublishedSchema`.
- Red runs seen first: config wants failed on `MaxDocumentBytes` 0 and `unknown key "ingest"`; contract tests failed with no package; the 2^53 fraction row failed before the fix; `TestSchemaAgrees` failed on the missing schema; `TestPublishedSchema` failed on the missing public copy.
- `grep 'golang.org/x/text v0.44.0' go.mod` matches.
- `make docs` exits 0 with no `broken link` line; the link check prints `links ok`; `docs/dist/schemas/document.v1.json` equals the source; `docs/dist/reference/document-contract/index.html` has the schema href, `ingest.max_document_bytes`, and `10000000`, and no `Status: planned`.

2026-12-02, `/task-3-complete`:

- Tooling present: root `Makefile` `verify`, `lefthook.yml`, `.golangci.yml`.
- `make verify` green before the close-out commit: golangci-lint 0 issues, `go test ./...` ok (including `internal/contract` and `internal/config`), `go build ./...`.
- `make docs` exits 0 with no `broken link` line, and the link check prints `links ok` after the contract page gained the pre-NFC length sentence.
- Definition of done: every item checked. No debug output, no `slog` call in `internal/contract`, no secrets. Commit subjects match the machine check.
- Security checklist (untrusted document JSON): input is validated before use (byte cap, UTF-8, then JSON); no auth path exists yet, and `serve` does not call `Validate` (T09 adds the authenticated route); no shell, eval, or query takes user strings; both new dependencies have a spoke and a Docs URL (`text.mdc`, `jsonschema.mdc`); nothing destructive; everything reverts with `git revert`.
- Observability: Nothing to observe — the package is pure functions with no server, worker, or request path; T09 logs per-document outcomes.

## Files Modified

*(Filled by `/task-2-execute`)*

- `internal/config/config.go`, `internal/config/config_test.go`, `tributary.example.yaml`
- `internal/contract/document.go`, `validate.go`, `normalize.go`, `validate_test.go`, `normalize_test.go`, `schema_test.go`, `testdata/accept/*.json`, `testdata/reject/*.json`
- `schemas/document.v1.json`, `docs/public/schemas/document.v1.json`
- `docs/src/content/docs/reference/configuration.md`, `docs/src/content/docs/reference/document-contract.md`
- `go.mod`, `go.sum`
- `.cursor/rules/text.mdc`, `.cursor/rules/jsonschema.mdc`, `.cursor/rules/general.mdc`, `README.md`
- `planning/phases/T05-document-contract.md`, `planning/phases/INDEX.md`, `.cursor/rules/decisions.mdc` (S1)
- Close-out (S6): this file, `planning/phases/INDEX.md`, `planning/phases/T07-local-database.md` (Reality note), `docs/src/content/docs/reference/document-contract.md` (pre-NFC length sentence)

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F01 T05 S1 Record the document contract plan. | 8eaeed8 |
| S2 | F01 T05 S2 Add the document byte limit. | c072769 |
| S3 | F01 T05 S3 Add document validation and normalization. | 45a5120 |
| S4 | F01 T05 S4 Add the document JSON Schema. | 7c03549 |
| S5 | F01 T05 S5 Publish the document contract page. | 694b3ac |
| S6 | F01 T05 S6 Record close-out for the document contract. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

No route calls the contract yet (T09 adds it), so the manual test runs the package tests and opens the published page.

1. `go test ./internal/contract/ -v -count=1 -run 'TestValidateAccept|TestValidateReject|TestNormalize|TestSchemaAgrees'` — every subtest prints `--- PASS`. The reject cases list one machine code each (`required`, `invalid_enum`, `both_content`, …), and the normalize cases show `Café` ending at code point 4.
2. `go test ./internal/config/ -v -count=1 -run TestLoad` — passes. `TRIBUTARY_INGEST__MAX_DOCUMENT_BYTES=0 go run ./cmd/tributary serve --config tributary.example.yaml` exits 1 with `tributary: config: invalid ingest.max_document_bytes`.
3. `make docs`, then `cd docs && yarn preview` and open `http://localhost:4321/tributary/reference/document-contract/` — the page shows the field table, the code table, and the pre-normalization length note. The "document v1" link downloads the JSON Schema, and it matches `schemas/document.v1.json`.

## Learnings

- The JSON Schema and the Go validator can drift on number handling: `encoding/json` will not decode `1.0` or `1e2` into `int64`, while the schema library treats both as integers, and a float64 check rounds a large fraction such as `9007199254740993.5` to a whole number. `TestSchemaAgrees` and the Go-only table now refuse both drifts, so the lesson lives in the tests, not in a rule.
- Length limits run on raw input before NFC, and NFC can lengthen a string. Recorded as a Reality note on T07 and as a sentence on the contract page. No rule entry: it is a plan gap for a later decision, not a recurring failure.
- Dialectic: no new spoke entry; the session's classes are guarded by `make verify`.

## Reality notes

Recorded by `/task-1-plan` on 2026-12-02. Branch `T05-document-contract` was opened from `T04-docs-skeleton` at `c762c73`. `main` is still `71de5eb`. The working tree was clean. `internal/contract/` and `schemas/` do not exist. `internal/config` has `http.listen`, `http.shutdown_timeout`, and `log.level` only. `docs/src/content/docs/reference/document-contract.md` is the T04 stub (`Status: planned`). The information-architecture decision places this page under Reference, not Concepts. `docs/src/content/docs/reference/configuration.md` reserves an Ingest heading for T09 and does not yet list a document size key. ADR `0004-document-contract.md` stays as written.

Size check passed. The title is one capability. The behavior acceptance criteria are five bullets. Config, the schema, and the docs page are the publication of this contract, so they are slices, not an INDEX split. Do not start T06.

Docs opened 2026-12-02: `golang.org/x/text` v0.44.0 (`unicode/norm`, `language.Parse`; BSD-3-Clause; Go 1.26); GO-2026-5970 (`norm` before v0.39.0 loops on invalid UTF-8); GO-2026-6629 (`precis` before v0.41.0); `github.com/santhosh-tekuri/jsonschema/v6` v6.0.3 (Apache-2.0; `NewCompiler`, `Compile`, `UnmarshalJSON`, `Schema.Validate`; draft 2020-12 metaschemas are embedded; default regexp engine is Go `regexp`; `AssertFormat` defaults off). A local probe confirmed `language.Parse("en-us").String()` is `en-US`, `norm.NFC.String("e\u0301")` is `é`, `oneOf` plus a `false` property schema rejects a document that has both content keys, and the schema library treats `1.0` and `1e2` as integers while `encoding/json` will not unmarshal those tokens into `int64`. Astro `base` is the root for pages and assets; `public/` is copied into the build untouched. The T04 link check allows an href that starts with `/tributary/`.

Recorded by `/task-2-execute` on 2026-12-02 (S3). `golang.org/x/text` v0.44.0 entered `go.mod` in S3, because `Validate` and `Normalize` import `language` and `unicode/norm`. Its spoke and README row land in S4 with the schema library, as the plan orders. Go also applies the schema's url and date-time patterns, so the server is never looser than the published schema. A number that is not a plain integer literal and is at least 2^53 in magnitude is `invalid_value` (reviewer finding: a float64 rounds `9007199254740993.5` to a whole number, and jsonschema v6 rejects it). Open for `/task-3-complete` and T07: length limits are checked on raw input before NFC, and NFC can lengthen a string (a 1024 × U+0344 title normalizes to 2116 code points). T07 should not size columns as if the normalized value were bounded by the schema limits, or a later decision should recheck lengths after normalization.

Recorded by `/task-3-complete` on 2026-12-02. The pre-NFC length gap is not redesigned here; the validation order stays as built. A Reality note on T07 carries it forward, and the contract page now says that limits count the value as sent, before normalization. No other later stub assumed normalized lengths are bounded.
