# T69 — Floating capsule chrome and user navigation cleanup

**Status**: Pending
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

## Requirements

- [ ] Remove the top header bar and both side-panel 36px rails; floating capsules sit
      fixed at top-left/top-right inside the former rail area and take no space from
      the main research/chat column.
- [ ] Left capsule: wide brand logo + sidebar toggle + New chat icon; collapses to
      icon-only brand mark when the sidebar is closed; clicking the icon-only brand
      toggles the sidebar; width/wordmark animation respects `prefers-reduced-motion`;
      icon-only SVG asset ships as a separate replaceable file (placeholder copy of the
      stock logo).
- [ ] Right capsule: reader/source-panel toggle, theme toggle, settings menu and
      usage/plans button; z-index stays above the research setup blur overlay and below
      dialogs and toasts; icons conditional per view/context (source-panel icon
      disabled/hidden until a citation is open).
- [ ] New chat button has a plus-in-circle icon (`aria-hidden`, accessible name kept,
      no emoji) in the floating left capsule and the sidebar button; clicking starts a
      fresh conversation.
- [ ] Narrow screens show icon-only compact capsules; sign-in, loading, forbidden and
      limit screens keep their current layout with no capsules.
- [ ] Deleting a chat (active and archived lists) opens a confirmation dialog naming
      the conversation (safe default, destructive confirm); cancelling leaves the
      conversation and confirming removes it.
- [ ] Remove the Search/Research nav and retire `/search` and `/research` routes and
      their views (no redirect; unknown paths get the existing server 404/non-HTML
      handling).
- [ ] Settings/usage modal has Settings and Usage sections; the Usage tab shows
      effective daily quick and research limits (instance default or per-user
      override), used/limit today (e.g. `2/5`), and research plans made today and
      all-time.
- [ ] New `GET /v1/usage/me` endpoint returns daily limits, today's used counts (quick
      + research), and research plans made today/all-time; no spend/cap for ordinary
      users; OpenAPI entry and contract test; data matches the jobs/usage ledger for a
      seeded user.
- [ ] E2E/component checks prove toggling sidebar and source panel from floating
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
