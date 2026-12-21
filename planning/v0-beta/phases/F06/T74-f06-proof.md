# T74 — F06 proof

**Status**: Pending
**Feature**: F06
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T69, T70, T71, T72, T73
**Next**: T50
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: full proof that the F06 UI polish and branding work is complete and green before
public deployment (F07): floating chrome, theme backgrounds, admin panel and branding,
ELK plan diagram geometry/screenshots, and print readability.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-21 | created | — | Pending | stub from the confirmed F06 intent | |

## Requirements

- [ ] E2E/component proof for floating chrome: sidebar/source-panel toggles from
      capsules, no rail, chrome above dim overlay, New chat accessible name and fresh
      conversation, delete confirmation, retired `/search`/`/research` routes, compact
      narrow-screen capsules, no capsules on non-chat screens, usage modal data from
      `GET /v1/usage/me`.
- [ ] Theme background proof: light/dark tokens, first-paint hex test, semantic
      invariants and contrast.
- [ ] Admin panel and branding proof: admin-only gate, per-section component tests,
      save round-trip, logo upload/clear public serving/fallback/cache-busting,
      disabled Beta feedback placeholder.
- [ ] Plan diagram proof: ELK geometry tests and browser screenshot checks on real
      plans; Vue Flow removed; `ResearchPlanGraph`/e2e specs updated.
- [ ] Print readability proof: print CSS tests for single and combined exports; manual
      visual check of a printed report.
- [ ] `make verify-all` green; docs/reference updates for new routes/UI as needed.

## Verification

- `make verify-all` green; manual UI/print/branding walkthrough passes.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Captured from the confirmed F06 intent; this is the F06 proof task before F07 public
  deployment.
