# T22 — Web chat UI

**Status**: InProgress
**Feature**: F03
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T21
**Next**: T23
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: ask → cited answer. This task proves the ask step in a browser: a user opens the app served by the `tributary` binary, types a question, watches the answer stream in, opens numbered citation cards, and returns to earlier conversations. It delivers the Astro project in `web/` (TypeScript, Yarn 4, static output), its build into `internal/webui/dist` embedded with `go:embed` and served with SPA fallback, and `make verify` extended with the web build and lint/type check. It follows T21 because it is a client of the SSE protocol; deep-link behavior (T23) and the reader view (T24) build on its citation cards.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-02 | planned | Pending | Planned | branch `T22-web-chat-ui` from `T21-chat-streaming-api`; eleven slices | task-1-plan |
| 2026-12-02 | execute | Planned | InProgress | task-2-execute | agent |

## Requirements

- [ ] `web/` Astro project, TypeScript, Yarn 4 via corepack (no npm/npx/pnpm), `output: 'static'`; no analytics or third-party trackers (F03 D9, Constraint)
- [ ] `make web-build` builds `web/` and copies output into `internal/webui/dist`; `internal/webui` embeds it with `go:embed`; served by the Go server with SPA-style fallback for client routes when `http.serve_web_ui` is true, and never shadows `/v1/*`, `/mcp`, `/healthz`, `/readyz` (F03 D9; F01 D20)
- [ ] `make verify` runs the web build plus lint and type check (`astro check` or equivalent) before `go build` (F03 Quality bar; F01 D20)
- [ ] Chat view: message stream rendering `token` events incrementally, composer, `status` indicator, numbered citation markers opening cards (quote, source, author, date, deep link), `warning` and `error` display (F03 D9)
- [ ] Conversation list view backed by the T21 read endpoints (F03 D9)
- [ ] Interactive islands in vanilla TypeScript or a small UI library chosen during `/task-1-plan` (F03 D9)
- [ ] SSE over `fetch` + `ReadableStream` (POST body; `EventSource` cannot POST); how the browser presents the dev token until F04 chosen during `/task-1-plan` (F03 Constraint)
- [ ] Keyboard operable, labelled controls, visible empty/loading/error states (F03 Quality bar)
- [ ] Model output rendered without HTML injection (escape or sanitize; renderer chosen during `/task-1-plan`) (security.mdc)

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Suggested files: `web/{package.json,astro.config.mjs,tsconfig.json,src/pages/index.astro,src/lib/sse.ts,src/components/*}`, `internal/webui/{webui.go,webui_test.go}`, `Makefile` targets `web-build` and `verify`.
- Consider splitting: (a) Astro scaffold + embed + SPA fallback + verify wiring, (b) chat view + citation cards + conversation list — decide in `/task-1-plan`.
- Read `.cursor/rules/astro.mdc` (static output, islands, Yarn 4), `.cursor/rules/security.mdc`, `.cursor/rules/ci.mdc` (CI needs Node 24 + corepack for the web build).
- Pitfalls: `go:embed` fails on a missing directory — commit a placeholder in `internal/webui/dist` or guarantee build order; SSE parser must handle events split across chunks and `:` heartbeat comments; *View only covers the happy path*.
- Reference: `planning/intents/F03.md` D7, D9; docs site (T04) already uses the Astro toolchain.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-02
**Codebase snapshot:** `e9609fb` on `T22-web-chat-ui` (opened from `T21-chat-streaming-api`; F03 is not on `main` yet)
**Feature:** F03
**Execute model:** medium/small (default)
**Behavior change:** yes
**Irreversible:** no

### Size note

Nine requirement bullets and scaffold + SSE client + two views + CI + docs — wide but one vertical path (ask in browser). Eleven commit slices below; do not widen into citation player seek (T23), reader view (T24), or F04 auth.

### Reality notes

- Branch **must** stay based on `T21-chat-streaming-api` until F03 merges; do not rebase onto `main` alone — chat HTTP routes and persistence are absent on `main`.
- `web/` does **not** exist; `make web-build` currently logs `web/package.json not present, skipping`.
- `internal/webui` from T19: `webui.go` SPA fallback (`reserved()` blocks `v1/`, `mcp`, `healthz`, `readyz`), `go:embed dist`, placeholder `dist/index.html`; `webui_test.go` covers `/`, API not shadowed, UI disabled when not registered.
- `Makefile`: `verify` → `lint test build`; `build` depends on `web-build` (copy `web/dist` → `internal/webui/dist`). No Makefile change unless `yarn test` must join `verify` (add `web-test` target called from `build` or `verify` when `web/package.json` exists — see steps).
- T21 **Binding choices** (client must obey): routes `POST /v1/chat`, `GET /v1/conversations`, `GET /v1/conversations/{id}`; SSE framing `event:` + `data:` JSON; events `meta`, `status`, `token`, `citation`, `warning`, `error`, `done`; heartbeat comments `: heartbeat`; list JSON `{"conversations":[{id,created_at,updated_at}]}`; detail `{"id", "messages":[{role,content,citations?}], ...}`; citation fields include `n`, `quote`, `source`, `published_at`, `deep_link`, etc.
- `docs/` Astro 7.4.13 + Yarn 4.18.0 + Node ≥ 24 — mirror versions in `web/package.json` for consistency.
- `.github/dependabot.yml`: npm block is `directory: "/docs"` only; T22 stub requires adding `/web` in the same change as `web/package.json`.
- CI `build` job (`.github/workflows/ci.yml`) runs `make build` with Go only; once `web/` exists, add Node 24 + `corepack enable` like `.github/workflows/docs.yml` before `make build`.
- Dev token env for manual runs: `TRIBUTARY_AUTH__DEV_TOKEN` (see T21 manual test).

### Binding choices (later tasks must copy these lines)

- **Islands:** vanilla TypeScript only (`client:load`); no React/Preact/Vue/Svelte mix (`astro.mdc`).
- **Pages:** `web/src/pages/index.astro` = chat (query `conversation_id` optional UUID to reopen); `web/src/pages/conversations/index.astro` = conversation list. Static URLs use `trailingSlash: 'always'` (`/conversations/`).
- **Dev token until F04:** `sessionStorage` key `tributary.auth_token`; header field `AuthTokenField` (type `password`, `aria-label` "Access token") persists on change; all `fetch` calls use `Authorization: Bearer ${token}`; on 401 show inline error + focus token field. **No** `import.meta.env` / `PUBLIC_*` for secrets (`astro.mdc`).
- **Model text:** append streamed answer with `document.createTextNode` only — never `innerHTML` for model tokens or historical assistant `content`.
- **SSE transport:** `fetch('/v1/chat', { method: 'POST', headers, body, signal })` then `response.body.getReader()`; parser in `web/src/lib/sse.ts` buffers UTF-8, splits on blank line, ignores comment lines starting with `:`, parses `event:` + `data:` (JSON).
- **Citation UI:** in-memory `Map<number, CitationPayload>` from `citation` events; inline superscript **buttons** `[n]` inserted after stream completes (parse `[digits]` in plain text optional — prefer buttons beside cards list); card shows `quote`, `title`, `source`, `published_at`, link `deep_link` as normal `<a href>` (no embedded player — T23).
- **Status:** map `status` events to visible text `Searching…` / `Reading…` / `Writing…`; clear on `done` or `error`.
- **Empty states:** no messages and no `conversation_id` → prompt in main pane; list empty → "No conversations yet"; loading fetches show `aria-busy` on region.

### Context for executor

Deliver the browser client for quick chat: build a static Astro app in `web/`, run it through `make web-build` into `go:embed`, keep SPA fallback and API isolation in `internal/webui`, and implement chat + conversation list against T21's JSON/SSE API. Use relative `/v1/...` paths (same origin when UI is served by `tributary serve` with `http.serve_web_ui: true`). Local Astro dev uses Vite proxy to the Go port (`astro.mdc`). Unit-test the SSE parser with Vitest (no network). Extend Go `webui` tests after the real `index.html` ships. Update getting-started and configuration docs for the web app and `make web-build`.

**Key files:** `web/package.json`, `web/astro.config.mjs`, `web/tsconfig.json`, `web/.yarnrc.yml`, `web/yarn.lock`, `web/src/layouts/BaseLayout.astro`, `web/src/pages/index.astro`, `web/src/pages/conversations/index.astro`, `web/src/lib/sse.ts`, `web/src/lib/sse.test.ts`, `web/src/lib/api.ts`, `web/src/components/ChatApp.ts`, `web/src/components/ConversationList.ts`, `web/src/components/CitationPanel.ts`, `web/src/components/AuthTokenField.ts`, `web/src/styles/global.css`, `internal/webui/webui_test.go`, `.github/dependabot.yml`, `.github/workflows/ci.yml`, `docs/src/content/docs/getting-started.md`, `docs/src/content/docs/reference/configuration.md`.

**Invariants:** Yarn 4 corepack only; `astro check && astro build` in `yarn build`; no trackers; keyboard + labels; no paid APIs in tests; stage named paths only per commit; `make verify` green.

### Steps

1. Scaffold `web/`: `package.json` (`name: tributary-web`, `packageManager: yarn@4.18.0`, `engines.node >=24`, scripts `dev`, `build` = `astro check && astro build`, `test` = `vitest run`), pin `astro@7.4.13`, `@astrojs/check`, `typescript@7.0.2`, `vitest`; `.yarnrc.yml` `nodeLinker: node-modules`; `astro.config.mjs` with `output: 'static'`, `build.format: 'directory'`, `trailingSlash: 'always'`, `vite.server.proxy` `/v1` and `/mcp` → `http://127.0.0.1:8080`; `tsconfig.json` extends `astro/tsconfigs/strict`; `BaseLayout.astro` + placeholder `index.astro`; `sse.ts` export stub `feedSSE`. Run `yarn install`, commit lockfile. Update `.github/dependabot.yml` to `directories: ["/docs", "/web"]` under npm. → verify: `cd web && yarn build` exits 0; `make web-build` copies into `internal/webui/dist`; `go test ./internal/webui/ -count=1` passes.

2. **Behavior change — failing test first:** add `web/src/lib/sse.test.ts` table cases for multi-chunk input with `event: token`, comment `: heartbeat`, and `event: done` JSON; stub `feedSSE` returns no events. → verify: `cd web && yarn test` fails because `done` is not observed.

3. Implement `web/src/lib/sse.ts`: incremental UTF-8 decode, line buffer, yield `{event, data}` with `JSON.parse` on `data:` lines; ignore SSE comment lines. → verify: `cd web && yarn test` passes all SSE cases.

4. Add failing `TestRegister_spaFallback` in `internal/webui/webui_test.go`: after `make web-build`, `GET /conversations/` returns 200 `text/html` whose body includes `<main` (or another marker added in step 6 — test may fail until then). Document in test comment: run `make web-build` before package test. → verify: `go test ./internal/webui/ -run TestRegister_spaFallback -count=1` fails until step 6.

5. Add `web/src/lib/api.ts`: `getToken()` from `sessionStorage`, `authHeaders()`, `listConversations()`, `getConversation(id)`, `postChat(...)` streaming via `feedSSE` on `fetch` body; JSON errors before `text/event-stream`. → verify: `cd web && yarn build` passes typecheck.

6. Build chat UI: `AuthTokenField.ts`, `ChatApp.ts` (`client:load` on `index.astro`), `CitationPanel.ts`, `global.css`; composer, `aria-live` stream, status/warning/error; hydrate from `?conversation_id=` via `getConversation`; submit via `postChat`. Update `index.astro`. → verify: `make web-build`; `go test ./internal/webui/ -run 'TestRegister_servesIndex|TestRegister_spaFallback' -count=1` passes (update `servesIndex` assertion away from placeholder copy).

7. Add `ConversationList.ts` on `conversations/index.astro`: list from `GET /v1/conversations`, links to `/?conversation_id=<uuid>`, empty and error states. → verify: `cd web && yarn build` passes.

8. CI: in `.github/workflows/ci.yml` `build` job, add Node 24 + `corepack enable` (same action SHAs as `docs.yml`) before `make build`; set `COREPACK_ENABLE_DOWNLOAD_PROMPT: "0"` on the workflow if missing. → verify: file diff only; local `make verify` green.

9. Docs: `getting-started.md` — `make web-build`, `TRIBUTARY_HTTP__SERVE_WEB_UI=true`, paste dev token in UI; `configuration.md` — one sentence under `http.serve_web_ui`. → verify: `make docs` exits 0.

10. `Makefile`: add `web-test` (`cd web && yarn test` when `web/package.json` exists); make `verify` depend on `web-test` after `test`. Extend `webui_test.go` if needed so API routes still win over SPA. → verify: `make verify` runs `yarn test` in `web/` and exits 0.

11. Close-out at `/task-3-complete` (planning table S11, not a product slice in execute unless your close-out workflow commits planning only).

### Tests to add

- `web/src/lib/sse.test.ts`: split chunks, heartbeat comments, `error`/`done`, malformed line resilience (single test table).
- `web/src/lib/api.test.ts` (optional): mock `fetch` stream body for one happy-path POST.
- `internal/webui/webui_test.go`: `TestRegister_spaFallback`; update `TestRegister_servesIndex` expectations for Astro shell.
- No new `//go:build integration` for this task.

### Commit subjects

1. `F03 T22 S1 Scaffold the Astro web application project.`
2. `F03 T22 S2 Add failing SSE parser unit tests.`
3. `F03 T22 S3 Implement the browser SSE stream parser.`
4. `F03 T22 S4 Add failing SPA fallback tests for the web UI.`
5. `F03 T22 S5 Add typed fetch helpers for the chat API.`
6. `F03 T22 S6 Implement the chat view and citation cards.`
7. `F03 T22 S7 Implement the conversation list view.`
8. `F03 T22 S8 Wire Node setup into CI for the web build.`
9. `F03 T22 S9 Document the embedded web app in getting started.`
10. `F03 T22 S10 Hook web unit tests into the verify gate.`
11. `F03 T22 S11 Record close-out for the web chat UI.`

### Verify commands

- `make verify`
- `cd web && yarn test`
- `make web-build`

### Risks / pitfalls

- Forgetting `make web-build` before `go test ./internal/webui/` — embedded HTML stale.
- Using `innerHTML` for tokens — XSS; tests/review should catch.
- SSE parser must handle `\r\n` and events split mid-`data:` line.
- Vite dev proxy untested for SSE (`astro.mdc` marks unverified) — manual browser dev may need `tributary serve` with UI off + proxy, or serve with UI on same port.
- `go:embed` + gitignore: build output under `internal/webui/dist` is mostly ignored; release builds must run `web-build` before `build-binary`.
- Committing `node_modules` or `web/dist` — forbidden.

### Pause points

- none

### Out of scope

- Citation deep-link player seek (T23), reader view (T24), JWT auth UI (F04), research UI (F05), changing SSE protocol or DB schema, OpenAPI edits unless docs drift forces none.

### Execute model recommendation

- medium/small (default) — follows `docs/` Astro patterns, Vitest table tests, and existing `internal/webui` handler; no new Go packages.

## Test Plan

- Without T23: Go tests for `internal/webui` (index served at `/`, unknown client route → index, `/v1/*` and `/mcp` never fall back, correct content types). Web unit tests (runner chosen during `/task-1-plan`, run via `yarn`) for the SSE parser (split chunks, heartbeats, `error`/`done`). Manual browser run on the local stack with the server's model chain pointed at a fake OpenAI-compatible endpoint: ask, stream, open a citation card, switch conversations, keyboard-only pass, error state by stopping the fake.
- Commands: `make verify` (now includes web build + lint/type check); `make web-build`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] `tributary serve` serves the web app at `/`; client routes fall back to the app; API routes are unaffected
- [ ] A question typed in the composer streams an answer with numbered citations that open cards showing quote, source, author, date and link
- [ ] The conversation list shows earlier conversations and reopens them
- [ ] Empty, loading and error states are visible and all controls work by keyboard; docs site getting-started and configuration pages describe the web app and `make web-build`
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `Fnn Tnn Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

*(Filled by `/task-2-execute`; re-confirmed by `/task-3-complete`)*

## Files Modified

*(Filled by `/task-2-execute`)*

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F03 T22 S1 Scaffold the Astro web application project. | — |
| S2 | F03 T22 S2 Add failing SSE parser unit tests. | — |
| S3 | F03 T22 S3 Implement the browser SSE stream parser. | — |
| S4 | F03 T22 S4 Add failing SPA fallback tests for the web UI. | — |
| S5 | F03 T22 S5 Add typed fetch helpers for the chat API. | — |
| S6 | F03 T22 S6 Implement the chat view and citation cards. | — |
| S7 | F03 T22 S7 Implement the conversation list view. | — |
| S8 | F03 T22 S8 Wire Node setup into CI for the web build. | — |
| S9 | F03 T22 S9 Document the embedded web app in getting started. | — |
| S10 | F03 T22 S10 Hook web unit tests into the verify gate. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

*(Filled by `/task-3-complete` — runnable commands and what to look for, or
`Nothing to test — <why>`)*

## Learnings

*(Filled by `/task-3-complete` / dialectic — link rule entries)*

## Reality notes

- 2026-12-02 (T04 close-out): `.github/dependabot.yml` has one `npm` block with `directory: "/docs"`. This task adds `/web` in the same change as `web/package.json`, switching that block to `directories: ["/docs", "/web"]` (decision "Dependabot ecosystems" in `.cursor/rules/decisions.mdc`). The docs site lives in `docs/` with its own Yarn project; `web/` does not share it.
- 2026-12-02 (T21 ✅): SSE and conversation read API live on `T21-chat-streaming-api`; plan branch for T22 must merge that line.