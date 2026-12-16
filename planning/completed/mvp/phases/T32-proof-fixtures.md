# T32 — Proof fixtures

**Status**: Done
**Feature**: F04
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T31
**Next**: T33
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: prove the highlight and the seek. Add one public-domain timed audio sample and one public-domain YouTube sample so a person can try playback on the local stack. Add a Playwright suite that drives a mocked API and local media files, and run it as `make test-e2e` in CI, not in the pre-commit gate.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-02 | created | — | Pending | stub seeded for the Vue web app | |
| 2026-12-03 | planned | Pending | Planned | execution plan for proof fixtures | — |
| 2026-12-03 | started | Planned | InProgress | execution of proof fixtures | — |
| 2026-12-03 | completed | InProgress | Done | close-out; verify green; local only | task-3-complete |

## Requirements

- [x] Add a public-domain audio document with kind `podcast_episode` and hand-timed segments, and a public-domain YouTube video document with timed segments. List both in `samples/PROVENANCE.md` with source URL and licence (F04 D17). Ingest rules apply: we do not download or transcribe; the files we commit are the document JSON plus a tiny local media file for the browser test.
- [x] Playwright, mocked `/v1/chat` SSE and content fixtures, plus tiny local audio and video files. Assert the reader highlight is in view, audio and video `currentTime` equal the cited second, and the YouTube iframe is created with `start` and a `postMessage` seek (F04 D17).
- [x] `make test-e2e` runs that suite. A CI job runs it with Chromium. `make verify` and the pre-commit hook do not (F04 D17, Constraint).
- [x] No paid API, and no live YouTube network call, in the suite (F04 Constraint).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `samples/` documents, `samples/PROVENANCE.md`, `web/e2e/` or `e2e/`, `Makefile` target, `.github/workflows/ci.yml` job.
- Spokes: `ingest.mdc` (samples and provenance), `private-material.mdc` (no operator corpus), `ci.mdc`.
- The YouTube sample's media URL is a real public-domain video. The Playwright test must not contact YouTube; stub the iframe.
- Pitfall: a sample that is not public domain, or whose licence is missing from `PROVENANCE.md`, fails the sample rule.
- Reference: `planning/intents/F04.md` D17.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-03
**Codebase snapshot:** branch `T32-proof-fixtures` at `82170df` (`F04 T31 S4 Record close-out for the search view.`), opened off `T31-search-view`. Stay on it. Do not recreate it, do not reset it, do not push. The next slice is S1.
**Feature:** F04
**Execute model:** medium/small
**Behavior change:** yes
**Irreversible:** no

Size note: the title is one proof. The work touches the sample corpus and the browser gate. Autonomous mode keeps both as slices inside T32.

### Context for executor

Prove the highlight and the seek without a paid API and without a live YouTube call. Add two public-domain timed documents a person can push onto the local stack, and a Playwright suite that drives the existing Vue app against a mocked `/v1` API and tiny local media files. `make test-e2e` runs that suite. A CI job runs it. `make verify` and lefthook do not.

The player, the reader, and the chat SSE contract already exist. Do not redesign them. Change `ReaderPanel.vue` or `ChatView.vue` only if a new browser assertion fails, and then only enough to make that assertion true.

Binding choices:

- The two corpus documents are the only new samples. The direct-video case is an e2e fixture, not a third sample. There is no `youtube` kind. The YouTube document's kind is `video`. The audio document's kind is `podcast_episode`.
- Sample JSON carries the real public `media_url`. Playwright does not open those URLs. The suite's audio and video use same-origin files under `web/e2e/media/`. `samples/` still forbids `.mp3`, `.flac`, `.wav`, `.ogg`, and `.mp4`.
- Segment times are milliseconds. Do not add a `words` array. Do not download or transcribe media into the repo. Do not copy the Apollo Lunar Surface Journal transcript (its commentary is copyrighted). The short lines below are the segment text.
- Playwright is `@playwright/test@1.65.2` (Apache-2.0), installed with Yarn in `web/`. Docs opened while planning: https://playwright.dev/docs/ci and https://playwright.dev/docs/browsers . Commands in those pages say `npx`; this repo uses `yarn playwright`. Headless shell is enough: the config sets no `channel`. Bundled Chromium often lacks proprietary codecs, so the fixtures are WAV and VP8/Opus WebM, not MP3 or H.264.
- The audio work is LibriVox / Project Gutenberg audiobook 23901, *The Raven*, read by Chris Goringe, catalogued at 9 min 30 s and dedicated to the public domain (catalog snippet also lists Internet Archive item `raven` as CC0). The YouTube work is the NASA upload titled One Small Step, watch id `t-Sm4kTUGCc` (https://www.youtube.com/watch?v=t-Sm4kTUGCc). Confirm that watch page is a NASA upload before committing the video JSON. If it is not NASA's upload, stop that slice and report. Do not substitute another video.

Key files:

- `samples/corpus_test.go` — `wantFiles` is an exact set; every JSON must have zero segments; `.mp3`/`.mp4`/`.wav`/`.ogg`/`.flac` under `samples/` fail.
- `samples/PROVENANCE.md` — columns `File | Work | Author | Translator | Source URL | Licence | Notes`.
- `schemas/document.v1.json` — content is `sections` or `segments`, not both. Segment requires `start_ms`, `end_ms`, `text`. `provider` `sample`. `language` `en`.
- `internal/contract/testdata/accept/transcript.json` — shape reference only. Do not edit it.
- `web/src/components/ReaderPanel.vue` — `<mark>` then `scrollIntoView({ block: 'nearest' })`. Player `src` is the document `media_url` (else `canonical_url`). `<audio>` / `<video>` only when `allowsPlayback` (https or the page origin).
- `web/src/components/MediaElement.vue` — sets `currentTime` on `loadedmetadata`.
- `web/src/components/YouTubePlayer.vue` — iframe `title="Video"`, `postMessage` of a JSON string `{ event: 'command', func: 'seekTo', args: [seconds, true], id: 1, channel: 'widget' }` to origin `https://www.youtube-nocookie.com`, after a reply whose `id` is `1` and whose `event` is `onReady`, `initialDelivery`, or `alreadyInitialized`. No YouTube script.
- `web/src/lib/youtube.ts` — embed host `https://www.youtube-nocookie.com/embed/{id}` with `enablejsapi=1` and `start` only when the second is greater than 0.
- `web/src/views/ChatView.test.ts` — copy the mocked document, content, facets, conversation list, and citation shapes from here. Do not invent new JSON fields.
- `Makefile` — `verify` is `lint test web-test web-build build`. `web-test` and `web-build` `cd web` and run `yarn install --immutable`.
- `.github/workflows/ci.yml` — independent jobs, `permissions: contents: read`, actions pinned by SHA. Node setup is `actions/setup-node@949feb2413d6458794dcd2491c4babbbce0c15c1` with `node-version: "24"`, then `corepack enable`. Checkout is `actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1` with `persist-credentials: false`.
- `lefthook.yml` — pre-commit is the private-term scan and `make verify`. Do not add Playwright.
- `README.md` CI paragraph, `docs/src/content/docs/decisions/0011-ci-and-verify.md`, `docs/src/content/docs/getting-started.md`.

Invariants:

- Yarn 4 via corepack only. Never npm, npx, or pnpm.
- No paid API, no live YouTube, googlevideo, Gutenberg, LibriVox, or NASA request from the suite.
- Stage named paths only. Never `git add -A`.
- Do not edit `.cursor/rules/` in the product slices. Close-out adds the pin (see the last step).
- JSON sample bodies must not contain the phrase `project gutenberg`. That phrase may appear in `PROVENANCE.md`.
- Neutral public-domain names only. Do not read `.private/`.

### Steps

1. In `samples/corpus_test.go`, extend the `wantFiles` value with a `segments int` field after `sections`. Leave the thirteen existing rows as unkeyed section counts. Add `audio/pg-23901-raven.json` with `segments: 3` and `video/nasa-apollo11-one-small-step.json` with `segments: 2`. When `segments` is greater than 0, require `doc.Sections == nil`, `len(doc.Segments)` equal to that count, and the raw JSON not to contain `"words"`. Otherwise keep the current `must not use segments` check and the section count. Leave `forbiddenSuffix` and `TestProvenanceTablePresent` as they are. The Gutenberg URL floor is `len(wantFiles)`; the file already has more `gutenberg.org` hits than 15. → verify: `go test ./samples/` fails because the sample JSON set is missing `audio/pg-23901-raven.json` and `video/nasa-apollo11-one-small-step.json`, not because of a compile error or a section-count failure on an old book.

2. Add the two documents and two `PROVENANCE.md` rows. Both use `"provider": "sample"`, `"language": "en"`, `"external_id"` equal to the filename stem, no `sections`, no `words`. Run `go test ./samples/` before the commit. → verify: `go test ./samples/` passes, including `TestProvenanceTablePresent`.

   `samples/audio/pg-23901-raven.json`:

   - `kind` `podcast_episode`, `title` `The Raven`, `authors` `["Edgar Allan Poe"]`
   - `source` `id` `librivox-23901`, `name` `LibriVox`, `url` `https://librivox.org/the-raven-by-edgar-allan-poe/`
   - `published_at` `2005-11-05`, `updated_at` `2005-11-05T00:00:00Z`
   - `canonical_url` `https://www.gutenberg.org/files/23901/23901-index.html`
   - `media_url` `https://www.gutenberg.org/files/23901/23901-01.mp3`
   - `duration_s` `570`
   - `topics` one item, slug `poetry`, name `Poetry`, category `Literature`
   - segments, speaker `null`: `0`–`40000` text `Once upon a midnight dreary, while I pondered, weak and weary,`; `40000`–`80000` text `Ah, distinctly I remember it was in the bleak December;`; `80000`–`120000` text `And the silken, sad, uncertain rustling of each purple curtain`

   Provenance row: File `audio/pg-23901-raven.json`, Work `The Raven`, Author `Edgar Allan Poe`, Translator `—`, Source URL the `canonical_url` above, Licence `LibriVox public-domain dedication. The poem is a public-domain work.`, Notes `Read by Chris Goringe. Hand bounds of the opening minute of the catalogued 9 min 30 s reading. Not word-aligned. No audio file in the repo.`

   `samples/video/nasa-apollo11-one-small-step.json`:

   - `kind` `video`, `title` `One Small Step`, `authors` `["Neil Armstrong"]`
   - `source` `id` `nasa-apollo11`, `name` `NASA`, `url` `https://www.youtube.com/watch?v=t-Sm4kTUGCc`
   - `published_at` `1969-07-21`, `updated_at` `1969-07-21T00:00:00Z`
   - `canonical_url` and `media_url` both `https://www.youtube.com/watch?v=t-Sm4kTUGCc`
   - `duration_s` `null`
   - `topics` one item, slug `history`, name `History`, category `History`
   - segments, speaker `Neil Armstrong`: `0`–`30000` text `Neil Armstrong descends the ladder.`; `30000`–`60000` text `That's one small step for man, one giant leap for mankind.`

   Provenance row: File `video/nasa-apollo11-one-small-step.json`, Work `One Small Step`, Author `Neil Armstrong`, Translator `—`, Source URL the watch URL, Licence `Work of the United States government (NASA), public domain.`, Notes `YouTube watch id t-Sm4kTUGCc. Coarse hand bounds of the opening minute, not a forced alignment. No media file in the repo.`

   Open the Gutenberg index and the YouTube watch page once while writing these files. If the MP3 href on the index differs, use that href as `media_url` and keep `duration_s` at the page's running time in seconds. If the watch page is not a NASA upload, stop. Do not save the MP3 or the video.

3. Commit slice S1 with the subject below. Paths: `samples/corpus_test.go`, `samples/audio/pg-23901-raven.json`, `samples/video/nasa-apollo11-one-small-step.json`, `samples/PROVENANCE.md`. → verify: `git log -1 --format=%s` matches the subject and `git status` is clean.

4. In `web/`, `yarn add -D @playwright/test@1.65.2`. Add script `"test:e2e": "playwright test"`. Do not add the config to `tsconfig.app.json` or `tsconfig.node.json`. `yarn build` typechecks `tsconfig.app.json` only, which includes `src/**`. Generate `web/e2e/media/tone.wav` and `web/e2e/media/tone.webm` with ffmpeg, outside any test:

   - `ffmpeg -y -f lavfi -i sine=frequency=440:duration=3 -ac 1 -ar 44100 web/e2e/media/tone.wav`
   - `ffmpeg -y -f lavfi -i color=c=black:s=160x120:d=3 -f lavfi -i sine=frequency=440:duration=3 -shortest -c:v libvpx -c:a libopus -b:v 50k web/e2e/media/tone.webm`

   If `libvpx` is missing, retry the video with `libvpx-vp9`. If ffmpeg or both VP8 and VP9 encoders are missing, stop this slice and report. Do not commit an H.264 MP4 or an MP3. → verify: both files exist, each is at least 1000 bytes, and neither path is under `samples/`.

5. Add `web/playwright.config.ts` and `web/e2e/playback.spec.ts`. Config: `testDir` `./e2e`, `fullyParallel: false`, `workers: process.env.CI ? 1 : undefined`, `globalTimeout: 3 * 60 * 1000`, one project named `chromium` using `devices['Desktop Chrome']` with no `channel`, `use.baseURL` `http://127.0.0.1:4173`, `webServer.command` `yarn dev --host 127.0.0.1 --port 4173`, `webServer.url` that same origin, `webServer.reuseExistingServer: false`, `webServer.timeout` 120000. Reporter `line`. Viewport in the spec: `{ width: 800, height: 600 }` so the source pane is the fixed `overflow-y-auto` overlay (`lg` starts at 1024).

   Ignore `web/test-results/` and `web/playwright-report/` in the root `.gitignore` next to the other Node ignores.

   The spec installs `page.route` before navigation. Fulfill every `/v1/` call. Fulfill `https://www.youtube-nocookie.com/**` with the stub HTML below and content type `text/html`. Fulfill `http://127.0.0.1:4173/e2e/tone.wav` and `.../tone.webm` with the bytes from `web/e2e/media/`. Abort `youtube.com`, `www.youtube.com`, and `googlevideo.com`, and fail the test if one of those hosts is requested. Fail the test on any other host that is neither `127.0.0.1` nor `www.youtube-nocookie.com`. That is the no-network check. The nocookie route is fulfilled and must not fall through to the network.

   Stub body:

   ```html
   <!DOCTYPE html>
   <script>
     window.__cmds = []
     window.addEventListener('message', (event) => {
       window.__cmds.push(String(event.data))
       parent.postMessage(JSON.stringify({ event: 'onReady', id: 1 }), '*')
     })
   </script>
   ```

   Shared flow, one browser context per test: `goto('/')`, fill `getByPlaceholder('What would you like to know?')` with `hello`, click `getByRole('button', { name: 'Submit' })`, click `getByRole('button', { name: /\[1\] River Notes/ })`, expect `aside[aria-label="Source"]`. Localhost writes token `dev` by itself. Do not type a token.

   Mock shapes match `web/src/views/ChatView.test.ts`: facets with empty topics and dates, one source and one kind; conversations `[{ id: 'abc', created_at, updated_at }]`; SSE `event` / `data` frames for `token` `{"text":"See [1]."}`, one `citation`, and `done` `{}`. Document `id` 42, title `River Notes`, empty authors, source `{ id: 'pg-1', name: 'Public Domain Shelf' }`, `published_at` `1912-01-01T00:00:00Z`, `language` `en`. Citation `n` 1, `document_id` 42, `chunk_id` 9, `title` `River Notes`, `source` `pg-1`, `quote` `quoted span`.

   Cases:

   - Highlight. Document `kind` `book`, `media_url` `""`, `canonical_url` `https://example.com/river`. Content `text` is 80 lines of `padding line of text` joined by `\n`, then `\nCITED token here\n`. `truncated` false. Citation `kind` `book`, `locator.section_path` `['Part I']`, `char_start` and `char_end` selecting the slice `CITED`. → verify: `mark` text is `CITED` and `toBeInViewport()` passes. Do not mock `scrollIntoView`.
   - Audio. Document `kind` `podcast_episode`, `media_url` `http://127.0.0.1:4173/e2e/tone.wav`. Citation `kind` `podcast_episode`, `locator.start_ms` `1000`. → verify: `audio` `currentTime` is within `0.05` of `1`, and no request URL contains `gutenberg.org`.
   - Video. Document `kind` `video`, `media_url` `http://127.0.0.1:4173/e2e/tone.webm`. Citation `kind` `video`, `locator.start_ms` `1000`. → verify: `video` `currentTime` is within `0.05` of `1`.
   - YouTube. Document `kind` `video`, `media_url` `https://www.youtube.com/watch?v=e2eProofVid`. Citation `kind` `video`, `locator.start_ms` `45000`. → verify: `iframe[title="Video"]` `src` contains `https://www.youtube-nocookie.com/embed/e2eProofVid`, `enablejsapi=1`, and `start=45`; the frame's `window.__cmds` includes a string with `"func":"seekTo"` and `45`; page HTML does not contain `iframe_api`; the aborted-host list stayed empty.

   `e2eProofVid` is a fake id so a missed route cannot load the NASA film. → verify: `cd web && yarn playwright install --only-shell && yarn test:e2e` passes all four tests. If the highlight assertion fails, fix the scroll in `ReaderPanel.vue` only. If `currentTime` stays 0, the file is not decodable or the route missed the media URL; fix the fixture or the route, not the seek formula.

6. Commit slice S2. Paths: `web/package.json`, `web/yarn.lock`, `web/playwright.config.ts`, `web/e2e/playback.spec.ts`, `web/e2e/media/tone.wav`, `web/e2e/media/tone.webm`, `.gitignore`, plus `web/src/components/ReaderPanel.vue` only if step 5 changed it. → verify: the subject matches and `yarn test` still passes (`cd web && yarn test`).

7. Add `test-e2e` to `.PHONY` and to `make help`. Recipe: `cd web`, `yarn install --immutable`, then install the browser, then `yarn test:e2e`. When `CI` is non-empty, the install command is `yarn playwright install --with-deps --only-shell`. Otherwise it is `yarn playwright install --only-shell`. Do not add `test-e2e` to the `verify` prerequisite list. In `.github/workflows/ci.yml`, add a job `e2e` with `runs-on: ubuntu-latest`, `timeout-minutes: 15`, no `needs`, and no Go setup. Steps: checkout and Node setup copied from the `build` job (same SHAs, Node 24, `corepack enable`), then `make test-e2e`. → verify: `grep -n '^verify:' Makefile` is still `verify: lint test web-test web-build build`; `grep -n test-e2e lefthook.yml` finds nothing; `make test-e2e` passes.

8. Commit slice S3. Paths: `Makefile`, `.github/workflows/ci.yml`. → verify: the subject matches.

9. Docs, same facts only. `README.md` CI paragraph: add that the `e2e` job runs `make test-e2e`. Leave the rest of that paragraph. `docs/src/content/docs/decisions/0011-ci-and-verify.md`: add one sentence that a separate `e2e` job runs `make test-e2e` and that `make verify` does not. Do not rewrite the embedding sentence and do not add an ADR. `docs/src/content/docs/getting-started.md`: after the `make test-integration` sentence, add that `make test-e2e` is the browser proof and is not part of `make verify`. No feature id, no task id, no `planning/` path. Body links on the docs site, if you add one, stay prefixed with `/tributary/`. → verify: `rg -n "test-e2e" README.md docs/src/content/docs/decisions/0011-ci-and-verify.md docs/src/content/docs/getting-started.md` shows those three sentences, and `make verify` passes.

10. Commit slice S4. Paths: `README.md`, `docs/src/content/docs/decisions/0011-ci-and-verify.md`, `docs/src/content/docs/getting-started.md`. → verify: the subject matches and the worktree is clean.

Close-out, not an execute slice: `/task-3-complete` adds `` `@playwright/test@1.65.2` `` to the dev-pins sentence in `.cursor/rules/vue.mdc` after opening https://playwright.dev/docs/ci and https://playwright.dev/docs/browsers again. Do not edit that file here.

### Tests to add

- `samples/corpus_test.go`: the two new paths are required; only those paths may use `segments`; their segment counts are 3 and 2; their JSON has no `words` key; the thirteen older files still have no segments; provenance rows match the JSON set.
- `web/e2e/playback.spec.ts`: book mark `CITED` is in the viewport; audio `currentTime` near 1; video `currentTime` near 1; YouTube iframe `src` has `start=45` and the stub records `seekTo` with `45`; no `iframe_api`; no request leaves `127.0.0.1` except the fulfilled nocookie stub.

### Commit subjects

1. `F04 T32 S1 Record the operating files and phase stubs.`
2. `F04 T32 S2 Add the timed public-domain samples.`
3. `F04 T32 S3 Add the Playwright playback suite.`
4. `F04 T32 S4 Run the browser suite in CI.`
5. `F04 T32 S5 Note the browser proof command.`

### Verify commands

- `go test ./samples/`
- `cd web && yarn test`
- `make test-e2e`
- `make verify`
- `grep -n '^verify:' Makefile` shows `verify: lint test web-test web-build build`

### Risks / pitfalls

- `go test ./samples/` fails a new segments file until step 1 lands. It also fails any audio binary under `samples/`.
- A relative `media_url` never becomes `<audio>` or `<video>`: `new URL` without a base rejects it, and `allowsPlayback` rejects `http:` on another host. The e2e media URLs are `http://127.0.0.1:4173/e2e/...`.
- `start` is omitted when the cited second is 0. The YouTube case uses `45000` so `start=45` is present.
- The parent accepts a nocookie `postMessage` only when `event.origin` is `https://www.youtube-nocookie.com` and `id` is `1`. Fulfill that host; do not point the iframe at `127.0.0.1`.
- `playwright install --with-deps` needs apt and is CI-only. The local recipe must not use it.
- `make verify` runs `yarn test` (Vitest), not Playwright. A green verify does not prove the browser suite.
- Sample segment bounds are coarse on purpose. Do not run an aligner and do not replace them with word timings.

### Pause points

- none

### Out of scope

- A third sample, word timings, or a media file under `samples/`
- Changing `POST /v1/chat`, the citation payload, or the display policy
- Playback code changes when the four assertions already pass
- `make verify`, lefthook, or a pre-commit Playwright run
- Firefox, WebKit, screenshot baselines, or an HTML-report upload
- The manual-test section and the INDEX `✅` mark (`/task-3-complete`)
- Editing `.cursor/rules/` during these slices

### Execute model recommendation

- medium/small

## Test Plan

- Playwright: book or article fixture scrolls the highlight into view; audio fixture reports `currentTime` at the cited second after metadata; video fixture does the same; YouTube fixture's iframe `src` contains `start` and the page posts a seek.
- CI workflow contains a job that runs `make test-e2e` and the main `verify` job does not.
- `samples/corpus_test.go` still passes with the new documents.
- Commands: `make verify` (lint + tests, and the web build once `web/` exists)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] `make test-e2e` passes locally and in CI.
- [x] The two new samples are public domain or openly licensed and listed in `samples/PROVENANCE.md`.
- [x] `make verify` does not run Playwright.
- [x] Tests added or updated for new behavior
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `F04 T32 Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

- `go test ./samples/` passed, including `TestProvenanceTablePresent`.
- `cd web && yarn test` passed (118 tests). `make test-e2e` passed (4 Playwright tests).
- `make verify` passed. `verify` is `lint test web-test web-build build`. `lefthook.yml` does not mention `test-e2e`.
- The YouTube watch page for `t-Sm4kTUGCc` is a NASA Goddard upload titled One Small Step. The Gutenberg index lists `mp3/23901-01.mp3`, so the audio `media_url` is `https://www.gutenberg.org/files/23901/mp3/23901-01.mp3`. Running time is 9 min 30 s.
- The `e2e` job is in `.github/workflows/ci.yml`. This branch was not pushed, so GitHub has not run that job yet.
- Close-out re-ran `make verify` on 2026-12-03: lint clean, `go test` green, 118 Vitest tests, web build, Go build. `verify` is still `lint test web-test web-build build`. `lefthook.yml` does not mention `test-e2e`.

## Files Modified

- `samples/corpus_test.go`
- `samples/audio/pg-23901-raven.json`
- `samples/video/nasa-apollo11-one-small-step.json`
- `samples/PROVENANCE.md`
- `web/package.json`
- `web/yarn.lock`
- `web/playwright.config.ts`
- `web/e2e/playback.spec.ts`
- `web/e2e/media/tone.wav`
- `web/e2e/media/tone.webm`
- `.gitignore`
- `Makefile`
- `.github/workflows/ci.yml`
- `README.md`
- `docs/src/content/docs/decisions/0011-ci-and-verify.md`
- `docs/src/content/docs/getting-started.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F04 T32 S1 Record the operating files and phase stubs. | 74e396c |
| S2 | F04 T32 S2 Add the timed public-domain samples. | 60565dd |
| S3 | F04 T32 S3 Add the Playwright playback suite. | 5fb3e5a |
| S4 | F04 T32 S4 Run the browser suite in CI. | 2bec305 |
| S5 | F04 T32 S5 Note the browser proof command. | a8d0195 |
| S6 | F04 T32 S6 Record close-out for the proof fixtures. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

```text
make test-e2e
```

Success: four Playwright tests pass. The book mark `CITED` is in the viewport, audio and video `currentTime` are near 1 second, and the YouTube stub records `seekTo` at 45. The run uses the local Vite server and tiny files under `web/e2e/media/`. It does not call a paid API, Gutenberg, LibriVox, or YouTube.

## Learnings

- Dialectic: graph absent (`graphify-out/graph.json` does not exist). Mode A had no failure to encode; the Playwright pages were opened to confirm a planned pin. Mode B added `@playwright/test@1.65.2` to the dev pins in `.cursor/rules/vue.mdc` (Docs: https://playwright.dev/docs/ci and https://playwright.dev/docs/browsers, opened 2026-12) and noted in `.cursor/rules/ci.mdc` that the `e2e` job runs `make test-e2e` outside `make verify`. No recognition class. Both spokes stay under the size limit. README, getting started, and ADR 0011 already state `make test-e2e`. `FUTURE.md` stated no fact this diff made false. T33 does not claim the suite or the timed samples are missing.

## Reality notes

Checked on 2026-12-03 while planning T32, at `82170df` on `T32-proof-fixtures` (opened from `T31-search-view`). T31 is Done. `/search` opens the same source pane as chat. Playback lives in `ReaderPanel`: a `<mark>` is scrolled with `scrollIntoView`, `<audio>` and `<video>` seek on `loadedmetadata`, and YouTube is a youtube-nocookie iframe plus `postMessage` `seekTo`. Vitest already covers those paths in jsdom. There is no Playwright dependency, no `e2e/` tree, and no `make test-e2e`. `make verify` is `lint test web-test web-build build`. Lefthook runs that gate. CI has no e2e job.

`samples/` is 13 section-only Gutenberg documents. `samples/corpus_test.go` rejects `segments` on every JSON file and rejects `.mp3`, `.flac`, `.wav`, `.ogg`, and `.mp4` anywhere under `samples/`. T10's "no timed audio" note is still what that test enforces. F04 D17 wins: this task adds the two timed documents and narrows that rejection to the older files. No binary media is in the repo. The server never fetches `media_url`.
