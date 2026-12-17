# T08 — Versioned releases and PR title gating

**Status**: Done
**Feature**: F02
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T07
**Next**: T09
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a pull request gets a Conventional Commits title and is gated by CI; a squash
merge to `main` is tagged and released automatically. This task adds the PR-title
check to `ci.yml`, the pinned `semantic-release` setup in `.github/release/` with a
custom analyzer that releases every conventional type (`feat` minor, breaking
major, the rest patch), the release workflow's version job creating the tag and
GitHub Release, and the repository-prerequisite docs (squash-merge only, squash
title from PR title, required checks). No container images yet.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F02 intent | |
| 2026-12-17 | planned | Pending | Planned | execution plan filled on v0b-F02-T08-versioned-releases | |
| 2026-12-17 | started | Planned | InProgress | execution began on the task branch | |
| 2026-12-17 | done | InProgress | Done | make verify green; release config check and analyzer tests pass | |

## Requirements

- [x] `ci.yml` gains a `pull_request`-only title job pinned by full SHA that accepts
      only the chosen Conventional Commits types and `!` breaking marker; workflow
      permissions stay read-only.
- [x] `.github/release/` pins `semantic-release` with Yarn 4/Corepack and a
      `release.config.mjs` whose analyzer bumps patch for every non-feature type,
      minor for `feat`, major for breaking, from baseline `v0.0.0`.
- [x] `release.yml` runs on `push` to `main` with a `version` job that computes,
      tags, and creates the GitHub Release; workflow-level permissions read-only,
      job-level `contents: write` only where needed.
- [x] Squash-merge prerequisites and required checks are documented as operator
      steps; no workflow step calls a paid API or uses repository secrets.
- [x] `make verify` checks the workflow pinning, permissions, and release config;
      `make verify` green.

## Verification

- `make verify` green; workflow config check passes; a PR with a non-conforming
  title fails the title job and a conforming title passes.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `ci.mdc`; pin actions by full SHA and update `dependabot.yml` only for the
  tracked compose directories.
- Privacy: no operator hostnames, paths or domains in tracked docs or config.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-17
**Codebase snapshot:** after F01/T07 close-out on `main`; branch
`v0b-F02-T08-versioned-releases`. `.github/workflows/ci.yml` has jobs `lint`,
`verify`, `integration`, `private-terms`; `.github/workflows/docs.yml` builds and
deploys Pages. No `.github/release/`, no `release.yml`, no PR-title job yet.
Node 24 is pinned in CI (local 24.13.0; Yarn 4.19.0 via corepack).
`semantic-release@25.0.9` engines `^22.14.0 || >= 24.10.0`; 26.x requires
Node >= 26.13. `@semantic-release/github@12.0.11` and
`@semantic-release/release-notes-generator@14.1.1` are Node 24 compatible
(13.x/15.x require Node >= 26.13).
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F02 (stage-local id)
**Task:** T08
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Goal: every squash merge to `main` produces a Semantic Version tag and GitHub
Release derived from the Conventional Commits PR title, gated at PR time by CI,
with all workflow/config invariants checked inside `make verify`. Container
images and binaries belong to T09.

Key files:
- `.github/workflows/ci.yml` — add `pr-title` job.
- `.github/workflows/release.yml` — new `release` workflow with `version` job.
- `.github/release/package.json`, `yarn.lock`, `.yarnrc.yml`,
  `release.config.mjs`, `analyzer.mjs`.
- `scripts/lint-release-config.py` (with `--selftest`).
- `Makefile` — add `lint-release` to `verify` and `verify-fast`.
- `docs/src/content/docs/self-hosting/releases.md`,
  `docs/astro.config.mjs` (sidebar entry).
- `.cursor/rules/enforcement.mdc` (row for the new check),
  `.cursor/rules/ci.mdc` (keep release bullet current).

Invariants:
- `ci.mdc`: actions pinned by full 40-char SHA with same-line `# v...` tag
  comment; workflow-level `permissions: contents: read` and job-level widening
  only; no repository secrets except `GITHUB_TOKEN`; no paid API calls.
- `comments.mdc`: only the one 6-line header at the top of scripts and YAML
  workflows; pinned action tag comments are the exception.
- `private-material.mdc`: neutral placeholders only; no real hostnames, local
  paths, domains or IPs.
- `astro.mdc`: Starlight body links include the `/tributary/` base.

Binding choices:
- PR title types: `feat`, `fix`, `perf`, `docs`, `ci`, `chore`, `refactor`,
  `test`, `build`, `revert`; breaking via `!`; subject lowercase imperative
  with no trailing period. Use `amannn/action-semantic-pull-request` pinned to
  full SHA `66e72920af32222769c386d81f89656ebcb6d6d5 # v6.1.4` (re-verify the
  tag->commit with `git ls-remote --tags`), with `types` as above and
  `subjectPattern: '^(?![A-Z]).*[^.]$'`. Job name `pr-title`, guarded by
  `if: github.event_name == 'pull_request'`.
- Custom analyzer in `.github/release/analyzer.mjs` exports
  `analyzeCommits(pluginConfig, context)`. It inspects `context.commits`,
  skips merge commits and non-conventional subjects, treats a commit as
  breaking when `commit.notes` contains a note whose `title` is
  `BREAKING CHANGE` or when the header has `!` before `:`, returns the highest
  of `major`/`minor`/`patch` (`feat` -> minor; all other conventional types ->
  patch), and `undefined` when none match. Configuration:
  `branches: ['main']`, `tagFormat: 'v${version}'`,
  plugins `['./analyzer.mjs', '@semantic-release/release-notes-generator', '@semantic-release/github']`
  (custom analyzer replaces `@semantic-release/commit-analyzer`; no npm plugin).
- `.github/release/package.json`: `"private": true`, `"packageManager": "yarn@4.19.0"`,
  `"engines": {"node": ">=24"}`, exact deps `semantic-release: "25.0.9"`,
  `@semantic-release/github: "12.0.11"`,
  `@semantic-release/release-notes-generator: "14.1.1"`, `"scripts": {"release": "semantic-release"}`.
  `.yarnrc.yml` uses `nodeLinker: node-modules`. Commit `yarn.lock` generated
  by `yarn --cwd .github/release install`.
- Baseline `v0.0.0`: `semantic-release` uses `FIRST_RELEASE = "1.0.0"` when no
  prior tag exists on the branch. In `release.yml`'s `version` job, after
  `fetch-depth: 0` and before semantic-release, if `git tag --list 'v[0-9]*'`
  is empty, create `v0.0.0` on the root commit
  (`git rev-list --max-parents=0 HEAD`) and push that tag with the job's
  `GITHUB_TOKEN` (configured remote uses the token; checkout
  `persist-credentials: false` and set the origin URL or push explicitly with
  `https://x-access-token:${GITHUB_TOKEN}@github.com/${GITHUB_REPOSITORY}.git`).
  Document that the first `feat:` merge then releases `v0.1.0`.
- `release.yml`: `on: push: branches: [main]`, workflow-level
  `permissions: contents: read`, job `version` with `permissions: contents: write`.
  Steps: checkout `fetch-depth: 0`, `persist-credentials: false`; setup-node
  `node-version: "24"` pinned SHA `8fccf151e3ba8038c300f83b40c8fd1e94f9c5ce # v7.2.0`;
  `corepack enable`; `yarn --cwd .github/release install --immutable`;
  baseline tag step; run `yarn --cwd .github/release release` with
  `GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}`. Record outputs: capture latest
  tag before/after (or `git tag --sort=-v:refname | head -1`), set step outputs
  `tag`, `version` (without the leading `v`), and `released` (`true` when a
  new tag appeared) via `$GITHUB_OUTPUT`; leave outputs empty when no release
  occurred. No other jobs yet (T09 adds binaries/images/digests).
- `scripts/lint-release-config.py` (`--selftest`, no network) checks:
  every `uses:` in `.github/workflows/*.yml` is `owner/repo@<40 hex> # v...`;
  each workflow has top-level `permissions:` with `contents: read` and no
  top-level write permission; `secrets.` appears only as
  `secrets.GITHUB_TOKEN`; no `*API_KEY*` env in workflows; `ci.yml` has a
  `pr-title` job with `pull_request` condition and the pinned semantic PR action;
  `release.yml` triggers on `push` to `main` and has a `version` job with
  job-level `contents: write`; `.github/release/package.json`, `yarn.lock`,
  `.yarnrc.yml`, `release.config.mjs`, `analyzer.mjs` exist with the pinned
  shape above (branch `main`, `tagFormat`, analyzer plugin, `analyzeCommits`
  export, `packageManager` yarn 4, Node `>=24`). `--selftest` covers accept and
  reject cases for each rule.
- Docs: new `docs/src/content/docs/self-hosting/releases.md` (frontmatter
  `title`/`description`) covering automatic release on squash merge to `main`,
  Conventional Commits PR titles and allowed types, lowercase imperative
  subject with no trailing period, squash-only merge with squash title equal to
  the PR title, required checks including `pr-title` and `verify`, baseline
  `v0.0.0` and first `feat:` producing `v0.1.0`, finding the tag and GitHub
  Release, and a neutral example workflow snippet. Add
  `'self-hosting/releases'` to the Self-hosting sidebar in
  `docs/astro.config.mjs`.
- Rules hygiene: add the `lint-release-config.py` row to
  `enforcement.mdc` in the same slice as the check; update the release bullet
  in `ci.mdc` to describe semantic-release on `push` to `main` (T09 extends it
  for images).

### Steps

1. **S1 — Record the execution plan.** Plan written here; status `Planned`.
   → verify: file contains `## Execution plan` and `Status: Planned`.
2. **S2 — Add the workflow/release config check and wire it into verify.**
   Write `scripts/lint-release-config.py` with `--selftest` and scan mode
   first, run `python3 scripts/lint-release-config.py --selftest` and the scan
   (it fails now because `release.yml`/`.github/release` are absent — the
   intended red). Wire `lint-release` into `Makefile` `verify` and `verify-fast`
   (and `.PHONY`). Add the row to `.cursor/rules/enforcement.mdc`.
   → verify: `--selftest` clean; scan fails for the missing release setup;
   `make lint-release` runs.
3. **S3 — Add the PR-title gate to `ci.yml`.** Add job `pr-title` with
   `if: github.event_name == 'pull_request'`, checkout pinned, and
   `amannn/action-semantic-pull-request` pinned SHA with `types` and
   `subjectPattern`. → verify: `python3 scripts/lint-release-config.py` no
   longer flags the title job; YAML structure valid.
4. **S4 — Add pinned semantic-release setup and analyzer.** Create
   `.github/release/{package.json,.yarnrc.yml,release.config.mjs,analyzer.mjs}`
   and generate `yarn.lock` (`yarn --cwd .github/release install`, then commit
   the lockfile). Test the analyzer with a small local Node check against the
   semantic-release commit shape (or unit-style invocation): `feat` -> minor,
   breaking -> major, `docs`/`fix`/etc -> patch, merge/non-conventional ->
   undefined. → verify: analyzer checks pass; `lint-release-config.py` reports
   only the missing `release.yml` if it is not yet added.
5. **S5 — Add `release.yml` version job.** Create workflow on `push` to `main`
   with workflow-level read permission, job `version` writing contents,
   baseline `v0.0.0` logic, semantic-release run, and outputs. Update
   `ci.mdc` release bullet and docs page
   `docs/src/content/docs/self-hosting/releases.md` plus sidebar entry.
   → verify: `make lint-release` clean; `make verify` green.
6. **S6 — Close-out (task-3-complete).** Run `make verify-all`, apply DoD,
   dialectic, mark INDEX `✅`, commit close-out.

### Tests to add

- `scripts/lint-release-config.py --selftest`: accept/reject cases for SHA
  pinning, workflow-level permissions, `secrets.` allowlist, `pr-title` job
  shape, `release.yml` trigger/job permission, and `.github/release` config
  shape.
- Local analyzer check (script/command) for `feat`, breaking, patch types, and
  no-release inputs.

### Commit subjects

1. `V0B F02 T08 S1 Record the T08 release plan.`
2. `V0B F02 T08 S2 Add the release config check to verify.`
3. `V0B F02 T08 S3 Gate pull request titles in CI.`
4. `V0B F02 T08 S4 Pin semantic release with the custom analyzer.`
5. `V0B F02 T08 S5 Add the release version workflow and docs.`
6. `V0B F02 T08 S6 Record close-out for versioned releases.`

### Verify commands

- `make verify`
- `python3 scripts/lint-release-config.py --selftest`
- `make verify-all` (close-out)

### Risks / pitfalls

- `semantic-release` 26.x and latest plugin majors require Node >= 26.13; stay on
  `semantic-release@25.0.9` with `@semantic-release/github@12.0.11` and
  `@semantic-release/release-notes-generator@14.1.1`.
- `FIRST_RELEASE` is `1.0.0` absent a prior tag; baseline `v0.0.0` must be
  created before the first release run or the first `feat:` yields `v1.0.0`.
- `ci.mdc` comments in workflow YAML must stay within the single-header rule;
  pinned action tag comments are permitted.
- `docs.yml` widens `actions: write` at job level, not workflow level; the
  linter must not flag existing job-scoped permissions.

### Pause points

- none

### Out of scope

- Container image builds/publishing, GoReleaser binaries, digest release-body
  updates, Dependabot docker entries, and the real-release proof (T09/T10).
- Docs site reorganization (F04).

## Learnings

- `semantic-release` 26.x and its current plugin majors require Node >= 26.13; the
  Node 24 runner must stay on `semantic-release@25.0.9` with
  `@semantic-release/github@12.0.11` and
  `@semantic-release/release-notes-generator@14.1.1`.
- `semantic-release` assumes `1.0.0` as `FIRST_RELEASE`; a baseline `v0.0.0` tag
  must exist before the first run so the first `feat:` merge releases `v0.1.0`.
- A single custom analyzer plugin replaces `@semantic-release/commit-analyzer`
  and must classify every accepted conventional type (`feat` minor, breaking
  major, the rest patch) or a docs/chore merge releases nothing.

## Verification (executed)

- `make verify`: green (lint, comment/boundary/numeral/subject/guard/channel/e2e/release
  checks, sqlc, tests, web lint/typecheck/test/build, Go build, fixture terms).
- `python3 scripts/lint-release-config.py --selftest`: 15 cases clean.
- `yarn --cwd .github/release test`: 7 analyzer tests pass.
- `make lint-release`: clean.
- Workflows parse as valid YAML; `release.yml` has workflow-level
  `permissions: contents: read` and job-level `contents: write`.
- Definition of done: accepted; no new runtime path, no paid API, privacy rules
  respected (neutral placeholders only).

## Files Modified

- `.github/workflows/ci.yml`
- `.github/workflows/release.yml`
- `.github/release/package.json`, `.github/release/yarn.lock`,
  `.github/release/.yarnrc.yml`, `.github/release/release.config.mjs`,
  `.github/release/analyzer.mjs`, `.github/release/analyzer.test.mjs`
- `scripts/lint-release-config.py`
- `Makefile`
- `.cursor/rules/enforcement.mdc`, `.cursor/rules/ci.mdc`
- `docs/src/content/docs/self-hosting/releases.md`, `docs/astro.config.mjs`

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F02 T08 S1 Record the T08 release plan. | `6855021` |
| S2 | V0B F02 T08 S2 Add the release config check to verify. | `0abf334` |
| S3 | V0B F02 T08 S3 Gate pull request titles in CI. | `52ecb7b` |
| S4 | V0B F02 T08 S4 Pin semantic release with the custom analyzer. | `18508bb` |
| S5 | V0B F02 T08 S5 Add the release version workflow and docs. | `407d393` |
| S6 | V0B F02 T08 S6 Record close-out for versioned releases. | — |

## Manual test

- `make lint-release` → prints the selftest clean and `lint-release-config: clean`.
- `COREPACK_ENABLE_DOWNLOAD_PROMPT=0 yarn --cwd .github/release test` → 7 analyzer
  tests pass.
- Open a pull request with title `feat: Add the release flow` and see the
  `pr-title` job pass; change it to `Feat: Add the release flow.` and see it fail.
- After merge to `main`, the workflow run's `version` job creates `v0.0.0` if no
  tag exists, tags `v0.1.0`, and opens a GitHub Release (requires repository
  Actions write permission via `GITHUB_TOKEN`; no extra secret).
