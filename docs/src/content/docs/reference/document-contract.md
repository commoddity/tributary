---
title: Document contract
description: The v1 document shape pushed into Tributary.
---

A provider pushes one JSON object per document. Tributary does not fetch the original page, media, or transcript. The machine-readable schema is [document v1](/tributary/backend/schemas/document.v1.json). The Go package `backend/contract` is what the server runs. Where they differ, the server is stricter, and this page says so.

## Fields

| Field | Required | Rule |
| --- | --- | --- |
| `provider` | yes | Slug, 1–64 characters: lowercase letters, digits, single hyphens. |
| `external_id` | yes | 1–512 characters. Stable for that provider. |
| `kind` | yes | `article`, `podcast_episode`, `video`, `book`, `report`, `documentary`, or `other`. |
| `title` | yes | 1–1024 characters. |
| `authors` | yes | Array of 0–64 names. |
| `source` | yes | Who published it. `name` is required: the site or institute for an article, the press for a book, the show for a podcast episode, the channel for a video. `id` and `url` are optional with per-field defaults. The url is absolute `http` or `https`. |
| `published_at` | no | RFC 3339, a calendar date `YYYY-MM-DD` (midnight UTC), `YYYY-MM`, or `YYYY`. Omit or `null` when the source stated no date. A published date after `updated_at` is rejected. |
| `date_precision` | no | `year`, `month`, `day`, or `unknown`. Read from the stated `published_at` shape when omitted; `unknown` when no date is stated. |
| `language` | no | BCP 47 tag such as `en` or `en-US`. `en-us` is stored as `en-US`. |
| `canonical_url` | **yes, unless `kind` is `other`** | Absolute `http` or `https`. The page itself for an article, the episode for a podcast, the watch page for a video, a downloadable EPUB or PDF for a book. This is the address a citation opens; see [source links](/tributary/decisions/0029-source-links/). |
| `media_url` | no | Absolute `http` or `https`, or `null`. |
| `duration_s` | no | Integer seconds from 1 to 604800, or `null`. |
| `topics` | yes | Array of 0–32 objects `{slug, name, category}`. Slugs are unique. |
| `summary` | no | 1–4000 characters, or omit, or `null`. |
| `updated_at` | yes | RFC 3339. A bare date is rejected. |
| `translator` | no, **books only** | 1–256 characters. Rejected on any other kind. Never inferred: omit rather than guess. |
| `edition` | no, **books only** | 1–256 characters. Rejected on any other kind. Never inferred. |
| `is_journalism` | no | Boolean, or omit, or `null`. Whether the publication reports events, as the provider marks it. Omitted and `null` mean `false`. It describes the publication, not the text: it does not separate a paper from an opinion piece. |

`kind` does not choose the body. Content is exactly one of `sections` or `segments`.

A section is `{path, title, text, attribution?}`. `path` is an array of heading strings and may be empty. `text` is plain text. `attribution`, when present, is `{work, authors?}` naming the work the section reproduces and its authors. The provider converts HTML, EPUB, and PDF before the push.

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

Length limits count Unicode code points in the value as sent, before normalization. NFC can make a string longer, so a stored value may exceed the limit in the table.

## Normalization

Stored text is Unicode NFC. Inside section and segment text, a run of whitespace becomes one space, and a blank line stays a paragraph break (`\n\n`). Case is kept. Titles, names, and speaker labels are not collapsed. Each section records `start_char` and `end_char`, counted in Unicode code points, over the sections joined by a blank line. Those two characters belong to neither section. Segments keep their times, speaker, text, and words, and they have no character offsets.

The decision record is [Document contract and normalization](/tributary/decisions/0004-document-contract/).
