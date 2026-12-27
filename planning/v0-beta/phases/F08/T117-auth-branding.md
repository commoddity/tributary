# T117 — Give the auth pages the instance's dark branding

**Status**: ✅
**Feature**: F08
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T116
**Next**: T118
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no
## Description

Path: an operator runs one tracked script against a deployment and the auth pages match
the app — the app's dark page behind a panel in the app's card colour, white text, a white
wordmark, and the app's body face. The script reads every value from a tracked, neutral
branding file and takes its Management API credentials from the environment, so it names
no host and stores no secret.

The auth server's hosted login applies one font family to the whole page; it cannot give
the heading its own face. The wordmark is an image, so it keeps the display face, and the
heading is distinguished by weight and size instead.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-27 | created | — | Pending | stub from the live-instance follow-ups | |
| 2026-12-27 | planned | Pending | Planned | execution plan filled on v0b-F08-T117-auth-branding | |
| 2026-12-27 | complete | Planned | ✅ | applier, offline proof and operator docs; live run is the operator's step | |

## Requirements

- [ ] `scripts/auth-branding.sh` applies the colours, the theme and the wordmark to a
      tenant from the environment (`AUTH_BASE`, `AUTH_TENANT`, `AUTH_CLIENT_ID`,
      `AUTH_CLIENT_SECRET`, `APP_ORIGIN`) plus `docker/deploy/auth-branding.json`.
- [ ] The script is idempotent: a second run changes nothing, and it reads back what it
      wrote and reports a mismatch instead of claiming success.
- [ ] It accepts the wordmark and favicon it is given, or fetches both from the app's
      public branding routes when they are not passed.
- [ ] An offline test proves the request bodies and the ordering, and refuses a run that
      lacks a credential.
- [ ] `make lint-deploy-hosts` still passes: the script and its JSON name no real host.
- [ ] `make verify` green.

## Verification

- `make verify` green; `scripts/test-auth-branding.sh` covers the bodies, the idempotent
  second run and the missing-credential refusal.
- Manual: run against the live auth host, open the login page, and see the dark panel,
  white wordmark and Chivo text.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- `PATCH /api/v2/branding` merges nested settings; `POST /api/v2/branding/themes` returns
  a theme id and activates it.
- `PATCH /api/v2/prompts/custom-text/en` replaces one screen's overrides wholesale, so the
  script reads the current overrides and merges rather than sending only its own keys.
- The subtitle colour is hard-coded in the auth layout and cannot be themed; it is legible
  on the light default but not on a dark panel, so the subtitle is blanked through custom
  text and the panel carries a heading only.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-27
**Codebase snapshot:** T116 closed. `docker/deploy/` holds `compose.yaml`, `tributary.yaml`, `seed.example.yaml`, `ingest.env.example`. `scripts/deploy.sh` reads release digests and walks the deploy order; `scripts/deploy-verify.sh` checks the seams. `scripts/check-deploy-hosts.py` scans `docker/deploy` and `docs/src/content/docs/self-hosting` for real hosts.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F08
**Task:** T117
**Behavior change:** yes
**Irreversible:** no (it writes the auth server's presentation settings; the previous values are read first and printed, so a revert is one more run)

### Context for executor

zeroauthy's hosted login reads its presentation from `branding` (logo, favicon, font, the
two colours) and from the active theme (the 42 bounded fields). A theme field is a hex
colour, a size, a boolean or an enum; a colour outside `#rrggbb` is rejected. The wordmark
and the favicon are HTTPS URLs that the auth server fetches — but the app's own
`/v1/branding/logo` route is the one place the uploaded pair already lives, so the script
passes those URLs rather than uploading a second copy.

Key paths: `scripts/auth-branding.sh` (new), `scripts/test-auth-branding.sh` (new),
`docker/deploy/auth-branding.json` (new), `scripts/check-deploy-hosts.py` (scope),
`docs/src/content/docs/self-hosting/split-deployment.md`, `Makefile`.

Invariants:
- The JSON is the only place the design lives, and it holds hex colours, enums and sizes
  only — never a host, a secret or a tenant name.
- The script reads `AUTH_BASE` from the environment; the tracked default is
  `https://auth.example.test` so a run without one hits the placeholder, not a real host.
- Every write is preceded by a read of the same resource, so the second run is a no-op and
  the printed summary is what the server actually holds.
- A missing `AUTH_CLIENT_ID` or `AUTH_CLIENT_SECRET` exits 2 before any request.

### Steps

1. **S1 — Write the branding document and the applier.** `docker/deploy/auth-branding.json`
   holds the colours (page `#1c1c20`, widget `#171717`, body text `#fafafa`, muted
   `#a1a1a1`, border `#2a2a31`, primary button `#fafafa` on `#171717`), the font URL and
   the sizes. `scripts/auth-branding.sh` mints an M2M token, then GETs and PATCHes
   `/api/v2/branding`, POSTs the theme once (a `GET /api/v2/branding/themes/default` hit
   means "already applied"), and PUTs the merged custom text.
   → verify: `scripts/test-auth-branding.sh` green against a local fixture server.

2. **S2 — Prove the applier offline.** `scripts/test-auth-branding.sh` runs the script
   against a Python fixture that records every request, asserts the bodies and the order,
   asserts a second run sends no write, and asserts a run without a secret exits 2.
   `make lint-auth-branding` wires it into `make verify`.
   → verify: `make lint-auth-branding` green; a deliberately broken body makes it fail.

3. **S3 — Document the operator step.** The split-deployment page gains the one command,
   the values it sets, and what to do when the auth host already carries a theme.
   → verify: `make lint-deploy-hosts` green; `make verify` green.

### Tests to add
- `scripts/test-auth-branding.sh`: request bodies, ordering, idempotent second run,
  missing-credential refusal.

### Commit subjects
1. `V0B F08 T117 S1 Apply the instance's dark branding to the auth pages.`
2. `V0B F08 T117 S2 Prove the auth branding applier offline.`
3. `V0B F08 T117 S3 Document how to brand the auth pages.`

### Verify commands
- `scripts/test-auth-branding.sh`
- `make verify`

### Risks / pitfalls
- `POST /api/v2/branding/themes` needs `create:branding`, which the deployment's admin
  client may not hold; the script names the missing scope instead of failing opaquely.
- A theme is activated by creation and by nothing else, so a run that finds a theme must
  not create a second one — otherwise the tenant accumulates a theme per deploy.
- The font URL must be a real HTTPS asset; the app serves its own faces from `/fonts/`,
  which is the address the script builds from `APP_ORIGIN`.

### Pause points
- **Pause**: the first live run changes the auth server's presentation. The task prepares
  the script and proves it offline; running it against a real host is the operator's step,
  named in the docs.

### Out of scope
- Uploading a second copy of the logo to the auth server.
- Per-screen templates or partials.
- Localising the auth pages.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F08 T117 S1 Apply the instance's dark branding to the auth pages. | a3331f67 |
| S2 | V0B F08 T117 S2 Prove the auth branding applier offline. | (same slice as S1) |
| S3 | V0B F08 T117 S3 Document how to brand the auth pages. | 2e47f1a6 |
