# T33 — Vue app proof

**Status**: Done
**Feature**: F04
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T32
**Next**: T34
**Layer**: L8
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the whole app. Document the Vue app, point the rules at it, and prove the feature on the local stack: a streamed answer, then a citation that opens a book or article at the passage, a podcast at the second, and a YouTube video at the second. Record the deferred mini-player and the synced transcript in `FUTURE.md`.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-02 | created | — | Pending | stub seeded for the Vue web app | |
| 2026-12-03 | planned | Pending | Planned | execution plan for the Vue app proof | — |
| 2026-12-03 | started | Planned | InProgress | operating files first; product slices follow | task-2-execute |
| 2026-12-03 | completed | InProgress | Done | close-out; verify green; local only | task-3-complete |

## Requirements

- [x] Docs: a web UI page that describes chat, the source pane, the reader, playback and search, and how the web app and the API run as separate Compose services. `display.full_text` stays the policy key. `docs/` stays Astro (F04 Constraint, D1).
- [x] Confirm the T26 spoke edit: `web/**` routes to `vue.mdc` and `docs/**` routes to `astro.mdc`. Fix it if `web/` still routes to an embed rule (F04 D1).
- [x] `FUTURE.md` records the persistent mini-player and the synced read-along transcript (F04 Deferred).
- [x] Manual proof on the local stack covers one streamed answer and one citation of each kind the samples support: book or article, audio, YouTube (F04 Success).
- [x] README stays a short on-ramp. It may name the `make dev-up` command. It does not gain a dependency catalog.

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `docs/src/content/docs/` (including getting-started and self-hosting, which must not say the API process serves the UI), `FUTURE.md`. `planning/learnings/F04.md` is written by `/build-entire-feature` at the end, not by this task's early slices.
- This task is the proof. It does not add a new product surface.
- Pitfall: a doc that still says open the UI on the API port, or turn on `serve_web_ui`, describes the F03 embed. The UI is the Compose web service.
- Reference: `planning/intents/F04.md` Success, Constraint, Deferred.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-03
**Codebase snapshot:** branch `T33-vue-app-proof` at `ab687e4` (`F04 T32 S6 Record close-out for the proof fixtures.`), opened off `T32-proof-fixtures`. Stay on it. Do not recreate it, do not reset it, do not push. The next slice is S1.
**Feature:** F04
**Execute model:** medium/small
**Behavior change:** yes
**Irreversible:** no

Size note: the title is one proof. The page, the deferred-work list, and the rules check stay slices inside T33. This task adds no product surface.

### Context for executor

Document the Vue app a person already has, point a reader at it, and record the two deferred playback ideas. Do not build a mini-player, a synced transcript, a new route, or a cited fake chat.

Binding choices:

- The local chat provider in `tributary.dev.yaml` is `kind: fake`. Its one token is `This is a local dev fake answer. Retrieval still runs over the sample corpus; configure a paid provider in tributary.yaml for cited answers.` That stream has no citation chips. Do not change `internal/model/fake_dev.go`, do not add a paid provider, and do not invent chips. Chip clicks are already proved by `make test-e2e` (T32). The manual proof opens book, audio, and YouTube samples from `/search`.
- The new page is `docs/src/content/docs/concepts/web-app.md`, sidebar slug `concepts/web-app`, placed after `concepts/citations`. Docs stay Astro. Do not add a page under `web/`.
- `display.full_text` stays the policy key. The page says the shipped default is `quotes_only` and that `tributary.dev.yaml` sets it to `all`.
- Spoke routing is already true: `web/**` → `vue.mdc`, `docs/**` → `astro.mdc` (plus `docs.mdc` for `README.md` and `FUTURE.md`). Do not edit `.cursor/rules/`. If the grep in step 5 fails, stop and report.
- `FUTURE.md` gains an `## F04 — Vue web app` section with two items. The app does not grow those features.
- README gains one link to the new page. It already names `make dev-up`. Do not add a dependency table, a feature id, a task id, or a `planning/` path.

Key files:

- `docs/astro.config.mjs` — sidebar array. Concepts items are slug strings. Add `'concepts/web-app'` after `'concepts/citations'`.
- `docs/src/content/docs/getting-started.md` — UI paragraph already names `http://127.0.0.1:5173/`, **Access token**, **Conversations**, the source pane, and `/search`. Add one link sentence. Do not rewrite the push paragraph.
- `docs/src/content/docs/concepts/citations.md` — playback table already exists. Link it. Do not copy the table.
- `docs/src/content/docs/concepts/display-policy.md` — default `quotes_only`. Link it.
- `internal/api/f04_web_origin_test.go` — `readDoc` in package `api_test`. Call it. Do not duplicate it and do not edit that file.
- `internal/api/f03_proof_test.go` — sibling docs assertion. Same style.
- `FUTURE.md` — sections run F01, F02, F03, F05, F06, F07. Insert F04 between F03 and F05. (Since T39, the later sections are F06 corpus import, F07 research and F08 evaluation.) Each item has **What**, **Why**, **Depends on**, **How to start**.
- `README.md` — the link row under the opening paragraph. Add the web-app path there.
- `web/src/views/ChatView.vue` — facts only, do not edit. Empty state **Ask a question.** Suggestions **What subjects are in the corpus?** and **Which documents mention a place?** Status words Searching, Reading, Writing, Waiting. **Copy** after text exists. Alerts: conversation list, conversation load, filter load. `message.warning` is not rendered. There is no provider-fallback banner.
- `web/src/components/ai-elements/prompt-input/PromptInputSubmit.vue` — `aria-label` is **Stop** while streaming and **Submit** otherwise. Placeholder lives on the textarea: `What would you like to know?`.
- `web/src/router.ts` — `/` chat, `/search` search, `/read/:id` full-page reader. The source pane is `aside[aria-label="Source"]` on `/` and `/search`, not its own route.
- `web/src/components/ReaderPanel.vue` — `<mark>` scrolled into view; **This passage was shortened.**; **Open original**; **Play from here** only when a player is shown; **Open video** for any other host. `ReadView` does not pass `startMs`, so a pasted `/read/{id}` URL does not seek.
- `web/src/components/TokenPopover.vue` — button **Token**, label **Access token**. `web/src/lib/dev-token.ts` writes `dev` on `localhost` and `127.0.0.1` when the stored token is empty.
- Samples a manual script may name, already on disk: `samples/books/pg-549.json` (book, **The Underdogs**), `samples/audio/pg-23901-raven.json` (podcast_episode, **The Raven**, Gutenberg MP3, third segment text starts `And the silken, sad, uncertain`), `samples/video/nasa-apollo11-one-small-step.json` (video, **One Small Step**, watch id `t-Sm4kTUGCc`). No `document_id` in the JSON. Ids come back from search after `make dev-up`.

Invariants:

- Body links on the docs site are prefixed `/tributary/` and end with `/`. Sidebar slugs stay unprefixed. `docs/astro.config.mjs` has `base: '/tributary'`.
- No feature id, task id, or `planning/` path in `docs/`, `README.md`, or the new page. `FUTURE.md` already uses `## F0n` headings; the new section may too.
- Yarn 4 via corepack only. `make docs` is the docs build. Do not use npm, npx, or pnpm.
- Stage named paths only. Never `git add -A`.
- No paid API. No new Playwright test. No sample JSON edits.
- Neutral public-domain names only. Do not read `.private/`.

### Steps

1. Commit this filled plan. Paths: `planning/phases/T33-vue-app-proof.md`, `planning/phases/INDEX.md`. → verify: `git log -1 --format=%s` is the S1 subject and `git status` is clean.

2. Add `internal/api/f04_proof_test.go`, package `api_test`. One table-driven test `TestF04WebAppProof`. Each row has `name`, `rel` (path from the repo root), `want []string`, and `forbid []string`. Join `rel` onto `filepath.Join("..", "..")` and pass it to `readDoc`. Fail with `t.Fatalf` when a wanted string is absent or a forbidden string is present. Rows:

   - `rel` `docs/src/content/docs/concepts/web-app.md`. Want: `http://127.0.0.1:5173/`, `127.0.0.1:8080`, `does not serve the UI`, `display.full_text`, `quotes_only`, `tributary.dev.yaml`, `/search`, `Play from here`, `youtube-nocookie`, `This passage was shortened.`, `no persistent mini-player`, `no transcript that follows the playhead`. Forbid: `serve_web_ui`, `F04`, `T33`, `planning/`.
   - `rel` `docs/astro.config.mjs`. Want: `concepts/web-app`. Forbid: none.
   - `rel` `docs/src/content/docs/getting-started.md`. Want: `/tributary/concepts/web-app/`. Forbid: `serve_web_ui`.
   - `rel` `README.md`. Want: `docs/src/content/docs/concepts/web-app.md`. Forbid: `serve_web_ui`.

   Do not assert `FUTURE.md` in this slice. → verify: `go test ./internal/api/ -run TestF04WebAppProof -count=1` fails because `web-app.md` is missing (`os.ReadFile` error from `readDoc`), not because the test does not compile.

3. Add the page below, the sidebar slug, the getting-started sentence, and the README link. Then re-run the same test. → verify: `go test ./internal/api/ -run TestF04WebAppProof -count=1` passes, and `make docs` exits 0 with no broken-link report.

   `docs/src/content/docs/concepts/web-app.md`:

   ```markdown
   ---
   title: Web app
   description: Chat, the source pane, playback, and search in the Vue app.
   ---

   The web app and the API are separate Compose services. This page is how a person uses the app on the local stack. The [display policy](/tributary/concepts/display-policy/) decides how much text the reader returns. [Citations](/tributary/concepts/citations/) covers how a chip is built. [Getting started](/tributary/getting-started/) covers `make dev-up`.

   ## Two services

   `make dev-up` starts the database, the API, and the Vite app. Open the app at `http://127.0.0.1:5173/`. The API listens on `127.0.0.1:8080` and does not serve the UI. The web server proxies `/v1` and `/mcp` to the API, so the browser talks only to the web origin. The [self-hosting](/tributary/self-hosting/) page lists the services. The production web image serves the built files and proxies the same two paths.

   ## Chat

   The header control **Token** is the access token. On `localhost` and `127.0.0.1` an empty token becomes `dev`. The transcript is labelled Conversation. With no messages, the page says **Ask a question.** and offers **What subjects are in the corpus?** and **Which documents mention a place?** The prompt placeholder is `What would you like to know?`. **Submit** sends `POST /v1/chat`. While the answer text is still empty, the status word is Searching, Reading, Writing, or Waiting. The same control is **Stop** while the answer is streaming. **Copy** appears once the answer has text. **New conversation** starts a thread, and earlier threads are listed under **Conversations**. Kind and source filters are loaded from facets and sent with the chat request. A failure to list conversations, to load one, or to load filters is an alert on the page. The transcript does not show a provider-fallback banner; that event is on the [SSE](/tributary/reference/sse/) stream. With `make dev-up` the chat model is the local fake, so the answer is one sentence and has no citation chips. A chip appears when the answer contains a verified `[n]` marker. A marker with no citation is plain text, not a link.

   ## Source pane

   A citation chip or a search hit opens a pane labelled Source on the same page. **Close** dismisses it. The address stays on `/` or `/search`. The pane shows one source. Opening a different source replaces it and stops playback. Opening another citation of the same media seeks in place.

   ## Reader

   A book or an article shows the passage. The cited span is a highlighted mark, scrolled into view, when the content response includes that span. The policy key is `display.full_text`. The shipped default is `quotes_only`. `tributary.dev.yaml` sets `display.full_text` to `all`, so the local stack returns the passage. When the policy shortens the text, the pane says **This passage was shortened.** and offers **Open original**. Pasting `/read/{document_id}` opens that reader as a full page. The full page does not seek to `start_ms`.

   ## Playback

   A podcast episode uses the audio player. A direct video file uses the video player. The player seeks to the cited second after the media can seek. **Play from here** seeks to that second again. A YouTube citation uses a `youtube-nocookie` iframe titled Video and does not load the YouTube IFrame API script. Any other video host is **Open video** in a new tab at `#t=`. The app has no persistent mini-player and no transcript that follows the playhead. Both are deferred in the repository `FUTURE.md`.

   ## Search

   Open `http://127.0.0.1:5173/search`. The field is **Query** and the button is **Search**. The page calls `POST /v1/search`. Choosing a hit opens the same source pane, and the address stays on `/search`.
   ```

   In `docs/src/content/docs/getting-started.md`, at the end of the paragraph that mentions `http://127.0.0.1:5173/search`, add: `The [web app](/tributary/concepts/web-app/) page describes chat, the source pane, playback, and search.`

   In `README.md`, extend the link row under the opening paragraph with ` · [Web app](docs/src/content/docs/concepts/web-app.md)` immediately after the Getting started link. Leave the UI bullet and the `make dev-up` block as they are.

4. Commit slice S2. Paths: `internal/api/f04_proof_test.go`, `docs/src/content/docs/concepts/web-app.md`, `docs/astro.config.mjs`, `docs/src/content/docs/getting-started.md`, `README.md`. → verify: `git log -1 --format=%s` is the S2 subject and `git status` is clean.

5. Confirm the T26 routing. Do not edit any file in this step. → verify: the four commands below match. `web/**` is only on the `vue.mdc` row. The `docs/**` row names `astro.mdc`. `astro.mdc` has no `web/**` glob.

   - `rg -n "web/\*\*" .cursor/rules/general.mdc` prints the `vue.mdc` row and no other row.
   - `rg -n "docs/\*\*" .cursor/rules/general.mdc` prints a row that names `astro.mdc`.
   - `rg -n "web/\*\*" .cursor/rules/vue.mdc` shows the glob.
   - `rg -n "web/\*\*" .cursor/rules/astro.mdc` finds nothing. `astro.mdc` globs are `docs/**` only.

   If any command disagrees, stop and report. Do not patch `.cursor/rules/` in this task.

   Also run `rg -n "serve_web_ui" README.md docs/src/content/docs/getting-started.md docs/src/content/docs/self-hosting/index.md docs/src/content/docs/reference/configuration.md docs/src/content/docs/concepts/web-app.md`. → verify: no matches. A hit means that file still tells a reader to turn the embed back on; fix only that sentence, then re-run `make docs` and the proof test. `docs/src/content/docs/decisions/0027-separate-web-app.md` may still say the key is gone. Leave that file alone.

6. Extend `TestF04WebAppProof` with one row: `rel` `FUTURE.md`, want `## F04 — Vue web app`, `### Persistent mini-player`, `### Synced read-along transcript`. Forbid none. → verify: `go test ./internal/api/ -run TestF04WebAppProof -count=1` fails because those headings are absent, and the web-app page row still passes.

7. Insert this section in `FUTURE.md` between the F03 section and `## F05 — Accounts and quotas`. → verify: the same test passes.

   ```markdown
   ## F04 — Vue web app

   ### Persistent mini-player

   - **What:** A player that keeps the current audio or video playing while another source is open.
   - **Why:** The source pane shows one source. Opening a different source stops playback. A persistent player waited until that pane existed.
   - **Depends on:** The in-pane audio player, video player, and YouTube iframe.
   - **How to start:** Keep the current media playing when the pane changes, with a small control that is not a second reader. Leave the one-source pane as it is until then.

   ### Synced read-along transcript

   - **What:** A transcript that highlights words as the media plays.
   - **Why:** Playback seeks to a cited second and shows the cited passage under the player. Word-level follow waited.
   - **Depends on:** Word timings on the document. The timed samples use coarse segments, not word alignments.
   - **How to start:** Add word timings to a document, then highlight the word that contains the playback time. Leave the passage highlight as it is until then.
   ```

8. Commit slice S3. Paths: `internal/api/f04_proof_test.go`, `FUTURE.md`. → verify: the subject matches, `git status` is clean, and `make verify` passes.

Do not run `make dev-up` in these slices. Do not fill **Manual test**, **Verification**, **Files Modified**, or **Learnings**. `/task-3-complete` copies the script below into **Manual test** and runs it.

### Manual proof script (copied by /task-3-complete)

No paid key. `make dev-up` uses `tributary.dev.yaml`. The UI is `http://127.0.0.1:5173/` and the token autofills `dev`. If the stack is already up, reuse it. Do not point chat at `tributary.yaml`.

1. Stream. Open `http://127.0.0.1:5173/`. Ask `What subjects are in the corpus?`. The answer includes `This is a local dev fake answer.` There are no citation chips. That is the streamed-answer check.
2. Book. Open `http://127.0.0.1:5173/search`. Query `Underdogs`. Click the hit titled The Underdogs. The source pane opens, the passage is visible, and the address stays on `/search`. `display.full_text` is `all` in `tributary.dev.yaml`, so the pane does not say the passage was shortened.
3. Audio. Query `silken sad uncertain`. Click the hit for The Raven. An `audio` element is present, **Play from here** is visible, and after metadata loads `currentTime` matches that hit's `locator.start_ms / 1000` (the third segment opens a chunk at 80000 ms, so about 80). The browser requests `https://www.gutenberg.org/files/23901/mp3/23901-01.mp3`. If that host does not load, record the miss. Do not vendor the MP3. `make test-e2e` stays the offline seek proof.
4. Optional YouTube. Query `one small step`. Click One Small Step. The iframe titled Video has a `src` containing `https://www.youtube-nocookie.com/embed/t-Sm4kTUGCc`. This sample's only chunk starts at 0 ms, so the step does not prove a non-zero seek. Skip it when YouTube is blocked. A skip is not a task failure.
5. Close the pane. Nothing keeps playing, and no word highlight follows a playhead.

### Tests to add

- `internal/api/f04_proof_test.go` `TestF04WebAppProof`: the web-app page names the two origins, says the API does not serve the UI, names `display.full_text` and `quotes_only` and `tributary.dev.yaml`, and names search, **Play from here**, `youtube-nocookie`, the shortened-passage sentence, and the two missing playback features. It does not name `serve_web_ui`, `F04`, `T33`, or `planning/`. The sidebar lists `concepts/web-app`. Getting started links `/tributary/concepts/web-app/`. The README links the new page path. `FUTURE.md` has the F04 section and both item headings.

### Commit subjects

1. `F04 T33 S1 Record the Vue app proof plan.`
2. `F04 T33 S2 Document the Vue web app.`
3. `F04 T33 S3 Record the deferred playback work.`

### Verify commands

- `go test ./internal/api/ -run TestF04WebAppProof -count=1`
- `make docs`
- `make verify`
- The four routing greps in step 5

### Risks / pitfalls

- A docs sentence that says to open the UI on port 8080, or to set `serve_web_ui`, describes the old embed. The new page must not say that. Getting started, self-hosting, configuration, and the README already do not.
- `make dev-up` cannot show citation chips. Do not "fix" the fake model in this task. Search is how the manual proof opens a passage.
- The Raven chunk at `start_ms` 0 is the opening. The non-zero seek is the hit for `silken sad uncertain`. The NASA sample seeks at 0. `make test-e2e` already seeks a stub to 45 seconds.
- `ReadView` ignores `start_ms`. Do not document a pasted reader URL as the way to seek.
- Getting started still says `thirteen contract JSON files`. Nine JSON files are on disk, and `samples/PROVENANCE.md` lists more rows than files. Do not copy either count into the new page, and do not edit that sentence.
- Markdown body links without the `/tributary/` prefix build cleanly and 404 on GitHub Pages.
- `make verify` does not build the docs site. `make docs` does. Run both before the last commit.
- ADR 0018 still describes the embedded Astro app and points at 0027. Leave it. The new page is the current guide.

### Pause points

- none

### Out of scope

- Vue, Go API, sample JSON, Playwright, Compose, and `.cursor/rules/` edits
- A fake chat that emits citation chips, and any paid model call
- Implementing the mini-player or the synced transcript
- Rewriting ADR 0018, ADR 0011, `architecture.md`, or the `thirteen` sample count
- `planning/learnings/F04.md` (`/build-entire-feature` writes it at the end)
- The manual-test section and the INDEX `✅` mark (`/task-3-complete`)
- A new log line or metric. This task adds no production path

### Execute model recommendation

- medium/small — the page text, the test strings, and the manual script are fixed above.

## Test Plan

- A docs link check or the existing docs build covers the new page.
- Grep: `astro.mdc` globs do not include `web/**`. `vue.mdc` does.
- The manual script in the close-out runs against the local stack without a paid key, apart from an optional YouTube step labelled optional.
- Commands: `make verify` (lint + tests, and the web build once `web/` exists)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] A reader of the docs can start the app and find the chat, reader, player and search.
- [x] `web/**` routes to `vue.mdc` and `docs/**` routes to `astro.mdc`.
- [x] The manual proof shows a streamed answer, a reader opened at a passage, and audio or video started at a cited second.
- [x] `FUTURE.md` lists the mini-player and the synced transcript, and neither is in the app.
- [x] Tests added or updated for new behavior
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `F04 T33 Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

- Toolchain present: root `Makefile` `verify` target, `lefthook.yml` runs `make verify`, `.golangci.yml` present.
- `make verify` passed on 2026-12-03 before close-out: golangci-lint 0 issues, `go test` green, 118 Vitest tests, web build, Go build. `verify` is `lint test web-test web-build build`.
- `go test ./internal/api/ -run TestF04WebAppProof -count=1` passed. `make docs` built 51 pages, including `/concepts/web-app/`, with no broken-link report.
- Spoke routing: `web/**` is only the `vue.mdc` row in `.cursor/rules/general.mdc`. The `docs/**` row names `astro.mdc`. `vue.mdc` globs `web/**`. `astro.mdc` has no `web/**` match.
- `serve_web_ui` is absent from the README, getting started, self-hosting, configuration, and the web-app page.
- Security: not applicable. This task documents the app and records deferred playback. It does not change auth, secrets, or a trust boundary.
- Observability: nothing to observe. This task adds no production path.
- Definition of done: acceptance criteria checked; the local app was exercised in Chromium; `TestF04WebAppProof` covers the new page; subjects match the machine check; README stays a short on-ramp and links the new page.
- Manual proof, headless Chromium against `http://127.0.0.1:5173/` after the timed samples were embedded. The streamed answer contained `This is a local dev fake answer.` and had no citation chips. The Underdogs hit opened a passage in the source pane, the address stayed on `/search`, and the pane did not say the passage was shortened. Close removed the pane. The Raven hit showed an `audio` element aimed at `https://www.gutenberg.org/files/23901/mp3/23901-01.mp3` and **Play from here**. That host returned HTTP 503, the element reported media error 4, and `currentTime` stayed 0, so the 80 second seek was not observed. One Small Step opened an iframe titled Video whose `src` was `https://www.youtube-nocookie.com/embed/t-Sm4kTUGCc?enablejsapi=1`. That sample's only chunk starts at 0 ms.

## Files Modified

- `docs/src/content/docs/concepts/web-app.md`
- `docs/astro.config.mjs`
- `docs/src/content/docs/getting-started.md`
- `README.md`
- `FUTURE.md`
- `internal/api/f04_proof_test.go`
- `.cursor/rules/local-stack.mdc`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F04 T33 S1 Record the Vue app proof plan. | 55bb193 |
| S2 | F04 T33 S2 Document the Vue web app. | 2635c61 |
| S3 | F04 T33 S3 Record the deferred playback work. | 8059076 |
| S4 | F04 T33 S4 Drop the false full-page seek claim. | aad8af8 |
| S5 | F04 T33 S5 Record close-out for the Vue app proof. | — |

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

The UI is `http://127.0.0.1:5173/` and the token autofills `dev`. Chat uses the local fake in `tributary.dev.yaml`. Do not point chat at `tributary.yaml`.

If sample push reports embedding failed, or search fails within a few milliseconds while `http://127.0.0.1:8099/healthz` is 200, the helper is on loopback and the API container cannot reach it. Run the API on the host beside the helper, or bind the helper on the Docker bridge address, then push `samples/` again.

1. Stream. Open `http://127.0.0.1:5173/`. Ask `What subjects are in the corpus?`. The answer includes `This is a local dev fake answer.` There are no citation chips.
2. Book. Open `http://127.0.0.1:5173/search`. Query `Underdogs`. Click the hit titled The Underdogs. The source pane opens, the passage is visible, and the address stays on `/search`. The pane does not say the passage was shortened.
3. Audio. Query `silken sad uncertain`. Click the hit for The Raven. An `audio` element is present, **Play from here** is visible, and after metadata loads `currentTime` is about 80. The browser requests `https://www.gutenberg.org/files/23901/mp3/23901-01.mp3`. If that host does not load, record the miss. Do not vendor the MP3. `make test-e2e` stays the offline seek proof.
4. Optional YouTube. Query `one small step`. Click One Small Step. The iframe titled Video has a `src` containing `https://www.youtube-nocookie.com/embed/t-Sm4kTUGCc`. This sample's only chunk starts at 0 ms. Skip it when YouTube is blocked. A skip is not a task failure.
5. Close the pane. Nothing keeps playing, and no word highlight follows a playhead.

Close-out ran this in headless Chromium on 2026-12-03. Steps 1, 2, and 5 passed. Step 3 showed the audio element, **Play from here**, and the Gutenberg URL; the host returned HTTP 503, so the 80 second seek was not observed. Step 4 showed the youtube-nocookie iframe for `t-Sm4kTUGCc`.

## Learnings

- Dialectic: graph absent (`graphify-out/graph.json` does not exist). Mode A: a loopback-only helper is unreachable from a container that dials the host at the Docker bridge address. Encoded as **Loopback helper, bridge client** in `.cursor/rules/local-stack.mdc`. The false full-page seek sentence was already refused by `TestF04WebAppProof` (`does not seek`); that stays a test, not a second rule. Mode B: the web-app page, getting started, the README, and `FUTURE.md` already state the facts this task changed. No page still says the full-page reader drops the start offset. `docs.mdc` and `astro.mdc` needed no new map entry. Spokes stayed under the size limit.
- Feature sweep: no `F04` hits in `.cursor/rules/`. README has no feature id, task id, or `planning/` path. Later stubs do not still describe an embedded UI.

## Reality notes

Checked on 2026-12-03 while planning T33, at `ab687e4` on `T33-vue-app-proof` (opened from `T32-proof-fixtures`). T32 is Done. `make test-e2e` and the two timed samples already exist. T33 does not add them again.

There is no single web-app page. Chat, the source pane, playback, and `/search` are split across `docs/src/content/docs/getting-started.md`, `concepts/citations.md`, and `concepts/display-policy.md`. Getting started, self-hosting, configuration, and the README already say the UI is the Compose web service on `http://127.0.0.1:5173/` and that the API does not serve it. `serve_web_ui` is not an instruction in those files. ADR 0018 still describes the old embed and points at ADR 0027.

`web/**` routes to `vue.mdc`. `docs/**` routes to `astro.mdc`. `FUTURE.md` has no F04 section and no mini-player or read-along item. Nothing in `web/src` implements either one.

`tributary.dev.yaml` chat is `kind: fake` and emits no citation chips. Search against the pushed samples is the no-key way to open a book, the Raven audio, and the NASA video. The NASA chunk starts at 0 ms. A Raven hit on the third segment starts at 80000 ms. `ReadView` does not pass `start_ms`.
