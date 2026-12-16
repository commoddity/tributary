# v1 Phase Index

**Product**: Tributary
**Stage**: v1 (planned, not active — `planning/ACTIVE` is `v0-beta`)
**Features**: F01–F03
**Slice shape**: per-feature slice shapes in the Features table below
**Method**: `/grill-me` → `/setup-tasks` → `/task-1-plan` → `/task-2-execute` → `/task-3-complete`, or `/build-entire-feature Fnn`
**Rule**: Only one task `InProgress` unless the human approves more.
**INDEX Status**: use `✅` when complete (never the word `Done` in this column).
**Commit subject**: `V1 F01 T01 S1 <Sentence>.`
Machine check: `^V1 F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\\.$`
**Branch**: `v1-F01-T01-<slug>`

## Numbering rule

Task numbers are stage-global and feature-aligned in feature order: F01 starts at `T01`; each later feature starts at the previous feature's final `Tnn` + 1. The moved stubs below are already renumbered; F03 has no stubs until `/setup-tasks` runs.

## Features

| Feature | Name | Slice shape | Confirmed intent | Tasks |
| ------- | ---- | ----------- | ---------------- | ----- |
| F01 | Research can reach the web | vertical user paths (report with web sources) | [`v1/intents/F01.md`](../intents/F01.md) (Proposed) | T01–T03 |
| F02 | Ingest your own sources from the UI | vertical user paths (missing work → add it → cite it) | [`v1/intents/F02.md`](../intents/F02.md) (Proposed) | T04–T06 |
| F03 | Auth: self-service sign-up | vertical user paths (sign-up → default role → sign in → admin manages) | [`v1/intents/F03.md`](../intents/F03.md) (Proposed) | none yet |

## Tasks

| ID | Feature | Title | Status | Depends-on | Next | Layer | Notes |
| -- | ------- | ----- | ------ | ---------- | ---- | ----- | ----- |
| T01 | F01 | [Evidence provenance](./F01/T01-evidence-provenance.md) | Pending | — | T02 | L4 | Moved from old T78; nullable evidence columns + provenance kind |
| T02 | F01 | [Web search](./F01/T02-web-search.md) | Pending | T01 | T03 | L6 | Moved from old T79; DeepSeek Search API leg, one POST per sub-question |
| T03 | F01 | [F01 proof](./F01/T03-f01-proof.md) | Pending | T02 | — | L8 | Moved from old T80; holistic proof of web search |
| T04 | F02 | [Source upload](./F02/T04-source-upload.md) | Pending | — | T05 | L5 | Moved from old T87; upload an EPUB/PDF or URL |
| T05 | F02 | [Ingest from the checkpoint](./F02/T05-ingest-from-checkpoint.md) | Pending | T04 | T06 | L6 | Moved from old T88; add a missing work from the plan checkpoint |
| T06 | F02 | [F02 proof](./F02/T06-f02-proof.md) | Pending | T05 | — | L8 | Moved from old T89; holistic proof of source upload |

## How to work

v1 opens when `planning/ACTIVE` changes from `v0-beta` to `v1`. Then `/grill-me` confirms each intent, `/setup-tasks Fnn` appends stubs and rows, and `/task-1-plan Tnn` opens branch `v1-Fnn-Tnn-slug`.
