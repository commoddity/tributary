# T30 — Media playback

**Status**: Done
**Feature**: F04
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T29
**Next**: T31
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: play from the citation. A podcast citation plays audio from the cited second, a YouTube citation seeks the embedded player to that second, and a direct video file does the same. The cited passage sits under the player. One source is open at a time.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-02 | created | — | Pending | stub seeded for the Vue web app | |
| 2026-12-03 | planned | Pending | Planned | execution plan for citation playback | task-1-plan |
| 2026-12-03 | started | Planned | InProgress | operating files first; product slices follow | task-2-execute |
| 2026-12-03 | completed | InProgress | Done | close-out; verify green; local only | task-3-complete |

## Requirements

- [x] YouTube uses a youtube-nocookie iframe with `enablejsapi=1`. Seek with `postMessage`. Do not load the YouTube IFrame API script. If the player never answers, reload the iframe with `start=` (F04 D10, Constraint).
- [x] Direct video files use `<video>`. Podcasts that are not YouTube use `<audio>`. Set `currentTime` only after metadata has loaded (F04 D10, D11, Quality bar).
- [x] The cited passage is shown under the player with a play-from-here control that seeks to the citation again (F04 D11).
- [x] The same media seeks in place. A different source stops playback (F04 D12).
- [x] Any other video host is an external link with `#t=` seconds (F04 D10).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `YouTubePlayer.vue`, `MediaElement.vue`, wiring in the source pane from the ported `links` presentation.
- No new remote origin beyond the iframe's `frame-src`, which already allows `https://www.youtube-nocookie.com`.
- Pitfall: setting `currentTime` before `loadedmetadata` is ignored. Wait for the event.
- Pitfall: a YouTube iframe ignores `start` when only the query changes on an already-mounted player. Seek with `postMessage`, and reload when that does not apply.
- Reference: `planning/intents/F04.md` D10, D11, D12.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-03
**Codebase snapshot:** branch `T30-media-playback` at `09a2b39009b50fcfe404bfb9c098eaf83eccfdfe` (`F04 T29 S7 Correct the close-out graph note.`), opened off `T29-source-pane`. Stay on it. Do not recreate it, do not reset it, do not push. The next slice is S1.
**Feature:** F04
**Execute model:** medium/small
**Behavior change:** yes
**Irreversible:** no

Size check passed: the title is one capability, the behavior requirements are five bullets, and the work is the source pane. Four slices below. Do not open a second task.

### Context for executor

A podcast, video, or documentary chip stays on `/` and opens the same source pane T29 added. The pane plays that citation from its second: `<audio>` for a podcast that is not YouTube, a `youtube-nocookie` iframe for YouTube, `<video>` for a direct video file, and a new-tab link with `#t=` for any other video host. The cited passage stays under the player, with **Play from here**. One source is open. Another citation of the same media seeks without reloading it. A different document unmounts the player, which stops playback.

Do not change Go, OpenAPI, SSE, or the CSP. `web/server/spa-policy.mjs` already sends `frame-src https://www.youtube-nocookie.com` and `media-src 'self' https:` on HTML only. Do not load `https://www.youtube.com/iframe_api` or any other remote script.

Binding choices (later tasks copy only what they must obey):

- `readerHref` stays null for `podcast_episode`, `video`, `documentary`, and `other`. Chips call `sourceHref`. It returns `readerHref` when that is non-null, and otherwise the same `/read/{document_id}` path for those three media kinds when `document_id` is an integer greater than 0. It never copies `deep_link`.
- `parseReaderLocation` also returns `startMs` and `endMs`, using the same always-present optional style as `charStart`. The player reads `startMs` only. `endMs` is unused.
- The playable URL is the document's `media_url` when it is non-empty, otherwise `canonical_url`. Seconds are `Math.floor(startMs / 1000)` from the reader URL. This matches `sourceURL` in `internal/reading/links.go`. The pane does not store the citation.
- Classify with `citationPresentation(kind, sourceUrl, { start_ms })`. YouTube, including `music.youtube.com`, is a nocookie iframe. A non-YouTube podcast is `<audio>`. A `video` or `documentary` whose last path segment ends in `mp4`, `m4v`, `webm`, `ogv`, `ogg`, or `mov` is `<video>`. Anything else timed is **Open video** with `#t=<seconds>` when seconds are greater than 0.
- Assign `<audio>` or `<video>` `src` only for `https:` or an origin equal to `window.location.origin`. Another `http:` URL is the external link. `javascript:` is neither a media element nor an anchor.
- Same media means the same YouTube id or the same media `src`. Seek that element in place. Changing `documentId` reloads and unmounts the player. Do not add Pinia or a second pane.
- YouTube seek posts `JSON.stringify` to `https://www.youtube-nocookie.com`. Listening is `{"event":"listening","id":1,"channel":"widget"}` every 250ms after the iframe `load`. Seek is `{"event":"command","func":"seekTo","args":[seconds,true],"id":1,"channel":"widget"}`. A reply counts only when `event.origin` is `https://www.youtube-nocookie.com`, the parsed `id` is `1`, and `event` is `initialDelivery`, `alreadyInitialized`, or `onReady`. If none arrives within 2000ms, remount the iframe once with `start=` and do not arm another timeout. Do not set the `origin` query parameter. Do not use `about:blank`.
- T31 opens this pane with `useSourcePane().open(sourceHref(...))`. T32 adds the timed sample and Playwright. Do not add either here.

Key files:

- Edit: `web/src/lib/youtube.ts`, `web/src/lib/youtube.test.ts`, `web/src/lib/links.ts`, `web/src/lib/links.test.ts`, `web/src/lib/reader-url.ts`, `web/src/lib/reader-url.test.ts`, `web/src/components/ReaderPanel.vue`, `web/src/components/ReaderPanel.test.ts`, `web/src/views/ChatView.vue`, `web/src/views/ChatView.test.ts`, `web/src/views/ReadView.vue`, `web/src/views/ReadView.test.ts`, `docs/src/content/docs/concepts/citations.md`.
- New: `web/src/components/MediaElement.vue`, `web/src/components/MediaElement.test.ts`, `web/src/components/YouTubePlayer.vue`, `web/src/components/YouTubePlayer.test.ts`.
- Leave unchanged: `web/src/composables/useSourcePane.ts`, `web/src/lib/highlight.ts`, `web/src/lib/api.ts`, `web/server/spa-policy.mjs`, `internal/reading/links.go`, `openapi/**`, `samples/**`, `tributary.example.yaml`, `tributary.dev.yaml`, `README.md`, `.cursor/rules/**`.
- Spokes already read this session: `vue.mdc`, `security.mdc`, `private-material.mdc`, `docs.mdc`, `astro.mdc`. No new dependency, so do not edit `vue.mdc`.

Existing helpers, used as they are except where a step extends them:

- `youtubeNocookieEmbed` builds `https://www.youtube-nocookie.com/embed/{id}` and sets `start` only when start is greater than 0. It does not set `enablejsapi`. Hosts today omit `music.youtube.com`.
- `startSecondsFromDeepLink` floors `locator.start_ms / 1000`, else reads query `t` or `start`, else `#t=` of digits or `<n>s`.
- `citationPresentation` already returns `youtube-embed` and podcast `audio`. A direct `.mp4` currently falls through to `{ kind: 'external', label: 'Open video' }`. The Vimeo fixture `https://vimeo.com/12345#t=30` must stay that external object.
- `readerHref` returns null for media kinds. `parseReaderLocation` drops `start_ms` even though book hrefs still contain `start_ms=12000`.
- `ChatView.openSource` calls `readerHref` only. The podcast chip test expects no `/v1/documents/` request. `ReaderPanel` has no `<audio>`, `<video>`, or `<iframe>`.

Docs opened this session for the seek wire: [IFrame Player API](https://developers.google.com/youtube/iframe_api_reference) (the supported path loads `iframe_api`; do not), [player parameters](https://developers.google.com/youtube/player_parameters) (`enablejsapi`, `start`), [YouTube Help privacy-enhanced embeds](https://support.google.com/youtube/answer/171780?hl=en) (`youtube-nocookie.com` and `start=`), and the parent widget script `https://www.youtube.com/s/player/21c1f4b5/www-widgetapi.vflset/www-widgetapi.js` (the `listening` / `command` bodies and the 250ms poll). The official reference does not document that JSON or a silence timeout. The 2000ms remount is the local choice above. The child player's acceptance of the payload was not fetched; a missing reply is the remount, not a second protocol.

Invariants:

- Yarn 4 via corepack. From `web/`: `yarn` and `yarn test` only. Never npm, npx, or pnpm.
- Pins stay. Do not install Pinia, a YouTube package, or TypeScript 7.
- Passage text and titles stay Vue text. Do not use `v-html`.
- Tests stub `fetch` and a fake `contentWindow`. No paid API and no real YouTube load.
- Lefthook runs `make verify` on commit. Do not commit while a new test is still red. Stage named paths only. Never `git add -A`.
- Neutral fixtures only: `cdn.example.com`, `vimeo.com`, video id `abc123`. Do not name a real channel or the operator's corpus.

### Steps

Work the slices in order. Each slice ends with its commit, and that commit must pass `make verify`.

#### S1 — Playback classification and the media href

1. Extend the tests before the production behavior. In `web/src/lib/reader-url.ts`, export `sourceHref` that returns `null` for every input so the new tests compile. Do not parse `start_ms` yet.

   In `web/src/lib/reader-url.test.ts`, add `startMs` and `endMs` to every `parseReaderLocation` object:

   - The `/read/42?chunk_id=9&section=...` case has no time query: `startMs: undefined`, `endMs: undefined`.
   - The `/conversations/` case: the same two undefined fields.
   - The book href case: `startMs: 12000`, `endMs: 15000`, beside the existing char fields.
   - The bare `/read/7` case: `startMs: undefined`, `endMs: undefined`.

   Add `sourceHref` cases:

   - `sourceHref(bookCitation)` equals `readerHref(bookCitation)`.
   - A `podcast_episode` copy of `bookCitation` with `deep_link: 'https://cdn.example.com/ep.mp3#t=12'` returns a string that starts with `/read/42`, contains `start_ms=12000`, and does not contain `cdn.example.com`. `readerHref` of that copy is still `null`. `parseReaderLocation` of the source href includes `startMs: 12000` and `endMs: 15000`.
   - The same for `kind: 'video'` and `kind: 'documentary'`.
   - `kind: 'other'`, `document_id: 0`, and a missing `document_id` return `null`.

   In `web/src/lib/youtube.test.ts`, change the nocookie expectation to `https://www.youtube-nocookie.com/embed/abc123?enablejsapi=1&start=90`. Add: `isYouTubeURL('https://music.youtube.com/watch?v=abc123')` is true, and `youtubeNocookieEmbed('https://music.youtube.com/watch?v=abc123', { start_ms: 1000 })` is `https://www.youtube-nocookie.com/embed/abc123?enablejsapi=1&start=1`.

   In `web/src/lib/links.test.ts`, change both embed expectations to the `enablejsapi=1` URLs (`abc123?enablejsapi=1&start=45` and `xyz?enablejsapi=1&start=12`). Keep the Vimeo `#t=30` case. Add:

   - `kind: 'video'`, `deepLink: 'https://cdn.example.com/clip.mp4?token=1#t=12'`, `locator: { start_ms: 12_000 }` → `{ kind: 'video', src: 'https://cdn.example.com/clip.mp4?token=1', startSec: 12 }`.
   - `kind: 'documentary'`, `deepLink: 'https://cdn.example.com/clip.webm'`, `locator: { start_ms: 4000 }` → `{ kind: 'video', src: 'https://cdn.example.com/clip.webm', startSec: 4 }`.
   - `kind: 'video'`, `deepLink: 'https://vimeo.com/12345'`, `locator: { start_ms: 30_000 }` → `{ kind: 'external', href: 'https://vimeo.com/12345#t=30', label: 'Open video' }`.
   - `kind: 'video'`, `deepLink: 'https://cdn.example.com/files/clip.mp4/playlist'` stays external with that href and label `Open video` (last segment has no extension).

   → verify: `cd web && yarn test src/lib/reader-url.test.ts src/lib/youtube.test.ts src/lib/links.test.ts` fails because the book parse has no `startMs`, `sourceHref` is `null` for the book and for the podcast, and the mp4 case is `external`. It must not fail because an export is missing.

2. Implement those three modules.

   - Add `music.youtube.com` to `YOUTUBE_HOSTS`. In `youtubeNocookieEmbed`, set `enablejsapi` to `1` before `start`, so the query order is `enablejsapi` then `start`. Still omit `start` when the second is 0. Still omit `origin`.
   - Add `{ kind: 'video'; src: string; startSec: number }` to `CitationPresentation`. After the podcast `audio` branch, and before the timed-media external return: when `kind` is `video` or `documentary` and `isDirectVideoFile(link)`, return `video` with `src` from the existing hash-stripping helper and `startSec` from `startSecondsFromDeepLink`. A direct file is an `http:` or `https:` URL whose last non-empty path segment has an extension in `mp4`, `m4v`, `webm`, `ogv`, `ogg`, `mov` (case insensitive).
   - The external timed return uses a helper: parse the URL, and when `startSecondsFromDeepLink` is greater than 0 set `hash` to `t=<seconds>` (digits only). That keeps `https://vimeo.com/12345#t=30` stable and adds `#t=30` when the locator has `start_ms: 30000` and the hash was empty.
   - `sourceHref` as in the binding. Extract the existing path builder so `readerHref` and `sourceHref` share it. `readerHref` still rejects media kinds before building.

   → verify: `cd web && yarn test src/lib/reader-url.test.ts src/lib/youtube.test.ts src/lib/links.test.ts` passes, and `cd web && yarn typecheck` passes.

3. Commit S1 with the subject below. → verify: `make verify` is green.

#### S2 — Audio and video element

4. Add `web/src/components/MediaElement.test.ts` with `// @vitest-environment jsdom`. Mount `MediaElement` the way `web/src/components/CitationChip.test.ts` mounts a component. Create `MediaElement.vue` as an empty `<div>` so the file compiles.

   Props in the test: `kind: 'audio'`, `src: 'https://cdn.example.com/ep.mp3'`, `startSec: 12`. After mount, the `<audio>` has `controls` and that `src`, and its `currentTime` is `0`. Dispatch `loadedmetadata` on the element. `currentTime` is `12`. Call the exposed `seek(4)`. `currentTime` is `4`. A second mount with `kind: 'video'` and `src: 'https://cdn.example.com/clip.mp4'` renders `<video controls playsinline>` and no `<audio>`.

   → verify: `cd web && yarn test src/components/MediaElement.test.ts` fails because there is no `<audio>`, not because the test file fails to compile.

5. Implement `MediaElement.vue`. Props `kind: 'audio' | 'video'`, `src: string`, `startSec: number`. Render `<audio v-if="kind === 'audio'" controls>` or `<video v-else controls playsinline>`, with `:src="src"` and `@loadedmetadata`. Keep a `metadataReady` flag, set false when `src` changes and true only in that handler. Write `currentTime` only when `metadataReady` is true. On the handler, write `startSec`. Watch `startSec` and write it when already ready. `defineExpose({ seek(seconds: number) })` writes `currentTime` only when ready; if not ready, remember the seconds and apply them on the handler instead of `startSec`. → verify: `cd web && yarn test src/components/MediaElement.test.ts` passes, and `cd web && yarn typecheck` passes.

6. Commit S2. → verify: `make verify` is green.

#### S3 — Nocookie player

7. Add `web/src/components/YouTubePlayer.test.ts` with `// @vitest-environment jsdom`. Mount a stub `YouTubePlayer.vue` that is an empty `<div>` so the file compiles. Use `vi.useFakeTimers()` only in this file, and `vi.useRealTimers()` in `afterEach`.

   Use `vi.useFakeTimers({ toFake: ['setTimeout', 'setInterval'] })` so Vue promises still flush. Mount props `videoId: 'abc123'`, `startSec: 45`. The iframe `src` is `https://www.youtube-nocookie.com/embed/abc123?enablejsapi=1&start=45`. Its `allow` is `accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share`. Its `referrerpolicy` is `strict-origin-when-cross-origin`. Its `title` is `Video`. `wrapper.html()` does not match `/iframe_api/i`. Define `contentWindow` as `{ postMessage: vi.fn() }` on the iframe, then dispatch `load`. The load handler posts listening immediately, so do not advance timers before this assertion. The first `postMessage` argument parses as `{ event: 'listening', id: 1, channel: 'widget' }` and the second argument is `https://www.youtube-nocookie.com`. Dispatch a `MessageEvent` on `window` with `origin: 'https://www.youtube-nocookie.com'` and `data: JSON.stringify({ event: 'initialDelivery', id: 1, channel: 'widget' })`. A later `postMessage` parses as `{ event: 'command', func: 'seekTo', args: [45, true], id: 1, channel: 'widget' }`. Call the exposed `seek(7)` and expect `args: [7, true]`. A message from `https://evil.example` does not add a `seekTo`. In a second test, dispatch `load` and advance 2000ms with no YouTube message: the iframe's `data-reload` is `"1"` and the `src` still contains `start=45`. Advance another 2000ms: `data-reload` stays `"1"`. `setProps({ startSec: 7 })` after a reply and expect another `seekTo` with `args: [7, true]` without `data-reload` changing.

   → verify: `cd web && yarn test src/components/YouTubePlayer.test.ts` fails because there is no iframe, not because the test file fails to compile.

8. Implement `YouTubePlayer.vue`. Props `videoId: string`, `startSec: number`. Iframe `:src` is `youtubeNocookieEmbed` of `https://www.youtube.com/watch?v=${videoId}` with `{ start_ms: startSec * 1000 }`, or call a tiny exported builder if that is cleaner, as long as the `src` string matches the test. Do not put `startSec` in the iframe `:key`. `:key` and `:data-reload` share a reload count that starts at 0. On `load`, if this mount is the fallback mount, do not arm a timer. Otherwise post the listening payload once, then `setInterval` 250ms posts it again, and `setTimeout` 2000ms increments the reload count once. On a qualifying `message`, clear both timers and post `seekTo` for the latest requested seconds (`startSec` until `seek` replaces it). Watch `startSec`: if a reply was already accepted, post `seekTo` and do not change `src` or the reload count; if not, store the seconds for the reply. Remove the listener and the timers on unmount. Ignore a missing `contentWindow`. `defineExpose({ seek(seconds: number) })` posts immediately when a reply has already been accepted, and otherwise stores the seconds for that reply. → verify: `cd web && yarn test src/components/YouTubePlayer.test.ts` passes, and `cd web && yarn typecheck` passes.

9. Commit S3. → verify: `make verify` is green.

#### S4 — Pane, chip, and the citations page

10. Write the failing UI tests before wiring the pane.

    In `web/src/components/ReaderPanel.test.ts`, keep the existing book cases. Add fixtures that return `media_url` on `GET /v1/documents/42` and the same content shape the book test uses (`text: 'alpha beta gamma'`, `truncated: false`). Pass `startMs: 12000` and `charStart: 6`, `charEnd: 10`.

    - `kind: 'podcast_episode'`, `media_url: 'https://cdn.example.com/ep.mp3'`. After `flushPromises` and `loadedmetadata` on the audio element, `currentTime` is `12`. The audio element is an earlier sibling of the `<p>` that contains the mark (passage under the player). A button whose text is `Play from here` is present. There is no iframe. Set that element's `currentTime` to `0`, then click `Play from here`. Do not dispatch `loadedmetadata` again. `currentTime` is `12`.
    - Same document, `setProps({ startMs: 4000 })`. The audio element object is the same node and `currentTime` is `4`. Requests whose pathname is exactly `/v1/documents/42` happened once. The content pathname `/v1/documents/42/content` does not count.
    - `setProps({ documentId: 43 })` with document 43 `kind: 'video'` and `media_url: 'https://cdn.example.com/other.mp4'`. The audio element is gone.
    - Document `kind: 'video'`, `media_url: 'https://www.youtube.com/watch?v=abc123'`, `startMs: 45000`. The iframe `src` contains `https://www.youtube-nocookie.com/embed/abc123` and `enablejsapi=1`. `wrapper.html()` does not match `/iframe_api/i`. There is no `<video>`.
    - Document `kind: 'video'`, `media_url: 'https://cdn.example.com/clip.mp4'`, `startMs: 12000`. There is a `<video>` whose `src` is that file, and no iframe.
    - Document `kind: 'video'`, `media_url: 'https://vimeo.com/12345'`, `startMs: 30000`. The anchor text is `Open video`, `target` is `_blank`, `rel` is `noopener noreferrer`, and `href` is `https://vimeo.com/12345#t=30`. There is no `<video>` and no iframe. There is no `Play from here` button. There is no second anchor named `Open original`.
    - `media_url: 'http://cdn.example.com/ep.mp3'`, kind `podcast_episode`. There is no `<audio>`. The anchor `href` is `http://cdn.example.com/ep.mp3#t=12`.
    - `media_url: 'javascript:alert(1)'`, kind `podcast_episode`. There is no `<audio>` and no `<a>`, and `wrapper.html()` does not match `/javascript:/i`.
    - `media_url: window.location.origin + '/ep.mp3'`, kind `podcast_episode`. There is an `<audio>` whose `src` ends with `/ep.mp3`.

    The book cases gain no player: do not pass `startMs` on those mounts, and assert they still have no `<audio>`, `<video>`, or `<iframe>`.

    Replace the ChatView test named `does not open the reader for a podcast chip`. Copy that test's chat SSE and the book test's document and content stubs. Citation `kind` is `podcast_episode`, `locator` is `{ section_path: ['Part I'], char_start: 6, char_end: 10, start_ms: 12000 }`, `deep_link` is `https://cdn.example.com/ep.mp3#t=12`. Document JSON uses that title, `kind: 'podcast_episode'`, and `media_url: 'https://cdn.example.com/ep.mp3'`. After the chip click, `router.currentRoute.value.path` is `/`, a mark's text is `beta`, an `<audio>` `src` is `https://cdn.example.com/ep.mp3`, and a button reads `Play from here`. `afterEach` still calls `useSourcePane().close()`.

    In `web/src/views/ReadView.test.ts`, add a case that pushes `/read/42?start_ms=12000&char_start=6&char_end=10` and stubs the podcast document above. Expect an `<audio>` and no conversations aside. Leave the existing book case asserting no audio element.

    → verify: `cd web && yarn test src/components/ReaderPanel.test.ts src/views/ChatView.test.ts src/views/ReadView.test.ts` fails because the audio element is missing, not because a test file fails to compile.

11. Wire the pane.

    - `ChatView.openSource` calls `sourceHref`. Pass `:start-ms="location.startMs"` into `ReaderPanel`. Do not `router.push`.
    - `ReadView` passes `:start-ms="parsed.startMs"` the same way.
    - `ReaderPanel` gains optional prop `startMs?: number`. Do not add it to the document reload watch. Compute the source URL and `citationPresentation(meta.kind, sourceUrl, startMs === undefined ? undefined : { start_ms: startMs })`.
    - For `audio` and `video`, if the `src` protocol is `https:` or the URL's origin equals `window.location.origin`, render `MediaElement` with a `:key` of `` `${kind}:${src}` ``. Otherwise if the source URL is `http:` or `https:`, render the external anchor described below. A `javascript:` source renders nothing extra.
    - For `youtube-embed`, render `YouTubePlayer` with `:key="'yt:' + videoId"` and `:start-sec` from the presentation. Take `videoId` from `youtubeVideoId(sourceUrl)`.
    - For `external`, the anchor text is `Open video`, `target="_blank"`, `rel="noopener noreferrer"`, `href` is the presentation href. Skip **Open original** when a player or **Open video** is shown. Books keep **Open original**.
    - Order inside the success block: `h2`, then the player or **Open video**, then the existing passage `<p>`, the shortened sentence, then `<button type="button" @click="player.seek(seconds)">Play from here</button>` only when a player is shown. `seconds` is the presentation `startSec`. Hold the player with a template ref.

    → verify: the three test files from step 10 pass, and `cd web && yarn typecheck` passes.

12. Update `docs/src/content/docs/concepts/citations.md` so the web-app section matches this pane. Do not edit the server deep-link section in `docs/src/content/docs/concepts/retrieval.md` or ADR 0018.

    - In `## Deep links in the web app`, replace the sentence that says timed media URLs stay on the server. The chip still builds `/read/{document_id}` and does not copy `deep_link` onto that path. The player uses the document `media_url`, or `canonical_url` when `media_url` is empty, and `start_ms` from the reader URL. The host deny-list stays on the server.
    - Video on YouTube: the chip opens the source pane on a `youtube-nocookie.com` iframe with `enablejsapi=1`. Seeking uses `postMessage`. The page does not load the YouTube IFrame API script. When the citation `deep_link` is empty, the pane still plays the document media URL when that URL is set.
    - Direct video file: `<video controls>` seeks after metadata, and **Play from here** seeks to that second again.
    - Video on other hosts: **Open video** opens a new tab at `#t=` seconds. Delete the claim that the link is always the exact `deep_link`.
    - Podcast (direct audio): `<audio controls>` and **Play from here**.
    - Podcast on YouTube: the same nocookie player as video.
    - Replace the sentence that says nothing loads a third-party iframe until a load control. The chip click mounts the player. Nothing loads a remote YouTube script. Keep the CSP sentence that limits frames to `https://www.youtube-nocookie.com`.

    → verify: `rg -n "Load video|Load audio|load control" docs/src/content/docs/concepts/citations.md` prints nothing, and `rg -n "iframe_api" docs/src/content/docs/concepts/citations.md web/src` prints nothing.

13. Commit S4. → verify: `make verify` is green, and `rg -n "serve_web_ui|internal/webui" --glob '*.go'` prints nothing.

### Tests to add

- `reader-url.test.ts`: `sourceHref` round-trips media kinds to `/read/{id}` with `startMs`; `readerHref` stays null for those kinds; `deep_link` stays off the href; `other` and a bad id return null; book parse gains `startMs: 12000` and `endMs: 15000`.
- `youtube.test.ts`: `enablejsapi=1` before `start`; `music.youtube.com` is YouTube.
- `links.test.ts`: mp4 and webm are `video` with the hash stripped and the query kept; a path whose last segment has no extension stays external; Vimeo without a hash gains `#t=30` from `start_ms`; the existing `#t=30` Vimeo case stays put.
- `MediaElement.test.ts`: `currentTime` stays 0 until `loadedmetadata`, then becomes 12; `seek(4)` sets 4; `kind: 'video'` renders `<video playsinline>`.
- `YouTubePlayer.test.ts`: nocookie `src` with `enablejsapi=1` and `start=45`; listening and `seekTo` postMessage target origin; evil origin ignored; one remount after 2000ms of silence; no `iframe_api`.
- `ReaderPanel.test.ts`: podcast seek and **Play from here**; same node seeks from 12 to 4 without another document GET; a new document id removes the audio element; YouTube iframe; direct `<video>`; Vimeo `#t=30`; cross-origin `http:` is a link; `javascript:` is nothing; same-origin `http:` audio is allowed; book mounts have no player.
- `ChatView.test.ts`: a podcast chip stays on `/`, shows the mark and the audio `src`, and **Play from here**.
- `ReadView.test.ts`: `/read/42?start_ms=12000` renders `<audio>` and no conversations aside.

### Commit subjects

1. `F04 T30 S1 Classify playback for timed citations.`
2. `F04 T30 S2 Seek local media after metadata loads.`
3. `F04 T30 S3 Seek YouTube with a nocookie frame.`
4. `F04 T30 S4 Play a citation from the source pane.`

### Verify commands

- `make verify`
- `cd web && yarn test src/lib/reader-url.test.ts src/lib/youtube.test.ts src/lib/links.test.ts`
- `cd web && yarn test src/components/MediaElement.test.ts src/components/YouTubePlayer.test.ts src/components/ReaderPanel.test.ts`
- `cd web && yarn test src/views/ChatView.test.ts src/views/ReadView.test.ts`
- `cd web && yarn typecheck`

### Risks / pitfalls

- Setting `currentTime` before `loadedmetadata` is ignored by browsers. The flag is the gate. jsdom will accept an early write, so the test must read `currentTime` before the event and fail if it is already 12.
- Changing only the iframe `src` query on an already-mounted YouTube player does not seek. Same video id uses `postMessage`. The 2000ms path remounts with `:key`. A second timeout would loop offline; the fallback mount must not arm one.
- `postMessage` must target `https://www.youtube-nocookie.com`. `https://www.youtube.com` will not receive it. `id` and `channel` are required by the widget parent this session fetched. The official reference does not document this body.
- `URLSearchParams` order is insertion order. Set `enablejsapi` before `start`, or the youtube tests miss.
- `readerHref` tests must keep returning null for media. Opening the pane goes through `sourceHref` only.
- The book href already contains `start_ms=12000`. Extending the parser without updating the four `toEqual` objects fails the book test for a missing field.
- `ChatView`'s fetch stub answers unknown URLs with the conversation list. The podcast test must match `/v1/documents/` before that fallback. The player source is `media_url` on that JSON, not `deep_link`.
- A document reload unmounts the player. Do not put `startMs` on the load watch, or a second citation of the same file restarts the element.
- `useSourcePane`'s ref survives across tests. `afterEach` already closes it. Keep that.
- jsdom's `contentWindow` is null until the test defines it. Read `contentWindow` at post time.
- `window` message events in jsdom need `origin` set. A missing origin must not count as a YouTube reply.
- CSP `media-src` blocks cross-origin `http`. Do not weaken the CSP to make an `http` CDN play.
- Fake timers in the YouTube test will stall `flushPromises` if that file also waits on real timers. Keep fake timers inside `YouTubePlayer.test.ts` only.
- Do not show **Open original** next to **Open video**. A `javascript:` canonical URL must not become the anchor.

### Pause points

- none

### Out of scope

- T31 search, T32 timed samples and Playwright, T33 proof.
- A persistent mini-player, and a transcript that follows playback time.
- F05 accounts and sign-in.
- Changing `internal/reading/links.go`, OpenAPI, SSE, or the CSP.
- Loading the YouTube IFrame API script, or any new npm dependency.
- Pinia, a second pane, or editing `useSourcePane` so that it stores a citation.
- `endMs` playback, `origin` on the embed URL, and autoplay.
- `README.md`, `docs/src/content/docs/concepts/retrieval.md`, and ADR 0018.
- Samples, `samples/PROVENANCE.md`, and `make test-e2e`.

### Execute model recommendation

- medium/small — the href builder, the file extensions, the postMessage bodies, the 2000ms remount, the element tests, and the commit subjects are fixed in this plan.

## Test Plan

- Unit test the seek decision: YouTube embed URL gains `enablejsapi=1` and a start; a podcast URL becomes an audio source plus a second count; an unknown video host becomes an external URL with `#t=`.
- Component test with a stubbed media element: `currentTime` is assigned after the metadata event, not before.
- Commands: `make verify` (lint + tests, and the web build once `web/` exists)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] A podcast citation starts audio at the cited second and can be sent there again with play from here.
- [x] A YouTube citation seeks the nocookie player without a remote script tag.
- [x] A direct video file seeks the same way. Any other host opens in a new tab at `#t=`.
- [x] Opening a different source stops the one that was playing. Another citation of the same media seeks without reloading it.
- [x] Tests added or updated for new behavior
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `F04 T30 Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

- Presence check: `Makefile` `verify` target, `lefthook.yml`, `.golangci.yml`.
- `make verify` green on S1–S4, and again before S5 (golangci-lint, `go test`, web `yarn test`, web production build, `go build`).
- `cd web && yarn test` green for `reader-url`, `youtube`, `links`, `MediaElement`, `YouTubePlayer`, `ReaderPanel`, `ChatView`, and `ReadView`.
- `cd web && yarn typecheck` green after each product slice.
- `rg` for `Load video`, `Load audio`, and `load control` in `docs/src/content/docs/concepts/citations.md`: no matches.
- `rg` for `iframe_api` in that page and `web/src`: no matches.
- Reviewer passes for classification, the media element, the YouTube player, and the pane: no blocking findings.
- Close-out `make verify` green on 2026-12-03 (golangci-lint 0 issues, `go test` ok, Vitest 98 passed, web production build, `go build`). Toolchain present: root `Makefile` `verify`, `lefthook.yml` runs `make verify`, `.golangci.yml`.
- Definition of done: acceptance criteria checked. Seek after metadata, the nocookie `postMessage` seek, the direct file, the external `#t=` link, in-place seek, and unmount on a new document id are covered by Vitest. Those behavior tests were written to fail before the production edit. Subjects S1–S5 match the machine check. The diff stays in the Vue playback path and the citations page. No debug output or secrets. No migration and no new server field. The chat SSE protocol and the CSP are unchanged.
- Security: reviewed. A playable `src` must be `https:` or the page origin; other `http:` URLs are **Open video** anchors; `javascript:` renders neither a player nor an anchor. YouTube messages are accepted only from `https://www.youtube-nocookie.com`. Passage text stays Vue text. No shell, eval, or new dependency. The document GET keeps the existing bearer header; this task adds no server route. No irreversible step. Revertible with `git revert`.
- Observability: nothing to observe — playback is a browser element on the web origin T26 already runs, and this task adds no server, daemon, or worker.
- Docs: `docs/src/content/docs/concepts/citations.md` matches the pane (nocookie iframe, `postMessage`, no IFrame API script, `<audio>` and `<video>` after metadata, **Play from here**, **Open video** at `#t=`). README and `FUTURE.md` state no command, flag, route, or default this task made false.

## Files Modified

- `web/src/lib/reader-url.ts`
- `web/src/lib/reader-url.test.ts`
- `web/src/lib/youtube.ts`
- `web/src/lib/youtube.test.ts`
- `web/src/lib/links.ts`
- `web/src/lib/links.test.ts`
- `web/src/components/MediaElement.vue`
- `web/src/components/MediaElement.test.ts`
- `web/src/components/YouTubePlayer.vue`
- `web/src/components/YouTubePlayer.test.ts`
- `web/src/components/ReaderPanel.vue`
- `web/src/components/ReaderPanel.test.ts`
- `web/src/views/ChatView.vue`
- `web/src/views/ChatView.test.ts`
- `web/src/views/ReadView.vue`
- `web/src/views/ReadView.test.ts`
- `docs/src/content/docs/concepts/citations.md`
- `planning/phases/T30-media-playback.md`
- `planning/phases/INDEX.md`
- `planning/phases/T31-search-view.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F04 T30 S1 Record the operating files and phase stubs. | fa068b0 |
| S2 | F04 T30 S2 Classify playback for timed citations. | 3e5fb48 |
| S3 | F04 T30 S3 Seek local media after metadata loads. | 5c2737d |
| S4 | F04 T30 S4 Seek YouTube with a nocookie frame. | bdc4044 |
| S5 | F04 T30 S5 Play a citation from the source pane. | 68b1164 |
| S6 | F04 T30 S6 Record close-out for media playback. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

```text
make dev-up
```

Open `http://127.0.0.1:5173/`. The public samples have no podcast or YouTube document, so a chip from that corpus will not start a player. The proof fixtures add those documents later.

When a document's `media_url` is https audio, a direct video file, or a YouTube watch URL, open `http://127.0.0.1:5173/read/{document_id}?start_ms=12000`. Success: the player sits above the passage and starts at 12 seconds (audio and video after metadata; YouTube in a `youtube-nocookie.com` frame, with no YouTube script tag). **Play from here** returns to that second. A different document id removes the previous player. Another video host shows **Open video** in a new tab at `#t=12`. A `javascript:` media URL shows neither a player nor a link.

## Learnings

- Dialectic: nothing to capture. The session was routine. Graph absent (`graphify-out/graph.json` is missing). Mode A had no debugging trigger. Mode B read `vue.mdc`, `security.mdc`, `docs.mdc`, and `astro.mdc`. Those spokes already forbid a remote script and already name the nocookie frame source. Seek-before-metadata, a second YouTube remount, a foreign `postMessage` origin, and a `javascript:` media URL are refused by Vitest inside `make verify`, so the destination is that gate. No spoke edit. The spokes are under the size limit and were verified in 2026-12. The citations page already matches the pane. README and `FUTURE.md` stated no fact this diff made false. T31's reality note now says the pane plays media through `sourceHref`.

## Reality notes

Checked on 2026-12-03 after T29. The source pane exists. A book, article, or report chip calls `useSourcePane().open` with `readerHref` and stays on `/`. Podcast, video, documentary, and other return null and do not open the pane. The aside is `aria-label="Source"`, `fixed` below `lg` and `lg:static`. `ReaderPanel` is the reader; add players there. Do not add a second pane or Pinia. `/read/:id` is `ReadView` (same panel, no Close). `/search` is still `Shell.vue`. `tributary.dev.yaml` sets `display.full_text: all`. `tributary.example.yaml` stays `quotes_only`.

Checked again on 2026-12-03 while planning T30, at `09a2b39009b50fcfe404bfb9c098eaf83eccfdfe`. `citationPresentation` and `youtubeNocookieEmbed` exist and no Vue file imports them. The embed URL has `start` and not `enablejsapi`. A direct `.mp4` is classified as external. `parseReaderLocation` drops `start_ms`. There is no `<audio>`, `<video>`, or `<iframe>` under `web/src`. CSP on HTML already allows `https://www.youtube-nocookie.com` frames and `https:` media. No podcast or YouTube sample is in `samples/`. The citations page still says **Load video** and **Load audio**.
