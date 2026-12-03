# T28 — Inline citations

**Status**: Done
**Feature**: F04
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T27
**Next**: T29
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: cited answer. Turn each `[n]` in the answer into a chip with a hover card, leave the model's quotes in the prose, and show a citation that failed verification as a muted marker. Kind and source filters, loaded from `/v1/facets`, go out with the next question. Opening the source itself is the next task.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-02 | created | — | Pending | stub seeded for the Vue web app | |
| 2026-12-03 | planned | Pending | Planned | execution plan S1–S4 | autonomous planner |
| 2026-12-03 | planned | Planned | Planned | replaced the placeholder execution plan | autonomous planner |
| 2026-12-03 | started | Planned | InProgress | operating files first; product slices follow | task-2-execute |
| 2026-12-03 | completed | InProgress | Done | /task-3-complete | task-3-complete |

## Requirements

- [x] Copy `inline-citation` and `sources` from the registry, then adapt them to our citation payload. The chip label is `[n]` and the title, not a URL hostname (F04 D2, D4, D6).
- [x] A renderer maps `[n]` outside fenced code to a chip. The quoted text stays in the prose. `[n]` with no matching citation event renders muted and is not a control (F04 D6, Quality bar).
- [x] Hover card shows the quote, title, source and date from the `citation` event (F04 D6).
- [x] A sources list for the answer lists the same citations (F04 D4).
- [x] Kind and source filters load from `GET /v1/facets` and are sent on the next `POST /v1/chat` as `kinds` and `sources` (F04 D15).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

Superseded by the execution plan below. Follow that plan, not these notes.

### Size note

The title is one capability. The requirements are five behavior bullets, and chips, the sources list, and the filters all live in the Vue app. No task split. Slices S1–S4 stay inside T28. Do not open a new task and do not start T29 or F05.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-03
**Codebase snapshot:** branch `T28-inline-citations` at `efc60e1be7a88985e290e5901c4edb469f8b7dec` (`F04 T27 S6 Record close-out for the chat stream.`). The branch already exists. Stay on it. Do not recreate it, do not reset it, do not commit during planning, and do not push. The next slice is S1.
**Feature:** F04
**Execute model:** medium/small
**Behavior change:** yes
**Irreversible:** no

### Context for executor

A streamed answer already stores each `citation` event and does not draw it. This task turns each `[n]` outside a fenced code block into a chip, leaves the model's quote in the prose, shows a `[n]` with no matching event as muted text, lists the stored citations under the answer, and sends kind and source filters on the next question. Opening a passage, playback, and search stay later tasks. Do not start T29 or F05.

The API already implements the contract. Do not change Go, OpenAPI, SSE event names, or the citation payload. `feedSSE` already parsed `data`. Do not `JSON.parse` it again.

Wire citation object, already parsed (`internal/api/chat.go` writes this map; `published_at` is omitted when nil):

| Field | Use |
| --- | --- |
| `n` | number. Matches a `[n]` marker. |
| `quote` | hover card and the button's description. Vue text. |
| `title` | chip label and the card. Vue text. |
| `source` | external id string. Card and sources row. Vue text. |
| `published_at` | show the raw string when non-empty. Do not reformat it. |
| `kind`, `document_id`, `chunk_id`, `locator`, `deep_link` | store only. Do not render `deep_link` and do not route. |

The server emits a `citation` event only for a verified `[n] "quote"` pair. It leaves every `[n]` in the token text, including markers inside fences and markers it dropped. There is no unverified flag. A chip exists only when some stored citation has that `n`.

`GET /v1/facets` needs `Authorization: Bearer` (the existing `authHeaders()`). Response: `{ topics, sources, kinds, dates, counts }`. `kinds[]` is `{ kind, count }`. `sources[]` is `{ id, name, count }`. `sources[].id` is the same string as a chat filter `sources` entry and as a citation's `source`. Empty slices are `[]`, not null. `POST /v1/chat` accepts optional `kinds` and `sources` string arrays. Unknown JSON fields are rejected. Omit a filter key when its array is empty. Do not send `topics`, `document_ids`, `language`, `provider`, `published_after`, or `published_before`.

Binding choices (later tasks copy only what they must obey):

- Chip label is `[n]` when the title is empty, otherwise `[n]` plus one space plus the trimmed title. Never a URL hostname.
- The card and the sources list use the first matching event for a chip, and the list shows every stored citation in arrival order. Match on `n` only.
- An unverified marker is a `<span>`, not a button and not a link. It has no `tabindex`.
- T29 owns `/read/{document_id}` and the original-page link. T28 chips and source rows are not anchors and do not call the router.
- Fence rule matches `internal/chat/verify.go`: split on `\n`; a line whose `trim()` starts with `` ``` `` toggles a fence and is not scanned; lines inside the fence are not scanned; `~~~` and single backticks are not fences. An unclosed fence skips the rest.
- Same-line prose around a chip is Vue text, not markdown, so the chip stays inline. A markdown segment that contains a newline goes through `MessageResponse`. Do not pass model text to `v-html`.
- Filters are composer state. They survive send and New conversation. Values are facet `kind` and source `id`. The button label for a source is `name`, or `id` when `name` is empty.
- Do not draw `topics` or `dates` from the facet response.

Key files:

- Copy into `web/src/components/ai-elements/inline-citation/` and `web/src/components/ai-elements/sources/`. The CLI also pulls registry dependencies (`badge`, `carousel`, and whatever `sources` declares, likely `collapsible`) into `web/src/components/ui/`. Notice: `web/src/components/ai-elements/NOTICE`.
- Edit the copied trigger: `web/src/components/ai-elements/inline-citation/InlineCitationCardTrigger.vue`. Edit the copied sources file whose template contains `<a` (the docs page names it `Source.vue`; the sources registry page was not opened in planning, so confirm the path after the CLI).
- New: `web/src/lib/citation-markers.ts`, `web/src/components/CitationChip.vue`, `web/src/components/CitedAnswer.vue`, `web/src/components/ChatFilters.vue`.
- Edit: `web/src/views/ChatView.vue`, `web/src/composables/useChat.ts`, `web/src/lib/api.ts`, `.cursor/rules/vue.mdc`.
- Tests: `web/src/lib/citation-markers.test.ts`, `web/src/components/CitationChip.test.ts`, `web/src/components/ChatFilters.test.ts`, plus cases in `web/src/composables/useChat.test.ts` and `web/src/views/ChatView.test.ts`.
- Leave `web/src/router.ts`, `web/src/views/Shell.vue`, `web/src/components/ai-elements/prompt-input/PromptInputSubmit.vue`, and `web/src/components/ai-elements/message/MessageResponse.vue` unchanged.
- Spoke: `.cursor/rules/vue.mdc`. Security spoke: `.cursor/rules/security.mdc` (bearer header already on `authHeaders()`; model strings stay Vue text).

Existing client to extend, not rewrite: `postChat`, `authHeaders`, `APIError`, `CitationPayload` in `web/src/lib/api.ts`. `useChat().send` is `send(text: string)` today. `ChatView` renders assistant prose with `MessageResponse` and ignores `message.citations`. The composer slot is `PromptInput` > `PromptInputTextarea` + `PromptInputSubmit`. `PromptInputFooter.vue` already exists and is unused.

Invariants:

- Yarn 4 via corepack. From `web/`: `yarn` and `yarn dlx` only. Never npm, npx, or pnpm.
- Pins stay: `vue@3.5.46`, `vue-router@5.6.1`, `vite@8.4.1`, `typescript@6.0.3`, `vue-tsc@3.3.14`. If a CLI rewrites `typescript` off `6.0.3`, put `6.0.3` back. Do not install TypeScript 7 in `web/`.
- Registry CLI is `shadcn-vue@2.9.0`, not `@latest`. Flags `-y` and `-o` are the documented add flags (`https://www.shadcn-vue.com/docs/cli`, opened for T27).
- Do not add the `ai` package, `@ai-sdk/*`, KaTeX, or Mermaid.
- System fonts only. No remote font, remote script, or analytics. Client fetches stay relative `/v1`. Do not read `TRIBUTARY_API_ORIGIN` in Vue code.
- The Go process does not serve the UI. Do not add `http.serve_web_ui` or `internal/webui`.
- No paid API. Tests stub `fetch`.
- Lefthook runs `make verify` on commit. Do not commit while a new test is still red. Stage named paths only. Never `git add -A`.
- Hover-card, button, and popover primitives are already under `web/src/components/ui/`. Button variants include `secondary` and size `xs`.

Upstream checked at planning: `https://registry.ai-elements-vue.com/inline-citation.json` and `https://www.ai-elements-vue.com/components/chatbot/inline-citation` (2026-12-03). The trigger prop is `sources: string[]` and the badge text is the first URL's hostname, or `unknown`. Registry dependencies: `hover-card`, `badge`, `carousel`. Runtime dependency named by the registry item: `@lucide/vue` (already installed). The registry has no version field. The sources docs page was not opened; treat its file layout as unverified until the CLI writes it. Edit by symbol, not by line number. If either registry URL 404s, stop. Do not write the components from memory.

### Steps

Work the slices in order. Each slice ends with its commit, and that commit must pass `make verify`.

#### S1 — Copy the citation components

1. From `web/`, copy the two registry items:

   ```bash
   yarn dlx shadcn-vue@2.9.0 add -y -o \
     https://registry.ai-elements-vue.com/inline-citation.json \
     https://registry.ai-elements-vue.com/sources.json
   ```

   → verify: `web/src/components/ai-elements/inline-citation/InlineCitationCardTrigger.vue` exists, and `web/src/components/ai-elements/sources/` contains a `.vue` file. `cd web && yarn typecheck` passes.

2. Repair the copy. If any new file imports `@repo/shadcn-vue/...`, rewrite `@repo/shadcn-vue/lib/utils` to `@/lib/utils` and `@repo/shadcn-vue/components/ui/` to `@/components/ui/`. `yarn remove` whichever of `ai`, `katex`, `@stream-markdown/math`, `@stream-markdown/mermaid`, and `mermaid` appear in `web/package.json`. If the CLI rewrites `web/vite.config.ts`, put back the `@` alias, the `/v1` and `/mcp` proxies, and the missing `/assets/*.*` 404. If `web/src/style.css` gains `@fontsource`, `fonts.googleapis`, or `fonts.gstatic`, delete those imports and keep `font-family: system-ui, sans-serif`. Append the two registry URLs to `web/src/components/ai-elements/NOTICE` under the existing Apache header, with the copy date 2026-12-03 and CLI `shadcn-vue@2.9.0`. Before editing `.cursor/rules/vue.mdc`, open `https://www.ai-elements-vue.com/components/chatbot/inline-citation` and `https://www.ai-elements-vue.com/components/chatbot/sources`. If `web/package.json` gained a dependency that `vue.mdc` does not already name, open that package's docs URL in this session and add the pin to the existing AI Elements bullet. Do not add a new bullet. Keep the spoke under 50 lines. The carousel package name is unverified until the CLI writes it. → verify: `rg -n "from ['\"]ai['\"]|@ai-sdk/|fontsource|fonts.googleapis" web/src web/package.json` prints nothing, `typescript` is still `6.0.3`, and `cd web && yarn typecheck` passes.

3. Commit S1 with the subject below. → verify: `make verify` is green.

#### S2 — Marker parser

4. Write `web/src/lib/citation-markers.test.ts` in the Node environment (no jsdom comment). It imports `splitCitationMarkers` and `citationLabel` from `web/src/lib/citation-markers.ts`. Create that module so the import resolves, with both functions returning empty results (`splitCitationMarkers` returns `[]`, `citationLabel` returns `''`). Cases:

   - `splitCitationMarkers('See [1] now.')` is markdown `See `, marker `n: 1`, markdown ` now.`.
   - `splitCitationMarkers('He wrote [1] "a short quote".')` has one marker `n: 1`, and the concatenated markdown text is `He wrote  "a short quote".`
   - A string whose lines are `before`, `` ``` ``, `code [1] stays`, `` ``` ``, `after [2]` yields one marker and its `n` is 2. The markdown text contains `code [1] stays`.
   - `splitCitationMarkers('```\n[1]\n')` (no closing fence) yields no marker, and the markdown text contains `[1]`.
   - `splitCitationMarkers('use ~~~ [1] here')` yields marker `n: 1`.
   - `splitCitationMarkers('`[1]`')` yields marker `n: 1`.
   - `splitCitationMarkers('See [1][2].')` yields markers 1 then 2.
   - `splitCitationMarkers('[12]')` yields marker `n: 12`.
   - `splitCitationMarkers('no [a] or [] or [ 1 ]')` yields no marker.
   - `citationLabel(1, 'River Notes')` is `[1] River Notes`. `citationLabel(2, '  ')` and `citationLabel(2, undefined)` are `[2]`.

   → verify: `cd web && yarn test src/lib/citation-markers.test.ts` fails because the segments are empty, not because the module is missing.

5. Implement the two functions. `splitCitationMarkers` returns `{ kind: 'markdown', text: string } | { kind: 'marker', n: number }`. Merge adjacent markdown pieces. Drop a markdown piece whose text is `''`. Scan with `/\[(\d+)\]/g` only on lines that are not fence delimiters and not inside a fence. `n` is `Number` of the digits. `citationLabel` follows the cases above. → verify: `cd web && yarn test src/lib/citation-markers.test.ts` passes.

6. Commit S2. → verify: `make verify` is green.

#### S3 — Chips and the sources list

7. Write the failing tests, then the components they import.

   - `web/src/components/CitationChip.test.ts` with `// @vitest-environment jsdom`. Mount `CitationChip` with citation `{ n: 1, quote: 'quoted span', title: 'River Notes', source: 'pg-1', published_at: '1912-01-01T00:00:00Z' }`. Expect a `button` whose text is `[1] River Notes`. Expect `wrapper.text()` to contain `quoted span`, `River Notes`, `pg-1`, and `1912-01-01T00:00:00Z`. Expect `wrapper.html()` not to match `/<a[\s>]/i`. Mount again with `{ n: 4, quote: 'q', title: '' }`. The button text is `[4]`. A citation whose quote is `<script>alert(1)</script>` does not produce a `<script` element (`wrapper.html()` does not match `/<script/i`) and `wrapper.text()` contains `alert(1)`.
   - Extend `web/src/views/ChatView.test.ts` with one test. Stub `fetch` the way the existing tests do. A URL starting with `/v1/facets` returns status 200 and `{ topics: [], sources: [{ id: 'pg-1', name: 'Public Domain Shelf', count: 1 }], kinds: [{ kind: 'book', count: 1 }], dates: [], counts: { documents: 1 } }` (so this test still passes after S4). `POST /v1/chat` returns token text `See [1] and [2].`, then citation `{ n: 1, quote: 'quoted span', title: 'River Notes', source: 'pg-1', published_at: '1912-01-01T00:00:00Z', document_id: 7 }`, then `done`. Submit `hello corpus`. Wait until the page contains `See`. Expect a button whose text is `[1] River Notes`. Expect the page text to contain `[2]`, `quoted span`, `See`, and `and`. No button's text is `[2]`, and `[2]` is not inside an `a`. The POST body is `{ message: 'hello corpus' }`. `wrapper.html()` does not match `/<script/i`.
   - In the existing "shows the question and the streamed answer" test, keep `expect(wrapper.text()).not.toContain('sealed citation quote')`. That answer's token text is `Kept`, which has no marker. Do not put the quote on the sources list.

   Create `CitationChip.vue` and `CitedAnswer.vue` as empty shells that render a `<div>` so the new tests compile and fail on the missing button. → verify: `cd web && yarn test src/components/CitationChip.test.ts src/views/ChatView.test.ts` fails because the chip button is missing, not because of a compile error.

8. Adapt the copied components, then implement the chip.

   - `InlineCitationCardTrigger.vue`: replace the `sources` prop and the hostname `computed` with a required `label: string` prop. Render `HoverCardTrigger` `as-child` around `Button` from `@/components/ui/button` with `type="button"`, `variant="secondary"`, `size="xs"`, and the button text `label`. Do not parse a URL and do not show `unknown`.
   - The sources file that renders an `<a>`: replace the anchor with a `<div>`. Delete `href`, `target`, and `rel`. Keep a `title` prop as Vue text. Add an optional `detail?: string` prop as Vue text. Do not navigate.
   - `CitationChip.vue` props: `citation: CitationPayload`. Button text is `citationLabel(citation.n, citation.title)`. Immediately after the button, a `<span class="sr-only">` contains, each as Vue text, the title (if non-empty), the source (if non-empty), the quote (if non-empty), and `published_at` (if non-empty). Set `aria-describedby` on the button to that span's id. Also render `InlineCitation` / `InlineCitationCard` / `InlineCitationCardTrigger` (`:label` is the same label) / `InlineCitationCardBody` / `InlineCitationSource` (`:title` and `:description` are title and source) / `InlineCitationQuote` (the quote slot). Do not pass `deep_link`. Do not use `v-html`. The button `@focus` sets a local `open` ref true; bind `:open` and `@update:open` on `InlineCitationCard` (those fall through to `HoverCard`).
   - `CitedAnswer.vue` props: `content: string`, `citations: CitationPayload[]`. Compute `splitCitationMarkers(content)`. A marker whose `n` equals some citation becomes `CitationChip` with the first match. Any other marker is `<span class="text-muted-foreground">[{{ n }}]</span>`. A markdown segment that includes `\n` is `MessageResponse` with `:content` set to that text. A markdown segment with no newline is `<span class="whitespace-pre-wrap">{{ text }}</span>`. Under the segments, when `citations.length > 0`, render the sources block from the exports in `web/src/components/ai-elements/sources/index.ts`. The docs snippet names them `Sources`, `SourcesTrigger` (prop `count`), and `SourcesContent`. If the CLI used other names, use those exports. The trigger's visible text is `Sources (N)` with N the citation count. Each row uses the adapted source component: title is `citationLabel(n, title)`, detail is `source`. Do not pass a URL. Rows are not links.

   In `ChatView.vue`, replace the assistant `MessageResponse` with `CitedAnswer` bound to `message.content` and `message.citations`. Leave user text as `{{ message.content }}`. Leave Copy writing the raw `message.content`. → verify: the two test files from step 7 pass, and `cd web && yarn typecheck` passes.

9. Commit S3. → verify: `make verify` is green.

#### S4 — Kind and source filters

10. Add the failing filter tests before the production edit.

    - In `web/src/composables/useChat.test.ts`, add a case that calls `send('question', { kinds: ['book'], sources: ['pg-1'] })` and expects the POST body `{ message: 'question', kinds: ['book'], sources: ['pg-1'] }`. Add a case that calls `send('question', { kinds: [], sources: [] })` and expects `{ message: 'question' }` with no `kinds` and no `sources`. The existing one-argument `send` cases stay as they are.
    - `web/src/components/ChatFilters.test.ts` with `// @vitest-environment jsdom`. Mount a tiny parent that holds `selectedKinds` and `selectedSources` as refs, renders `ChatFilters`, and on `toggleKind` / `toggleSource` adds the string when it is absent and removes it when it is present. Pass kinds `[{ kind: 'book', count: 1 }]` and sources `[{ id: 'pg-1', name: 'Public Domain Shelf', count: 1 }, { id: 'pg-2', name: '', count: 1 }]`. Expect buttons whose text is `book`, `Public Domain Shelf`, and `pg-2`, each with `aria-pressed="false"`. Click `book`. That button is `aria-pressed="true"` and the parent ref is `['book']`. Click `book` again. It is `aria-pressed="false"` and the ref is `[]`. `ChatFilters` itself does not keep a copy of the selection.
    - In `web/src/views/ChatView.test.ts`, add a test. `GET /v1/facets` returns `{ topics: [], sources: [{ id: 'pg-1', name: 'Public Domain Shelf', count: 1 }], kinds: [{ kind: 'book', count: 1 }], dates: [], counts: { documents: 1 } }`. Click `book` and `Public Domain Shelf`, submit `hello`, and expect the POST body `{ message: 'hello', kinds: ['book'], sources: ['pg-1'] }`. Click `book` again, submit `again`, and expect `{ message: 'again', sources: ['pg-1'] }`. A second test: `GET /v1/facets` returns HTTP 500 JSON `{ "error": "unavailable", "message": "facets down" }`. The page contains `Could not load filters`. Submit `hello` and expect the body `{ message: 'hello' }`.
    - Update every existing `fetch` stub in `ChatView.test.ts` so a URL starting with `/v1/facets` returns that same facets JSON with status 200. Leave chat and conversation responses as they are.

    Create `ChatFilters.vue` as an empty `<div>` so the new component test compiles. → verify: `cd web && yarn test src/composables/useChat.test.ts src/components/ChatFilters.test.ts src/views/ChatView.test.ts` fails because the POST body has no `kinds`, or because the `book` button is missing. Not because a test file fails to compile.

11. Implement filters.

    - `listFacets()` in `web/src/lib/api.ts` fetches `GET /v1/facets` with `authHeaders()` and returns the JSON. On `!res.ok`, throw `readAPIError`. Types: `kinds: { kind: string; count: number }[]`, `sources: { id: string; name: string; count: number }[]`, plus `topics`, `dates`, and `counts` so the response assigns. Do not call this from `useChat`.
    - `PostChatInput` gains optional `kinds?: string[]` and `sources?: string[]`. `postChat` copies each onto the body only when `length > 0`.
    - `send(text: string, filters?: { kinds?: string[]; sources?: string[] })` passes those arrays through. Do not store them on the message.
    - `ChatFilters.vue` props: `kinds`, `sources`, `selectedKinds: string[]`, `selectedSources: string[]`. Emits `toggleKind` and `toggleSource` with the string. Two groups, `role="group"`, accessible names `Kind` and `Source`. Each control is `button type="button"` with `:aria-pressed` true when selected. Kind text is `kind`. Source text is `name` when `name.trim()` is non-empty, otherwise `id`.
    - `ChatView` loads facets on mount. On failure set a string `Could not load filters` and render it in an element with `role="alert"`. On success, render `ChatFilters` inside `PromptInputFooter`, with `PromptInputSubmit` still that footer's other child. `PromptInputTextarea` stays a direct child of `PromptInput`. Selected arrays live in the view. `onSubmit` passes them to `send` when not streaming. Do not clear them in `newConversation`. Do not show topics or dates.

    → verify: the three test files from step 10 pass, and `cd web && yarn typecheck` passes.

12. Commit S4. → verify: `make verify` is green, and `rg -n "serve_web_ui|internal/webui" --glob '*.go'` prints nothing.

### Tests to add

- `citation-markers.test.ts`: marker split, quote text stays in the markdown pieces, fence and unclosed fence skip `[n]`, `~~~` and inline backticks do not, `[12]` and adjacent markers, `citationLabel`.
- `CitationChip.test.ts`: button text is `[n]` plus title, description contains quote, title, source, and the raw `published_at`, no anchor, a quote of `<script>` is not an element.
- `ChatView.test.ts`: `See [1] and [2].` renders the chip button and a non-button `[2]`; the quote is on the page; the no-marker answer still hides `sealed citation quote`; selected kind and source are on the next POST; clearing the kind omits `kinds`; a facets failure shows `Could not load filters` and still sends `{ message }`.
- `useChat.test.ts`: filters are copied when non-empty and omitted when empty. Existing one-argument sends stay `{ message }` or `{ message, conversation_id }`.
- `ChatFilters.test.ts`: kind button, source name, empty name falls back to id, click toggles.
- Do not edit `postChat.test.ts`.

### Commit subjects

1. `F04 T28 S1 Copy the inline citation components.`
2. `F04 T28 S2 Parse citation markers outside fences.`
3. `F04 T28 S3 Show chips for verified citations.`
4. `F04 T28 S4 Send kind and source chat filters.`

### Verify commands

- `make verify`
- `cd web && yarn test`
- `cd web && yarn typecheck`

### Risks / pitfalls

- The registry trigger labels the chip with a URL hostname. Leaving that computed in place violates F04 D6. Step 8 deletes it.
- `MessageResponse` is a block (`size-full`). Putting one around each half of a sentence drops the chip onto its own line. Single-line segments stay Vue text spans for that reason. A newline segment still goes through `MessageResponse`, so fences keep escaping `<`.
- Hover card content is portaled and unmounted while closed. The quote, title, source, and date that the test reads are the always-mounted `sr-only` span. The hover card slot gets the same strings.
- `ChatView` fetch stubs answer every non-chat URL with the conversation list. After step 11, mount calls `GET /v1/facets`. Step 10 updates those stubs first so the failure is the missing filter, not a crash on `kinds` of undefined.
- `postChat` must omit empty arrays. An empty `kinds: []` is a behavior change the existing tests reject.
- The server rejects unknown body fields. Do not send `topics` or a `filters` object.
- Kind values that are not in the facet list can 400. The buttons only emit values from the response.
- `Source` as an `<a href>` navigates. T29 is the task that opens a passage. Step 8 removes the anchor.
- The CLI may rewrite `vite.config.ts` and may add a font. Step 2 puts the proxy and the system font back.
- Copy keeps writing the raw assistant string, including `[n]`. Do not copy the chip label instead.
- jsdom will not execute a `<script>` element. Assert the html string.

### Pause points

- none

### Out of scope

- T29 source pane, `/read/{document_id}`, scrolling to a span, and any "Open original" link. Do not call `getDocument`, `getDocumentContent`, or `expandChunk`.
- T30–T33 playback, search results, Playwright, and timed samples.
- F05 accounts and sign-in. The dev token popover stays the auth UI.
- Changing `POST /v1/chat`, SSE names, OpenAPI, or the Go verifier.
- Sending `topics`, `document_ids`, `language`, `provider`, or published date filters.
- Rendering `warning` and `error` on the message. T27 stored them and left them off the screen.
- Nuxt, the Vercel AI SDK, a git submodule, or a re-sync script.
- Editing `.cursor/rules/decisions.mdc`, `docs/`, or `README.md`.

### Execute model recommendation

- medium/small — the registry command, the fence algorithm, the label rule, the request-body rule, and the commit subjects are fixed in this plan.

## Test Plan

- Parser tests: `[n]` becomes a chip; `[n]` inside a fence does not; an unknown `n` is muted; quotes remain in the rendered prose.
- Filters test: selected kind and source appear on the chat request body and absent filters are omitted.
- Commands: `make verify` (lint + tests, and the web build once `web/` exists)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] A streamed answer shows a chip for each verified citation and a muted marker for any `[n]` that was not verified.
- [x] The hover card shows that citation's quote, title and source.
- [x] Choosing a kind or source filter changes the next chat request's filters.
- [x] Tests added or updated for new behavior
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `F04 T28 Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

- Presence check: `Makefile` `verify` target, `lefthook.yml`, `.golangci.yml` present.
- `make verify` green before each commit (lint, Go tests, web tests, web build, Go build).
- `cd web && yarn test` and `cd web && yarn typecheck` green for the marker, chip, and filter slices.
- Behavior tests failed first on empty marker segments, a missing chip button, and a chat body with no `kinds`.
- `rg -n "serve_web_ui|internal/webui" --glob '*.go'` matches only existing negative tests (`f04_web_origin_test.go`, `config_test.go`). No UI embed was added.
- Close-out `make verify` green on 2026-12-03 (golangci-lint 0 issues, `go test` cached ok, Vitest 65 passed, web production build, `go build`). Toolchain present: root `Makefile` `verify`, `lefthook.yml` runs `make verify`, `.golangci.yml`.
- Definition of done: acceptance criteria checked. Marker splits, chip text, the muted `[n]`, the quote, kind and source filters, and the facets failure were exercised by Vitest (jsdom for the chip, filters, and chat view). Those behavior tests were written to fail before the production edit. Subjects S1–S5 match the machine check. The diff stays in the web app. No debug output or secrets. The slice calls the existing `POST /v1/chat` and `GET /v1/facets`. No config or migration change. The SSE and JSON contracts are unchanged.
- Security: model strings and facet labels are Vue text. The chip and source row are not anchors. `GET /v1/facets` and chat keep the existing bearer header. Filter values are the facet `kind` and source `id`, and empty arrays are omitted. Strings are not passed to a shell. `embla-carousel-vue` is already named in `vue.mdc` with its docs URL. No irreversible step. Revertible with `git revert`.
- Observability: nothing to observe — this task is browser UI on the web origin T26 already runs, and it does not add a server, daemon, or worker.
- Docs: getting started, the README, and `FUTURE.md` do not state a command, flag, route, or default this task made false. Getting started still says book citations open `/read/{document_id}`; that route is still the shell, and this task did not change it.

## Files Modified

- `.cursor/rules/vue.mdc`
- `planning/phases/INDEX.md`
- `planning/phases/T28-inline-citations.md`
- `web/package.json`
- `web/yarn.lock`
- `web/src/components/ai-elements/NOTICE`
- `web/src/components/ai-elements/inline-citation/`
- `web/src/components/ai-elements/sources/`
- `web/src/components/ui/badge/`
- `web/src/components/ui/carousel/`
- `web/src/components/ui/collapsible/`
- `web/src/lib/citation-markers.ts`
- `web/src/lib/citation-markers.test.ts`
- `web/src/lib/api.ts`
- `web/src/components/CitationChip.vue`
- `web/src/components/CitationChip.test.ts`
- `web/src/components/CitedAnswer.vue`
- `web/src/components/ChatFilters.vue`
- `web/src/components/ChatFilters.test.ts`
- `web/src/composables/useChat.ts`
- `web/src/composables/useChat.test.ts`
- `web/src/views/ChatView.vue`
- `web/src/views/ChatView.test.ts`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F04 T28 S1 Record the operating files and phase stubs. | a8a2c7e |
| S2 | F04 T28 S2 Copy the inline citation components. | 56c3662 |
| S3 | F04 T28 S3 Parse citation markers outside fences. | 67ae93e |
| S4 | F04 T28 S4 Show chips for verified citations. | 62101f2 |
| S5 | F04 T28 S5 Send kind and source chat filters. | 085959e |
| S6 | F04 T28 S6 Record close-out for inline citations. | — |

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

Open `http://127.0.0.1:5173/`. Paste the development token if the Access token field is empty. After facets load, the composer shows Kind and Source groups. Each control is a button. Click a kind and a source, ask a question, and the next `POST /v1/chat` body includes those `kinds` and `sources` values. Click the kind again and the next body omits `kinds`. A failed facets request shows `Could not load filters` and the question still sends `{ message }`.

The bundled fake answer has no `[n]`, so that transcript stays plain prose. When an answer contains a verified marker, it is a button labeled `[n]` plus the title. The quote stays in the sentence. Hover shows the quote, title, source, and raw date. A marker with no citation event is muted text, not a button and not a link. `Sources (N)` lists the same citations. Copy still writes the raw answer, including `[n]`. Chips do not open `/read`.

## Learnings

- Dialectic: nothing to capture. The session was routine. Graph current at `085959e`. Mode A had no debugging trigger. Mode B: `vue.mdc` already names `inline-citation`, `sources`, the carousel pin, and the docs URLs. Hostname labels, anchors, fence markers, empty filter arrays, and raw model text are refused by the Vitest files inside `make verify`. No spoke edit. `vue.mdc` is under the size limit and was verified in 2026-12. No page stated a fact this diff made false.

## Reality notes

Checked on 2026-12-03 after T27. `/` is `ChatView`: a conversations sidebar, the transcript, and the composer. `/search` and `/read/:id` still render `Shell.vue`. `useChat` stores each `citation` event on the assistant message and does not render it. `send` does not pass `kinds` or `sources`. Assistant prose goes through `MessageResponse`, which escapes `<` and limits link protocols to `http` and `https`. User text is Vue text.

Checked again on 2026-12-03 at `efc60e1` while planning T28. There is no `inline-citation` or `sources` component and no `GET /v1/facets` client. Hover-card and button primitives are already in `web/src/components/ui/`. The server emits a citation only for a verified pair and leaves unmatched `[n]` in the token text. `POST /v1/chat` already accepts `kinds` and `sources`. The inline-citation registry trigger labels the badge with a URL hostname. The sources registry page was not opened in this session.
