# T14 — Display policy

**Status**: Done
**Feature**: F02
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T13
**Next**: T15
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

Delivers `internal/policy`: the one shared helper that decides how much verbatim text leaves the server under `display.full_text` (`quotes_only` default, `no_external_original`, `all`). It follows T13 because it trims the reading units and passages built there, and must exist before any outbound surface (HTTP T16, MCP T17, reader view T24) so none of them builds text output on its own.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-02 | planned | Pending | Planned | execution plan for the display policy helper and its config keys | — |
| 2026-12-02 | started | Planned | InProgress | execution of the display policy helper | task-2-execute |
| 2026-12-02 | completed | InProgress | Done | close-out; push skipped by human override | task-3-complete |

## Requirements

- [x] Config `display.full_text` ∈ {`quotes_only` (default), `no_external_original`, `all`}; unknown value fails startup (F02 D8; F01 D3)
- [x] `quotes_only`: verbatim output limited to a quote of at most 60 words per passage (configurable, e.g. `display.quote_words`) plus the deep link (F02 D8)
- [x] `no_external_original`: full text only for documents without `canonical_url`, else quote + link (F02 D8)
- [x] `all`: full text everywhere (F02 D8)
- [x] The helper is the only code that trims text; outbound types can only be built through it (F02 D8)
- [x] Internal harness reads (`Retriever` used in-process) are never trimmed (F02 D8)
- [x] Quote selection rule (which 60 words: hit span vs passage start) chosen during `/task-1-plan`

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Suggested files: `internal/policy/{policy.go,policy_test.go}`. Pure function over (policy, document metadata, text, hit span) → outbound text + `truncated` flag.
- Consider an unexported-field output type (e.g. `policy.Text`) so endpoints cannot construct trimmed output without the helper.
- Read `.cursor/rules/retrieval.mdc` (display-policy bullet), `.cursor/rules/go.mdc`.
- Pitfalls: word counting on Unicode text (use `unicode` classes, not byte splits); ellipsis markers must not create quotes that fail F03 citation substring checks.
- Reference: `planning/intents/F02.md` D8; `planning/intents/F03.md` D11 (reader view uses the same helper).

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-02
**Codebase snapshot:** `27582080e310adaa7b1ce89ca6c5889662a0fd3a` on `T14-display-policy` (opened from `T13-reading-units`)
**Feature:** F02
**Execute model:** medium/small
**Behavior change:** yes
**Irreversible:** no

### Size check

The title is one capability. Config keys, the helper, and the docs page are that capability split into slices. No second task.

### Binding choices

Quote window (fills the open requirement "which 60 words"):

- A word is a maximal run that `unicode.IsSpace` does not split. Scan with `utf8.DecodeRuneInString`. Do not split on bytes or on punctuation. `don't` is one word. `São` is one word. An uninterrupted run with no Unicode space, including a space-free script, is one word.
- `display.quote_words` is an integer from 1 through 200. The default is 60. `policy.MinQuoteWords`, `policy.MaxQuoteWords`, and `policy.DefaultQuoteWords` are those three numbers. Config uses the constants.
- When the passage has at most `QuoteWords` words, the body is the original string, including leading and trailing space. `Truncated` is false.
- When it has more, the body is exactly `QuoteWords` words and `Truncated` is true. The body is `text[startByte:endByte]` of the first and last kept word, so internal space is preserved and the body is a substring. Do not append `...` or `…`.
- With no hit span, the window starts at the first word.
- With a hit span, the window starts at the first word whose bytes overlap the span. If fewer than `QuoteWords` words remain, move the start earlier until the window holds `QuoteWords` words. If no word overlaps, start at the first word.
- `HitStart` and `HitEnd` are a half-open Unicode code-point range into `Passage.Text`, not byte offsets and not document offsets. Set both or neither. `start < 0`, `end <= start`, `end` past the rune count, or only one pointer set returns `policy: invalid hit span`. Validate the span for every mode, including `all`.
- `quotes_only` always quotes. `no_external_original` quotes only when `strings.TrimSpace(CanonicalURL)` is not empty. `media_url` is not an input. `all` returns the original text. A quote result requires `strings.TrimSpace(DeepLink)` to be non-empty; store the original deep-link string, not the trimmed one. Full-text results copy an empty deep link through.
- `policy.Text` fields stay unexported. `Present` is the only constructor. Callers use `Body`, `DeepLink`, and `Truncated`. Do not add `MarshalJSON`. `json.Marshal` of a `Text` must not contain the passage.

Binding for later tasks (copy these lines; do not implement them here):

- T16, T17, and T24 copy outbound verbatim fields only from `policy.Text` methods. They do not slice passage text themselves.
- `Retriever.Search` and `Retriever.Expand` stay untrimmed and do not import `internal/policy`.
- `Passage.HitStart` and `Passage.HitEnd` are code points into the string passed as `Passage.Text`. A book window's locator offsets are absolute in the section, so the caller subtracts the unit's start from the chunk start before calling `Present`.

### Context for executor

Goal: add the pure helper `internal/policy` and the `display.full_text` / `display.quote_words` settings. Outbound text will later be built only through `Present`. This task does not call `Present` from search, HTTP, or MCP. Harness reads stay on `Retriever`, which still returns the full parent from `reading.Select`.

Key files:

- Create `internal/policy/policy.go` and `internal/policy/policy_test.go` (`package policy_test`).
- Create `internal/search/untrimmed_test.go` (`package search_test`).
- Edit the doc comment on `Expand` in `internal/search/search.go` (line 184).
- Edit `internal/config/config.go`, `internal/config/config_test.go`, and `tributary.example.yaml`.
- Edit `docs/src/content/docs/concepts/display-policy.md`, `docs/src/content/docs/reference/configuration.md`, and the "what exists today" sentence in `docs/src/content/docs/architecture.md`.

Invariants:

- `internal/config` is the only package that reads the environment. `policy` must not import `config`, `reading`, or `search`. `config` may import `policy`, the same way it imports `embed` for `ParseBaseURL`.
- Errors are `fmt.Errorf("policy: …")` or `fmt.Errorf("config: invalid %s", key)` with no wrapped value and no passage text. Follow `config: invalid log.level`.
- Tests are table-driven. No database, network, or paid API. No `//go:build integration`.
- Docs body links use the `/tributary/` prefix. The sidebar already lists `concepts/display-policy`. Do not edit `docs/astro.config.mjs`.
- Neutral examples only. Use `example.com` and `/read/7`. Do not name a real corpus.

Reality: there is no `internal/policy`, no `display` section, and no HTTP or MCP text endpoint. `search.Hit` has no passage text. `reading.Unit.Text` is the full parent. `canonical_url` is on the contract and on `reading.LinkInput`, not on `Hit` or `Unit`. Config values are scalars in a flat `map[string]string` (`allowed`, `envKeys`, `defaults`, then `loadReading` / `loadLinks`). `links.deny_hosts` is the pattern for a scalar, not a YAML list. The concept page is a two-line stub. ADR `docs/src/content/docs/decisions/0014-reading-and-display.md` already states the three modes and the 60-word default; do not edit it. `retrieval.mdc` asks for a table per endpoint once endpoints exist; this task tests the helper. Do not edit the spoke.

### API to implement

```go
type Mode string

const (
    QuotesOnly         Mode = "quotes_only"
    NoExternalOriginal Mode = "no_external_original"
    All                Mode = "all"
    MinQuoteWords      = 1
    MaxQuoteWords      = 200
    DefaultQuoteWords  = 60
)

type Settings struct {
    FullText   Mode
    QuoteWords int
}

type Passage struct {
    Text, CanonicalURL, DeepLink string
    HitStart, HitEnd             *int
}

type Text struct { /* unexported: body, deepLink string; truncated bool */ }

func (t Text) Body() string
func (t Text) DeepLink() string
func (t Text) Truncated() bool
func ParseMode(s string) (Mode, error) // unknown → policy: invalid full_text
func CountWords(s string) int
func Present(s Settings, p Passage) (Text, error)
```

`Present` order: reject a bad mode or a `QuoteWords` outside 1–200 (`policy: invalid quote_words`); reject a bad span; if the mode quotes (`quotes_only`, or `no_external_original` with a non-blank canonical URL), reject a blank deep link with `policy: missing deep link`; then build the body. `ParseMode` accepts only the three constants, case-sensitive.

Config fields, after `LinksDenyHosts`:

```go
DisplayFullText   policy.Mode
DisplayQuoteWords int
```

Whitelist `display` → `full_text`, `quote_words`. Env `TRIBUTARY_DISPLAY__FULL_TEXT`, `TRIBUTARY_DISPLAY__QUOTE_WORDS`. Defaults map `"quotes_only"` and `"60"`. `loadDisplay` runs after `loadLinks` inside `load`. It uses `policy.ParseMode` and `strconv.ParseInt` with `policy.MinQuoteWords` and `policy.MaxQuoteWords`. On failure return `config: invalid display.full_text` or `config: invalid display.quote_words`, not the policy error text and not the value.

`tributary.example.yaml`, after the `links` block:

```yaml
display:
  full_text: quotes_only
  quote_words: 60
```

### Steps

1. **S1 — plan only.** Stage `planning/phases/T14-display-policy.md` and `planning/phases/INDEX.md`. Commit subject S1. → verify: `git log -1 --format=%s` equals `F02 T14 S1 Record the display policy plan.` and `make verify` is green.

2. **S2 — helper, failing test first.** Add `policy.go` with the exported names above and bodies that return `errors.New("policy: not implemented")` for `ParseMode` and `Present`, and `0` for `CountWords`. Add `policy_test.go` and `untrimmed_test.go` as specified below. Change the `Expand` comment to: "Expand returns the parent reading unit for one stored chunk. The unit text is the full parent. Display policy does not apply here." → verify: `go test ./internal/policy/ -count=1` fails because `Present` and `CountWords` return the stub (`policy: not implemented`, word count 0). Then implement the scan, window, and errors. → verify: `go test ./internal/policy/ ./internal/search/ -count=1` passes. `go test ./internal/search/ -count=1 -run TestSearchDoesNotImportPolicy` passes. Commit S2. Do not stage unrelated files.

3. **S3 — config, failing test first.** Add the struct fields, `allowed`, `envKeys`, and `defaults` entries. Extend the `defaults` composite in `TestLoad` with `DisplayFullText: policy.QuotesOnly` and `DisplayQuoteWords: policy.DefaultQuoteWords`. Add the config cases below. Add the example YAML block. Do not write `loadDisplay` yet. → verify: `go test ./internal/config/ -count=1 -run 'TestLoad$'` fails on `empty file` because `DisplayQuoteWords` is 0, and the `bad display mode` case fails because `err` is nil. Then add `loadDisplay` and call it from `load`. → verify: `go test ./internal/config/ ./internal/policy/ -count=1` passes. Commit S3.

4. **S4 — docs.** Replace the stub in `concepts/display-policy.md` with the three modes, the default 60, the range 1–200, the whitespace word rule, the hit-span window and end-of-passage shift, the exact-substring rule with no ellipsis inside the quote, `canonical_url` as the only external-original signal, and the statement that in-process `Search` and `Expand` return full parent text. Link to `/tributary/reference/configuration/`. In `configuration.md`, add `## Display` after `## Links` using the Reading table shape: keys `display.full_text` and `display.quote_words`, defaults `quotes_only` and `60`, env names above, the closed set, the 1–200 range, and `config: invalid <key>` without the value. Point at `/tributary/concepts/display-policy/`. Delete the `- Display. Task T14.` bullet and leave the other Later sections bullets. In `architecture.md`, extend the "What exists today" sentence with a display-policy helper that caps outbound quotes, and say in-process search and expand still return the full parent. Do not say an HTTP route applies the policy. → verify: `make docs` exits 0 with no `broken link` line, and `rg -n "quote_words|quotes_only" docs/src/content/docs/concepts/display-policy.md docs/src/content/docs/reference/configuration.md` matches. Commit S4.

### Tests to add

`internal/policy/policy_test.go`, table `tests := []struct{ name string; settings policy.Settings; passage policy.Passage; wantBody string; wantTrunc bool; wantLink string; errHas string; errNot string }`. Build passages with `strings.Join` of `w0`…`wN` on a single ASCII space. Find a hit by scanning words, not `strings.Index` (`w1` is a prefix of `w10`).

| Case | Expect |
| --- | --- |
| `quotes_only`, cap 60, text `  alpha beta`, link `https://example.com/a#:~:text=alpha,beta`, either canonical | body equals the original, including the leading spaces; truncated false; link unchanged |
| `quotes_only`, cap 60, `numbered(80)`, no span, canonical empty and canonical `https://example.com/a` | body is `w0` through `w59`; truncated true; `strings.Contains(passage, body)`; body does not contain token `w60`; `CountWords(body)==60` |
| `quotes_only`, cap 60, `numbered(80)`, span covers only `w10` | body is `w10` through `w69` |
| `quotes_only`, cap 60, `numbered(80)`, span covers only `w70` | body is `w20` through `w79` |
| `quotes_only`, cap 60, `numbered(80)`, span is the single space between `w0` and `w1` | same body as no span (`w0` through `w59`) |
| `quotes_only`, cap 2, text `alpha  beta  gamma` | body `alpha  beta` (two spaces preserved); truncated true |
| `quotes_only`, cap 2, text `São Paulo café` | `CountWords` is 3; no span → body `São Paulo`; truncated true |
| `quotes_only`, cap 1, text `São Paulo`, hit code points `[4,9)` (`Paulo`; `São` is 3 runes and 4 bytes) | body `Paulo`, truncated true. A byte-offset implementation returns `São` and fails this row |
| `quotes_only`, cap 2, text `São Paulo` | body equals the original; truncated false |
| `quotes_only`, cap 60, `numbered(80)`, deep link `   ` or `""` | error `policy: missing deep link`; `errNot` is the passage |
| `no_external_original`, blank or `  ` canonical, `numbered(80)`, empty link | original body, truncated false |
| `no_external_original`, canonical set, `numbered(80)`, link set, no span | same quote as `quotes_only` |
| `all`, `numbered(80)`, empty link, nil span, with or without canonical | original body, truncated false |
| `all`, one of `HitStart` / `HitEnd` set | `policy: invalid hit span` |
| `QuoteWords` 0 and 201, mode `ALL` | `policy: invalid quote_words` or `policy: invalid full_text`; `errNot` is `ALL` |
| span `start==end`, negative start, end past rune count | `policy: invalid hit span`; `errNot` is the number |
| deep link ` https://example.com/a ` on a short `quotes_only` passage | stored link equals that string, spaces included |
| any successful quote | `json.Marshal` of the `Text` does not contain the body; the body contains neither `...` nor `…`; the input passage variable is unchanged |

Also assert `policy.DefaultQuoteWords == 60`.

`internal/search/untrimmed_test.go`: parse every non-test `*.go` in the package directory with `go/parser` `ImportsOnly` and fail if an import path is `github.com/commoddity/tributary/internal/policy`. `go test` runs with the package directory as the working directory, so `filepath.Glob("*.go")` is the right glob.

`TestLoad` cases in `internal/config/config_test.go`:

- `display mode from file`: `full_text: all` → `DisplayFullText == policy.All`
- `display mode from env`: `TRIBUTARY_DISPLAY__FULL_TEXT=no_external_original`
- `quote words from file`: `quote_words: 40`
- `quote words from env`: `TRIBUTARY_DISPLAY__QUOTE_WORDS=40`
- `bad display mode`: `full_text: everything`, `errHas` `display.full_text`, `errNot` `everything`
- `quote words zero`, `201`, and env `sixty` (`errNot` `sixty`)
- `unknown display key`: `display:\n  other: 1\n`, `errHas` `display.other`
- `quote words sequence`: a YAML list, `errHas` `display.quote_words`
- `empty file` and `example file` keep matching the updated `defaults` composite

### Commit subjects

1. `F02 T14 S1 Record the display policy plan.`
2. `F02 T14 S2 Add the display policy helper.`
3. `F02 T14 S3 Add the display configuration keys.`
4. `F02 T14 S4 Document the display policy.`

Stage named paths only. Do not use `git add -A`. Do not reuse an `S` id. The next subject is `S5`.

### Verify commands

- `go test ./internal/policy/ ./internal/search/ ./internal/config/ -count=1`
- `make docs`
- `make verify`

No integration tag and no `make test-integration` for this task. `TestExpandMatchesSelect` already checks that expand text matches `reading.Select`; leave that test unchanged and green.

### Risks / pitfalls

- Code-point spans versus bytes: the `São Paulo` / `Paulo` row is the guard. `len("São")` is 4 and `utf8.RuneCountInString("São")` is 3.
- Rebuilding the quote with `strings.Join` drops doubled spaces and fails the substring check F03 will apply after normalizing case, whitespace, and quotes. Slice the original.
- An ellipsis inside `Body` is not in the source passage, so a later citation check drops it. `Truncated` is the only cut signal.
- A space-free script stays one word, so the cap does not split it. Say that on the concept page. Do not add a segmentation library.
- `Present` on a denied-host article whose `reading.Link` returned an empty string fails with `policy: missing deep link`. Do not invent a replacement URL.
- Config errors must not echo the rejected value. The `errNot` rows lock that.
- Exporting `Text` fields, or marshaling them, lets an endpoint build trimmed text without `Present`.

### Pause points

- none

### Out of scope

- Calling `Present` from `Search`, `Expand`, HTTP, MCP, or the reader (T16, T17, T24).
- A `snippet` field on `search.Hit`.
- Reranking, OpenAPI, and new dependencies.
- Editing ADR 0014, `retrieval.md`, `README.md`, `FUTURE.md`, or `.cursor/rules/`.

### Execute model recommendation

- medium/small — the helper, the config keys, the table rows, and the docs sentences are fixed above.

## Test Plan

- Without T15: table tests per policy value × (document with / without `canonical_url`) × (short passage / passage over the word cap); config test that an unknown value fails; a test that the internal `Retriever` path returns untrimmed text under `quotes_only`.
- Commands: `make verify`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] Each policy value yields the output in the retrieval.mdc reference table for both document shapes
- [x] Quotes never exceed the configured word cap and always carry the deep link
- [x] Internal reads stay untrimmed under every policy value
- [x] Docs site display-policy concept page and configuration reference describe `display.full_text` and the quote cap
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

- `go test ./internal/policy/ ./internal/search/ ./internal/config/ -count=1` passed
- `make docs` exited 0 with no `broken link` line
- `make verify` green (lint, test, build) before each commit

### Close-out (2026-12-02)

- Toolchain present: Makefile `verify`, `lefthook.yml` invokes `make verify`, `.golangci.yml`.
- `make verify` green before close-out: golangci-lint 0 issues, `go test ./...` passed, `go build ./...` passed. Working tree was clean, so no product-fix commit.
- Definition of done: acceptance criteria checked; `TestPresent` and the config cases cover the modes, the word cap, and the hit window, and `TestSearchDoesNotImportPolicy` keeps search off the helper; the diff stays inside this task; no secrets or debug output; subjects match the machine check; `display.full_text` and `display.quote_words` load through `loadDisplay`.
- Security: reviewed. Passage text and the deep link are untrusted. `Present` rejects a bad mode, a quote length outside 1–200, a bad hit span, and a blank deep link on a quote, and errors name the class without the value or the passage. Config rejects a bad `display.full_text` or `display.quote_words` the same way. No shell, query, auth change, new dependency, or migration. `git revert` undoes the branch.
- Observability: Nothing to observe — `Present` is a pure function. It does not start a server, daemon, or worker, and it does not log.
- Dialectic: nothing to capture — session was routine. The code graph is current (newer than `internal/policy` and `internal/config`). `Present()` calls `ParseMode()`, `validateSpan()`, `quoting()`, and `quote()` (EXTRACTED). No new rule.
- Downstream: later stubs are not stale. README and `FUTURE.md` do not state a display-policy fact. The display-policy, configuration, and architecture pages match the helper and the two keys. Feature sweep: not last task.
- Manual test: `go test ./internal/policy/ ./internal/config/ ./internal/search/ -count=1 -run 'TestPresent|TestLoad$|TestSearchDoesNotImportPolicy'` passed.
- Push skipped by human override. The branch stays local.

## Files Modified

- `internal/policy/policy.go`
- `internal/policy/policy_test.go`
- `internal/search/untrimmed_test.go`
- `internal/search/search.go`
- `internal/config/config.go`
- `internal/config/config_test.go`
- `tributary.example.yaml`
- `docs/src/content/docs/concepts/display-policy.md`
- `docs/src/content/docs/reference/configuration.md`
- `docs/src/content/docs/architecture.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F02 T14 S1 Record the display policy plan. | 0ae8cae |
| S2 | F02 T14 S2 Add the display policy helper. | 64322f2 |
| S3 | F02 T14 S3 Add the display configuration keys. | f8b6722 |
| S4 | F02 T14 S4 Document the display policy. | 8f31d4c |
| S5 | F02 T14 S5 Record close-out for the display policy. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

There is no HTTP route that applies the policy yet. The helper and the config keys run as unit tests:

```bash
go test ./internal/policy/ ./internal/config/ ./internal/search/ -count=1 -run 'TestPresent|TestLoad$|TestSearchDoesNotImportPolicy'
```

Success: all three packages pass. `TestPresent` checks `quotes_only`, `no_external_original`, and `all`, a 60-word window that shifts near the end of the passage, the `São` / `Paulo` code-point span, a missing deep link, and that `json.Marshal` of the result does not contain the quote. `TestLoad` checks `display.full_text` and `display.quote_words` from the file and the environment, and that a bad value fails as `config: invalid <key>` without echoing the value. `TestSearchDoesNotImportPolicy` checks that `internal/search` does not import the helper.

The example file sets the defaults:

```yaml
display:
  full_text: quotes_only
  quote_words: 60
```

## Learnings

- Dialectic: nothing to capture — session was routine. The code graph is current. `Present()` calls `ParseMode()`, `validateSpan()`, `quoting()`, and `quote()` (EXTRACTED). No new rule. `retrieval.mdc` already says the helper is the only trim and names the three modes. The concept page states the word rule, the code-point window, and that a quote is a substring with no ellipsis.

## Reality notes

Recorded by `/task-1-plan` on 2026-12-02. T13 shipped `reading.Select`, `reading.Link`, and `Retriever.Expand` / `Search`. `Expand` returns full `reading.Unit.Text`. `Hit` has a locator, a deep link, and a citation, and no passage text. `canonical_url` is on the document and on `LinkInput`, not on `Unit` or `Hit`. `OmitReaderLink` stays false. Config is scalar-only; there is no `display` section yet. `internal/policy`, `internal/api`, and `openapi/` do not exist. The display concept page is a stub and the sidebar already links it. ADR 0014 already records the three modes. No migration in this task.
