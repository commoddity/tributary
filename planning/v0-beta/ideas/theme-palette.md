# Theme colours match the product's default palette

**Status**: Idea sketch (not scheduled, not numbered)

## What

Replace the current light and dark theme token values in `frontend/src/style.css`
with the product's default palette, so the whole site matches the brand.

## Why

The current tokens are the neutral shadcn default (pure greys: `oklch(L 0 0)`
plus the method and start/stop hues). The product's own UI uses a distinct
palette; matching it makes the app read as one product.

## What exists today

- All theme tokens are in `frontend/src/style.css`: `:root` (light) and `.dark`,
  plus `@theme inline` mappings.
- The first-paint inline colours in `frontend/index.html` are tied to
  `--background` by a test (`frontend/src/index.test.ts`, `oklchHex`).
- `public/theme.js` picks the class before paint; `ThemeToggle.vue` flips it.
- `style.test.ts` pins the stop/start colours and the button font rule.
- Method badges (survey/compare/timeline) have their own hue tokens; the
  start/stop actions have dedicated deep green/red tokens, distinct from
  `destructive`.

## Sketch

- **Confirmed**: the immediate goal is just the dark/light background colours
  (sampled from the live product UI); the rest of the tokens can follow later.
- Pick the palette's light and dark values (background, foreground, card,
  popover, primary, secondary, muted, accent, destructive, border, input, ring,
  sidebar, chart 1-5) as oklch tokens.
- Keep the semantic invariants: stop vs start must stay distinguishable from
  `destructive` and from each other; method identities stay distinct in both
  themes; contrast still passes for body and muted text.
- Update the inline first-paint background hex in `index.html` to match the new
  `--background` values (the existing test enforces this).
- Check the logo: `dark:invert` assumes a monochrome dark logo; a coloured brand
  mark may want no invert.
- Check hard-coded colours outside tokens (report print CSS is separate and
  print-only).

## Open questions

- Exact source of the target palette: design tokens file, existing product CSS,
  or sampled from screenshots? **Decided: start with dark/light background
  colours sampled from the live product UI.**
- Keep `dark:invert` on the logo, or ship a logo variant per theme?
- Does the palette change apply to the print/PDF report stylesheet too, or keep
  print neutral ink-on-paper?
- Should this land with the styling improvements idea or on its own?

## Related ideas

- [`styling-improvements.md`](styling-improvements.md) — floating top-bar chrome.
- [`instance-branding.md`](instance-branding.md) — logo contrast on the new background.
