# Styling improvements

**Status**: Idea sketch (not scheduled, not numbered)

A group of small UI changes under one idea. Each item is small and independent;
they can be split into tasks later.

## Shared reference

The floating, capsule-based layout in the DeepSeek interface screenshots:
- Top-left brand mark beside a small rounded capsule holding a set of icons
  (sidebar toggle, new chat).
- History list grouped by time with an ellipsis / hover action row per chat.
- Floating right-side controls and a reader/configuration panel, without a
  full-height top bar or side rails.

## Ordering (decided 2026-12-18)

Scheduled after F08 and before the admin settings panel. The admin panel inherits this
floating chrome (capsules, no top bar or rails, settings menu), so the chrome lands
first; see [`admin-settings-panel.md`](admin-settings-panel.md).

## What exists today

- Header in `frontend/src/App.vue` (`data-testid="app-header"`): logo, a `nav`
  with **Search** and **Research** links, then debug export, theme toggle,
  settings menu.
- Conversation sidebar and right-hand source panel in
  `frontend/src/views/ChatView.vue`, each flanked by a 36px (`w-9`) rail
  holding toggle buttons; `New chat` is a full-width secondary button; delete
  is an immediate icon button (no confirm).
- No usage/plans panel for ordinary users; the session exposes only subject,
  permissions and the limit state.

## Confirmed decisions

- **Rails removed**: drop the left and right `w-9` rail columns and their
  toggle buttons. The floating capsules open/close the panels directly.
- **Left area**: shows chat history (left panel). An icon in the left capsule
  opens/collapses the chat sidebar, and the capsule widens into the brand
  capsule while the sidebar is open.
- **Right area**: shows the reader/source panel (right panel). An icon in the
  right capsule opens/collapses it.
- **Settings / usage**: opens a centred modal with tabs/sections: Settings and
  Usage (one modal, not two surfaces).
- **Top bar removed**: the full-width header bar is deleted; the floating
  capsules sit fixed at the top-left / top-right inside the former rail area,
  so they take no space from the main research/chat column (the point of the
  change is extra vertical space for the main flow).
- **No capsules on non-chat screens**: sign-in, loading, forbidden and limit
  screens keep their current layout (no floating capsules).
- **Narrow screens**: icon-only compact capsules that collapse/wrap.
- **Settings menu**: keep current items for now (subject, sign out, corpus
  stats, debug where enabled) plus an admin link where permitted; reorganizing
  the menu contents is deferred to when this becomes a full intent.

## 1. Floating conditional sidebar icons (replaces the top bar and rails)

- Remove the top header bar and both side-panel rails.
- **Left capsule**: brand mark (wide existing logo; icon-only SVG to be
  supplied by the operator — like the reference) + an icon that toggles the
  chat sidebar + a new-chat icon.
  - **Capsule state**: wide brand capsule while the chat sidebar is open;
    collapses to the icon-only brand mark when the sidebar is closed. Clicking
    the icon-only brand toggles the sidebar open. Animate the capsule width
    (~200ms ease), cross-fade the wordmark and animate the icons to/from the
    panel; respect `prefers-reduced-motion`.
  - Icon-only asset: ship a copy of the stock logo as a separate asset file so
    the operator can simply replace the icon-only SVG and have it work.
    Instance branding (if used) must require picking both a full-width and an
    icon-only SVG.
  - New chat shows icon + "New chat" label in the wide state and the icon alone
    in the icon-only state.
- **Right capsule**: an icon to toggle the reader/source panel, plus
  theme toggle, settings menu and a usage/plans button.
- **z-index**: stays above the research setup's blur overlay and below dialogs
  and toasts, same role the header had; the chrome must stay clickable above
  the dim.
- Icons are conditional per view/context (e.g. the source-panel icon is
  disabled or hidden until a citation is open, as today's rail toggle is).
- Verify: e2e checks for toggling the sidebar and source panel from the
  floating controls, that no rail exists, and that the chrome stays above the
  dim overlay.

## 2. Improve the New Chat button with an icon

- Add a plus-in-circle style icon (matching the reference capsule) to the
  **New chat** action, both in the floating left capsule and on the sidebar
  `New chat` button.
- Accessibility: icon is `aria-hidden`, button keeps an accessible name; no
  emoji.
- Verify: component/e2e check that clicking it starts a fresh conversation and
  that the accessible name still exists.

## 3. Confirmation before deleting a chat

- Delete in the sidebar currently calls `removeChat(id)` immediately.
- Add a confirmation dialog naming the conversation (reuse the existing
  `Dialog` primitives and the cancel-research dialog's pattern: safe default,
  destructive confirm), for active and archived lists alike.
- Verify: test that pressing delete opens the dialog and cancelling leaves the
  conversation; confirming removes it.

## 4. Remove Search and Research from the top bar

- Remove the `nav` with **Search** and **Research** links (the header goes
  away with item 1).
- Remove the `/search` and `/research` routes entirely (no redirect; unknown
  paths get the existing server 404/non-HTML handling) and retire their views.
- Verify: shell test no longer expects those nav links; router tests cover the
  retired routes.

## 5. Usage / research plans panel for users

- A centred modal showing the signed-in user their own settings and usage:
  daily quick and research limits (effective: instance defaults or per-user
  override), used/limit today (e.g. `2/5`), and research plans made both today
  and all-time.
- Back it with a new user-facing endpoint (e.g. `GET /v1/usage/me`) returning:
  daily limits, used counts (quick answers today + research today), and
  research plans made (all-time research jobs created by the user) plus today's
  count. No spend/cap figures for ordinary users.
- Data today: the admin family shows per-user usage, but a normal user has no
  self-view endpoint. `CountDailyQuickRequests` only counts `kind = 'quick'`;
  research counts come from the jobs table (a simple SQL count, no cached
  counter).
- Entry point: button/icon in the right capsule opening the centred modal's
  Usage tab.
- Verify: API contract + OpenAPI entry, component test with fixture data, and
  the numbers match the jobs/usage ledger for a seeded user.

## Open questions

- Operator to supply the icon-only brand SVG (placeholder ships as a copy of
  the stock logo, replaceable by swapping the file).

## Related ideas

- [`admin-settings-panel.md`](admin-settings-panel.md) — admin entry in the new chrome.
- [`instance-branding.md`](instance-branding.md) — logo in the floating header (requires both full-width and icon-only SVG when replacing stock).
- [`theme-palette.md`](theme-palette.md) — colours behind the new chrome.
- [`print-export-and-report-panel.md`](print-export-and-report-panel.md) — the
  right-side configuration panel shares the floating-module style.
