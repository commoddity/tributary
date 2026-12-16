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
| F01 | Auth: users created by an admin | vertical user paths (admin invites → invitee signs in; admin sets per-user key → metered call) | [`v0-beta/intents/F01.md`](../intents/F01.md) (Confirmed) | none yet |
| F02 | Home-server corpus database and local Compose stack | vertical user paths (home Compose up → real corpus ingest → query/research/clarify proof) | [`v0-beta/intents/F02.md`](../intents/F02.md) (Confirmed) | none yet |
| F03 | Docs site | horizontal layers (track structure → diagrams/F15 → learnings curation → additions and runbooks → proof) | [`v0-beta/intents/F03.md`](../intents/F03.md) (Confirmed) | moved stubs awaiting numbering |
| F04 | North Star research quality | vertical user paths (run methods → review report → approve finding → fix with test) | [`v0-beta/intents/F04.md`](../intents/F04.md) (Confirmed) | none yet |
| F05 | Peer-grade research quality | vertical user paths (peer asks → report runs → peer grades → agreement published) | [`v0-beta/intents/F05.md`](../intents/F05.md) (Confirmed) | moved stubs awaiting numbering |
| F06 | Public VPS deployment | horizontal layers (public TLS host → persistent sessions → reverse tunnel → image publishing → home ingest and backup/verify → proof on the VPS) | [`v0-beta/intents/F06.md`](../intents/F06.md) (Confirmed) | none yet |

## Tasks

No task rows yet. The moved stubs below await stage numbering; `/setup-tasks` appends rows with `Tnn` ids in feature order.

| Feature | Stub folder | Stubs (awaiting `Tnn`) | Origin |
| ------- | ----------- | ---------------------- | ------ |
| F03 | [`F03/`](./F03/) | `pin-archify.md`, `architecture-diagram.md`, `research-lifecycle-diagram.md`, `schema-erd-check.md`, `diagram-closeout.md`, `f15-proof.md` | old F15 T81–T86, folded into F03 |
| F05 | [`F05/`](./F05/) | `peer-question-intake.md`, `unanchored-grading.md`, `f17-proof.md` | old F17 T90–T92 |

## How to work

1. `/grill-me` confirms the feature intent (or edit it after the round).
2. `/setup-tasks Fnn` appends `phases/Fnn/Tnn-slug.md` stubs and INDEX rows, assigning `Tnn` in feature order.
3. `/task-1-plan Tnn` opens branch `v0b-Fnn-Tnn-slug`.
4. `/task-2-execute Tnn` commits local subjects `V0B Fnn Tnn S1`, `S2`, … on that branch. No push.
5. `/task-3-complete Tnn` → lint and tests green, close-out commit, manual test; pushes only the feature proof branch (manual) or leaves push to `/build-entire-feature` in autonomous mode. `/build-entire-feature Fnn` opens a pull request into `main` when the feature is done. The next feature starts only after that pull request is merged.

Confirmed intents: `planning/v0-beta/intents/F01.md` … `F06.md` (all Confirmed 2026-12-16).
