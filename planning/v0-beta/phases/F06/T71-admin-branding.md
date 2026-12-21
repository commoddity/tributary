# T71 — Admin settings panel and instance branding

**Status**: Pending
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

## Requirements

- [ ] `/admin` route remains, rebuilt in place with left section nav (Users, Invites,
      Settings, Spend, Branding) and a styled main panel per section; loading, empty,
      error and busy states are consistent; inline feedback replaces global error
      lines; no raw server errors are shown.
- [ ] Invite section: email, role, optional provider key + label, one-time ticket with
      a copy button; Users section: role select, today's usage, spend, daily limit
      override, key metadata and replace-key action; Settings: daily quick, daily
      research, monthly cap; Spend: month summary and per-subject breakdown.
- [ ] Admin entry point visible only to `admin:manage` (in the floating settings menu);
      UI gate and API `403` enforcement tested.
- [ ] Branding section: upload and clear an instance logo; requires both a full-width
      logo and an icon-only SVG variant (the icon-only one is what the collapsed
      floating capsule shows); accepts PNG/WebP/SVG up to a bounded size; sanitizes SVG
      or rejects it; serves with correct `Content-Type` and safe headers.
- [ ] Logo stored in the database (bytea) so DB backups cover it; public read endpoint
      (e.g. `GET /v1/branding/logo`) and admin `PUT/DELETE /v1/admin/branding/logo`;
      frontend fetches it on runtime/session load, falls back to the bundled SVG pair
      when unset, and cache-busts on change.
- [ ] The Beta feedback section/tab is present as a **disabled placeholder** with a
      short "available after F09" note; no feedback data/API is built in F06; F09 T60
      enables it.
- [ ] Component tests for each section and an e2e proof of the admin-only gate and a
      save round-trip; branding validation/serving/fallback tests; OpenAPI entries;
      `make verify` green.

## Verification

- `make verify` green; component tests per admin section; e2e admin gate and save
  round-trip; branding validation/fallback tests.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Captured from the F06/F10 intent; original idea content is preserved in the intent and this stub.
- Open questions to settle in execution planning: keep all current sections or
  merge/drop; section nav vs one scrolling page; whether per-user `daily_research` is
  editable; admin link placement in the floating chrome; light/dark logo variants;
  other brand touchpoints (assumed top-left logo only); public read access is required
  for the sign-in page.
- CSP is `img-src 'self' data:`; same-origin endpoint or data URL works.
