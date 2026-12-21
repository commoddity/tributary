# Admin panel for instance settings

**Status**: Idea sketch (not scheduled, not numbered)

## What

Replace the `/admin` page with a polished admin panel, styled like the rest of the
site, where admins can review and change every instance setting in one place.

## Why

The current `/admin` screen works but looks like a bare form: plain tables, default
inputs, no section structure, and a separate "Back to chat" link. It is the only
operator surface in the product, and beta testers may see it (admins are beta
testers too). It should look like it belongs to the same app.

## What exists today

- Route `/admin` -> `frontend/src/views/AdminPage.vue` -> prop-driven
  `frontend/src/views/AdminView.vue`.
- Admin API (`backend/server/routes.go`, `backend/admin/**`, `backend/openapi.yaml`):
  - `GET /v1/admin/users` — role, today's quick usage, spend, daily limit, key meta.
  - `POST /v1/admin/users` — invite with role and optional provider key.
  - `PUT /v1/admin/users/{id}/roles`, `/limits`, `/key`.
  - `GET/PUT /v1/admin/settings` — instance defaults: `daily_quick`,
    `daily_research`, `monthly_cap_usd`.
  - `GET /v1/admin/spend` — month-to-date spend, outstanding, cap, per-subject
    breakdown.
- Access is guarded in the UI by `admin:manage` and by the API (`403` otherwise).
- Local stack has a sibling `local-stack` home page not in this repo.

## Sketch

- Keep the route path `/admin`; rebuild the page in place.
- Layout: left section nav (Users, Invites, Settings, Spend, Branding), main
  panel per section; use existing shadcn-vue primitives (`Button`, `Dialog`,
  cards, inputs) and the site's tokens (Chivo, Abresto display face, radius,
  muted surfaces).
- Sections:
  - **Invite**: email, role, optional key + label; show the one-time ticket with
    a copy button.
  - **Users**: table with role select, today's usage, spend, daily limit
    override, key metadata and replace-key action. Inline feedback instead of a
    global error line.
  - **Settings**: instance defaults (daily quick, daily research, monthly cap).
  - **Spend**: current month summary and per-subject breakdown.
  - **Branding**: links to the instance-branding idea (separate file).
- Loading, empty, error and busy states styled consistently with the app; no raw
  server errors shown (current rule).
- Admin entry point visible only to `admin:manage` (e.g. in the settings menu).
- **Future Beta feedback section** (planned in F08): a section listing collected beta
  feedback responses (report survey summaries, citation ratings, unavailable-data flags)
  with a detail view for one self-contained snapshot and an export action producing the
  JSONL bundle. F08 delivers the admin API and CLI export only; this panel section is
  not built in F08.

## Ordering (decided 2026-12-18)

Scheduled after F08 (whose admin API and CLI export it consumes for the Beta feedback
section) and after [`styling-improvements.md`](styling-improvements.md), whose floating
chrome and settings menu the panel is built in.

## Open questions

- Does the panel keep all current sections first, or drop/merge any?
- Is a section nav worth it at this size, or one scrolling page with anchors?
- Should users' per-user `daily_research` limit be editable too (API accepts it,
  the current view only renders `daily_quick`)?
- Where does the admin link live in the new floating chrome (settings menu item)?
- Tests: component tests for each section plus an e2e proof of an admin-only
  gate and a save round-trip.

## Related ideas

- [`instance-branding.md`](instance-branding.md) — the Branding section.
- [`styling-improvements.md`](styling-improvements.md) — floating top-bar chrome.
