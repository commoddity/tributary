# T20 — Quick-chat engine

**Status**: Done
**Feature**: F03
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T19
**Next**: T21
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: ask → cited answer. This task proves the answer step: a question goes in and a grounded answer comes out as an ordered event stream (status, tokens, verified citations, warnings, done with usage), or the explicit "not covered" answer. It delivers `internal/chat` (understand → retrieve → assemble → generate → verify → stream) and the versioned Dotprompt files under `prompts/`. It follows T19 (models) and uses F02's internal `Retriever`; it precedes the SSE API (T21), which only transports what this engine emits.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-02 | planned | Pending | Planned | branch `T20-chat-engine`; ten slices | task-1-plan |
| 2026-12-02 | execute | Planned | InProgress | | task-2-execute |
| 2026-12-02 | complete | InProgress | Done | S1–S12; verify green | task-3-complete |

## Requirements

- [x] Understand: utility model extracts filters and up to 3 search rewrites; skipped for short questions (threshold chosen during `/task-1-plan`) (F03 D5.1)
- [x] Retrieve via `Retriever` (`Search` → `Expand`), merging rewrite results; bounded tool loop for multi-hop, default max 4 tool calls (F03 D5.2; F02 D11)
- [x] Assemble passages `[1]…[n]` with title, source, date, locator and full parent text — never policy-trimmed (F03 D5.3; F02 D8)
- [x] Generate with instructions: cite only supplied numbers; attribute claims to sources; label general knowledge; present disagreements with both sides; say plainly when not covered (F03 D5.4)
- [x] Verify in code: citation numbers map to supplied passages; quoted spans found in cited text after normalization (case, whitespace, quote marks); invalid citations dropped and logged; factual answer with no valid citation → "not covered" answer (F03 D5.5, Quality bar)
- [x] Emit events matching the SSE vocabulary (`status` searching|reading|writing, `token`, `citation`, `warning`, `done` with usage/model/provider) through a Go sink/channel the T21 handler consumes (F03 D5.6, D7)
- [x] Dotprompt files under `prompts/` embedded with `go:embed`, version in front matter, version logged per answer (F03 D6)
- [x] Usage of every model call reported through T19's `UsageRecorder` with prompt version (harness.mdc)

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Suggested files: `internal/chat/{engine.go,understand.go,assemble.go,verify.go,events.go}`, `prompts/{embed.go,chat_answer.prompt,chat_understand.prompt,refusal_check.prompt}` (names chosen during `/task-1-plan`).
- Keep `verify.go` (citation parse + normalized substring match) and `assemble.go` pure; table-test with paraphrased, partial and exact quotes.
- Read `.cursor/rules/harness.mdc`, `.cursor/rules/genkit.mdc`, `.cursor/rules/go.mdc` (logging).
- Pitfalls: citations stream mid-answer — decide in planning whether `citation` events are emitted on first reference or after verification at the end (the verify step needs the full quote); tool-loop cap must hold even when the model keeps requesting tools; no answer text at info level in logs.
- Reference: `planning/intents/F03.md` D5, D6; `planning/intents/F02.md` D11.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-02
**Codebase snapshot:** `d2a24a6` on `T20-chat-engine` (opened from `T19-model-layer` after T19 ✅)
**Feature:** F03
**Execute model:** large
**Behavior change:** yes
**Irreversible:** no

### Size note

Eight requirement bullets, one vertical capability (`internal/chat`), but understand → retrieve → verify → stream spans pure helpers, prompts, optional Genkit tool-loop wiring in `internal/model`, and `serve` chain construction. Ten commit slices below; do not widen into T21 SSE, persistence, or `web/`.

### Reality notes

- `internal/chat/` does not exist. `internal/model/` ships `Model`, `*Chain`, `Caller`, fakes, Genkit/raw backends, refusal, limits; **no** `NewChainFromConfig` and **no** Genkit tool-loop implementation yet (`GenerateRequest.StructuredSchema` and tools are declared on the interface comment only).
- `search.Retriever` is live on `search.Service` with `Search`, `Expand` (full parent text, no display policy), `Fetch`, `ListFacets`. `api.FakeRetriever` is suitable for engine unit tests.
- `prompts/` contains only `refusal-classifier.prompt` (v1). Chat Dotprompts are new.
- `cmd/tributary/serve.go` builds the retriever but does not construct `model.Chain` (T19 close-out). T21 owns `POST /v1/chat`; T20 only builds `chat.Engine` in `serve` when models are configured (no HTTP route yet).
- Docs Concepts sidebar lists chunking, retrieval, display-policy, research — **no** `concepts/citations` page yet (acceptance requires one).
- T19 learnings: `make verify` uses `GO_PKGS` (`./cmd/... ./internal/...`) when root-owned `deploy/compose/data/` breaks `./...` lint; operator must not `sudo rm` or delete `deploy/compose/data/`.

### Binding choices (later tasks must copy these lines)

- **Short question → skip understand:** after `strings.TrimSpace`, if `search.AlnumCount(question) < 8`, skip the utility understand call; run one search on the raw question with caller-supplied filters only (no model-extracted filters).
- **Understand output:** one `utility` `Generate` call using `prompts/chat_understand.prompt`. Model returns JSON (validate in code even when the provider lacks `json_schema`): `{ "rewrites": string[] (max 3), "filters": { optional fields matching `search.SearchRequest` filter fields } }`. Invalid JSON or too many rewrites → treat as zero rewrites / empty filters and log at warn (do not fail the answer).
- **Initial retrieve:** merge searches for the original question plus each rewrite; dedupe by primary `chunk_id` (`Hit.ChunkIDs[0]`); keep best score per chunk; sort score desc, chunk id asc; expand each kept hit via `Retriever.Expand`; cap assembled passages at `search.Settings.Keep` (pass `Keep` into `Engine` options, default 12).
- **Multi-hop tool loop (answer phase):** after passages are assembled, the answer step may call tools `search` and `expand` through an **engine-owned** loop (max **4** tool calls, configurable constant `defaultMaxToolCalls = 4` in `internal/chat`, not YAML in this task). **Initial retrieve does not count** toward the cap. Tool calls use `model.Generate` on the `chat` role with tool definitions registered in `internal/model` (Genkit stable tool API; fakes simulate via `FakeStep.ToolCalls`). Each tool invocation emits `status: searching` or `status: reading` before running. When the model returns text without further tool calls, that text is the draft answer.
- **Streaming:** after the tool loop completes, stream the draft answer with `model.Stream` on the `chat` role **or** emit the draft in token chunks without a second provider call when the draft is already complete (prefer re-streaming via `Stream` with a single-message prompt when using `Fake` / tests; live providers may use chunked emission from the draft when a second call would duplicate cost — executor picks one path and tests it with fakes only). Emit `status: writing` before tokens.
- **Citation events:** parse `[n]` markers and quoted spans from the final answer text; run `verify`; emit `citation` events **only after verification**, ascending `n`, with full T21 field set except fields T21 adds from persistence (`message_id`). Drop invalid citations; log at warn with reason code, never log full passage text at info.
- **Not covered:** if verification leaves zero valid citations and the draft is not already an explicit abstention, replace the stream with template `The operator's corpus does not cover this question.` (constant `chat.NotCoveredAnswer`).
- **Prompt versions:** package `internal/prompts` embeds `prompts/*.prompt` with `//go:embed all:*`; reads `metadata.version` from Dotprompt front matter; `chat.Engine` logs `prompt_version` (answer prompt) once per answer at info on component `chat`; every `UsageRecord` from understand and answer calls sets `PromptVersion` accordingly.
- **Usage:** wrap or pass `model.UsageRecorder` into the engine; understand uses `RoleUtility`, answer/tool loop uses `RoleChat`; chain failover warnings become `warning` events with message `provider_fallback` when the chain had to try another hop (detect via comparing provider on final response vs first hop — surface at most one warning per answer).

### Context for executor

Goal: given a user question and optional `search.SearchRequest` filters, run understand (unless short) → retrieve + expand → assemble numbered passages → generate a cited draft (with up to four answer-phase tool calls) → stream tokens → verify citations → emit citation events and `done` with aggregated usage/model/provider from the final chat generation.

Key files (create unless noted):

- `internal/chat/events.go` — `Event` types and `Sink` interface for T21.
- `internal/chat/verify.go`, `verify_test.go` — pure citation parse + normalize + substring check.
- `internal/chat/assemble.go`, `assemble_test.go` — `Passage` type and numbering from expanded units + hit metadata.
- `internal/chat/understand.go`, `understand_test.go` — short-question skip + utility JSON parse.
- `internal/chat/retrieve.go`, `retrieve_test.go` — initial merge search + answer tool dispatch.
- `internal/chat/engine.go`, `engine_test.go` — orchestration and e2e with `model.NewFake` + `api.FakeRetriever`.
- `internal/chat/notcovered.go` — template constant.
- `internal/prompts/prompts.go`, `prompts_test.go` — embed and version load.
- `prompts/chat_understand.prompt`, `prompts/chat_answer.prompt` — neutral instructions; `metadata.version: v1`.
- `internal/model/tools.go` (or extend `genkit.go`) — tool definitions + `Generate` tool loop for chat role; extend `fake.go` / `FakeStep` for scripted tool calls.
- `internal/model/wire.go`, `wire_test.go` — `NewChainFromConfig(ctx, cfg.ModelsConfig, keys map[string]string, refusal, recorder) (*Chain, error)` building `Hop` callers from `config` + env keys pattern `TRIBUTARY_MODELS__<PROVIDER>_API_KEY`.
- `cmd/tributary/serve.go` — construct `*model.Chain` when `models` section non-empty; build `chat.Engine` with retriever + chain + logger (no route).
- `docs/src/content/docs/concepts/citations.md` — verifier rules and event order; link from quick-chat ADR.
- `docs/astro.config.mjs` — add `concepts/citations` to Concepts sidebar.

Invariants: no paid API in unit tests; no document text or user questions at info in logs; harness reads corpus only via `search.Retriever`; internal expand text is never policy-trimmed; `make verify` / `GO_PKGS` per T19 learnings.

### Steps

1. Add `internal/chat/events.go` with typed events (`Status`, `Token`, `Citation`, `Warning`, `Done`) and `type Sink func(Event) error`; table-test JSON field names match F03 D7 (minus `meta`/`error`, which T21 adds). → verify: `go test ./internal/chat/ -run Event -count=1` passes.

2. Add `internal/chat/verify_test.go` with table cases: exact quote ok; case/whitespace/quote-mark normalization ok; paraphrase fails; unknown passage number fails; empty quote fails. Run before `verify.go`. → verify: `go test ./internal/chat/ -run Verify -count=1` fails (undefined `Verify`).

3. Implement `internal/chat/verify.go` (`NormalizeQuote`, `ParseCitations`, `Verify(answer, passages)`). → verify: Verify tests pass.

4. Add `internal/chat/assemble_test.go` and `assemble.go` (`Passage`, `Assemble(expanded []ExpandedHit)` numbering, stable sort). → verify: assemble tests pass.

5. Add `internal/prompts` embed loader and `prompts/chat_understand.prompt`, `prompts/chat_answer.prompt` with `metadata.version: v1`; unit-test version extraction. → verify: `go test ./internal/prompts/ -count=1` passes.

6. Add `internal/chat/understand_test.go` (short skip, JSON success, bad JSON degrades) then `understand.go`. → verify: understand tests pass.

7. Add `internal/chat/retrieve_test.go` (merge dedupe, tool cap at 4) then `retrieve.go` wiring `search.Retriever`. → verify: retrieve tests pass.

8. Extend `internal/model` fake + minimal Genkit tool-loop support for `search`/`expand` tool names; document in a comment that Kimi/DeepSeek tool history replay is required for live Genkit paths (genkit.mdc). → verify: `go test ./internal/model/... -count=1` passes.

9. Add failing `internal/chat/engine_test.go` e2e cases (cited answer, dropped bad citation, not covered, short skip, event order, tool cap); implement `engine.go`. → verify: engine tests pass; first run before `engine.go` must fail for the right reason.

10. Add `internal/model/wire.go` and hook `chat.Engine` construction in `cmd/tributary/serve.go` when `cfg.Models` has chains (engine unused by HTTP until T21). → verify: `go build -o /dev/null ./cmd/tributary/` succeeds.

11. Add `docs/src/content/docs/concepts/citations.md` and sidebar entry; describe verification, not-covered behavior, and citation event timing. → verify: `make verify` green.

12. Close-out row in this file (status history, verification). → verify: `make verify` green.

### Tests to add

- `verify_test`: normalization + drop rules (table-driven).
- `assemble_test`: numbering stable across duplicate chunk ids.
- `understand_test`: alnum 7 skips model; 8 calls fake utility.
- `retrieve_test`: fourth tool call allowed, fifth ignored; merge three rewrites.
- `engine_test`: full pipeline with `model.NewFake` scripted utility JSON, chat tokens, optional `ToolCalls`; `api.FakeRetriever`; `model.MemRecorder` asserts `PromptVersion` and usage recorded; event order ends with `Done` carrying provider/model; paraphrased quote → not covered or stripped citation.
- `wire_test`: httptest or fake callers only — no network.
- Optional `//go:build integration`: `chat` engine + real `search.Service` on sample DB + fake model only.

### Commit subjects

1. `F03 T20 S1 Define chat engine event types and sink interface.`
2. `F03 T20 S2 Add citation normalization parsing and verification tests.`
3. `F03 T20 S3 Implement citation verification against numbered passages.`
4. `F03 T20 S4 Add passage assembly for expanded retrieval units.`
5. `F03 T20 S5 Embed versioned chat Dotprompts and loader package.`
6. `F03 T20 S6 Add understand step with short question skip.`
7. `F03 T20 S7 Implement retrieval merge and answer tool loop.`
8. `F03 T20 S8 Extend the model fake for chat tool calls.`
9. `F03 T20 S9 Wire the quick chat engine orchestration and tests.`
10. `F03 T20 S10 Build model chain from config and serve wiring.`
11. `F03 T20 S11 Document citation verification on the concepts page.`
12. `F03 T20 S12 Record close-out for the quick chat engine.`

### Verify commands

- `make verify`
- `go test ./internal/chat/... ./internal/prompts/... ./internal/model/... -count=1`

### Risks / pitfalls

- Genkit tool loops + streaming semantics (failover only before first token) are easy to mis-wire; keep tool loop on `Generate`, then stream draft (T19 streaming rule).
- Citation regex must not treat plain `[1]` in code fences incorrectly — use a simple `[n] "quote"` pattern documented in tests.
- Second `Stream` call doubles provider cost on live chains — acceptable for v1 if documented; fakes must not require it.
- `wire.go` must skip plugins without API keys (genkit panics on empty keys).

### Pause points

- none

### Out of scope

- `POST /v1/chat`, SSE handler, heartbeats, persistence tables (T21).
- Citation `quote` display-policy trim on HTTP responses (T21).
- `openapi/tributary.yaml` chat routes (T21).
- Reader view, web UI, deep-link UI behavior (T23–T24).
- Paid provider calls; eval runs.
- `StructuredSchema` for every provider (validate JSON in code when schema unsupported).

### Execute model recommendation

- large — Genkit tool registration, multi-step orchestration, citation verifier edge cases, and chain wiring from config are high fan-out; mistakes on a smaller model fail acceptance tests silently.

## Test Plan

- Without T21: end-to-end engine tests with T19's scripted fake model (rewrites, tool calls, streamed tokens) and a fake `Retriever` returning fixed passages — no network. Cases: valid cited answer; paraphrased quote dropped; citation to an unsupplied number dropped; all citations invalid → "not covered"; unanswerable question → "not covered"; tool loop stops at 4; short question skips understand; event order. Verify-step table tests. Optional integration (`//go:build integration`) with the real retriever on the sample corpus and the fake model.
- Commands: `make verify`; `make test-integration`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] A sample question with a scripted fake model yields an answer whose every surviving citation quotes its passage verbatim
- [x] Invalid citations are dropped and logged; an answer left with none becomes the "not covered" answer
- [x] Events are emitted in a documented order ending with `done` carrying usage, model and provider
- [x] Prompt files are embedded with versions and the version appears in the per-answer log; docs site citations concept page updated
- [x] Tests added or updated for new behavior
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

- `make verify`: green (2026-12-02)
- `go test ./internal/chat/... ./internal/prompts/... ./internal/model/... -count=1`: green
- `go build -o /dev/null ./cmd/tributary/`: success

## Files Modified

- `internal/chat/*` — engine, events, verify, assemble, understand, retrieve, tests
- `internal/prompts/*`, `prompts/*` — embedded Dotprompts and loader
- `internal/model/tools.go`, `wire.go`, `chain.go`, `fake.go`, `model.go`
- `cmd/tributary/serve.go` — construct `chat.Engine` when models configured
- `docs/src/content/docs/concepts/citations.md`, `docs/astro.config.mjs`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F03 T20 S1 Define chat engine event types and sink interface. | 980b8a0 |
| S2 | F03 T20 S2 Add citation normalization parsing and verification tests. | 34df4b9 |
| S3 | F03 T20 S3 Implement citation verification against numbered passages. | c5914ce |
| S4 | F03 T20 S4 Add passage assembly for expanded retrieval units. | c129832 |
| S5 | F03 T20 S5 Embed versioned chat Dotprompts and loader package. | efea877 |
| S6 | F03 T20 S6 Add understand step with short question skip. | f47d5b1 |
| S7 | F03 T20 S7 Implement retrieval merge and answer tool loop. | 863ac04 |
| S8 | F03 T20 S8 Extend the model fake for chat tool calls. | 241f9ac |
| S9 | F03 T20 S9 Wire the quick chat engine orchestration and tests. | ece3cb9 |
| S10 | F03 T20 S10 Build model chain from config and serve wiring. | ced72f9 |
| S11 | F03 T20 S11 Document citation verification on the concepts page. | 6ae5814 |
| S12 | F03 T20 S12 Record close-out for the quick chat engine. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

No HTTP chat route until T21. Exercise the engine through unit tests:

```bash
go test ./internal/chat/... -count=1 -v -run 'TestEngine'
```

Success: cases pass for cited answers, dropped invalid citations, not-covered replacement, short-question understand skip, event order ending in `Done`, and tool-loop cap at four.

Optional docs check:

```bash
make verify   # includes docs build when web/ exists; citations page is under docs/src/content/docs/concepts/citations.md
```

## Learnings

Dialectic: nothing to capture — session was routine; behavior is covered by `internal/chat` table and engine tests and `docs/src/content/docs/concepts/citations.md`.

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*