# T31 — Search view

**Status**: Done
**Feature**: F04
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T30
**Next**: T32
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: search → open a hit. `/search` takes a query and the same kind and source filters, calls `POST /v1/search`, and lists hits. Choosing a hit opens it in the source pane from T29 and T30, at the hit's passage or timestamp.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-02 | created | — | Pending | stub seeded for the Vue web app | |
| 2026-12-03 | planned | Pending | Planned | execution plan for the search view | — |
| 2026-12-03 | started | Planned | InProgress | operating files first; product slices follow | task-2-execute |
| 2026-12-03 | completed | InProgress | Done | close-out; verify green; local only | task-3-complete |

## Requirements

- [x] A `/search` route with a labelled query field, kind and source filters fed by `/v1/facets`, and visible empty, loading and error states (F04 D16, Quality bar).
- [x] Results come from `POST /v1/search` and show title, kind, source and the returned snippet (F04 D16).
- [x] Activating a hit opens the source pane with the same reader or player rules as a chat citation, using the hit's document id, chunk id, locator and deep link (F04 D7, D16).
- [x] The search request sends only the filters the user set (F04 D16).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `SearchView.vue`, a small mapper from a search hit to the source-pane input the reader and players already accept.
- Do not add a search endpoint. `POST /v1/search` and `GET /v1/facets` already exist.
- Pitfall: search hits and chat citations use different JSON shapes. Map them in one function so the pane does not grow a second code path.
- Reference: `planning/intents/F04.md` D16, D7.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-03
**Codebase snapshot:** branch `T31-search-view` at `71802d83d3173d8f7e90bc6b1f20a9fd9f983b65` (`F04 T30 S6 Record close-out for media playback.`), opened off `T30-media-playback`. Stay on it. Do not recreate it, do not reset it, do not push. The next slice is S1.
**Feature:** F04
**Execute model:** medium/small
**Behavior change:** yes
**Irreversible:** no

Size check passed: the title is one capability, the behavior requirements are four bullets, and the work is the search page. Two slices below. Do not open a second task.

### Context for executor

`/search` is a query form. Kind and source filters come from `GET /v1/facets`. Submit calls `POST /v1/search` and lists title, kind, source, and snippet. Choosing a hit stays on `/search` and opens the source pane T29 and T30 already built, at that hit's passage or timestamp. Empty results and a failed request are both visible, and they are different.

The pane already accepts one string from `useSourcePane().open`. Chat builds that string with `sourceHref`. A search hit is a different JSON object (`snippet`, not `quote`). Map the hit to `CitationPayload`, then call `sourceHref`. `ReaderPanel` stays the only passage and player view.

Binding choices (later tasks copy only what they must obey):

- `POST /v1/search` with a JSON body. The body always has `q`. It includes `kinds` only when the user has selected at least one kind, and `sources` only when the user has selected at least one source. It omits `limit`, `topics`, `document_ids`, `language`, `provider`, `published_after`, and `published_before`. An empty array is omitted, so those keys are absent. `GET /v1/search` is unused. Unknown JSON keys are rejected by the server (`DisallowUnknownFields`).
- `hitToCitation` copies `snippet` to `quote`, sets `n` to `1`, and copies `chunk_id`, `document_id`, `title`, `kind`, `source`, `published_at`, and `deep_link`. Its `locator` copies `section_path`, `char_start`, `char_end`, `start_ms`, and `end_ms` when present. It drops `locator.document_id`, `authors`, `score`, and `rank_sources`.
- The page opens with `useSourcePane().open(sourceHref(hitToCitation(hit)))` when that href is non-null. `readerHref` stays null for `podcast_episode`, `video`, and `documentary`. `sourceHref` still returns `/read/{document_id}` with `start_ms` for those kinds. `deep_link` stays off that path. Kind `other`, a missing kind, or a `document_id` that is missing or not an integer greater than 0 does not open the pane. The hit still appears in the list.
- The source aside is the same markup `ChatView.vue` already uses: `aria-label="Source"`, classes `fixed inset-0 z-40 flex min-h-0 flex-col overflow-y-auto bg-background lg:static lg:inset-auto lg:z-auto lg:w-96 lg:shrink-0 lg:border-l`, a `Close` button, and `ReaderPanel` with `documentId`, `chunkId`, `sectionPath`, `charStart`, `charEnd`, and `startMs`. There is no conversations column on `/search`.
- T32 adds the timed sample and Playwright. This task adds neither.

Key files:

- Edit: `web/src/lib/api.ts`, `web/src/router.ts`, `docs/src/content/docs/getting-started.md`, `docs/src/content/docs/concepts/citations.md`.
- New: `web/src/lib/postSearch.test.ts`, `web/src/lib/search-hit.ts`, `web/src/lib/search-hit.test.ts`, `web/src/views/SearchView.vue`, `web/src/views/SearchView.test.ts`.
- Delete after `/search` no longer imports it: `web/src/views/Shell.vue`. Nothing else imports that file. `web/server/static.test.ts` still expects `classify('/search')` to be `index`. Leave that test unchanged.
- Leave unchanged: `web/src/composables/useSourcePane.ts`, `web/src/lib/reader-url.ts`, `web/src/lib/links.ts`, `web/src/components/ReaderPanel.vue`, `web/src/components/ChatFilters.vue`, `web/src/views/ChatView.vue`, `web/src/App.vue`, `internal/api/**`, `openapi/**`, `samples/**`, `web/server/spa-policy.mjs`, `README.md`, `FUTURE.md`, `.cursor/rules/**`.
- Spokes already read this session: `vue.mdc`, `security.mdc`, `docs.mdc`, `private-material.mdc`. No new dependency, so do not edit `vue.mdc`.

Existing helpers, used as they are:

- `listFacets` in `web/src/lib/api.ts` is `GET /v1/facets` with `authHeaders()`. The response fields are `topics`, `sources` (`id`, `name`, `count`), `kinds` (`kind`, `count`), `dates`, and `counts`. The page keeps `kinds` and `sources` only.
- `ChatFilters.vue` renders kind buttons and source buttons (`aria-pressed` `"true"` or `"false"`). A blank source name falls back to `source.id`. It emits `toggleKind` and `toggleSource`. The selected values are the kind string and the source `id`.
- `ChatView.vue` `loadFacets` sets `filtersError` to `Could not load filters` and, while that string is set, skips `ChatFilters`. Copy that pair.
- `sourceHref` and `readerHref` in `web/src/lib/reader-url.ts`. `CitationPayload` and `CitationLocator` in `web/src/lib/api.ts`. `readAPIError` is private to `api.ts`; `postSearch` lives in that file so it can use it.
- `useSourcePane()` is a module singleton. `SearchView.test.ts` calls `close()` in `afterEach`, the same way `web/src/views/ChatView.test.ts` does.
- Auth is `sessionStorage` key `tributary.auth_token` via `authHeaders()`. `TokenPopover` still autofills `dev` on localhost. Tests call `setToken('dev')`.

Wire shapes the tests must use:

- Search JSON is snake_case. A hit has `chunk_id`, `document_id`, `title`, `kind`, `source`, `authors`, `published_at`, `snippet`, `locator`, `deep_link`, `score`, and `rank_sources` (`bm25`, `vector`, `rerank`, each `null` or `{ "rank", "score" }`). `locator` has `document_id` and may omit `section_path`, `start_ms`, `end_ms`, `char_start`, and `char_end`. The response is `{ "results", "warnings", "meta": { "took_ms", "reranked" } }`. An empty match is HTTP 200 with `"results": []`. A failure is `{ "error", "message" }` and is not that empty list.
- `POST` requires `Content-Type: application/json` and `Authorization: Bearer <token>` when a token is stored. A blank `q` is 400 `empty_query` / `query is empty`.

Invariants:

- Yarn 4 via corepack. From `web/`: `yarn` and `yarn test` only. Never npm, npx, or pnpm.
- Pins stay. Do not install Pinia or TypeScript 7.
- Titles, kinds, sources, and snippets are Vue text. Do not use `v-html`.
- Tests stub `fetch`. No paid API and no live search.
- Client fetches stay relative `/v1`. Do not read `TRIBUTARY_API_ORIGIN` in the page.
- Lefthook runs `make verify` on commit. Do not commit while a new test is still red. Stage named paths only. Never `git add -A`.
- Neutral fixtures only: title `River Notes`, source id `pg-1`, host `example.com` or `cdn.example.com`. Do not name the operator's corpus.

### Steps

Work the slices in order. Each slice ends with its commit, and that commit must pass `make verify`.

#### S1 — Search client and the hit mapper

1. Add the failing tests and the stubs that let them compile.

   In `web/src/lib/api.ts`, export `postSearch` that accepts `{ q: string; kinds?: string[]; sources?: string[] }` and throws `new Error('not implemented')`. Export a `SearchHit` type and a `SearchResponse` type with the wire fields listed above so the test can name them. Leave `hitToCitation` out of this file.

   In `web/src/lib/search-hit.ts`, export `hitToCitation` that returns `{ n: 0, quote: '' }`.

   `web/src/lib/postSearch.test.ts` follows `web/src/lib/postChat.test.ts`: a `sessionStorage` map, `setToken('dev')`, `vi.stubGlobal('fetch', ...)`, `vi.unstubAllGlobals()` in `afterEach`. The mock returns HTTP 200 JSON `{ "results": [], "warnings": [], "meta": { "took_ms": 0, "reranked": false } }` unless a case overrides it.

   - `postSearch({ q: 'pigeons', kinds: ['book'], sources: ['pg-1'] })` fetches `POST /v1/search`. `Authorization` is `Bearer dev`. `Content-Type` is `application/json`. The parsed body equals `{ q: 'pigeons', kinds: ['book'], sources: ['pg-1'] }`.
   - `postSearch({ q: 'pigeons', kinds: ['book'] })` sends `{ q: 'pigeons', kinds: ['book'] }` and the body has no `sources` key.
   - `postSearch({ q: 'pigeons', sources: ['pg-1'] })` sends `{ q: 'pigeons', sources: ['pg-1'] }` and the body has no `kinds` key.
   - `postSearch({ q: 'pigeons' })`, `postSearch({ q: 'pigeons', kinds: [], sources: [] })` each send a body that equals `{ q: 'pigeons' }`.
   - HTTP 400 `{ "error": "empty_query", "message": "query is empty" }` rejects with `APIError` whose `status` is `400`, `code` is `empty_query`, and `message` is `query is empty`.

   `web/src/lib/search-hit.test.ts` has no jsdom pragma. Build one `SearchHit` and the `CitationPayload` it must equal.

   Book hit: `chunk_id` 9, `document_id` 42, `title` `River Notes`, `kind` `book`, `source` `pg-1`, `authors` `[]`, `published_at` `1912-01-01T00:00:00Z`, `snippet` `alpha beta`, `locator` `{ document_id: 42, section_path: ['Part I', 'Chapter 2'], char_start: 1, char_end: 5, start_ms: 12000, end_ms: 15000 }`, `deep_link` `https://example.com/river#:~:text=alpha`, `score` 1, `rank_sources` all null. `hitToCitation` equals `{ n: 1, quote: 'alpha beta', chunk_id: 9, document_id: 42, title: 'River Notes', source: 'pg-1', published_at: '1912-01-01T00:00:00Z', kind: 'book', locator: { section_path: ['Part I', 'Chapter 2'], char_start: 1, char_end: 5, start_ms: 12000, end_ms: 15000 }, deep_link: 'https://example.com/river#:~:text=alpha' }`. `sourceHref` of that result equals `sourceHref` of that citation object. `readerHref` of the result equals that same string. The string starts with `/read/42`, contains `start_ms=12000`, and does not contain `example.com`.

   The same hit with `kind: 'podcast_episode'` and `deep_link: 'https://cdn.example.com/ep.mp3#t=12'`: `readerHref` is `null`, `sourceHref` equals `sourceHref` of the matching citation, contains `start_ms=12000`, and does not contain `cdn.example.com`.

   The same hit with `kind: 'other'`: `sourceHref(hitToCitation(hit))` is `null`.

   A hit whose locator is only `{ document_id: 42 }` maps to a citation with `locator` undefined.

   → verify: `cd web && yarn test src/lib/postSearch.test.ts src/lib/search-hit.test.ts` fails because `postSearch` throws `not implemented` and `hitToCitation` returns `{ n: 0, quote: '' }`. It must not fail because an export is missing.

2. Implement `postSearch` and `hitToCitation`.

   `postSearch` builds `{ q }` and adds `kinds` or `sources` only when that array has length greater than 0. It `fetch`es `POST /v1/search` with `authHeaders({ 'Content-Type': 'application/json' })` and `JSON.stringify` of that object. A non-OK response throws `readAPIError`. An OK response is returned as `SearchResponse`.

   `hitToCitation` returns the citation shape in step 1. Copy a locator field only when it is present on the hit. When none of `section_path`, `char_start`, `char_end`, `start_ms`, or `end_ms` are present, omit `locator`.

   → verify: `cd web && yarn test src/lib/postSearch.test.ts src/lib/search-hit.test.ts` passes, and `cd web && yarn typecheck` passes.

3. Commit S1 with the subject below. Stage `web/src/lib/api.ts`, `web/src/lib/postSearch.test.ts`, `web/src/lib/search-hit.ts`, and `web/src/lib/search-hit.test.ts`. → verify: `make verify` is green.

#### S2 — Search page

4. Point `/search` at a stub and write the failing view test.

   Add `web/src/views/SearchView.vue` whose template is an empty `<main>`. In `web/src/router.ts`, route `/search` to `SearchView` and delete the `Shell` import. Delete `web/src/views/Shell.vue`.

   `web/src/views/SearchView.test.ts` starts with `// @vitest-environment jsdom`. Mount `App` with the real router the way `ChatView.test.ts` does: stub `ResizeObserver`, `router.push({ path: '/search' })`, `router.isReady()`, `mount(App, { global: { plugins: [router] } })`, then `flushPromises`. `afterEach` calls `useSourcePane().close()` and unmounts. Stub `sessionStorage` and call `setToken('dev')` before each mount.

   Facet JSON, reused by every case that needs filters:

   ```json
   {
     "topics": [],
     "sources": [{ "id": "pg-1", "name": "Public Domain Shelf", "count": 1 }],
     "kinds": [{ "kind": "book", "count": 1 }],
     "dates": [],
     "counts": { "documents": 1 }
   }
   ```

   Document and content JSON match the book case in `ChatView.test.ts`: document `id` 42, title `River Notes`, `canonical_url` `https://example.com/river`, `media_url` `""` for the book and `https://cdn.example.com/ep.mp3` for the podcast; content `text` `alpha beta gamma`, `truncated` false, `section` `["Part I"]`.

   One book hit inside `"results"`, with `"warnings": []` and `"meta": { "took_ms": 1, "reranked": false }`: `chunk_id` 9, `document_id` 42, `title` `River Notes`, `kind` `book`, `source` `pg-1`, `authors` `[]`, `published_at` `1912-01-01T00:00:00Z`, `snippet` `alpha beta`, `locator` `{ "document_id": 42, "section_path": ["Part I"], "char_start": 6, "char_end": 10 }`, `deep_link` `https://example.com/original`, `score` 1, `rank_sources` all null. The podcast hit is that object with `kind` `podcast_episode`, `locator.start_ms` 12000, and `deep_link` `https://cdn.example.com/ep.mp3#t=12`.

   Cases:

   - After mount, a `label` whose text is `Query` has `for="search-query"`, and `#search-query` exists. A submit button reads `Search`. The kind group is `aria-label="Kind"` and the source group is `aria-label="Source"`. The page text does not contain `No results.`
   - Set the query to `pigeons`, click the `book` button and the `Public Domain Shelf` button, submit the form. The `POST /v1/search` body equals `{ q: 'pigeons', kinds: ['book'], sources: ['pg-1'] }`. A result button's text contains `River Notes`, `book`, `pg-1`, and `alpha beta`.
   - Submit `pigeons` with no filter clicks. The body equals `{ q: 'pigeons' }`.
   - `results: []` shows `No results.` and no button whose text contains `River Notes`. The page has no search `role="alert"`.
   - Search HTTP 500 `{ "error": "internal", "message": "internal error" }` shows a `role="alert"` whose text is `internal error` and does not show `No results.`
   - Submit a blank query. No fetch URL is `/v1/search`. A `role="alert"` reads `Enter a query.`
   - Facets HTTP 500 shows `Could not load filters`. Submitting `pigeons` still sends `{ q: 'pigeons' }`.
   - Hold the search `fetch` unresolved, submit `pigeons`, and the page text contains `Searching` and does not contain `No results.` Resolve with `results: []`. `Searching` is gone and `No results.` is present.
   - Book hit: click the result button. `router.currentRoute.value.path` is `/search`. A `mark` text is `beta`. `aside[aria-label="Source"]` has classes `fixed` and `lg:static`. `Close` removes that aside.
   - Podcast hit: the same click keeps path `/search`, the `<audio>` `src` is `https://cdn.example.com/ep.mp3`, and a button reads `Play from here`.
   - A hit with `kind` `other` is still listed. Clicking it leaves `aside[aria-label="Source"]` absent.

   → verify: `cd web && yarn test src/views/SearchView.test.ts` fails because the query label is missing, not because the test file or the router fails to compile.

5. Implement `SearchView.vue`.

   On mount, call `listFacets` and store `kinds` and `sources`. On failure set the filter alert to `Could not load filters` and skip `ChatFilters`. Selected kinds and sources are parent refs toggled the same way `ChatView` toggles them.

   The form prevents the native submit. The label text is `Query`, `for` and the input `id` are `search-query`. The submit button text is `Search`.

   Trim the query. When the trim is empty, set status to error, set the search alert to `Enter a query.`, and do not call `postSearch`. Otherwise set status to `loading` (visible text `Searching`), clear the search alert and the previous results, and call `postSearch({ q, kinds: selectedKinds, sources: selectedSources })`. Success with a non-empty `results` array lists one `type="button"` per hit showing `title`, `kind`, `source`, and `snippet` as text. Success with `results.length === 0` shows `No results.` and hides `Searching`. A thrown `APIError` shows `error.message` in `role="alert"`. Any other throw shows `Search failed`. An error hides both `Searching` and `No results.`

   `openHit` calls `sourceHref(hitToCitation(hit))` and, when that is non-null, `open(href)`. It does not call `router.push`. The aside markup and `ReaderPanel` props match the binding. `Close` calls `close()`.

   → verify: `cd web && yarn test src/views/SearchView.test.ts src/views/ChatView.test.ts` passes, and `cd web && yarn typecheck` passes. Chat still opens a book chip on `/`.

6. Update the two doc sentences that describe this screen.

   In `docs/src/content/docs/getting-started.md`, after the sentence about pasting `/read/{document_id}`, add: opening `http://127.0.0.1:5173/search` lists hits from `POST /v1/search`, the kind and source filters are the facet buttons, and choosing a hit opens the same source pane and stays on `/search`.

   In `docs/src/content/docs/concepts/citations.md`, at the end of the first paragraph under `## Deep links in the web app`, add: a hit on `/search` uses that same `/read/{document_id}` path; the page copies `snippet` to the citation `quote` and leaves `deep_link` off the reader URL.

   Leave `README.md`, `FUTURE.md`, and `docs/src/content/docs/reference/search-api.md` unchanged. Those pages describe the HTTP API, which this task does not change.

   → verify: `cd web && yarn test src/views/SearchView.test.ts` still passes.

7. Commit S2 with the subject below. Stage `web/src/router.ts`, `web/src/views/SearchView.vue`, `web/src/views/SearchView.test.ts`, `web/src/views/Shell.vue`, `docs/src/content/docs/getting-started.md`, and `docs/src/content/docs/concepts/citations.md`. → verify: `make verify` is green, and `rg -n "Shell" web/src` prints nothing.

### Tests to add

- `postSearch.test.ts`: bearer header, `POST /v1/search`, body is `{ q }` plus `kinds` and `sources` only when those arrays are non-empty, and a 400 `empty_query` becomes `APIError`.
- `search-hit.test.ts`: a book hit equals the citation `sourceHref` would take, including `start_ms` and with `deep_link` off the path; a podcast hit keeps `readerHref` null and still builds `/read/42` with `start_ms`; kind `other` yields a null href; a locator that is only `document_id` is omitted.
- `SearchView.test.ts`: labelled query, facet filters, request body, result text, `No results.`, HTTP error alert, blank query, facet load failure, `Searching`, a book hit highlight on `/search`, a podcast hit player on `/search`, and a kind `other` hit that does not open the pane.

### Commit subjects

1. `F04 T31 S1 Map a search hit to the source pane.`
2. `F04 T31 S2 Open a search hit in the source pane.`

### Verify commands

- `cd web && yarn test src/lib/postSearch.test.ts src/lib/search-hit.test.ts`
- `cd web && yarn test src/views/SearchView.test.ts src/views/ChatView.test.ts`
- `cd web && yarn typecheck`
- `make verify`

### Risks / pitfalls

- Sending `kinds: []` or an extra key makes `DisallowUnknownFields` return 400 `invalid_body`. Omit empty filters.
- Opening the pane with `router.push('/read/...')` leaves `/search` and skips the aside. Call `open(sourceHref(...))`.
- A second player inside `SearchView` duplicates T30. `ReaderPanel` already renders `<audio>`, `<video>`, and the youtube-nocookie iframe.
- `useSourcePane` is shared with chat. A hit opened on `/search` is still the open source when the user returns to `/`. Tests that forget `close()` leak that into the next case.
- `snippet` rendered with `v-html` would execute hit text. Interpolate it.
- Deleting `Shell.vue` while `router.ts` still imports it breaks the build. Change the route and delete the file in the same slice.

### Pause points

- none

### Out of scope

- A new search route, a change to `GET /v1/facets`, OpenAPI, or the Go handlers.
- Topics, dates, limit, score, `rank_sources`, and `warnings` in the page.
- A header link to `/search`, a conversations column on this route, Pinia, and a second source pane.
- Playwright, timed samples, and `make test-e2e` (T32).
- Edits to `ReaderPanel`, `sourceHref`, `ChatFilters`, or the chat open path.

### Execute model recommendation

- medium/small — the request body, the mapper fields, the aside markup, the view cases, and the commit subjects are fixed in this plan.

## Test Plan

- Mapper test: a search hit with a document id, chunk id and `start_ms` becomes the same pane input a chat citation would.
- View test: submitting the form calls search with the query and the selected filters, and an empty result renders the empty state.
- Commands: `make verify` (lint + tests, and the web build once `web/` exists)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] Submitting a query lists matching hits.
- [x] Opening a hit shows that passage or seeks that timestamp in the source pane.
- [x] An empty result and a failed request are both visible and distinct.
- [x] Tests added or updated for new behavior
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `F04 T31 Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

- Presence: root `Makefile` `verify` target, `lefthook.yml`, `.golangci.yml`.
- `cd web && yarn test src/lib/postSearch.test.ts src/lib/search-hit.test.ts` — pass (9 tests).
- `cd web && yarn test src/views/SearchView.test.ts src/views/ChatView.test.ts` — pass (19 tests).
- `cd web && yarn typecheck` — pass.
- `make verify` — pass (lint, Go tests, web tests 118, web build, Go build).
- `rg -n "Shell" web/src` — no matches.
- The search view test failed on the empty page because the query label was missing, then passed after `SearchView.vue`.
- Close-out `make verify` green on 2026-12-03 (golangci-lint 0 issues, `go test` ok, Vitest 118 passed, web production build, `go build`). Toolchain present: root `Makefile` `verify`, `lefthook.yml` runs `make verify`, `.golangci.yml`.
- Definition of done: acceptance criteria checked. The request body, the hit mapper, empty results, a failed request, a blank query, loading text, a book highlight, a podcast player, and a kind that does not open the pane are covered by Vitest. Those behavior tests were written to fail before the production edit. Subjects S1–S3 match the machine check. The diff stays on the search page, the hit mapper, and the two doc sentences. No debug output or secrets. No migration and no new server field. `POST /v1/search` is unchanged.
- Security: reviewed. `postSearch` sends `Authorization: Bearer` through `authHeaders`. Empty kind and source arrays are omitted. Hit title, kind, source, and snippet are Vue text. No shell, eval, or new dependency. No irreversible step. Revertible with `git revert`.
- Observability: nothing to observe — the search page is a browser view on the Vite app that already runs, and this task adds no server, daemon, or worker.
- Docs: `docs/src/content/docs/getting-started.md` and `docs/src/content/docs/concepts/citations.md` match the page. README, `FUTURE.md`, and `docs/src/content/docs/reference/search-api.md` state no command, flag, route, or default this task made false.

## Files Modified

- `web/src/lib/api.ts`
- `web/src/lib/postSearch.test.ts`
- `web/src/lib/search-hit.ts`
- `web/src/lib/search-hit.test.ts`
- `web/src/router.ts`
- `web/src/views/SearchView.vue`
- `web/src/views/SearchView.test.ts`
- `web/src/views/Shell.vue` (deleted)
- `docs/src/content/docs/getting-started.md`
- `docs/src/content/docs/concepts/citations.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F04 T31 S1 Record the operating files and phase stubs. | 85c0403 |
| S2 | F04 T31 S2 Map a search hit to the source pane. | c271d45 |
| S3 | F04 T31 S3 Open a search hit in the source pane. | b0060d5 |
| S4 | F04 T31 S4 Record close-out for the search view. | — |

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

Open `http://127.0.0.1:5173/search`. Paste token `dev` if the access field is empty. Type `Underdogs` and click Search. Success: a hit shows a title, a kind, a source, and a snippet. Click the hit. The address stays `/search`, and the source pane shows that passage. Close removes the pane. A blank query says `Enter a query.` and does not say `No results.` A query that matches nothing says `No results.` and has no error alert.

## Learnings

- Dialectic: nothing to capture. The session was routine. `graphify-out/graph.json` is newer than the newest non-markdown source, so it was not refreshed. Mode A had no debugging trigger. Mode B read `vue.mdc`, `security.mdc`, and `docs.mdc`. Empty filter arrays, a second player, and HTML in a snippet are refused by Vitest inside `make verify`, so the destination is that gate. EXTRACTED edges: `openHit` calls `hitToCitation` and `sourceHref`; `runSearch` calls `postSearch`. Those lookups returned no `INFERRED` or `AMBIGUOUS` edges. No spoke edit. The spokes are under the size limit and were verified in 2026-12. Getting started and the citations page already match the search page. README and `FUTURE.md` stated no fact this diff made false. T32 and T33 do not claim `/search` is still the shell.

## Reality notes

Checked on 2026-12-03 after T29. `/search` still renders `Shell.vue`. The pane is the module-level `useSourcePane` shared with chat. A text hit should call `open` with the same `readerHref` rules. `ReaderPanel` is the passage view. Playback is not in the pane yet. No Pinia.

Checked on 2026-12-03 after T30. Playback is in that same pane. Chat opens it with `sourceHref`. Books, articles, and reports still use the reader path. `podcast_episode`, `video`, and `documentary` use `/read/{document_id}` with `start_ms`, and `readerHref` stays null for those kinds. `ReaderPanel` renders `<audio>`, `<video>`, or a youtube-nocookie iframe, plus **Play from here** when a player is shown. A different document id unmounts the player. `/search` still renders `Shell.vue`. No Pinia. `samples/` still has no timed audio or YouTube document.

Checked on 2026-12-03 while planning T31, at `71802d83d3173d8f7e90bc6b1f20a9fd9f983b65`. `/search` still renders `Shell.vue` (`h1` plus `route.path`). There is no `SearchView.vue`, no search fetch in `web/src/lib/api.ts`, and no nav link. `useSourcePane().open` takes the path string `sourceHref` already builds. `ChatFilters` and `listFacets` exist on chat. `POST /v1/search` and `GET /v1/facets` already exist and require the bearer token. A hit's display quote is `snippet`. Empty matches are HTTP 200 `"results": []`. Failures are `{ "error", "message" }`.
