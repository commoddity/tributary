# MVP Phase Index

**Product**: Tributary
**Feature**: F01 (initial product) · later features F02–F06 appended by `/setup-tasks`
**Slice shape**: horizontal layers (F01) — per-feature slice shapes in the Features table below
**Method**: `/task-1-plan` → `/task-2-execute` → `/task-3-complete` per task, or `/build-entire-feature Fnn` for all of a feature's tasks
**Rule**: Only one task `InProgress` unless the human approves more.
**INDEX Status**: use `✅` when complete (never the word `Done` in this column).
**Commit subject**: `F01 T01 S2 Add the skeleton entrypoint.`
Machine check: `^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$`

## Features

| Feature | Name | Slice shape | Confirmed intent | Tasks |
| ------- | ---- | ----------- | ---------------- | ----- |
| F01 | Foundation and ingest | horizontal layers | [`planning/intents/F01.md`](../intents/F01.md) | T01–T11 |
| F02 | Retrieval and MCP | horizontal layers | [`planning/intents/F02.md`](../intents/F02.md) | T12–T18 |
| F03 | Chat and web UI | vertical user paths (ask → cited answer) | [`planning/intents/F03.md`](../intents/F03.md) | T19–T25 |
| F04 | Accounts and quotas | vertical user paths (sign in → metered, limited use) | [`planning/intents/F04.md`](../intents/F04.md) | T26–T30 |
| F05 | Research mode | vertical user paths (question → plan review → cited report → export) | [`planning/intents/F05.md`](../intents/F05.md) | T31–T38 |
| F06 | Evaluation | horizontal layers | [`planning/intents/F06.md`](../intents/F06.md) | T39–T42 |

## Tasks

| ID | Feature | Title | Status | Depends-on | Next | Layer | Notes |
| -- | ------- | ----- | ------ | ---------- | ---- | ----- | ----- |
| T01 | F01 | [Skeleton entrypoint](./T01-skeleton.md) | InProgress | — | T02 | L0 | `go mod init`, `cmd/tributary`, verify passes |
| T02 | F01 | [Runtime configuration](./T02-runtime-config.md) | Pending | T01 | T03 | L1 | YAML + env config, slog, HTTP shell, health |
| T03 | F01 | [Continuous integration](./T03-ci-pipeline.md) | Pending | T02 | T04 | L1 | GitHub Actions, Dependabot |
| T04 | F01 | [Docs site skeleton](./T04-docs-skeleton.md) | Pending | T03 | T05 | L1 | Starlight + Pages workflow, ADRs from intents |
| T05 | F01 | [Document contract](./T05-document-contract.md) | Pending | T04 | T06 | L3 | Types, JSON Schema, validation, normalization |
| T06 | F01 | [Structure-aware chunkers](./T06-chunkers.md) | Pending | T05 | T07 | L3 | Article/book sections, transcript windows, headers, hashes |
| T07 | F01 | [Local database stack](./T07-local-database.md) | Pending | T06 | T08 | L4 | Compose + ParadeDB, goose, sqlc, schema v1, store |
| T08 | F01 | [Embedding client](./T08-embedding-client.md) | Pending | T07 | T09 | L5 | OpenAI-compatible embeddings, sets, compatibility check |
| T09 | F01 | [Ingest API](./T09-ingest-api.md) | Pending | T08 | T10 | L5 | Upsert/delete/reconcile, dev-token auth, `push` CLI |
| T10 | F01 | [Sample corpus](./T10-sample-corpus.md) | Pending | T09 | T11 | L7 | Public-domain books, articles, timestamped audio |
| T11 | F01 | [Foundation proof](./T11-foundation-proof.md) | Pending | T10 | T12 | L8 | Holistic proof of F01 |
| T12 | F02 | [Hybrid search core](./T12-hybrid-search.md) | Pending | T11 | T13 | L3 | BM25 ∥ vector, RRF k=60, filters, diversity |
| T13 | F02 | [Reading units](./T13-reading-units.md) | Pending | T12 | T14 | L3 | Parent expansion, locators, deep links |
| T14 | F02 | [Display policy](./T14-display-policy.md) | Pending | T13 | T15 | L3 | `quotes_only` / `no_external_original` / `all` |
| T15 | F02 | [Reranking](./T15-reranking.md) | Pending | T14 | T16 | L5 | Reranker interface + one API vendor, degrade path |
| T16 | F02 | [Search HTTP API](./T16-search-api.md) | Pending | T15 | T17 | L6 | `/v1/search`, content paging, facets, OpenAPI |
| T17 | F02 | [MCP server](./T17-mcp-server.md) | Pending | T16 | T18 | L6 | go-sdk stateless HTTP; search/fetch/expand/list_facets |
| T18 | F02 | [Retrieval proof](./T18-retrieval-proof.md) | Pending | T17 | T19 | L8 | Holistic proof of F02 |
| T19 | F03 | [Model layer](./T19-model-layer.md) | Pending | T18 | T20 | L5 | Path: ask → cited answer. Genkit stable APIs, provider chain, refusals |
| T20 | F03 | [Quick-chat engine](./T20-chat-engine.md) | Pending | T19 | T21 | L5 | Path: ask → cited answer. Retrieve, assemble, generate, verify citations |
| T21 | F03 | [Chat streaming API](./T21-chat-streaming-api.md) | Pending | T20 | T22 | L6 | Path: ask → cited answer. SSE protocol, persistence |
| T22 | F03 | [Web chat UI](./T22-web-chat-ui.md) | Pending | T21 | T23 | L7 | Path: ask → cited answer. Astro islands, embedded build |
| T23 | F03 | [Citation deep links](./T23-citation-deep-links.md) | Pending | T22 | T24 | L7 | Path: ask → cited answer. Player seek, text fragments |
| T24 | F03 | [Reader view](./T24-reader-view.md) | Pending | T23 | T25 | L7 | Path: ask → cited answer. Policy-aware passage view |
| T25 | F03 | [Chat proof](./T25-chat-proof.md) | Pending | T24 | T26 | L8 | Holistic proof of F03 |
| T26 | F04 | [Token validation](./T26-token-validation.md) | Pending | T25 | T27 | L2 | Path: authenticated API call. OIDC/JWKS, permissions — irreversible (auth) |
| T27 | F04 | [Usage metering](./T27-usage-metering.md) | Pending | T26 | T28 | L4 | Path: metered, limited answer. Ledger, daily limits, monthly cap |
| T28 | F04 | [Web sign-in](./T28-web-sign-in.md) | Pending | T27 | T29 | L7 | Path: browser sign-in. PKCE — irreversible (auth) |
| T29 | F04 | [Admin screen](./T29-admin-screen.md) | Pending | T28 | T30 | L7 | Path: admin invites and limits. Management API — irreversible (auth) |
| T30 | F04 | [Accounts proof](./T30-accounts-proof.md) | Pending | T29 | T31 | L8 | Holistic proof of F04 |
| T31 | F05 | [Method documents](./T31-method-documents.md) | Pending | T30 | T32 | L3 | Path: question → report. Loader + neutral examples |
| T32 | F05 | [Research job engine](./T32-research-engine.md) | Pending | T31 | T33 | L4 | Path: question → report. Postgres state machine, workers, budgets |
| T33 | F05 | [Research planner](./T33-research-planner.md) | Pending | T32 | T34 | L5 | Path: question → report. Sub-questions, concept skeleton, method |
| T34 | F05 | [Plan checkpoint UI](./T34-plan-checkpoint-ui.md) | Pending | T33 | T35 | L7 | Path: question → report. Review, edit, approve |
| T35 | F05 | [Evidence harvest](./T35-evidence-harvest.md) | Pending | T34 | T36 | L5 | Path: question → report. Parallel sub-agents, limiters |
| T36 | F05 | [Report synthesis](./T36-report-synthesis.md) | Pending | T35 | T37 | L5 | Path: question → report. Footnotes, contradictions, bounded self-review |
| T37 | F05 | [Report export](./T37-report-export.md) | Pending | T36 | T38 | L7 | Path: question → report. Markdown, print page, EPUB |
| T38 | F05 | [Research proof](./T38-research-proof.md) | Pending | T37 | T39 | L8 | Holistic proof of F05 |
| T39 | F06 | [Eval runner](./T39-eval-runner.md) | Pending | T38 | T40 | L3 | Format, runner, retrieval metrics, public set (may start after T18 with human approval) |
| T40 | F06 | [Answer judging](./T40-answer-judging.md) | Pending | T39 | T41 | L5 | Rubric judge, calibration, cost cap |
| T41 | F06 | [Baseline comparison](./T41-baseline-comparison.md) | Pending | T40 | T42 | L7 | Plain LLM, external search adapter, sweeps, reports |
| T42 | F06 | [Evaluation proof](./T42-evaluation-proof.md) | Pending | T41 | — | L8 | Holistic proof of F06 and of the product |

## Slice shape

- **Horizontal layers** — libraries, CLIs, and infrastructure. Each layer is true before the next exists.
- **Vertical user paths** — products whose proof is a user action. One path through the stack, ordered by Depends-on, each path provable on its own. Name the path in Notes.

`T01` is always the skeleton. The last task of each feature is holistic proof of that feature. Later features append rows; they do not renumber `F01`.

## Layer legend

| Layer | Meaning |
| ----- | ------- |
| L0 | Skeleton builds |
| L1 | Config / logging |
| L2 | Secrets / identity |
| L3 | Pure core |
| L4 | Integration surface |
| L5 | External processes |
| L6 | Host integration |
| L7 | Operator UX |
| L8 | E2E proof |

## How to work

1. `/task-1-plan T01` — opens branch `T01-skeleton` off the current branch.
2. `/task-2-execute T01` — local commits `F01 T01 S1`, `S2`, … on that branch. No push.
3. `/task-3-complete T01` → lint and tests green, close-out commit, push, manual test. Stays on `T01-skeleton`.
4. Repeat. `/build-entire-feature F01` does this for every F01 task, then opens a pull request into `main`. The next feature starts only after that pull request is merged.

Confirmed intents: `planning/intents/F01.md` … `planning/intents/F06.md`.
