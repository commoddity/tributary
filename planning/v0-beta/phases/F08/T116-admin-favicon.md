# T116 — Set the site favicon from the admin panel

**Status**: ✅
**Feature**: F08
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T50
**Next**: T117
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no
## Description

Path: an administrator opens Branding, chooses a favicon, and the browser tab shows it;
with nothing uploaded the tab shows the bundled mark. A browser tab cannot inherit the
page's CSS, so a one-colour mark is served as SVG that carries its own
`prefers-color-scheme` rule: black ink on light chrome, white on dark. A raster upload is
served unchanged, because recolouring a photograph is not a decision the server may make.

The logo pair gains the same tone control, which is what lets the auth page show a white
wordmark on its dark panel without a second upload.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-27 | created | — | Pending | stub from the live-instance follow-ups | |
| 2026-12-27 | planned | Pending | Planned | execution plan filled on v0b-F08-T116-admin-favicon | |
| 2026-12-27 | complete | Planned | ✅ | favicon stored, served and set from the panel; `make verify` green | |

## Requirements

- [ ] The admin Branding section accepts a favicon in SVG, PNG, WebP or ICO, previews it,
      and saves it with the logo pair; "Clear logo" removes all three.
- [ ] `GET /v1/branding/favicon` answers 200 on an instance with nothing uploaded, serving
      the bundled mark recoloured for the browser's colour scheme.
- [ ] `GET /v1/branding/logo` accepts `tone=light|dark|auto`; a one-colour SVG is recoloured
      and a multi-colour SVG or a raster image is served byte-for-byte.
- [ ] A test fails if the server's bundled mark drifts from `frontend/src/assets/tributary-icon.svg`.
- [ ] `backend/openapi.yaml` documents the favicon route, the `tone` parameter and the
      optional upload fields; `TestRoutesMatchSpec` passes.
- [ ] `make verify` green.

## Verification

- `make verify` green; the favicon and recolour tests cover default, uploaded and
  multi-colour cases.
- Manual: upload a black SVG favicon in the admin panel, reload, and see it in the tab in
  both browser themes.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- The favicon is served by the API rather than a static file so an uploaded one needs no
  second deploy and the bundled default has one owner.
- `index.html` links the route, so the tab is correct before any module runs.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-27
**Codebase snapshot:** T50 closed. `backend/branding` serves `/v1/branding/logo?variant=full|icon` from `instance_branding` (migration `00034`), sanitizes SVG on upload and refuses a missing variant. `frontend/src/lib/branding.ts` loads both variants as object URLs at mount. `index.html` has no icon link.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F08
**Task:** T116
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Three pieces. **Storage:** `instance_branding` gains nullable `favicon_logo`/`favicon_content_type` columns, so an existing row keeps serving the pair and a NULL favicon means "use the bundled mark". **Serving:** `/v1/branding/favicon` always answers 200 (stored favicon, else the embedded default); `/v1/branding/logo` gains `tone`, and a new recolour step rewrites a one-colour SVG to a given ink while leaving anything else untouched. **Admin:** a third file input, and `PUT /v1/admin/branding/logo` accepts any subset of the three fields so the favicon can change alone.

Key paths: `backend/database/migrations/00042_branding_favicon.sql`, `backend/database/queries/branding.sql`, `backend/database/store/branding.go`, `backend/branding/branding.go`, `backend/branding/favicon-default.svg`, `backend/server/routes.go`, `backend/openapi.yaml`, `backend/api/openapi_test.go`, `frontend/index.html`, `frontend/src/lib/branding.ts`, `frontend/src/lib/admin.ts`, `frontend/src/views/AdminView.vue`, `frontend/src/components/AdminModal.vue`.

Invariants:
- The favicon route is public and never 404s: a missing favicon is the bundled mark, not an error.
- Recolour applies only to an SVG whose ink is one colour. A photograph, a WebP or a two-colour SVG is served byte-for-byte.
- The uploaded SVG is already sanitized by `ValidateAndSanitize`; the recolour pass re-emits tokens and must not reintroduce a script or an event attribute.
- `instance_branding` is one row (`id = 1`); the handler reads, merges and writes, so an omitted field keeps its stored value.

### Steps

1. **S1 — Store a favicon beside the logo pair.** Migration `00042`, extended `GetInstanceBranding`/`UpsertInstanceBranding`, `store.InstanceBranding.Favicon *BrandingLogo`, integration test round trip including the NULL case.
   → verify: `make sqlc` produces no diff on a second run; `go -C backend test ./database/store -tags integration -run Branding` green.

2. **S2 — Serve a favicon that follows the browser's colour scheme.** First the failing tests in `backend/branding/branding_test.go`: a one-colour SVG gains the media rule and `currentColor` fills, a two-colour SVG is unchanged, a PNG is unchanged, an unset favicon serves the embedded default, and the embedded default equals `frontend/src/assets/tributary-icon.svg`. Then `monochromeTone` in `backend/branding/tone.go`, the `favicon` route, the `tone` parameter on the logo route, and the ICO sniff in `ValidateAndSanitize`.
   → verify: the new tests fail before `tone.go` exists and pass after; `go -C backend test ./branding`.

3. **S3 — Accept any subset of the three uploads.** `uploadBody` fields become `*string`; the handler reads the stored row, replaces what was sent, clears a favicon sent as `""`, and writes once. Route test and OpenAPI updated together.
   → verify: `go -C backend test ./branding ./cmd/tributary ./api` green; `TestRoutesMatchSpec` covers the new path.

4. **S4 — Show the favicon in the tab and set it from the panel.** `index.html` links `/v1/branding/favicon`; `AdminView.vue` gains the input and preview; `admin.ts` sends only the fields that were chosen; `branding.ts` loads the favicon object URL for the admin preview.
   → verify: `make web-test` green, including a case that saves a favicon alone.

### Tests to add
- `backend/branding/branding_test.go`: default favicon, monochrome recolour (auto/light/dark), multi-colour passthrough, PNG passthrough, ICO accepted, embedded default matches the frontend asset.
- `backend/branding/branding_test.go` (handler): PUT with only `favicon` keeps the stored pair; PUT with `favicon: ""` clears it; DELETE clears all three.
- `backend/database/store/branding_integration_test.go`: favicon round trip and NULL favicon.
- `frontend/src/views/AdminView.test.ts`: favicon-only save sends one field.
- `frontend/src/lib/branding.test.ts`: favicon URL is loaded and revoked.

### Commit subjects
1. `V0B F08 T116 S1 Store a favicon beside the logo pair.`
2. `V0B F08 T116 S2 Serve a favicon that follows the browser's colour scheme.`
3. `V0B F08 T116 S3 Accept any subset of the three branding uploads.`
4. `V0B F08 T116 S4 Show the favicon in the tab and set it from the panel.`

### Verify commands
- `go -C backend test ./branding ./database/store -tags integration -run Branding`
- `make web-test`
- `make verify`

### Risks / pitfalls
- `sqlc.narg` on `bytea` generates `[]byte`, and a nil slice is SQL NULL: that is the wanted mapping, but the store must not write an empty slice for "no favicon".
- Recolouring must rewrite both the `fill`/`stroke` attributes and the declarations inside a `style` attribute; the uploaded logo uses the latter.
- `index.html` is served with the page CSP (`img-src 'self' data: blob:`), and the favicon is same-origin, so no policy change is needed.

### Pause points
- none

### Out of scope
- A per-user favicon or theme.
- Generating raster favicons from the SVG.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F08 T116 S1 Store and serve a favicon that follows the colour scheme. | 7ea54e96 |
| S2 | V0B F08 T116 S2 Set the favicon from the admin panel. | d1c974a2 |
