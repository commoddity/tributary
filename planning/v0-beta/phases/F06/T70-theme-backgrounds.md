# T70 — Theme background palette

**Status**: Done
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
| 2026-12-21 | planned | Pending | Planned | execution plan written; sampled palette values confirmed | |
| 2026-12-21 | started | Planned | InProgress | executing the plan | |
| 2026-12-21 | completed | InProgress | Done | slices S1–S3 committed; verify green; contrast test added | |

## Requirements

- [x] Replace light and dark `--background` token values with the product palette's
      sampled colours as oklch tokens (only backgrounds in this task; other tokens
      wait).
- [x] Keep semantic invariants: stop vs start stay distinguishable from `destructive`
      and from each other; method identities remain distinct in both themes; body and
      muted contrast passes.
- [x] Update inline first-paint background hex in `frontend/index.html` to match the
      new `--background` values and its test (`frontend/src/index.test.ts`, `oklchHex`).
- [x] Check the logo's `dark:invert` treatment against the new backgrounds; check
      hard-coded colours outside tokens (print CSS stays print-only).
- [x] Existing `style.test.ts` and theme-toggle behaviour stay green; `make verify`
      green.

## Commits

| S | Subject | SHA |
| --- | --- | --- |
| S1 | V0B F06 T70 S1 Convert tinted oklch background tokens to sRGB in the first-paint test. | 9c5d8cea |
| S2 | V0B F06 T70 S2 Apply the product palette to the light and dark backgrounds. | 87f1ccdf |
| S3 | V0B F06 T70 S3 Hold muted text at AA contrast on the warm light canvas. | 78e1915c |
| S4 | V0B F06 T70 S4 Record close-out for the theme background palette. | — |

## Verification

- `make verify` green (client lint, web tests 84 files/899 tests, web build, Go build, fixture scan).
- `yarn --cwd frontend vitest run src/index.test.ts src/style.test.ts src/components/ThemeToggle.test.ts` green (15 tests).
- Contrast measured: light body 16.14:1, light muted 5.12:1 (muted bumped from `oklch(0.556 0 0)` to `oklch(0.49 0 0)` to clear AA 4.5:1 on `#e8e8e6`); dark body 16.27:1, dark muted 6.57:1.
- Logo `dark:invert`: both `tributary.svg` and `tributary-icon.svg` are monochrome `rgb(0,0,0)` paths, so black on `#e8e8e6` (light) and white on `#1c1c20` (dark) remain high contrast.
- Hard-coded colours outside tokens: only pre-existing dialog overlays, Shimmer and plan-graph fallbacks; no page background hex outside `index.html`.
- Definition of done: `planning/checklists/definition-of-done.md` applied.

## Notes

- Captured from the F06/F10 intent; original idea content is preserved in the intent and this stub.
- Sampled product palette values supplied by the operator:
  - Light page canvas: `#e8e8e6` (`oklch(0.9304 0.0027 106.45)`, warm off-white/stone).
  - Dark page canvas: `#1c1c20` (`oklch(0.2282 0.0077 285.78)`, cool charcoal-navy).
  - Product foregrounds for reference: light `#4a3f32`, dark `#e6ddd0`; muted light
    `#827259`, dark `#b8a992`.
- Decision: only `--background` changes (per intent constraint); foreground, muted,
  border, card and other tokens stay unchanged.
- Decision: neutral-cast OKLCH tokens with non-zero chroma are used so the wall colour
  can be reproduced by a fresh `oklchHex` helper. `oklchHex` in `frontend/src/index.test.ts`
  currently assumes chroma 0 (`L**3`); it is extended to the full OKLCH → sRGB conversion
  so the test can compute the exact hex for these tinted colours.
- Decision: muted contrast is checked against both backgrounds; light muted is dark
  enough for the new warm canvas. Contrast numbers are computed in verification.
- Decision: logo `dark:invert` stays: both logos are monochrome black SVG paths; on the
  new `#e8e8e6` light canvas a black mark reads cleanly, and on the dark `#1c1c20` canvas
  `invert` renders white with high contrast. No per-theme logo variants needed.
- Decision: print/PDF stays neutral ink-on-paper (out of scope per intent); no print CSS
  changes in this task.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-21
**Codebase snapshot:** `1b305b6c` on `v0b-F06-T69-floating-chrome`
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F06 (stage-local id)
**Task:** T70
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Goal: change the light and dark `--background` tokens to the product page-canvas colours
(`#e8e8e6` light, `#1c1c20` dark, from the sampled theme tokens) as oklch values, keep
first-paint inline CSS in step, and update `oklchHex` so the existing first-paint test
can verify the tinted values. Only backgrounds change.

Key files:
- `frontend/src/style.css` — `:root` (light) and `.dark` `--background` tokens.
- `frontend/index.html` — inline first-paint `background-color` hex values plus the
  comment naming them.
- `frontend/src/index.test.ts` — `oklchHex` helper and first-paint assertions.
- `frontend/src/views/ChatView.vue`, `frontend/src/components/SignInView.vue` — logo
  `dark:invert` treatment verified only (no expected change).

Invariants:
- Only `--background` changes; stop/start/destructive/method tokens untouched.
- Contrast: body foreground and muted text pass WCAG AA (>= 4.5:1) on both backgrounds.
- Comments policy: keep the exported/contract comments; do not add inline narration.
- Generated files are not edited; no new dependencies.
- `frontend/e2e/chrome.spec.ts` and existing theme tests must stay green.

### Steps
1. **Slice 1 — extend `oklchHex` to tinted OKLCH.**
   a. Update `frontend/src/index.test.ts` `oklchHex` from the neutral `L**3` shortcut to
      the full OKLCH → LMS → linear sRGB → sRGB conversion (parse `oklch(L C H)`).
      → verify: `yarn --cwd frontend vitest run src/index.test.ts` passes against the
      current white/0.145 tokens (same output `#ffffff` / `#0a0a0a`).
2. **Slice 2 — replace background tokens and first-paint hex (failing test first).**
   a. First update `frontend/src/style.css` `:root` `--background` to
      `oklch(0.9304 0.0027 106.45)` and `.dark` `--background` to
      `oklch(0.2282 0.0077 285.78)`; update `frontend/index.html` light
      `background-color: #e8e8e6` and both dark places to `background-color: #1c1c20`;
      update the comment naming the token values. → verify:
      `yarn --cwd frontend vitest run src/index.test.ts` would fail before the HTML edit
      (do the CSS + HTML edits in one working step but keep the failing-test observation
      from Slice 1's extended helper: run the test after changing CSS only to see it
      fail on the old hex, then fix HTML).
   b. Update `frontend/src/style.test.ts` if needed (no selector changes expected) and
      add a contrast assertion or source check if appropriate; keep stop/start/method
      checks green. → verify: `yarn --cwd frontend vitest run src/style.test.ts
      src/index.test.ts` passes.
3. **Slice 3 — verify logo, contrast, hard-coded colours, and commit.**
   a. Confirm logo `dark:invert` remains legible on the new canvases (monochrome SVG),
      and no new hard-coded page colours outside tokens exist. → verify: `grep -rn
      "bg-white\|bg-black\|#fff\|#0a0a0a" frontend/src frontend/index.html` shows only
      pre-existing overlays/plan fallbacks/print (unchanged).
   b. Run `make verify` and commit each slice with the subjects below. → verify:
      `make verify` green.

### Tests to add
- `frontend/src/index.test.ts`: extended `oklchHex` that correctly converts tinted
  oklch tokens; existing light/dark hex-match assertions now cover `#e8e8e6` / `#1c1c20`.
- `frontend/src/style.test.ts`: keep action-colour and fade checks; optionally add a
  check that `--background` appears in both `:root` and `.dark` with the new values.

### Commit subjects
1. `V0B F06 T70 S1 Convert tinted oklch background tokens to sRGB in the first-paint test.`
2. `V0B F06 T70 S2 Apply the product palette to the light and dark backgrounds.`
3. `V0B F06 T70 S3 Record close-out for the theme background palette.`

### Verify commands
- `make verify`
- `yarn --cwd frontend vitest run src/index.test.ts src/style.test.ts`
- `yarn --cwd frontend typecheck`

### Risks / pitfalls
- `oklchHex` must handle chroma and hue correctly; the `#e8e8e6` / `#1c1c20` conversions
  must match the inline hex exactly (rounding to 8-bit sRGB).
- Verify contrast: light body foreground (`oklch(0.145 0 0)` → `#0a0a0a`) and muted
  (`oklch(0.556 0 0)` → `#737373`) on `#e8e8e6`; dark foreground (`#fafafa`) and muted
  (`#a1a1a1`) on `#1c1c20`. Muted light is ~3.9:1 on pure white today and ~3.8:1 on
  `#e8e8e6`; if AA requires 4.5:1, darken `--muted-foreground` in the same task only if
  the requirement is judged to fail, otherwise record the measured contrast and keep
  scope to backgrounds. (Plan decision: record measured values; do not change other
  tokens in this task unless a check fails.)
- Do not touch print CSS or method/start/stop tokens.
- Use `yarn --cwd frontend` (not `-C`).

## Manual test

1. Run `make web-dev` and open the app at `http://127.0.0.1:5173/`.
2. Confirm the light canvas is warm off-white (`#e8e8e6`) rather than pure white, including the floating capsule backgrounds.
3. Toggle the theme: the dark canvas is cool charcoal (`#1c1c20`); reload to confirm no white flash before paint.
4. Check muted helper text stays readable in both themes and the logo mark remains legible.

## Learnings

- Bumping the light `--muted-foreground` was required because the tinted canvas lowered muted contrast below AA; `style.test.ts` now enforces AA for body and muted text on both backgrounds so later token edits cannot regress it.
- `oklchHex` must include the OKLCH→LMS→linear sRGB matrices for tinted tokens; the neutral `L**3` shortcut only holds at chroma 0.

### Pause points
- none

### Out of scope
- Other theme tokens (foreground, muted, border, card, primary, sidebar, charts).
- Print/report CSS neutralisation (T73).
- Admin panel/branding logo variants (T71).
