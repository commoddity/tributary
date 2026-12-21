# T69 — Floating capsule chrome and user navigation cleanup

**Status**: Done
**Feature**: F06
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T68
**Next**: T70
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the chat screens use floating capsule chrome instead of the top bar and side
rails; New chat gains an icon; deleting a chat asks for confirmation; `/search` and
`/research` nav and routes are retired; and the signed-in user can open a usage/plans
modal backed by `GET /v1/usage/me`. Non-chat screens keep their current layout.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-21 | created | — | Pending | stub from the confirmed F06 intent | |
| 2026-12-21 | planned | Pending | Planned | execution plan written | |
| 2026-12-21 | started | Planned | InProgress | executing the plan | |
| 2026-12-21 | completed | InProgress | Done | slices S1–S8 committed; verify green; docs updated | |

## Requirements

- [x] Remove the top header bar and both side-panel 36px rails; floating capsules sit
      fixed at top-left/top-right inside the former rail area and take no space from
      the main research/chat column.
- [x] Left capsule: wide brand logo + sidebar toggle + New chat icon; collapses to
      icon-only brand mark when the sidebar is closed; clicking the icon-only brand
      toggles the sidebar; width/wordmark animation respects `prefers-reduced-motion`;
      icon-only SVG asset ships as a separate replaceable file (placeholder copy of the
      stock logo).
- [x] Right capsule: reader/source-panel toggle, theme toggle, settings menu and
      usage/plans button; z-index stays above the research setup blur overlay and below
      dialogs and toasts; icons conditional per view/context (source-panel icon
      disabled/hidden until a citation is open).
- [x] New chat button has a plus-in-circle icon (`aria-hidden`, accessible name kept,
      no emoji) in the floating left capsule and the sidebar button; clicking starts a
      fresh conversation.
- [x] Narrow screens show icon-only compact capsules; sign-in, loading, forbidden and
      limit screens keep their current layout with no capsules.
- [x] Deleting a chat (active and archived lists) opens a confirmation dialog naming
      the conversation (safe default, destructive confirm); cancelling leaves the
      conversation and confirming removes it.
- [x] Remove the Search/Research nav and retire `/search` and `/research` routes and
      their views (no redirect; unknown paths get the existing server 404/non-HTML
      handling).
- [x] Settings/usage modal has Settings and Usage sections; the Usage tab shows
      effective daily quick and research limits (instance default or per-user
      override), used/limit today (e.g. `2/5`), and research plans made today and
      all-time.
- [x] New `GET /v1/usage/me` endpoint returns daily limits, today's used counts (quick
      + research), and research plans made today/all-time; no spend/cap for ordinary
      users; OpenAPI entry and contract test; data matches the jobs/usage ledger for a
      seeded user.
- [x] E2E/component checks prove toggling sidebar and source panel from floating
      controls, no rail exists, chrome stays above the dim overlay, New chat accessible
      name and fresh conversation, delete confirm behavior, retired routes, and usage
      tab fixture data; `make verify` green.

## Verification

- `make verify` green; e2e checks pass for floating chrome toggles, no rails, dim
  overlay layering, New chat, delete confirmation, retired routes, and usage modal.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Captured from the F06/F10 intent; original idea content is preserved in the intent and this stub.
- Settings menu keeps current items for now (subject, sign out, corpus stats, debug
  when enabled) plus an admin link where permitted; menu reorganization is deferred.
- Operator supplies the icon-only brand SVG; placeholder is a replaceable copy of the
  stock logo.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-21
**Codebase snapshot:** `31d495c1` on `v0b-F06-T69-floating-chrome`
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F06 (stage-local id)
**Task:** T69
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Goal: give chat screens floating capsule chrome at the top-left and top-right corners
(removing the full-width header in `App.vue` and the two 36px rails in `ChatView.vue`),
add a plus-in-circle icon to New chat, confirm chat deletion, retire `/search` and
`/research` routes/views, and add a centred Settings/Usage modal backed by a new
`GET /v1/usage/me` endpoint.

Key files:
- Go: `backend/database/queries/research.sql`, `backend/database/sqlc/` (generated),
  `backend/database/store/research.go`, `backend/api/usage.go` (new),
  `backend/api/usage_test.go` (new), `backend/api/openapi_test.go`,
  `backend/server/routes.go`, `backend/openapi.yaml`, `backend/cmd/tributary/main.go`,
  `backend/database/store/usage_integration_test.go` (new, build tag integration).
- Frontend: `frontend/src/App.vue` + `App.test.ts`, `frontend/src/views/ChatView.vue` +
  `ChatView.test.ts`, `frontend/src/router.ts` + `router.test.ts` (new),
  `frontend/src/components/ResearchDock.vue`, `frontend/src/components/SettingsMenu.vue`,
  `frontend/src/components/UsageModal.vue` (new) + `UsageModal.test.ts` (new),
  `frontend/src/lib/usage.ts` (new), `frontend/src/lib/api.ts`,
  `frontend/src/assets/tributary-icon.svg` (new), `frontend/src/views/SearchView.vue`,
  `frontend/src/views/ResearchView.vue` (delete plus `.test.ts`),
  `frontend/e2e/setup-panel.spec.ts`, new `frontend/e2e/chrome.spec.ts`.

Invariants:
- Comments: no comment inside function bodies, no trailing comments; exported Go docs
  <=3 lines (5 for functions). `make lint-comments` enforces.
- Every route in `server.Mount` must appear in `backend/openapi.yaml` and be exercised
  by `TestRoutesMatchSpec` in `backend/api/openapi_test.go` (register a `Usage` family
  in `server.Deps` and pass its fake deps in that test).
- Usage request type names: `GET /v1/usage/me` requires `auth.ChatUse`.
- Research counts come from `research_jobs` (`CountOwnedResearchJobsSince` for today,
  new `CountOwnedResearchJobs` for all-time). Quick used count comes from
  `DailyQuickRequests` (`usage_events` `kind='quick'`).
- Effective daily limits: `Overrides.For(ctx, subject)`, and on error fall back to DB
  `Settings(ctx)` (`DailyQuick`/`DailyResearch`), matching `Limiter.Reserve`.
- The floating capsule chrome is `z-40 bg-background`, above the research setup blur
  (`z-30`) and below dialogs/toasts (`z-50`), and must not consume space in the chat
  column (`fixed` positioning).
- `GET /v1/usage/me` returns no spend/cap fields.
- Retired `/search` and `/research`: no redirects; remove routes, views, and unit tests.
- New chat icon: `CirclePlusIcon` (Lucide) with `aria-hidden="true"`; keep accessible
  name `"New chat"` and no emoji.
- Delete confirmation: reuse `ConfirmDialog.vue`, destructive confirm, names the
  conversation; both active and archived rows trigger it.

### Tests to add
- Go unit (`backend/api/usage_test.go`): `GET /v1/usage/me` returns 200 JSON with
  effective quick/research daily limits, today's quick used, today's research used, and
  research plans today/all-time; verifies no spend/cap fields; verifies 401 without a
  token; verifies overrides are used and DB fallback applies on override error.
- Go integration (`backend/database/store/usage_integration_test.go`, `//go:build
  integration`): seed research jobs for a subject today and earlier and assert
  `CountOwnedResearchJobs`/`CountOwnedResearchJobsSince` and `DailyQuickRequests`.
- Frontend `frontend/src/router.test.ts`: `/search` and `/research` are not matched
  routes and remain unresolved.
- Frontend `App.test.ts`: no `[data-testid="app-header"]`, no Search/Research nav links;
  non-chat gate screens render no capsule chrome; the app view renders floating capsules
  with `fixed`, `z-40`, `bg-background` classes.
- Frontend `ChatView.test.ts`: no `w-9` rails; sidebar toggle from left capsule and
  source-panel toggle from right capsule work; left capsule collapses to icon-only brand
  and clicking it reopens the sidebar; New chat button/icon has accessible name
  `New chat` and starts a fresh conversation; delete active and archived rows opens
  confirm dialog naming the conversation, cancel leaves it, confirm deletes it; usage
  button opens the modal.
- Frontend `UsageModal.test.ts`: fixture fetch `/v1/usage/me`; Settings and Usage tabs
  render; Usage shows `used/limit` values (`2/5`), effective limits, research plans
  today/all-time.
- E2E `frontend/e2e/chrome.spec.ts`: floating capsules visible, no rails, toggles work,
  chrome stays above dim overlay, New chat accessible name and fresh conversation,
  delete confirm cancel/confirm, retired routes return non-app handling, usage modal
  fixture data.

### Steps
1. **Slice 1 — backend `GET /v1/usage/me`.**
   a. Add failing tests in `backend/api/usage_test.go` for the endpoint and in
      `backend/database/store/usage_integration_test.go` for the counts →
      verify: `go test ./api -run TestUsageMe` fails (route/handler missing) and the
      integration test fails to compile or find `CountOwnedResearchJobs`.
   b. Add `-- name: CountOwnedResearchJobs :one` query in
      `backend/database/queries/research.sql`; run `make sqlc` → verify: generated
      `backend/database/sqlc/research.sql.go` and `querier.go` include
      `CountOwnedResearchJobs`, and `git diff` shows only generated files.
   c. Add store methods `CountOwnedResearchJobs` and `CountOwnedResearchJobsSince` in
      `backend/database/store/research.go`; add `backend/api/usage.go` with
      `UsageDeps`, `UsageStore` interface (`Settings`, `DailyQuickRequests`,
      `CountOwnedResearchJobs`, `CountOwnedResearchJobsSince`), and `NewUsage`;
      add `Usage *api.UsageDeps` to `server.Deps` and mount `GET /v1/usage/me`
      with `auth.ChatUse` in `backend/server/routes.go`; wire in
      `backend/cmd/tributary/main.go` using `limiter.Overrides` and `st` →
      verify: `backend/api/usage_test.go` passes and `go test ./server ./api` passes.
   d. Document `/v1/usage/me` and a `UsageMe` schema in `backend/openapi.yaml`;
      register `Usage: &api.UsageDeps{...}` (with a fake store) in
      `backend/api/openapi_test.go` → verify: `go test ./api -run TestRoutesMatchSpec`
      passes.
   e. Run `go test ./...` and commit S1 → verify: subject matches the machine regex.

2. **Slice 2 — retire `/search` and `/research` routes and views.**
   a. Add failing `frontend/src/router.test.ts` asserting `router.resolve('/search')`
      and `router.resolve('/research')` have no matched component → verify:
      `yarn -C frontend vitest run src/router.test.ts` fails because routes exist.
   b. Remove `/search` and `/research` route entries and imports from
      `frontend/src/router.ts`; delete `frontend/src/views/SearchView.vue`,
      `frontend/src/views/ResearchView.vue`, `frontend/src/views/SearchView.test.ts`,
      `frontend/src/views/ResearchView.test.ts` → verify: new router test passes;
      `yarn -C frontend typecheck` still clean.
   c. Commit S2 → verify: subject matches machine regex.

3. **Slice 3 — chat delete confirmation.**
   a. Add failing tests in `frontend/src/views/ChatView.test.ts`: clicking Delete on an
      active item opens `ConfirmDialog` naming the conversation; cancel sends no DELETE;
      confirm sends DELETE and removes the row; same for an archived item → verify:
      tests fail because delete is immediate today.
   b. In `ChatView.vue` add `pendingDelete` state, change row delete buttons to open the
      dialog naming `conversationLabel(item)`, render `ConfirmDialog` with destructive
      confirm/cancel and testids, call `removeChat` only on confirm → verify: new tests
      pass and existing delete/archive test still passes (update it to confirm).
   c. Commit S3 → verify: subject matches machine regex.

4. **Slice 4 — floating capsule chrome and New chat icon.**
   a. Add `frontend/src/assets/tributary-icon.svg` (placeholder icon-only copy of the
      stock logo mark).
   b. Add failing tests in `App.test.ts` and `ChatView.test.ts` for: no `app-header`,
      no Search/Research nav, gate screens have no capsules, capsules are `fixed z-40
      bg-background`, no `w-9` rails, sidebar/source toggles in capsules, left capsule
      collapse/expand and icon-only brand click, New chat accessible name and fresh
      conversation → verify: tests fail on current header/rails.
   c. Update `App.vue`: remove `<header data-testid="app-header">` and nav; pass
      `subject`, `onSignOut`, `debugExportOn`, `conversationId`, and app state to the
      router view as props (`<router-view v-slot="{ Component }"><component :is="...`
      passing props) or move the chrome into `ChatView` (choose moving chrome into
      `ChatView` so gate screens automatically have none; pass runtime/session data
      through props/router-view).
   d. Update `ChatView.vue`: remove both `w-9` rail divs; add fixed left capsule
      (`data-testid="app-chrome-left"`) with brand link/icons, sidebar toggle, New chat
      button with `CirclePlusIcon`; add fixed right capsule
      (`data-testid="app-chrome-right"`) with source toggle, debug export, theme
      toggle, settings menu, usage button; add `data-testid="app-chrome"` group or use
      `app-chrome-right` as measurement anchor; transitions use `motion-reduce:transition-none`.
   e. Update `ResearchDock.vue` `chromeBottom()` to measure
      `[data-testid="app-chrome-right"]`; update `setup-panel.spec.ts` to the same
      selector → verify: `frontend/e2e/setup-panel.spec.ts` centering check still holds.
   f. Update `App.test.ts`, `ChatView.test.ts` legacy header/rail assertions → verify:
      `yarn -C frontend vitest run` passes; `yarn -C frontend typecheck` passes.
   g. Commit S4 → verify: subject matches machine regex.

5. **Slice 5 — Settings/Usage modal.**
   a. Add failing `frontend/src/components/UsageModal.test.ts`: mount with fixture
      `/v1/usage/me` data; assert modal has `Settings` and `Usage` tabs; Usage shows
      effective quick/research limits, `2/5`-style used/limit, research plans today and
      all-time; Settings shows subject and sign out.
   b. Add `frontend/src/lib/usage.ts` (`UsageMe` type + `getUsageMe()`), add
      `UsageModal.vue` using Dialog primitives with tab buttons and testids, wire the
      right-capsule usage button to open it (`data-testid="usage-open"`), and keep
      `SettingsMenu` items plus an admin link only when `auth.hasPermission('admin:manage')`
      → verify: `UsageModal.test.ts` passes.
   c. Add simple component/router coverage that the admin link appears only with
      `admin:manage` → verify: tests pass.
   d. Commit S5 → verify: subject matches machine regex.

6. **Slice 6 — e2e proof for chrome.**
   a. Add `frontend/e2e/chrome.spec.ts` covering the e2e cases listed in Tests to add,
      using the existing route-fulfill pattern from `views.spec.ts` /
      `setup-panel.spec.ts` → verify: `yarn -C frontend playwright test e2e/chrome.spec.ts`
      passes against the local dev server.
   b. Commit S6 → verify: subject matches machine regex and `make verify` is green.

### Commit subjects
1. `V0B F06 T69 S1 Serve the signed-in user's usage and research counts.`
2. `V0B F06 T69 S2 Retire the Search and Research web routes.`
3. `V0B F06 T69 S3 Confirm before deleting a conversation.`
4. `V0B F06 T69 S4 Replace the header and rails with floating capsule chrome.`
5. `V0B F06 T69 S5 Add the centred settings and usage modal.`
6. `V0B F06 T69 S6 Prove the floating chrome behavior in the browser.`

### Verify commands
- `make verify`
- `make -C frontend test` (or `yarn -C frontend vitest run`)
- `yarn -C frontend typecheck`
- `yarn -C frontend playwright test e2e/chrome.spec.ts e2e/setup-panel.spec.ts`

### Risks / pitfalls
- `router-view` prop passing: Vue Router renders `ChatView` at `/`; the chrome needs
  session subject, sign-out, debug flag, and conversation id. Pass them as route props
  (`props: true` or wrapper component) or move chrome into `ChatView` and pass App state
  via props/`provide`. Do not leave stale `app-header` references in tests or
  `ResearchDock`.
- `ChatView` has pre-existing tests asserting immediate delete and always-visible
  source toggle; update only facts the task changes, preserving other coverage.
- `TestRoutesMatchSpec` mounts many families; a new `Usage` dep must be non-nil there
  or the mounted patterns omit the route and the test fails.
- `sqlc` generated files must not be hand-edited; run `make sqlc` after the query edit.
- Existing `App.test.ts` debug-button placement test targets header order; adapt it to
  the right capsule order.
- `z-40` must remain on both capsules with a solid `bg-background`, else the dim overlay
  shows through or covers controls.

### Pause points
- none

### Out of scope
- Admin panel redesign and instance branding (T71), including the admin settings menu
  reorganization beyond adding the permission-gated admin link.
- Theme palette change (T70).
- ELK plan diagram (T72).
- Print report styling (T73).
- Full settings menu reorganization; other brand touchpoints.

## Commits

| S | Subject | SHA |
| --- | --- | --- |
| S1 | V0B F06 T69 S1 Serve the signed-in user's usage and research counts. | d8a23475 |
| S2 | V0B F06 T69 S2 Retire the standalone search and research views. | e67fe30d |
| S3 | V0B F06 T69 S3 Confirm before permanently deleting a chat. | 47668601 |
| S4 | V0B F06 T69 S4 Replace the header and rails with floating capsule chrome. | e56f7fbb |
| S5 | V0B F06 T69 S5 Add the centred settings and usage modal. | 997c934a |
| S6 | V0B F06 T69 S6 Prove the floating chrome behavior in the browser. | 07013906 |
| S7 | V0B F06 T69 S7 Keep the floating capsule compact on narrow screens. | 3d9138e3 |
| S8 | V0B F06 T69 S8 Remove unused chrome imports flagged by lint. | 513b88c4 |
| S9 | V0B F06 T69 S9 Record close-out for floating capsule chrome. | — |

## Verification

- `make verify` green (golangci-lint, lint-boundaries, lint-numerals, lint-commit-subject, lint-guard, lint-config-channels, lint-e2e-live, lint-release-config, sqlc check, ERD check, Go tests, web lint, web tests, web build, Go build).
- `go test ./api ./server ./cmd/tributary` green including `TestUsageMe_*`, `TestRoutesMatchSpec`, `TestRoutePermissions`.
- `yarn vitest run` green (82 files, 887 tests) and `yarn typecheck` clean.
- `yarn playwright test e2e/chrome.spec.ts e2e/setup-panel.spec.ts` green (6 tests).
- Security: endpoint requires `auth.ChatUse`; all queries parameterised; no secrets or new dependencies; reversible via `git revert`.
- Observability: usage handler logs overrides fallback (warn) and store failures (error).

## Learnings

- `yarn -C frontend` is not supported by Yarn 4; use `yarn --cwd frontend` or run from `frontend/`.
- Every new route in `server.Mount` also needs a row in `cmd/tributary/routes_test.go`'s permission map in addition to `openapi.yaml`.
- The comment-guard `preToolUse` hook can fail with `spawn E2BIG` on very large files; small targeted edits or avoiding giant replacement payloads works.
- Moving chrome into `ChatView` via `router-view` slot props cleanly keeps gate screens chrome-free; avoid a prop named `conversationId` colliding with the conversation composable ref.
- On desktop the source panel defaults open, so e2e toggle tests should assert visibility flips rather than assuming it starts closed.

## Manual test

1. Run `make dev-up` (or `make web-dev`) and open `http://127.0.0.1:5173/` after signing in.
2. Confirm there is no full-width top bar and no 36px side rails; floating capsules sit at top-left and top-right.
3. Toggle the sidebar from the left capsule: it widens to the wordmark when open and collapses to the icon-only brand mark when closed; clicking the icon reopens it. Toggle the source panel from the right capsule.
4. Click the **New chat** icon in the capsule and the sidebar button; both start a fresh conversation and keep an accessible name.
5. Click Delete on an active or archived conversation: the dialog names the conversation; Cancel leaves it, Delete removes it.
6. Visit `/search` and `/research`: the SPA no longer matches those routes.
7. Open the right capsule Usage button: the centred modal shows Settings and Usage tabs; Usage shows e.g. `2/5` quick answers today, research turns used/limit, and research plans today/all-time.
8. Open the research setup panel: the blur overlay sits below the floating capsules and the capsule controls stay clickable.