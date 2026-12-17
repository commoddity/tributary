# T09 — Multi-arch images, binaries, and release digests

**Status**: Done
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
| 2026-12-17 | planned | Pending | Planned | execution plan filled on v0b-F02-T09-images-binaries-digests | |
| 2026-12-17 | started | Planned | InProgress | execution began on the task branch | |
| 2026-12-17 | completed | InProgress | Done | make verify green; release linter extended; CLI image build verified | |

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

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-17
**Codebase snapshot:** T08 closed on `v0b-F02-T08-versioned-releases`. Present:
`.github/workflows/release.yml` (`version` job only, outputs `released`, `tag`,
`version`; baseline `v0.0.0`; semantic-release in `.github/release/`),
`scripts/lint-release-config.py`, `docker/Dockerfile` (Go 1.27 digest
`sha256:6c84d962396dfb090cedb41e7ec9e9f979888641bb159a317a2bcb11c4f99bd5`),
`docker/frontend.Dockerfile`, `docker/compose/compose.yaml` (local build
services), `docker/auth/compose.yaml` (zeroauthy pinned), `.github/dependabot.yml`
(`gomod`, `github-actions`, two `npm` entries). No `docker/cli.Dockerfile`, no
`.goreleaser.yaml`, no image jobs, no `docker` Dependabot entries.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F02
**Task:** T09
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Publish reproducible release artifacts from the same `release.yml` run that
creates the versioned tag: host binaries and checksums as GitHub Release assets,
three multi-arch GHCR images with provenance and SBOM attestations, and a final
digest table appended to the release body. No workflow calls a paid API and no
repository secret beyond `GITHUB_TOKEN` is used.

Key files:
- `docker/cli.Dockerfile` — new, mirrors `docker/Dockerfile`: same Go base digest,
  `ARG VERSION=dev`, `CGO_ENABLED=0`, `-trimpath`, ldflag stamping
  `github.com/commoddity/tributary/backend/buildinfo.version`, scratch runtime
  with CA certs, `USER 65532:65532`, `ENTRYPOINT ["/tributary-cli"]`.
- `.goreleaser.yaml` — new, `version: 2`; builds `tributary` from
  `./cmd/tributary` and `tributary-cli` from `./cmd/tributary-cli`, `CGO_ENABLED=0`,
  same `-X ...buildinfo.version={{.Version}}`, `goos: [linux, darwin]`,
  `goarch: [amd64, arm64]`; `release.disable: true`; checksum file; binaries +
  checksums uploaded to the semantic-release GitHub Release with `gh release
  upload`.
- `.github/workflows/release.yml` — extend with `binaries`, `images`, `digests`
  jobs. Workflow `permissions: contents: read`; `binaries` needs `version`
  (`if: needs.version.outputs.released == 'true'`), `permissions: contents: write`;
  `images` needs `version`, `permissions: {contents: read, packages: write,
  attestations: write, id-token: write}`; `digests` needs `version` and `images`,
  `permissions: {contents: write}`, appends to release body and writes
  `$GITHUB_STEP_SUMMARY`.
- `scripts/lint-release-config.py` — extend checks for the three new jobs,
  `.goreleaser.yaml`, `docker/cli.Dockerfile`, and Dependabot `docker` entries;
  extend `--selftest` cases.
- `.github/dependabot.yml` — add `docker` entries for `/docker/compose` and
  `/docker/auth` only, weekly.
- `docs/src/content/docs/self-hosting/releases.md` — document image names, tags,
  digests, attestations, and binaries/checksums assets; neutral placeholders only.
- `.cursor/rules/ci.mdc` — update the release bullet to the final job shape.

Invariants:
- `ci.mdc`: actions pinned by full 40-char SHA with same-line `# v...`; workflow
  `permissions: contents: read`, widen per job only; no secrets beyond
  `GITHUB_TOKEN`; `docker/login-action` uses `username: github.actor` and
  `password: ${{ secrets.GITHUB_TOKEN }}`; no operator config or corpus in image
  build inputs; `VERSION` build arg on API and CLI images.
- `comments.mdc`: one header block per workflow/script; pinned action comments
  allowed.
- `private-material.mdc`: neutral placeholders only.
- `astro.mdc`: Starlight body links include the `/tributary/` base.

### Steps

1. **S1 — Record the execution plan.** This plan in the task file; status `Planned`.
   → verify: file contains `## Execution plan` and `Status: Planned`.
2. **S2 — Add the CLI image and GoReleaser config.** Create `docker/cli.Dockerfile`
   mirroring `docker/Dockerfile` (same base digest, `ARG VERSION=dev`, ldflag),
   produce it for `./cmd/tributary-cli`; create `.goreleaser.yaml` with both
   builds, four targets, checksums, `release.disable: true`. If `goreleaser` is
   available locally (network install allowed only if already pinned; otherwise
   verify with `go build` of both commands and config text checks), keep it
   faithful to v2 schema. → verify: `docker build --build-arg VERSION=v0.1.0 -f
   docker/cli.Dockerfile .` (if Docker available) or `go -C backend build
   ./cmd/tributary-cli` passes; `make lint-release` still green or reports only
   the missing workflow jobs as intended.
3. **S3 — Extend the release workflow with binaries, images, and digests jobs.**
   Pin `actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0`,
   `goreleaser/goreleaser-action@a4f02ab5355a589de60d917a659ce617ed19b3de # v7.3.0`
   (version pinned `v2.20.6`), `docker/setup-qemu-action@99012661954931238ded8c8b007157a8430204e1 # v4.4.0`,
   `docker/setup-buildx-action@f87e5991a6d7451dcb8d9637bfbc97413f497069 # v4.4.1`,
   `docker/login-action@8aa5831fb8d48d8f76594c7ddde61ae58019f550 # v4.8.0`,
   `docker/metadata-action@dc802804100637a589fabce1cb79ff13a1411302 # v6.2.0`,
   `docker/build-push-action@c3c9e263c25d99ce0380d002d59b67737d91b0dc # v7.4.0`,
   `actions/attest@508db95dd578ae2727ebd6217d5ba78e4fbda05d # v4.2.1` for both
   provenance (`predicate-type`? no, attest-build-provenance pinned
   `actions/attest-build-provenance@4d101475d8b20a2381f78447822ac1eab6504dd8 # v4.2.2`)
   and SBOM (`sbom-path` with a generated SPDX JSON from `docker buildx`? use
   `docker/build-push-action` `sbom: true` + `provenance: true`, and attest the
   image digest with `actions/attest@...` pushing SBOM). Build three images with
   `docker/metadata-action` tags `type=semver,pattern={{version}}`,
   `type=semver,pattern={{major}}.{{minor}}`, `type=raw,value=latest`,
   `type=sha,prefix=sha-`, `images: ghcr.io/commoddity/tributary` (and `-web`,
   `-cli`), `platforms: linux/amd64,linux/arm64`, `build-args: VERSION=${{ needs.version.outputs.version }}`.
   Capture each image digest (`build-push-action` output `digest`) into job
   outputs or artifacts for the digests job. `digests` job: `gh api` PATCH release
   body appending a table of `ghcr.io/commoddity/tributary`, `-web`, `-cli` with
   `sha256:` digests, and write markdown to `$GITHUB_STEP_SUMMARY`.
   → verify: workflow parses as YAML; `python3 scripts/lint-release-config.py`
   green after S4.
4. **S4 — Extend the release config check, Dependabot, docs, and rules.**
   Add checks and selftest cases for `binaries`/`images`/`digests` jobs,
   `.goreleaser.yaml`, `docker/cli.Dockerfile`, Dependabot docker entries; add
   Dependabot `docker` entries; update `releases.md` and `ci.mdc`.
   → verify: `make lint-release` clean with extended selftest; `make verify`
   green.
5. **S5 — Close-out (task-3-complete).** `make verify-all`, DoD, dialectic,
   INDEX `✅`, close-out commit.

### Tests to add

- Extended `scripts/lint-release-config.py --selftest` accept/reject cases for the
  new release jobs, GoReleaser config, CLI Dockerfile, and Dependabot entries.
- Local `go build` check for both binaries and Dockerfile syntax check if Docker
  is available.

### Commit subjects

1. `V0B F02 T09 S1 Record the T09 release artifacts plan.`
2. `V0B F02 T09 S2 Add the CLI image and GoReleaser config.`
3. `V0B F02 T09 S3 Extend the release workflow with binaries, images, and digests.`
4. `V0B F02 T09 S4 Extend the release checks, Dependabot, and docs.`
5. `V0B F02 T09 S5 Record close-out for release artifacts.`

### Verify commands

- `make verify`
- `python3 scripts/lint-release-config.py --selftest`
- `make verify-all` (close-out)

### Risks / pitfalls

- GoReleaser v2 config schema: `release.disable: true` plus `archives` needs care;
  keep to `builds` + `checksums` that emit plain binaries under `dist/`, upload
  with `gh release upload`.
- `docker/build-push-action` multi-arch digest output is the manifest-list digest;
  pass it to `digests` via job outputs or uploaded artifact.
- Attestation steps need `attestations: write` and `id-token: write` on the
  `images` job only.
- `docker/metadata-action` `type=semver` requires the git tag ref; check out the
  created tag or set `context: git` and `GITHUB_REF` to the new tag (`gh api` or
  `git checkout` tag after version job, since the workflow runs on the push commit).
- Dependabot docker entries must use the compose directories, not other dirs.

### Pause points

- none

### Out of scope

- Cosign/keyless signing beyond GitHub artifact attestations, approval
  environments, automated private deployment updates, docs site reorganization.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F02 T09 S1 Record the T09 release artifacts plan. | `e180894` |
| S2 | V0B F02 T09 S2 Add the CLI image and GoReleaser config. | `8cefd32` |
| S3 | V0B F02 T09 S3 Extend the release workflow with binaries, images, and digests. | `0e42752` |
| S4 | V0B F02 T09 S4 Extend the release checks, Dependabot, and docs. | `f54e752` |
| S5 | V0B F02 T09 S5 Record close-out for release artifacts. | — |

## Verification

- `make verify`: green (lint, comment/boundary/numeral/subject/guard/channel/e2e/release
  checks, sqlc, tests, web lint/typecheck/test/build, Go build, fixture terms).
- `python3 scripts/lint-release-config.py --selftest`: 17 cases clean.
- `python3 scripts/lint-release-config.py`: clean.
- `docker build -f docker/cli.Dockerfile --build-arg VERSION=v0.1.0 -t tributary-cli:test .`: exit 0.
- `go -C backend build ./cmd/tributary` and `./cmd/tributary-cli`: pass.
- Workflows parse as valid YAML; `.github/workflows/release.yml` jobs: `version`,
  `binaries`, `images`, `digests`.
- Definition of done: security checklist not applicable (no untrusted input, auth or
  secret beyond `GITHUB_TOKEN`); observability: Nothing to observe — the workflow
  emits job summaries and GitHub Release notes, not a runtime path.

## Learnings

- GoReleaser's `formats: [binary]` copies binaries under the archive `name_template`;
  two binaries sharing one archive entry collide, so use one archive entry per
  binary with distinct `ids` and templates.
- `docker/metadata-action` only emits `type=semver` tags when the ref is a tag;
  check out the released tag (or use `context: git`) so semver tags resolve.

## Manual test

1. Push a conventional-commits PR and squash merge to `main`.
2. In the release run, watch `version` create the tag and Release, `binaries` upload
   `tributary_*`, `tributary-cli_*` and `checksums.txt`, and `images` push the three
   GHCR images for `linux/amd64` and `linux/arm64`.
3. Check the Release body for the digest table and `docker manifest inspect
   ghcr.io/commoddity/tributary:v0.1.0` for both architectures.
4. Verify an attestation: `gh attestation verify
   "oci://ghcr.io/commoddity/tributary@sha256:<digest>" --repo commoddity/tributary`.

## Files Modified

- `.goreleaser.yaml`
- `docker/cli.Dockerfile`
- `.github/workflows/release.yml`
- `.github/dependabot.yml`
- `scripts/lint-release-config.py`
- `docs/src/content/docs/self-hosting/releases.md`
- `.cursor/rules/ci.mdc`
- `planning/v0-beta/phases/F02/T09-images-binaries-digests.md`, `planning/v0-beta/phases/INDEX.md`
