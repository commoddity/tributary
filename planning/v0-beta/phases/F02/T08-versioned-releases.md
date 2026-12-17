# T08 — Versioned releases and PR title gating

**Status**: Pending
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

## Requirements

- [ ] `ci.yml` gains a `pull_request`-only title job pinned by full SHA that accepts
      only the chosen Conventional Commits types and `!` breaking marker; workflow
      permissions stay read-only.
- [ ] `.github/release/` pins `semantic-release` with Yarn 4/Corepack and a
      `release.config.mjs` whose analyzer bumps patch for every non-feature type,
      minor for `feat`, major for breaking, from baseline `v0.0.0`.
- [ ] `release.yml` runs on `push` to `main` with a `version` job that computes,
      tags, and creates the GitHub Release; workflow-level permissions read-only,
      job-level `contents: write` only where needed.
- [ ] Squash-merge prerequisites and required checks are documented as operator
      steps; no workflow step calls a paid API or uses repository secrets.
- [ ] `make verify` checks the workflow pinning, permissions, and release config;
      `make verify` green.

## Verification

- `make verify` green; workflow config check passes; a PR with a non-conforming
  title fails the title job and a conforming title passes.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `ci.mdc`; pin actions by full SHA and update `dependabot.yml` only for the
  tracked compose directories.
- Privacy: no operator hostnames, paths or domains in tracked docs or config.
