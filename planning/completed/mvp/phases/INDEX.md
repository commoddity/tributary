# MVP Phase Index

Archived 2026-12-16. Frozen history: do not append or renumber here. The active sequence is `planning/v0-beta/phases/INDEX.md`.

**Product**: Tributary
**Feature**: F01 (initial product) · later features F02–F18 appended by `/setup-tasks`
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
| F04 | Vue web app | vertical user paths (ask → cited passage) | [`planning/intents/F04.md`](../intents/F04.md) | T26–T33 |
| F05 | Accounts and quotas | vertical user paths (sign in → metered, limited use) | [`planning/intents/F05.md`](../intents/F05.md) | T34–T38 |
| F06 | Corpus import | horizontal layers | [`planning/intents/F06.md`](../intents/F06.md) | T39–T44 |
| F07 | Research mode | vertical user paths (question → plan review → cited report → export) | [`planning/intents/F07.md`](../intents/F07.md) | T45–T52 |
| F08 | Evaluation | horizontal layers | [`planning/intents/F08.md`](../intents/F08.md) | T53–T56 |
| F09 | Operator CLI | horizontal layers | [`planning/intents/F09.md`](../intents/F09.md) | T57–T59 |
| F10 | Research is the only path | vertical user paths (report → clarification → cited answer; report → research further) | [`planning/intents/F10.md`](../intents/F10.md) | T60–T63 |
| F11 | Scope, method and the reader's plan | vertical user paths (setup → method-shaped plan → reader-edited plan → a report that says what it read) | [`planning/intents/F11.md`](../intents/F11.md) | T64–T71 |
| F12 | The skeleton is a contract | vertical user paths (reader shapes the skeleton → writer answers it → sections follow the method) | [`planning/intents/F12.md`](../intents/F12.md) | T72–T74 |
| F13 | Ingested books say what they are | horizontal layers (EPUB structure → named chapters → a citation a reader recognises) | [`planning/intents/F13.md`](../intents/F13.md) | T75–T77, T102–T105 |
| F14 | Research can reach the web | vertical user paths (report with web sources) | [`planning/intents/F14.md`](../intents/F14.md) | T78–T80 |
| F15 | Diagrams of the running system | horizontal layers (pinned renderer → architecture picture → lifecycle picture → schema check → close-out hook) | [`planning/intents/F15.md`](../intents/F15.md) | T81–T86 |
| F16 | Ingest your own sources | vertical user paths (missing work → add it → cite it) | [`planning/intents/F16.md`](../intents/F16.md) | T87–T89 |
| F17 | Research quality judged by people who asked the questions | vertical user paths (peer asks → report runs → peer grades → agreement published) | [`planning/intents/F17.md`](../intents/F17.md) | T90–T92 |
| F18 | Two methods get a view worth their name | vertical user paths (comparison side by side; periods on an axis; survey unchanged) | [`planning/intents/F18.md`](../intents/F18.md) | T93–T110 |

## Tasks

| ID | Feature | Title | Status | Depends-on | Next | Layer | Notes |
| -- | ------- | ----- | ------ | ---------- | ---- | ----- | ----- |
| T01 | F01 | [Skeleton entrypoint](./T01-skeleton.md) | ✅ | — | T02 | L0 | `go mod init`, `cmd/tributary`, verify passes |
| T02 | F01 | [Runtime configuration](./T02-runtime-config.md) | ✅ | T01 | T03 | L1 | YAML + env config, slog, HTTP shell, health |
| T03 | F01 | [Continuous integration](./T03-ci-pipeline.md) | ✅ | T02 | T04 | L1 | GitHub Actions, Dependabot |
| T04 | F01 | [Docs site skeleton](./T04-docs-skeleton.md) | ✅ | T03 | T05 | L1 | Starlight + Pages workflow, ADRs from intents |
| T05 | F01 | [Document contract](./T05-document-contract.md) | ✅ | T04 | T06 | L3 | Types, JSON Schema, validation, normalization |
| T06 | F01 | [Structure-aware chunkers](./T06-chunkers.md) | ✅ | T05 | T07 | L3 | Article/book sections, transcript windows, headers, hashes |
| T07 | F01 | [Local database stack](./T07-local-database.md) | ✅ | T06 | T08 | L4 | Compose + ParadeDB, goose, sqlc, schema v1, store |
| T08 | F01 | [Embedding client](./T08-embedding-client.md) | ✅ | T07 | T09 | L5 | OpenAI-compatible embeddings, sets, compatibility check |
| T09 | F01 | [Ingest API](./T09-ingest-api.md) | ✅ | T08 | T10 | L5 | Upsert/delete/reconcile, dev-token auth, `push` CLI |
| T10 | F01 | [Sample corpus](./T10-sample-corpus.md) | ✅ | T09 | T11 | L7 | Global-south public-domain books and articles; no timed audio |
| T11 | F01 | [Foundation proof](./T11-foundation-proof.md) | ✅ | T10 | T12 | L8 | Holistic proof of F01 |
| T12 | F02 | [Hybrid search core](./T12-hybrid-search.md) | ✅ | T11 | T13 | L3 | BM25 ∥ vector, RRF k=60, filters, diversity |
| T13 | F02 | [Reading units](./T13-reading-units.md) | ✅ | T12 | T14 | L3 | Parent expansion, locators, deep links |
| T14 | F02 | [Display policy](./T14-display-policy.md) | ✅ | T13 | T15 | L3 | `quotes_only` / `no_external_original` / `all` |
| T15 | F02 | [Reranking](./T15-reranking.md) | ✅ | T14 | T16 | L5 | Voyage `rerank-3-lite`; degrade to fused order |
| T16 | F02 | [Search HTTP API](./T16-search-api.md) | ✅ | T15 | T17 | L6 | `/v1/search`, content paging, facets, OpenAPI |
| T17 | F02 | [MCP server](./T17-mcp-server.md) | ✅ | T16 | T18 | L6 | go-sdk stateless HTTP; search/fetch/expand/list_facets |
| T18 | F02 | [Retrieval proof](./T18-retrieval-proof.md) | ✅ | T17 | T19 | L8 | Holistic proof of F02 |
| T19 | F03 | [Model layer](./T19-model-layer.md) | ✅ | T18 | T20 | L5 | Path: ask → cited answer. Genkit stable APIs, provider chain, refusals |
| T20 | F03 | [Quick-chat engine](./T20-chat-engine.md) | ✅ | T19 | T21 | L5 | Path: ask → cited answer. Retrieve, assemble, generate, verify citations |
| T21 | F03 | [Chat streaming API](./T21-chat-streaming-api.md) | ✅ | T20 | T22 | L6 | Path: ask → cited answer. SSE protocol, persistence |
| T22 | F03 | [Web chat UI](./T22-web-chat-ui.md) | ✅ | T21 | T23 | L7 | Path: ask → cited answer. Astro islands, embedded build |
| T23 | F03 | [Citation deep links](./T23-citation-deep-links.md) | ✅ | T22 | T24 | L7 | Path: ask → cited answer. Player seek, text fragments |
| T24 | F03 | [Reader view](./T24-reader-view.md) | ✅ | T23 | T25 | L7 | Path: ask → cited answer. Policy-aware passage view |
| T25 | F03 | [Chat proof](./T25-chat-proof.md) | ✅ | T24 | T26 | L8 | Holistic proof of F03 |
| T26 | F04 | [App skeleton](./T26-app-skeleton.md) | ✅ | T25 | T27 | L7 | Path: open the app. Vite + Vue in Compose; the API no longer embeds the UI |
| T27 | F04 | [Chat stream](./T27-chat-stream.md) | ✅ | T26 | T28 | L7 | Path: ask → streamed answer. AI Elements chat, stop, copy, token |
| T28 | F04 | [Inline citations](./T28-inline-citations.md) | ✅ | T27 | T29 | L7 | Path: cited answer. Chips, unverified markers, facet filters |
| T29 | F04 | [Source pane and reader](./T29-source-pane.md) | ✅ | T28 | T30 | L7 | Path: open a passage. Books and articles at the cited span |
| T30 | F04 | [Media playback](./T30-media-playback.md) | ✅ | T29 | T31 | L7 | Path: play from the citation. YouTube seek, audio, video |
| T31 | F04 | [Search view](./T31-search-view.md) | ✅ | T30 | T32 | L7 | Path: search → open a hit in the source pane |
| T32 | F04 | [Proof fixtures](./T32-proof-fixtures.md) | ✅ | T31 | T33 | L7 | Path: prove seek and highlight. Timed samples, Playwright |
| T33 | F04 | [Vue app proof](./T33-vue-app-proof.md) | ✅ | T32 | T34 | L8 | Holistic proof of F04 |
| T34 | F05 | [Token validation](./T34-token-validation.md) | ✅ | T33 | T35 | L2 | Path: authenticated API call. OIDC/JWKS, permissions — irreversible (auth) |
| T35 | F05 | [Usage metering](./T35-usage-metering.md) | ✅ | T34 | T36 | L4 | Path: metered, limited answer. Ledger, daily limits, monthly cap |
| T36 | F05 | [Web sign-in](./T36-web-sign-in.md) | ✅ | T35 | T37 | L7 | Path: browser sign-in. PKCE — irreversible (auth) |
| T37 | F05 | [Admin screen](./T37-admin-screen.md) | ✅ | T36 | T38 | L7 | Path: admin invites and limits. Management API — irreversible (auth) |
| T38 | F05 | [Accounts proof](./T38-accounts-proof.md) | ✅ | T37 | T39 | L8 | Holistic proof of F05 |
| T39 | F06 | [Corpus manifest](./T39-corpus-manifest.md) | ✅ | T38 | T40 | L3 | Path: manifest → extracted text. Locators, overrides, required canonical URL |
| T40 | F06 | [Extraction adapters](./T40-extraction-adapters.md) | ✅ | T39 | T41 | L5 | Path: manifest → extracted text. Go trafilatura, EPUB, document-tree PDF; no sidecar |
| T41 | F06 | [Import command](./T41-import-command.md) | ✅ | T40 | T42 | L6 | Path: manifest → searchable document. Streaming, cache, resume, summary |
| T42 | F06 | [Citation source links](./T42-citation-source-links.md) | ✅ | T41 | T43 | L7 | Path: cited answer → full source. Required URL, `sourceLink`, "Open original" |
| T43 | F06 | [Sync and bulk ingest](./T43-sync-ingest.md) | ✅ | T42 | T44 | L6 | Path: export → periodic updates. Cron or interval, watermark, tombstones, run lock |
| T44 | F06 | [Corpus import proof](./T44-corpus-import-proof.md) | ✅ | T43 | T45 | L8 | Holistic proof on the export endpoint; both modes; defines the export contract |
| T45 | F07 | [Method documents](./T45-method-documents.md) | ✅ | T44 | T46 | L3 | Path: question → report. Loader + neutral examples |
| T46 | F07 | [Research job engine](./T46-research-engine.md) | ✅ | T45 | T47 | L4 | Path: question → report. Postgres state machine, workers, budgets |
| T47 | F07 | [Research planner](./T47-research-planner.md) | ✅ | T46 | T48 | L5 | Path: question → report. Sub-questions, concept skeleton, method |
| T48 | F07 | [Plan checkpoint UI](./T48-plan-checkpoint-ui.md) | ✅ | T47 | T49 | L7 | Path: question → report. Review, edit, approve |
| T49 | F07 | [Evidence harvest](./T49-evidence-harvest.md) | ✅ | T48 | T50 | L5 | Path: question → report. Parallel sub-agents, limiters |
| T50 | F07 | [Report synthesis](./T50-report-synthesis.md) | ✅ | T49 | T51 | L5 | Path: question → report. Footnotes, contradictions, bounded self-review |
| T51 | F07 | [Report export](./T51-report-export.md) | ✅ | T50 | T52 | L7 | Path: question → report. Markdown, print page, EPUB |
| T52 | F07 | [Research proof](./T52-research-proof.md) | ✅ | T51 | T53 | L8 | Holistic proof of F07 |
| T53 | F08 | [Eval runner](./T53-eval-runner.md) | ✅ | T52 | T54 | L3 | Format, runner, retrieval metrics, public set (may start after T18 with human approval) |
| T54 | F08 | [Answer judging](./T54-answer-judging.md) | ✅ | T53 | T55 | L5 | Rubric judge, calibration, cost cap |
| T55 | F08 | [Baseline comparison](./T55-baseline-comparison.md) | ✅ | T54 | T56 | L7 | Plain LLM, grounded and research baselines, sweeps, reports |
| T56 | F08 | [Evaluation proof](./T56-evaluation-proof.md) | ✅ | T55 | T57 | L8 | Holistic proof of F08 and of the product |
| T57 | F09 | [Operator command tree](./T57-operator-commands.md) | ✅ | T56 | T58 | L6 | `tributary` serves; `tributary-cli` is the Cobra tree. Deletes `tributary-import` and `erdgen` |
| T58 | F09 | [Import run logs](./T58-import-run-logs.md) | ✅ | T57 | T59 | L1 | JSON slog at `log.level`; item and batch lines |
| T59 | F09 | [Operator CLI proof](./T59-cli-proof.md) | ✅ | T58 | T60 | L8 | Both binaries, import log, `backend/cli` coverage |
| T60 | F10 | [Follow-up panel and clarification](./T60-followup-panel.md) | ✅ | T59 | T61 | L7 | Path: report → clarification → cited answer. Panel, clarify package and route, chat deletion |
| T61 | F10 | [Research further](./T61-research-further.md) | ✅ | T60 | T62 | L5 | Path: report → research further → new report. follow_up_of, no checkpoint, inherited method |
| T62 | F10 | [Follow-up aiming controls](./T62-followup-aiming-controls.md) | ✅ | T61 | T63 | L7 | Path: report → follow-up panel. Ticked open questions, focus-work picker, inherited method and works |
| T63 | F10 | [F10 proof](./T63-f10-proof.md) | ✅ | T62 | T64 | L8 | Holistic proof of F10 and of the research product |
| T64 | F11 | [A marked item can be filtered](./T64-journalism-filter.md) | ✅ | T63 | T65 | L4 | Path: a marked item can be filtered. Optional `is_journalism` on import and schema, stored column, search filter |
| T65 | F11 | [The job stores and applies its scope](./T65-question-scope.md) | ✅ | T64 | T66 | L5 | Path: a scoped create changes the report. Job columns, create and plan validation, harvest filters, range_stated, provenance line |
| T66 | F11 | [Method requirements in front matter](./T66-method-requirements.md) | ✅ | T65 | T67 | L3 | Path: the method declares what it needs. Requirement kinds and the panel's shape in front matter; the methods endpoint carries them |
| T67 | F11 | [Per-stage method instructions](./T67-per-stage-instructions.md) | ✅ | T66 | T68 | L5 | Path: the method tells each stage its own job. plan/harvest/write sections; the planner reads a body for the first time |
| T68 | F11 | [Sub-question editing](./T68-subquestion-editing.md) | ✅ | T67 | T69 | L5 | Path: reader rewrites a line → report follows it. Text edit, server-regenerated queries, reorder |
| T69 | F11 | [Scope and constraints](./T69-scope-and-constraints.md) | ✅ | T68 | T70 | L5 | Path: reader aims a line. Per-line pinned works, constraint chips, inside the job ceiling |
| T70 | F11 | [The method shapes the configuration](./T70-method-shaped-config.md) | ✅ | T69 | T71 | L7 | Path: picking a method rearranges the panel. One MethodPicker, three contexts; compare requires two works, timeline requires a range |
| T71 | F11 | [The dock holds every pre-research decision](./T71-research-config-dock.md) | ✅ | T70 | T72 | L7 | Path: the reader decides before asking. One ResearchConfigDock in three modes; copy and docs |
| T72 | F12 | [Skeleton alternatives and editing](./T72-skeleton-editing.md) | ✅ | T71 | T73 | L5 | Path: reader shapes the argument. Two skeletons, concepts and relations editable |
| T73 | F12 | [Skeleton and method shape both bind the writer](./T73-skeleton-and-shape-contract.md) | ✅ | T72 | T74 | L5 | The writer answers the skeleton; the reviewer checks coverage; method-shaped sections; one eval dimension |
| T74 | F12 | [F11 and F12 proof](./T74-f11-f12-proof.md) | ✅ | T73 | T75 | L8 | One walk: scope → method → edited plan → shaped report. Three methods, three shapes |
| T75 | F13 | [EPUB structure](./T75-epub-structure.md) | ✅ | T103 | T76 | L3 | Read the TOC; name sections; drop front matter; carry the date precision the source stated. Its survey moved to T102, and the date work (S1) lands before the guard (S2), so a re-import can never delete a book |
| T76 | F13 | [Per-section attribution](./T76-section-attribution.md) | ✅ | T75 | T77 | L3 | A compilation records the work it reproduces |
| T77 | F13 | [F13 proof](./T77-f13-proof.md) | ✅ | T105 | T78 | L8 | Seven named works re-imported with named chapters, the contents list and the citation card walked |
| T102 | F13 | [The ingest eval, its survey mode, and its fixtures](./T102-ingest-eval.md) | ✅ | T74 | T103 | L3 | One scorer, two modes: `eval ingest` scores a `corpus.Body`; manifest mode surveys shapes and diffs the scorecard |
| T103 | F13 | [The stored re-import proof](./T103-stored-reimport-proof.md) | ✅ | T102 | T75 | L3 | `eval ingest --stored` proves the fingerprint rewrites rows under integration |
| T104 | F13 | [A book's contents are visible](./T104-contents-view.md) | ✅ | T76 | T105 | L7 | Titles-only sections on `GET /v1/documents/{id}`; split paths; collapsible contents in `ReaderPanel` |
| T105 | F13 | [The citation card says where and why](./T105-citation-card.md) | ✅ | T104 | T77 | L7 | Chapter-first popover, claim from the server, delete the duplicate citation components |
| T78 | F14 | [Evidence provenance](./T78-evidence-provenance.md) | Pending | T77 | T79 | L3 | Path: report with web sources. Web rows, provenance, citation fields |
| T79 | F14 | [Web search](./T79-web-search.md) | Pending | T78 | T80 | L5 | Path: report with web sources. Search API client, labelled section, the dock's web switch, call billing |
| T80 | F14 | [F14 proof](./T80-f14-proof.md) | Pending | T79 | T81 | L8 | A report with web sources, and a provider-down run that says so |
| T81 | F15 | [Pin the Archify renderer](./T81-pin-archify.md) | Pending | — | T82 | L6 | Pinned v3.3.5 in a gitignored cache. Verify does not fetch or render |
| T82 | F15 | [Publish the runtime architecture diagram](./T82-architecture-diagram.md) | Pending | T81 | T83 | L7 | Running system on the Architecture page. README sketch stays |
| T83 | F15 | [Publish the research lifecycle diagram](./T83-research-lifecycle-diagram.md) | Pending | T82 | T84 | L7 | Job machine on the research page, in place of the Mermaid state diagram |
| T84 | F15 | [Check the schema diagram against the migrations](./T84-schema-erd-check.md) | Pending | T83 | T85 | L3 | Archify ERD replaces the Mermaid generator. `make erd-check` compares the JSON |
| T85 | F15 | [Refresh diagrams at feature close-out](./T85-diagram-closeout.md) | Pending | T84 | T86 | L1 | Last task fixes a picture only when the feature made it false |
| T86 | F15 | [F15 proof](./T86-f15-proof.md) | Pending | T85 | T87 | L8 | Three diagrams on the docs site, the schema check, the close-out rule |
| T87 | F16 | [Source upload](./T87-source-upload.md) | Pending | T86 | T88 | L4 | Upload endpoint, extraction reuse, the no-fetch decision |
| T88 | F16 | [Ingest from the checkpoint](./T88-ingest-from-checkpoint.md) | Pending | T87 | T89 | L7 | Add a missing work where it was discovered |
| T89 | F16 | [F16 proof](./T89-f16-proof.md) | Pending | T88 | T90 | L8 | Missing work → add it → cite it, no shell |
| T90 | F17 | [Peer question intake](./T90-peer-question-intake.md) | Pending | T89 | T91 | L4 | A peer's question enters the set with its own words |
| T91 | F17 | [Unanchored grading](./T91-unanchored-grading.md) | Pending | T90 | T92 | L7 | A grade, or a preference between two reports, is recorded before any verdict is visible |
| T92 | F17 | [F17 proof](./T92-f17-proof.md) | Pending | T91 | — | L8 | 30 human grades published as calibrated agreement, plus a preference recorded over a report pair |
| T93 | F18 | [A comparison sets its works side by side](./T93-compare-view.md) | ✅ | T74 | T94 | L7 | Path: a comparison → the works beside each other → each disagreement names its pair. Section identity on the payload; per-work columns |
| T94 | F18 | [A timeline shows the dates its evidence states](./T94-timeline-view.md) | ✅ | T93 | T95 | L7 | Path: a timeline → the plan's periods on an axis → the dates each one's evidence states, or that it states none |
| T95 | F18 | [The two views, proved against a survey that did not change](./T95-two-views-proof.md) | ✅ | T94 | T96 | L8 | One question, three methods, three renderings; exports byte-identical |
| T96 | F18 | [The examples name the method they are for](./T96-method-examples.md) | ✅ | T95 | T97 | L7 | Path: a new chat → pick a method beside the examples → click one → the question is staged with that method. Three pools, a three-way control, a click that starts no job |
| T97 | F18 | [Background generation is charged, not free](./T97-metered-generation.md) | ✅ | T96 | T98 | L4 | Path: a corpus change → the refresher reserves against the cap → the model runs → the cost is settled. A refused reservation reaches no model |
| T98 | F18 | [The examples say something a reader can understand](./T98-legible-examples.md) | ✅ | T97 | T99 | L6 | Path: a new chat → three comparison examples → a general question about a claim in dispute, with its two works carried as data |
| T99 | F18 | [The running status takes only the room it needs](./T99-tight-status-band.md) | ✅ | T98 | T100 | L6 | Path: a job starts → the status band holds its height without reserving empty lines above the composer |
| T100 | F18 | [A closed panel is a stripe](./T100-closed-panel-stripe.md) | ✅ | T99 | T101 | L6 | Path: the examples are put away → one stripe as wide as the prompt box, with every rule bounding that column |
| T101 | F18 | [A comparison reads every work it names](./T101-comparison-reads-every-work.md) | ✅ | T100 | T106 | L6 | Path: a two-work comparison → each work searched on its own → a section per work, or a work named as unread |
| T106 | F18 | [A follow-up reads the passage it cites](./T106-followup-reads-what-it-cites.md) | ✅ | T101 | T107 | L6 | Path: a follow-up on a finished report → clarify supplies the report's own cited chunks, the ones the question needs first → the answer is about what the report said. The bundle records what clarify read |
| T107 | F18 | [The answer says what it did not read](./T107-answer-says-what-it-missed.md) | ✅ | T106 | T108 | L6 | Path: a follow-up the passages only partly answer → the prompt states the selection, not the whole → one quiet line says it read a subset |
| T108 | F18 | [A report's revision rounds are one block in its card](./T108-report-revision-block.md) | ✅ | T107 | T109 | L6 | Path: a job revises twice → one collapsed block above the report's prose, not three paragraphs below it |
| T109 | F18 | [A quote belongs to the chunk that holds it](./T109-quote-belongs-to-its-chunk.md) | ✅ | T108 | T110 | L6 | Path: a joined passage → the row stores the chunk the quote came from → the reviewer is given the writer's evidence, so "unsupported" means what it says |
| T110 | F18 | [F18 closes on three live runs](./T110-f18-close-out-proof.md) | ✅ | T109 | — | L8 | Archived complete with MVP. Caveat: the three paid live runs and their follow-ups were never recorded; see the archived README. |

## Slice shape

- **Horizontal layers** — libraries, CLIs, and infrastructure. Each layer is true before the next exists.
- **Vertical user paths** — products whose proof is a user action. One path through the stack, ordered by Depends-on, each path provable on its own. Name the path in Notes.

`T01` is always the skeleton. The last task of each feature is holistic proof of that feature. Later features append rows; they do not renumber `F01`. On 2026-12-02 the Vue web app was inserted as F04, and the former accounts, research and evaluation features (then F04–F06, T26–T42) moved to F05–F07 (T34–T50). On 2026-12-03 corpus import was inserted as F06, and the former research and evaluation features (then F06–F07, T39–T50) moved to F07–F08; it carries the required canonical URL and always-linkable citations from the start. Later that day a sync ingest task was inserted as T43 — bulk and periodic modes over the export endpoint — so the proof moved to T44 and research/evaluation moved again, to T45–T52 and T53–T56. On 2026-12-04 the import command line was appended as F09 (T57–T59). On 2026-12-10 F09 was revised in place, still T57–T59: `tributary` only serves, and `tributary-cli` is the one Cobra binary for every other command. On 2026-12-11 F10 was revised in place, still T60–T63: web search moved to its own feature and plan modification to its own, so T60–T63 are the follow-up panel, clarification, research further and the proof.

**2026-12-12 — the merge and the renumber.** F11, the old F15 (*the plan is the reader's*) and the old F17 (*scope a question before it is asked*) were planned apart and contradicted each other: one said the reader's sub-question order is the section order, another said a `compare-sources` report's sections are per work. They are now one feature, and the whole tail was renumbered from T64 with no gaps. F11 absorbs the scope and plan work as T64–T71; its report half is the new F12 as T72–T74; the old F11's method-shape task and the old F15's skeleton-contract task merged into T73, and their two proofs merged into T74. Old F18 became F15 (T81–T86), old F16 became F14 (T78–T80), old F12 (ingest) became F16 (T87–T89) and moved to the end, and old F14 (peer grading) became F17 (T90–T92) and moved after it, because it measures the finished product. The absorbed reasoning is in `planning/intents/absorbed/`, and F11's Provenance table maps every old decision to the one that replaced it. Every task file from T64 up was renamed to match: see the map below.

## Renumber map

Every task at or above T64 changed number. The old column is the id a stale branch, commit or transcript will name.

| Old | New | Title |
| --- | --- | ----- |
| T64 | **T66** | Method requirements in front matter |
| T65 | **T67** | Per-stage method instructions |
| T66 | **T73** | *merged* into skeleton and method shape both bind the writer |
| T67 | **T74** | *merged* into the F11 and F12 proof |
| T68 | **T87** | Source upload |
| T69 | **T88** | Ingest from the checkpoint |
| T70 | **T89** | F16 proof |
| T71 | **T75** | EPUB structure |
| T72 | **T76** | Per-section attribution |
| T73 | **T77** | F13 proof |
| T74 | **T90** | Peer question intake |
| T75 | **T91** | Unanchored grading |
| T76 | **T92** | F17 proof |
| T77 | **T68** | Sub-question editing |
| T78 | **T69** | Scope and constraints |
| T79 | **T72** | Skeleton alternatives and editing |
| T80 | **T73** | *merged* into skeleton and method shape both bind the writer |
| T81 | **T74** | *merged* into the F11 and F12 proof |
| T82 | **T78** | Evidence provenance |
| T83 | **T79** | Web search |
| T84 | **T80** | F14 proof |
| T85 | **T64** | A marked item can be filtered |
| T86 | **T65** | The job stores and applies its scope |
| T87 | **T71** | The dock holds every pre-research decision |
| T88 | **T74** | *merged* into the F11 and F12 proof |
| T89 | **T81** | Pin the Archify renderer |
| T90 | **T82** | Publish the runtime architecture diagram |
| T91 | **T83** | Publish the research lifecycle diagram |
| T92 | **T84** | Check the schema diagram against the migrations |
| T93 | **T85** | Refresh diagrams at feature close-out |
| T94 | **T86** | F15 proof |
| — | **T70** | The method shapes the configuration (new) |

Two features also changed id: old F12 is now **F16**, old F14 is now **F17**, old F16 is now **F14**, and old F18 is now **F15**. Old F15 and old F17 no longer exist as features; their intents are in `planning/intents/absorbed/`.

One commit predates the renumber and keeps its original subject: `74f9af9 F18 T89 S1 Record the Archify diagram plan.` under the map above is **F15 T81**. History is not rewritten for it; this table is how a reader reconciles the two.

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

Confirmed intents: `planning/intents/F01.md` … `planning/intents/F18.md` (F13, F14, F16 and F17 proposed; F11, F12, F15 and F18 confirmed). F11's absorbed predecessors are in `planning/intents/absorbed/` and are not features.

On 2026-12-14 **F18** was appended as T93–T95. It was requested as "F12a — Compare Sources" and "F12b — Build a Timeline"; the commit gate requires `^F[0-9]{2,} T[0-9]{2,} S…`, so the pair is one numeric feature rather than two `F12a`/`F12b` ids. Its intent records that, and its first task depends on `T74` because it continues F12's report work rather than waiting for peer grading.

On 2026-12-15 **F13 was extended** to T102–T105, and their task files and rows were written on 2026-12-16 before `/build-entire-feature F13` started. A plan folded into `planning/intents/F13.md` had proposed T96–T99, which are F18's and closed; the intent records why the ids moved. F13's execution order is T102 → T103 → T75 (S1 the date, then S2 the guard → S3 the TOC → S4 the ladder) → T76 → T104 → T105 → T77, so the id order is not the execution order and each row's `Depends-on` is what says when a task starts.

Later the same day **F18 was extended** to T106–T110: four follow-up tasks and a close-out proof, listed above because their files exist. This leaves F18's ids (**T93–T101, T106–T110**) numerically around F13's reserved **T102–T105** — an inversion, because the ids were assigned by when each was planned, not by when it will build.

**Build order, which the ids do not show: F18 T106–T110 first, then F13.** F18 is in flight — PR #45 is open on `T95-two-views-proof` and T106–T110 commit onto it — and F13 branches off `main` afterwards, which cannot happen until #45 merges. Because T75 (F13) is the first `Pending` row in this table, `/task-1-plan` with no argument would pick the wrong feature: name the task, `/task-1-plan T106`. Within a feature, `Depends-on` is the order; T95 is no longer F18's last task either, T110 is, and it is the proof, because a proof on stubs could not see what T101's three failed live comparisons showed.

**PR #45 merged on 2026-12-16**, so F13 starts now from `main`. F18's T110 proof stays pending and is not resumed by this run.
