# T29 — Source pane and reader

**Status**: Done
**Feature**: F04
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T28
**Next**: T30
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: open a passage. Clicking a book or article chip opens the source pane on the reader at the cited span. `/read/:id` stays a full page for a pasted link. The pane explains when the display policy trimmed the text. Media playback is the next task.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-02 | created | — | Pending | stub seeded for the Vue web app | |
| 2026-12-03 | planned | Pending | Planned | source pane, reader, dev full text | task-1-plan |
| 2026-12-03 | started | Planned | InProgress | operating files first; product slices follow | task-2-execute |
| 2026-12-03 | completed | InProgress | Done | /task-3-complete | task-3-complete |

## Requirements

- [x] Three columns: conversations, chat, source pane. On a narrow window the pane is an overlay. `/read/:id` is a full-page route that reads the same query as today's reader (F04 D5, D7).
- [x] The client builds `/read/{document_id}` from `document_id`, `chunk_id` and `locator` for every kind. `deep_link` is only the Open original link. No new server field (F04 D7).
- [x] The reader loads `GET /v1/documents/{id}` and `GET /v1/documents/{id}/content`, scrolls the cited span into view and highlights it (F04 D8).
- [x] When the content response is trimmed, the pane says so and still offers the original link (F04 D8, D9).
- [x] `tributary.dev.yaml` sets `display.full_text: all`. The shipped default stays `quotes_only` (F04 D9).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: source-pane store, `ReaderPanel`, `/read/:id` view, `tributary.dev.yaml`.
- Reuse the ported `highlight` and `reader-url` helpers. Do not re-derive offsets with a second algorithm.
- Pitfall: `quotes_only` returns a short quote even for books. The pane must say the passage was shortened rather than look like the book ends there.
- Reference: `planning/intents/F04.md` D5, D7, D8, D9. Content and policy behavior are F02 and F03 and stay as they are.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-03
**Codebase snapshot:** branch `T29-source-pane` at `a39fd0d0164ea20fadcf3a351c68d30baed6f06d` (`F04 T28 S6 Record close-out for inline citations.`), opened off `T28-inline-citations`. Stay on it. Do not recreate it, do not reset it, do not push. The next slice is S1.
**Feature:** F04
**Execute model:** medium/small
**Behavior change:** yes
**Irreversible:** no

Size note (autonomous, not a split): the title names the pane and the reader. They are one path — open a passage — and the dev YAML line is the same path's policy switch. Four slices below. Do not open a second task.

### Context for executor

Clicking a book, article, or report chip stays on `/` and opens a third column. Below the `lg` breakpoint that column is an overlay. Pasting `/read/:id` renders the same reader full page. The reader calls `GET /v1/documents/{id}` and `GET /v1/documents/{id}/content`, highlights with the existing `highlightRange`, and says when the policy shortened the text. Media playback, search, and `POST /v1/expand` stay later. Do not start T30 or F05.

The API already implements content, policy, and citations. Do not change Go handlers, OpenAPI, or SSE. The only Go edit is a config test. The only config edit is `display.full_text: all` in `tributary.dev.yaml`. `tributary.example.yaml` stays `quotes_only`.

Binding choices (later tasks copy only what they must obey):

- `readerHref` in `web/src/lib/reader-url.ts` is the only in-app reader URL. It returns null unless `kind` is `book`, `article`, or `report` and `document_id` is a finite integer greater than 0. It never copies `deep_link`.
- A chip click calls `useSourcePane().open(href)` and does not `router.push`. The browser stays on `/`. `/read/:id` is only the pasted-link route.
- `ReaderPanel` loads with `getDocument` then `getDocumentContent`. It never calls `expandChunk`. `chunk_id` is on the URL only.
- Content request: `maxChars: 20000`, `section` set to the URL section path when that path is non-empty, `offset` omitted. Pass URL `char_start` and `char_end` straight into `highlightRange`. Do not subtract `page.offset` or a section start, and do not search the quote string.
- When `truncated` is true, `highlightRange` marks the whole returned string and the pane shows the sentence `This passage was shortened.`
- **Open original** is an `<a>` only for an `http://` or `https://` URL. Prefer content `deep_link` when it is external. Otherwise use document `canonical_url` when that is external. A `/read/…` deep link is not the anchor.
- T30 adds players inside `web/src/components/ReaderPanel.vue`. T31 opens the same pane with `useSourcePane().open`. Do not add a second pane or Pinia.

Key files:

- Edit: `web/src/lib/api.ts` (`CitationLocator` only), `web/src/lib/reader-url.ts`, `web/src/lib/reader-url.test.ts`, `web/src/components/CitationChip.vue`, `web/src/components/CitedAnswer.vue`, `web/src/views/ChatView.vue`, `web/src/views/ChatView.test.ts`, `web/src/router.ts`, `tributary.dev.yaml`, `internal/config/config_test.go`, `docs/src/content/docs/concepts/display-policy.md`, `docs/src/content/docs/getting-started.md`, `docs/src/content/docs/concepts/citations.md`.
- New: `web/src/composables/useSourcePane.ts`, `web/src/components/ReaderPanel.vue`, `web/src/components/ReaderPanel.test.ts`, `web/src/views/ReadView.vue`, `web/src/views/ReadView.test.ts`.
- Leave unchanged: `web/src/lib/highlight.ts`, `web/src/lib/highlight.test.ts`, `web/src/lib/links.ts`, `web/src/views/Shell.vue` (`/search` still uses it), `web/src/App.vue`, `tributary.example.yaml`, `internal/api/**`, `openapi/**`.
- Spokes already read this session: `vue.mdc`, `security.mdc`, `yaml.mdc`, `docs.mdc`. No new dependency, so do not edit `vue.mdc`.

Wire types to extend, not replace (`web/src/lib/api.ts`):

```ts
export type CitationLocator = {
  start_ms?: number
  end_ms?: number
  section_path?: string[]
  char_start?: number
  char_end?: number
}
```

`CitationPayload` already has `document_id`, `chunk_id`, `kind`, `locator`, and `deep_link`. The SSE object already sends `char_start` and `char_end` on `locator`. The type was dropping them. Do not add a server field.

Existing helpers, used as they are:

- `parseReaderLocation(href)` reads `/read/{id}`, repeated `section`, `chunk_id`, `char_start`, `char_end`. It ignores `start_ms` and `end_ms`. A non-numeric `chunk_id` becomes `NaN`.
- `highlightRange(text, start, end, truncated)` marks the whole string when `truncated` is true. Otherwise it slices with JavaScript indexes. `highlightRange('alpha beta gamma', 6, 10, false)` is mark `beta`.
- `getDocument(id)` is `GET /v1/documents/{id}` with `authHeaders()`. `getDocumentContent(id, { section, maxChars })` appends each section, then `max_chars`. Failures throw `APIError`.

`ChatView.vue` is a `div.flex.min-h-0.flex-1`: conversations `aside` (`aria-label="Conversations"`, `w-64`) and a chat `section`. `CitedAnswer` renders `CitationChip` with no click. `CitationChip` is a `type="button"` inside the hover card and has no emit. `/read/:id` and `/search` both render `Shell.vue`, which prints `route.path`. There is no Pinia and no `web/src/stores/`.

`useChat()` creates fresh refs on each call. The source pane must not do that. `useSourcePane` keeps one module-level `href` ref so `ChatView` and the chip path share it. `ReadView` does not use the store. It parses `route.fullPath`.

Invariants:

- Yarn 4 via corepack. From `web/`: `yarn` and `yarn test` only. Never npm, npx, or pnpm.
- Pins stay: `vue@3.5.46`, `vue-router@5.6.1`, `typescript@6.0.3`, `vue-tsc@3.3.14`. Do not install Pinia, TypeScript 7, or another UI kit.
- Client fetches stay relative `/v1`. Do not read `TRIBUTARY_API_ORIGIN` in Vue code.
- Passage text, titles, and the shortened sentence are Vue text. Do not use `v-html`.
- The Go process does not serve the UI. Do not add `http.serve_web_ui` or `internal/webui`.
- No paid API. Tests stub `fetch`.
- Lefthook runs `make verify` on commit. Do not commit while a new test is still red. Stage named paths only. Never `git add -A`.
- `load(path, environ)` in `internal/config/config_test.go` is the unexported helper `TestLoad` uses. Call it with a nil environ so the process environment cannot override `display.full_text`.

### Steps

Work the slices in order. Each slice ends with its commit, and that commit must pass `make verify`.

#### S1 — Reader URL from the citation

1. Extend `CitationLocator` with optional `end_ms`, `char_start`, and `char_end`. Add `readerHref` to `web/src/lib/reader-url.ts` so the import resolves, and return `null` for every input. In `web/src/lib/reader-url.test.ts` (Node, no jsdom comment) add cases:

   - A citation `{ n: 1, quote: 'q', kind: 'book', document_id: 42, chunk_id: 9, deep_link: 'https://example.com/original', locator: { section_path: ['Part I', 'Chapter 2'], char_start: 1, char_end: 5, start_ms: 12000, end_ms: 15000 } }` produces an href whose `parseReaderLocation` result is `{ documentId: 42, chunkId: 9, sectionPath: ['Part I', 'Chapter 2'], charStart: 1, charEnd: 5 }`. The href starts with `/read/42`, contains `start_ms=12000` and `end_ms=15000`, and does not contain `example.com`.
   - The same fields with `kind: 'article'` and with `kind: 'report'` also start with `/read/42`.
   - `kind: 'podcast_episode'`, `kind: 'video'`, `kind: 'documentary'`, `kind: 'other'`, a missing kind, `document_id: 0`, and a missing `document_id` each return `null`.
   - A book citation with no locator and no `chunk_id` returns `/read/7` when `document_id` is 7, and `parseReaderLocation` reports `chunkId: null`, `sectionPath: []`, and undefined char offsets.

   → verify: `cd web && yarn test src/lib/reader-url.test.ts` fails because the book href is `null`, not because `readerHref` is missing.

2. Implement `readerHref(citation: CitationPayload): string | null`. Reject the kinds and ids in the cases above. Build `URL` with base `http://local` and pathname `/read/${document_id}`. Append `chunk_id` only when it is a finite integer greater than 0. Append each `locator.section_path` entry with `searchParams.append('section', part)`. Set `char_start`, `char_end`, `start_ms`, and `end_ms` only when the value is a finite number. Return `pathname + search` (a leading `?` only when the query is non-empty). Do not read `deep_link`. Do not change `parseReaderLocation`. → verify: `cd web && yarn test src/lib/reader-url.test.ts` passes, and `cd web && yarn typecheck` passes.

3. Commit S1 with the subject below. → verify: `make verify` is green.

#### S2 — Reader panel

4. Write `web/src/components/ReaderPanel.test.ts` with `// @vitest-environment jsdom`. Mount `ReaderPanel` the way `CitationChip.test.ts` mounts a component (no router). `setToken('dev')`. Stub `fetch`. Spy `vi.spyOn(Element.prototype, 'scrollIntoView').mockImplementation(() => {})`. Create `ReaderPanel.vue` as an empty `<div>` so the file compiles.

   Document JSON for id 42: `{ id: 42, title: 'River Notes', kind: 'book', authors: [], source: { id: 'pg-1', name: 'Public Domain Shelf' }, published_at: '1912-01-01T00:00:00Z', language: 'en', canonical_url: 'https://example.com/river', media_url: '' }`.

   Cases:

   - Props `documentId: 42`, `chunkId: 9`, `sectionPath: ['Part I', 'Chapter 2']`, `charStart: 6`, `charEnd: 10`. Content JSON: `{ document_id: 42, section: ['Part I', 'Chapter 2'], offset: 0, text: 'alpha beta gamma', truncated: false, deep_link: 'https://example.com/river#:~:text=beta' }`. After `flushPromises`, the requested paths include `/v1/documents/42` and a content URL. Parse that content URL with `new URL(url, 'http://local')`: pathname `/v1/documents/42/content`, `getAll('section')` equals `['Part I', 'Chapter 2']`, `get('max_chars')` is `20000`, `get('offset')` is null, and the query has no `chunk_id`. No requested URL contains `/v1/expand`. Both requests send `Authorization: Bearer dev`. `wrapper.get('mark').text()` is `beta`. `wrapper.text()` contains `River Notes`. The anchor text is `Open original` and its `href` is the content `deep_link`. `scrollIntoView` was called. `wrapper.html()` does not match `/<script/i`.
   - Same props, content `{ document_id: 42, section: null, offset: 0, text: 'alpha beta', truncated: true, deep_link: '/read/42?chunk_id=9' }`, and the document `canonical_url` above. `wrapper.text()` contains `This passage was shortened.` The mark text is `alpha beta`. The anchor `href` is `https://example.com/river`. The href is not `/read/42`.
   - `truncated: true`, content `deep_link` `javascript:alert(1)`, document `canonical_url` `javascript:alert(1)`. There is no `<a>`, and `wrapper.html()` does not match `/javascript:/i`. The shortened sentence is still present. The passage text is Vue text: a content `text` of `<script>alert(1)</script>` does not produce a `<script` element, and `wrapper.text()` contains `alert(1)`.
   - `GET /v1/documents/42` returns 404 JSON `{ "error": "not_found", "message": "document not found" }`. An element with `role="alert"` contains `document not found`. There is no mark.
   - `documentId: null`. There is no fetch, and `role="alert"` contains `No document id in this URL.`

   → verify: `cd web && yarn test src/components/ReaderPanel.test.ts` fails because the mark is missing, not because the test file fails to compile.

5. Implement `ReaderPanel.vue`. Props are `documentId: number | null`, `chunkId: number | null`, `sectionPath: string[]`, `charStart?: number`, `charEnd?: number`. `chunkId` is unused on purpose. When `documentId` is null or not finite or less than 1, render the alert and do not fetch. Otherwise show `Loading passage` in `role="status"`, then `getDocument` and `getDocumentContent(id, { section: sectionPath.length ? sectionPath : undefined, maxChars: 20000 })`. Keep a numeric load id and ignore a response whose id is no longer current. On `APIError`, show `err.message` in `role="alert"`. On any other error, show `Could not load this passage.` On success, clear the status. Render `meta.title` in an `h2`. Render the passage in a `<p class="whitespace-pre-wrap">` as three text pieces from `highlightRange(page.text, charStart, charEnd, page.truncated)`: before, then `<mark>` when `mark !== ''`, then after. After the next tick, if the mark is in the document, call `scrollIntoView({ block: 'nearest' })` on it. When `truncated` is true, a following paragraph's text is exactly `This passage was shortened.` The anchor, when present, has text `Open original`, `target="_blank"`, and `rel="noopener noreferrer"`. External means the string starts with `http://` or `https://`. Watch `documentId`, the joined section path, `charStart`, and `charEnd`, and reload. → verify: `cd web && yarn test src/components/ReaderPanel.test.ts` passes, and `cd web && yarn typecheck` passes.

6. Commit S2. → verify: `make verify` is green.

#### S3 — Pane, chip, and full-page route

7. Add the failing UI tests before the layout edit.

   - In `web/src/views/ChatView.test.ts`, import `useSourcePane` and call `close()` in the existing `afterEach` so a module-level href cannot leak. Add a test that stubs `fetch` the way the other tests do, and also: a URL whose path is `/v1/documents/42` returns the document JSON from step 4; a URL whose path ends with `/content` returns `{ document_id: 42, section: ['Part I'], offset: 0, text: 'alpha beta gamma', truncated: false, deep_link: 'https://example.com/river' }`. `POST /v1/chat` returns token text `See [1].`, then a citation `{ n: 1, quote: 'quoted span', title: 'River Notes', source: 'pg-1', kind: 'book', document_id: 42, chunk_id: 9, locator: { section_path: ['Part I'], char_start: 6, char_end: 10 }, deep_link: 'https://example.com/original' }`, then `done`. Submit `hello`. Click the button whose text is `[1] River Notes`. After `flushPromises`, `router.currentRoute.value.path` is `/`. The page contains a mark whose text is `beta` and an aside `aria-label="Source"` whose class string includes `fixed` and `lg:static`. Click the button `Close`. That aside is gone. A second test uses `kind: 'podcast_episode'` with the same ids. Click the chip button. The page has no mark, and no requested URL contains `/v1/documents/`.
   - `web/src/views/ReadView.test.ts` with `// @vitest-environment jsdom`. Reuse the `mount` pattern from `ChatView.test.ts` (`ResizeObserver` stub, `mount(App)`, `flushPromises`). `router.push('/read/42?chunk_id=9&section=Part+I&char_start=6&char_end=10')`. Stub document and content as in the book case, with content text `alpha beta gamma` and `truncated: false`. Expect a mark `beta`, no element `aria-label="Conversations"`, and no button named `Close`. `afterEach` pushes `/` and unstubs globals. A second case pushes `/read/nope` and expects `No document id in this URL.` with no fetch.

   Leave `ReaderPanel` as it is. Do not add the aside yet, so the chat test compiles and fails on the missing mark. `ReadView` does not exist yet: add `web/src/views/ReadView.vue` that renders only `<main>{{ }}</main>` and point `/read/:id` at it, so the read test compiles and fails because the mark is missing. → verify: `cd web && yarn test src/views/ChatView.test.ts src/views/ReadView.test.ts` fails because the mark is missing, not because a test file fails to compile.

8. Wire the pane.

   - `web/src/composables/useSourcePane.ts`: module-level `href = ref<string | null>(null)` and a module-level `computed` that returns `parseReaderLocation(href.value)` when `href` is non-null, otherwise null. `open(next: string)` sets `href`. `close()` sets `href` to null. Export `useSourcePane()` returning `{ href, location, open, close }`.
   - `CitationChip.vue`: `defineEmits<{ open: [] }>()`. On `InlineCitationCardTrigger`, `@click` emits `open`. Do not navigate. Do not add an anchor.
   - `CitedAnswer.vue`: emit `open` with the citation. On the chip, `@open="emit('open', part.citation)"`. Source rows stay `<div>`s. Do not listen for a click on them.
   - `ChatView.vue`: `openSource(citation)` calls `readerHref`. When the result is non-null, `useSourcePane().open(result)`. On `CitedAnswer`, `@open="openSource"`. When `location` is non-null, after the chat `section` add:

     ```html
     <aside
       aria-label="Source"
       class="fixed inset-0 z-40 flex min-h-0 flex-col overflow-y-auto bg-background lg:static lg:inset-auto lg:z-auto lg:w-96 lg:shrink-0 lg:border-l"
     >
       <button type="button" @click="close()">Close</button>
       <ReaderPanel
         :document-id="location.documentId"
         :chunk-id="location.chunkId"
         :section-path="location.sectionPath"
         :char-start="location.charStart"
         :char-end="location.charEnd"
       />
     </aside>
     ```

     The outer row stays `class="flex min-h-0 flex-1"`. Do not change the conversations aside. Do not call `router.push` from the chip path.
   - `ReadView.vue`: `const parsed = computed(() => parseReaderLocation(route.fullPath))`. Render `<main>` and `ReaderPanel` with the parsed fields. No Close button and no conversations list.
   - `web/src/router.ts`: `/read/:id` uses `ReadView`. `/` stays `ChatView`. `/search` stays `Shell`.

   → verify: the two test files from step 7 pass, and `cd web && yarn typecheck` passes.

9. Update the three doc sentences this slice makes false. Do not rewrite the media rows.

   - `docs/src/content/docs/getting-started.md`: replace the sentence that starts `Book citations open the reader` with `A book or article citation opens the source pane on that passage. The span is highlighted when the content response is not shortened. When the display policy shortens the text, the pane says so and links to the original. Pasting /read/{document_id} opens the same reader as a full page.` Keep the display-policy link and the `/tributary/` base on that link.
   - `docs/src/content/docs/concepts/display-policy.md`, the `## Reader view` paragraph: the reader loads `GET /v1/documents/{id}` and `GET /v1/documents/{id}/content` with `max_chars` 20000 and `section` repeated when the reader URL has sections. It does not call `POST /v1/expand`. `chunk_id` stays on the reader URL and is not sent. A book or article citation opens the source pane. A pasted `/read/{document_id}` link is the full page. When `truncated` is true the pane says the passage was shortened and highlights the whole visible text. When `truncated` is false the highlight uses `char_start` and `char_end` from the reader URL as indexes into the returned text. **Open original** uses an `http` or `https` content `deep_link`, or the document `canonical_url` when the deep link is not external.
   - `docs/src/content/docs/concepts/citations.md`, section `## Deep links in the web app`: replace the sentence that says the browser does not build reader paths. The chip builds `/read/{document_id}` from `document_id`, `chunk_id`, and `locator`. `deep_link` is not that path. The browser still does not build text fragments or timed media URLs. In the book / report row, delete `the route is implemented in a later release`. Say the chip opens the source pane at the client-built reader URL, and a pasted URL opens the full page. In the article row, say the chip opens that same reader, and **Open original** uses the `http` or `https` `deep_link`. Leave the video and podcast rows as they are.

   → verify: `rg -n "later release" docs/src/content/docs/concepts/citations.md` prints nothing, `rg -n "when the URL carries" docs/src/content/docs/concepts/display-policy.md` prints nothing, and `rg -n "does not build" docs/src/content/docs/concepts/citations.md` prints nothing. The new reader paragraph may still name `POST /v1/expand` as a call the reader does not make.

10. Commit S3. → verify: `make verify` is green, and `rg -n "serve_web_ui|internal/webui" --glob '*.go'` prints nothing.

#### S4 — Local dev full text

11. Add `TestDevYAMLFullText` to `internal/config/config_test.go`. It calls `load(filepath.Join("..", "..", "tributary.dev.yaml"), nil)` and requires `DisplayFullText == policy.All` and `DisplayQuoteWords == policy.DefaultQuoteWords`. A second call loads `tributary.example.yaml` the same way and requires `DisplayFullText == policy.QuotesOnly`. → verify: `go test ./internal/config/ -run TestDevYAMLFullText` fails because the dev file loads `quotes_only`, not because the example file changed.

12. Append this block to `tributary.dev.yaml`. Do not set `quote_words`. Do not edit `tributary.example.yaml`.

    ```yaml
    display:
      full_text: all
    ```

    → verify: `go test ./internal/config/ -run 'TestDevYAMLFullText|TestLoad'` passes.

13. Commit S4. → verify: `make verify` is green.

### Tests to add

- `reader-url.test.ts`: book, article, and report hrefs round-trip through `parseReaderLocation`; `start_ms` and `end_ms` are on the query; `deep_link` is absent; podcast, video, documentary, other, missing kind, and a bad `document_id` return null; a book with no locator is `/read/7`.
- `ReaderPanel.test.ts`: content query is section plus `max_chars=20000` and not expand; mark `beta`; shortened sentence; original link falls back to `canonical_url` when `deep_link` is `/read/…`; `javascript:` is not an anchor; a `<script>` string is text; 404 shows `document not found`; null id does not fetch.
- `ChatView.test.ts`: a book chip opens the pane and stays on `/`; the source aside is `fixed` and `lg:static`; Close removes it; a podcast chip does not request `/v1/documents/`. `afterEach` closes the pane.
- `ReadView.test.ts`: `/read/42?chunk_id=9&section=Part+I&char_start=6&char_end=10` shows mark `beta` and no conversations aside; `/read/nope` shows the missing-id alert and does not fetch.
- `TestDevYAMLFullText`: `tributary.dev.yaml` is `all`; `tributary.example.yaml` is `quotes_only`.

### Commit subjects

1. `F04 T29 S1 Build reader links from citations.`
2. `F04 T29 S2 Show the cited span in the reader.`
3. `F04 T29 S3 Open the source pane from a chip.`
4. `F04 T29 S4 Set local dev display to full text.`

### Verify commands

- `make verify`
- `cd web && yarn test`
- `cd web && yarn typecheck`
- `go test ./internal/config/ -run 'TestDevYAMLFullText|TestLoad'`

### Risks / pitfalls

- `quotes_only` quotes the start of the content page, not a window around `char_start`. The server does not receive the hit span. The shortened sentence is what stops that quote from looking like the whole book. Do not search `citation.quote` inside `page.text`.
- `char_start` on a book is a document code-point index. A `section` query returns that section's text, which is not the joined document. This task still passes the URL numbers to `highlightRange` unchanged. The component fixture uses indexes into its own `text`. Do not add subtraction to "fix" a later section.
- A span past the 20000-character page yields an empty mark. Do not request a second page.
- `ChatView` fetch stubs answer unknown URLs with the conversation list. The new click test must match `/v1/documents/` before that fallback. Existing tests do not click a chip, so they do not need a document stub.
- `useSourcePane`'s ref survives across tests in one Vitest worker. `afterEach` must `close()` it.
- Content `deep_link` for a book is often `/read/…`. Using it as `href` navigates the app. Step 5 allows only `http://` and `https://`.
- `URLSearchParams` encodes spaces as `+`. Assert with `searchParams`, not a hand-built query string.
- jsdom does not apply `lg` media queries. The overlay contract is the class string `fixed` plus `lg:static`.
- The hover card stays. The new `@click` is in addition to `@focus`. Do not remove the card.
- Source rows are not chips. Do not make them open the pane.
- `highlight.ts` treats indexes as UTF-16 string indexes. Do not rewrite it to count runes.

### Pause points

- none

### Out of scope

- T30 playback: YouTube iframe, `<audio>`, `<video>`, seek, and play-from-here. Podcast, video, and documentary chips do not open the pane.
- T31 search, T32 Playwright, and T33 proof.
- F05 accounts and sign-in. The dev token popover stays the auth UI.
- `POST /v1/expand`, OpenAPI, SSE, and any new response field.
- Changing `highlightRange` or `parseReaderLocation`.
- Pinia, a new npm dependency, Nuxt, or the Vercel AI SDK.
- Editing `tributary.example.yaml`, `.cursor/rules/decisions.mdc`, `README.md`, or `vue.mdc`.
- The video and podcast rows in `docs/src/content/docs/concepts/citations.md`.

### Execute model recommendation

- medium/small — the URL builder, the two GET calls, the highlight call, the shortened sentence, the overlay classes, and the commit subjects are fixed in this plan.

## Test Plan

- Component test: given a citation with `document_id`, `chunk_id` and `char_start`, the pane requests that document and renders the highlight marker on the cited span.
- A trimmed content fixture shows the explanation and the original link.
- `tributary.dev.yaml` parses with `display.full_text: all` (Go config test if one covers that file; otherwise a focused assertion).
- Commands: `make verify` (lint + tests, and the web build once `web/` exists)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] Clicking a book or article chip opens the reader at the cited passage with the span highlighted.
- [x] Pasting a `/read/:id` URL opens the same reader full page.
- [x] Under `quotes_only`, the pane says the text was trimmed and links to the original.
- [x] Local dev config asks for full text. The shipped default is unchanged.
- [x] Tests added or updated for new behavior
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `F04 T29 Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

- `make verify` green before each commit (lint, `go test`, web tests, web build, `go build`).
- `cd web && yarn test src/lib/reader-url.test.ts` failed on a null book href, then passed. `yarn typecheck` passed.
- `cd web && yarn test src/components/ReaderPanel.test.ts` failed because the mark was missing, then passed. `yarn typecheck` passed.
- `cd web && yarn test src/views/ChatView.test.ts src/views/ReadView.test.ts` failed because the mark was missing, then passed. `yarn typecheck` passed.
- `go test ./internal/config/ -run TestDevYAMLFullText` failed with dev `DisplayFullText` `quotes_only`, then `go test ./internal/config/ -run 'TestDevYAMLFullText|TestLoad'` passed.
- Doc checks: `later release`, `when the URL carries`, and `does not build` are absent from the pages this slice rewrote. No new Go UI embed.
- Close-out `make verify` green on 2026-12-03 (golangci-lint 0 issues, `go test` ok, Vitest 78 passed, web production build, `go build`). Toolchain present: root `Makefile` `verify`, `lefthook.yml` runs `make verify`, `.golangci.yml`.
- Definition of done: acceptance criteria checked. Reader hrefs, the highlighted span, the shortened sentence, the source aside, the full-page `/read` route, and `display.full_text: all` in `tributary.dev.yaml` were exercised by Vitest and `TestDevYAMLFullText`. Those behavior tests were written to fail before the production edit. Subjects S1–S5 match the machine check. The diff stays in the Vue app, the three doc pages, `tributary.dev.yaml`, and one config test. No debug output or secrets. The slice calls the existing document and content GETs. No migration. No new server field. The shipped default stays `quotes_only`.
- Security: passage text, titles, and the shortened sentence are Vue text. **Open original** is an anchor only for `http://` or `https://`. A `javascript:` deep link or canonical URL is not an anchor. `readerHref` ignores `deep_link`. Document and content requests keep the existing bearer header. Strings are not passed to a shell. No new dependency. No irreversible step. Revertible with `git revert`.
- Observability: nothing to observe — this task is browser UI on the web origin T26 already runs, and it does not add a server, daemon, or worker.
- Docs: getting started, display policy, and citations match the pane, the `/read/{document_id}` route, and the shortened-passage sentence. The article row now says a kind of `other` does not open the pane. README and `FUTURE.md` do not state a command, flag, route, or default this task made false. Configuration still says the shipped default is `quotes_only`.

## Files Modified

- `web/src/lib/api.ts`
- `web/src/lib/reader-url.ts`
- `web/src/lib/reader-url.test.ts`
- `web/src/components/ReaderPanel.vue`
- `web/src/components/ReaderPanel.test.ts`
- `web/src/composables/useSourcePane.ts`
- `web/src/components/CitationChip.vue`
- `web/src/components/CitedAnswer.vue`
- `web/src/views/ChatView.vue`
- `web/src/views/ChatView.test.ts`
- `web/src/views/ReadView.vue`
- `web/src/views/ReadView.test.ts`
- `web/src/router.ts`
- `docs/src/content/docs/getting-started.md`
- `docs/src/content/docs/concepts/display-policy.md`
- `docs/src/content/docs/concepts/citations.md`
- `tributary.dev.yaml`
- `internal/config/config_test.go`
- `planning/phases/T29-source-pane.md`
- `planning/phases/INDEX.md`
- `planning/phases/T30-media-playback.md`
- `planning/phases/T31-search-view.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F04 T29 S1 Record the operating files and phase stubs. | 8501621 |
| S2 | F04 T29 S2 Build reader links from citations. | fc7b76f |
| S3 | F04 T29 S3 Show the cited span in the reader. | cb9a963 |
| S4 | F04 T29 S4 Open the source pane from a chip. | a068bee |
| S5 | F04 T29 S5 Set local dev display to full text. | c8e50a2 |
| S6 | F04 T29 S6 Record close-out for the source pane. | bb3d9c0 |
| S7 | F04 T29 S7 Correct the close-out graph note. | — |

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

Open `http://127.0.0.1:5173/`. The local fake chat does not emit citation chips. To open the reader, take a book id from search (samples are loaded by `make dev-up`; `tributary.dev.yaml` asks for full text):

```text
curl -s -H 'Authorization: Bearer dev' \
  'http://127.0.0.1:8080/v1/search?q=underdogs&kind=book&limit=1'
```

Paste `http://127.0.0.1:5173/read/{document_id}?char_start=0&char_end=12` using that `document_id`. The page is the reader alone: the title, a highlighted span, no Conversations list, and no Close button. **Open original** is a new-tab link only when the URL is `http` or `https`.

A book, article, or report chip on `/` opens an aside labeled Source and leaves the address at `/`. Close removes the aside. A podcast chip does not open it. With `quotes_only` (the shipped `tributary.example.yaml`), the same reader says `This passage was shortened.`

## Learnings

- Dialectic: nothing to capture. The session was routine. Graph current. EXTRACTED edges link `openSource` to `readerHref` and chat to `useSourcePane` and `ReaderPanel`. No INFERRED edge was encoded. Mode A had no debugging trigger. Mode B: `vue.mdc`, `yaml.mdc`, `docs.mdc`, and `security.mdc` already cover the pins, the shipped `quotes_only` boundary is a config test, and the pane's link and highlight rules are refused by Vitest inside `make verify`. No spoke edit. Those spokes are under the size limit and were verified in 2026-12. Getting started, display policy, and citations were updated with the pane. README and `FUTURE.md` stated no fact this diff made false. The article row's `other` kind was corrected in this close-out.

## Reality notes

Checked on 2026-12-03 after T27. The chat screen is two columns in `ChatView` at `/` (conversations and transcript). There is no source pane. `/read/:id` still renders `Shell.vue`.

Checked again on 2026-12-03 at `a39fd0d` while planning T29. Chips are buttons and do not navigate. `readerHref` does not exist. `parseReaderLocation` and `highlightRange` exist and are unused by Vue components. `getDocument` and `getDocumentContent` exist and are unused. `CitationLocator` has no `char_start`. `POST /v1/expand` exists; this task does not call it. `tributary.dev.yaml` has no `display` block, so local dev still runs `quotes_only`. `tributary.example.yaml` is `quotes_only`. No Pinia. `/search` stays `Shell.vue`.
