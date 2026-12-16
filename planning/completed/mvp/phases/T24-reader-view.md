# T24 — Reader view

**Status**: Done
**Feature**: F03
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T23
**Next**: T25
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: ask → cited answer. This task proves the read step: from a citation a user opens Tributary's own reader view showing the document's metadata and the parent unit around the cited passage with the passage highlighted, as far as `display.full_text` allows. It delivers the reader route in `web/` over F02's expand/content endpoints, with all trimming done server-side by the T14 policy helper, and makes it the book-citation target from T23. It is the last UI step before the F03 holistic proof (T25).

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-02 | planned | Pending | Planned | reader shell + expand path | task-1-plan |
| 2026-12-02 | executing | Planned | InProgress | /task-2-execute | task-2-execute |
| 2026-12-02 | completed | InProgress | Done | /task-3-complete | task-3-complete |

## Requirements

- [x] Reader route (path and parameters chosen during `/task-1-plan`) showing document metadata and the parent unit around the cited passage with the passage highlighted (F03 D11)
- [x] `all` → full text; `no_external_original` → full text only when the document has no `canonical_url`, else quote + links; `quotes_only` → quote + links (F03 D11; F02 D8)
- [x] Text arrives already trimmed from `/v1/expand` and `/v1/documents/{id}/content` (T14 helper); the UI never trims or un-trims (F02 D8)
- [x] Highlight positioned from locator char offsets returned by the server (F02 D6)
- [x] Book citations (T23) and the F02 book reader-view deep link resolve to this route when policy permits (F03 D10; F02 D7)
- [x] Keyboard operable; visible empty/loading/error states (including unknown document id) (F03 Quality bar)

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-02
**Codebase snapshot:** `6ada850` on `T24-reader-view`
**Feature:** F03
**Execute model:** medium/small
**Behavior change:** yes
**Irreversible:** no

### Binding choices

- Route: static `web/src/pages/read/index.astro` parses `/read/{document_id}` from `window.location.pathname`; Go `webui` serves `read/index.html` for `/read/*` when no per-id file exists.
- Primary data path: `chunk_id` query → `POST /v1/expand`; else `GET /v1/documents/{id}/content` with repeated `section` query params.
- `quotes_only`: highlight entire visible quote; full text uses `char_start`/`char_end`.

## Test Plan

- `cd web && yarn test` — highlight and reader-url helpers
- `go test ./internal/api/ -run TestContent`
- `go test ./internal/reading/ -run TestLink`
- `go test ./internal/webui/ -count=1` after `make web-build`
- `make verify`

## Acceptance Criteria

- [x] The reader view shows metadata and the parent unit with the cited passage highlighted
- [x] Each `display.full_text` value produces the documented text in the reader for both document shapes
- [x] Book citations open the reader at their section when policy permits; reloading a reader URL works
- [x] Docs site display-policy concept page describes the reader view per policy value
- [x] Tests added or updated for new behavior
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `Fnn Tnn Sn One sentence.`

## Verification

- `make verify`: green (2026-12-02 close-out)
- `cd web && yarn test`: 22 tests passed
- `go test ./internal/webui/ -count=1`: passed including `TestRegister_readerSpaFallback`

## Files Modified

- `internal/reading/links.go`, `internal/search/assemble.go`, `internal/search/search.go`
- `internal/api/documents.go`, `internal/api/register.go`, `internal/webui/webui.go`
- `web/src/lib/api.ts`, `web/src/lib/highlight.ts`, `web/src/lib/reader-url.ts`, `web/src/components/ReaderApp.ts`, `web/src/pages/read/index.astro`, `web/src/styles/global.css`, `web/src/components/CitationPanel.ts`
- `internal/webui/dist/` (embedded build)
- `docs/src/content/docs/concepts/display-policy.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F03 T24 S1 Sharpen README and document its maintenance conventions. | c5e45fa |
| S2 | F03 T24 S2 Rename the default DeepSeek model id to deepseek-flash. | 6ada850 |
| S3 | F03 T24 S3 Add unit tests for reader highlight and URL parsing. | 7fe3c3a |
| S4 | F03 T24 S4 Add chunk_id to reader links and multi-section content queries. | 49bc2c5 |
| S5 | F03 T24 S5 Add the policy-aware reader view in the web app. | 75d7814 |
| S6 | F03 T24 S6 Document reader view behavior per display policy. | cbdbfe6 |
| S7 | F03 T24 S7 Record close-out for the reader view. | — |

## Manual test (for humans)

Prereqs: `make stack-up`, `make samples-push`, `TRIBUTARY_AUTH__DEV_TOKEN=dev`, `http.serve_web_ui: true`, chat model chain with fakes or real providers.

1. Ask a question that cites a book; click **Open in reader**. Success: reader shows title metadata and highlighted passage; URL reload keeps the view.
2. Set `display.full_text: quotes_only` and repeat. Success: shortened quote, fully highlighted.
3. Open `/read/{id}?chunk_id={n}` from a citation deep link directly. Success: expand path loads parent text.

## Learnings

- Dialectic: routine session; `astro.mdc` SPA fallback pattern extended for `read/*` in `webui.go`.