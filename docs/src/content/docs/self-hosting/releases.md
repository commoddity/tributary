---
title: Releases
description: How Tributary versions, publishes, and upgrades from squash merges to main.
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
feat: add the report export
fix: correct the citation link
docs: document first-run migration
```

The accepted types are `feat`, `fix`, `perf`, `docs`, `ci`, `chore`,
`refactor`, `test`, `build`, and `revert`. The subject starts lowercase, is
imperative, and has no trailing period. Mark a breaking change with `!` after
the type or scope (`feat!: replace the chunk schema`) or with a
`BREAKING CHANGE:` footer. Run `scripts/lint-pr-title.sh --title "<title>"`
before opening or editing a pull request; the local shell guard refuses an
invalid title.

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
   including `pr-title` and `verify-all`. The release workflow only runs after
   the pull request has merged.

The repository starts at baseline tag `v0.0.0`. The version job creates and
pushes `v0.0.0` on the root commit when no release tag exists yet, so the first
`feat:` merge releases `v0.1.0`, a first patch-type merge releases `v0.0.1`,
and later merges bump from the previous tag.

## Published artifacts

Each release publishes:

- **Git tag and GitHub Release**, with generated notes from the squash commit.
- **Host binaries:** `tributary` and `tributary-cli` for `linux`/`darwin`
  `amd64`/`arm64`, named `tributary_<version>_<os>_<arch>` and
  `tributary-cli_<version>_<os>_<arch>`, plus `checksums.txt`.
- **Container images:**
  - `ghcr.io/commoddity/tributary` — the API server.
  - `ghcr.io/commoddity/tributary-web` — the web app.

  Each image is built for `linux/amd64` and `linux/arm64` with build provenance
  and SBOM attestations, and is tagged per release as `:vX.Y.Z`, `:vX.Y`,
  `:latest`, and `:sha-<short>`.
- **Digest table:** a final job appends a `Container images` table to the release
  body with the manifest-list `sha256:` digest of each of the two images, and
  writes the same digests to the workflow job summary.

## Finding a release

- **Git tag:** `git fetch --tags`, then `git tag --sort=-v:refname | head -1`.
- **GitHub Release:** the repository's Releases page, with the version tag as the
  release name and the generated notes as the body.
- **Digests:** open the Release body and copy the `sha256:` value for the image
  you deploy, or read them from the workflow run's job summary.
- **Binaries:** download the release assets for your OS and architecture and
  verify them with `sha256sum -c checksums.txt`.

Verify an image's provenance and SBOM attestation with the GitHub CLI:

```bash
gh attestation verify "oci://ghcr.io/commoddity/tributary@sha256:<digest>" \
  --repo commoddity/tributary
```

Use the real `sha256:` value from the release body in place of `<digest>`; the
command prints the verified subject and attestations.

## Deploying a split instance

A deployment that runs the app and the database on different machines deploys with one
command: `make deploy VERSION=vX.Y.Z` reads the release, verifies the CLI, pins the image
digests, migrates both databases, recreates the stateless side and the state side in that
order, and proves both report the new version. The [split
deployment](/tributary/self-hosting/split-deployment/) page has the order and what a
failure means. The manual sequence below is what that command automates, and is the
fallback when the command cannot run.

## First run and upgrades

The server never changes the schema. Apply migrations with the released
`tributary-cli` host binary as a one-shot step before starting a new server
image. `tributary-cli migrate` is safe to rerun: it applies each pending
migration once and exits `0` when none remain.

```bash
docker pull ghcr.io/commoddity/tributary:v0.1.0
docker pull ghcr.io/commoddity/tributary-web:v0.1.0

# Download and verify the host CLI binary for your OS/architecture, then:
./tributary-cli migrate --config tributary.yaml
```

An upgrade sequence from `vA.B.C` to `vX.Y.Z`:

1. Read the new tag and release notes, and copy the digest table for rollback.
2. Pull the two `:vX.Y.Z` images.
3. Run the one-shot `tributary-cli migrate` against the database.
4. Update the deployment's image tags to `:vX.Y.Z` and restart the services.
5. Check `GET /readyz` returns 200 (the migration is applied) and sign in through
   the web app; confirm the reported version matches the release.

## Deployment sketch

A private deployment runs the released images rather than building from source.
Keep its Compose file, config, corpus and secrets outside this repository; the
sketch below uses placeholders only.

```yaml
services:
  tributary:
    image: ghcr.io/commoddity/tributary:vX.Y.Z
    environment:
      TRIBUTARY_DB__URL: postgres://tributary:<password>@<db-host>:5432/<db>?sslmode=disable
      TRIBUTARY_CONFIG: /config/tributary.yaml
    volumes:
      - ./tributary.yaml:/config/tributary.yaml:ro
  web:
    image: ghcr.io/commoddity/tributary-web:vX.Y.Z
    environment:
      TRIBUTARY_API_ORIGIN: http://tributary:8080
```

To pin exact bytes instead of a readable tag, replace `:vX.Y.Z` with
`@sha256:<digest>` from the release body; keep both values in the deployment
notes for verification and rollback. The database, auth server, TLS endpoints
and backups belong to the operator and are provisioned separately.
