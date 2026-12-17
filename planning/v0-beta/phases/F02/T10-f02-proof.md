# T10 — F02 proof and self-hosting release guide

**Status**: Pending
**Feature**: F02
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T09
**Next**: T11
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: the release feature is proven on a real merge and documented for an operator.
Add a sanitized self-hosting release guide under `docs/` covering the automatic
release, image tags and digests, how to find the digests in the release body,
first-run `tributary-cli migrate` (a safe, idempotent one-shot step) and upgrade
sequence, and how a private deployment consumes released images without tracked
personal details. Merge the feature PR with a `feat:` title and observe the real
release end to end; verify the three GHCR images, digests, attestations, binaries,
and a private deployment pinned to the `vX.Y.Z` tags (sign-in and reported version).

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F02 intent | |

## Requirements

- [ ] The self-hosting release guide describes the release process, tag/digest
      discovery, migration sequence, and a neutral deployment sketch without
      operator hostnames, paths or domains.
- [ ] A real `feat:` merge creates the expected `v0.x.0` tag and GitHub Release with
      binaries, checksums, and the appended digest table.
- [ ] GHCR shows `tributary`, `tributary-web`, and `tributary-cli` with `vX.Y.Z`,
      `vX.Y`, `latest`, and `sha-<short>` tags and matching digests; attestations
      verify; the images report the release version.
- [ ] A private deployment using the released `vX.Y.Z` images starts, signs in, and
      reports the released version; first-run migration is documented as one-shot
      and idempotent.
- [ ] `make verify-all` green.

## Verification

- `make verify-all` green; release artifacts and deployment proof recorded in Notes.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- This proof task is the feature's push branch; no personal deployment details in
  tracked files.
- Do not record secrets, tokens, or private hostnames in Notes.
