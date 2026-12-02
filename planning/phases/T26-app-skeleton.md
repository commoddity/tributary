# T26 — App skeleton

**Status**: Pending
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

## Requirements

- [ ] Replace `web/` with Vite, Vue 3, vue-router, TypeScript 6 and `vue-tsc`. Yarn 4 via corepack only. Tailwind v4 and shadcn-vue initialized, `@/` aliases working, system fonts, light/dark from the OS setting (F04 D1, D13, D14).
- [ ] Dev Compose runs the database, the API and the Vite dev server. Vite proxies `/v1` and `/mcp` to the API. The browser uses relative URLs. The API does not grow a CORS allow-list (F04 D1).
- [ ] A separate web image serves the production build and applies the same proxy and the SPA fallback (a missing hashed asset is 404, an extensionless path is `index.html`). `make web-build` builds that image's input and does not copy it into the Go tree (F04 D1).
- [ ] Remove `internal/webui` and `http.serve_web_ui`. The API Dockerfile stays an API image and does not copy a web build. `go test` does not depend on `web-build`. `make verify` still builds the web app as its own step (F04 D1).
- [ ] The web server sends the page policy: `frame-src` allows `https://www.youtube-nocookie.com`, scripts and connections stay on the web origin. That header leaves the Go process with the embed (F04 D1, D10).
- [ ] Getting-started and the configuration reference: the UI is the web origin from Compose, the API keeps its own port, and `serve_web_ui` is gone (F04 D1).
- [ ] Add `.cursor/rules/vue.mdc` for `web/**`, narrow `astro.mdc` to `docs/**`, and update the spoke table in `general.mdc`. Open the Vue, Vite, Vue Router, Tailwind v4 and shadcn-vue docs before stating versions. Until that edit lands, F04 D1 wins over any embed sentence in `astro.mdc` (rules hygiene).
- [ ] Port `api`, `sse`, `links`, `youtube`, `highlight` and `reader-url` and their Vitest tests. Delete `.astro` files and the DOM components (F04 D18).
- [ ] `scripts/dev-up.sh` starts the Compose stack, including the web app, instead of embedding a UI into `go run serve`.
- [ ] No analytics, remote fonts or remote scripts (F04 Constraint).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `web/` (Vite project and its Dockerfile), `deploy/compose/compose.yaml` (web service beside the API), delete `internal/webui` serving, `Makefile` `web-build`, `scripts/dev-up.sh`, config key `http.serve_web_ui`.
- Spokes: `local-stack.mdc` for Compose, `astro.mdc` until T33 for the Yarn and docs split, `go.mdc` for removing the handler, `security.mdc` for the client.
- Pitfall: if the production web server answers a missing `/assets/*.js` with `index.html`, the browser reports a MIME error. Missing files 404. Extensionless paths get the shell.
- Pitfall: publishing the API and the web app on two browser origins forces CORS onto every SSE response. Keep one browser origin and proxy instead.
- Pitfall: `astro.mdc` still says to embed `web/` until this task narrows it. Do not follow that sentence. Follow F04 D1.
- Reference: `planning/intents/F04.md` D1, D13, D14, D18.

## Execution plan (filled by /task-1-plan)

**Date:**
**Codebase snapshot:**
**Feature:** F04
**Execute model:** medium/small (default) | large (only if justified)
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- …

### Steps
1. … → verify: …
2. Behavior change: failing test → verify: it fails for the intended reason
3. Implementation → verify: the test passes

### Tests to add
- …

### Commit subjects
1. `F04 T26 S1 One imperative sentence.`

### Verify commands
- `make verify`

### Risks / pitfalls
- …

### Pause points
- none

### Out of scope
- …

### Execute model recommendation
- medium/small (default) | large — rationale: …

## Test Plan

- Ported Vitest tests still pass (`sse` split chunks and heartbeats, link selection, reader URL, highlight).
- Go test: the API server has no UI route and does not embed `web/` output.
- Compose config test, or a documented smoke: the web service is a separate service and depends on the API.
- `yarn` typecheck via `vue-tsc --noEmit` fails the build on a type error.
- Commands: `make verify` (lint + tests, and the web build once `web/` exists)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] `make dev-up` (or the Compose project it starts) serves the Vue shell from the web container, and a client route such as `/search` returns that shell rather than a 404.
- [ ] A missing hashed asset returns 404, not HTML. The Go process does not serve the shell.
- [ ] The Astro app, including `.astro` files, is gone from `web/`. The docs site is unchanged.
- [ ] Ported unit tests pass under Vitest.
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F04 T26 Sn One sentence.`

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
| | | |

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

The commit that added this stub on main is `F04 T26 S1`. The first implementation slice is S2.
