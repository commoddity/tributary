# T118 — Show a desktop-only notice on a phone

**Status**: ✅
**Feature**: F08
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T116
**Next**: T119
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no
## Description

Path: a visitor on a phone opens the app and reads one sentence — the app is built for a
desktop and this screen is too small — with no composer, no sign-in button and no
half-rendered layout behind it. The same visitor on a narrow desktop window still gets the
app, because the notice is about the pointer and the viewport together, not about width.

The notice is decided before the app mounts and again on resize, so a phone never renders
a frame of the desktop layout and a desktop never renders the notice.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-27 | created | — | Pending | stub from the live-instance follow-ups | |
| 2026-12-27 | planned | Pending | Planned | execution plan filled on v0b-F08-T118-desktop-only | |
| 2026-12-27 | complete | Planned | ✅ | pointer and width decide before any fetch; `make verify` green | |

## Requirements

- [ ] A phone-sized viewport with a coarse pointer shows the notice and nothing else; the
      session and the runtime are not fetched. The branding is, because the notice shows
      the instance's own wordmark.
- [ ] A narrow desktop window (fine pointer) shows the app, unchanged.
- [ ] Rotating a phone or resizing a desktop window switches the view without a reload.
- [ ] The notice uses the instance's branding and the app's own tokens, and carries no
      sign-in control.
- [ ] Tests cover the pure decision, the shell rendering and the resize path.
- [ ] `make verify` green.

## Verification

- `make verify` green, including the new unit and shell tests.
- Manual: a phone (or a device-emulation profile) shows only the notice; a desktop window
  narrowed to 400px shows the app.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- `(pointer: coarse) and (max-width: …)` is the pair that distinguishes a phone from a
  narrow desktop window; width alone would lock out a small laptop window.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-27
**Codebase snapshot:** T116 closed. `frontend/src/App.vue` decides the view from `authGate` and renders `SignInView` or the router view. `frontend/src/lib/` holds the pure decision modules (`auth-gate.ts`, `branding.ts`) with matching `*.test.ts` files. There is no media-query helper.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F08
**Task:** T118
**Behavior change:** yes
**Irreversible:** no

### Context for executor

The decision is pure and testable: given a `MediaQueryList`-shaped answer for
`(pointer: coarse)` and `(max-width: 48rem)`, is this a phone? The shell asks that question
before it fetches anything, and again whenever either query changes, so no data request
happens on a device that will not use the app.

Key paths: `frontend/src/lib/desktop-only.ts` (new), `frontend/src/lib/desktop-only.test.ts`
(new), `frontend/src/components/DesktopOnlyNotice.vue` (new), `frontend/src/App.vue`,
`frontend/src/App.test.ts`.

Invariants:
- The check runs before the session and runtime fetches; a phone must not start a sign-in
  redirect it cannot complete. Branding loads first so the notice carries the wordmark.
- A fine pointer always gets the app, whatever the width: a small laptop window is a
  desktop.
- The notice is reachable by a screen reader (`role="status"`) and carries the wordmark.
- No new dependency; `window.matchMedia` with a stubbed implementation in tests.

### Steps

1. **S1 — Decide from the pointer and the width.** `desktop-only.ts` exports
   `isPhoneViewport({coarsePointer, narrow})` and `watchPhoneViewport(onChange)`, the latter
   returning a teardown that removes both listeners. Test the four combinations first.
   → verify: `desktop-only.test.ts` fails before the module exists and passes after.

2. **S2 — Render the notice instead of the app.** `App.vue` holds `phone` in a ref, seeds
   it from `isPhoneViewport` before the mount fetch, subscribes with the watcher, and
   renders `DesktopOnlyNotice` first in the template. `App.test.ts` stubs `matchMedia` for
   a phone and asserts that no `/v1/auth/session` request is made and that the notice text
   is present; a second case asserts a narrow desktop still reaches the app.
   → verify: `make web-test` green.

### Tests to add
- `frontend/src/lib/desktop-only.test.ts`: the four pointer/width combinations, and the
  watcher removing both listeners on teardown.
- `frontend/src/App.test.ts`: a phone makes no data request and shows the notice; a narrow
  desktop shows the app.

### Commit subjects
1. `V0B F08 T118 S1 Decide a phone from its pointer and its width.`
2. `V0B F08 T118 S2 Show a desktop-only notice instead of the app on a phone.`

### Verify commands
- `make web-test`
- `make verify`

### Risks / pitfalls
- `matchMedia` is absent in jsdom, so every existing `App.test.ts` case needs a default
  stub that answers "desktop"; put it in the shared mount helper, not in each case.
- A device that reports a coarse pointer and a wide viewport (a tablet in landscape) should
  get the app: the narrow query is the second half of the pair, and the tests pin that.

### Pause points
- none

### Out of scope
- Making the app responsive.
- A separate mobile route.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F08 T118 S1 Decide a phone from its pointer and its width. | e1383cb8 |
| S2 | V0B F08 T118 S2 Record the desktop-only slice. | 1bc57fd9 |
