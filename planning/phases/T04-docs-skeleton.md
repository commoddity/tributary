# T04 — Docs site skeleton

**Status**: Done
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
| 2026-12-01 | planned | Pending | Planned | execution plan filled; docs paths, ADR groups, site address, and the docs npm Dependabot directory recorded in decisions.mdc | task-1-plan |
| 2026-12-02 | started | Planned | InProgress | execution started on branch T04-docs-skeleton | task-2-execute |
| 2026-12-02 | blocked | InProgress | Blocked | plan invariant wrong: Starlight does not add `base` to root-relative Markdown body links; link format needs a replan | task-2-execute |
| 2026-12-02 | replanned | Blocked | Planned | Markdown links to this site include `/tributary/`; S1 and S2 stay; remaining slices start at S3 | task-1-plan |
| 2026-12-02 | resumed | Planned | InProgress | execution resumed at S3 on branch T04-docs-skeleton | task-2-execute |
| 2026-12-02 | completed | InProgress | Done | verify and docs build green; docs-alignment skills committed as S9; close-out S10 | task-3-complete |

## Requirements

- [ ] `docs/` is an Astro Starlight project on Node 24 with Yarn 4 via corepack (`packageManager` field, committed `yarn.lock`); never `npm`, `npx` or `pnpm` (F01 D18, hub toolchain).
- [ ] `make docs` builds the site (the existing target runs `yarn install --immutable && yarn build`) (F01 D20).
- [ ] Initial pages (F01 D18; sections per docs.mdc 2): overview, architecture, decision records, document contract and ingest API reference, self-hosting (local stack), configuration reference (from T02), and a link to `FUTURE.md`. Pages whose behavior is not built yet (contract T05, ingest API T09, local stack T07) are marked planned and filled by those tasks. Placeholders for later-feature sections chosen during /task-1-plan.
- [ ] ADRs: one per settled decision group, derived from `planning/intents/`. Each has context, decision, consequences, and a link to the intent file (docs.mdc 3). Grouping and whether F02–F07 groups land now chosen during /task-1-plan.
- [ ] `.github/workflows/docs.yml`: build on pull request; deploy to GitHub Pages from `main` (F01 D17).
- [ ] `FUTURE.md` at the repo root: every Deferred item from F01–F07 intents, each with what it is, why deferred, what it depends on, how to start (docs.mdc 5).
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

**Date:** 2026-12-02
**Codebase snapshot:** Replan on branch `T04-docs-skeleton` at `bf99a16` (S2). S1 is `ef390e2`. The branch was opened from `T03-ci-pipeline` at `724297b`. `main` is `71de5eb`. Do not create another branch. `docs/` is the Starlight project from S2. `web/` is absent. Uncommitted step-3 files stay: `docs/astro.config.mjs` (full sidebar), `docs/src/content/docs/index.md`, and the pages under `getting-started.md`, `architecture.md`, `evaluation.md`, `roadmap.md`, `self-hosting/`, `concepts/`, and `reference/`. Their Markdown links still omit `/tributary`. The Makefile `docs` target runs `yarn install --immutable && yarn build` inside `docs/`. `.gitignore` ignores `node_modules/`, `.yarn/*` at any depth (S2), `.pnp.*`, `.astro/`, and `docs/dist/`. `.github/dependabot.yml` has weekly `gomod` and `github-actions` at `/` only. Remote is `git@github.com:commoddity/tributary.git`. Host Node is v24.13.0 and Yarn is 4.18.0 via corepack.
**Feature:** F01
**Execute model:** medium/small
**Behavior change:** no
**Irreversible:** no

Size note: the title is one capability. The site, decision records, Pages workflow, and `FUTURE.md` are this stub's own requirements, so they stay in T04 as separate slices. The 2026-12-02 replan adds one slice, the plan record, and does not split the task.

### Context for executor

Build the Starlight site, the decision records, the Pages workflow, and root `FUTURE.md`. S1 and S2 are committed. Start at step 1. Copy the remaining files from this plan. Do not redesign versions, paths, sidebar order, workflow permissions, ADR grouping, or the link format. Binding choices are the 2026-12-01 entries in `.cursor/rules/decisions.mdc` titled "Docs site address", "Docs information architecture", "Decision record groups", and "Docs Dependabot directory", plus the 2026-12-02 entry "Docs Markdown link format". Earlier T01–T03 decisions stay as written.

Do not implement product Go code. Do not edit the Makefile `docs` target. Do not create `web/`. Do not add `/web` to Dependabot. Do not run `npm`, `npx`, `pnpm`, `yarn dlx`, `create-astro`, or `astro add`. Package installs are `yarn` inside `docs/` after `corepack enable`.

Two dirty files are not this task: `.cursor/skills/audit-rules/SKILL.md` and `.cursor/skills/build-entire-feature/SKILL.md`. Do not stage, revert, edit, or mention them in a commit. Every commit stages named paths only. Never `git add -A` or `git add .`.

Invariants:

- Yarn 4 via corepack. `docs/package.json` `packageManager` is `yarn@4.18.0`. `docs/.yarnrc.yml` sets `nodeLinker: node-modules`. Commit `yarn.lock`. Do not commit `node_modules`, `docs/dist`, `.astro`, or a Yarn release binary.
- Node 24. The build script is `astro check && astro build`. `tsconfig.json` extends `astro/tsconfigs/strict`.
- No analytics, trackers, external fonts, CDNs, or remote scripts. Do not set Starlight `customCss`, `head`, or a logo.
- Neutral wording. Examples say "the sample corpus" or "a public-domain book". Do not name a private corpus, source, host, or other project. Do not copy from `.private/`.
- `site` is `https://commoddity.github.io` and `base` is `/tributary`. A Markdown link to another page of this site is `/tributary/<slug>/` with a trailing slash, the same string from every file. Starlight does not add `base` to those links. Sidebar `slug` and `link` values stay unprefixed; Starlight adds the base there. Do not write `/getting-started/` or `../reference/configuration/`. Do not add a remark plugin. Absolute `https://` links and inline code such as `GET /healthz` stay as they are. The 2026-12-02 decision "Docs Markdown link format" in `.cursor/rules/decisions.mdc` is binding.
- `make verify` does not build the docs site. `make docs` and `docs.yml` do.
- No paid API. No new Go test. No secrets.

Pins, checked 2026-12-01: `@astrojs/starlight` 0.43.2 (peer `astro ^7.2.10`), `astro` 7.4.13, `@astrojs/check` 0.9.12 (peer `typescript ^5 || ^6`), `typescript` 6.0.3. Yarn 4.18.0 quarantines `astro@7.4.14` because that version was published the same day. Do not bump to 7.4.14. A throwaway install of these pins built a one-page site: canonical URL `https://commoddity.github.io/tributary/`, assets under `/tributary/_astro/`, no Google font or analytics URL in the output.

Docs opened 2026-12-01: Starlight manual setup, Starlight configuration reference, Starlight frontmatter reference, Astro configuration reference (`site`, `base`, `trailingSlash`), Astro GitHub Pages guide, Yarn corepack, Dependabot configuration options, GitHub Pages custom-workflow guide, the Pages static starter workflow, `actions/upload-pages-artifact` v5.0.0 README and `action.yml`, `actions/upload-artifact` v7.0.0 README. Action SHAs were resolved with the GitHub commits API. The Astro guide's `withastro/action` sample is not used: `ci.mdc` builds with Makefile targets, and this task builds on pull requests.

Docs opened 2026-12-02 for the link replan: the Astro GitHub Pages guide (internal links must include `base`; dropping `base` for a custom domain includes updating those links), the Astro configuration reference (`base`), Starlight authoring content (the `/getting-started/` example is for a site at the host root; Markdown plugins go through Astro's Markdown processor), and Starlight discussion 1763 (sidebar and assets get `base`; Markdown body links do not; the maintainer's authoring rule is to write the prefix). The built `docs/dist/index.html` matches that: sidebar `href="/tributary/getting-started/"`, body `href="/getting-started/"`.

### Already done

Do not redo these slices. Do not revert them. Do not create another branch.

- S1 `ef390e2` `F01 T04 S1 Record the docs site plan.`
- S2 `bf99a16` `F01 T04 S2 Add the Starlight docs project.` Pins stay Astro 7.4.13, Starlight 0.43.2, `@astrojs/check` 0.9.12, TypeScript 6.0.3, Yarn 4.18.0. `docs/package.json` `packageManager` is `yarn@4.18.0`. `docs/.yarnrc.yml` sets `nodeLinker: node-modules`. `site` is `https://commoddity.github.io` and `base` is `/tributary`.

S2 also did two things the 2026-12-01 plan did not name. Keep both. Do not touch files in the home directory.

- An empty `docs/yarn.lock` was created before `yarn install`, because a stray `package.json` and `yarn.lock` in the home directory made Yarn treat `docs/` as a workspace. The committed lockfile is the one `yarn install` wrote.
- Root `.gitignore` Yarn entries match at any depth (`**/.yarn/*` and the `!**/.yarn/...` exceptions). `docs/.yarn/install-state.gz` stays ignored.

The 2026-12-01 page slice is already in the working tree and is uncommitted. Keep every page file. The next product slice edits hrefs. It does not delete pages and it does not recreate the Starlight project.

### Steps

1. Commit this replan as S3. Stage only `planning/phases/T04-docs-skeleton.md`, `planning/phases/INDEX.md`, and `.cursor/rules/decisions.mdc`. Do not stage `docs/`, `README.md`, `FUTURE.md`, or either unrelated skill file. → verify: `git log -1 --format=%s` is `F01 T04 S3 Record the docs link format.` `git status --short` still shows `docs/astro.config.mjs`, the uncommitted page files, and the two skill files, and it does not show the three paths you staged. Do not mark INDEX `✅`.

2. Fix the internal links in the pages already on disk, then commit them as S4. Do not recreate the Starlight project. Do not delete a page. Do not add the Decisions group yet. Do not add a remark or rehype plugin. Do not change `site`, `base`, or `title`.

The page files and the full sidebar in `docs/astro.config.mjs` are already written. Planned-page stubs have no internal link; leave their prose unless a file is missing, in which case write it from the table below. For the three files that contain an internal link, set the hrefs to the bodies in this step (the prose is unchanged aside from those hrefs):

- `docs/src/content/docs/index.md`: `/tributary/getting-started/`, `/tributary/architecture/`, `/tributary/roadmap/`. Do not add the Decision records bullet in this slice.
- `docs/src/content/docs/getting-started.md`: `/tributary/reference/configuration/`.
- `docs/src/content/docs/reference/cli.md`: `/tributary/reference/configuration/`.

`docs/src/content/docs/architecture.md` keeps the sentence with no link until the decision-record step. Sidebar `slug` and `link` values stay unprefixed. `link: '/'` stays `/`.

Before editing, if `docs/dist/index.html` is missing, run `make docs`. Run the link check in Verify commands. → verify: the check exits 1 and names `href="/getting-started/"`, `href="/architecture/"`, `href="/roadmap/"`, and `href="/reference/configuration/"` (that last one is in both `getting-started/index.html` and `reference/cli/index.html`). That failure is the one this slice fixes. Do not weaken the check to allow those hrefs. Then edit the three files. Then run `make docs` and the same check. It must print `links ok`.

Confirm `docs/astro.config.mjs` matches the Page sidebar in this step.

Page sidebar:

```js
sidebar: [
  { label: 'Overview', link: '/' },
  { label: 'Getting started', slug: 'getting-started' },
  { label: 'Architecture', slug: 'architecture' },
  {
    label: 'Self-hosting',
    items: ['self-hosting', 'self-hosting/auth'],
  },
  {
    label: 'Concepts',
    items: [
      'concepts/retrieval',
      'concepts/display-policy',
      'concepts/research',
    ],
  },
  {
    label: 'Reference',
    items: [
      'reference/document-contract',
      'reference/ingest-api',
      'reference/search-api',
      'reference/mcp',
      'reference/sse',
      'reference/configuration',
      'reference/cli',
      'reference/method-documents',
      'reference/admin',
    ],
  },
  { label: 'Evaluation', slug: 'evaluation' },
  { label: 'Roadmap', slug: 'roadmap' },
],
```

Planned-page template. Copy it for every row in the planned-page table. Replace the four tokens. Do not add API tables, schemas, or commands that the named task has not built.

```md
---
title: TITLE
description: DESCRIPTION
---

Status: planned. Task TASK fills this page.

BODY
```

| File | TITLE | DESCRIPTION | TASK | BODY |
| --- | --- | --- | --- | --- |
| `docs/src/content/docs/self-hosting/index.md` | Local stack | How to run Tributary and its database on one machine. | T07 | This page will document the Compose project, the database, and how the service reaches an embedding server. T08 adds the embedding endpoints and the compatibility check. |
| `docs/src/content/docs/self-hosting/auth.md` | Local auth setup | How to run the Auth0-compatible auth server for local sign-in. | T34 | This page will document the tenant, API identifier, applications, roles, and connections. T36, T37, and T38 extend it. Secrets stay in the environment. |
| `docs/src/content/docs/concepts/retrieval.md` | Retrieval | How a query becomes a ranked set of passages. | T12 | This page will document hybrid search, filters, and diversity. T13 adds reading units, locators, and deep links. |
| `docs/src/content/docs/concepts/display-policy.md` | Display policy | How much passage text a caller is allowed to see. | T14 | This page will document `display.full_text` and the quote cap. |
| `docs/src/content/docs/concepts/research.md` | Research mode | How a question becomes a reviewed, cited report. | T40 | This page will document the job state machine, budgets, and restart behaviour. T43 adds harvest, limits, and resume behaviour. |
| `docs/src/content/docs/reference/document-contract.md` | Document contract | The v1 document shape pushed into Tributary. | T05 | This page will document required fields, `sections`, `segments`, validation, and the JSON Schema. |
| `docs/src/content/docs/reference/ingest-api.md` | Ingest API | The HTTP API that upserts and deletes documents. | T09 | This page will document the batch upsert, delete, reconcile, and run-status routes. |
| `docs/src/content/docs/reference/search-api.md` | Search API | The HTTP API that returns cited passages. | T16 | This page will document search, document content, expand, and facets. |
| `docs/src/content/docs/reference/mcp.md` | MCP tools | The read-only tools exposed to MCP clients. | T17 | This page will document `search`, `fetch`, `expand`, and `list_facets`, plus a client setup example. |
| `docs/src/content/docs/reference/sse.md` | Server-sent events | The event streams for chat and research. | T21 | This page will document chat events. T35 adds the limit event. T43 adds research events. |
| `docs/src/content/docs/reference/method-documents.md` | Method documents | How research methods are loaded from Markdown files. | T39 | This page will document the front matter, the neutral examples, where private methods live, and the config key. |
| `docs/src/content/docs/reference/admin.md` | Admin screen | How an admin invites people and changes limits. | T37 | This page will document the management client, roles, and the admin views. |
| `docs/src/content/docs/evaluation.md` | Evaluation | How question sets measure retrieval and answers. | T47 | This page will document the question-set format, metrics, and the public set. T49 adds baselines and sweeps. T50 publishes the public results. |

`docs/src/content/docs/index.md`:

```md
---
title: Overview
description: What Tributary is and where to read next.
---

Tributary is a retrieval-augmented chat and research service for a mixed-media corpus: articles, books, and transcripts of podcasts and videos. A provider pushes documents through an ingest API. The service answers with numbered citations that point at a paragraph or a timestamp, and it can write a longer cited report after a person approves the plan.

The v1 process is one Go binary and one Postgres database. It runs on a single machine.

- [Getting started](/tributary/getting-started/) covers the commands that work today.
- [Architecture](/tributary/architecture/) is the shape of the system.
- [Roadmap](/tributary/roadmap/) points at the deferred list.
```

The decision-record step inserts this bullet immediately before the Roadmap bullet:

```md
- [Decision records](/tributary/decisions/) record the settled decisions.
```

`docs/src/content/docs/getting-started.md`:

~~~~md
---
title: Getting started
description: Build the service, run it, and build this site.
---

Toolchain and install steps are in the repository [README](https://github.com/commoddity/tributary/blob/main/README.md). You need Go 1.27 and Node 24. This site uses Yarn 4 via corepack.

```bash
make verify   # lint, unit tests, and the Go build
make docs     # install docs dependencies and build this site
```

Run the HTTP service (there is no database yet):

```bash
cp tributary.example.yaml tributary.yaml
TRIBUTARY_AUTH__DEV_TOKEN=dev go run ./cmd/tributary serve --config tributary.yaml
```

`GET /healthz` returns 200 when the process is up. `GET /readyz` returns 503 until a database is configured. Protected routes expect `Authorization: Bearer` plus the development token. The keys are listed on the [configuration](/tributary/reference/configuration/) page.

The local database, ingest, and sample corpus are not built yet. Those pages are marked planned.

This site is published at <https://commoddity.github.io/tributary/> after the repository's Pages source is set to GitHub Actions. The custom domain `tributary.sh` is not configured. Purchase and DNS are a separate human step.
~~~~

`docs/src/content/docs/architecture.md`:

```md
---
title: Architecture
description: The parts of Tributary and which of them exist today.
---

A provider pushes documents. Tributary validates them, stores sections or transcript segments, and chunks them with a header used for search. Chunks are embedded and indexed for keyword search and vector search in one Postgres database. A question is answered from retrieved passages, with citations checked against those passages. A longer report waits for a person to approve the plan.

What exists today is the HTTP process: configuration, JSON logs, health routes, and a development-token check. The database, ingest API, search, chat, accounts, research mode, and evaluation runner are later tasks. Their pages in this site are marked planned.

The settled choices are recorded in the decision-record section of this site.
```

The decision-record step replaces that last sentence with:

```md
The settled choices are in the [decision records](/tributary/decisions/).
```

`docs/src/content/docs/reference/configuration.md`:

```md
---
title: Configuration
description: The process configuration that exists today, and the sections later tasks will add.
---

One YAML file, `tributary.yaml`, plus environment variables. The sample file is [`tributary.example.yaml`](https://github.com/commoddity/tributary/blob/main/tributary.example.yaml). `--config` sets the path. When the flag is absent, `TRIBUTARY_CONFIG` is the path. The default path is `tributary.yaml` in the working directory.

Unknown YAML keys fail startup. Unknown `TRIBUTARY_*` variables fail startup. The error names the key and does not include the value.

## HTTP and logging

| Key | Default | Environment override |
| --- | --- | --- |
| `http.listen` | `127.0.0.1:8080` | `TRIBUTARY_HTTP__LISTEN` |
| `http.shutdown_timeout` | `10s` | `TRIBUTARY_HTTP__SHUTDOWN_TIMEOUT` |
| `log.level` | `info` | `TRIBUTARY_LOG__LEVEL` |

`log.level` is one of `debug`, `info`, `warn`, `error`. `http.shutdown_timeout` is a Go duration and must be greater than zero. `http.listen` is `host:port`.

Logs are JSON. Each line has a component. Request logs carry a request id. Document text, tokens, and keys are not written at info level.

## Secrets

These values are environment variables. Putting the `db` or `auth` namespace in the YAML file fails startup.

| Variable | Meaning |
| --- | --- |
| `TRIBUTARY_DB__URL` | Database URL. Empty means the database is not configured. |
| `TRIBUTARY_AUTH__DEV_TOKEN` | Development token for protected routes. Empty rejects those routes. |

`TRIBUTARY_CONFIG` is only the file path. It is not a secret.

## Routes that read this configuration

| Route | Behaviour |
| --- | --- |
| `GET /healthz` | 200 and `{"status":"ok"}` when the process is up. |
| `GET /readyz` | A `checks` array. The only check today is `db` with status `not_configured`, and the status is 503. |
| `GET /v1/whoami` | With `Authorization: Bearer` and the development token, returns the development identity. A missing or wrong token is 401 `{"error":"unauthorized","message":"missing or invalid token"}`. |

## Later sections

These headings are reserved. The named task fills the heading. Do not invent keys here.

- Database. Task T07.
- Embeddings. Task T08.
- Ingest. Task T09.
- Search. Task T12.
- Display. Task T14.
- Reranking. Task T15.
- Models. Task T19.
- Accounts. Task T34.
- Research. Task T40.
- Evaluation. Task T49.
```

`docs/src/content/docs/reference/cli.md`:

~~~~md
---
title: Command line
description: The tributary commands and which of them run today.
---

The binary is `tributary`. No arguments, `help`, `-h`, and `--help` print the version and usage and exit 0. `version` prints the version and exits 0.

## serve

`tributary serve` starts the HTTP process. `--config` sets the YAML path, as on the [configuration](/tributary/reference/configuration/) page.

```bash
TRIBUTARY_AUTH__DEV_TOKEN=dev go run ./cmd/tributary serve --config tributary.yaml
```

## Later commands

`migrate` (task T07), `push` (task T09), and `eval` (task T47) are not implemented. Invoking one exits 1 and prints `tributary: <command> is not implemented`. An unknown first argument exits 2.
~~~~

`docs/src/content/docs/roadmap.md`:

```md
---
title: Roadmap
description: Where deferred work is listed.
---

Deferred work is kept in [`FUTURE.md`](https://github.com/commoddity/tributary/blob/main/FUTURE.md) at the repository root. Each item says what it is, why it was deferred, what it depends on, and how to start.

That file is the list. This page does not copy it.
```

Commit as S4. Stage only these paths, plus `planning/phases/T04-docs-skeleton.md` if you recorded the link-check result: `docs/astro.config.mjs`, `docs/src/content/docs/index.md`, `docs/src/content/docs/getting-started.md`, `docs/src/content/docs/architecture.md`, `docs/src/content/docs/evaluation.md`, `docs/src/content/docs/roadmap.md`, `docs/src/content/docs/self-hosting`, `docs/src/content/docs/concepts`, and `docs/src/content/docs/reference`. Do not stage `node_modules`, `dist`, `.astro`, `docs/src/content/docs/decisions`, or either skill file. → verify: `make docs` exits 0 and the log has no `broken link` line. The link check prints `links ok`. `docs/dist/index.html` contains `href="/tributary/getting-started/"` and does not contain `href="/getting-started/"`. `docs/dist/getting-started/index.html` contains `href="/tributary/reference/configuration/"` and does not contain `href="/reference/configuration/"`. `docs/dist/getting-started/index.html`, `docs/dist/reference/configuration/index.html`, and `docs/dist/evaluation/index.html` exist. `grep -R 'Status: planned' docs/src/content/docs --include='*.md' | wc -l` prints `13`. `docs/astro.config.mjs` contains `base: '/tributary'` and does not contain `tributary.sh`. `git log -1 --format=%s` is `F01 T04 S4 Add the docs site pages.`

3. Add the decision records. Insert this group in `docs/astro.config.mjs` immediately before the Roadmap item:

```js
{
  label: 'Decisions',
  items: [{ autogenerate: { directory: 'decisions' } }],
},
```

Apply the two sentence edits named in step 2: the Decision records bullet on the overview, and the decision-records sentence on the architecture page. Copy the decision-record bodies from the ADR catalog below. Their internal hrefs already include `/tributary/`. Do not strip that prefix. Do not add a plugin.

`docs/src/content/docs/decisions/index.md`:

```md
---
title: Decision records
description: Settled decisions for Tributary, grouped from the feature intents.
sidebar:
  order: 0
---

Each record has context, the decision, consequences, and a link to the intent. A later change adds a new record that supersedes the old one. The old record stays.

The groups below cover F01 through F07. Behaviour that is not built yet is still a settled decision; the reference page for it is marked planned.

- [Repository, layout, and agent ground rules](/tributary/decisions/0001-repository/)
- [Process configuration and logging](/tributary/decisions/0002-configuration/)
- [HTTP service shell](/tributary/decisions/0003-http-shell/)
- [Document contract and normalization](/tributary/decisions/0004-document-contract/)
- [Ingest API and the push command](/tributary/decisions/0005-ingest/)
- [Development-token authentication](/tributary/decisions/0006-development-token/)
- [Chunking](/tributary/decisions/0007-chunking/)
- [Embeddings](/tributary/decisions/0008-embeddings/)
- [Indexes and schema v1](/tributary/decisions/0009-indexes-and-schema/)
- [Local stack](/tributary/decisions/0010-local-stack/)
- [Continuous integration and the verify gate](/tributary/decisions/0011-ci-and-verify/)
- [Documentation, sample corpus, and neutral wording](/tributary/decisions/0012-docs-and-samples/)
- [Hybrid retrieval](/tributary/decisions/0013-hybrid-retrieval/)
- [Reranking, reading units, and display policy](/tributary/decisions/0014-reading-and-display/)
- [Search API and MCP](/tributary/decisions/0015-search-and-mcp/)
- [Model layer](/tributary/decisions/0016-model-layer/)
- [Quick chat](/tributary/decisions/0017-quick-chat/)
- [Web app, citation links, and the reader](/tributary/decisions/0018-web-app/)
- [Identity and sign-in](/tributary/decisions/0019-identity/)
- [Usage limits and machine tokens](/tributary/decisions/0020-usage-limits/)
- [Local auth server and the admin screen](/tributary/decisions/0021-auth-server-and-admin/)
- [Research jobs and method documents](/tributary/decisions/0022-research-jobs/)
- [Research plan, harvest, and writing](/tributary/decisions/0023-research-writing/)
- [Research export and UI](/tributary/decisions/0024-research-export/)
- [Evaluation method](/tributary/decisions/0025-evaluation/)
```

Then one file per row of the ADR catalog below. Copy each body into the path in the row. Frontmatter `order` is the row number. Do not merge, split, or rephrase the bodies. The index already links each record.

Commit as S5. Stage only `docs/astro.config.mjs`, `docs/src/content/docs/index.md`, `docs/src/content/docs/architecture.md`, `docs/src/content/docs/decisions`, and `planning/phases/T04-docs-skeleton.md` if you touched it. Do not stage `docs/dist`, `docs/node_modules`, `docs/.astro`, or either skill file. → verify: `find docs/src/content/docs/decisions -name '*.md' | wc -l` prints `26` (the index plus 25 records). Each record file contains the headings `## Context`, `## Decision`, `## Consequences`, and a line starting `Intent:`. `make docs` exits 0 with no `broken link` line. The link check prints `links ok`. `docs/dist/decisions/index.html` exists. `docs/dist/decisions/index.html` contains `href="/tributary/decisions/0001-repository/"`. `git log -1 --format=%s` is `F01 T04 S5 Add decision records from the intents.`

4. Add `.github/workflows/docs.yml` and the `/docs` Dependabot block.

`docs.yml`, copied exactly:

```yaml
name: docs

on:
  pull_request:
  push:
    branches: [main]
  workflow_dispatch:

permissions:
  contents: read

concurrency:
  group: docs-${{ github.ref }}
  cancel-in-progress: false

env:
  COREPACK_ENABLE_DOWNLOAD_PROMPT: "0"

jobs:
  build:
    runs-on: ubuntu-latest
    timeout-minutes: 15
    permissions:
      contents: read
      actions: write
    steps:
      - name: Checkout
        uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - name: Set up Node
        uses: actions/setup-node@949feb2413d6458794dcd2491c4babbbce0c15c1 # v7.1.0
        with:
          node-version: "24"
      - name: Enable Corepack
        run: corepack enable
      - name: Build docs
        run: make docs
      - name: Upload Pages artifact
        if: github.ref == 'refs/heads/main'
        uses: actions/upload-pages-artifact@fc324d3547104276b827a68afc52ff2a11cc49c9 # v5.0.0
        with:
          path: docs/dist

  deploy:
    if: github.ref == 'refs/heads/main'
    needs: build
    runs-on: ubuntu-latest
    timeout-minutes: 15
    environment:
      name: github-pages
      url: ${{ steps.deployment.outputs.page_url }}
    permissions:
      contents: read
      pages: write
      id-token: write
    steps:
      - name: Deploy to GitHub Pages
        id: deployment
        uses: actions/deploy-pages@368f82528645a54fb793d4d04e342629a3f51346 # v5.0.1
```

`actions: write` is on the build job because `upload-pages-artifact` v5.0.0 uploads through `actions/upload-artifact`, and a workflow `permissions` block sets every omitted scope to none. The job does not get `pages: write`. Pull requests build and do not deploy, because `github.ref` on a pull request is not `refs/heads/main`.

Append this block to `.github/dependabot.yml` after the `github-actions` item. Leave the `gomod` and `github-actions` items unchanged.

```yaml
  - package-ecosystem: "npm"
    directory: "/docs"
    schedule:
      interval: "weekly"
```

The `npm` ecosystem is what Dependabot uses for Yarn 4. Use `directory`, not `directories`.

Install actionlint only for the local proof. Do not add it to `go.mod` or `go.sum`:

```bash
mkdir -p tmp/actionlint-bin
GOBIN="$PWD/tmp/actionlint-bin" GOTOOLCHAIN=local go install github.com/rhysd/actionlint/cmd/actionlint@v1.7.12
tmp/actionlint-bin/actionlint .github/workflows/docs.yml .github/workflows/ci.yml
```

`tmp/` is gitignored. Do not stage it. If the only extra message is that shellcheck is not installed, and the exit code is 0, record that and continue. Do not install shellcheck. A syntax or schema error means fix the YAML so it matches this step. If actionlint fails only because it cannot download action metadata, record the message and check the list in Risks instead of changing a pin.

Commit as S6. Stage only `.github/workflows/docs.yml`, `.github/dependabot.yml`, and the task file if you recorded the actionlint result. Do not stage either skill file. → verify: actionlint exits 0. `grep -E 'secrets\.|github\.token|pull_request_target|withastro|tributary\.sh|CNAME' .github/workflows/docs.yml` prints nothing. The build job's permissions are `contents: read` and `actions: write`. The deploy job's permissions are `contents: read`, `pages: write`, and `id-token: write`. `grep -n 'directory: "/docs"' .github/dependabot.yml` prints one line. `grep -n '/web' .github/dependabot.yml` prints nothing. `make docs` still exits 0. The link check still prints `links ok`. `git log -1 --format=%s` is `F01 T04 S6 Add the Pages workflow and docs updates.`

5. Write root `FUTURE.md` with the body in the Deferred list section of this plan. Copy it. Do not add, drop, or merge items.

Commit as S7. Stage only `FUTURE.md` and the task file if you touched it. Do not stage either skill file. → verify: the count script in Verify commands prints `future ok 23`. `make docs` still exits 0. The link check still prints `links ok`. `scripts/check-private-terms.sh --all` exits 0. `git log -1 --format=%s` is `F01 T04 S7 Add the deferred work list.`

6. Update `README.md`.

In the table of contents, immediately after the Continuous integration entry, add:

```md
- [📚 Documentation](#-documentation)
```

In the Getting started section, replace the paragraph and bash block that list `T07`, `T09`, `T10`, and `T04` with:

~~~~md
The commands below work once the tasks that build them are complete
(`T07`, `T09`, and `T10`):

```bash
docker compose -f deploy/compose/compose.yaml up -d   # local ParadeDB + tributary
make test-integration  # DB-backed tests against the local stack
make samples-push      # push the public-domain sample corpus
```

Build the docs site with `make docs`. See [Documentation](#-documentation).
~~~~

In the Continuous integration section, replace the Dependabot paragraph with:

```md
[`.github/dependabot.yml`](.github/dependabot.yml) checks Go modules and GitHub Actions at `/`, and Yarn at `/docs`, once a week. The `/web` Yarn directory is added when that package exists. The docs workflow is in [Documentation](#-documentation).
```

Insert this section immediately before `## 📂 Repo layout`:

```md
## 📚 Documentation

The docs site is an Astro Starlight project in [`docs/`](docs/). Build it with `make docs` (Yarn 4 via corepack: `yarn install --immutable`, then `yarn build`). Node 24.

Until a custom domain is attached, the Pages URL is <https://commoddity.github.io/tributary/>. [`.github/workflows/docs.yml`](.github/workflows/docs.yml) builds the site on every pull request and deploys it from `main` after the repository Pages source is set to GitHub Actions.

Deferred work is listed in [`FUTURE.md`](FUTURE.md).

The [Dependencies & docs](#-dependencies--docs) table lists every dependency and the agent rule that matches it.
```

Commit as S8. Stage only `README.md` and `planning/phases/T04-docs-skeleton.md`. In the task file Verification section, record the passing results from steps 2 through 6: `make docs` from a clean `docs/node_modules` and `docs/dist`, the link check, actionlint v1.7.12 and its exit code, the future-count script, `make verify`, and `scripts/check-private-terms.sh --all`. Do not mark INDEX `✅`. Do not stage either skill file. → verify: README contains `https://commoddity.github.io/tributary/`, `make docs`, and a link to `#-dependencies--docs`. `make verify` exits 0. `scripts/check-private-terms.sh --all` exits 0. The link check prints `links ok`. `git log -1 --format=%s` is `F01 T04 S8 Link the docs site from the README.` `git status --short` shows only the two unrelated skill files.

### ADR catalog

Write each body to the path. `ORDER` in the frontmatter is the number in the heading.

#### 1. `docs/src/content/docs/decisions/0001-repository.md`

```md
---
title: Repository, layout, and agent ground rules
description: Module path, repository layout, and the rules agents follow.
sidebar:
  order: 1
---

## Context

Tributary is one Go module and one binary. The tree is created by tasks rather than generated up front. Agents work in this repository only.

## Decision

The module is `github.com/commoddity/tributary`, the binary is `tributary`, the licence is Apache-2.0, and the default branch is `main`. The layout is `cmd/tributary` (`serve`, `migrate`, `push`, and later `eval`), `internal/` packages for config, logging, HTTP, the document contract, chunking, storage, embeddings, ingest, and request authentication, plus `migrations/`, `queries/`, `deploy/compose/`, `samples/`, `docs/`, and later `web/` and `evals/`. Agents do not rewrite git history, do not commit secrets, and do not touch deployed instances or other projects' containers.

## Consequences

Later tasks add directories from this layout instead of choosing new top-level names. The development database for this project is in bounds. A shared embedding server is not.

Intent: [F01](https://github.com/commoddity/tributary/blob/main/planning/intents/F01.md) decisions 1, 2, and 22.
```

#### 2. `docs/src/content/docs/decisions/0002-configuration.md`

```md
---
title: Process configuration and logging
description: YAML plus environment overrides, and JSON logs.
sidebar:
  order: 2
---

## Context

Operators need one documented configuration file, and secrets must not land in that file or in logs.

## Decision

Configuration is `tributary.yaml`, selected with `--config` or `TRIBUTARY_CONFIG`. Environment overrides use the `TRIBUTARY_` prefix and `__` between nesting levels. Secrets, including the database URL and tokens, come from the environment only and are never logged. Unknown keys fail startup. A sample `tributary.example.yaml` is committed. Logs use `log/slog` JSON. Every line has `component`, request logs carry a request id, and the level comes from configuration. Document text, tokens, and keys are not logged.

## Consequences

The [configuration](/tributary/reference/configuration/) page lists the keys that exist today. A new secret is a new environment variable, not a YAML field. A new non-secret key extends the allow-list and this page.

Intent: [F01](https://github.com/commoddity/tributary/blob/main/planning/intents/F01.md) decisions 3 and 4.
```

#### 3. `docs/src/content/docs/decisions/0003-http-shell.md`

```md
---
title: HTTP service shell
description: The Go HTTP server, health routes, and error JSON.
sidebar:
  order: 3
---

## Context

The process has to serve health checks before the database and the product routes exist.

## Decision

The server is `net/http` with Go 1.22 routing patterns and a graceful shutdown. `GET /healthz` reports that the process is up. `GET /readyz` reports that the database is reachable and migrations are applied. Errors are JSON objects with `error` and `message`.

## Consequences

Later HTTP APIs mount on this server and reuse the error object. Readiness stays 503 until the database check passes. The current check is documented on the configuration page.

Intent: [F01](https://github.com/commoddity/tributary/blob/main/planning/intents/F01.md) decision 5.
```

#### 4. `docs/src/content/docs/decisions/0004-document-contract.md`

```md
---
title: Document contract and normalization
description: The v1 document shape and how text is stored.
sidebar:
  order: 4
---

## Context

Every provider has to push the same document shape, and the stored text has to be stable enough to hash and cite.

## Decision

A document has provider, external id, kind, title, authors, source, publication time, optional language, canonical URL, media URL, duration, topics, summary, and updated time. Content is either `sections` (plain text with a heading path) or `segments` (transcript times, optional speaker, optional word timings). Validation covers required fields, enums, monotonic non-overlapping segments, a configurable size limit, UTF-8, and non-empty content. A JSON Schema is committed and published with the contract page. Stored text is Unicode NFC, with whitespace collapsed inside paragraphs and paragraph breaks kept. Text is not lowercased.

## Consequences

Task T05 fills the [document contract](/tributary/reference/document-contract/) page and the schema. Providers convert HTML, EPUB, and PDF to text before the push. Search case-folding belongs to the BM25 tokenizer.

Intent: [F01](https://github.com/commoddity/tributary/blob/main/planning/intents/F01.md) decisions 6 and 10.
```

#### 5. `docs/src/content/docs/decisions/0005-ingest.md`

```md
---
title: Ingest API and the push command
description: How documents are upserted, deleted, and reconciled.
sidebar:
  order: 5
---

## Context

Providers need a repeatable way to send a corpus and to remove documents that are gone.

## Decision

The authenticated ingest API accepts a batch upsert, a batch delete by provider and external id, a reconcile that deletes one provider's documents missing from a full id list, and a run-status read. Upsert results are per document: created, updated, unchanged, or rejected. Embedding may finish after the write commits, and the response says so. `tributary push` reads contract JSON (one file or JSON Lines) and calls that API. Providers push after their own ingest and reconcile on a schedule. A provider-side failure is non-fatal to the provider.

## Consequences

Task T09 fills the [ingest API](/tributary/reference/ingest-api/) page and the `push` section of the [command line](/tributary/reference/cli/) page. Rejected documents are reported per item and are not half-written.

Intent: [F01](https://github.com/commoddity/tributary/blob/main/planning/intents/F01.md) decisions 7 and 8.
```

#### 6. `docs/src/content/docs/decisions/0006-development-token.md`

```md
---
title: Development-token authentication
description: The bearer token used until account tokens replace it.
sidebar:
  order: 6
---

## Context

Every non-health route needs a caller identity before the auth server exists.

## Decision

An authentication middleware protects every non-health endpoint. Until accounts land, it accepts one development token from `TRIBUTARY_AUTH__DEV_TOKEN`, compared in constant time, and attaches a fixed development identity. Account tokens replace that check later. The middleware interface stays.

## Consequences

Health routes stay public. An empty token matches nothing. Tasks that add routes wrap them with this middleware. The accounts task is the one that removes the development token from the running server.

Intent: [F01](https://github.com/commoddity/tributary/blob/main/planning/intents/F01.md) decision 9.
```

#### 7. `docs/src/content/docs/decisions/0007-chunking.md`

```md
---
title: Chunking
description: How documents become citation-sized chunks.
sidebar:
  order: 7
---

## Context

Search and citations need stable chunks that respect document structure.

## Decision

Text chunks target 400 tokens (configurable 300–500), do not overlap, and do not cross a section boundary. Paragraphs stay whole unless one paragraph exceeds the maximum, and then it splits on sentences. Transcripts use windows of whole segments of about 90 seconds (configurable 60–120) and keep start and end times plus the word timings in the window. Each chunk has a header used only for embedding and keyword text: kind, title, authors, source, date, and either the section path or the time range. The header is not shown to readers. Token counts use a fixed approximate tokenizer and are documented as approximate. Each chunk stores a chunker version and a SHA-256 of that version, the header, and the text. Re-ingest skips a chunk whose hash is unchanged.

## Consequences

A chunker change bumps the version so existing hashes miss and the chunk is rewritten. The header is a search aid, not a citation.

Intent: [F01](https://github.com/commoddity/tributary/blob/main/planning/intents/F01.md) decision 11.
```

#### 8. `docs/src/content/docs/decisions/0008-embeddings.md`

```md
---
title: Embeddings
description: The OpenAI-compatible embedding client and embedding sets.
sidebar:
  order: 8
---

## Context

Vectors have to be reproducible, and a model change has to be reversible.

## Decision

The client calls `POST {base_url}/v1/embeddings` in batches (default 32) with bounded concurrency (default 4), retries on 429 and 5xx, and uses timeouts. Documents are embedded with no instruction. Queries use the Qwen3-Embedding instruction format. Each vector belongs to an embedding-set row (model, dimensions, endpoint label, time, active flag) so a new model can be backfilled and switched atomically. A compatibility check embeds the same sample texts through the local server and the bulk host and requires cosine similarity of at least 0.99 before those vectors share a set. Unit tests use a fake embedder of deterministic hash vectors.

## Consequences

Task T08 fills the embedding section of the configuration page and the self-hosting page. Tests do not call a paid embedding API. Mixed endpoints stay out of one set until the check passes.

Intent: [F01](https://github.com/commoddity/tributary/blob/main/planning/intents/F01.md) decision 12.
```

#### 9. `docs/src/content/docs/decisions/0009-indexes-and-schema.md`

```md
---
title: Indexes and schema v1
description: BM25, HNSW, and the first database schema.
sidebar:
  order: 9
---

## Context

Keyword and vector search share one Postgres database, and the schema has to cite a passage precisely.

## Decision

BM25 uses a ParadeDB `pg_search` index on chunk header plus text, with an English stemming tokenizer and phrase queries. Vectors are HNSW on `halfvec(1024)` with cosine distance, and iterative scans are enabled for filtered queries. Index build parameters are documented, and the index is rebuilt after a bulk load. Schema v1 stores providers, sources, documents, sections, segments, chunks, embeddings, embedding sets, topics, and ingest runs. A document is unique per provider and external id. Deleting a document cascades.

## Consequences

The local-database task creates this schema with goose migrations. English stemming is the v1 tokenizer. A second embedding set can exist beside the active one.

Intent: [F01](https://github.com/commoddity/tributary/blob/main/planning/intents/F01.md) decisions 13, 14, and 15.
```

#### 10. `docs/src/content/docs/decisions/0010-local-stack.md`

```md
---
title: Local stack
description: The Compose project for the database and the service.
sidebar:
  order: 10
---

## Context

The service needs a local Postgres with the search extensions, and agents need a hard boundary around which containers they may touch.

## Decision

`deploy/compose/compose.yaml` defines the project `tributary`: a digest-pinned ParadeDB database on a loopback port with a named volume, and the Tributary service built from the repository Dockerfile. The embedding server is external and configured by URL. A gitignored `compose.override.yaml` can attach this project to a shared Docker network and point at that server. Agents may start, stop, and rebuild only this project's services, and may run migrations and tests against its database.

## Consequences

Task T07 fills the [local stack](/tributary/self-hosting/) page and adds the real files. Agents do not operate a deployed instance or another project's containers.

Intent: [F01](https://github.com/commoddity/tributary/blob/main/planning/intents/F01.md) decision 16.
```

#### 11. `docs/src/content/docs/decisions/0011-ci-and-verify.md`

```md
---
title: Continuous integration and the verify gate
description: What CI runs, and what the local gate runs.
sidebar:
  order: 11
---

## Context

Every commit needs the same checks a person can run locally, and those checks must not call a paid API.

## Decision

`make verify` is lint, unit tests, and the Go build. When `web/` exists, the Makefile builds it before `go build` embeds it. `make test-integration`, `make samples-push`, and `make docs` are separate targets. GitHub Actions runs `ci.yml` for lint, unit tests, build, and integration tests, `docs.yml` to build this site and deploy it from `main`, and later `release.yml` to publish a container image to GHCR on version tags. Dependabot covers Go modules and GitHub Actions. CI never calls a paid API.

## Consequences

A docs change is gated by `make docs` and `docs.yml`, not by `make verify`. Integration tests gain a ParadeDB service when those tests exist. The release workflow is a later task.

Intent: [F01](https://github.com/commoddity/tributary/blob/main/planning/intents/F01.md) decisions 17 and 20.
```

#### 12. `docs/src/content/docs/decisions/0012-docs-and-samples.md`

```md
---
title: Documentation, sample corpus, and neutral wording
description: The docs site, the public sample corpus, and the private-term rule.
sidebar:
  order: 12
---

## Context

Later tasks need a place to document behaviour as they build it, and public examples must not identify a private corpus.

## Decision

`docs/` is this Astro Starlight site, deployed to GitHub Pages. The custom domain `tributary.sh` is a human step and is not configured. Initial pages cover overview, architecture, these decision records, the document contract, the ingest API, self-hosting, configuration, and a link to `FUTURE.md`. Every later task updates the page for the behaviour it changes. `samples/` holds a small neutral public-domain set with provenance: a few books with chapters, several openly licensed articles, and one or two public-domain recordings with timestamped transcripts. A private term list lives in gitignored `.private/banned-terms.txt`. `scripts/check-private-terms.sh` scans commits and can scan the tree and history. Public examples are written fresh. Nothing from `.private/` is copied into tracked files.

## Consequences

Pages whose behaviour is not built yet stay marked planned. Examples in this site use the sample corpus in general terms and do not name a private source. A term-list hit is fixed by rewording.

Intent: [F01](https://github.com/commoddity/tributary/blob/main/planning/intents/F01.md) decisions 18, 19, and 21.
```

#### 13. `docs/src/content/docs/decisions/0013-hybrid-retrieval.md`

```md
---
title: Hybrid retrieval
description: The query path from text to a diversified candidate set.
sidebar:
  order: 13
---

## Context

Keyword and vector search find different passages. The merge has to be deterministic and configurable.

## Decision

A query with fewer than three letters or digits uses BM25 only. Otherwise BM25 and vector search each return the top 100, using the active embedding set and cosine distance. Reciprocal rank fusion uses k = 60, followed by a deterministic sort. The top 100 (configurable 50–150) are reranked, the top 12 (configurable 10–20) are kept, and a per-source diversity cap is applied. Query embeddings use a configurable Qwen3-Embedding instruction. Documents carry no instruction. Filters cover kinds, publication dates, topics (all slugs must match), sources, language, provider, and document ids. Filtered vector search uses iterative HNSW scans. After reranking, the result holds at most 3 chunks per document and 4 per source, and adjacent chunks of one document merge into one hit.

## Consequences

Task T12 fills the [retrieval](/tributary/concepts/retrieval/) page and the search configuration section. Limits are configuration, not constants buried in callers.

Intent: [F02](https://github.com/commoddity/tributary/blob/main/planning/intents/F02.md) decisions 1, 2, 3, and 4.
```

#### 14. `docs/src/content/docs/decisions/0014-reading-and-display.md`

```md
---
title: Reranking, reading units, and display policy
description: What happens to candidates before a caller sees text.
sidebar:
  order: 14
---

## Context

A chunk is a good find and a poor thing to read. Callers also differ in how much text they may receive.

## Decision

`Rerank` is an interface. The first implementation is one token-priced API, with a 3 second timeout that falls back to fused order, logs `rerank_degraded`, and adds a warning. `rerank.provider: none` disables it. API keys come from the environment. Chunks find passages and parent units are what gets read: a short article whole, otherwise the section, capped around 4,000 tokens; transcripts use a window of 120 seconds on either side of the hit. Every unit has a locator. Deep links use a text fragment for articles, a time hint for audio and video, and a citation plus the reader view for books when policy allows. A configurable host deny-list is never linked. `display.full_text` is `quotes_only` (the shipped default, at most 60 words), `no_external_original`, or `all`. One helper trims text for HTTP, MCP, and the reader. The helper does not trim what the answer engine reads internally.

## Consequences

Tasks T13, T14, and T15 fill the retrieval page, the [display policy](/tributary/concepts/display-policy/) page, and the rerank configuration section. The vendor is chosen in the reranking task from current docs and pricing.

Intent: [F02](https://github.com/commoddity/tributary/blob/main/planning/intents/F02.md) decisions 5, 6, 7, and 8.
```

#### 15. `docs/src/content/docs/decisions/0015-search-and-mcp.md`

```md
---
title: Search API and MCP
description: The HTTP search API and the read-only MCP tools.
sidebar:
  order: 15
---

## Context

People and agents need the same retrieval behaviour, whether they call HTTP or MCP.

## Decision

The HTTP API provides search, document metadata, paged policy-aware content, expand, and facets. The OpenAPI document lives at `openapi/tributary.yaml` and is published into the search page. MCP is the official Go SDK on stateless streamable HTTP at `POST /mcp`, with read-only tools `search`, `fetch`, `expand`, and `list_facets`. The server name and instructions are configuration. Auth is the shared bearer middleware. The in-process retrieval interface has the same four operations, so a later split is a transport change. Each search logs timing, candidate counts, and whether reranking ran or degraded. Query text is debug-only.

## Consequences

Tasks T16 and T17 fill the [search API](/tributary/reference/search-api/) and [MCP](/tributary/reference/mcp/) pages. Consumer OAuth is deferred and listed in `FUTURE.md`.

Intent: [F02](https://github.com/commoddity/tributary/blob/main/planning/intents/F02.md) decisions 9, 10, 11, and 12.
```

#### 16. `docs/src/content/docs/decisions/0016-model-layer.md`

```md
---
title: Model layer
description: How chat models are called, chained, and metered.
sidebar:
  order: 16
---

## Context

Answers need a provider-neutral model call that can fail over and can report tokens.

## Decision

The model layer uses Firebase Genkit for Go, stable APIs only: init, generate, streaming, tools, structured output, and Dotprompt. Preview packages and Genkit's MCP plugin are not used. Providers are the OpenAI-compatible plugins plus a generic compatible endpoint, with optional Anthropic and Gemini plugins. Tributary wraps calls in a `Model` interface and may drop to raw `openai-go` when a quirk requires it. An ordered chain per role (`chat`, `utility`) retries the next provider on network errors, 5xx, 402, 429, and detected refusals. Every call reports input, output, reasoning, and cached tokens. Cost comes from a configurable price table.

## Consequences

Task T19 fills the models section of the configuration page. Tests use fakes. Paid provider calls stay out of CI.

Intent: [F03](https://github.com/commoddity/tributary/blob/main/planning/intents/F03.md) decisions 1, 2, 3, and 4.
```

#### 17. `docs/src/content/docs/decisions/0017-quick-chat.md`

```md
---
title: Quick chat
description: How a question becomes a streamed, citation-checked answer.
sidebar:
  order: 17
---

## Context

A short answer has to stay inside the retrieved passages and has to be checkable.

## Decision

Quick chat extracts filters and up to three rewrites, retrieves through the internal interface, and numbers passages with their parent text. The model may cite only those numbers, attributes claims to sources, labels general knowledge, shows disagreements as disagreements, and says when the corpus does not cover the question. A verifier drops citations whose quotes are not in the cited text, and drops a factual answer that has no valid citation. Prompts are embedded Dotprompt files with a version that is logged. `POST /v1/chat` streams `meta`, `status`, `token`, `citation`, `warning`, `error`, and `done`, with a heartbeat every 15 seconds. A dropped stream is a new request. Conversations, messages, and citations are stored. The owner is the development identity until accounts attach the authenticated subject.

## Consequences

The chat tasks fill the [SSE](/tributary/reference/sse/) page with the event list. The display policy does not trim the text the model reads. It does trim what a caller can fetch.

Intent: [F03](https://github.com/commoddity/tributary/blob/main/planning/intents/F03.md) decisions 5, 6, 7, and 8.
```

#### 18. `docs/src/content/docs/decisions/0018-web-app.md`

```md
---
title: Web app, citation links, and the reader
description: The static web app embedded in the Go binary.
sidebar:
  order: 18
---

## Context

The browser needs chat, citations, and a way to read the cited passage under the display policy.

## Decision

`web/` is an Astro project built static and copied into the Go binary, with SPA fallback for client routes. Views are chat, the conversation list, and the reader. Interactive parts are islands of one UI technology. Article citations open the canonical URL with a text fragment. Video uses an embedded player start time when the platform allows it, otherwise a media-fragment URL. Podcast audio uses a media fragment and a play-from-here control. Books open the reader at the section when policy allows, or show the citation text. The reader shows metadata and the parent unit, with the passage highlighted, and the visible text follows the display policy.

## Consequences

The web tasks build `web/` and do not retarget this docs site. Citation links in the product match the deep-link decision.

Intent: [F03](https://github.com/commoddity/tributary/blob/main/planning/intents/F03.md) decisions 9, 10, and 11.
```

#### 19. `docs/src/content/docs/decisions/0019-identity.md`

```md
---
title: Identity and sign-in
description: Tokens, permissions, invites, and quota overrides.
sidebar:
  order: 19
---

## Context

Accounts need a provider-neutral identity boundary and a closed set of permissions.

## Decision

`identity.Provider` validates access tokens, reads a profile, manages invitations, assigns roles, and reads or writes quota overrides. The first implementation is an Auth0-compatible Management API. Tributary stores no passwords. Tokens are checked with OIDC discovery and a rotating JWKS cache: RS256, a configured issuer, and a configured audience. Permissions on the access token are `chat:use`, `research:run`, `admin:manage`, `mcp:read`, and `ingest:write`. Roles in the auth server map onto those permissions. Browser sign-in is authorization code with PKCE. Public sign-up is disabled. An admin invites people through the Management API. Quota overrides live in user application metadata and are cached for a short time.

## Consequences

Tasks T34 and T36 fill the [local auth setup](/tributary/self-hosting/auth/) page and the accounts section of the configuration page. This change is the one that replaces the development token on the running server.

Intent: [F05](https://github.com/commoddity/tributary/blob/main/planning/intents/F05.md) decisions 1, 2, 3, 4, and 5.
```

#### 20. `docs/src/content/docs/decisions/0020-usage-limits.md`

```md
---
title: Usage limits and machine tokens
description: The usage ledger, daily limits, the monthly cap, and machine clients.
sidebar:
  order: 20
---

## Context

Answers cost money, and machine clients need a token that is not the browser session.

## Decision

`usage_events` records subject, kind, conversation or job, provider, model, token counts, estimated cost, and status. Before an answer or a report, the service checks the person's daily count and the instance's month-to-date spend plus a reservation against the cap (default US$20). A breach returns HTTP 429 with `code`, `message`, and `resets_at`, and an SSE error. An admin can raise a person's limits and the global cap. Machine clients use client-credentials tokens with `mcp:read` or `ingest:write`. The development token remains only for tests, not in a running server.

## Consequences

Task T35 fills the limits section of the configuration page and the limit event on the SSE page. The ledger is the source for daily and monthly totals.

Intent: [F05](https://github.com/commoddity/tributary/blob/main/planning/intents/F05.md) decisions 6, 7, and 8.
```

#### 21. `docs/src/content/docs/decisions/0021-auth-server-and-admin.md`

```md
---
title: Local auth server and the admin screen
description: The local identity server and the admin views.
sidebar:
  order: 21
---

## Context

Local development needs a real auth server, and an admin needs a screen for invites and limits.

## Decision

The auth server is its own Compose project. The docs describe the tenant, API identifier, the SPA application, machine-to-machine applications for MCP, ingest, and management, roles, and passwordless or passkey connections. Tributary configuration holds the issuer URL, audience, and client ids. Secrets stay in the environment. The admin screen, behind `admin:manage`, invites a person, lists people with role and today's usage, changes a role, sets per-person limits, and shows and changes the month-to-date cap.

## Consequences

Tasks T37 and T38 finish the auth setup page and add the [admin](/tributary/reference/admin/) page. The auth server is not the Tributary Compose project.

Intent: [F05](https://github.com/commoddity/tributary/blob/main/planning/intents/F05.md) decisions 9 and 10.
```

#### 22. `docs/src/content/docs/decisions/0022-research-jobs.md`

```md
---
title: Research jobs and method documents
description: The research state machine, budgets, and method files.
sidebar:
  order: 22
---

## Context

A long report is a job that a person can stop, and it needs a method for the kind of question.

## Decision

`research_jobs` and `research_events` move through planning, awaiting review, harvesting, writing, reviewing, and done, plus failed and cancelled. Reviewing may return to harvesting at most twice. Workers claim jobs with `SELECT … FOR UPDATE SKIP LOCKED`, and each step is idempotent so a restart resumes. Each job has a token and cost budget, reserved against the person's limits. Exceeding the budget moves the job to writing with what it has, or to failed when nothing usable exists. Method documents are Markdown with `name`, `description`, and `when_to_use`. The repository ships neutral examples. Private methods stay outside tracked files. The planner proposes one method and the person can change it.

## Consequences

Task T40 starts the [research](/tributary/concepts/research/) page. Task T39 fills the [method documents](/tributary/reference/method-documents/) page. Private method files are never committed.

Intent: [F06](https://github.com/commoddity/tributary/blob/main/planning/intents/F06.md) decisions 1, 2, and 3.
```

#### 23. `docs/src/content/docs/decisions/0023-research-writing.md`

```md
---
title: Research plan, harvest, and writing
description: The checkpoint, the evidence harvest, and the cited report.
sidebar:
  order: 23
---

## Context

The report should follow a plan a person has approved, and every substantive claim needs evidence.

## Decision

The planner produces 3–7 sub-questions, a concept skeleton grounded in corpus facets plus the model, the chosen method, and search strategies. The person can edit, reorder, approve, or cancel. Harvest fans out per sub-question with bounded tool loops (default 8 calls) and stores deduplicated evidence items. The report has a summary, one section per sub-question, a synthesis, open questions and contradictions with both sides cited, and a source list. Footnote quotes are checked against the passage. A reviewer lists unsupported claims and gaps. Up to two revision rounds run, and the budget stops the loop.

## Consequences

Task T43 extends the research page with harvest, limits, and resume behaviour, and adds research events to the SSE page. The concept skeleton is per job. It is not a curated graph.

Intent: [F06](https://github.com/commoddity/tributary/blob/main/planning/intents/F06.md) decisions 4, 5, 6, 7, and 8.
```

#### 24. `docs/src/content/docs/decisions/0024-research-export.md`

```md
---
title: Research export and UI
description: How a finished report is saved and shown.
sidebar:
  order: 24
---

## Context

A finished report has to leave the product in a form the reader can keep.

## Decision

Exports are Markdown with footnotes, a print-friendly HTML page the browser can print or save as PDF, and EPUB from a maintained Go EPUB library with minimal CSS and endnotes. The research page runs ask, plan review, live progress, the report with footnotes, and export. A jobs list shows the person's jobs.

## Consequences

The export task picks the EPUB library from current maintainer docs and records it. Sharing a report with someone else is deferred.

Intent: [F06](https://github.com/commoddity/tributary/blob/main/planning/intents/F06.md) decisions 9 and 10.
```

#### 25. `docs/src/content/docs/decisions/0025-evaluation.md`

```md
---
title: Evaluation method
description: Question sets, metrics, judging, baselines, and the eval command.
sidebar:
  order: 25
---

## Context

Retrieval and answers need a repeatable measurement that CI does not pay for.

## Decision

A question set is YAML with id, question, kind, content types, gold documents, notes, difficulty, flags, and mode. A neutral public set over the sample corpus is committed under `evals/sample/`. Private sets stay outside the tracked tree, and their outputs go to `evals/out/`. Metrics are recall at 5, 10, and 20, nDCG at 10, and MRR, with breakdowns by kind and content type. An LLM judge scores faithfulness, citation precision, completeness, attribution, and abstention, and adds research-mode dimensions. A human-labelled subset of at least 30 answers reports judge agreement. Baselines are a plain model with no retrieval, a configurable external search adapter, Tributary quick chat, and Tributary research mode on a subset. The runner can sweep models and rerankers and rank them by quality per cost. `tributary eval run` takes a set path, optional baselines and models, a max cost, and a dry run, and writes `report.md` and `report.json`. The evaluation page explains the method and shows the latest public results.

## Consequences

Eval tasks fill the [evaluation](/tributary/evaluation/) page from the public set only. A run is manual and stops at its cost cap. CI does not start one.

Intent: [F07](https://github.com/commoddity/tributary/blob/main/planning/intents/F07.md) decisions 1 through 9.
```

### Deferred list

Write this file as `FUTURE.md` at the repository root.

```md
# Future work

Deferred items from the confirmed intents. Each item says what it is, why it was deferred, what it depends on, and how to start. These items are not scheduled.

## F01 — Foundation and ingest

### LLM-written contextual chunk headers

- **What:** A model writes a short header for each chunk before embedding, in place of the deterministic header.
- **Why:** The deterministic header ships first. An A/B test waits until evaluation can run it.
- **Depends on:** The evaluation runner (F07) and the chunker version plus content hash.
- **How to start:** Add the header as an experiment that changes the chunker version, and compare it on the public eval set. See also the F07 experiments item.

### Late chunking, multi-vector indexes, and binary quantization

- **What:** Late chunking, multi-vector or ColBERT-style indexes, and binary quantization with rescoring.
- **Why:** v1 is one `halfvec(1024)` index plus BM25. These add index types before that index is measured.
- **Depends on:** Schema v1, and an evaluation comparison before any of them becomes the default.
- **How to start:** Add a new embedding set or index. Leave the v1 chunk hash unchanged until a measured comparison says to switch.

### Twin detection of one work in two media

- **What:** Detect the same work published once as an article and once as a video.
- **Why:** Whether it changes answers is an evaluation question.
- **Depends on:** The evaluation runner (F07).
- **How to start:** Measure it on the public set first. Share one detector with the F02 twin-detection item.

### Multilingual tokenizers beyond English stemming

- **What:** BM25 tokenizers for languages other than English.
- **Why:** The corpus is treated as English-dominant. The embedding model is already multilingual.
- **Depends on:** A non-English corpus and the ParadeDB analyzer for that language.
- **How to start:** Add a per-language analyzer beside the English stemming tokenizer. Leave English as the default.

### Public hosting, TLS, and container publishing beyond GHCR tags

- **What:** A public deployment with TLS, and container publishing beyond version tags on GHCR.
- **Why:** v1 runs on one machine. Image tags on GHCR belong to the release workflow.
- **Depends on:** The release workflow, a domain, and an operator decision to host.
- **How to start:** Treat this and the F05 public-hosting item as one change. The local listen address stays on loopback.

## F02 — Retrieval and MCP

### MCP OAuth and consumer connectors

- **What:** Protected Resource Metadata, client registration, and consumer AI connectors for MCP.
- **Why:** v1 authenticates MCP with a bearer token. Public client registration waits for public hosting.
- **Depends on:** Public hosting and the auth server.
- **How to start:** Implement this once, together with the F05 MCP OAuth item. Keep the bearer middleware until that work replaces it.

### MCP Apps

- **What:** Rendered citation cards inside AI clients.
- **Why:** v1 tools return structured JSON and the same JSON as text.
- **Depends on:** The MCP tool results and a client that can render them.
- **How to start:** Add a presentation of the existing citation fields. Leave the tool names as they are.

### Tuned convex fusion

- **What:** Learned weights that merge BM25 and vector ranks, in place of reciprocal rank fusion.
- **Why:** Reciprocal rank fusion with k = 60 is the v1 rule. Tuning needs labelled data.
- **Depends on:** The evaluation runner (F07).
- **How to start:** Keep reciprocal rank fusion as the default. Fit weights on the public set and add a config switch only if the public report prefers it.

### Late-interaction reranking and graph retrieval

- **What:** ColBERT-style reranking, and graph retrieval such as GraphRAG or HippoRAG.
- **Why:** These are candidates only if evaluation shows multi-hop or temporal gaps.
- **Depends on:** An evaluation report that shows those gaps.
- **How to start:** Leave them out of the retrieval tasks. Reopen the question from that report.

### Twin detection across content kinds

- **What:** The same twin detection as the F01 item, applied while retrieving.
- **Why:** The measurement comes first.
- **Depends on:** The F01 twin-detection measurement.
- **How to start:** Use one detector. Apply it as a retrieval cluster or filter after the public-set measurement.

## F03 — Chat and web UI

### OpenAI-compatible chat completions facade

- **What:** An HTTP facade that lets another app call Tributary as a chat model.
- **Why:** v1 clients are the web app and MCP.
- **Depends on:** The quick-chat engine and its citation check.
- **How to start:** Add a route that calls the existing engine. The citation check still runs.

### Conversation sharing and transcript export

- **What:** Share a conversation, or export its transcript.
- **Why:** The v1 path ends at the cited answer on screen.
- **Depends on:** Conversation persistence. Sharing also needs an access decision.
- **How to start:** Export the messages and citations the owner can already read.

### Answer caching and prompt-cache tuning

- **What:** Cache answers, and tune provider prompt caches.
- **Why:** Citation checks and usage capture come first. Cached-token counts are already recorded when a provider reports them.
- **Depends on:** The model layer's usage fields.
- **How to start:** Measure repeated questions before adding a cache. A corpus change invalidates cached answers.

### Multilingual interface

- **What:** Translate the web app chrome.
- **Why:** Answers already follow the language of the question. v1 chrome is one language.
- **Depends on:** The web app.
- **How to start:** Translate the interface strings. Leave the answer-language behaviour as it is.

## F05 — Accounts and quotas

### MCP OAuth for consumer AI clients

- **What:** Protected Resource Metadata and client registration through the auth server, for consumer MCP clients.
- **Why:** v1 machine clients use client-credentials tokens.
- **Depends on:** Public hosting and the auth server.
- **How to start:** Build the same feature as the F02 MCP OAuth item. Do not add a second token path.

### Public hosting of Tributary and the auth server

- **What:** Run Tributary and the auth server on a public network.
- **Why:** v1 is local.
- **Depends on:** A domain, TLS, and an operator decision to host.
- **How to start:** Plan it with the F01 hosting item. The local default stays on loopback.

### Per-person monthly budgets in currency

- **What:** A monthly money budget for each person.
- **Why:** v1 limits are daily counts plus one instance-wide monthly cap.
- **Depends on:** The usage ledger and the price table.
- **How to start:** Add the per-person monthly check beside the existing cap. Keep the daily counts.

## F06 — Research mode

### Typed concept graph

- **What:** A curated graph of relations such as contradicts, mediates, and transforms into, with time periods and split senses of a term.
- **Why:** v1 stores a concept skeleton on each job. It is not a curated graph.
- **Depends on:** Research jobs and a way for a person to curate relations.
- **How to start:** Extend the stored skeleton after a curation workflow exists. Report writing does not wait for it.

### Timeline tool and timeline views

- **What:** A tool and views that place events on a timeline.
- **Why:** v1 can ask for a timeline in prose through a method document. A dedicated view is extra.
- **Depends on:** Research harvest and the report UI.
- **How to start:** Add a view over dated evidence the report already cites.

### Cross-tradition comparison as a built-in feature

- **What:** Comparison across traditions as a product feature.
- **Why:** v1 ships neutral method documents, including a compare-sources example.
- **Depends on:** Method documents.
- **How to start:** Add or revise a method document. Promote it to a built-in feature only if the public eval set requires it.

### Report sharing

- **What:** Let someone other than the owner read a research report.
- **Why:** v1 export is Markdown, a print page, and EPUB for the owner.
- **Depends on:** Report export and accounts.
- **How to start:** Reuse an export the owner can already download. Sharing needs an access decision.

## F07 — Evaluation

### Scheduled regression runs

- **What:** Run the public eval set on a schedule.
- **Why:** v1 runs are manual and stop at a cost cap. Pull-request CI does not call a paid API.
- **Depends on:** The eval runner and an explicit cost cap.
- **How to start:** Use a workflow that a person starts, with a max cost. Leave it off the pull-request CI workflow.

### Contextual-header and fusion-tuning experiments

- **What:** The evaluation sweeps for the F01 contextual-header item and the F02 fusion item.
- **Why:** The runner has to exist before those sweeps are worth running.
- **Depends on:** The eval runner, the chunker default, and the fusion default.
- **How to start:** Run them as sweeps on the public set. Change a default only when the public report says so.
```

### Tests to add

None. This task does not change product behaviour. Do not add a Go test. Proof is `make docs`, actionlint, the future-item count, the private-term scan, and `make verify`.

### Commit subjects

1. `F01 T04 S1 Record the docs site plan.`
2. `F01 T04 S2 Add the Starlight docs project.`
3. `F01 T04 S3 Record the docs link format.`
4. `F01 T04 S4 Add the docs site pages.`
5. `F01 T04 S5 Add decision records from the intents.`
6. `F01 T04 S6 Add the Pages workflow and docs updates.`
7. `F01 T04 S7 Add the deferred work list.`
8. `F01 T04 S8 Link the docs site from the README.`

S1 and S2 are already committed. The next commit is S3. Do not reuse an S id.

### Verify commands

- `make verify`
- `rm -rf docs/node_modules docs/dist docs/.astro && make docs`
- the link check below, after `make docs`
- `tmp/actionlint-bin/actionlint .github/workflows/docs.yml .github/workflows/ci.yml` after `go install github.com/rhysd/actionlint/cmd/actionlint@v1.7.12` into that `GOBIN`
- `scripts/check-private-terms.sh --all`

Link check. Run it from the repo root after `make docs`. Exit 1 is the failure step 2 must see before editing hrefs. After the edit, the same script prints `links ok`. Do not change it to allow an href that starts with `/` and does not start with `/tributary`.

```bash
python3 - <<'PY'
import pathlib, re, sys
root = pathlib.Path("docs/dist")
bad = []
for path in root.rglob("*.html"):
    text = path.read_text(errors="replace")
    for match in re.finditer(r'(?:href|src)="([^"]*)"', text):
        ref = match.group(1)
        if ref.startswith("#") or ref.startswith("https://") or ref.startswith("http://"):
            continue
        if ref == "/tributary" or ref.startswith("/tributary/"):
            if "/tributary/tributary" in ref:
                bad.append(f"{path}: double base {ref}")
            continue
        bad.append(f"{path}: {ref}")
if bad:
    print("\n".join(bad[:80]))
    print("link check failed", len(bad))
    sys.exit(1)
print("links ok")
PY
```

Future-item count:

```bash
python3 - <<'PY'
import pathlib, re
text = pathlib.Path("FUTURE.md").read_text()
heads = re.findall(r"^### ", text, re.M)
assert len(heads) == 23, len(heads)
for label in ("What", "Why", "Depends on", "How to start"):
    assert text.count(f"**{label}:**") == 23, (label, text.count(f"**{label}:**"))
print("future ok", len(heads))
PY
```

### Risks / pitfalls

- Starlight adds `base` to the sidebar, pagination, canonical URL, and assets. It does not add `base` to Markdown body links. A root-relative href such as `/getting-started/` is served from the host root and 404s on project Pages. The broken-link line does not catch it. The link check does.
- Do not prefix sidebar `slug` or `link` values. `link: '/'` is correct. Prefixing it would emit `/tributary/tributary/`.
- `astro@7.4.14` is quarantined by Yarn 4.18.0. Stay on 7.4.13. A quarantine error on another pin means stop, not a version float.
- `yarn install` prints `YN0086` about transitive peers. Exit 0 is success. Do not add prettier or `@astrojs/markdown-remark` to clear it.
- Starlight prints a warning that the `i18n` collection is empty and that entry `docs → 404` was not found. Those are expected. A `broken link` line is not.
- `make docs` runs `yarn install --immutable`. The lockfile committed in S2 must be the one `yarn install` wrote. A later edit to `package.json` requires a fresh `yarn install` in the same commit.
- With `base: '/tributary'`, `astro dev` serves the site at `http://127.0.0.1:4321/tributary/`. A request to `http://127.0.0.1:4321/` misses it.
- Built HTML is `docs/dist/<path>/index.html`, not `docs/dist/tributary/...`. The Pages artifact path is `docs/dist`.
- Job `permissions` replace workflow permissions. The deploy job repeats `contents: read`.
- SHA comments stay on the same line as `uses`.
- actionlint may say shellcheck is absent. Exit 0 is enough. If it cannot fetch action metadata, confirm this list and do not retag a SHA: `on` is `pull_request`, `push` to `main`, and `workflow_dispatch`; workflow permissions are only `contents: read`; the build job also has `actions: write`; the deploy job has `contents: read`, `pages: write`, and `id-token: write`; every `uses` is a 40-character SHA with a same-line tag comment; upload and deploy run only when `github.ref == 'refs/heads/main'`; the Node version is `"24"`; the build command is `make docs`; the artifact path is `docs/dist`.
- Enabling Pages (source "GitHub Actions") is a human step. The deploy job can fail until that is done. The pull-request build does not need it.
- Do not stage `.cursor/skills/audit-rules/SKILL.md` or `.cursor/skills/build-entire-feature/SKILL.md`.

### Pause points

- none

### Out of scope

- A remark or rehype plugin that rewrites links, and any new docs dependency
- Buying `tributary.sh`, DNS, a CNAME file, and setting the GitHub Pages source or custom domain
- `web/`, the web Dependabot directory, and any page whose body is owned by a later task
- `release.yml`, the ParadeDB service container, and product Go code
- Editing the Makefile, `ci.yml` job list, or T01–T03 decision text
- A live `yarn dev` click-through in a browser (the built HTML is the check)

### Execute model recommendation

- medium/small — versions, paths, workflow YAML, page bodies, ADR bodies, and `FUTURE.md` are copied from this plan. Internal docs hrefs in those bodies already include `/tributary/`. The link check is copied from this plan. The toolchain pins were built once while planning.

## Test Plan

- Proven on its own: `make docs` from a clean state (`rm -rf docs/node_modules docs/dist` first) builds with no broken-link warnings; `yarn dev` in `docs/` renders the sidebar; `docs.yml` checked with `actionlint` if installed, else a recorded YAML review.
- Cross-check FUTURE.md against every intent's Deferred section (count items).
- `scripts/check-private-terms.sh --all` passes.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it), `make docs`
- Behavior changes: none (docs and workflow only).

## Acceptance Criteria

- [x] `make docs` builds the site from a clean install with `yarn install --immutable`
- [x] Built HTML links to this site include `/tributary/` (the link check prints `links ok`)
- [x] The site has the F01 D18 pages in the sidebar, and the roadmap links `FUTURE.md`
- [x] One ADR per decision group, each linking its intent file; private-term scan passes over `docs/`
- [x] `docs.yml` builds on pull request and deploys to Pages from `main` (`actionlint` or recorded review)
- [x] `FUTURE.md` lists every Deferred item from F01–F07 with what / why / depends on / how to start
- [x] README links the docs site, `make docs`, and the Dependencies & docs table (docs.mdc 6)
- [x] Tests added or updated for new behavior (none: no behavior change; proof is `make docs`, the link check, actionlint, the future count, and the private-term scan)
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `Fnn Tnn Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

*(Filled by `/task-2-execute`; re-confirmed by `/task-3-complete`)*

- S2 install: Yarn 4.18.0 refused to install because a stray `package.json`/`yarn.lock` in the user's home directory claimed `docs/` as a workspace. Following Yarn's message, an empty `docs/yarn.lock` was created first; `yarn install` then wrote it (exit 0, `YN0086` peer notice only). The home-directory files were not touched.
- S2 ignore: the root `.gitignore` entry `.yarn/*` is anchored to the repository root, so `docs/.yarn/install-state.gz` showed as untracked. The Yarn entries now use `**/.yarn/*` and the matching `!**/.yarn/...` exceptions.
- S2 build: `rm -rf docs/node_modules docs/dist docs/.astro && make docs` exit 0; no `broken link` line; only the expected `i18n` and `docs → 404` warnings; `docs/dist/index.html` contains `https://commoddity.github.io/tributary/` and `/tributary/_astro/`; no `docs/package-lock.json`.
- S3 (not committed): every step 3 file was written as the plan says. `make docs` exit 0, no `broken link` line, the three dist pages exist, 13 `Status: planned` stubs, `base: '/tributary'` present, no `tributary.sh` in the config. **Blocker:** in the built HTML, sidebar links get the base (`/tributary/getting-started/`), but Markdown body links do not. `docs/dist/index.html` has `href="/getting-started/"`, `/architecture/`, `/roadmap/`. `docs/dist/getting-started/index.html` has `href="/reference/configuration/"`. On project Pages these 404. The plan invariant "Internal links in Markdown are root-relative ... Starlight prefixes the base. Do not prefix links with `/tributary`" is false for Astro 7.4.13 / Starlight 0.43.2. The ADR catalog in step 4 uses the same link form, and the build does not catch it. Choosing the link format (hardcoded `/tributary/` prefix, relative links, or a remark/rehype base plugin) binds every later docs task, so it goes back to `/task-1-plan`.

- S4 red: before the href edit, `make docs` exit 0 and the link check exit 1 with 5 hits: `docs/dist/index.html` `/getting-started/`, `/architecture/`, `/roadmap/`; `/reference/configuration/` in `getting-started/index.html` and `reference/cli/index.html`.
- S4 green: after prefixing those hrefs with `/tributary`, `make docs` exit 0 with no `broken link` line; link check `links ok`; `docs/dist/index.html` has `href="/tributary/getting-started/"` and no `href="/getting-started/"`; `getting-started/index.html` has `href="/tributary/reference/configuration/"` and no unprefixed form; 13 `Status: planned` stubs; config has `base: '/tributary'` and no `tributary.sh`.
- S5: the 25 record bodies and the index were extracted verbatim from the ADR catalog above. `find docs/src/content/docs/decisions -name '*.md' | wc -l` is 26; every record has `## Context`, `## Decision`, `## Consequences`, and an `Intent:` line. `make docs` exit 0, no `broken link` line; link check `links ok`; `docs/dist/decisions/index.html` contains `href="/tributary/decisions/0001-repository/"`.
- S6: `docs.yml` and the Dependabot block copied from step 4. actionlint v1.7.12 (installed into gitignored `tmp/actionlint-bin`) on `docs.yml` and `ci.yml`: exit 0, no output. The forbidden-pattern grep prints nothing. Build job permissions `contents: read` + `actions: write`; deploy job `contents: read` + `pages: write` + `id-token: write`. One `directory: "/docs"` line, no `/web`. `make docs` exit 0; link check `links ok`.
- S7: `FUTURE.md` copied from the Deferred list. Count script `future ok 23`; the intents' Deferred sections list 5 + 5 + 4 + 3 + 4 + 2 = 23 items, one heading each. `scripts/check-private-terms.sh --all` exit 0 (clean). `make docs` exit 0; link check `links ok`.

- S8 (final, from a clean `docs/node_modules`, `docs/dist`, `docs/.astro`): `make docs` exit 0, no `broken link` line, only the expected `i18n` and `docs → 404` warnings, no `docs/package-lock.json`; link check `links ok`; built `index.html` sidebar has Overview, Getting started, Architecture, Self-hosting, Concepts, Reference, Evaluation, Decisions (25 record links), Roadmap; `roadmap/index.html` links `FUTURE.md`. actionlint v1.7.12 exit 0. Future count `future ok 23`. `make verify` exit 0. `scripts/check-private-terms.sh --all` exit 0. README contains `https://commoddity.github.io/tributary/`, `make docs`, and `#-dependencies--docs`. A live `yarn dev` browser click-through was not run (out of scope; the built HTML is the check).
- Review: no blocking findings. Two nits left as planned: the build job's `actions: write` (the plan grants it for `upload-pages-artifact` v5.0.0) and no `paths:` filter on `docs.yml` (the plan builds on every pull request).
- Close-out (2026-12-02): tooling present (`Makefile` `verify`, `lefthook.yml`, `.golangci.yml`). `make verify` exit 0 (golangci-lint 0 issues, `go test ./...` ok, `go build ./...`) before S9 and before S10. `rm -rf docs/node_modules docs/dist docs/.astro && make docs` exit 0, no `broken link` line; link check `links ok` (re-run after the two page fixes below). `scripts/check-private-terms.sh --all` clean.
- Docs check: `reference/cli.md` said `eval` exits 1 as not implemented; the code treats `eval` as an unknown command (exit 2, confirmed with `go run ./cmd/tributary eval`). `getting-started.md` said `/readyz` is 503 "until a database is configured"; the code returns 503 even with `TRIBUTARY_DB__URL` set. Both sentences corrected. `FUTURE.md` and README state no fact this task changed.
- Definition of done: all items checked. Security: not applicable (no untrusted input, auth, or secrets; workflow uses `GITHUB_TOKEN` only with least-privilege job permissions). Observability: Nothing to observe, because the task adds a static docs site and a workflow, not a server path.

## Files Modified

*(Filled by `/task-2-execute`)*

- `docs/astro.config.mjs` (full sidebar plus the Decisions group)
- `docs/src/content/docs/index.md`, `getting-started.md`, `architecture.md`, `evaluation.md`, `roadmap.md`
- `docs/src/content/docs/self-hosting/` (2 pages), `concepts/` (3 pages), `reference/` (9 pages)
- `docs/src/content/docs/decisions/` (index plus 25 records)
- `.github/workflows/docs.yml`, `.github/dependabot.yml`
- `FUTURE.md`, `README.md`
- `.cursor/rules/decisions.mdc` (S3), `planning/phases/T04-docs-skeleton.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F01 T04 S1 Record the docs site plan. | ef390e2 |
| S2 | F01 T04 S2 Add the Starlight docs project. | bf99a16 |
| S3 | F01 T04 S3 Record the docs link format. | c44c4cc |
| S4 | F01 T04 S4 Add the docs site pages. | a9b71b5 |
| S5 | F01 T04 S5 Add decision records from the intents. | c47d3cb |
| S6 | F01 T04 S6 Add the Pages workflow and docs updates. | ecfd7a6 |
| S7 | F01 T04 S7 Add the deferred work list. | fe90ddf |
| S8 | F01 T04 S8 Link the docs site from the README. | 8f9a8cc |
| S9 | F01 T04 S9 Require docs to match the code. | 33d6138 |
| S10 | F01 T04 S10 Record close-out for the docs site skeleton. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

```bash
corepack enable
make docs                                # exit 0, no "broken link" line
cd docs && yarn preview                  # serves the built site
```

Open <http://localhost:4321/tributary/>. Success: the sidebar shows Overview, Getting started, Architecture, Self-hosting, Concepts, Reference, Evaluation, Decisions (25 records), and Roadmap; the overview links open pages under `/tributary/` (no 404); search finds "reciprocal rank fusion"; Roadmap links `FUTURE.md`. The live Pages URL <https://commoddity.github.io/tributary/> works only after this branch reaches `main` and the repository Pages source is set to GitHub Actions.

## Learnings

- Starlight adds `base` to sidebar, assets, and canonical URLs, not to Markdown body links; the build reports no broken link. Encoded as "Base missing from Markdown body links" in `.cursor/rules/astro.mdc`.
- `.cursor/rules/ci.mdc` Dependabot line corrected to `directory: "/docs"` until `web/` exists, matching the "Dependabot ecosystems" decision.

## Reality notes

Recorded by `/task-1-plan` on 2026-12-01. Branch `T04-docs-skeleton` was opened from `T03-ci-pipeline` at `724297b`. `main` is still `71de5eb`. `docs/` and `web/` do not exist. The Makefile `docs` target already runs `yarn install --immutable && yarn build` when `docs/package.json` exists, and it prints a skip message until then. `.gitignore` already covers `node_modules/`, `.yarn/*`, `.astro/`, and `docs/dist/`. Dependabot has `gomod` and `github-actions` only. T03's close-out said the GitHub remote exists; `origin` is `git@github.com:commoddity/tributary.git`.

A throwaway Yarn 4.18.0 install showed `astro@7.4.14` (published 2026-12-01) is quarantined. `astro@7.4.13`, `@astrojs/starlight@0.43.2`, `@astrojs/check@0.9.12`, and `typescript@6.0.3` install and `yarn build` exits 0. The build warns about an empty `i18n` collection and a missing `docs → 404` entry. Those warnings are expected. The built canonical URL was `https://commoddity.github.io/tributary/`.

Docs opened 2026-12-01: Starlight manual setup, configuration, and frontmatter; Astro configuration reference and GitHub Pages guide; Yarn corepack; Dependabot configuration options; GitHub Pages custom workflows and the static starter; `upload-pages-artifact` v5.0.0 and `upload-artifact` v7.0.0. Action SHAs were resolved through the GitHub commits API. `withastro/action` appears in the Astro guide and is not used.

Recorded by `/task-1-plan` on 2026-12-02. S1 and S2 are committed. The page files from the first execute are uncommitted and stay. Starlight 0.43.2 does not prefix Markdown body links with `base`. The binding choice is source hrefs of the form `/tributary/<slug>/`, recorded in `.cursor/rules/decisions.mdc` as "Docs Markdown link format". Docs opened 2026-12-02: Astro GitHub Pages guide, Astro configuration reference (`base`), Starlight authoring content, Starlight discussion 1763. The next execute commit is S3.
