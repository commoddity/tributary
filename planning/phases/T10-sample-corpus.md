# T10 — Sample corpus

**Status**: Done
**Feature**: F01
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T09
**Next**: T11
**Layer**: L7
**Behavior change**: no
**Irreversible**: no

## Description

Adds a small, neutral, public-domain sample corpus in contract JSON under `samples/`: 3 books with chapter structure and 10 articles, plus `samples/PROVENANCE.md`. Original authors are from South Asia, Southeast Asia, and Latin America. It also adds a docs quick start that uses `make samples-push`. No word-timed recording met the author rule, so this task adds no `segments` file. Behavior change is `no`: `make samples-push` already exists and `tributary push` is T09. This task adds data, a validation test over that data, a localhost fake embeddings server for the push proof, and docs. The samples are pushed through the ingest API and feed the foundation proof (T11) and the public evaluation set (F08).

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-02 | planned | Pending | Planned | global-south catalog; no timed audio; fake-sample push proof | agent |
| 2026-12-02 | planned | Planned | Planned | English sample text only; multilingual ingest after F08 | agent |
| 2026-12-02 | execute | Planned | InProgress | /task-2-execute | agent |
| 2026-12-02 | close-out | InProgress | Done | S6 close-out | agent |

## Requirements

- [x] 2–3 Project Gutenberg books with chapter structure, converted to `sections` (F01 D19).
- [x] 5–10 openly licensed articles (CC BY or public domain) as `sections` (F01 D19).
- [ ] 1–2 public-domain audio recordings with timestamped transcripts as `segments` with word timings (F01 D19). Human decision 2026-12-02: no qualifying word-timed source. Do not invent timings. This item stays open. No `segments` file.
- [x] Specific sources chosen during /task-1-plan. Each must be verifiably public domain or openly licensed, neutral in topic, and contain nothing identifying (F01 D21, private-material.mdc 2–3).
- [x] `samples/PROVENANCE.md`: source URL and licence per file, plus attribution where CC BY requires it (F01 D19, ingest.mdc 11).
- [x] Every sample file validates against the contract (a unit test runs `samples/` through the T05 validator) and has a stable `provider`/`external_id`, because F08 reuses them.
- [x] `make samples-push` (= `tributary push samples/`) ingests all samples on a running local stack and reports per-document counts (F01 Success).
- [x] Docs site quick start: stack up → migrate → `make samples-push` (F01 D18, D19).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Tributary never transcribes (ingest.mdc 1). The timed transcripts with word timings must come from a public-domain source that already has them, or be produced outside Tributary with the method recorded in PROVENANCE. A paid transcription call needs an explicit human yes and a cost cap; never from tests or CI.
- Pitfall: Project Gutenberg texts carry a licence header/footer tied to its trademark. Strip it (keep the public-domain text) and record that in PROVENANCE. The stripping rule is in the execution plan.
- Size budget: tracked files under `samples/` total at most 4,000,000 bytes. Do not commit audio. The three novels are stored whole, not excerpted.
- The pre-commit private-term scan covers `samples/**`; do not draw examples from operator material or `.private/`. Do not read `.private/banned-terms.txt` into the samples.
- Spokes: `ingest.mdc`, `private-material.mdc`, `docs.mdc`.
- Reference: F01 D6, D8, D19, D21; F08 intent (public evaluation set reuses samples).
- Size check (autonomous, 2026-12-02): the title is one capability. The requirement list is longer than five bullets (books, articles, audio, provenance, validation, push, docs). Those stay in this task as slices S2–S5. Do not split the INDEX row.
- Human decision 2026-12-02: original authors are from Africa, Latin America, the Caribbean, South Asia, or Southeast Asia. The catalog and the audio gap are in `decisions.mdc`.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-02
**Codebase snapshot:** branch `T10-sample-corpus` opened from `T09-ingest-api` at `a7707f9`. `main` is `71de5eb`. Working tree had an unrelated modification of `.cursor/skills/build-entire-feature/SKILL.md`. Do not stage that file.
**Feature:** F01
**Execute model:** medium/small
**Behavior change:** no
**Irreversible:** no

### Context for executor

Add the sample JSON, `samples/PROVENANCE.md`, a validation test, a localhost fake embeddings server, and the docs quick start. Do not change `tributary push`, the Makefile `samples-push` recipe, the contract, or the chunker. `push` already walks a directory for `*.json` and ignores other files (`cmd/tributary/push.go`). `make samples-push` is `go run ./cmd/tributary push samples/`.

Binding choices are in `.cursor/rules/decisions.mdc` dated 2026-12-02 under "Sample corpus catalog", "Sample corpus has no timed audio", and "Sample push proof database". Follow those. Do not reopen them.

Catalog. Provider `sample` on every file. `authors` is the original author only. Name translators in `PROVENANCE.md`, not in `authors`. `kind` is `book` for the three novels and `article` for the rest. Every sample body is the English edition already chosen below. `language` is `en` on every document. Do not store the Bengali, Spanish, or Portuguese original, and do not add a file whose `language` is anything else. `media_url` and `duration_s` are JSON `null`. `canonical_url` equals `source.url`. One topic object. `summary` may be omitted.

| File | external_id | Author | kind | published_at | updated_at | source.name |
| --- | --- | --- | --- | --- | --- | --- |
| `samples/books/pg-7166.json` | `pg-7166` | Rabindranath Tagore | book | `1919-01-01` | `2004-12-01T00:00:00Z` | Macmillan and Co. |
| `samples/books/pg-6737.json` | `pg-6737` | José Rizal | book | `1912-01-01` | `2004-10-01T00:00:00Z` | Philippine Education Company |
| `samples/books/pg-549.json` | `pg-549` | Mariano Azuela | book | `1915-05-16` | `1996-06-01T00:00:00Z` | Public-domain English edition |
| `samples/articles/pg-6885.json` | `pg-6885` | José Rizal | article | `1890-07-15` | `2004-11-01T00:00:00Z` | Philippine Education Company |
| `samples/articles/pg-35899.json` | `pg-35899` | José Rizal | article | `1889-09-01` | `2011-04-18T00:00:00Z` | Philippine Education Company |
| `samples/articles/pg-40766.json` | `pg-40766` | Rabindranath Tagore | article | `1917-01-01` | `2012-09-15T00:00:00Z` | Macmillan and Co. |
| `samples/articles/pg-6842.json` | `pg-6842` | Rabindranath Tagore | article | `1916-01-01` | `2004-11-01T00:00:00Z` | Macmillan and Co. |
| `samples/articles/pg-21040-attendants-confession.json` | `pg-21040-attendants-confession` | Machado de Assis | article | `1921-01-01` | `2007-04-12T00:00:00Z` | The Four Seas Company |
| `samples/articles/pg-21040-fortune-teller.json` | `pg-21040-fortune-teller` | Machado de Assis | article | `1921-01-01` | `2007-04-12T00:00:00Z` | The Four Seas Company |
| `samples/articles/pg-21040-life.json` | `pg-21040-life` | Machado de Assis | article | `1921-01-01` | `2007-04-12T00:00:00Z` | The Four Seas Company |
| `samples/articles/pg-21040-vengeance-of-felix.json` | `pg-21040-vengeance-of-felix` | José Medeiros e Albuquerque | article | `1921-01-01` | `2007-04-12T00:00:00Z` | The Four Seas Company |
| `samples/articles/pg-21040-pigeons.json` | `pg-21040-pigeons` | Henrique Coelho Netto | article | `1921-01-01` | `2007-04-12T00:00:00Z` | The Four Seas Company |
| `samples/articles/pg-21040-aunt-zezes-tears.json` | `pg-21040-aunt-zezes-tears` | Carmen Dolores | article | `1921-01-01` | `2007-04-12T00:00:00Z` | The Four Seas Company |

`source.id` is the external id without a story suffix (`pg-21040` for all six stories). `source.url` and `canonical_url` are `https://www.gutenberg.org/ebooks/N` for ebook N. Topics: books and the six stories use `{"slug":"fiction","name":"Fiction","category":"Literature"}`. The four essays use `{"slug":"essay","name":"Essay","category":"Literature"}`.

Translators, in PROVENANCE only: Surendranath Tagore (`pg-7166`); Charles E. Derbyshire (`pg-6737`, `pg-6885`, `pg-35899`); E. Munguía, Jr. (`pg-549`); Isaac Goldberg (the six `pg-21040` stories). `pg-40766` and `pg-6842` have no translator. `pg-35899` also names Austin Craig as the series editor, not as author.

Download plain text from `https://gutenberg.pglaf.org/cache/epub/N/pgN.txt` (HTTP 200 on 2026-12-02). Do not commit the `.txt` downloads. Each of these files contains the sentence that the print editions are not protected by U.S. copyright. `pg-7166` and `pg-6737` are the ebooks the human named.

Strip rule. Decode UTF-8. Keep lines strictly between the line matching `^\*\*\* START OF THE PROJECT GUTENBERG EBOOK .* \*\*\*$` and the line matching `^\*\*\* END OF THE PROJECT GUTENBERG EBOOK .* \*\*\*$`. Ebook 35899's start line says `START OF THIS PROJECT GUTENBERG EBOOK`; accept `THIS` or `THE`. Delete any kept line that contains `project gutenberg` in any case. Delete lines matching `^\[Illustration.*\]$`. Unwrap paragraphs: consecutive non-blank lines become one line joined by a single space; a blank line starts a new paragraph; collapse whitespace inside a paragraph; drop empty paragraphs; join paragraphs with `\n\n`. No carriage returns. Keep `__emphasis__` marks and footnote numbers. The finished JSON must not contain `project gutenberg` in any case.

Section cuts, after that strip. A heading line is not copied into `text`. `title` is required and is the heading shown below. `path` entries are 1–256 characters.

- `pg-7166`: start at the line `Chapter One`. A section starts at a line that is exactly `Chapter One`, `Chapter Two`, `Chapter Three`, `Chapter Four`, `Chapter Five`, `Chapter Six`, `Chapter Seven`, `Chapter Eight`, `Chapter Nine`, `Chapter Ten`, `Chapter Eleven`, or `Chapter Twelve`. `path` is `["Chapter One"]` (that line). `title` is the same line. Expect 12 sections. Drop the production credits and the title page above `Chapter One`.
- `pg-6737`: a section starts at a line matching `^CHAPTER [IVXLC]+$`. `path` is `["Chapter I"]` with that roman. `title` is the next non-empty line (`A Social Gathering` for Chapter I). Expect 63 sections, `CHAPTER I` through `CHAPTER LXIII`, each once. Drop the translator's introduction above `CHAPTER I`, including the 1912 copyright notice printed there.
- `pg-549`: a line `PART ONE`, `PART TWO`, or `PART THREE` sets the part name and is not itself a section. A section starts at a following line that is exactly a roman numeral (`I` through `XXI` and the shorter sets). `path` is `["Part One", "I"]`. `title` is the roman. Lines between a `PART` line and the next roman belong to that next section (the epigraph under `PART ONE`). Expect 42 sections: 21 in Part One (`I`–`XXI`), 14 in Part Two (`I`–`XIV`), 7 in Part Three (`I`–`VII`). Drop the biographical sketch above `PART ONE`. It mentions a death in 1952 and is not the novel.
- `pg-6885`: a section starts at a line that is exactly `I`, `II`, `III`, `IV`, or `V`. `path` is `["I"]`. `title` is that numeral. Expect 5 sections. Drop the editor's explanation above the first `I`.
- `pg-35899`: one section. `path` is `[]`. `title` is `The Philippines a Century Hence`. `text` starts after the line that is exactly `THE PHILIPPINES A CENTURY HENCE` and stops before the line `NOTES`.
- `pg-40766`: a section starts at a line that is exactly `NATIONALISM IN THE WEST`, `NATIONALISM IN JAPAN`, `NATIONALISM IN INDIA`, or `THE SUNSET OF THE CENTURY`. Contents lines carry a trailing page number, so they do not match. `path` is `["Nationalism in the West"]` and the same shape for the other three. `title` is that path entry. Expect 4 sections.
- `pg-6842`: a section starts at a line that is exactly `Author's Preface`, `THE RELATION OF THE INDIVIDUAL TO THE UNIVERSE`, `SOUL CONSCIOUSNESS`, `THE PROBLEM OF EVIL`, `THE PROBLEM OF SELF`, `REALISATION IN LOVE`, `REALISATION IN ACTION`, `THE REALISATION OF BEAUTY`, or `THE REALISATION OF THE INFINITE`. Contents lines look like `I. THE RELATION...` and do not match. `path` for the preface is `["Author's Preface"]`. For a lecture, `path` is the title in title case, for example `["The Relation of the Individual to the Universe"]`. `title` equals that path entry. Expect 9 sections.
- Each `pg-21040` story is its own file and one section. `path` is `[]`. `title` is the document title: `The Attendant's Confession`, `The Fortune-Teller`, `Life`, `The Vengeance of Felix`, `The Pigeons`, `Aunt Zeze's Tears`. The body is the text from the second occurrence of the matching all-caps heading (`THE ATTENDANT'S CONFESSION`, `THE FORTUNE-TELLER`, `LIFE`, `THE VENGEANCE OF FELIX`, `THE PIGEONS`, `AUNT ZEZE'S TEARS`) until the next of those headings. The first occurrence is the contents list. Drop Isaac Goldberg's preliminary remarks.

`PROVENANCE.md` is a Markdown table with columns `File`, `Work`, `Author`, `Translator`, `Source URL`, `Licence`, `Notes`. `File` is the path relative to `samples/`. One row per JSON file. `Licence` includes this sentence, because the file names Project Gutenberg: "This eBook is for the use of anyone anywhere in the United States and most other parts of the world at no cost and with almost no restrictions whatsoever. You may copy it, give it away or re-use it under the terms of the Project Gutenberg License included with this eBook or online at www.gutenberg.org. If you are not located in the United States, you will have to check the laws of the country where you are located before using this eBook." `Notes` records that the trademark header and footer were removed, the translator, and the edition year used for `published_at`. `Translator` is `—` when there is none.

No audio file. Do not add `segments`. Do not invent word times. Do not download LibriSpeech. Do not run an aligner. Do not call a paid API.

`samples/corpus_test.go` is `package samples_test`. It walks `*.json` under the directory of the test file. For each file: `contract.Validate(raw, 10_000_000)` returns no error; `contract.Normalize` then `chunk.Split` with `MaxTokens` 400 and `Window` 90 seconds returns at least one chunk. The set of files is exactly the table above. `provider` is `sample`. `external_id` is the stem of the filename for books and essays, and the stem of the story filename for the six stories. Section counts are exactly 12, 63, 42, 5, 1, 4, and 9 for `pg-7166`, `pg-6737`, `pg-549`, `pg-6885`, `pg-35899`, `pg-40766`, and `pg-6842`. Each story has one section. No document has `segments`. After `Validate`, `Language` is non-nil and its canonical form is `en`. A missing `language` or any other tag fails the test. JSON bytes do not contain `project gutenberg` in any case. Every JSON path appears once in the PROVENANCE `File` column, and every such row exists on disk. Total bytes of files under `samples/` are at most 4,000,000. No file suffix is `.mp3`, `.flac`, `.wav`, `.ogg`, or `.mp4`.

Docs body links stay `/tributary/<slug>/` with a trailing slash. Do not change `docs/astro.config.mjs` `site` or `base`.

`scripts/fakeembed/main.go` listens on `127.0.0.1:8099` only. `POST /v1/embeddings` reads `{"model","input":[],"encoding_format"}` and returns `{"data":[{"index":0,"embedding":[...1024 floats...]}]}` with one item per input string. Every vector is finite and not all zeros (a constant `0.01` is enough). It does not log the input text. `GET /healthz` returns 200. This is not a flag on `serve`.

### Steps

1. Commit this plan as S1. Stage only `planning/phases/T10-sample-corpus.md`, `planning/phases/INDEX.md`, `.cursor/rules/decisions.mdc`, and `FUTURE.md`. Do not stage `.cursor/skills/build-entire-feature/SKILL.md`. → verify: `git log -1 --format=%s` matches the S1 subject and `git status --short` does not list those four paths.

2. **S2 failing test.** Add `samples/corpus_test.go` as specified above. Do not add JSON yet. → verify: `go test ./samples/ -count=1` fails because the sample files are absent.

3. **S3 documents.** Download the eight English ebooks, cut them with the rules above, and write the 13 JSON files plus `samples/PROVENANCE.md`. Each JSON object has `"language":"en"`. Delete the downloaded `.txt` files. Do not add a `segments` document. Do not add a non-English file. → verify: `go test ./samples/ -count=1` passes, including the check that every document `language` is `en`. `scripts/check-private-terms.sh --all` exits 0. If the scan hits a verbatim sentence inside a book, do not rewrite that sentence and do not add an exception; stop and report the file.

4. **S4 fake server.** Add `scripts/fakeembed/main.go` as specified. → verify: `go test ./scripts/fakeembed/ -count=1` compiles. `gofmt` is clean. A request with two input strings returns two vectors of length 1024.

5. **S5 docs.** In `docs/src/content/docs/getting-started.md`, replace the sentence that says the sample corpus and `make samples-push` arrive in a later task. State that `samples/` holds the public-domain corpus listed in `samples/PROVENANCE.md`, and show stack up, migrate, stop the Compose app container, run `scripts/fakeembed`, `serve` with `embed.base_url` `http://127.0.0.1:8099/v1` and model `fake-sample`, then `make samples-push`. Keep existing links on `/tributary/.../` with a trailing slash. In `README.md`, replace the paragraph that says `make samples-push` still waits on T10. Point the quick start at the same command and at `samples/PROVENANCE.md`. Do not tell the reader to call a paid embeddings host. → verify: `make docs` exits 0 and prints no `broken link` line.

6. Runtime push, after S4 and S3, not a separate commit. `make stack-up`. Stop only the Compose app: `docker compose -f deploy/compose/compose.yaml stop tributary`. Leave `db` up. On that Postgres, `CREATE DATABASE tributary_t10`. Do not drop database `tributary` and do not delete the volume. Export `TRIBUTARY_DB__URL` to `tributary_t10` and `TRIBUTARY_AUTH__DEV_TOKEN=dev-sample`. In an untracked `tributary.yaml`, set `embed.base_url`, `embed.model`, and `embed.endpoint_label` to `http://127.0.0.1:8099/v1`, `fake-sample`, and `fake-sample`. Do not commit that file. Start `go run ./scripts/fakeembed`, then `go run ./cmd/tributary migrate`, then `go run ./cmd/tributary serve`. `make samples-push`. → verify: exit 0, 13 stdout lines, every `status` is `created`, and every line has a non-zero chunk count and a non-zero embedded count. Do not point `embed.base_url` at a paid host or at a server this task did not start. Do not start Ollama. If the response is 409, the URL is the wrong database; do not activate a set on database `tributary`.

### Tests to add

- `samples/corpus_test.go` covers the file set, validation, `language` equal to `en` on every document, provenance coverage, section counts, chunk counts, the trademark phrase, the size cap, and the absence of audio bytes and of `segments`. The test fails if any sample JSON has another `language` or omits it.

### Commit subjects

1. `F01 T10 S1 Record the sample corpus plan.`
2. `F01 T10 S2 Add the sample corpus validation test.`
3. `F01 T10 S3 Add the public-domain sample documents.`
4. `F01 T10 S4 Add a local fake embeddings server.`
5. `F01 T10 S5 Document the sample corpus quick start.`

### Verify commands

- `make verify`
- `go test ./samples/ ./scripts/fakeembed/ -count=1`
- `make docs`
- `scripts/check-private-terms.sh --all`
- `make samples-push` against `tributary_t10` and `scripts/fakeembed`, as in step 6

### Risks / pitfalls

- Ebook 6737's front matter says "Copyright, 1912". That notice sits above `CHAPTER I` and is dropped. The Gutenberg footer still says the print edition is not protected by U.S. copyright. Do not paste the 1912 notice into the JSON.
- A line that is only `I` is a heading in `pg-6885` and `pg-549`. Do not treat a wrapped paragraph as a heading. In these two files the heading is the whole line.
- `pg-7166` is about 370 KB of text and `pg-6737` about 1 MB. Both are under the 10 MB document cap. Do not split a novel across files.
- `make samples-push` exits 1 when the server returns `embed_failed` or 503. The Compose app on port 8080 has no embed URL and no dev token. Stop that container and serve from source.
- Activating `fake-sample` on the operator database `tributary` collides with an existing embedding set. Use `tributary_t10`.

### Pause points

- none

### Out of scope

- A `segments` sample, invented word timings, LibriSpeech, and a paid transcription.
- A non-English sample file, a tokenizer, an analyzer, or a language switch. Those wait for the `FUTURE.md` add-on "Documents in languages other than English", which starts only after F01 through F08. The F03 "Multilingual interface" item stays as it is.
- Changing `cmd/tributary/push.go`, the `samples-push` Makefile recipe, the contract, or `chunk.Version`.
- A fake-embedder flag in `serve`.
- Search, eval questions, and T11's semantic proof.
- Dropping database `tributary` or the Compose volume.

### Execute model recommendation

- medium/small — the file list, the heading lines, and the counts are fixed.

## Test Plan

- Proven without T11: `go test ./samples/ -count=1` validates every JSON file with `contract.Validate`, checks `PROVENANCE.md` coverage, and chunks with `chunk.Split` (no database, no network).
- Runtime: `make stack-up`, create database `tributary_t10`, migrate, `scripts/fakeembed`, `serve`, `make samples-push` → 13 lines, every document `created`, non-zero chunk and embedded counts. No paid host.
- No `segments` file and no audio bytes.
- `scripts/check-private-terms.sh --all` passes.
- Commands: `make verify`, `make docs`, `make samples-push` as in the execution plan.
- Behavior changes: none in `push` or `serve`. The validation test and `scripts/fakeembed` are new.

## Acceptance Criteria

- [x] `samples/` holds 3 books (`sections`) and 10 articles (`sections`), all valid contract JSON, and no `segments` file
- [x] `samples/PROVENANCE.md` lists source URL, licence, and translator for every file, and a test enforces full coverage
- [x] `make samples-push` on the local stack reports every document `created` with per-document counts
- [x] The private-term scan passes; no sample names the operator's corpus, sources or projects
- [x] Docs site: Getting started quick start uses the sample corpus; README quick start points to it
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

- `make verify` — green (2026-12-02)
- `go test ./samples/ ./scripts/fakeembed/ -count=1` — green
- `make docs` — green, no broken links
- `scripts/check-private-terms.sh --all` — clean
- `make samples-push` against `tributary_t10`, `scripts/fakeembed`, and source `serve` — exit 0, 13 stdout lines, each `status` `created`; DB has 13 documents, 1513 chunks, 1513 embeddings

## Files Modified

- `samples/corpus_test.go`, `samples/PROVENANCE.md`, `samples/books/*.json`, `samples/articles/*.json`
- `scripts/fakeembed/main.go`, `scripts/fakeembed/embed_test.go`
- `docs/src/content/docs/getting-started.md`, `README.md`
- `planning/phases/T10-sample-corpus.md`, `planning/phases/INDEX.md`, `.cursor/rules/decisions.mdc`, `FUTURE.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F01 T10 S1 Record the sample corpus plan. | 6068bbd |
| S2 | F01 T10 S2 Add the sample corpus validation test. | d515b3f |
| S3 | F01 T10 S3 Add the public-domain sample documents. | bea6573 |
| S4 | F01 T10 S4 Add a local fake embeddings server. | 5d85eaf |
| S5 | F01 T10 S5 Document the sample corpus quick start. | e604736 |
| S6 | F01 T10 S6 Record close-out for the sample corpus. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

1. `go test ./samples/ -count=1` — all thirteen JSON files validate, chunk, and report `language` `en`.
2. Optional end-to-end push (local Postgres only, no paid API): follow [Getting started](https://github.com/commoddity/tributary/blob/main/docs/src/content/docs/getting-started.md) from `make stack-up` through `make samples-push`. Success is thirteen stdout lines, each with `status` `created` and non-zero chunk and embedded counts.

## Learnings

Nothing to capture — session was routine. Catalog and audio gap are recorded in `.cursor/rules/decisions.mdc` (2026-12-02).

## Reality notes

Recorded by `/task-1-plan` on 2026-12-02. `make samples-push` is `go run ./cmd/tributary push samples/`. `push` reads `*.json` only, so `PROVENANCE.md` and `corpus_test.go` are not uploaded. The Compose `tributary` service sets no dev token and no embed URL, so a push to that container returns 503. `serve` embeds only when `embed.base_url` and `embed.model` are both set, and the first upsert activates that set when none is active.

The human rejected a catalog of works from the United States and Western Europe. The replacement catalog is the table in the execution plan. Ebook 7166 and ebook 6737 are the two named books. Ebook 549 (*The Underdogs*, Mariano Azuela) is the third book: English, `PART` plus roman chapters, and the file says the print edition is not protected by U.S. copyright. Every stored body is that English edition, with `language` `en`. No word-timed public-domain or CC BY recording by an author from the allowed regions was found. LibriSpeech and a CC BY-NC-SA speech collection were not used. T10 therefore adds no audio file. Other-language ingest, chunk, and search is the `FUTURE.md` add-on that starts only after F01 through F08.
