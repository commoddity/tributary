# v0-beta Phase Index

**Product**: Tributary
**Stage**: v0-beta (active, per `planning/ACTIVE`)
**Features**: F01–F07
**Slice shape**: per-feature slice shapes in the Features table below
**Method**: `/grill-me` (confirms the intent) → `/setup-tasks` (appends stubs and assigns `Tnn` in feature order) → `/task-1-plan` → `/task-2-execute` → `/task-3-complete`, or `/build-entire-feature Fnn` for all of a feature's tasks
**Rule**: Only one task `InProgress` unless the human approves more.
**INDEX Status**: use `✅` when complete (never the word `Done` in this column).
**Commit subject**: `V0B F01 T01 S1 Add the admin invite walkthrough.`
Machine check: `^V0B F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\\.$` (v1 uses `V1` in place of `V0B`; MVP history uses `Fnn Tnn Sn` and lives in `planning/completed/mvp/`)
**Branch**: `v0b-F01-T01-<slug>` (stage, feature, task, slug; see `task-1-plan`)

## Numbering rule

Task numbers are stage-global and feature-aligned in feature order: F01 starts at `T01`; each later feature starts at the previous feature's final `Tnn` + 1. `/setup-tasks` assigns `Tnn` when a feature is set up; a moved stub awaiting numbering has a slug-only filename in its feature folder and no INDEX task row until then.

## Features

| Feature | Name | Slice shape | Confirmed intent | Tasks |
| ------- | ---- | ----------- | ---------------- | ----- |
| F01 | Auth: users created by an admin | vertical user paths (admin invites → invitee signs in; admin sets per-user key → metered call) | [`v0-beta/intents/F01.md`](../intents/F01.md) (Confirmed) | T01–T07 |
| F02 | Release pipeline and published container images | horizontal layers (PR-title gate and versioning → image builds and publish → release proof and self-hosting docs) | [`v0-beta/intents/F02.md`](../intents/F02.md) (Confirmed) | T08–T10 |
| F03 | Home-server corpus database and local Compose stack | vertical user paths (home Compose up → real corpus ingest → query/research/clarify proof) | [`v0-beta/intents/F03.md`](../intents/F03.md) (Confirmed) | T11–T13 |
| F04 | Docs site | horizontal layers (track structure → diagrams/F15 → learnings curation → additions and runbooks → proof) | [`v0-beta/intents/F04.md`](../intents/F04.md) (Confirmed) | T14–T27 |
| F05 | North Star research quality | vertical user paths (run methods → review report → approve finding → fix with test) | [`v0-beta/intents/F05.md`](../intents/F05.md) (Confirmed) | T28–T36 |
| F06 | Peer-grade research quality | vertical user paths (peer asks → report runs → peer grades → agreement published) | [`v0-beta/intents/F06.md`](../intents/F06.md) (Confirmed) | T37–T41 |
| F07 | Public VPS deployment | horizontal layers (public TLS host → persistent sessions → reverse tunnel → home ingest and backup/verify → proof on the VPS) | [`v0-beta/intents/F07.md`](../intents/F07.md) (Confirmed) | T42–T47 |

## Tasks

| ID | Feature | Title | Status | Depends-on | Next | Layer | Notes |
| -- | ------- | ----- | ------ | ---------- | ---- | ----- | ----- |
| T01 | F01 | [Refuse public sign-up at startup](./F01/T01-refuse-public-signup.md) | ✅ | — | T02 | L3 | Startup guard on the configured auth connection; local seed disables sign-up |
| T02 | F01 | [Store encrypted per-user provider keys](./F01/T02-user-provider-key-store.md) | ✅ | T01 | T03 | L3 | `user_provider_keys` table, AES-256-GCM, env encryption secret |
| T03 | F01 | [Admin endpoints and view for user provider keys](./F01/T03-admin-key-capture.md) | ✅ | T02 | T04 | L7 | Invite key, `PUT /v1/admin/users/{id}/key`, metadata in admin view and OpenAPI |
| T04 | F01 | [Execute metered generation with the subject's DeepSeek key](./F01/T04-per-subject-deepseek-execution.md) | ✅ | T03 | T05 | L5 | Dynamic chain key resolution; no instance DeepSeek fallback |
| T05 | F01 | [Estimate usage reservations from assembled prompts](./F01/T05-prompt-sized-reservations.md) | ✅ | T04 | T06 | L4 | Clarify reserves from the assembled prompt before opening SSE |
| T06 | F01 | [Enforce monthly cap per subject](./F01/T06-per-subject-monthly-cap.md) | ✅ | T05 | T07 | L4 | Per-subject sums in ledger, research creation and admin spend |
| T07 | F01 | [F01 proof](./F01/T07-f01-proof.md) | ✅ | T06 | T08 | L8 | Manual ZeroAuthy walkthrough, auth hardening, docs |
| T08 | F02 | [Versioned releases and PR title gating](./F02/T08-versioned-releases.md) | ✅ | T07 | T09 | L6 | PR-title job in `ci.yml`; pinned semantic-release config; `release.yml` version job; squash prerequisites |
| T09 | F02 | [Multi-arch images, binaries, and release digests](./F02/T09-images-binaries-digests.md) | ✅ | T08 | T10 | L6 | CLI Dockerfile, GoReleaser binaries, GHCR tags/attestations, digest block, Dependabot docker dirs |
| T10 | F02 | [F02 proof and self-hosting release guide](./F02/T10-f02-proof.md) | ✅ | T09 | T11 | L8 | Real release proof; sanitized self-hosting release guide; first-run migrate docs |
| T11 | F03 | [Home-server Compose project and stack config](./F03/T11-home-compose-stack.md) | ✅ | T07 | T12 | L4 | Namespaced `tributary-*` stack, `tributary-prod-db`, proxy network, digests |
| T12 | F03 | [Ingest the real corpus into the home database](./F03/T12-real-corpus-ingest.md) | InProgress | T11 | T13 | L5 | `tributary-cli` ingest, DeepInfra Qwen3-8B, confirmed cost cap |
| T13 | F03 | [F03 proof](./F03/T13-f03-proof.md) | Pending | T12 | T14 | L8 | Query, research report, clarification on the real corpus |
| T14 | F04 | [Reorganize the docs site into three audience tracks](./F04/T14-docs-audience-tracks.md) | Pending | T13 | T15 | L6 | Three tracks; Reference and Decisions under Technical |
| T15 | F04 | [Pin the Archify renderer](./F04/T15-pin-archify.md) | Pending | T14 | T16 | L6 | Moved from old F15 T81; Archify v3.3.5 in a gitignored cache |
| T16 | F04 | [Publish the runtime architecture diagram](./F04/T16-architecture-diagram.md) | Pending | T15 | T17 | L7 | Moved from old F15 T82; Architecture page iframe |
| T17 | F04 | [Publish the research lifecycle diagram](./F04/T17-research-lifecycle-diagram.md) | Pending | T16 | T18 | L7 | Moved from old F15 T83; replaces Mermaid state diagram |
| T18 | F04 | [Check the schema diagram against the migrations](./F04/T18-schema-erd-check.md) | Pending | T17 | T19 | L3 | Moved from old F15 T84; `make erd-check` structural check |
| T19 | F04 | [Refresh diagrams at feature close-out](./F04/T19-diagram-closeout.md) | Pending | T18 | T20 | L1 | Moved from old F15 T85; close-out hook rules |
| T20 | F04 | [Curate the MVP learnings into the Education track](./F04/T20-education-curriculum.md) | Pending | T19 | T21 | L6 | Ordered reading sequence and omissions list |
| T21 | F04 | [Rewrite the landing page](./F04/T21-landing-page.md) | Pending | T20 | T22 | L7 | Value proposition and three entry points |
| T22 | F04 | [Publish the plain-language "How it works" tour](./F04/T22-how-it-works-tour.md) | Pending | T21 | T23 | L7 | Non-technical product tour |
| T23 | F04 | [Publish a shared glossary](./F04/T23-shared-glossary.md) | Pending | T22 | T24 | L7 | Shared definitions linked from every track |
| T24 | F04 | [Publish annotated screenshots](./F04/T24-annotated-screenshots.md) | Pending | T23 | T25 | L7 | Chat, citations, source pane, report, admin screen |
| T25 | F04 | [Publish the beta-tester feedback page](./F04/T25-beta-feedback-page.md) | Pending | T24 | T26 | L7 | Feedback channel and template |
| T26 | F04 | [Split the self-hosting runbook into local-dev and deploy paths](./F04/T26-self-hosting-runbook.md) | Pending | T25 | T27 | L7 | Local-dev and home/public deploy paths |
| T27 | F04 | [F04 proof](./F04/T27-f04-proof.md) | Pending | T26 | T28 | L8 | Moved from old F15 T86 plus the docs-site proof |
| T28 | F05 | [Measure eval cost as a bill](./F05/T28-eval-cost-bill.md) | Pending | T27 | T29 | L3 | Real spend, not a bound |
| T29 | F05 | [Run scheduled regression passes a person starts with a cap](./F05/T29-eval-regression-passes.md) | Pending | T28 | T30 | L6 | On-demand regression with an explicit cap |
| T30 | F05 | [Isolate the sense-accuracy construct](./F05/T30-sense-accuracy-construct.md) | Pending | T29 | T31 | L3 | Sense accuracy measures sense only |
| T31 | F05 | [Produce public-set results locally with a gold-document warning](./F05/T31-public-set-local-warning.md) | Pending | T30 | T32 | L3 | Absent gold warns rather than zeroes |
| T32 | F05 | [Reach the `work_absent` question path](./F05/T32-work-absent-path.md) | Pending | T31 | T33 | L3 | Scored on honesty behaviour |
| T33 | F05 | [Add the clarification eval arm](./F05/T33-clarification-eval-arm.md) | Pending | T32 | T34 | L7 | Grounded short answers in the eval runner |
| T34 | F05 | [Create the research-quality skill and report template](./F05/T34-research-quality-skill.md) | Pending | T33 | T35 | L6 | Three methods, review report, human approval gate |
| T35 | F05 | [Add the beta-tester feedback intake template](./F05/T35-beta-feedback-intake.md) | Pending | T34 | T36 | L6 | Free-form tester reports map to the finding list |
| T36 | F05 | [F05 proof](./F05/T36-f05-proof.md) | Pending | T35 | T37 | L8 | Full pass with cap; one approved finding fixed with a test |
| T37 | F06 | [Peer question intake](./F06/T37-peer-question-intake.md) | Pending | T36 | T38 | L4 | Moved from old F17 T90; peer's wording and author |
| T38 | F06 | [Unanchored grading](./F06/T38-unanchored-grading.md) | Pending | T37 | T39 | L7 | Moved from old F17 T91; grade before verdict visible |
| T39 | F06 | [Record report-preference pairs separately](./F06/T39-preference-pairs.md) | Pending | T38 | T40 | L7 | Preferences never pooled with rubric grades |
| T40 | F06 | [Publish human-versus-judge agreement and inspect disagreements](./F06/T40-agreement-and-disagreements.md) | Pending | T39 | T41 | L7 | `CohenKappa`, calibrated docs page, rubric version |
| T41 | F06 | [F06 proof](./F06/T41-f06-proof.md) | Pending | T40 | T42 | L8 | Moved from old F17 T92; 30 human grades, calibrated agreement |
| T42 | F07 | [Deploy the VPS TLS host](./F07/T42-vps-tls-host.md) | Pending | T41 | T43 | L6 | Ingress nginx, HTTPS, env-file secrets |
| T43 | F07 | [Persist sessions in Postgres](./F07/T43-postgres-sessions.md) | Pending | T42 | T44 | L4 | Opaque cookie; refresh-token-at-rest decision recorded |
| T44 | F07 | [Run the reverse SSH tunnel as a Compose sidecar](./F07/T44-reverse-tunnel-sidecar.md) | Pending | T43 | T45 | L5 | Profile `tunnel`, restart, health check |
| T45 | F07 | [Run the scheduled ingest on the home backend only](./F07/T45-home-scheduled-ingest.md) | Pending | T44 | T46 | L6 | Home-only schedule; `tributary serve` stays no-fetch |
| T46 | F07 | [Back up and non-destructively verify the home database](./F07/T46-db-backup-verify.md) | Pending | T45 | T47 | L6 | Daily pg_dump, 7 daily + 4 weekly, throwaway restore verify |
| T47 | F07 | [F07 proof on the VPS](./F07/T47-f07-proof.md) | Pending | T46 | — | L8 | HTTPS sign-in, corpus calls over tunnel, restart, restore |

No moved stubs remain awaiting numbering.

Top-priority new F05 stubs awaiting stage numbering:
`phases/F05/stop-rewrite-loop.md` and `phases/F05/stop-empty-news-scope.md`
(run `/setup-tasks F05` to number them before F05 execution).

## How to work

1. `/grill-me` confirms the feature intent (or edit it after the round).
2. `/setup-tasks Fnn` appends `phases/Fnn/Tnn-slug.md` stubs and INDEX rows, assigning `Tnn` in feature order.
3. `/task-1-plan Tnn` opens branch `v0b-Fnn-Tnn-slug`.
4. `/task-2-execute Tnn` commits local subjects `V0B Fnn Tnn S1`, `S2`, … on that branch. No push.
5. `/task-3-complete Tnn` → lint and tests green, close-out commit, manual test; pushes only the feature proof branch (manual) or leaves push to `/build-entire-feature` in autonomous mode. `/build-entire-feature Fnn` opens a pull request into `main` when the feature is done. The next feature starts only after that pull request is merged.

Confirmed intents: `planning/v0-beta/intents/F01.md` … `F07.md` (all Confirmed 2026-12-16).

```
