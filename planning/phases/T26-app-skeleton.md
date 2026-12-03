# T26 — App skeleton

**Status**: Done
**Feature**: F04
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T25
**Next**: T27
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: open the app. Replace the Astro app in `web/` with a Vite + Vue 3 + vue-router single-page app (TypeScript 6, `vue-tsc`, Tailwind v4, shadcn-vue) that runs as its own container. Local Compose starts the database, the API and the Vite dev server. The Go binary stops embedding and serving the UI. This task is the shell only: the web origin renders a route, proxies API calls, the ported libraries still pass their tests, and the Astro app is gone. Chat, citations and the source pane are later tasks.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-02 | created | — | Pending | stub seeded for the Vue web app | |
| 2026-12-02 | planned | Pending | Planned | execution plan S2–S6; S1 already used on this branch | autonomous planner |
| 2026-12-02 | started | Planned | InProgress | execute S2–S6 | autonomous |
| 2026-12-02 | completed | InProgress | Done | /task-3-complete | task-3-complete |

## Requirements

- [x] Replace `web/` with Vite, Vue 3, vue-router, TypeScript 6 and `vue-tsc`. Yarn 4 via corepack only. Tailwind v4 and shadcn-vue initialized, `@/` aliases working, system fonts, light/dark from the OS setting (F04 D1, D13, D14).
- [x] Dev Compose runs the database, the API and the Vite dev server. Vite proxies `/v1` and `/mcp` to the API. The browser uses relative URLs. The API does not grow a CORS allow-list (F04 D1).
- [x] A separate web image serves the production build and applies the same proxy and the SPA fallback (a missing hashed asset is 404, an extensionless path is `index.html`). `make web-build` builds that image's input and does not copy it into the Go tree (F04 D1).
- [x] Remove `internal/webui` and `http.serve_web_ui`. The API Dockerfile stays an API image and does not copy a web build. `go test` does not depend on `web-build`. `make verify` still builds the web app as its own step (F04 D1).
- [x] The web server sends the page policy: `frame-src` allows `https://www.youtube-nocookie.com`, scripts and connections stay on the web origin. That header leaves the Go process with the embed (F04 D1, D10).
- [x] Getting-started and the configuration reference: the UI is the web origin from Compose, the API keeps its own port, and `serve_web_ui` is gone (F04 D1).
- [x] Add `.cursor/rules/vue.mdc` for `web/**`, narrow `astro.mdc` to `docs/**`, and update the spoke table in `general.mdc`. Open the Vue, Vite, Vue Router, Tailwind v4 and shadcn-vue docs before stating versions. Until that edit lands, F04 D1 wins over any embed sentence in `astro.mdc` (rules hygiene).
- [x] Port `api`, `sse`, `links`, `youtube`, `highlight` and `reader-url` and their Vitest tests. Delete `.astro` files and the DOM components (F04 D18).
- [x] `scripts/dev-up.sh` starts the Compose stack, including the web app, instead of embedding a UI into `go run serve`.
- [x] No analytics, remote fonts or remote scripts (F04 Constraint).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

Superseded by the execution plan below. Follow that plan, not these notes.

### Size note

The title is one capability. The requirements list more than five behavior bullets and the work touches both the web app and the API process. Autonomous mode keeps this one task and splits the work into slices S2–S6. Do not open a new task and do not start T27.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-02
**Codebase snapshot:** branch `T26-app-skeleton` at `69b65b7` (`F04 T26 S1 Record the Vue app phase plan.`). `main` and `origin/main` are `d1a9a86`. Do not recreate the branch and do not reset it. The next slice is S2.
**Feature:** F04
**Execute model:** medium/small
**Behavior change:** yes
**Irreversible:** no

### Context for executor

The browser app becomes a Vite + Vue 3 shell in its own container. The Go process stays the API and MCP server on `127.0.0.1:8080` and stops embedding or serving HTML. Local Compose runs `db`, `tributary`, and `web`. The browser origin is `http://127.0.0.1:5173`. That server proxies `/v1` and `/mcp` to the API, so the client keeps relative URLs and the API gains no CORS allow-list. Chat, citations, the source pane, AI Elements, and Playwright are later tasks (T27–T33). Do not start F05.

`astro.mdc` still says to embed `web/` until slice S6 narrows it. Until that edit, F04 decision 1 wins: do not put the UI back into the Go process.

Binding choices (later tasks copy only what they must obey):

- Web origin `http://127.0.0.1:5173`. API origin `http://127.0.0.1:8080`. Inside Compose the proxy target is `http://tributary:8080`.
- Production and dev asset rule: a URL whose last segment contains `.` is a file. A missing file is 404 with a non-HTML body. An extensionless path (`/search`, `/read/7`) is `index.html`. `/v1` and `/mcp` are proxied, never rewritten to `index.html`.
- Page CSP, HTML responses only, this exact value: `default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; media-src 'self' https:; frame-src https://www.youtube-nocookie.com`. Do not add `script-src 'unsafe-inline'` or any remote host.
- Versions pinned on 2026-12-02 from the docs and the npm registry: `vue@3.5.46`, `vue-router@5.6.1` (current 5.x for Vue 3, not the 4.x line), `vite@8.4.1`, `@vitejs/plugin-vue@6.1.1`, `typescript@6.0.3` (do not install 7.x in `web/`), `vue-tsc@3.3.14`, `tailwindcss@4.3.5`, `@tailwindcss/vite@4.3.5`, `vitest@4.0.14`, CLI `shadcn-vue@2.9.0` (MIT). `docs/` stays on TypeScript 7.0.2. Yarn stays `yarn@4.18.0` via corepack. If one of these versions does not resolve, stop. Do not pick a newer major.
- Node image: `node:24-bookworm-slim@sha256:f3690d9da7fcdea20facb2f14f08cbd0f6e442164d8b4bae44f11e850597b48f` (index digest of library tag `24-bookworm-slim` on 2026-12-02).
- System fonts only. Light and dark follow `prefers-color-scheme`. No theme toggle and no remote font.
- `make dev-up` starts Compose (`db`, API image, Vite), plus the host fake embedder. It does not `go run serve`. Tracked `deploy/compose/compose.dev.yaml` is the dev overlay (dev config, host-gateway embed URL). `compose.yaml` stays generic. Gitignored `compose.override.yaml` stays the operator’s private file.

Key files:

- Delete the package `internal/webui/` (`webui.go`, `off_hint.go`, `webui_test.go`, `dist/index.html`).
- `internal/config/config.go`, `internal/config/config_test.go` — drop `ServeWebUI` / `http.serve_web_ui`.
- `cmd/tributary/serve.go`, `cmd/tributary/serve_test.go`, `cmd/tributary/main.go`.
- `Makefile`, `.gitignore`, `.github/workflows/ci.yml`, `Dockerfile` (API image; do not copy a web build into it).
- `web/**` (replace the Astro app), new `web/Dockerfile`, new `web/server/spa-policy.mjs`, new `web/server/static.mjs`.
- `deploy/compose/compose.yaml`, new `deploy/compose/compose.dev.yaml`, `scripts/dev-up.sh`, `scripts/dev-down.sh`.
- `tributary.example.yaml`, `tributary.dev.yaml`.
- Docs: `docs/src/content/docs/getting-started.md`, `docs/src/content/docs/reference/configuration.md`, `docs/src/content/docs/concepts/citations.md`, `docs/src/content/docs/self-hosting/index.md`, `docs/src/content/docs/decisions/0011-ci-and-verify.md`, `docs/src/content/docs/decisions/0018-web-app.md`, `docs/src/content/docs/decisions/index.md`, new `docs/src/content/docs/decisions/0027-separate-web-app.md`.
- `README.md`.
- Rules this task is required to edit: new `.cursor/rules/vue.mdc`, narrow `.cursor/rules/astro.mdc` to `docs/**`, spoke table and the embed sentence in `.cursor/rules/general.mdc`, and the Compose service list in `.cursor/rules/local-stack.mdc` (it would contradict F04 decision 1).

Invariants:

- Yarn 4 via corepack only. Commands are `yarn` and `yarn dlx`. Never npm, npx, or pnpm.
- No paid API, no new CORS, no secrets in tracked files, no analytics, no remote fonts, no remote scripts.
- Client fetches stay relative (`/v1/...`, `/mcp`). The proxy target is server-side only (`TRIBUTARY_API_ORIGIN`). Do not put it in `import.meta.env` with a `PUBLIC_` / `VITE_` client prefix.
- `go test` must not depend on `web-build`. `make verify` builds the web app as its own step.
- Port `web/src/lib/{api,sse,links,youtube,highlight,reader-url}.ts` and their existing tests without changing assertions. Delete `.astro` files and `web/src/components/*.ts`.
- Lefthook runs `make verify` on commit. Do not commit while a new test is still red.
- Stage named paths only. Never `git add -A`.

### Steps

Work the slices in order. Each slice ends with its commit, and that commit must pass `make verify`.

#### S2 — API no longer serves a UI

1. In `cmd/tributary/serve_test.go`, replace `TestServeWebUI` with `TestServe_rootIsNotTheWebApp`. Build a server from `config.Config{HTTPListen: "127.0.0.1:8080"}` (zero `ServeWebUI`). `GET /` must be 404, the body must not contain `<main`, and `Content-Security-Policy` must be empty. → verify: `go test ./cmd/tributary/ -run TestServe_rootIsNotTheWebApp -count=1` fails because the status is 200 (the off-hint page or the embedded shell).
2. Remove the UI from the API. In `internal/config/config.go` delete `ServeWebUI`, the `http` allowed key `serve_web_ui`, `TRIBUTARY_HTTP__SERVE_WEB_UI`, the default `http.serve_web_ui`, and the `ParseBool` block that sets the field. In `internal/config/config_test.go` drop `ServeWebUI` from the expected struct and delete the `env serve web ui` and `invalid serve web ui` cases. Add a case whose yaml is `http:\n  serve_web_ui: true\n` and whose error contains `config: unknown key "http.serve_web_ui"`. Delete the whole `internal/webui` directory. In `cmd/tributary/serve.go` delete the `webui.Register` / `RegisterOffHint` branch and the import. In `cmd/tributary/main.go` delete the log that mentions `serve_web_ui`. Remove `serve_web_ui: true` from `tributary.dev.yaml` and the `serve_web_ui` comment from `tributary.example.yaml`. → verify: `go test ./cmd/tributary/ ./internal/config/ -count=1` passes, and `rg -n "ServeWebUI|serve_web_ui|internal/webui" --glob '*.go'` prints nothing.
3. Stop copying a web build into the Go tree. In the `Makefile`, delete `WEB_EMBED_DIR`. `web-build` runs `yarn install --immutable && yarn build` in `web/` and does not `cp` into `internal/`. Remove the `web-build` prerequisite from `test`, `test-integration`, `build`, and `build-all`. Set `verify: lint test web-test web-build build`. Update the header comment and the `web-build` comment so they no longer say the Go build embeds the UI. In `.gitignore`, delete the `internal/webui/dist` block. In `.github/workflows/ci.yml`, on the build job, run `make web-build` before `make build` (the test job stays as it is). Leave the root `Dockerfile` an API image: no Yarn stage and no `COPY` of `web/dist`. → verify: `make test` passes without a `web/` build, and `rg -n "WEB_EMBED_DIR|internal/webui" Makefile .gitignore` prints nothing.
4. Commit S2 with the subject below. → verify: `make verify` is green (this slice still builds the Astro app).

#### S3 — Vite + Vue shell, libraries ported

Scaffold by writing the files below. Do not run `create-vue`, `npm create`, or `yarn create vite`.

5. Replace the Astro toolchain. Delete `web/astro.config.mjs`, `web/src/env.d.ts`, `web/src/layouts/`, `web/src/pages/`, `web/src/components/`, and `web/src/styles/global.css`. Keep `web/src/lib/*.ts` and `web/src/lib/*.test.ts` byte-for-byte, including `postChat.test.ts`. From `web/`, with corepack Yarn 4: `yarn add vue@3.5.46 vue-router@5.6.1` and `yarn add -D vite@8.4.1 @vitejs/plugin-vue@6.1.1 typescript@6.0.3 vue-tsc@3.3.14 vitest@4.0.14 tailwindcss@4.3.5 @tailwindcss/vite@4.3.5 @types/node@^24`. Remove `astro`, `@astrojs/check`, and TypeScript 7 from `web/package.json`. Keep `packageManager` `yarn@4.18.0` and `engines.node` `>=24`. Scripts: `dev` = `vite`, `build` = `vue-tsc --noEmit -p tsconfig.app.json && vite build`, `preview` = `vite preview --host 127.0.0.1 --port 5173`, `test` = `vitest run`, `typecheck` = `vue-tsc --noEmit -p tsconfig.app.json`. → verify: `web/package.json` has no `astro` dependency and `typescript` is `6.0.3`.
6. Write the shell. `web/index.html` mounts `<div id="app">` and `<script type="module" src="/src/main.ts">`, with charset and viewport only (no font stylesheet). `web/src/main.ts` creates the app, installs the router, imports `./style.css`, and mounts `#app`. `web/src/App.vue` renders `<router-view />`. `web/src/router.ts` uses `createWebHistory()` and routes `/`, `/search`, and `/read/:id` to `web/src/views/Shell.vue`. `Shell.vue` renders a `<main>` whose `<h1>` is `Tributary` and whose text includes the current path. No chat, no token field, no fetch. `web/src/style.css` is `@import "tailwindcss";` plus `body { font-family: system-ui, sans-serif; }`. `web/env.d.ts` is `/// <reference types="vite/client" />`. `tsconfig.json` references `tsconfig.app.json` and `tsconfig.node.json` and sets `paths` `@/*` to `./src/*`. `tsconfig.app.json` is strict, `moduleResolution` `bundler`, `jsx` `preserve`, `noEmit`, `lib` `["ES2022", "DOM"]`, the same `paths`, `include` `src/**/*.ts`, `src/**/*.vue`, `env.d.ts`, and `exclude` `src/**/*.test.ts`. `tsconfig.node.json` includes `vite.config.ts`. `web/vite.config.ts` uses `@vitejs/plugin-vue`, `@tailwindcss/vite`, and `resolve.alias` `@` → `./src`. `web/vitest.config.ts` includes `src/**/*.test.ts` only. → verify: `cd web && yarn test` passes the six existing lib tests, and `cd web && yarn typecheck` passes.
7. Initialize shadcn-vue without prompts, then force system fonts and the OS color scheme. From `web/`: `yarn dlx shadcn-vue@2.9.0 init --defaults --yes`. Re-apply the Vite alias and plugins if init rewrote `vite.config.ts`. Delete any `@fontsource` dependency, any `fonts.googleapis` / `fonts.gstatic` / CDN import, and any downloaded font family. Keep `font-family: system-ui, sans-serif`. Replace a class-based dark variant with `@custom-variant dark (@media (prefers-color-scheme: dark));`. Do not add a theme toggle and do not add a Button. `components.json` must exist. → verify: `rg -n "fontsource|fonts.googleapis|fonts.gstatic" web/src web/package.json` prints nothing, and `cd web && yarn typecheck && yarn test` passes.
8. Commit S3. → verify: `make verify` is green, `web/` contains no `.astro` file, and `docs/` was not modified.

#### S4 — Production server: proxy, CSP, SPA fallback

9. Add a failing Vitest file `web/server/static.test.ts` and extend `web/vitest.config.ts` `include` with `server/**/*.test.ts`. Cover: `classify('/search')` and `classify('/read/7')` are `index`; `classify('/assets/missing.js')` is `file`; `classify('/v1/whoami')` and `classify('/mcp')` are `proxy`. Start the static server on port 0 with a temp root that contains `index.html` (body includes `id="app"`) and `assets/app.js` (body `console.log(1)`). `GET /search` is 200, `Content-Type` contains `text/html`, the body contains `id="app"`, and `Content-Security-Policy` equals the page policy above. `GET /assets/app.js` is 200, JavaScript, and has no CSP header. `GET /assets/missing.js` is 404 and the body does not contain `id="app"`. A local upstream writes one SSE chunk (`event: token\n\n`) then waits; the proxied `GET /v1/chat` yields that chunk before the upstream ends. → verify: `cd web && yarn test server/static.test.ts` fails because `web/server/static.mjs` does not exist.
10. Implement `web/server/spa-policy.mjs` exporting `pageCSP` (the exact string) and `classify(pathname)` as specified. Implement `web/server/static.mjs` exporting `start({ root, apiOrigin, port })` which returns the `http.Server`. When the file is the process entrypoint, listen on `0.0.0.0` and `process.env.PORT` or `5173`, root `process.env.WEB_ROOT` or `dist`, upstream `process.env.TRIBUTARY_API_ORIGIN` or `http://127.0.0.1:8080`. File hits are read from that root. A `file` miss is 404 `text/plain`. `index` serves `index.html`. Set the CSP only when the content type starts with `text/html`. Proxy with `http.request`: pipe the body, do not buffer, copy the status, set `Host` to the upstream host, and strip hop-by-hop headers (`connection`, `transfer-encoding`, `keep-alive`). Map extensions `.html .js .css .svg .json .map .png .ico .webp .woff2` yourself. Do not add a MIME package. In `web/vite.config.ts`, proxy `/v1` and `/mcp` to `process.env.TRIBUTARY_API_ORIGIN || 'http://127.0.0.1:8080'` with `changeOrigin: true`. In both `configureServer` and `configurePreviewServer`, a request under `/assets/` whose last segment contains `.` and whose file is absent from `dist/` ends with 404. Do not call `next()` for that miss. → verify: `cd web && yarn test` passes, including the new server file, and `cd web && yarn build` passes.
11. Add `web/Dockerfile` with targets `dev` and `prod`, both `FROM` the pinned Node digest, comment `# node:24-bookworm-slim`. Enable corepack as root, then `USER node`. `dev` copies `web/package.json`, `web/yarn.lock`, and `web/.yarnrc.yml`, runs `yarn install --immutable`, and `CMD`s `yarn dev --host 0.0.0.0 --port 5173`. `prod` runs `yarn build` in a build stage and the final stage copies `dist/` and `server/` only, `ENV TRIBUTARY_API_ORIGIN=http://tributary:8080`, `EXPOSE 5173`, `CMD ["node", "server/static.mjs"]`. Add `web/node_modules` to `.dockerignore`. Do not change the root API `Dockerfile`. → verify: `rg -n "web/dist|internal/webui" Dockerfile` prints nothing, and `make web-build` passes.
12. Commit S4. → verify: `make verify` is green.

#### S5 — Compose and dev-up

13. Add `cmd/tributary/compose_stack_test.go`. Read `../../deploy/compose/compose.yaml` with `go.yaml.in/yaml/v4`. Assert services `db`, `tributary`, and `web` exist; `web` publishes `127.0.0.1:5173:5173` and does not publish `8080`; `web.depends_on` contains `tributary`; `tributary` still publishes `127.0.0.1:8080:8080`. → verify: `go test ./cmd/tributary/ -run TestCompose_webService -count=1` fails because there is no `web` service.
14. Add service `web` to `deploy/compose/compose.yaml`. Build context `../..`, dockerfile `web/Dockerfile`, target `dev`. `depends_on: [tributary]`. Environment `TRIBUTARY_API_ORIGIN=http://tributary:8080`. Port `127.0.0.1:5173:5173`. Volumes `../../web:/app` and a named volume `web-node-modules:/app/node_modules`. Command `sh -c "yarn install --immutable && yarn dev --host 0.0.0.0 --port 5173"`. Do not attach the web container to the API’s port. Add `deploy/compose/compose.dev.yaml` overlaying only `tributary`: `extra_hosts: ["host.docker.internal:host-gateway"]`, read-only mount `../../tributary.dev.yaml` at `/config/tributary.dev.yaml`, and env `TRIBUTARY_CONFIG=/config/tributary.dev.yaml`, `TRIBUTARY_EMBED__BASE_URL=http://host.docker.internal:8099/v1`, `TRIBUTARY_AUTH__DEV_TOKEN=dev`, `TRIBUTARY_DB__URL=postgres://tributary:tributary@db:5432/tributary?sslmode=disable`, `TRIBUTARY_HTTP__LISTEN=0.0.0.0:8080`. Do not put the dev token or the fake embedder into `compose.yaml`. → verify: the compose test passes.
15. Rewrite `scripts/dev-up.sh` so it does not `go run serve` and does not `make web-build` for an embed. Order: Compose `db` only; `go run ./cmd/tributary migrate` with `tributary.dev.yaml` and the host DB URL; fakeembed on `127.0.0.1:8099` as today; `docker compose -f deploy/compose/compose.yaml -f deploy/compose/compose.dev.yaml up -d --build tributary web`; wait until `GET /readyz` on `127.0.0.1:8080` with `Authorization: Bearer $TRIBUTARY_AUTH__DEV_TOKEN` returns `"status":"ok"`; wait until `GET http://127.0.0.1:5173/search` is 200 and contains `id="app"`; `GET http://127.0.0.1:5173/assets/missing.js` is 404; `GET http://127.0.0.1:8080/` is 404. Keep `samples-push` unless `DEV_UP_SKIP_PUSH=1`. Print UI `http://127.0.0.1:5173/` and token `dev`. Update `scripts/dev-down.sh` to stop the fakeembed pid, stop Compose services `tributary` and `web` using both compose files, and leave `db` up. Keep the old `serve` pid cleanup and the port-8080 free so a leftover host process does not block the next start. → verify: `bash -n scripts/dev-up.sh scripts/dev-down.sh` passes. Do not require a running Docker daemon for this slice’s commit.
16. Commit S5. → verify: `make verify` is green.

#### S6 — Docs and spokes

17. Add `internal/api/f04_web_origin_test.go`. It reads `docs/src/content/docs/getting-started.md`, `docs/src/content/docs/reference/configuration.md`, and `README.md`. Getting started must contain `http://127.0.0.1:5173/`, `/read/`, `Access token`, and `Conversations`, and must not contain `serve_web_ui`. The configuration page and the README must not contain `serve_web_ui`. → verify: `go test ./internal/api/ -run TestF04WebOrigin -count=1` fails because those pages still document the embed.
18. Update the pages to the new facts. Getting started: `make dev-up` opens `http://127.0.0.1:5173/` with token `dev`; the API stays on `127.0.0.1:8080`; Compose runs the database, the API, and the Vite app; `make web-build` builds the web image input and does not embed it. Keep the three substrings the F03 test requires (`/read/`, `Access token`, `Conversations`). Configuration reference: delete the `http.serve_web_ui` row and the embed paragraph. Say the UI is the Compose `web` service, not a config key. Citations: the web server sets the CSP on HTML, not “the embedded web UI”. Self-hosting table: add the `web` service on `127.0.0.1:5173` and say the browser uses that origin. New ADR `0027-separate-web-app.md` (context, decision, consequences, link to `planning/intents/F04.md` decision 1) stating the separate Vite app, the proxy, and that `serve_web_ui` is gone. Add it to `decisions/index.md`. At the top of `0018-web-app.md` and on the embed sentence in `0011-ci-and-verify.md`, one line that 0027 supersedes the embed. Leave the rest of those records. README: the UI is the Compose web origin; delete the `serve_web_ui` row; `web/` is the Vue app and `docs/` is the Starlight site. → verify: `go test ./internal/api/ -run 'TestF04WebOrigin|TestF03GettingStartedMentionsReader' -count=1` passes, and `rg -n "serve_web_ui" README.md docs/src/content/docs/getting-started.md docs/src/content/docs/reference/configuration.md` prints nothing.
19. Write the spokes. Open these URLs in this session before writing version claims: `https://vuejs.org/guide/quick-start.html`, `https://vite.dev/guide/`, `https://router.vuejs.org/installation`, `https://tailwindcss.com/docs/installation/using-vite`, `https://www.shadcn-vue.com/docs/installation/vite`, `https://www.typescriptlang.org/download/`. New `.cursor/rules/vue.mdc` globs `web/**`, under about 50 lines: the pinned versions, Yarn 4 / `yarn dlx`, TypeScript 6.0.3 and `vue-tsc`, Tailwind v4 with no `tailwind.config.js`, shadcn-vue 2.9.0 MIT, system fonts, `prefers-color-scheme`, relative `/v1` and `/mcp`, the CSP string, and the 404-versus-index rule. Narrow `.cursor/rules/astro.mdc` globs to `docs/**` and delete the `web/` embed, `internal/webui`, and port 4321 bullets. In `.cursor/rules/general.mdc`, replace the “Astro web app embedded via go:embed” sentence with the separate Vue app, and change the spoke rows so `web/**` maps to `vue.mdc` and `docs/**`, `README.md`, `FUTURE.md` map to `astro.mdc`, `docs.mdc`. `security.mdc` still covers `web/src/**`. In `.cursor/rules/local-stack.mdc`, list Compose services `db`, `tributary`, and `web`, and say the browser origin is the web service. Do not append to `decisions.mdc`. → verify: `rg -n "go:embed" .cursor/rules/astro.mdc .cursor/rules/general.mdc` prints nothing, and `make verify` is green.
20. Commit S6. → verify: `make verify` is green.

### Tests to add

- `cmd/tributary/serve_test.go` `TestServe_rootIsNotTheWebApp`: `GET /` is 404, not an HTML shell, no CSP.
- `internal/config/config_test.go`: yaml `http.serve_web_ui: true` fails with `config: unknown key "http.serve_web_ui"`.
- `web/server/static.test.ts`: index fallback, missing hashed asset 404, CSP on HTML only, proxied SSE chunk arrives before the upstream finishes. No network except local ports. No paid API.
- `cmd/tributary/compose_stack_test.go` `TestCompose_webService`: `web` is a separate service on `127.0.0.1:5173` and depends on `tributary`.
- `internal/api/f04_web_origin_test.go` `TestF04WebOrigin`: docs and README name `http://127.0.0.1:5173/` and do not name `serve_web_ui`.
- Ported Vitest files stay: `sse.test.ts`, `links.test.ts`, `youtube.test.ts`, `highlight.test.ts`, `reader-url.test.ts`, `postChat.test.ts`. Do not edit their assertions.

### Commit subjects

1. `F04 T26 S2 Remove the embedded web UI from the API.`
2. `F04 T26 S3 Replace the Astro app with a Vue shell.`
3. `F04 T26 S4 Serve the Vue build with SPA fallback.`
4. `F04 T26 S5 Run the Vite app in Compose.`
5. `F04 T26 S6 Document the separate web origin.`

S1 is already `69b65b7`. Do not reuse it.

### Verify commands

- `make verify`
- `cd web && yarn test`
- `cd web && yarn typecheck`
- `go test ./cmd/tributary/ ./internal/config/ ./internal/api/ -count=1`

### Risks / pitfalls

- Vite’s SPA mode returns `index.html` for a missing `/assets/*.js`. The dev and preview middlewares must 404 that miss themselves. A MIME error in the browser means this rule was skipped.
- A second browser origin forces CORS on SSE. Do not point the document at port 8080.
- `script-src 'self'` is required. Vite’s client is a same-origin module URL. Do not weaken the script policy to keep HMR.
- `shadcn-vue init --defaults` installs the Inter preset. Remove that font before committing. System fonts only.
- The API container cannot reach fakeembed at `127.0.0.1:8099`. The dev overlay uses `host.docker.internal` and `host-gateway`. Do not change `tributary.dev.yaml`’s `embed.base_url`, because a host `serve` still uses that file.
- The API image is `scratch`. `make dev-up` rebuilds it with `docker compose up --build`. Do not switch the API service to `go run` inside the image.
- `TestF03GettingStartedMentionsReader` fails if getting started loses `/read/`, `Access token`, or `Conversations`.
- `astro.mdc` is wrong about the embed until S6. Follow this plan.

### Pause points

- none

### Out of scope

- T27–T33: chat stream, citation chips, source pane, reader highlight, playback, search results, AI Elements Vue, Playwright, timed samples.
- F05 accounts, sign-in, and quotas.
- Changing `POST /v1/chat`, SSE event names, or the OpenAPI contract.
- CORS, Nuxt, the Vercel AI SDK, a git submodule of AI Elements.
- Editing `.cursor/rules/decisions.mdc`.

### Execute model recommendation

- medium/small — the paths, versions, CSP string, proxy rule, and commit subjects are fixed in this plan.

## Test Plan

- Ported Vitest tests still pass (`sse` split chunks and heartbeats, link selection, reader URL, highlight).
- Go test: the API server has no UI route and does not embed `web/` output.
- Compose config test, or a documented smoke: the web service is a separate service and depends on the API.
- `yarn` typecheck via `vue-tsc --noEmit` fails the build on a type error.
- Commands: `make verify` (lint + tests, and the web build once `web/` exists)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] `make dev-up` (or the Compose project it starts) serves the Vue shell from the web container, and a client route such as `/search` returns that shell rather than a 404.
- [x] A missing hashed asset returns 404, not HTML. The Go process does not serve the shell.
- [x] The Astro app, including `.astro` files, is gone from `web/`. The docs site is unchanged.
- [x] Ported unit tests pass under Vitest.
- [x] Tests added or updated for new behavior
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `F04 T26 Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

- `make verify` green on each slice (lint, Go tests, Vitest, web build, Go build).
- `go test ./cmd/tributary/ -run 'TestServe_rootIsNotTheWebApp|TestCompose_webService' -count=1` passed after the fixes. The root test failed first with HTTP 200.
- `go test ./internal/config/ -count=1` passed. `http.serve_web_ui` is an unknown key.
- `cd web && yarn test` passed, including `server/static.test.ts` (shell, missing asset 404, CSP on HTML only, SSE chunk before upstream end, absolute-form proxy stays on the configured origin).
- `cd web && yarn typecheck` and `yarn build` passed.
- `go test ./internal/api/ -run 'TestF04WebOrigin|TestF03GettingStartedMentionsReader' -count=1` passed. The origin test failed first because getting started lacked `http://127.0.0.1:5173/`.
- `bash -n scripts/dev-up.sh scripts/dev-down.sh` passed. Docker was not required for the Compose slice.
- No `.astro` files remain under `web/`. `docs/` is still the Starlight site.
- Close-out `make verify` green on 2026-12-02 (lint, Go tests, Vitest 31, web build, Go build), including after S7.
- Definition of done: acceptance criteria checked. The static server was exercised by Vitest (shell, missing asset 404, CSP, proxied SSE, listen and proxy logs). Behavior changes had a failing test first (`TestServe_rootIsNotTheWebApp` was HTTP 200; the log test saw an empty stderr). Toolchain present: `Makefile` `verify`, `lefthook.yml` runs it, `.golangci.yml`.
- Security: no new secrets (`dev` stays the documented local token). Path traversal and a foreign proxy origin are rejected. The web server is unauthenticated because it serves the public shell and proxies; the API still checks the bearer token. User paths are not passed to a shell. New web dependencies are named in `vue.mdc` with their docs URLs. No irreversible step. Revertible with `git revert`.
- Observability: stderr JSON `outcome` `ok` on listen and `failed` on listen or proxy error, with `operation` and an error code. The log test rejects a line that contains the request path or `Authorization`.
- Docs: getting started, the configuration reference, citations, self-hosting, ADR 0027, and the README already match the separate web origin. `FUTURE.md` does not state the old embed as current behavior.

## Files Modified

- `cmd/tributary/serve.go`, `serve_test.go`, `main.go`, `compose_stack_test.go`
- `internal/config/config.go`, `config_test.go` — removed `internal/webui/`
- `Makefile`, `.gitignore`, `.dockerignore`, `.github/workflows/ci.yml`
- `tributary.example.yaml`, `tributary.dev.yaml`
- `web/` — Vite + Vue shell, shadcn-vue, `server/`, `Dockerfile`
- `deploy/compose/compose.yaml`, `compose.dev.yaml`, `scripts/dev-up.sh`, `scripts/dev-down.sh`
- Docs: getting started, configuration, citations, self-hosting, ADRs 0011, 0018, 0027, decisions index, `README.md`
- Rules: `vue.mdc`, `astro.mdc`, `general.mdc`, `local-stack.mdc`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S2 | F04 T26 S2 Remove the embedded web UI from the API. | 85b547f |
| S3 | F04 T26 S3 Replace the Astro app with a Vue shell. | 1040bae |
| S4 | F04 T26 S4 Serve the Vue build with SPA fallback. | f610d10 |
| S5 | F04 T26 S5 Run the Vite app in Compose. | 9801c10 |
| S6 | F04 T26 S6 Document the separate web origin. | 8621303 |
| S7 | F04 T26 S7 Log web server listen and proxy failures. | bb11dd9 |
| S8 | F04 T26 S8 Record close-out for the Vue app skeleton. | — |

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

Success: the script prints UI `http://127.0.0.1:5173/` and token `dev`. Then:

```text
curl -s http://127.0.0.1:5173/search | grep 'id="app"'
curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:5173/assets/missing.js
curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8080/
```

Success: the search body contains `id="app"`, the missing asset is `404`, and the API root is `404`.

Production server, after `make web-build`:

```text
cd web && WEB_ROOT=dist PORT=5173 node server/static.mjs
```

Success: stderr shows one JSON line with `"component":"web"`, `"outcome":"ok"`, and `"operation":"listen"`.

## Learnings

- Dialectic: nothing to capture. The listen and proxy log is already refused by `web/server/static.test.ts` inside `make verify`. Graph query on `static` returned EXTRACTED edges for `report()` and `start()`; no spoke edit.
- T27's bootstrap still named `astro.mdc` for `web/`. The reality note points that task at `vue.mdc`.

## Reality notes

The commit that added this stub on main is `F04 T26 S1`. The first implementation slice is S2.

Checked on 2026-12-02 at `69b65b7` (main `d1a9a86`, F03 pull request #4 merged):

- `web/` is still Astro 7 (`astro.config.mjs` proxies `/v1` and `/mcp` to `http://127.0.0.1:8080`). Libraries and Vitest files live in `web/src/lib/`. DOM components are `web/src/components/*.ts`. There is no Vue app, no `web/Dockerfile`, and no Playwright config.
- `internal/webui` embeds `dist` and serves it when `http.serve_web_ui` is true (default). CSP is set only on HTML. `make test`, `make build`, and `make test-integration` depend on `web-build`, which copies `web/dist` to `internal/webui/dist`.
- Compose services are `db` and `tributary` only. `scripts/dev-up.sh` builds the embed and runs `go run ./cmd/tributary serve` on the host. The printed UI URL is `http://127.0.0.1:8080/`.
- `docs/` is a separate Yarn package on TypeScript 7.0.2. Getting started, the configuration reference, the README, and ADR 0018 still describe the embed. `TestF03GettingStartedMentionsReader` requires the substrings `/read/`, `Access token`, and `Conversations`.
