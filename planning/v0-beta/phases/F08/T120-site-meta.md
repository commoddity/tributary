# T120 — Name the instance and describe it to crawlers

**Status**: ✅
**Feature**: F08
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T116
**Next**: —
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no
## Description

Path: an administrator types a site name and a description in Branding, uploads an
Open Graph image, and a branded instance shows none of the product's own name anywhere a
visitor or a crawler can see it — the tab, the page title, the social preview, the
wordmark's alt text. An instance that sets nothing keeps the product's name, which is the
correct default rather than a leak.

The tags have to be in the **served HTML**, not set by a script: a link unfurler reads the
response body and never runs the app.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-27 | created | — | Pending | stub from the live-instance follow-ups | |
| 2026-12-27 | started | Pending | InProgress | plan and implementation on v0b-F08-T120-site-meta | |
| 2026-12-27 | complete | InProgress | ✅ | site name, description and preview image; tags injected into the served HTML; `make verify-all` green | |

## Requirements

- [ ] The admin Branding section takes a site name, a description and an Open Graph image
      (PNG, WebP, JPEG or SVG, 256 KiB), saved independently of the logo pair.
- [ ] `GET /v1/branding/meta` is public and always answers, returning the instance's name
      and description, or the product's own when nothing is set.
- [ ] The web server rewrites `<title>` and injects `og:title`, `og:description`,
      `og:image`, `og:image:alt`, `og:site_name`, `og:type` and `twitter:card` into the
      served `index.html`, escaped, with an absolute image URL built from the request.
- [ ] The web server survives an unreachable API: it serves the unmodified shell rather
      than an error page, and caches the answer so a page load is not a database read.
- [ ] No surface a visitor reaches shows the product's name when a site name is set: the
      tab, the wordmark alt text, the sign-in screen, the desktop-only notice.
- [ ] `make verify` green, and a test fails if a bundled default returns to a hardcoded
      product name in a component.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-27
**Codebase snapshot:** T116 closed. `instance_branding` holds the logo set, the favicon, and (from T116) a `tone` parameter on both image routes. `index.html` hardcodes `<title>Tributary</title>`. `frontend/server/static.mjs` streams `index.html` from disk and sets the page CSP. `frontend/src/lib/branding.ts` loads the logo pair at mount.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F08
**Task:** T120
**Behavior change:** yes
**Irreversible:** no

### Context for executor

The site's identity is three fields on the existing `instance_branding` row, one public meta route, and a rewrite of the shell the web server sends. The rewrite is the point: a link unfurler reads the response body and never runs the app, so `og:` tags set by a script are invisible.

Key paths: `backend/database/migrations/00043_branding_site_meta.sql`, `backend/database/queries/branding.sql`, `backend/database/store/branding.go`, `backend/branding/site.go`, `backend/branding/branding.go`, `backend/server/routes.go`, `backend/openapi.yaml`, `frontend/server/site-meta.mjs`, `frontend/server/static.mjs`, `frontend/src/lib/branding.ts`, `frontend/src/lib/admin.ts`, `frontend/src/views/AdminView.vue`.

Invariants:
- The API never learns the public origin: it returns `image_path` relative, and the web server makes it absolute from `Host` and `X-Forwarded-Proto`.
- The web server must survive an unreachable API: serve the shell unchanged, never an error page, and cache the answer so a page load is not a database read.
- Every injected value is escaped; the name reaches both an attribute and a text node.
- A site name set to empty means "the product's name", which is the correct default rather than a leak.

### Steps
1. **S1 — Store and serve the identity.** Migration, queries, `sqlc`, the store, `site.go`, the meta and OG-image routes, and the upload fields. Tests first for the fallback chain and the name validation.
   → verify: `go -C backend test ./branding` green; `TestRoutesMatchSpec` green.
2. **S2 — Write the tags into the served shell.** `site-meta.mjs` and its test, then `static.mjs`: async shell path, 30-second cache, unreachable-API fallback.
   → verify: `yarn vitest run server/` green, including the burst-reads-once and unreachable cases.
3. **S3 — Set it from the panel and remove the product name from the app.** `branding.ts` site meta, alt text from the name, the admin fields, `AdminView.test.ts` cases.
   → verify: `make web-test` green.
4. **S4 — Brand the auth side too.** The deploy seed's tenant name becomes a placeholder and the applier takes `SITE_NAME`.
   → verify: `bash scripts/test-auth-branding.sh` green.

### Tests to add
- `backend/branding/site_meta_test.go`: fallback chain, stored name, OG image preference, name-only save, overlong name, clearing, trimming.
- `frontend/server/site-meta.test.ts`: title replacement, tag order, escaping, fallback, absolute image, origin derivation, card choice.
- `frontend/server/static.test.ts`: tags in the served shell, unreachable API, one read per burst.
- `frontend/src/views/AdminView.test.ts`: name and description save, unchanged name sends nothing, OG image upload.

### Commit subjects
1. `V0B F08 T120 S1 Store the site name and serve it to the shell.`
2. `V0B F08 T120 S2 Write the instance's name and tags into the served HTML.`
3. `V0B F08 T120 S3 Set the site name from the admin panel.`
4. `V0B F08 T120 S4 Name the auth tenant from the same command.`
5. `V0B F08 T120 S5 State the site name and the tags on the reference pages.`
6. `V0B F08 T120 S6 Poll the settled status geometry instead of measuring once.`

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F08 T120 S1 Store the site name and serve it to the shell. | e92f5ad0 |
| S2 | V0B F08 T120 S2 Write the instance's name and tags into the served HTML. | ae4a1d33 |
| S3 | V0B F08 T120 S3 Set the site name from the admin panel. | d889fb6e |
| S4 | V0B F08 T120 S4 Name the auth tenant from the same command. | 041de6f6 |
| S5 | V0B F08 T120 S5 State the site name and the tags on the reference pages. | c5a2406f |
| S6 | V0B F08 T120 S6 Poll the settled status geometry instead of measuring once. | 112c24c6 |

### Verify commands
- `go -C backend test ./branding ./api ./cmd/tributary`
- `make web-test`
- `make verify`

### Risks / pitfalls
- `sqlc.arg` on a non-null `text` column with an empty default is fine; the empty string is the "not branded" marker, so no NULL handling is needed for the name.
- `AbortSignal.timeout` needs Node 17+; the image already runs Node 24.
- A test that stubs `fetch` globally must not break the branding load that runs at mount.

### Pause points
- none

### Out of scope
- A per-page title for a conversation.
- Structured data (JSON-LD).

## Verification

- `make verify` green; the meta route, the injection and the fallback each have a test.
- Manual: set a site name in Branding, `curl -s https://<app>/ | head -20`, and see the
  name in `<title>` and in the `og:` tags; clear it and see the product's name return.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- `og:image` wants an absolute URL. The API cannot know the public origin, so it returns a
  relative path and the web server makes it absolute from the request's `Host` and
  `X-Forwarded-Proto`.
- The Open Graph image falls back to the uploaded full logo, then to the bundled mark, so
  a minimal setup still previews with the instance's own mark.
