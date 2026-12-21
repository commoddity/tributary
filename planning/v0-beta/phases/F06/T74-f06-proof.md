# T74 — F06 proof

**Status**: Done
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
| 2026-12-21 | completed | Pending | Done | verify-all green (verify + integration + 24 e2e); F06 sweep clean | |

## Requirements

- [x] E2E/component proof for floating chrome: sidebar/source-panel toggles from
      capsules, no rail, chrome above dim overlay, New chat accessible name and fresh
      conversation, delete confirmation, retired `/search`/`/research` routes, compact
      narrow-screen capsules, no capsules on non-chat screens, usage modal data from
      `GET /v1/usage/me`.
- [x] Theme background proof: light/dark tokens, first-paint hex test, semantic
      invariants and contrast.
- [x] Admin panel and branding proof: admin-only gate, per-section component tests,
      save round-trip, logo upload/clear public serving/fallback/cache-busting,
      disabled Beta feedback placeholder.
- [x] Plan diagram proof: ELK geometry tests and browser screenshot checks on real
      plans; Vue Flow removed; `ResearchPlanGraph`/e2e specs updated.
- [x] Print readability proof: print CSS tests for single and combined exports; manual
      visual check of a printed report.
- [x] `make verify-all` green; docs/reference updates for new routes/UI as needed.

## Verification

- `make verify-all` green; manual UI/print/branding walkthrough passes.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Captured from the confirmed F06 intent; this is the F06 proof task before F07 public
  deployment.

## Learnings

- `make verify-all` needs `TEST_DATABASE_URL` pointing at the local `test_evals` database (host loopback port 5432), not the file-backed prod corpus; the integration suite creates/drops its own rows.
- Sourcing the local stack `.env` into the shell leaks `TRIBUTARY_*` values into subsequent `go test` processes and breaks the CLI flag tests; keep `.env` in a subshell.

## Commits

| S | Subject | SHA |
| --- | --- | --- |
| S1 | V0B F06 T74 S1 Read the job timestamp from the database in the usage proof. | 497a8cbb |
| S2 | V0B F06 T74 S2 Pass the shell props through the admin route. | b0b1eeb8 |
| S3 | V0B F06 T74 S3 Document the ELK plan diagram and record its follow-up. | 7931d09b |
| S4 | V0B F06 T74 S4 Record close-out for the F06 proof. | ae775f20 |
| S5 | V0B F06 T74 S5 Write the beta UI polish and branding study note. | 2216d919 |
| S6 | V0B F06 T74 S6 Prove logo reloads revoke the previous object urls. | 7508d4f5 |
| S7 | V0B F06 T74 S7 Drop the retired research route from the research docs. | 8a14ad0e |
| S8 | V0B F06 T74 S8 Polish the admin modal, reader persistence and branding logo. | 420d3fcc |
| S9 | V0B F06 T74 S9 Sync the admin, rule and CSP docs with the F06 proof. | 4d05e84f |
| S10 | V0B F06 T74 S10 Record the audit close-out for the F06 proof. | 2230a58d |
| S11 | V0B F06 T74 S11 Gate every PR title before it is opened. | — |

## Manual test

- Run `make verify-all` (with `TEST_DATABASE_URL` pointing at the local test database) and confirm lint, unit, integration and e2e all pass.
- Open the app: floating capsules open the sidebar and source panel, theme toggle restyles backgrounds, `/admin` shows section navigation and branding upload/clear, a research plan draws as an ELK diagram with tooltips and an expand modal, and a printed report preview shows readable 12pt typography with endnotes on a new page.
