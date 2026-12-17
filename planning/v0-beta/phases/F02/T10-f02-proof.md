# T10 — F02 proof and self-hosting release guide

**Status**: Done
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
| 2026-12-17 | planned | Pending | Planned | execution plan filled on v0b-F02-T10-f02-proof | |
| 2026-12-17 | started | Planned | InProgress | execution began on the task branch | |
| 2026-12-17 | completed | InProgress | Done | make verify-all green; local release artifacts verified; real release and private deployment await post-merge check | |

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

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-17
**Codebase snapshot:** T09 closed on `v0b-F02-T09-images-binaries-digests`.
T08/T09 shipped: PR-title gate, `.github/release/` semantic-release,
`release.yml` with `version`/`binaries`/`images`/`digests`, `.goreleaser.yaml`,
`docker/cli.Dockerfile`, Dependabot `docker` entries, extended
`scripts/lint-release-config.py`, and `docs/src/content/docs/self-hosting/releases.md`
with tag/digest/migration details. F01 learnings live at
`planning/v0-beta/learnings/F01.md`.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F02
**Task:** T10
**Behavior change:** no
**Irreversible:** no

### Context for executor

Finish F02 by making the self-hosting release guide complete and accurate for an
operator, verifying the release artifacts with the checks available locally, and
recording the observed proof. The real merge/release/private-deployment proof
needs the feature pull request merged to `main` and operator GHCR access, which
is outside autonomous execution: the execute phase prepares everything and
records `NEEDS_HUMAN` for the real-release observation if it has not happened.

Key files:
- `docs/src/content/docs/self-hosting/releases.md` — complete the guide:
  automatic release on squash merge; PR-title format and bump table; squash-only
  prerequisites and required checks; version baseline `v0.0.0` → `v0.1.0`;
  images `ghcr.io/commoddity/tributary`, `-web`, `-cli`; tags `:vX.Y.Z`, `:vX.Y`,
  `:latest`, `:sha-<short>`; digest table in the release body; provenance/SBOM
  attestation verification; host binaries and `checksums.txt` assets; first-run
  `tributary-cli migrate` as a one-shot idempotent step before `serve`; upgrade
  sequence (read tag/notes → pull images → migrate → restart → check `/readyz`
  and `tributary-cli version` for the stamp, since the server reports its version
  in the debug bundle); neutral deployment sketch without operator details.
- `docs/src/content/docs/self-hosting/index.md` — update only if a fact it states
  (image names, local stack vs released images, migrate sequence) is now stale;
  add a one-line pointer to the Releases page.
- `README.md` — patch only the operator quick-start facts if stale; no dependency
  tables, no feature ids or planning paths.
- `planning/v0-beta/phases/F02/T10-f02-proof.md` — fill Verification, Learnings,
  Manual test, and Notes with the observed proof (tag, release, digests, image
  versions, attestation verify output, private deployment version/sign-in), with no
  secrets, tokens or private hostnames.
- `planning/v0-beta/learnings/F02.md` — created by the feature finish sequence, not
  this task.
- `planning/v0-beta/phases/INDEX.md` — T10 `✅` in close-out; T09 already `✅`.

Invariants:
- `docs.mdc`/`astro.mdc`: neutral placeholders only; Starlight body links include
  `/tributary/...`; no operator hostnames, paths, domains or IP addresses.
- `private-material.mdc`: no secrets or private host details in tracked files or
  Notes.
- `ci.mdc`: no workflow changes needed unless a real-release finding requires one.
- `general.mdc`: a proof task may record observed results, but never commits a
  secret or private deployment detail.

Binding choices:
- The guide keeps the deploy sketch generic (a `tributary` server service using
  `ghcr.io/commoddity/tributary:vX.Y.Z`, a `web` service using
  `ghcr.io/commoddity/tributary-web:vX.Y.Z`, a separate one-shot migration
  invocation using `ghcr.io/commoddity/tributary-cli:vX.Y.Z`, and an operator-owned
  database/service). Use `<vX.Y.Z>`, `<digest>`, `<host>` placeholders.
- The real release observation records: the created tag; the GitHub Release;
  `gh release view --json assets` showing `tributary_*`, `tributary-cli_*`,
  `checksums.txt`; the appended digest table for all three images; `gh attestation
  verify` for one image; a private Compose run pinned to `:vX.Y.Z` starting, signing
  in, and reporting the version. If the feature PR is not yet merged, the task
  records what was verified locally (lint, analyzer tests, `docker build` of the
  three Dockerfiles, local binary version stamps) and marks the real-release proof
  as `NEEDS_HUMAN` per the autonomous rule.

### Steps

1. **S1 — Record the T10 proof plan.** This plan in the task file; status `Planned`.
   → verify: file contains `## Execution plan` and `Status: Planned`.
2. **S2 — Complete the self-hosting release guide.** Rewrite
   `docs/src/content/docs/self-hosting/releases.md` to cover every item in the
   key-files list, using neutral placeholders and `/tributary/...` links; add a
   pointer from `docs/src/content/docs/self-hosting/index.md` if it still implies
   local builds only. Update `README.md` only if a statement is stale.
   → verify: `make docs` (or `cd docs && yarn build`) succeeds; grep for private
   terms/domain leaks is clean; `make verify` green.
3. **S3 — Verify release artifacts locally and record the proof.**
   Run the local checks: `make lint-release`, analyzer tests
   (`COREPACK_ENABLE_DOWNLOAD_PROMPT=0 yarn --cwd .github/release test`), build all
   three Dockerfiles (`docker build --build-arg VERSION=<vX.Y.Z> -f docker/Dockerfile`,
   `-f docker/frontend.Dockerfile` target `prod`, `-f docker/cli.Dockerfile`) with
   a placeholder version, and confirm `tributary-cli version` prints the stamp.
   If the feature PR has already merged to `main` and `gh` can read the
   release, run the real-release checks (tag, release assets, digest table,
   attestation verify, GHCR tags via `docker manifest inspect`); otherwise record
   locally verified results and mark the real-release observation `NEEDS_HUMAN` in
   the task Notes. → verify: all local checks pass; Notes state each result or the
   NEEDS_HUMAN reason.
4. **S4 — Close-out (task-3-complete).** Run `make verify-all`, apply DoD,
   dialectic, mark INDEX `✅`, record Manual test, commit close-out.

### Tests to add

- No product behavior tests; the release checks and analyzer tests from T08/T09
  continue to guard the configuration. Local verification uses `make lint-release`,
  the analyzer test suite, `docker build` for each Dockerfile, and `tributary
  version`.

### Commit subjects

1. `V0B F02 T10 S1 Record the T10 release proof plan.`
2. `V0B F02 T10 S2 Complete the self-hosting release guide.`
3. `V0B F02 T10 S3 Verify the release artifacts and record the proof.`
4. `V0B F02 T10 S4 Record close-out for the release proof.`

### Verify commands

- `make verify`
- `make verify-all` (close-out)

### Risks / pitfalls

- The real merge/release and private-deployment proof needs a GitHub merge and
  GHCR access; cannot be done autonomously. Do not fabricate observed results.
- Do not write private hostnames, paths, domains, IPs, tokens, or digests from the
  operator's private deployment into tracked files.
- `docker build` of the frontend image needs the `prod` target and a Node/Corepack
  build; allow time or record any environment limitation.
- `tributary-cli version` on a scratch image must be run via `docker run` with the
  binary's version subcommand or local build with the ldflag stamp.

### Pause points

- The real `feat:` merge/release observation and private-deployment proof require
  human GitHub/GHCR/deployment actions; in autonomous mode return `NEEDS_HUMAN` if
  those are not already available.

### Out of scope

- Home-server corpus stack (F03), docs reorganization (F04), VPS deployment (F07),
  cosign signing beyond GitHub attestations, automated private-deployment updates.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F02 T10 S1 Record the T10 release proof plan. | `42d9955` |
| S2 | V0B F02 T10 S2 Complete the self-hosting release guide. | `795a57b` |
| S3 | V0B F02 T10 S3 Verify the release artifacts and record the proof. | `799bd0b` |
| S4 | V0B F02 T10 S4 Write the F02 study note. | `fb83605` |
| S5 | V0B F02 T10 S5 Record close-out for the release proof. | — |

## Local verification (S3, 2026-12-17)

- `python3 scripts/lint-release-config.py --selftest`: 17 cases clean.
- `python3 scripts/lint-release-config.py`: clean.
- `COREPACK_ENABLE_DOWNLOAD_PROMPT=0 yarn --cwd .github/release test`: 7 analyzer tests pass.
- `go -C backend build -trimpath -ldflags="-s -w -X github.com/commoddity/tributary/backend/buildinfo.version=v0.1.0"` for `./cmd/tributary-cli`: `tributary-cli version` prints `v0.1.0`.
- `docker build --build-arg VERSION=v0.1.0 -f docker/cli.Dockerfile -t tributary-cli:proof .`: exit 0; `docker run --rm tributary-cli:proof version` prints `v0.1.0`.
- `docker build --build-arg VERSION=v0.1.0 -f docker/Dockerfile -t tributary:proof .`: exit 0.
- `docker build --target prod -f docker/frontend.Dockerfile -t tributary-web:proof .`: exit 0; the release workflow now pins `target: prod` for `tributary-web`.
- `git ls-remote --tags origin` and `gh release list -R commoddity/tributary` show no tags or
  releases yet: the feature PR has not merged to `main`, so the real release and private
  deployment proof is not observed.

## Proof status

- Local artifacts: verified (above).
- Real `feat:` merge → tag `v0.x.0`, release assets, digest table, GHCR tags, attestation
  verify, private-deployment sign-in and version: **NEEDS_HUMAN** — requires merging the
  feature pull request into `main` on GitHub with GHCR/attestation access and running the
  private deployment; not possible autonomously.

## Verification

- `make verify-all`: green (verify + integration + 16 e2e tests).
- Local release checks: `make lint-release` clean; analyzer 7 tests pass; `tributary-cli
  version` prints `v0.1.0` on the stamped build and in `tributary-cli:proof`; all three
  Dockerfiles build locally (`docker/Dockerfile`, `docker/frontend.Dockerfile --target
  prod`, `docker/cli.Dockerfile`).
- Definition of done: security not applicable (no new untrusted input, auth or secret
  beyond `GITHUB_TOKEN`); observability: Nothing to observe — workflow summaries and
  release notes are the outputs; docs updated (`self-hosting/releases.md`,
  `self-hosting/index.md`, README tree).

## Learnings

Nothing to capture — session was routine.

## Manual test

1. Run `make lint-release` and `yarn --cwd .github/release test` — both green.
2. Build `docker build --build-arg VERSION=v0.1.0 -f docker/cli.Dockerfile -t tributary-cli:proof .` and run `docker run --rm tributary-cli:proof version` — prints `v0.1.0`.
3. After merging the feature pull request with its `feat:` title, confirm on GitHub:
   tag `v0.1.0`; release assets `tributary_*`, `tributary-cli_*`, `checksums.txt`; the
   appended `Container images` digest table; GHCR tags `v0.1.0`, `v0.1`, `latest`,
   `sha-<short>` on all three images; `gh attestation verify "oci://ghcr.io/commoddity/tributary@sha256:<digest>" --repo commoddity/tributary`.
4. Point a private Compose deployment at the `:v0.1.0` images, run the one-shot
   `tributary-cli migrate`, start the stack, sign in, and confirm the reported version.
