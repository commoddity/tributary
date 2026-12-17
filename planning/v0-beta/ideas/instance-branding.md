# Instance branding

**Status**: Idea sketch (not scheduled, not numbered)

## What

Let an admin upload an instance logo from the admin panel. The uploaded image
replaces the logo in the top left of the app wherever the brand appears, without
rebuilding the web image.

## Why

The beta instance is shared by testers; branding it should be an operator
setting, not a source edit plus rebuild.

## What exists today

- Logo is a bundled SVG (`frontend/src/assets/tributary.svg`) rendered in the
  header in `frontend/src/App.vue` (`dark:invert` so it follows the theme).
- CSP is `img-src 'self' data:`, so a same-origin endpoint or `data:` URL works;
  an external image URL would not without a CSP change.
- Admin settings are a single DB row with `GET/PUT /v1/admin/settings`; there is
  no file storage or general instance-settings table yet.
- Static web build is served by nginx; the API is the only dynamic origin.

## Sketch

- Store one logo per instance, served from a public read endpoint (e.g.
  `GET /v1/branding/logo`) and uploaded/cleared from the admin panel
  (`PUT/DELETE /v1/admin/branding/logo`).
- **Two SVG variants required**: replacing the stock logo requires picking both
  the full-width logo SVG and the icon-only SVG (the icon-only one is what the
  collapsed floating capsule shows). The built-in default ships as two assets
  in the frontend, so an instance that sets no branding keeps the stock pair.
- Validate type and size (PNG/WebP/SVG, bounded bytes); sanitize SVG or reject
  it; serve with the right `Content-Type` and safe headers.
- **Confirmed**: store in the DB (bytea, covered by DB backups), with sanitized
  raster/SVG uploads.
- Frontend: fetch branding with the runtime/session load; fall back to the
  bundled SVG when none is set, so a fresh instance looks unchanged.
- Consider light/dark variants (one upload used for both, or separate files) and
  whether `dark:invert` still applies.
- Cache-busting on change so a new upload appears without a hard reload.
- Where stored: DB bytea vs. a mounted directory volume; must survive release
  image rebuilds and be covered by backups.

## Open questions

- Storage: DB row (simple, backed up with the DB) vs. mounted volume? **Decided: DB.**
- Accepted formats and max size; SVG allowed or raster only? **Decided: raster/SVG, sanitized.**
- Separate light/dark logo uploads, or one image?
- Any other brand touchpoints besides the top-left logo (page title, favicon,
  docs)? This sketch assumes the top-left logo only unless expanded.
- Read access: public (sign-in page needs it too) vs. signed-in only.

## Related ideas

- [`admin-settings-panel.md`](admin-settings-panel.md) — the Branding section.
- [`theme-palette.md`](theme-palette.md) — logo contrast on the new background.
- [`styling-improvements.md`](styling-improvements.md) — logo in the floating header.
