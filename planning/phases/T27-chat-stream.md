# T27 — Chat stream

**Status**: Done
**Feature**: F04
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T26
**Next**: T28
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: ask → streamed answer. Copy the AI Elements Vue chat components into the repo and drive them with our own composable on the existing SSE protocol. The user can ask, watch tokens arrive, stop a stream, copy an answer, switch conversations, and set the dev token. Citation chips and the source pane are the next tasks.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-02 | created | — | Pending | stub seeded for the Vue web app | |
| 2026-12-02 | planned | Pending | Planned | execution plan S1–S4 | autonomous planner |
| 2026-12-02 | started | Planned | InProgress | operating files first; product slices follow | task-2-execute |
| 2026-12-03 | completed | InProgress | Done | /task-3-complete | task-3-complete |

## Requirements

- [x] Copy `conversation`, `message`, `prompt-input`, `shimmer`, `loader` and `suggestion` from the AI Elements Vue registry into `web/src/components/ai-elements/`. Record the registry version. Ship the Apache-2.0 notice. Drop the `ai` package import for a local role type. Drop mermaid and KaTeX from the message markdown renderer (F04 D2, D3, D4).
- [x] A `useChat` composable posts to `/v1/chat` and handles `meta`, `status`, `token`, `citation`, `warning`, `error` and `done`, plus abort on stop (F04 D3, D15).
- [x] Conversation sidebar from `GET /v1/conversations`. Opening `?conversation_id=` loads history and must not wipe an answer that is already streaming (F04 D5).
- [x] Stop and copy controls. Status uses the shimmer. The dev token lives in a header popover and auto-fills `dev` on localhost (F04 D15).
- [x] Model prose renders as markdown and does not inject HTML (F04 Quality bar).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

Superseded by the execution plan below. Follow that plan, not these notes.

### Size note

The title is one capability. The requirements are five behavior bullets and the work stays in the web app. No task split. Slices S1–S4 stay inside T27. Do not open a new task and do not start T28.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-02
**Codebase snapshot:** branch `T27-chat-stream` at `18065efe40ce7c29c2e0c571fe3c70cd150fa81c` (`F04 T26 S8 Record close-out for the Vue app skeleton.`), opened off `T26-app-skeleton`. Do not recreate the branch and do not reset it. The next slice is S1.
**Feature:** F04
**Execute model:** medium/small
**Behavior change:** yes
**Irreversible:** no

### Context for executor

`/` becomes the chat screen. The user asks a question, sees that question immediately, and sees the assistant answer grow as `token` events arrive. Stop aborts the request. Copy writes the assistant text to the clipboard. A sidebar lists conversations. `?conversation_id=` loads one. The dev token sits in a header popover and becomes `dev` on localhost when the store is empty. Citation chips, facet filters, the source pane, and search results are later tasks. Do not start T28 or F05.

The API already implements the contract. Do not change Go, OpenAPI, SSE event names, or `web/src/lib/api.ts` request bodies. `postChat` already POSTs `{ message, conversation_id? }` to `/v1/chat` with `Accept: text/event-stream` and an `AbortSignal`. `feedSSE` parses each event and puts the JSON value on `SSEMessage.data`. Do not `JSON.parse` that field again. A non-JSON `data` line is dropped before `onEvent`. Heartbeat comments (`: heartbeat`) are dropped by `feedSSE`.

Wire events, already parsed:

| `event` | `data` fields to read | What to do |
| --- | --- | --- |
| `meta` | `conversation_id` string, `message_id` string | Store the conversation id. Set the live assistant message id to `message_id`. |
| `status` | `phase`: `searching`, `reading`, or `writing` | Store that phase. Ignore any other phase. |
| `token` | `text` string | Append `text` to the live assistant message. A missing `text` adds nothing. |
| `citation` | `n` number, `quote` string, plus the optional `CitationPayload` fields | Push one citation onto the live assistant message. Do not render it. |
| `warning` | `message` string | Store it on the live assistant message. A later warning replaces it. |
| `error` | `code` string, `message` string | Store `message`, or `code` when `message` is empty. This is not the JSON error shape `{ error, message }`. |
| `done` | ignore | The stream ending is enough. Do not show usage. |
| anything else | | Ignore. |

`GET /v1/conversations?limit=20` returns `{ conversations: [{ id, created_at, updated_at }] }`. There is no title. `GET /v1/conversations/{id}` returns `{ id, created_at, updated_at, messages }`. Each message has `id`, `role` (`user` or `assistant`), `content`, `created_at`, and optional `citations`. Pre-stream failures throw `APIError` (`status`, `code`, `message`) and are not SSE. Auth is `Authorization: Bearer` from `getToken()` (`sessionStorage` key `tributary.auth_token`). Sends stay relative `/v1/...`.

Binding choices (later tasks copy only what they must obey):

- Chat is route `/` with query `conversation_id`. `/search` and `/read/:id` stay on `Shell.vue`.
- A history load started before `send` must not replace the transcript, even if it resolves after the stream has finished. `send` bumps a generation counter. `loadConversation` applies a response only when its counter still matches and `streaming` is false.
- While `streaming` is true, choosing another conversation does nothing. New conversation aborts the stream, then clears the transcript, the id, and the query.
- User text is rendered as Vue text (`{{ }}`), not markdown. Assistant text goes through `MessageResponse`, which escapes `<` and limits link protocols to `http` and `https`.
- Do not add the `ai` package, `@ai-sdk/*`, KaTeX, or Mermaid. Do not send `kinds`, `topics`, `sources`, or any other filter. Do not draw citation chips.
- Autofill token `dev` only when the stored token is empty and `location.hostname` is `localhost` or `127.0.0.1`. Never log the token, the `Authorization` header, or the message body.

Key files:

- Copy into `web/src/components/ai-elements/` and `web/src/components/ui/` (shadcn pieces the registry pulls). Notice: `web/src/components/ai-elements/NOTICE`. Local types: `web/src/components/ai-elements/local-ai.ts`.
- Edit the copied `message/MessageResponse.vue`, `message/useMarkdownExtensions.ts`, `message/Message.vue`, `message/MessageBranchSelector.vue`, `prompt-input/PromptInputSubmit.vue`, `prompt-input/types.ts`.
- New: `web/src/components/ai-elements/message/model-markdown.ts`, `web/src/composables/useChat.ts`, `web/src/views/ChatView.vue`, `web/src/components/TokenPopover.vue`, `web/src/lib/dev-token.ts`.
- Tests: `web/src/components/ai-elements/message/model-markdown.test.ts`, `web/src/composables/useChat.test.ts`, `web/src/views/ChatView.test.ts`, `web/src/components/TokenPopover.test.ts`, `web/src/lib/dev-token.test.ts`.
- Wire `web/src/router.ts` and `web/src/App.vue`. Leave `web/src/views/Shell.vue` as it is.
- Config the CLI may touch: `web/package.json`, `web/yarn.lock`, `web/components.json`, `web/vite.config.ts`, `web/src/style.css`, `web/vitest.config.ts`, `web/tsconfig.node.json`.
- Spoke: `.cursor/rules/vue.mdc`.

Existing client to call, not rewrite: `postChat`, `listConversations`, `getConversation`, `getToken`, `setToken`, `APIError`, `CitationPayload`, `ConversationSummary`, `ConversationMessage` in `web/src/lib/api.ts`. `feedSSE` in `web/src/lib/sse.ts`.

Invariants:

- Yarn 4 via corepack. From `web/`: `yarn` and `yarn dlx` only. Never npm, npx, or pnpm.
- Pins already in the app stay: `vue@3.5.46`, `vue-router@5.6.1`, `vite@8.4.1`, `typescript@6.0.3`, `vue-tsc@3.3.14`. If a CLI rewrites `typescript` off `6.0.3`, put `6.0.3` back. Do not install TypeScript 7 in `web/`.
- Registry CLI is `shadcn-vue@2.9.0`, not `@latest`. Flags `-y` and `-o` are the documented add flags (`https://www.shadcn-vue.com/docs/cli`, opened 2026-12-02).
- Runtime pins to write after the CLI, from the npm registry on 2026-12-02: `vue-stream-markdown@2.2.0`, `@stream-markdown/code@2.2.0`, `@vueuse/core@15.1.0`, `vue-stick-to-bottom@1.0.1`, `motion-v@2.13.0`, `nanoid@6.0.2`. Dev pins: `@vue/test-utils@2.6.0`, `jsdom@31.0.1`. If one of these versions does not resolve, stop. Do not pick a newer major.
- System fonts only. Light and dark follow `prefers-color-scheme`. No remote font, remote script, or analytics.
- Client fetches stay relative. Do not read `TRIBUTARY_API_ORIGIN` in Vue code.
- The Go process does not serve the UI. Do not add `http.serve_web_ui` or `internal/webui`.
- No paid API. Tests stub `fetch`.
- Lefthook runs `make verify` on commit. Do not commit while a new test is still red. Stage named paths only. Never `git add -A`.

Upstream source checked at planning, commit `ef595379fb6678c36dec9a453e8e3302a295a52b` of `vuepont/ai-elements-vue`. The live registry has no version field and was not byte-compared to that commit except `useMarkdownExtensions.ts`. Edit by symbol, not by line number. If the registry 404s, stop. Do not write the components from memory.

### Steps

Work the slices in order. Each slice ends with its commit, and that commit must pass `make verify`.

#### S1 — Copy the chat components

1. From `web/`, copy the six registry items. Do not add `inline-citation` or `sources`.

   ```bash
   yarn dlx shadcn-vue@2.9.0 add -y -o \
     https://registry.ai-elements-vue.com/conversation.json \
     https://registry.ai-elements-vue.com/message.json \
     https://registry.ai-elements-vue.com/prompt-input.json \
     https://registry.ai-elements-vue.com/shimmer.json \
     https://registry.ai-elements-vue.com/loader.json \
     https://registry.ai-elements-vue.com/suggestion.json
   ```

   → verify: `web/src/components/ai-elements/conversation/Conversation.vue`, `message/Message.vue`, `prompt-input/PromptInput.vue`, `shimmer/Shimmer.vue`, `loader/Loader.vue`, and `suggestion/Suggestion.vue` exist.

2. Pin the runtime packages and drop the forbidden ones. From `web/`: `yarn add vue-stream-markdown@2.2.0 @stream-markdown/code@2.2.0 @vueuse/core@15.1.0 vue-stick-to-bottom@1.0.1 motion-v@2.13.0 nanoid@6.0.2`. Then `yarn remove` whichever of `ai`, `katex`, `@stream-markdown/math`, `@stream-markdown/mermaid`, and `mermaid` appear in `web/package.json`. → verify: `rg -n '"ai"|"katex"|"mermaid"|"@stream-markdown/math"|"@stream-markdown/mermaid"' web/package.json` prints nothing, and `typescript` is still `6.0.3`.

3. Repair the copy. Replace every `from 'ai'` and `from "ai"` with `web/src/components/ai-elements/local-ai.ts`:

   ```ts
   export type ChatRole = 'system' | 'user' | 'assistant'

   export type ChatStatus = 'submitted' | 'streaming' | 'ready' | 'error'

   export type FileUIPart = {
     type: 'file'
     mediaType: string
     filename?: string
     url: string
     providerMetadata?: unknown
   }
   ```

   `Message.vue` and `MessageBranchSelector.vue` use `ChatRole` where they used `UIMessage['role']`. `PromptInputSubmit.vue` uses `ChatStatus`. `prompt-input/types.ts` uses `FileUIPart`. If typecheck reports another field those files read on `FileUIPart`, add that field to this local type. Do not install `ai`. In `useMarkdownExtensions.ts`, delete the `math` and `mermaid` imports and the `math` and `mermaid` keys. Keep `code: code()`. In `MessageResponse.vue`, delete `import 'katex/dist/katex.min.css'`. Leave the `:content="md"` binding for S2. If any file still imports `@repo/shadcn-vue/...`, rewrite `@repo/shadcn-vue/lib/utils` to `@/lib/utils` and `@repo/shadcn-vue/components/ui/` to `@/components/ui/`. → verify: `rg -n "from ['\"]ai['\"]|@ai-sdk/|katex|mermaid" web/src web/package.json` prints nothing.

4. Undo CLI damage. `web/src/style.css` keeps `@import "tailwindcss"`, the shadcn import, `@custom-variant dark (@media (prefers-color-scheme: dark));`, and `font-family: system-ui, sans-serif`. Delete any `@fontsource`, `fonts.googleapis`, or `fonts.gstatic` import. `web/vite.config.ts` must still alias `@` to `./src`, proxy `/v1` and `/mcp`, and 404 a missing `/assets/*.*` file. Open the installed file that `vue-stream-markdown/index.css` resolves to. If that file contains `http://` or `https://`, delete the `MessageResponse.vue` import of it. Write `web/src/components/ai-elements/NOTICE` with `Copyright 2025 cwandev`, Apache License 2.0, `https://www.apache.org/licenses/LICENSE-2.0`, the six registry URLs, CLI `shadcn-vue@2.9.0`, and the copy date. The registry has no version field. Before editing `.cursor/rules/vue.mdc`, open `https://www.ai-elements-vue.com/overview/introduction`, `https://github.com/vuepont/ai-elements-vue/blob/ef595379fb6678c36dec9a453e8e3302a295a52b/LICENSE`, `https://docs-vue-stream-markdown.netlify.app/config/security`, `https://docs-vue-stream-markdown.netlify.app/feature/html-rendering`, and `https://vueuse.org/guide/`. Add one short bullet: the copied components, the Apache notice path, the pinned packages above, and those URLs. Keep the spoke under 50 lines. → verify: `rg -n "fontsource|fonts.googleapis|fonts.gstatic" web/src web/package.json` prints nothing, and `cd web && yarn typecheck` passes.

5. Commit S1 with the subject below. → verify: `make verify` is green.

#### S2 — Model prose does not inject HTML

6. Add devDependencies from `web/`: `yarn add -D @vue/test-utils@2.6.0 jsdom@31.0.1`. Point `web/vitest.config.ts` at the Vue plugin and the `@` alias (copy the alias from `web/vite.config.ts`; do not import that file). Keep `environment: 'node'` and the existing `include`. Add `vitest.config.ts` to the `include` array in `web/tsconfig.node.json`. Open `https://test-utils.vuejs.org/guide/` and `https://vitest.dev/guide/environment.html`, then add those two dev pins and the two URLs to the `vue.mdc` bullet. → verify: `cd web && yarn test` still passes the existing files.

7. Write `web/src/components/ai-elements/message/model-markdown.test.ts` with first line `// @vitest-environment jsdom`. Mount `MessageResponse` with prop `content` set to `` `<script>alert(1)</script>` ``. Expect `wrapper.html()` not to match `/<script/i`, and `wrapper.text()` to contain `alert(1)`. Mount again with `` `[go](javascript:alert(1))` `` and expect `wrapper.html()` not to match `/javascript:/i`. → verify: `cd web && yarn test src/components/ai-elements/message/model-markdown.test.ts` fails because the html still contains `<script` or `javascript:`. If both assertions already pass, do not skip step 8. Add the unit assertion in step 8 anyway.

8. Add `web/src/components/ai-elements/message/model-markdown.ts` exporting `escapeModelHtml` and `modelHardenOptions`. `escapeModelHtml` replaces every `<` with `&lt;`. `modelHardenOptions` is `HardenOptions` from `vue-stream-markdown`: `allowedProtocols: ['http', 'https']`, `allowedLinkPrefixes: ['*']`, `allowedImagePrefixes: []`, `allowDataImages: false`. In `MessageResponse.vue`, pass `:content="escapeModelHtml(md)"` and `:harden-options="modelHardenOptions"`. Do not pass a `components` map. If an empty image prefix is ignored and an `http` image still renders, set `allowedImagePrefixes` to `['https://blocked.invalid/']`. Add a unit assertion that `escapeModelHtml('<script>alert(1)</script>')` is `'&lt;script>alert(1)&lt;/script>'`. → verify: `cd web && yarn test src/components/ai-elements/message/model-markdown.test.ts` passes, and `cd web && yarn typecheck` passes.

9. Commit S2. → verify: `make verify` is green.

#### S3 — `useChat`

10. Write `web/src/composables/useChat.test.ts` in the Node environment (no jsdom comment). Stub `sessionStorage` the way `web/src/lib/postChat.test.ts` does, call `setToken('dev')`, and stub `fetch`. Also write `web/src/composables/useChat.ts` with a `useChat()` whose `send` returns without calling `fetch` and whose `messages` stay empty. The test file must import that function so the failure is the assertion, not a missing module. Cases:

    - Stream `meta` `{conversation_id:"c1",message_id:"m1"}`, `token` `{text:"Hel"}`, `token` `{text:"lo"}`, `warning` `{message:"provider_fallback"}`, `citation` `{n:1,quote:"quoted words",document_id:7}`, `done` `{usage:{input_tokens:0,output_tokens:0,reasoning_tokens:0,cached_input_tokens:0},model:"",provider:""}`. After `send('  question  ')`, the user message content is `question`, the assistant content is `Hello`, `conversationId` is `c1`, the assistant id is `m1`, `warning` is `provider_fallback`, and `citations[0].quote` is `quoted words`. The POST body is `{ message: "question" }` with no filter fields. `Authorization` is `Bearer dev`.
    - A later stream whose body also has `conversation_id` already set sends `conversation_id` on the next POST.
    - An SSE `error` event `{code:"answer_failed",message:"answer failed"}` sets the assistant error to `answer failed` and does not throw.
    - A `fetch` response of HTTP 401 JSON `{error:"unauthorized",message:"missing or invalid token"}` sets that message on the assistant error.
    - Abort: the chat response writes one `token` of `Part` and then stays open until `init.signal` aborts, then errors the stream with `DOMException` name `AbortError`. Start `send`, wait until some message content contains `Part`, call `stop()`, await `send`. `streaming` is false, the content still contains `Part`, and the signal is aborted.
    - Late load: `GET /v1/conversations/abc` waits on a deferred promise. Call `loadConversation('abc')` without awaiting. Await `send('question')` against a stream whose token text is `Kept`. Hold the assistant object. Resolve the GET with `{ id:"abc", created_at:"", updated_at:"", messages:[{ id:"old", role:"assistant", content:"Old", created_at:"" }] }`. Await the load. `messages` still contains that same object, and some content contains `Kept`.

    → verify: `cd web && yarn test src/composables/useChat.test.ts` fails because the assistant content is empty, not because the module is missing.

11. Implement `useChat`. Return `messages`, `conversationId`, `streaming`, `conversations`, `listLoading`, `listError`, `loadError`, `refreshConversations`, `loadConversation`, `send`, `stop`, and `newConversation`. Message shape: `{ id, role: 'user' | 'assistant', content, citations, warning, error, phase, streaming }`. `send` trims, ignores an empty string, returns immediately if `streaming` is already true, increments the load generation, sets `streaming` true, pushes the user message and a distinct assistant object, and mutates that assistant object in `onEvent`. Pass `conversationId` to `postChat` only when it is non-empty. Pass one `AbortController` signal. On `AbortError`, keep the partial text and do not set `error`. On `APIError`, set `error` to `err.message`. In `finally`, set `streaming` false and call `refreshConversations`. `stop` aborts the controller. `loadConversation` captures the generation before `getConversation`. It writes `messages` only when the generation still matches and `streaming` is false. A stale or in-flight response is ignored, including its error. Map stored `role` `assistant` to `assistant` and anything else to `user`. `newConversation` calls `stop`, bumps the generation, and clears the id, the messages, and `loadError`. `refreshConversations` fills `conversations` from `listConversations()` and on failure sets `listError` to the `APIError` message or `Could not list conversations`. Do not read the token in this file. Do not call `console`. → verify: `cd web && yarn test src/composables/useChat.test.ts` passes.

12. Commit S3. → verify: `make verify` is green.

#### S4 — Chat screen

13. Write the failing view tests, then the empty components they import.

    - `web/src/lib/dev-token.test.ts`: `shouldAutofillDevToken('127.0.0.1', '')` and `shouldAutofillDevToken('localhost', '')` are true. `shouldAutofillDevToken('127.0.0.1', 'other')` and `shouldAutofillDevToken('example.com', '')` are false.
    - `web/src/components/TokenPopover.test.ts` with `// @vitest-environment jsdom`. Stub `sessionStorage`. Mount the popover with hostname `127.0.0.1` and an empty store. `getToken()` is `dev`. A second mount with hostname `example.com` and an empty store leaves the token empty. A stored value `other` on `127.0.0.1` stays `other`. The control's accessible name is `Access token`.
    - `web/src/views/ChatView.test.ts` with `// @vitest-environment jsdom`, the real `router` installed, and `router.push('/')`. Stub `fetch` and `sessionStorage`, `setToken('dev')`. `GET /v1/conversations?limit=20` returns `{ conversations: [{ id: "abc", created_at: "2026-01-01T00:00:00Z", updated_at: "2026-01-02T00:00:00Z" }] }`. `POST /v1/chat` returns `meta` `c1`/`m1` and token `Kept`, then `done`. Set the textarea whose placeholder is `What would you like to know?` to `hello corpus` and submit its form. The page text contains `hello corpus` and `Kept`. The POST body has no filter fields. Click the button named `Copy` and expect `navigator.clipboard.writeText` to have been called with `Kept`. A second test uses a stream that stays open after token `Part`. After `Part` is visible, click the button named `Stop`. The signal aborts and `Part` remains. Clicking the button `What subjects are in the corpus?` POSTs that string. The sidebar text includes `Conversations`. A citation quote that was not in the token text is absent from `wrapper.text()`.

    → verify: `cd web && yarn test src/views/ChatView.test.ts src/components/TokenPopover.test.ts src/lib/dev-token.test.ts` fails because the chat route still renders `Shell` (no placeholder textarea) or the popover is missing. Not because the test files fail to compile.

14. From `web/`, `yarn dlx shadcn-vue@2.9.0 add popover -y`. Implement the screen.

    - `shouldAutofillDevToken` lives in `web/src/lib/dev-token.ts` and follows the cases above.
    - `TokenPopover.vue` uses the shadcn `Popover`. The trigger's accessible name is `Access token`. On mount, if `shouldAutofillDevToken(location.hostname, getToken())`, call `setToken('dev')`. The input is labelled `Access token`, shows `getToken()`, and `setToken`s on input. Do not put the token in the URL or in any log.
    - `App.vue` renders a header with that popover and then `<router-view />`.
    - `web/src/router.ts`: path `/` loads `web/src/views/ChatView.vue`. Leave `/search` and `/read/:id` on `Shell.vue`.
    - `ChatView.vue` calls `useChat()`. On mount, `refreshConversations()`. Watch `route.query.conversation_id`. When it is a non-empty string, differs from `conversationId`, and `streaming` is false, call `loadConversation`. Watch `conversationId`. When it becomes a non-empty id different from the query, `router.replace({ path: '/', query: { conversation_id } })`.
    - Layout: an `aside` labelled `Conversations`, a `New conversation` button, and one button per summary whose label is `new Date(updated_at).toLocaleString()` (the id if that date is invalid). Choosing one while `streaming` does nothing. Otherwise `router.push` the query. `New conversation` calls `newConversation()` and `router.replace({ path: '/', query: {} })`. While `listLoading`, show `Loader`. Show `listError` and `loadError` in elements with `role="alert"`. Empty list copy: `No conversations yet.`
    - Transcript inside `Conversation` / `ConversationContent`. When there are no messages, `ConversationEmptyState` says `Ask a question.` and `Suggestions` holds two `Suggestion`s: `What subjects are in the corpus?` and `Which documents mention a place?`. A click calls `send` with that string. Each message is a `Message` with `from` set to its role. User `MessageContent` is `{{ content }}`. Assistant content, when non-empty, is `MessageResponse`. When the assistant message is streaming and its content is empty, render `Shimmer` with the phase word `Searching`, `Reading`, or `Writing` (empty phase uses `Waiting`). When `Shimmer` has a default slot, the word is the slot. Copy sits in `MessageActions`: a button whose text is `Copy` calls `navigator.clipboard.writeText` with that assistant content. Do not render `citations`.
    - The composer is `PromptInput` listening to `@submit`. Inside it: `PromptInputTextarea` and `PromptInputSubmit` with `:status="streaming ? 'streaming' : 'ready'"`. In `PromptInputSubmit.vue`, replace the hardcoded `aria-label="Submit"` with `:aria-label="status === 'streaming' ? 'Stop' : 'Submit'"`. The submit handler calls `stop()` when `streaming` is true and otherwise `send(payload.text)`.

    Keep `Shell.vue` unchanged. Do not add a third column. → verify: the three test files from step 13 pass, and `cd web && yarn typecheck` passes.

15. Commit S4. → verify: `make verify` is green, and `rg -n "serve_web_ui|internal/webui" --glob '*.go'` prints nothing.

### Tests to add

- `model-markdown.test.ts`: a raw `<script>` is not an element and its text remains. A `javascript:` link is not in the html. `escapeModelHtml` rewrites `<`.
- `useChat.test.ts`: token order, `meta` id, warning, citation stored, SSE error, HTTP error, abort keeps `Part`, late history load does not drop the `Kept` object. No real network.
- `dev-token.test.ts`: autofill only for an empty token on `localhost` or `127.0.0.1`.
- `TokenPopover.test.ts`: mount autofills `dev` on `127.0.0.1` and does not overwrite `other`.
- `ChatView.test.ts`: submit shows the question and `Kept`, Copy writes `Kept`, Stop aborts, a suggestion sends its text, a citation quote is not rendered.
- Do not edit `postChat.test.ts` or the other existing lib tests.

### Commit subjects

1. `F04 T27 S1 Copy the AI Elements chat components.`
2. `F04 T27 S2 Render model prose without HTML.`
3. `F04 T27 S3 Stream chat tokens through the composable.`
4. `F04 T27 S4 Show the chat stream in the Vue app.`

### Verify commands

- `make verify`
- `cd web && yarn test`
- `cd web && yarn typecheck`

### Risks / pitfalls

- `feedSSE` already parsed `data`. Parsing it again throws, the token never appears, and the test fails on empty content.
- A history load that is applied after `streaming` flipped back to false still wipes the answer. The generation counter is the gate. The streaming flag is not enough.
- `PromptInputSubmit` hardcodes `aria-label="Submit"`. Leaving it means the Stop test cannot find the button.
- The CLI may install `ai`, KaTeX, and Mermaid, and may add the Inter font. Step 2 and step 4 remove them. `make verify` fails typecheck if an `ai` import remains.
- `shadcn-vue add` can rewrite `vite.config.ts`. The missing-asset 404 and the `/v1` proxy have to be put back in the same slice.
- Vue text interpolation escapes user HTML. Passing user text through `MessageResponse` is the wrong path.
- `MessageResponse` inside a `Conversation` uses the conversation markdown provider. Escape and `harden-options` are on `MessageResponse` itself so they apply there too.
- jsdom will not execute a `<script>` element. Assert the html string, not `window` side effects.
- The dev server does not send the page CSP. The escape and `hardenOptions` are what cover local dev.

### Pause points

- none

### Out of scope

- T28 citation chips, unverified `[n]` markers, and facet filters. Do not call `GET /v1/facets` and do not add filter fields to the chat body.
- T29–T33 source pane, reader, playback, search results, Playwright, timed samples.
- F05 accounts and sign-in. The dev token popover is the whole auth UI.
- Changing `POST /v1/chat`, SSE names, or OpenAPI.
- Nuxt, the Vercel AI SDK, a git submodule, or a re-sync script.
- Editing `.cursor/rules/decisions.mdc`, `docs/`, or `README.md`. Getting started already names the token and conversations.

### Execute model recommendation

- medium/small — the registry command, the local types, the event table, the generation-counter rule, and the commit subjects are fixed in this plan.

## Test Plan

- Vitest: the composable appends token text in order, records the conversation id from `meta`, surfaces `error` and `warning`, and abort stops the reader.
- A test that a late conversation load does not remove the node that tokens are appending to.
- Markdown fixture: a raw `<script>` in model text is not executed.
- Commands: `make verify` (lint + tests, and the web build once `web/` exists)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] Asking a question shows the user's message and the answer growing as tokens arrive.
- [x] Stop aborts the stream. Copy puts the answer text on the clipboard.
- [x] Reloading a conversation shows its saved messages. Starting a new question during that load does not lose the new answer.
- [x] The dev token popover is present and, on localhost with an empty store, contains `dev`.
- [x] Tests added or updated for new behavior
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `F04 T27 Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

- `make verify` green on S1–S4. S5 runs it before commit.
- `cd web && yarn test` — 46 tests passed after the chat screen (2026-12-02).
- `cd web && yarn typecheck` passed.
- Go matches for `serve_web_ui` are the existing tests that reject that key and keep the name out of docs. No `internal/webui` package.
- Close-out `make verify` green on 2026-12-03 (golangci-lint 0 issues, `go test` cached ok, Vitest 46 passed, web production build, `go build`). Toolchain present: root `Makefile` `verify`, `lefthook.yml` runs `make verify`, `.golangci.yml`.
- Definition of done: acceptance criteria checked. Chat submit, token growth, stop, copy, suggestions, the token popover, and HTML escape were exercised by Vitest (jsdom for the view and popover). Those behavior tests were written to fail before the production edit. Subjects S1–S5 match the machine check. The diff stays in the web app. No debug output or secrets. The slice calls the existing `/v1/chat` and conversation routes. No config or migration change. The SSE contract is unchanged.
- Security: the dev token stays in `sessionStorage` and is not written to the URL, a log, or a commit subject. Model prose is escaped and link protocols are limited to `http` and `https` before markdown. User text is Vue text. Chat requests keep the existing bearer header. Strings are not passed to a shell. New web packages are named in `vue.mdc` with their docs URLs. No irreversible step. Revertible with `git revert`.
- Observability: nothing to observe — this task is browser chat on the web origin T26 already runs, and it does not add a server, daemon, or worker.
- Docs: getting started, the README, and `FUTURE.md` do not state a command, flag, route, or default this task made false. Getting started already names the Access token field, asking a question, and Conversations.

## Files Modified

- `web/src/components/ai-elements/` and `web/src/components/ui/` — copied chat components and popover, local role types, HTML escape
- `web/src/composables/useChat.ts` — SSE chat composable
- `web/src/views/ChatView.vue`, `web/src/components/TokenPopover.vue`, `web/src/lib/dev-token.ts`
- `web/src/router.ts`, `web/src/App.vue`, `web/src/components/ai-elements/prompt-input/PromptInputSubmit.vue`
- `web/package.json`, `web/yarn.lock`, `web/vitest.config.ts`, `web/tsconfig.node.json`
- `.cursor/rules/vue.mdc`
- Tests: `model-markdown.test.ts`, `useChat.test.ts`, `dev-token.test.ts`, `TokenPopover.test.ts`, `ChatView.test.ts`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F04 T27 S1 Record the operating files and phase stubs. | b4104af |
| S2 | F04 T27 S2 Copy the AI Elements chat components. | cc62323 |
| S3 | F04 T27 S3 Render model prose without HTML. | 9709207 |
| S4 | F04 T27 S4 Stream chat tokens through the composable. | 50219ab |
| S5 | F04 T27 S5 Show the chat stream in the Vue app. | e35a8ed |
| S6 | F04 T27 S6 Record close-out for the chat stream. | — |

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

Open `http://127.0.0.1:5173/`. The header control is named Access token. On localhost with an empty store it contains `dev`. The page says `Ask a question.` and the sidebar says `Conversations`.

Type a question and submit. The question appears at once, then the fake local answer grows in the transcript. While it is still arriving, Stop leaves the partial text and ends the request. Copy writes that answer text. New conversation clears the transcript. A row under Conversations opens that saved thread.

`/search` and `/read/1` still show the shell title `Tributary`. Citation quotes are not drawn as chips.

## Learnings

- Dialectic: nothing to capture. The session was routine. Graph absent. Mode A had no debugging trigger. Mode B: `vue.mdc` already names the copied chat components, the Apache notice, the pins, and the docs URLs. Late history loads, raw model HTML, and stop or copy are refused by the Vitest files inside `make verify`. No spoke edit. `vue.mdc` is under the size limit and was verified in 2026-12. No page stated a fact this diff made false.
- T28 and T29 reality notes record the chat layout: `/` is `ChatView`, citations are stored and not rendered, and `/read/:id` is still the shell.

## Reality notes

Checked on 2026-12-02 after T26: `web/**` routes to `vue.mdc`. `astro.mdc` covers `docs/**` only. The API does not embed or serve the UI. The browser origin is `http://127.0.0.1:5173/`. Client calls stay relative `/v1` and `/mcp`.

Checked again on 2026-12-02 at `18065ef` while planning T27. `web/` is the Vite shell: `/`, `/search`, and `/read/:id` all render `Shell.vue`. `postChat`, `feedSSE`, `listConversations`, and `getConversation` already match the SSE contract. `feedSSE` puts parsed JSON on `data`. There is no composable, no AI Elements copy, and no token popover. Vitest is Node-only until this plan adds jsdom for the view tests. `http.serve_web_ui` and `internal/webui` are absent.
