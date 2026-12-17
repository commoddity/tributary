# T09 — Multi-arch images, binaries, and release digests

**Status**: Pending
**Feature**: F02
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T08
**Next**: T10
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a release publishes reproducible artifacts. Add `docker/cli.Dockerfile`
building `tributary-cli` with the same base digest and `VERSION` build arg as
`docker/Dockerfile`; add `.goreleaser.yaml` for `tributary` and `tributary-cli`
binaries (`linux`/`darwin`, `amd64`/`arm64`) with checksums; extend `release.yml`
with binaries, images, and digests jobs. Images publish multi-arch to GHCR with
`vX.Y.Z`, `vX.Y`, `latest`, and `sha-<short>` tags, provenance and SBOM
attestations, and the final job appends the manifest-list digest table to the
release body. Dependabot adds `docker` updates for `/docker/compose` and
`/docker/auth` only.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F02 intent | |

## Requirements

- [ ] `docker/cli.Dockerfile` builds `tributary-cli` consistently with
      `docker/Dockerfile`; API and CLI images stamp the release version.
- [ ] `.goreleaser.yaml` builds both binaries for the four OS/arch targets with
      checksums; the binaries job runs with `release.disable` and uploads assets to
      the semantic-release GitHub Release.
- [ ] Images job builds and pushes `tributary`, `tributary-web`, and `tributary-cli`
      (`linux/amd64`, `linux/arm64`) to GHCR with the four tags, provenance and SBOM
      attestations, scoped permissions, and no secrets in build inputs.
- [ ] Digests job appends the three manifest-list digests to the release body and
      writes the job summary.
- [ ] `dependabot.yml` adds `docker` entries for the two tracked compose directories
      only; `make verify` green; no paid API call.

## Verification

- `make verify` green; workflow/config checks pass; a real release publishes the
  images, attestations, binaries, and digest block.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `ci.mdc`; zeroauthy and ParadeDB stay third-party pinned images.
- Privacy: images and build inputs never include operator-specific config or corpus.
