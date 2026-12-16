# v0-beta Phase Index

**Product**: Tributary
**Stage**: v0-beta (active, per `planning/ACTIVE`)
**Features**: F01–F06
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
| F02 | Home-server corpus database and local Compose stack | vertical user paths (home Compose up → real corpus ingest → query/research/clarify proof) | [`v0-beta/intents/F02.md`](../intents/F02.md) (Confirmed) | T08–T10 |
| F03 | Docs site | horizontal layers (track structure → diagrams/F15 → learnings curation → additions and runbooks → proof) | [`v0-beta/intents/F03.md`](../intents/F03.md) (Confirmed) | T11–T24 |
| F04 | North Star research quality | vertical user paths (run methods → review report → approve finding → fix with test) | [`v0-beta/intents/F04.md`](../intents/F04.md) (Confirmed) | T25–T33 |
| F05 | Peer-grade research quality | vertical user paths (peer asks → report runs → peer grades → agreement published) | [`v0-beta/intents/F05.md`](../intents/F05.md) (Confirmed) | T34–T38 |
| F06 | Public VPS deployment | horizontal layers (public TLS host → persistent sessions → reverse tunnel → image publishing → home ingest and backup/verify → proof on the VPS) | [`v0-beta/intents/F06.md`](../intents/F06.md) (Confirmed) | T39–T45 |

## Tasks

| ID | Feature | Title | Status | Depends-on | Next | Layer | Notes |
| -- | ------- | ----- | ------ | ---------- | ---- | ----- | ----- |
| T01 | F01 | [Refuse public sign-up at startup](./F01/T01-refuse-public-signup.md) | InProgress | — | T02 | L3 | Startup guard on the configured auth connection; local seed disables sign-up |
| T02 | F01 | [Store encrypted per-user provider keys](./F01/T02-user-provider-key-store.md) | Pending | T01 | T03 | L3 | `user_provider_keys` table, AES-256-GCM, env encryption secret |
| T03 | F01 | [Admin endpoints and view for user provider keys](./F01/T03-admin-key-capture.md) | Pending | T02 | T04 | L7 | Invite key, `PUT /v1/admin/users/{id}/key`, metadata in admin view and OpenAPI |
| T04 | F01 | [Execute metered generation with the subject's DeepSeek key](./F01/T04-per-subject-deepseek-execution.md) | Pending | T03 | T05 | L5 | Dynamic chain key resolution; no instance DeepSeek fallback |
| T05 | F01 | [Estimate usage reservations from assembled prompts](./F01/T05-prompt-sized-reservations.md) | Pending | T04 | T06 | L4 | Clarify reserves from the assembled prompt before opening SSE |
| T06 | F01 | [Enforce monthly cap per subject](./F01/T06-per-subject-monthly-cap.md) | Pending | T05 | T07 | L4 | Per-subject sums in ledger, research creation and admin spend |
| T07 | F01 | [F01 proof](./F01/T07-f01-proof.md) | Pending | T06 | T08 | L8 | Manual ZeroAuthy walkthrough, auth hardening, docs |
| T08 | F02 | [Home-server Compose project and stack config](./F02/T08-home-compose-stack.md) | Pending | T07 | T09 | L4 | Namespaced `tributary-*` stack, `tributary-prod-db`, proxy network, digests |
| T09 | F02 | [Ingest the real corpus into the home database](./F02/T09-real-corpus-ingest.md) | Pending | T08 | T10 | L5 | `tributary-cli` ingest, DeepInfra Qwen3-8B, confirmed cost cap |
| T10 | F02 | [F02 proof](./F02/T10-f02-proof.md) | Pending | T09 | T11 | L8 | Query, research report, clarification on the real corpus |
| T11 | F03 | [Reorganize the docs site into three audience tracks](./F03/T11-docs-audience-tracks.md) | Pending | T10 | T12 | L6 | Three tracks; Reference and Decisions under Technical |
| T12 | F03 | [Pin the Archify renderer](./F03/T12-pin-archify.md) | Pending | T11 | T13 | L6 | Moved from old F15 T81; Archify v3.3.5 in a gitignored cache |
| T13 | F03 | [Publish the runtime architecture diagram](./F03/T13-architecture-diagram.md) | Pending | T12 | T14 | L7 | Moved from old F15 T82; Architecture page iframe |
| T14 | F03 | [Publish the research lifecycle diagram](./F03/T14-research-lifecycle-diagram.md) | Pending | T13 | T15 | L7 | Moved from old F15 T83; replaces Mermaid state diagram |
| T15 | F03 | [Check the schema diagram against the migrations](./F03/T15-schema-erd-check.md) | Pending | T14 | T16 | L3 | Moved from old F15 T84; `make erd-check` structural check |
| T16 | F03 | [Refresh diagrams at feature close-out](./F03/T16-diagram-closeout.md) | Pending | T15 | T17 | L1 | Moved from old F15 T85; close-out hook rules |
| T17 | F03 | [Curate the MVP learnings into the Education track](./F03/T17-education-curriculum.md) | Pending | T16 | T18 | L6 | Ordered reading sequence and omissions list |
| T18 | F03 | [Rewrite the landing page](./F03/T18-landing-page.md) | Pending | T17 | T19 | L7 | Value proposition and three entry points |
| T19 | F03 | [Publish the plain-language "How it works" tour](./F03/T19-how-it-works-tour.md) | Pending | T18 | T20 | L7 | Non-technical product tour |
| T20 | F03 | [Publish a shared glossary](./F03/T20-shared-glossary.md) | Pending | T19 | T21 | L7 | Shared definitions linked from every track |
| T21 | F03 | [Publish annotated screenshots](./F03/T21-annotated-screenshots.md) | Pending | T20 | T22 | L7 | Chat, citations, source pane, report, admin screen |
| T22 | F03 | [Publish the beta-tester feedback page](./F03/T22-beta-feedback-page.md) | Pending | T21 | T23 | L7 | Feedback channel and template |
| T23 | F03 | [Split the self-hosting runbook into local-dev and deploy paths](./F03/T23-self-hosting-runbook.md) | Pending | T22 | T24 | L7 | Local-dev and home/public deploy paths |
| T24 | F03 | [F03 proof](./F03/T24-f03-proof.md) | Pending | T23 | T25 | L8 | Moved from old F15 T86 plus the docs-site proof |
| T25 | F04 | [Measure eval cost as a bill](./F04/T25-eval-cost-bill.md) | Pending | T24 | T26 | L3 | Real spend, not a bound |
| T26 | F04 | [Run scheduled regression passes a person starts with a cap](./F04/T26-eval-regression-passes.md) | Pending | T25 | T27 | L6 | On-demand regression with an explicit cap |
| T27 | F04 | [Isolate the sense-accuracy construct](./F04/T27-sense-accuracy-construct.md) | Pending | T26 | T28 | L3 | Sense accuracy measures sense only |
| T28 | F04 | [Produce public-set results locally with a gold-document warning](./F04/T28-public-set-local-warning.md) | Pending | T27 | T29 | L3 | Absent gold warns rather than zeroes |
| T29 | F04 | [Reach the `work_absent` question path](./F04/T29-work-absent-path.md) | Pending | T28 | T30 | L3 | Scored on honesty behaviour |
| T30 | F04 | [Add the clarification eval arm](./F04/T30-clarification-eval-arm.md) | Pending | T29 | T31 | L7 | Grounded short answers in the eval runner |
| T31 | F04 | [Create the research-quality skill and report template](./F04/T31-research-quality-skill.md) | Pending | T30 | T32 | L6 | Three methods, review report, human approval gate |
| T32 | F04 | [Add the beta-tester feedback intake template](./F04/T32-beta-feedback-intake.md) | Pending | T31 | T33 | L6 | Free-form tester reports map to the finding list |
| T33 | F04 | [F04 proof](./F04/T33-f04-proof.md) | Pending | T32 | T34 | L8 | Full pass with cap; one approved finding fixed with a test |
| T34 | F05 | [Peer question intake](./F05/T34-peer-question-intake.md) | Pending | T33 | T35 | L4 | Moved from old F17 T90; peer's wording and author |
| T35 | F05 | [Unanchored grading](./F05/T35-unanchored-grading.md) | Pending | T34 | T36 | L7 | Moved from old F17 T91; grade before verdict visible |
| T36 | F05 | [Record report-preference pairs separately](./F05/T36-preference-pairs.md) | Pending | T35 | T37 | L7 | Preferences never pooled with rubric grades |
| T37 | F05 | [Publish human-versus-judge agreement and inspect disagreements](./F05/T37-agreement-and-disagreements.md) | Pending | T36 | T38 | L7 | `CohenKappa`, calibrated docs page, rubric version |
| T38 | F05 | [F05 proof](./F05/T38-f05-proof.md) | Pending | T37 | T39 | L8 | Moved from old F17 T92; 30 human grades, calibrated agreement |
| T39 | F06 | [Deploy the VPS TLS host](./F06/T39-vps-tls-host.md) | Pending | T38 | T40 | L6 | Ingress nginx, HTTPS, env-file secrets |
| T40 | F06 | [Persist sessions in Postgres](./F06/T40-postgres-sessions.md) | Pending | T39 | T41 | L4 | Opaque cookie; refresh-token-at-rest decision recorded |
| T41 | F06 | [Run the reverse SSH tunnel as a Compose sidecar](./F06/T41-reverse-tunnel-sidecar.md) | Pending | T40 | T42 | L5 | Profile `tunnel`, restart, health check |
| T42 | F06 | [Publish container images on release](./F06/T42-image-publishing.md) | Pending | T41 | T43 | L6 | GHCR tags pinned by digest |
| T43 | F06 | [Run the scheduled ingest on the home backend only](./F06/T43-home-scheduled-ingest.md) | Pending | T42 | T44 | L6 | Home-only schedule; `tributary serve` stays no-fetch |
| T44 | F06 | [Back up and non-destructively verify the home database](./F06/T44-db-backup-verify.md) | Pending | T43 | T45 | L6 | Daily pg_dump, 7 daily + 4 weekly, throwaway restore verify |
| T45 | F06 | [F06 proof on the VPS](./F06/T45-f06-proof.md) | Pending | T44 | — | L8 | HTTPS sign-in, corpus calls over tunnel, restart, restore |

No moved stubs remain awaiting numbering.

## How to work

1. `/grill-me` confirms the feature intent (or edit it after the round).
2. `/setup-tasks Fnn` appends `phases/Fnn/Tnn-slug.md` stubs and INDEX rows, assigning `Tnn` in feature order.
3. `/task-1-plan Tnn` opens branch `v0b-Fnn-Tnn-slug`.
4. `/task-2-execute Tnn` commits local subjects `V0B Fnn Tnn S1`, `S2`, … on that branch. No push.
5. `/task-3-complete Tnn` → lint and tests green, close-out commit, manual test; pushes only the feature proof branch (manual) or leaves push to `/build-entire-feature` in autonomous mode. `/build-entire-feature Fnn` opens a pull request into `main` when the feature is done. The next feature starts only after that pull request is merged.

Confirmed intents: `planning/v0-beta/intents/F01.md` … `F06.md` (all Confirmed 2026-12-16).
