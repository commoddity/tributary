# v0-beta Phase Index

**Product**: Tributary
**Stage**: v0-beta (active, per `planning/ACTIVE`)
**Features**: F01–F14
**Slice shape**: per-feature slice shapes in the Features table below
**Method**: `/grill-me` (confirms the intent) → `/setup-tasks` (appends stubs and assigns `Tnn` in feature order) → `/task-1-plan` → `/task-2-execute` → `/task-3-complete`, or `/build-entire-feature Fnn` for all of a feature's tasks
**Rule**: Only one task `InProgress` unless the human approves more.
**INDEX Status**: use `✅` when complete (never the word `Done` in this column).
**Commit subject**: `V0B F01 T01 S1 Add the admin invite walkthrough.`
Machine check: `^V0B F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$` (v1 uses `V1` in place of `V0B`; MVP history uses `Fnn Tnn Sn` and lives in `planning/completed/mvp/`)
**Branch**: `v0b-F01-T01-<slug>` (stage, feature, task, slug; see `task-1-plan`)

## Numbering rule

Task numbers are stage-global and feature-aligned in feature order: F01 starts at `T01`; each later feature starts at the previous feature's final `Tnn` + 1. `/setup-tasks` assigns `Tnn` when a feature is set up; a moved stub awaiting numbering has a slug-only filename in its feature folder and no INDEX task row until then.

## Features

| Feature | Name | Slice shape | Confirmed intent | Tasks |
| ------- | ---- | ----------- | ---------------- | ----- |
| F01 | Auth: users created by an admin | vertical user paths (admin invites → invitee signs in; admin sets per-user key → metered call) | [`v0-beta/intents/F01.md`](../intents/F01.md) (Confirmed) | T01–T07 |
| F02 | Release pipeline and published container images | horizontal layers (PR-title gate and versioning → image builds and publish → release proof and self-hosting docs) | [`v0-beta/intents/F02.md`](../intents/F02.md) (Confirmed) | T08–T10 |
| F03 | Home-server corpus database and local Compose stack | vertical user paths (home Compose up → real corpus ingest → query/research/clarify proof) | [`v0-beta/intents/F03.md`](../intents/F03.md) (Confirmed) | T11–T13 |
| F04 | Simple Retrieval method | vertical user paths (method exists and answers → judge and citations → UI setup and answer rendering → example pool → follow-up → proof) | [`v0-beta/intents/F04.md`](../intents/F04.md) (Confirmed) | T14–T19 |
| F05 | North Star research quality | vertical user paths (run methods → review report → approve finding → fix with test) | [`v0-beta/intents/F05.md`](../intents/F05.md) (Confirmed) | T20–T30, T64, T68 |
| F06 | Beta UI polish and instance branding | vertical user paths (floating chrome → theme backgrounds → admin panel and branding → ELK plan diagram → print readability → F06 proof) | [`v0-beta/intents/F06.md`](../intents/F06.md) (Confirmed) | T69–T74 |
| F07 | Final Pre Public VPS Deployment Features | vertical user paths (shared Item Header and citation popup → reader panel header cleanup → full-screen reader modal → turns navigator → fixed right panel width → export rail and combined report format → cited works cards → blue plan header and optional glossary → simple-retrieval follow-up search repair → proof) | [`v0-beta/intents/F07.md`](../intents/F07.md) (Confirmed) | T79–T81, T83–T89 |
| F08 | Public deployment | horizontal layers (leak boundary → public TLS host → persistent sessions → public write surface closed → ingest and backup/verify → proof), then a close-out that moved deployment material out of the repository and onto a single host | [`v0-beta/intents/F08.md`](../intents/F08.md) (✅) | T50–T55, T63, T113–T115, T116–T120 |
| F09 | Docs site | horizontal layers (track structure → diagrams/F15 → learnings curation → additions and runbooks → proof) | [`v0-beta/intents/F09.md`](../intents/F09.md) (Confirmed) | T31–T44 |
| F10 | Research quality judged by people who asked the questions | vertical user paths (peer asks → report runs → peer grades → agreement published; tester rates report and citations → done freezes snapshot → survey and citation feedback submitted → admin exports JSONL → improvement skill critiques feedback → human-approved fix; automatic beta telemetry → experiments/assignment → paired A/B comparison) | [`v0-beta/intents/F10.md`](../intents/F10.md) (Confirmed) | T45–T62, T65–T67 |
| F11 | Deferred reader and report workspace ideas | vertical user paths (save and browse passages → change method on a finished turn → configure/compile combined report → model synthesis + evals/export proof) | [`v0-beta/intents/F11.md`](../intents/F11.md) (Confirmed) | T75–T78 |
| F12 | Dialectical research pipeline enhancements | vertical user paths (expanded passages and matching citation spans → sufficiency-driven harvest → curated vocabulary and authoring skill → explicit relations → reviewer tension pass that also refuses false pairs → post-harvest checkpoint → evidence clip removal → proof, with a manual before/after vocabulary eval), then clarification budget and disagreement shape | [`v0-beta/intents/F12.md`](../intents/F12.md) (Confirmed) | T90–T98, T121–T124 |
| F13 | Book Study research method | vertical user paths (method loading and requirement → single-book scope and book-only search confinement → UI picker, disabled kinds and plan shape chooser → report shape in writer/validation → suggestion pool and selective generation → F13 proof) | [`v0-beta/intents/F13.md`](../intents/F13.md) (Confirmed) | awaiting `/setup-tasks` (T99–T104 reserved) |
| F14 | Pricing instrument, uncensored fallback, and per-user cost view | vertical user paths (true bill → per-stage cost on dumps and evals → uncensored hop measured → refusal routing → admin per-user pricing view → pricing-model recommendation → proof) | [`v0-beta/intents/F14.md`](../intents/F14.md) (Confirmed) | T105–T112, T125–T128 |

**Parallel work**: F06 (Beta UI polish) runs first. F07 (Final Pre Public VPS Deployment Features) then follows T74 and gates T50 (via T87); F08 (Public VPS deployment) follows F09 (Docs site) and F10 (peer-judged quality); F09 and F10 are independent of each other and may be worked in parallel (switch between their task branches at will). F11 (deferred reader/report ideas) may run in parallel with F08/F09/F10 after F06. F12 (dialectical research pipeline enhancements) may run at any point after T55 (F08 proof) and is independent of F09/F10/F11. F13 (Book Study) runs after F12's last task (T124) and is not yet numbered. F14 (pricing instrument, uncensored fallback, and per-user cost view) runs first in the settled order below, because its chain change removes Llama and lifts the context ceiling that F12's expansion depends on.

**Settled feature order (2026-12-28, grilled twice the same day)**: **F14 → F12 → F13 → F10.** F14 runs first because its chain change removes Llama, which lifts the context ceiling from 128k to 1M and is what makes F12's parent-unit evidence block viable. F12 follows with its pipeline fixes and vocabulary, then owns its Open items 1–2 as T121–T124 in a third pull request. F13 follows F12's T124 so its chapter-gap check and shape tests are written against the expanded-passage pipeline rather than rewritten after it. F10 stays last because its ≥30 human grades rest on peers' lead time; the intake sheet can be used from now. Task ids keep their existing numbers and do not follow this order; no task row is renumbered.

## Tasks

| ID | Feature | Title | Status | Depends-on | Next | Layer | Notes |
| -- | ------- | ----- | ------ | ---------- | ---- | ----- | ----- |
| T01 | F01 | [Refuse public sign-up at startup](./F01/T01-refuse-public-signup.md) | ✅ | — | T02 | L3 | Startup guard on the configured auth connection; local seed disables sign-up |
| T02 | F01 | [Store encrypted per-user provider keys](./F01/T02-user-provider-key-store.md) | ✅ | T01 | T03 | L3 | `user_provider_keys` table, AES-256-GCM, env encryption secret |
| T03 | F01 | [Admin endpoints and view for user provider keys](./F01/T03-admin-key-capture.md) | ✅ | T02 | T04 | L7 | Invite key, `PUT /v1/admin/users/{id}/key`, metadata in admin view and OpenAPI |
| T04 | F01 | [Execute metered generation with the subject's DeepSeek key](./F01/T04-per-subject-deepseek-execution.md) | ✅ | T03 | T05 | L5 | Dynamic chain key resolution; no instance DeepSeek fallback |
| T05 | F01 | [Estimate usage reservations from assembled prompts](./F01/T05-prompt-sized-reservations.md) | ✅ | T04 | T06 | L4 | Clarify reserves from the assembled prompt before opening SSE |
| T06 | F01 | [Enforce the monthly cap per subject](./F01/T06-per-subject-monthly-cap.md) | ✅ | T05 | T07 | L4 | Per-subject sums in ledger, research creation and admin spend |
| T07 | F01 | [F01 proof](./F01/T07-f01-proof.md) | ✅ | T06 | T08 | L8 | Manual ZeroAuthy walkthrough, auth hardening, docs |
| T08 | F02 | [Versioned releases and PR title gating](./F02/T08-versioned-releases.md) | ✅ | T07 | T09 | L6 | PR-title job in `ci.yml`; pinned semantic-release config; `release.yml` version job; squash prerequisites |
| T09 | F02 | [Multi-arch images, binaries, and release digests](./F02/T09-images-binaries-digests.md) | ✅ | T08 | T10 | L6 | CLI Dockerfile, GoReleaser binaries, GHCR tags/attestations, digest block, Dependabot docker dirs |
| T10 | F02 | [F02 proof and self-hosting release guide](./F02/T10-f02-proof.md) | ✅ | T09 | T11 | L8 | Real release proof; sanitized self-hosting release guide; first-run migrate docs |
| T11 | F03 | [Home-server Compose project and stack config](./F03/T11-home-compose-stack.md) | ✅ | T07 | T12 | L4 | Namespaced `tributary-*` stack, `tributary-prod-db`, proxy network, digests |
| T12 | F03 | [Ingest the real corpus into the home database](./F03/T12-real-corpus-ingest.md) | ✅ | T11 | T13 | L5 | `tributary-cli` ingest, DeepInfra Qwen3-8B, confirmed cost cap |
| T13 | F03 | [F03 proof](./F03/T13-f03-proof.md) | ✅ | T12 | T14 | L8 | Query, research report, clarification on the real corpus |
| T14 | F04 | [Add the simple-retrieval method and its skill document](./F04/T14-simple-retrieval-method-catalog.md) | ✅ | T13 | T15 | L3 | New method in catalog; skill doc; no plan/review steps |
| T15 | F04 | [Run direct retrieval, the light judge and the cited answer](./F04/T15-simple-retrieval-pipeline.md) | ✅ | T14 | T16 | L5 | Retrieve → light judge → one structured paragraph call; verified citations |
| T16 | F04 | [Run a follow-up round in the same session](./F04/T16-simple-retrieval-followup.md) | ✅ | T15 | T17 | L4 | Prior query and kept works as context |
| T17 | F04 | [Generate the simple-retrieval example question pool](./F04/T17-simple-retrieval-examples.md) | ✅ | T16 | T18 | L6 | New suggestion prompt, 100 top-up, dedupe, CHECK allows the method |
| T18 | F04 | [Add the Simple Retrieval UI, colour and setup panel](./F04/T18-simple-retrieval-ui.md) | ✅ | T17 | T19 | L7 | First method; own hue; setup panel excludes specific sources |
| T19 | F04 | [F04 proof](./F04/T19-f04-proof.md) | ✅ | T18 | T20 | L8 | Lists, citations, links and follow-up on the real corpus; verify-all green |
| T20 | F05 | [Stop the write-review rewrite loop](./F05/T20-stop-rewrite-loop.md) | ✅ | T19 | T21 | L4 | Top-priority runtime fix |
| T21 | F05 | [Reject a news-only scope when the corpus has no journalism documents](./F05/T21-stop-empty-news-scope.md) | ✅ | T20 | T22 | L4 | Top-priority empty-scope fix |
| T22 | F05 | [Measure eval cost as a bill](./F05/T22-eval-cost-bill.md) | ✅ | T21 | T23 | L3 | Real spend, not a bound |
| T23 | F05 | [Run scheduled regression passes a person starts with a cap](./F05/T23-eval-regression-passes.md) | ✅ | T22 | T24 | L6 | On-demand regression with an explicit cap |
| T24 | F05 | [Isolate the sense-accuracy construct](./F05/T24-sense-accuracy-construct.md) | ✅ | T23 | T25 | L3 | Sense accuracy measures sense only |
| T25 | F05 | [Produce public-set results locally with a gold-document warning](./F05/T25-public-set-local-warning.md) | ✅ | T24 | T26 | L3 | Absent gold warns rather than zeroes |
| T26 | F05 | [Reach the `work_absent` question path](./F05/T26-work-absent-path.md) | ✅ | T25 | T27 | L3 | Scored on honesty behaviour |
| T27 | F05 | [Add the clarification eval arm](./F05/T27-clarification-eval-arm.md) | ✅ | T26 | T28 | L7 | Grounded short answers in the eval runner |
| T28 | F05 | [Create the research-quality skill and report template](./F05/T28-research-quality-skill.md) | ✅ | T27 | T29 | L6 | Three methods, review report, human approval gate |
| T29 | F05 | [Add the beta-tester feedback intake template](./F05/T29-beta-feedback-intake.md) | ✅ | T28 | T30 | L6 | Free-form tester reports map to the finding list |
| T30 | F05 | [F05 proof](./F05/T30-f05-proof.md) | ✅ | T29 | T31 | L8 | Full pass with cap; one approved finding fixed with a test |
| T31 | F09 | [Reorganize the docs site into three audience tracks](./F09/T31-docs-audience-tracks.md) | Pending | T30 | T32 | L6 | Three tracks; Reference and Decisions under Technical |
| T32 | F09 | [Pin the Archify renderer](./F09/T32-pin-archify.md) | Pending | T31 | T33 | L6 | Moved from old F15 T81; Archify v3.3.5 in a gitignored cache |
| T33 | F09 | [Publish the runtime architecture diagram](./F09/T33-architecture-diagram.md) | Pending | T32 | T34 | L7 | Moved from old F15 T82; Architecture page iframe |
| T34 | F09 | [Publish the research lifecycle diagram](./F09/T34-research-lifecycle-diagram.md) | Pending | T33 | T35 | L7 | Moved from old F15 T83; replaces Mermaid state diagram |
| T35 | F09 | [Check the schema diagram against the migrations](./F09/T35-schema-erd-check.md) | Pending | T34 | T36 | L3 | Moved from old F15 T84; `make erd-check` structural check |
| T36 | F09 | [Refresh diagrams at feature close-out](./F09/T36-diagram-closeout.md) | Pending | T35 | T37 | L1 | Moved from old F15 T85; close-out hook rules |
| T37 | F09 | [Curate the MVP learnings into the Education track](./F09/T37-education-curriculum.md) | Pending | T36 | T38 | L6 | Ordered reading sequence and omissions list |
| T38 | F09 | [Rewrite the landing page](./F09/T38-landing-page.md) | Pending | T37 | T39 | L7 | Value proposition and three entry points |
| T39 | F09 | [Publish the plain-language "How it works" tour](./F09/T39-how-it-works-tour.md) | Pending | T38 | T40 | L7 | Non-technical product tour |
| T40 | F09 | [Publish a shared glossary](./F09/T40-shared-glossary.md) | Pending | T39 | T41 | L7 | Shared definitions linked from every track |
| T41 | F09 | [Publish annotated screenshots](./F09/T41-annotated-screenshots.md) | Pending | T40 | T42 | L7 | Chat, citations, source pane, report, admin screen |
| T42 | F09 | [Publish the beta-tester feedback page](./F09/T42-beta-feedback-page.md) | Pending | T41 | T43 | L7 | Feedback channel and template |
| T43 | F09 | [Split the self-hosting runbook into local-dev and deploy paths](./F09/T43-self-hosting-runbook.md) | Pending | T42 | T44 | L7 | Local-dev and home/public deploy paths |
| T44 | F09 | [F09 proof](./F09/T44-f08-proof.md) | Pending | T43 | T45 | L8 | Moved from old F15 T86 plus the docs-site proof |
| T45 | F10 | [Peer question intake](./F10/T45-peer-question-intake.md) | Pending | T30 | T46 | L4 | Moved from old F17 T90; peer's wording and author |
| T46 | F10 | [Unanchored grading](./F10/T46-unanchored-grading.md) | Pending | T45 | T47 | L7 | Moved from old F17 T91; grade before verdict visible |
| T47 | F10 | [Record report-preference pairs separately](./F10/T47-preference-pairs.md) | Pending | T46 | T48 | L7 | Preferences never pooled with rubric grades |
| T48 | F10 | [Publish human-versus-judge agreement and inspect disagreements](./F10/T48-agreement-and-disagreements.md) | Pending | T47 | T49 | L7 | `CohenKappa`, calibrated docs page, rubric version |
| T49 | F10 | [F10 proof](./F10/T49-f09-proof.md) | Pending | T48 | T63 | L8 | Moved from old F17 T92; 30 human grades, calibrated agreement |
| T63 | F08 | [Tune the production Postgres container and RAG workload](./F08/T63-postgres-beta-tuning.md) | ✅ | T44, T49 | T114 | L1 | Memory/swap guardrails, query profiling, evidence-backed PG/BM25/vector tuning; read six tuning references |
| T114 | F08 | [Enforce the deployment leak boundary](./F08/T114-deployment-leak-boundary.md) | ✅ | T63 | T50 | L3 | Ignore cert directories; placeholder-only host check over deploy files; both nets in `make verify` |
| T50 | F08 | [Deploy the VPS TLS host](./F08/T50-vps-tls-host.md) | ✅ | T114, T87 | T51 | L6 | Tracked VPS compose, memory caps, `/readyz` version, operator ingress checklist |
| T51 | F08 | [Persist sessions in Postgres](./F08/T51-postgres-sessions.md) | ✅ | T50 | T52 | L4 | Sealed refresh token, VPS-only read-through cache, decision recorded |
| T52 | F08 | [Run the reverse SSH tunnel as a Compose sidecar](./F08/T52-reverse-tunnel-sidecar.md) | ✅ | T51 | T113 | L5 | Profile `tunnel`, bridge bind, keepalives, forwarded-port health check |
| T113 | F08 | [Refuse the public write surface](./F08/T113-public-write-surface.md) | ✅ | T52 | T115 | L3 | File-only `ingest.accept_writes`; ingest and `/mcp` absent on the VPS |
| T115 | F08 | [Deploy both sides at one version in one command](./F08/T115-one-command-deploy.md) | ✅ | T113 | T53 | L6 | Release digests, both migrations, seam checks, rollback digests |
| T53 | F08 | [Run the scheduled ingest on the home backend only](./F08/T53-home-scheduled-ingest.md) | ✅ | T115 | T54 | L6 | Home-only schedule; `tributary serve` stays no-fetch |
| T54 | F08 | [Back up and non-destructively verify the home databases](./F08/T54-db-backup-verify.md) | ✅ | T53 | T55 | L6 | Both databases plus the auth master key, throwaway restore verify |
| T55 | F08 | [F08 proof](./F08/T55-f07-proof.md) | ✅ | T54 | T90 | L8 | HTTPS sign-in, corpus calls over tunnel, restart, restore, VPS pprof |
| T116 | F08 | [Set the site favicon from the admin panel](./F08/T116-admin-favicon.md) | ✅ | T50 | T117 | L7 | Stored favicon, bundled default, one-colour SVG recoloured for light and dark chrome |
| T117 | F08 | [Give the auth pages the instance's dark branding](./F08/T117-auth-branding.md) | ✅ | T116 | T118 | L6 | Tracked branding document plus an idempotent Management API applier, proven offline |
| T118 | F08 | [Show a desktop-only notice on a phone](./F08/T118-desktop-only.md) | ✅ | T116 | T119 | L7 | Pointer and width decide before any fetch; the app is unchanged on a narrow desktop |
| T119 | F08 | [Limit sign-in attempts at the ingress](./F08/T119-ingress-limits.md) | ✅ | T50 | — | L3 | Tracked nginx includes, a parse test, and the auth server's own brute-force layer documented |
| T120 | F08 | [Name the instance and describe it to crawlers](./F08/T120-site-meta.md) | ✅ | T116 | — | L7 | Site name, description and OG image in Branding; server-injected title and `og:` tags; no product name on a branded instance |
| T56 | F10 | [Beta-feedback config flag and beta-tester permission](./F10/T56-beta-feedback-flag-permission.md) | Pending | T49 | T57 | L3 | File-only `beta.feedback`; new `beta:feedback` permission (auth change, explicit yes) |
| T57 | F10 | [Beta-feedback schema and versioned bad-reason lookup](./F10/T57-feedback-schema-lookup.md) | Pending | T56 | T58 | L3 | Feedback root snapshot, typed survey rows, citation ratings, seeded category lookup |
| T58 | F10 | [Done snapshot and feedback-submission API](./F10/T58-snapshot-submission-api.md) | Pending | T57 | T59 | L5 | Frozen full-conversation snapshot, unavailable flags, immutable submit guarded by flag+permission |
| T59 | F10 | [Beta-feedback UI in the report dock and citation popover](./F10/T59-feedback-ui.md) | Pending | T58 | T60 | L7 | Red destructive controls, report survey dock, citation good/bad + category, Done flow |
| T60 | F10 | [Admin feedback API and JSONL export](./F10/T60-admin-api-jsonl-export.md) | Pending | T59 | T61 | L6 | Admin-only read routes; `tributary-cli` self-contained JSONL export under gitignored path |
| T61 | F10 | [Beta-feedback improvement skill](./F10/T61-improvement-skill.md) | Pending | T60 | T62 | L6 | Extends latest F05 skill; clusters patterns, critiques claims against evidence, approval gate |
| T62 | F10 | [F10 beta-feedback proof](./F10/T62-f09-beta-feedback-proof.md) | Pending | T67 | T50 | L8 | Flag/permission gating, immutable snapshot with follow-ups and debug data, export, skill dry run; covers telemetry, experiments and paired A/B |
| T65 | F10 | [Automatic beta research telemetry](./F10/T65-beta-telemetry.md) | Pending | T56 | T66 | L5 | File-only `beta.telemetry`; auto write at job completion; LLM-shaped JSONB + child rows; admin-only; JSONL export/backfill |
| T66 | F10 | [Beta experiments and per-conversation variant assignment](./F10/T66-beta-experiments.md) | Pending | T65 | T67 | L5 | File-only `beta.experiments`; arm overrides for writer/reviewer thinking; random per-conversation assignment; explicit forced override; recorded on job/bundle/telemetry |
| T67 | F10 | [Paired A/B mode in the research-quality skill and comparison report](./F10/T67-skill-ab-mode.md) | Pending | T66 | T62 | L6 | Explicit `--ab` arg; both arms same questions/judge; per-variant comparison keeping human preference separate; inconclusive on small/overlapping samples |
| T64 | F05 | [Apply a per-call reasoning-effort and temperature policy](./F05/T64-llm-reasoning-policy.md) | ✅ | T30 | T68 | L5 | Mechanical calls `NoThinking`; writer budget fix; policy recorded |
| T68 | F05 | [Make writer and reviewer thinking toggles independent and code-overridable](./F05/T68-thinking-toggles.md) | ✅ | T64 | T69 | L5 | `research.writer_thinking`/`reviewer_thinking` YAML toggles with call-site overrides; recorded in debug bundle |


| T69 | F06 | [Floating capsule chrome and user navigation cleanup](./F06/T69-floating-chrome.md) | ✅ | T68 | T70 | L7 | Capsules replace top bar/rails; New chat icon; delete confirm; retire `/search`/`/research`; usage modal + `GET /v1/usage/me` |
| T70 | F06 | [Theme background palette](./F06/T70-theme-backgrounds.md) | ✅ | T69 | T71 | L7 | Light/dark background tokens sampled from live UI; first-paint hex/tests |
| T71 | F06 | [Admin settings panel and instance branding](./F06/T71-admin-branding.md) | ✅ | T69 | T72 | L7 | Styled `/admin` sections; DB logo upload/public serve/fallback; disabled Beta feedback placeholder |
| T72 | F06 | [ELK layered research-plan diagram](./F06/T72-plan-diagram.md) | ✅ | T69 | T73 | L7 | ELK layout + own renderer; hover/modal; remove Vue Flow; geometry + screenshot tests |
| T73 | F06 | [Printable report readability](./F06/T73-print-readability.md) | ✅ | T68 | T74 | L7 | Print/PDF CSS body size, line height, headings, margins, page breaks, endnotes/citations |
| T74 | F06 | [F06 proof](./F06/T74-f06-proof.md) | ✅ | T69, T70, T71, T72, T73 | T79 | L8 | E2E/component proof for chrome, theme, admin/branding, diagram geometry/screenshots, print readability |
| T75 | F11 | [Saved passages and highlights in the reader](./F11/T75-saved-passages.md) | Pending | T69 | T76 | L4 | `saved_passages` schema/API/UI; selection offsets; counts; remove confirmation |
| T76 | F11 | [Change the research method on a finished turn](./F11/T76-change-method-followup.md) | Pending | T69 | T77 | L7 | Method chooser on finished turns; carried works; continuation options; metadata |
| T77 | F11 | [Combined-report configuration panel and model synthesis](./F11/T77-combined-report-synthesis.md) | Pending | T75, T76 | T78 | L5 | Right-side panel; deterministic compile vs model synthesis; metering; preview/export |
| T78 | F11 | [Synthesis fidelity evals and read-view/export proof](./F11/T78-synthesis-fidelity-proof.md) | Pending | T77 | — | L8 | Fidelity evals under cost cap; read view/export proof; docs/OpenAPI |
| T79 | F07 | [Shared Item Header component and citation popup](./F07/T79-item-header-component.md) | ✅ | T74 | T80 | L7 | New shared `ItemHeader.vue` and test; citation popover uses it; Favourite amber/Favourite wording; popover cleanup; Claim passed into reader URL |
| T80 | F07 | [Reader panel header cleaned up with the shared Item Header](./F07/T80-reader-panel-header-cleanup.md) | ✅ | T79 | T81 | L7 | Shared header replaces reader header; remove duplicate title/Contents; conditional chapter selector; claim via query param |
| T81 | F07 | [Full-screen reader modal](./F07/T81-reader-fullscreen-modal.md) | ✅ | T80 | T83 | L7 | `max-w-3xl` fixed tall rounded modal; overlay blur; outside-click/Escape/X close; drop Read/Close row |
| T83 | F07 | [Research turns navigator](./F07/T83-research-turns-navigator.md) | ✅ | T81 | T84 | L7 | Flat rail of Plan/Report phase lines right of left panel; tooltips, scroll-spy and click-to-scroll |
| T84 | F07 | [Fixed right panel width](./F07/T84-fixed-right-panel-width.md) | ✅ | T83 | T85 | L7 | Remove right resizer/persisted width; computed clamp clears top capsules from question panel |
| T85 | F07 | [Persistent export rail and combined report format](./F07/T85-export-rail-and-combined-report-format.md) | ✅ | T84 | T86 | L7 | Floating icon rail left of right panel; remove compile button and in-chat export block; larger typography; combined all-turns chapters/sources |
| T86 | F07 | [Cited works panel cards](./F07/T86-cited-works-panel-cards.md) | ✅ | T85 | T88 | L7 | Narrow bordered cards with condensed Item Header metadata in Cited N works; click opens work in reader |
| T88 | F07 | [Blue plan header and optional glossary](./F07/T88-blue-plan-header-and-glossary.md) | ✅ | T86 | T89 | L7 | Blue plan explanation callout, optional normalized glossary, migration and report/export rendering |
| T89 | F07 | [Simple-retrieval follow-up search repair](./F07/T89-simple-retrieval-followup-search.md) | ✅ | T88 | T87 | L5 | Strip staged boilerplate, rewrite queries, parent-work anchor, bounded retries, search trail and honest no-answer wording |
| T87 | F07 | [F07 proof](./F07/T87-f07-proof.md) | ✅ | T86, T88, T89 | T50 | L8 | End-to-end proof across reading surfaces, navigator, fixed panel, export rail, combined format and cited works cards; `make verify-all` green |
| T90 | F12 | [Parent-section expansion in harvest and writer evidence](./F12/T90-parent-section-expansion.md) | ✅ | T55 | T91 | L5 | Harvest read and writer `PassageText` resolve kept chunks through `Expand`; citation quote and highlight follow that parent text; chunk-id citations stay |
| T91 | F12 | [Sufficiency-driven harvest and active review gap rounds](./F12/T91-sufficiency-driven-harvest.md) | ✅ | T90 | T92 | L5 | Sufficiency signal, bounded extra turn, gap wiring and tests shipped; paired gate ($0.821768) showed no gap-round improvement, so `research.gap_round_cap` default stays 0 |
| T92 | F12 | [Operator-curated, persistent, period-aware concept vocabulary](./F12/T92-curated-vocabulary.md) | ✅ | T91 | T98 | L3 | Domain-agnostic three-table DB vocabulary (terms → senses → relations), CLI import + config toggle, neutral question matching into the plan |
| T98 | F12 | [Vocabulary authoring skill and paired evaluation harness](./F12/T98-vocabulary-authoring-skill-and-eval.md) | ✅ | T92 | T93 | L6 | Domain-agnostic `create-vocabulary` skill (ontology method, validated import file) and paired before/after eval harness under an explicit cap |
| T93 | F12 | [Surface plan relations explicitly as testable claims in the report](./F12/T93-surface-plan-relations.md) | ✅ | T98 | T94 | L5 | Per-relation disposition (confirmed/refuted/not_reached) with evidence ids; a why inferred from reported speech is `not_reached` unless a passage states the predicate |
| T94 | F12 | [Reviewer tension pass for missed contradictions](./F12/T94-reviewer-tension-pass.md) | ✅ | T93 | T95 | L5 | Reviewer returns missed `tensions` and names false stored pairs; intra-passage tensions stay prose; same-work contradiction rules stay |
| T95 | F12 | [Post-harvest human checkpoint before writing](./F12/T95-post-harvest-checkpoint.md) | ✅ | T94 | T96 | L7 | Configurable pause after harvest showing coverage, kept quotes and harvest notes; default off; follow-ups skip the gate |
| T96 | F12 | [Raise or remove the fixed evidence context clip](./F12/T96-remove-evidence-clip.md) | ✅ | T95 | T97 | L5 | Drop `evidenceContextChars = 2000`; writer, reviewer and citation quote carry the full expanded passage |
| T97 | F12 | [F12 proof](./F12/T97-f12-proof.md) | ✅ | T96 | — | L8 | End-to-end/replay proof across all F12 changes, including contradiction integrity and citation-span alignment; `make verify-all` green |
| T105 | F14 | [Price a call as the provider bills it](./F14/T105-correct-usage-bill.md) | ✅ | T06 | T106 | L3 | Uncached input at the input rate; cached input at the cache rate; missing price row refused |
| T106 | F14 | [Record corrected research cost on jobs, debug dumps and eval reports](./F14/T106-record-research-cost.md) | ✅ | T105 | T107 | L5 | Per-job and per-stage `cost_usd` with token split; simple-retrieval cost when trace is null; eval markdown matches spend |
| T107 | F14 | [Measure the uncensored DeepSeek hop under a cost cap](./F14/T107-measure-uncensored-deepseek.md) | ✅ | T105 | T108 | L6 | Capped measurement: refused prompts, planner JSON, `[n]` markers on judge and writer; thinking-id and cache price recorded |
| T125 | F14 | [Compare the two uncensored models and choose the refusal hop](./F14/T125-compare-uncensored-models.md) | ✅ | T127 | T108 | L6 | Offline decision run: capped paired comparison of the DeepSeek and GLM uncensored ids on planner, judge and writer shapes; one hop in config afterwards, chosen id is a config value |
| T126 | F14 | [Make the provider layer provider-neutral](./F14/T126-provider-neutral-layer.md) | ✅ | T107 | T127 | L3 | `subject_keys` config flag, `(subject, provider)` key table, per-provider live key check, provider-named `key_missing`, no refusal loop |
| T127 | F14 | [Compare DeepSeek, DeepSeek-uncensored and GLM and pick the default](./F14/T127-three-way-provider-comparison.md) | ✅ | T126 | — | L6 | Capped three-arm run, one question each; billed by balance delta from both providers' endpoints; winner becomes the committed primary |
| T128 | F14 | [Show provider balance and weekly usage in the admin console](./F14/T128-provider-balance-view.md) | ✅ | T127 | — | L7 | Provider-neutral balance client; 90-day sample table; rolling 7-day delta; per-user OU balance with lazy refresh; instance-level DeepSeek balance in Spend |
| T108 | F14 | [Insert the uncensored hop ahead of Llama](./F14/T108-uncensored-fallback-chain.md) | ✅ | T125 | T109 | L5 | Chat and utility: DeepSeek → the uncensored id T125 chose, with Llama removed; blocked/`content_filter` failover; job pin; instance key metered to the user |
| T109 | F14 | [Pre-route likely refusals and pin the job](./F14/T109-trigger-refusal-preroute.md) | ✅ | T108 | T110 | L5 | File-only empty-default trigger list; whole-word scan of the question; pin; route reason on usage and debug |
| T110 | F14 | [Per-user pricing view on the admin modal](./F14/T110-admin-per-user-pricing.md) | ✅ | T106, T109 | T111 | L7 | Spend section: email, token split, cost by kind and method, provider mix, route reasons, job drill-down; no question text |
| T111 | F14 | [Recommend a pricing model from measured bills](./F14/T111-pricing-model-recommendation.md) | ✅ | T106, T110 | T112 | L6 | Capped remeasure of each method; subscription, usage or hybrid recommendation; no payment rail |
| T121 | F12 | [Clarification budget and passage selection](./F12/T121-clarification-budget-and-selection.md) | ✅ | T97 | T122 | L4 | Cited passages first, then the cited-works search; unit supplied recorded; `Limit:` line names omissions |
| T122 | F12 | [Measure clarification quality at the chosen budget](./F12/T122-clarification-quality-measurement.md) | ✅ | T121 | T123 | L6 | Capped paired run on the restored corpus; judged quality and spend per arm; settles the budget and the shape |
| T123 | F12 | [Settle the disagreement shape in the clarify prompt and docs](./F12/T123-clarification-disagreement-shape.md) | InProgress | T122 | T124 | L5 | Decision 10 rewritten; clarify prompt and citation docs match; `Limit:` warning revisited |
| T124 | F12 | [F12 clarification proof](./F12/T124-f12-clarification-proof.md) | Pending | T121, T122, T123 | T129 | L8 | Proof across the clarification budget, measurement and settled disagreement shape; `make verify-all` green |
| T129 | F12 | [Load the vocabulary, compare to the reference method, and regenerate the example questions](./F12/T129-vocabulary-load-and-question-regeneration.md) | Pending | T124 | — | L8 | Vocabulary imported into production and shown consulted; reference-method comparison recorded; 400 example questions regenerated, 100 per method, under a grilled cap |
| T112 | F14 | [F14 proof](./F14/T112-f14-proof.md) | ✅ | T105, T106, T107, T108, T109, T110, T111 | — | L8 | Corrected bill, fallback routing, admin per-user pricing view and recommendation; `make verify-all` green |

F13 is confirmed and reserves T99–T104; `/setup-tasks F13` writes those rows. F12's clarification tasks are T121–T124, appended when T92–T98's pull request is being planned. T129 is F12's final task, added 2026-12-31: it loads the curated vocabulary into production, records the comparison to the reference method that inspired the pipeline, and regenerates the example-question pool. It takes T129 because F14 already reserves T125–T128. No moved stubs remain awaiting numbering.

## How to work

1. `/grill-me` confirms the feature intent (or edit it after the round).
2. `/setup-tasks Fnn` appends `phases/Fnn/Tnn-slug.md` stubs and INDEX rows, assigning `Tnn` in feature order.
3. `/task-1-plan Tnn` opens branch `v0b-Fnn-Tnn-slug`.
4. `/task-2-execute Tnn` commits local subjects `V0B Fnn Tnn S1`, `S2`, … on that branch. No push.
5. `/task-3-complete Tnn` → lint and tests green, close-out commit, manual test; pushes only the feature proof branch (manual) or leaves push to `/build-entire-feature` in autonomous mode. `/build-entire-feature Fnn` opens a pull request into `main` when the feature is done. The next feature starts only after that pull request is merged.

Confirmed intents: `planning/v0-beta/intents/F01.md` … `F14.md` (all Confirmed).
