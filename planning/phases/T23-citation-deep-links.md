# T23 — Citation deep links

**Status**: Done
**Feature**: F03
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T22
**Next**: T24
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: ask → cited answer. This task proves the check step: clicking a citation lands on the cited article passage (URL text fragment), seeks an embedded video player or an HTML5 `<audio>` player to the cited second, or shows a book citation. It delivers per-kind deep-link behavior in the T22 citation cards, using the `deep_link` and `locator` F02 already emits. It follows T22 because it extends its citation cards, and precedes the reader view (T24), which becomes the book target.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-02 | planned | Pending | Planned | branch `T23-citation-deep-links` from `T22-web-chat-ui`; six slices | task-1-plan |
| 2026-12-02 | execute | Planned | InProgress | task-2-execute | task-2-execute |
| 2026-12-02 | complete | InProgress | Done | task-3-complete | task-3-complete |

## Requirements

- [x] Article: open the canonical URL with the text fragment from the server's `deep_link` in a new tab (`rel="noopener noreferrer"`) (F03 D10; F02 D7)
- [x] Video: embedded player with `start=<s>` when the platform allows (allowed platforms and embed details chosen during `/task-1-plan`), else open the media URL with `#t=<s>` (F03 D10)
- [x] Podcast: HTML5 `<audio>` with `#t=<s>` and a "play from here" control that seeks to the cited second (F03 D10)
- [x] Book: link to the reader view at the section when the display policy permits, else show the citation text (title, section path); until T24 lands, citation text only (F03 D10; F02 D7)
- [x] UI never builds links from raw document URLs; it renders server-provided `deep_link` values, so the host deny-list holds (F02 D7)
- [x] Players keyboard operable and labelled; embeds load only on user action (no third-party requests on page load) (F03 Constraint, Quality bar)

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Suggested files: `web/src/components/CitationCard.*`, `web/src/components/MediaPlayer.*`, `web/src/lib/links.ts`.
- Read `.cursor/rules/astro.mdc`, `.cursor/rules/security.mdc`, `.cursor/rules/retrieval.mdc` (deep-link bullet).
- Pitfalls: text fragments are ignored by some browsers and when the target page changed — the card must still show the quote; `#t=` on `<audio>` needs a seek after `loadedmetadata` for some sources; iframe embeds need a Content-Security-Policy `frame-src` allowance chosen in planning; third-party embeds conflict with "no third-party trackers" unless click-to-load.
- Reference: `planning/intents/F03.md` D10; `planning/intents/F02.md` D7.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-02
**Codebase snapshot:** `16d0355` on `T23-citation-deep-links` (opened from `T22-web-chat-ui`; F03 not on `main` yet)
**Feature:** F03
**Execute model:** medium/small (default)
**Behavior change:** yes
**Irreversible:** no

### Size note

Six requirement bullets, one subsystem (`web/` citation UI + a small Go CSP header on embedded HTML). No task split.

### Reality notes

- Branch **must** stay based on the F03 task chain (`T22-web-chat-ui` → this branch); chat, SSE, and embedded UI are absent on `main`.
- `web/src/components/CitationPanel.ts` renders every `deep_link` as a same-tab `<a href>` with label "Open passage"; no `kind` or `locator` on `CitationPayload` yet (`web/src/lib/api.ts`).
- SSE and read API already send `kind`, `locator` (`start_ms`, `section_path`, …), and `deep_link` (`internal/chat/events.go`, `internal/api/chat.go`, `internal/api/conversations.go`). The client must **not** reconstruct fragments or `#t=` from document URLs — only consume those fields (`internal/reading/links.go` is server-only).
- Server book links are relative paths `/read/<document_id>?…` when policy allows; empty `deep_link` when denied or `quotes_only` blocks reader (`reading.Link`, `OmitReaderLink`).
- YouTube timing in server links uses query `t` / `start` or hash `#t=` (`internal/reading/links_test.go`). **Only YouTube** gets an in-card embed; Vimeo and other hosts open `deep_link` in a new tab (embed URL conversion is not duplicated for other platforms).
- `internal/webui/webui.go` serves static files with **no** `Content-Security-Policy` today; click-to-load YouTube iframes need `frame-src` on HTML responses when `http.serve_web_ui` is true.
- Vitest already wired (`web/package.json` `test`, `Makefile` `web-test`, T22 `make verify`).
- Docs page `docs/src/content/docs/concepts/citations.md` covers verification and SSE order only — extend in this task for deep-link UX.

### Binding choices (later tasks must copy these lines)

- **Allowed embed platform:** YouTube only (`youtube.com`, `www.youtube.com`, `youtu.be`, `youtube-nocookie.com`, `m.youtube.com`). Click-to-load iframe `src` is always `https://www.youtube-nocookie.com/embed/<id>?start=<seconds>` built by parsing the server `deep_link` and `locator.start_ms` (fallback: parse `t` / `start` from `deep_link` query/hash). No other host gets an iframe.
- **Video (non-YouTube):** one labelled external link using **exact** server `deep_link` (`target="_blank"`, `rel="noopener noreferrer"`). Do not alter the URL.
- **Podcast (`podcast_episode`):** if `deep_link` host is YouTube, use the same click-to-load YouTube embed as video; otherwise HTML5 `<audio controls>` with `src` = `deep_link` without the `#fragment`, plus a **Play from here** button that seeks to seconds from `locator.start_ms` (or `#t=` on the link) after `loadedmetadata`.
- **Article / `other` with http(s) `deep_link`:** labelled external **Open passage** link with exact `deep_link`, new tab + `noopener noreferrer`. Quote block remains visible when fragments fail in the browser.
- **Book / report:** if `deep_link` is non-empty and starts with `/read/`, render **Open in reader** as `<a href={deep_link}>` (same origin; T24 will implement the route — link may 404 until then). If `deep_link` is empty, show citation text only: `title` plus `locator.section_path` joined with ` > ` (no client-built reader URLs).
- **Denied / missing link:** when `deep_link` is absent, render no external anchor; never synthesize a URL from `source` or other fields.
- **Click-to-load:** no `iframe` or `audio` `src` until the user activates a button (avoids third-party requests on page load; `astro.mdc`).
- **Accessibility:** embed button `aria-label` includes citation number/title; iframe `title` describes the cited clip; audio has visible `<label>` or `aria-label`; **Play from here** is a `<button type="button">`, keyboard reachable.

### Context for executor

Extend T22 citation cards so each kind's check action matches F03 D10 and F02 D7. Add pure TypeScript helpers that **classify** how to render a citation from `kind`, `deep_link`, and `locator` — they never build article text fragments or timed URLs. Swap the generic link in `CitationPanel.ts` for kind-specific UI (external passage link, click-to-load YouTube, audio player, book reader link or section text). Add a restrictive CSP on HTML responses from `internal/webui` so YouTube embeds are allowed without permissive `default-src *`. Update the concepts page so operators know what to expect per kind.

**Key files:** `web/src/lib/api.ts`, `web/src/lib/links.ts`, `web/src/lib/links.test.ts`, `web/src/components/CitationPanel.ts`, `web/src/components/MediaPlayer.ts`, `web/src/styles/global.css`, `internal/webui/webui.go`, `internal/webui/webui_test.go`, `docs/src/content/docs/concepts/citations.md`.

**Invariants:** Yarn 4 / Vitest; vanilla TS islands; no `innerHTML` for model or citation text; no trackers; stage named paths per commit; `make verify` green.

### Steps

1. Extend `CitationPayload` in `web/src/lib/api.ts` with optional `kind?: string`, `locator?: { start_ms?: number; section_path?: string[] }`, `document_id?: number` (match SSE JSON). No UI change yet. → verify: `cd web && yarn build` exits 0.

2. **Behavior change — failing test first:** add `web/src/lib/links.test.ts` table cases: article external URL unchanged; YouTube watch URL → action `youtube-embed` with nocookie embed URL and `start`; Vimeo URL → action `external`; podcast direct audio URL → `audio`; podcast YouTube URL → `youtube-embed`; book `/read/7?…` → `reader`; book empty `deep_link` + section path → `text-only`; denied-empty → `none`. Stub `links.ts` exports that return wrong values. → verify: `cd web && yarn test` fails on at least one case.

3. Implement `web/src/lib/links.ts`: `startSecondsFromCitation(deepLink, locator)`, `youtubeVideoId(deepLink)`, `youtubeNocookieEmbed(deepLink, locator)`, `citationPresentation(kind, deepLink, locator)` returning a discriminated union (`external` | `youtube-embed` | `audio` | `reader` | `text-only` | `none`). Mirror host rules from `internal/reading/links.go` / `links_test.go` only for **classification and parsing**, not link generation from passage text. → verify: `cd web && yarn test` passes all `links.test.ts` cases.

4. Add `web/src/components/MediaPlayer.ts`: `mountYouTubeEmbed(parent, embedUrl, label)`, `mountAudioPlayer(parent, audioSrc, startSec, label)` (click-to-load button, then iframe/audio; seek on **Play from here** / `loadedmetadata`). Refactor `CitationPanel.ts` to call `citationPresentation` and render quote + meta + the right control; external links use `target="_blank"` and `rel="noopener noreferrer"` only when `deep_link` is absolute http(s). → verify: `cd web && yarn build` passes; manual smoke optional.

5. **Behavior change — failing test first:** in `internal/webui/webui_test.go`, assert `GET /` response includes `Content-Security-Policy` with `frame-src` allowing `https://www.youtube-nocookie.com` (test fails while header absent). → verify: `make web-build && go test ./internal/webui/ -run TestRegister_contentSecurityPolicy -count=1` fails.

6. In `internal/webui/webui.go` `serveFile`, when serving `text/html`, set a single conservative CSP string, e.g. `default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; media-src 'self' https:; frame-src https://www.youtube-nocookie.com`. Style `unsafe-inline` matches current static Astro output (no nonces in v1). → verify: step 5 test passes; `go test ./internal/webui/ -count=1` passes.

7. Docs: extend `docs/src/content/docs/concepts/citations.md` with a **Deep links in the web app** section (article text fragment, YouTube click-to-load, podcast audio, book reader vs section text, deny-list via empty link). → verify: `make docs` exits 0.

8. Style pass: `web/src/styles/global.css` — spacing for embed/audio controls inside `.citation-card`; focus-visible outlines on new buttons. → verify: `make verify` green.

### Tests to add

- `web/src/lib/links.test.ts`: cases listed in step 2 (no network).
- `internal/webui/webui_test.go`: `TestRegister_contentSecurityPolicy` on `GET /` after `make web-build`.

### Commit subjects

1. `F03 T23 S1 Add citation kind and locator to the client types.`
2. `F03 T23 S2 Add failing unit tests for per-kind deep links.`
3. `F03 T23 S3 Implement per-kind deep link selection logic.`
4. `F03 T23 S4 Build citation cards with players and passage links.`
5. `F03 T23 S5 Add Content-Security-Policy for YouTube embeds.`
6. `F03 T23 S6 Document per-kind citation deep link behavior.`

### Verify commands

- `cd web && yarn test`
- `make web-build`
- `go test ./internal/webui/ -count=1`
- `make verify`

### Risks / pitfalls

- Text fragments in `deep_link` may not scroll in all browsers — quote must stay primary.
- Cross-origin audio may not honor `#t=`; always seek via JS after metadata.
- Book **Open in reader** hits a missing route until T24 — acceptable; same-origin link still satisfies policy path.
- Astro dev proxy does not add CSP — test via embedded `webui` tests and manual `tributary serve`.

### Pause points

- none

### Out of scope

- T24 reader view implementation; F04 auth; building or rewriting `deep_link` in the browser; non-YouTube iframe embeds; paid API or live model tests.

### Execute model recommendation

- medium/small (default) — bounded TS helpers, one island refactor, one CSP string, table tests.

## Test Plan

- Without T24: web unit tests (via `yarn`) for link/player selection per kind (article, known-platform video, other video, podcast, book with and without reader permission). Manual browser run on the local stack with the sample corpus and a fake model scripted to cite an article passage and an audio segment: article opens at the highlighted passage; audio "play from here" starts at the cited second; book shows citation text.
- Commands: `make verify`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] An article citation opens the source at the cited passage via text fragment
- [x] An audio citation's "play from here" plays from the cited second; a video citation seeks the embedded player (or opens the media URL) at the cited second
- [x] A book citation shows its citation text; no link points at a denied host
- [x] Docs site citations concept page describes per-kind deep-link behavior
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

- `make verify`: green (2026-12-02 close-out)
- `cd web && yarn test`: 17 tests passed (`links.test.ts`, `youtube.test.ts`, `sse.test.ts`)
- `go test ./internal/webui/ -count=1`: passed including `TestRegister_contentSecurityPolicy`

## Files Modified

- `web/src/lib/api.ts`, `web/src/lib/youtube.ts`, `web/src/lib/youtube.test.ts`, `web/src/lib/links.ts`, `web/src/lib/links.test.ts`
- `web/src/components/CitationPanel.ts`, `web/src/components/MediaPlayer.ts`, `web/src/styles/global.css`
- `internal/webui/webui.go`, `internal/webui/webui_test.go`
- `docs/src/content/docs/concepts/citations.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F03 T23 S1 Add citation kind and locator to the client types. | e02cbc8 |
| S2 | F03 T23 S2 Add failing unit tests for per-kind deep links. | 3cf3544 |
| S3 | F03 T23 S3 Implement per-kind deep link selection logic. | f36740e |
| S4 | F03 T23 S4 Build citation cards with players and passage links. | 62c8476 |
| S5 | F03 T23 S5 Add Content-Security-Policy for YouTube embeds. | ae74515 |
| S6 | F03 T23 S6 Document per-kind citation deep link behavior. | 823c990 |
| S7 | F03 T23 S7 Record close-out for citation deep links. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

1. `make web-build && go build -o /tmp/tributary ./cmd/tributary` with local stack (`http.serve_web_ui: true`, fake model).
2. Open `/`, ask a question that yields citations of kinds article, YouTube video, podcast audio, and book (sample corpus).
3. **Article:** **Open passage** opens a new tab at the server `deep_link` (text fragment in URL); quote remains on the card.
4. **YouTube:** **Load video** then iframe loads `youtube-nocookie.com` with `start=`; no iframe before click.
5. **Podcast:** **Load audio** then **Play from here** seeks to cited second.
6. **Book denied:** section path text only, no external link. **Book allowed:** **Open in reader** links to `/read/…` (404 until T24 is fine).

## Learnings

Dialectic: Nothing to capture — session was routine.

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*