# T42 — Publish container images on release

**Status**: Pending
**Feature**: F06
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T41
**Next**: T43
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a release publishes the container images to GHCR with tags, pinned by digest in
deployments; the existing local Compose remains the development path. CI builds and
publishes on release without touching paid APIs.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F06 intent | |

## Requirements

- [ ] Container images (API, web) build and publish on release to GHCR with tags, and
      deployments pin them by digest.
- [ ] The publish workflow runs with a scoped token and no secrets in tracked files;
      the existing local Compose remains the development path.
- [ ] Image build inputs do not include secrets, credentials or the gitignored corpus.
- [ ] Workflow/config checks pass in `make verify`; `make verify-all` green.

## Verification

- `make verify` green; the release workflow builds and publishes images as configured.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `ci.mdc`; no test, lint or CI step calls a paid API.
