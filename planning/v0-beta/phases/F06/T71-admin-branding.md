# T71 — Admin settings panel and instance branding

**Status**: ✅ Complete
**Feature**: F06
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T69
**Next**: T72
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: `/admin` is rebuilt in place as a styled panel with section navigation (Users,
Invites, Settings, Spend, Branding) using shadcn-vue primitives and site tokens, and an
admin can upload/clear an instance logo stored in the database and served publicly,
replacing the bundled logo without rebuilding the web image.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-21 | created | — | Pending | stub from the confirmed F06 intent | |
| 2026-12-21 | planned | Pending | Planned | execution plan written | |
| 2026-12-21 | started | Planned | InProgress | executing the plan | |
| 2026-12-21 | completed | InProgress | ✅ Complete | all slices verified (make verify green, admin e2e green) | |

## Requirements

- [x] `/admin` route remains, rebuilt in place with left section nav (Users, Invites,
      Settings, Spend, Branding) and a styled main panel per section; loading, empty,
      error and busy states are consistent; inline feedback replaces global error
      lines; no raw server errors are shown.
- [x] Invite section: email, role, optional provider key + label, one-time ticket with
      a copy button; Users section: role select, today's usage, spend, daily limit
      override, key metadata and replace-key action; Settings: daily quick, daily
      research, monthly cap; Spend: month summary and per-subject breakdown.
- [x] Admin entry point visible only to `admin:manage` (in the floating settings menu);
      UI gate and API `403` enforcement tested.
- [x] Branding section: upload and clear an instance logo; requires both a full-width
      logo and an icon-only SVG variant (the icon-only one is what the collapsed
      floating capsule shows); accepts PNG/WebP/SVG up to a bounded size; sanitizes SVG
      or rejects it; serves with correct `Content-Type` and safe headers.
- [x] Logo stored in the database (bytea) so DB backups cover it; public read endpoint
      (e.g. `GET /v1/branding/logo`) and admin `PUT/DELETE /v1/admin/branding/logo`;
      frontend fetches it on runtime/session load, falls back to the bundled SVG pair
      when unset, and cache-busts on change.
- [x] The Beta feedback section/tab is present as a **disabled placeholder** with a
      short "available after F09" note; no feedback data/API is built in F06; F09 T60
      enables it.
- [x] Component tests for each section and an e2e proof of the admin-only gate and a
      save round-trip; branding validation/serving/fallback tests; OpenAPI entries;
      `make verify` green.

## Verification

- `make verify` green; component tests per admin section; e2e admin gate and save
  round-trip; branding validation/fallback tests.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Captured from the F06/F10 intent; original idea content is preserved in the intent and this stub.
- Open questions settled in the execution plan below.
- CSP is `img-src 'self' data:`; same-origin endpoint or data URL works.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-21
**Codebase snapshot:** `85d53aa8` on `v0b-F06-T70-theme-backgrounds`
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F06 (stage-local id)
**Task:** T71
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Goal: rebuild `/admin` as a token-styled panel with a left section nav (Users, Invites,
Settings, Spend, Branding) and add instance-branding storage/API/UI: an admin uploads
one full-width logo and one icon-only logo variant (PNG/WebP/SVG), stored in Postgres
`bytea`, served publicly via `GET /v1/branding/logo?variant=full|icon`, with frontend
fallback to bundled SVGs and cache-busting. Beta feedback appears as a disabled nav
placeholder marked "available after F09".

Key files:
- Backend:
  - `backend/database/migrations/00034_instance_branding.sql` (new)
  - `backend/database/queries/branding.sql` (new)
  - `backend/database/sqlc/` (regenerate with `make sqlc`)
  - `backend/database/store/branding.go` (new) + `branding_integration_test.go` (new)
  - `backend/branding/branding.go` (new: validation, SVG sanitization, handlers) +
    `branding_test.go` (new)
  - `backend/server/routes.go`, `backend/cmd/tributary/main.go`
  - `backend/cmd/tributary/routes_test.go` (permission map rows)
  - `backend/openapi.yaml` + `backend/api/openapi_test.go` (mount branding fake)
- Frontend:
  - `frontend/src/lib/admin.ts` (add branding calls)
  - `frontend/src/lib/branding.ts` (new: store/fallback/cache-bust)
  - `frontend/src/views/AdminView.vue` + `AdminView.test.ts`, `AdminPage.vue`
  - `frontend/src/views/ChatView.vue`, `frontend/src/components/SignInView.vue` (use
    branding logos instead of only static imports)
  - `frontend/src/App.vue` / session load (fetch branding on runtime/session load)
  - `frontend/e2e/admin.spec.ts` (new)
- Docs: `docs/src/content/docs/reference/configuration.md` (admin/branding routes),
  `docs/src/content/docs/concepts/web-app.md` (admin panel).

Invariants:
- Comments policy: no comments inside function bodies or trailing; exported Go docs
  <=3 lines (5 for functions). `make lint-comments` enforces.
- Route permission map in `backend/cmd/tributary/routes_test.go` must include every new
  route; `backend/openapi.yaml` must match `server.Mount`.
- Public logo read: `GET /v1/branding/logo?variant=full|icon` (and `variant` default
  `full`). Admin writes: `PUT /v1/admin/branding/logo` and
  `DELETE /v1/admin/branding/logo` require `auth.AdminManage`. Content-Type per stored
  bytes; `X-Content-Type-Options: nosniff`; `Cache-Control: no-store` (or ETag) on logo
  serve; SVG uploads sanitized (strip scripts, event handlers, external references,
  foreignObject) or rejected (reject on invalid/unsupported). PNG/WebP magic-byte check
  and max 256 KiB each.
- Store both variants in one DB row (bytea full + icon, content types, updated_at).
  Clear removes the row (or empties it); fallback to bundled assets when 404.
- CSP stays `img-src 'self' data:`: same-origin `/v1/branding/logo` works; use URL
  query `?v=<updated_at>` for cache-busting.
- Admin UI gate: `/admin` remains visible only for `admin:manage` (API 403 otherwise);
  menu link already gated (T69).
- Inline feedback per section; never show raw server error messages.
- `test-integration` builds cleanly; new migration reversible (`Down` drops table).
- Do not touch frozen planning or secrets.

### Tests to add
- Go unit `backend/branding/branding_test.go`: upload validation (PNG/WebP/SVG accepted
  within size; oversize/unknown rejected; SVG script/event/external ref stripped or
  rejected), serve Content-Type and safe headers, variant query (full/icon), clear,
  fallback 404 when unset, 403/401 permission enforcement, route requires admin.
- Go integration `backend/database/store/branding_integration_test.go` (`//go:build
  integration`): upsert/read/clear branding variants round-trip with bytea.
- Go `backend/api/openapi_test.go` + `backend/cmd/tributary/routes_test.go`: new routes
  covered and permission-mapped.
- Frontend `frontend/src/views/AdminView.test.ts`: section nav renders Users, Invites,
  Settings, Spend, Branding, and disabled Beta feedback ("available after F09");
  each section still works (invite+ticket copy, users role/limit/key, settings daily
  quick/daily research/monthly cap save, spend breakdown); inline feedback/error states;
  branding upload (full+icon), validation error, clear, preview; loading/empty/error.
- Frontend `AdminPage`/gate tests (if present) or new AdminPage test: non-admin sees
  no permission; admin API 403 handled.
- Frontend branding tests (`frontend/src/lib/branding.test.ts` or component): fallback
  to bundled SVGs when `/v1/branding/logo` 404s; uses runtime logos + cache-bust query
  when set.
- E2E `frontend/e2e/admin.spec.ts`: admin-only gate (non-admin no `/admin`), section
  nav switching, save round-trip (e.g. settings or cap), branding upload/preview/clear
  with route fulfillment.

### Steps
1. **Slice 1 — backend branding storage + API.**
   a. Add failing tests (`backend/branding/branding_test.go`,
      `backend/database/store/branding_integration_test.go`) for validation/sanitization,
      upload/serve/clear/fallback, permissions, and DB round-trip → verify: tests fail
      for missing package/table/store.
   b. Add migration `00034_instance_branding.sql` (`CREATE TABLE instance_branding` with
      `id smallint primary key default 1 check (id = 1)`, `full_logo bytea`, `full_type
      text`, `icon_logo bytea`, `icon_type text`, `updated_at timestamptz`; Down drops
      table). Add queries `backend/database/queries/branding.sql` (`GetBranding`,
      `UpsertBranding`, `DeleteBranding`) and run `make sqlc` → verify generated code
      updated and `make sqlc-check` clean.
   c. Add `backend/database/store/branding.go` (`Branding` type, `GetBranding`,
      `SaveBranding`, `ClearBranding`). Add `backend/branding/branding.go` with
      validation (magic bytes for PNG/WebP, SVG sanitizer), handlers for `GET
      /v1/branding/logo` (public), `PUT/DELETE /v1/admin/branding/logo` (admin),
      `BrandingDeps` and store interface. Wire in `server/routes.go`, `main.go`,
      `routes_test.go`, `openapi.yaml`, and `openapi_test.go` with fake store → verify:
      `go test ./branding ./server ./cmd/tributary ./api` passes.
   d. Commit S1 → verify: subject matches machine regex.
2. **Slice 2 — frontend branding loader and logo rendering.**
   a. Add failing test for branding fallback/cache-bust (`frontend/src/lib/branding.test.ts`)
      and update ChatView/SignInView tests expecting imported logo default when branding
      unset → verify: fail on missing module/behavior.
   b. Add `frontend/src/lib/branding.ts` (fetch `/v1/branding/logo?variant=full|icon`,
      return bundled defaults on 404/error, expose `logoUrls` refs and cache-busting
      query from response `updated_at`/ETag); call from `App.vue` runtime/session load;
      use in `ChatView.vue` and `SignInView.vue` (keep `dark:invert` only for bundled
      monochrome defaults; uploaded logos render without invert) → verify: new tests
      pass, `yarn --cwd frontend vitest run` green.
   c. Commit S2 → verify: subject matches machine regex.
3. **Slice 3 — admin panel rebuild with sections and branding UI.**
   a. Add failing `AdminView.test.ts` cases for section nav (Users, Invites, Settings,
      Spend, Branding, disabled Beta feedback placeholder with "after F09"), settings
      save (daily_quick, daily_research, monthly_cap_usd), spend per-subject breakdown,
      inline feedback/error, branding upload full+icon and clear, copy ticket button
      → verify: tests fail against current single-page view.
   b. Rebuild `frontend/src/views/AdminView.vue` with left section nav, styled cards,
      shadcn-vue `Button`, `Input`, `Select`, `Dialog`, and tokens; split into section
      components or computed sections keeping `AdminView` prop-driven + add branding
      props (`loadBranding`, `uploadBranding`, `clearBranding`). Update `AdminPage.vue`
      wiring and `frontend/src/lib/admin.ts` branding calls. Keep testids for existing
      tests where practical; inline status messages instead of global error line
      → verify: `AdminView.test.ts` passes and `yarn --cwd frontend typecheck` clean.
   c. Commit S3 → verify: subject matches machine regex.
4. **Slice 4 — e2e admin gate, section nav, save round-trip, branding.**
   a. Add `frontend/e2e/admin.spec.ts` using route-fulfill auth/API patterns (admin and
      non-admin sessions; section switching; settings/cap save round-trip; branding
      upload/preview/clear) → verify: `yarn --cwd frontend playwright test
      e2e/admin.spec.ts` green.
   b. Commit S4 → verify: subject matches machine regex.
5. **Slice 5 — docs + verify close.**
   a. Update `docs/src/content/docs/reference/configuration.md` and `concepts/web-app.md`
      for admin panel and branding endpoints; run `make verify` → verify: green.
   b. Commit S5 → verify: subject matches machine regex.
6. **Commit subjects (planned):**
   1. `V0B F06 T71 S1 Store and serve instance branding logos.`
   2. `V0B F06 T71 S2 Load instance branding with bundled logo fallback.`
   3. `V0B F06 T71 S3 Rebuild the admin panel with section navigation.`
   4. `V0B F06 T71 S4 Prove the admin gate and branding flow in the browser.`
   5. `V0B F06 T71 S5 Document the admin panel and branding endpoints.`

### Verify commands
- `make verify`
- `go -C backend test ./...`
- `yarn --cwd frontend vitest run`
- `yarn --cwd frontend typecheck`
- `yarn --cwd frontend playwright test e2e/admin.spec.ts`
- `make sqlc-check`

### Risks / pitfalls
- `make sqlc` must be run, never hand-edit `backend/database/sqlc/*.sql.go`.
- Enforce both variants required together on upload; validate magic bytes not just
  Content-Type; sanitize SVG or reject unsafe markup.
- Serve logo bytes with `nosniff` and correct content type; avoid SVG script XSS.
- `routes_test.go` permission map and `openapi.yaml` must learn all new routes in the
  same slice that adds them.
- Existing `AdminView.test.ts` asserts single-page testids (`invite-email`, `cap-input`,
  `user-*`); keep them accessible after section switching (mount section or render all
  sections) or update tests intentionally.
- Frontend logo fallback: don't request `/v1/branding/logo` in tests without stubbing
  fetch; handle non-OK gracefully. Keep `dark:invert` for stock SVGs; uploaded colors
  should not be inverted.
- E2E admin needs auth session stub with/without `admin:manage`; use existing route
  fulfill helper style from `chrome.spec.ts`.
- Large-file edits can hit the comment-guard hook `spawn E2BIG`; keep replacement
  payloads small.

### Pause points
- none

### Out of scope
- Beta feedback data/API/UI (F09 T60 enables placeholder).
- ELK plan diagram (T72), print readability (T73), F06 proof (T74).
- Other theme tokens, favicon/docs brand touchpoints beyond top-left + sign-in logos.
