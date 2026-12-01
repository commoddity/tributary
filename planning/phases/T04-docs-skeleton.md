# T04 — Docs site skeleton

**Status**: Pending
**Feature**: F01
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T03
**Next**: T05
**Layer**: L1
**Behavior change**: no
**Irreversible**: no

## Description

Creates the Astro Starlight docs site in `docs/` (Yarn 4 via corepack), with the initial pages, one decision record (ADR) per settled decision group derived from `planning/intents/`, the `docs.yml` GitHub Pages workflow, and a root `FUTURE.md` with the deferred items of all six intents. It sits before the first product layer (T05) so every later task can update its reference page in the same task (F01 D18, Quality bar).

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] `docs/` is an Astro Starlight project on Node 24 with Yarn 4 via corepack (`packageManager` field, committed `yarn.lock`); never `npm`, `npx` or `pnpm` (F01 D18, hub toolchain).
- [ ] `make docs` builds the site (the existing target runs `yarn install --immutable && yarn build`) (F01 D20).
- [ ] Initial pages (F01 D18; sections per docs.mdc 2): overview, architecture, decision records, document contract and ingest API reference, self-hosting (local stack), configuration reference (from T02), and a link to `FUTURE.md`. Pages whose behavior is not built yet (contract T05, ingest API T09, local stack T07) are marked planned and filled by those tasks. Placeholders for later-feature sections chosen during /task-1-plan.
- [ ] ADRs: one per settled decision group, derived from `planning/intents/`. Each has context, decision, consequences, and a link to the intent file (docs.mdc 3). Grouping and whether F02–F06 groups land now chosen during /task-1-plan.
- [ ] `.github/workflows/docs.yml`: build on pull request; deploy to GitHub Pages from `main` (F01 D17).
- [ ] `FUTURE.md` at the repo root: every Deferred item from F01–F06 intents, each with what it is, why deferred, what it depends on, how to start (docs.mdc 5).
- [ ] Neutral wording: no operator corpus, sources or other projects named; examples use the sample corpus (docs.mdc 4, F01 D21).
- [ ] Custom domain `tributary.sh`: purchase and DNS are a human step, out of scope. Site `site`/`base` settings must work without it; values chosen during /task-1-plan.

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Read `.cursor/rules/astro.mdc` (Starlight, Yarn 4 via corepack, `site`/`base` for Pages) and `.cursor/rules/ci.mdc` (Pages deploy job and permissions).
- Pitfall: a project Pages site serves under `/<repo>/`; a wrong `base` breaks every internal link and asset. The later custom domain changes `base` again. Keep the setting in one place.
- Pitfall: `make verify` does not build docs (F01 D20); the `docs.yml` job is the gate for the site. `.gitignore` already covers `node_modules/`, `.yarn/*`, `.astro/`, `docs/dist/`.
- Spokes: `docs.mdc` (content rules), `private-material.mdc` (globs `docs/**`; the pre-commit scan covers docs).
- Reference: F01 D17, D18, D20, D21; all six `planning/intents/F0n.md` Deferred sections.

## Execution plan (filled by /task-1-plan)

**Date:**
**Codebase snapshot:**
**Feature:** F01
**Execute model:** medium/small (default) | large (only if justified)
**Behavior change:** no
**Irreversible:** no

### Context for executor
- …

### Steps
1. … → verify: …
2. Behavior change: failing test → verify: it fails for the intended reason
3. Implementation → verify: the test passes

### Tests to add
- …

### Commit subjects
1. `Fnn Tnn S1 One imperative sentence.`

### Verify commands
- `make verify`

### Risks / pitfalls
- …

### Pause points
- none

### Out of scope
- …

### Execute model recommendation
- medium/small (default) | large — rationale: …

## Test Plan

- Proven on its own: `make docs` from a clean state (`rm -rf docs/node_modules docs/dist` first) builds with no broken-link warnings; `yarn dev` in `docs/` renders the sidebar; `docs.yml` checked with `actionlint` if installed, else a recorded YAML review.
- Cross-check FUTURE.md against every intent's Deferred section (count items).
- `scripts/check-private-terms.sh --all` passes.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it), `make docs`
- Behavior changes: none (docs and workflow only).

## Acceptance Criteria

- [ ] `make docs` builds the site from a clean install with `yarn install --immutable`
- [ ] The site has the F01 D18 pages in the sidebar, and the roadmap links `FUTURE.md`
- [ ] One ADR per decision group, each linking its intent file; private-term scan passes over `docs/`
- [ ] `docs.yml` builds on pull request and deploys to Pages from `main` (`actionlint` or recorded review)
- [ ] `FUTURE.md` lists every Deferred item from F01–F06 with what / why / depends on / how to start
- [ ] README links the docs site, `make docs`, and the Dependencies & docs table (docs.mdc 6)
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `Fnn Tnn Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

*(Filled by `/task-2-execute`; re-confirmed by `/task-3-complete`)*

## Files Modified

*(Filled by `/task-2-execute`)*

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| | | |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

*(Filled by `/task-3-complete` — runnable commands and what to look for, or
`Nothing to test — <why>`)*

## Learnings

*(Filled by `/task-3-complete` / dialectic — link rule entries)*

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*
