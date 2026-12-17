---
title: Releases
description: How Tributary versions and releases from squash merges to main.
---

Every squash merge to `main` is released automatically as a Semantic Version
(`vMAJOR.MINOR.PATCH`). A pinned `semantic-release` setup in `.github/release/`
computes the next version from the pull request title, creates the Git tag, and
publishes the GitHub Release. The release workflow runs on `push` to `main` and
needs no paid API or repository secret beyond `GITHUB_TOKEN`.

## Pull request titles

Pull requests are gated by a `pr-title` CI job. Use [Conventional
Commits](https://www.conventionalcommits.org/) titles with a lowercase
imperative subject and no trailing period:

```text
feat: Add the report export
fix: Correct the citation link
docs: Document first-run migration
```

The accepted types are `feat`, `fix`, `perf`, `docs`, `ci`, `chore`,
`refactor`, `test`, `build`, and `revert`. Mark a breaking change with `!` after
the type or scope (`feat!: Replace the chunk schema`) or with a
`BREAKING CHANGE:` footer.

The version bump follows the title:

| Type | Bump |
| --- | --- |
| `feat` | minor |
| any type with `!` or `BREAKING CHANGE:` | major |
| any other accepted type | patch |

## Operator prerequisites

Before the first release and for every later one:

1. **Squash-merge only.** Disable merge commits and rebase merging for `main`.
2. **Squash title equals the pull request title.** Configure squash merging to
   use the pull request title as the squash commit title; the title job checks
   the pull request title and the release analyzer reads the squash commit on
   `main`.
3. **Required checks.** Protect `main` and require the pull request checks,
   including `pr-title` and `verify` (or the `verify-all` run the repository
   uses for its pull request gate). The release workflow only runs after the
   pull request has merged.

The repository starts at baseline tag `v0.0.0`. The version job creates and
pushes `v0.0.0` on the root commit when no release tag exists yet, so the first
`feat:` merge releases `v0.1.0`, a first patch-type merge releases `v0.0.1`,
and later merges bump from the previous tag.

## Finding a release

- **Git tag:** `git fetch --tags`, then `git tag --sort=-v:refname | head -1`.
- **GitHub Release:** the repository's Releases page, with notes generated from
  the squash commit and the version tag as the release name.
- **Release assets:** host binaries for `linux`/`darwin` `amd64`/`arm64`
  (`tributary` and `tributary-cli`) plus `checksums.txt`.
- **Container images:** `ghcr.io/commoddity/tributary`,
  `ghcr.io/commoddity/tributary-web`, and `ghcr.io/commoddity/tributary-cli`,
  each built for `linux/amd64` and `linux/arm64` with build provenance and SBOM
  attestations.
- **Tags per image:** `:vX.Y.Z`, `:vX.Y`, `:latest`, and `:sha-<short>`.
- **Release body:** the release workflow appends a table of the three
  manifest-list digests (`sha256:...`) so a deployment can pin exact bytes.

## Upgrading a private deployment

A private deployment pins released images by tag (`:vX.Y.Z`) or, for an exact
rollback anchor, by digest (`@sha256:...`) from the release body rather than
building from source. After a new release, read the tag and release notes, run
the one-shot migration against the database, and start the new containers.

```bash
# servers use released images, not local builds
docker pull ghcr.io/commoddity/tributary:v0.1.0
docker pull ghcr.io/commoddity/tributary-web:v0.1.0
docker pull ghcr.io/commoddity/tributary-cli:v0.1.0

# apply idempotent migrations first; rerunning applies nothing
docker run --rm --network host -v "$PWD/tributary.yaml:/config/tributary.yaml:ro" \
  ghcr.io/commoddity/tributary-cli:v0.1.0 migrate --config /config/tributary.yaml

# then update the compose file to the new tag and restart
docker compose up -d
```

`tributary-cli migrate` is safe to rerun: it applies each pending migration
once and exits 0 when none remain. `serve` never changes the schema, so run the
migration before starting the new server image. Keep released image digests
with the deployment notes for verification and rollback. Verify an image's
provenance and SBOM attestation with `gh attestation verify`:

```bash
gh attestation verify "oci://ghcr.io/commoddity/tributary@sha256:<digest>" \
  --repo commoddity/tributary
```

The example digest above is a placeholder; copy the real `sha256:` value from the
release body.