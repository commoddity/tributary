# T70 — Theme background palette

**Status**: Pending
**Feature**: F06
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T69
**Next**: T71
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the light and dark theme background tokens in `frontend/src/style.css` match the
product's default palette sampled from the live product UI, replacing the neutral
shadcn greys; first-paint hex and tests stay in sync. Remaining tokens are deferred.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-21 | created | — | Pending | stub from the confirmed F06 intent | |

## Requirements

- [ ] Replace light and dark `--background` token values with the product palette's
      sampled colours as oklch tokens (only backgrounds in this task; other tokens
      wait).
- [ ] Keep semantic invariants: stop vs start stay distinguishable from `destructive`
      and from each other; method identities remain distinct in both themes; body and
      muted contrast passes.
- [ ] Update inline first-paint background hex in `frontend/index.html` to match the
      new `--background` values and its test (`frontend/src/index.test.ts`, `oklchHex`).
- [ ] Check the logo's `dark:invert` treatment against the new backgrounds; check
      hard-coded colours outside tokens (print CSS stays print-only).
- [ ] Existing `style.test.ts` and theme-toggle behaviour stay green; `make verify`
      green.

## Verification

- `make verify` green; frontend/index tests and theme toggle pass.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Captured from the F06/F10 intent; original idea content is preserved in the intent and this stub.
- Open questions to settle in execution planning: exact palette values sampled from
  live product UI; keep `dark:invert` or ship a theme-specific logo; whether print/PDF
  styling stays neutral ink-on-paper.
