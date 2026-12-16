# T19 — Model layer

**Status**: Done
**Feature**: F03
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T18
**Next**: T20
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: ask → cited answer. This task proves the generation step: a prompt sent through `internal/model` reaches the first healthy provider in the configured chain and returns text (streamed or whole) plus token usage and cost. It delivers a thin `Model` interface over Genkit Go stable APIs with `compat_oai` providers, a raw `openai-go` v3 fallback path, the provider chain with refusal detection, per-provider limiters, usage capture and a price table. It comes first in F03 because the chat engine (T20) cannot generate without it, and it stands on the proven retriever from F02.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-02 | planned | Pending | Planned | branch `T19-model-layer`; eight slices | task-1-plan |
| 2026-12-02 | execute | Planned | InProgress | S1 web UI scaffold | task-2-execute |
| 2026-12-02 | complete | InProgress | Done | S1–S11; verify green | task-3-complete |

## Requirements

- [x] `Model` interface in `internal/model` (generate + stream, tools, structured output) over Genkit Go v1.14+ stable APIs only (`genkit.Init`, `genkit.Generate`/streaming, tools, Dotprompt, OpenTelemetry); no `exp` packages, no Genkit MCP plugin (F03 D1)
- [x] Providers: `compat_oai` `deepseek`, `kimi`, `zai`, and generic `OpenAICompatible{Provider, APIKey, BaseURL}` for Thaura and any other compatible endpoint; optional `anthropic`, `googlegenai`; keys from env only (F03 D1)
- [x] Raw `openai-go` v3 path (`option.WithBaseURL`) behind the same interface for steps a Genkit quirk blocks (F03 D1)
- [x] Provider quirks handled and verified against docs during `/task-1-plan`: `reasoning_content` round-trip with tools (DeepSeek, Kimi); Z.ai `tool_stream` extra field, no forced `tool_choice`; Thaura 60 rpm / 8 concurrent / HTTP 402 / mid-stream errors; tool results as structured objects (upstream issue #5310) (F03 D2)
- [x] Ordered chain per role (`chat`, `utility`) in config; next provider on network error, 5xx, 402/429 after backoff, empty/near-empty answer, refusal markers, or refusal phrasing flagged by a small classifier prompt (F03 D3)
- [x] Per-provider concurrency and rate limiters from config (F03 D3)
- [x] Every call returns usage (input, output, reasoning, cached tokens), provider, model; cost from a configurable price table; a `UsageRecorder` interface for F05's ledger (F03 D4)
- [x] Mid-stream provider error is an error, never a finished answer (harness.mdc)
- [x] Fake `Model` (scripted tokens, tool calls, errors, refusals) for downstream tests; no network in unit tests (F03 Quality bar)

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Suggested files: `internal/model/{model.go,genkit.go,openai.go,chain.go,refusal.go,limits.go,usage.go,price.go,fake.go}`.
- Consider splitting: (a) interface + one provider + fake + usage/price, (b) chain + refusal + limiters + remaining providers + raw fallback — decide in `/task-1-plan`.
- Read `.cursor/rules/genkit.mdc` (stable APIs, `compat_oai` providers, provider quirks table, unverified items). Re-verify each D2 quirk against its Docs URL and update the spoke's quirks table.
- Read `.cursor/rules/harness.mdc`, `.cursor/rules/go.mdc` (logging).
- Pitfalls: *mid-stream provider errors treated as success*; fallback after tokens were already streamed must not duplicate output — define the rule in planning; a refusal classifier call must itself be metered and must not recurse into the chain.
- Test fakes: an `httptest` OpenAI-compatible server (chat completions, SSE streaming, error/refusal scripts) exercises the real plugin wiring without network.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-02
**Codebase snapshot:** `0a4a0b8` on `T19-model-layer` (opened from `main` after F02 PR #3 merged); working tree carries uncommitted F03 D9 `http.serve_web_ui` scaffold from the parent chat (see Reality notes).
**Feature:** F03
**Execute model:** large
**Behavior change:** yes
**Irreversible:** no

### Size check

One capability (provider-neutral generation with chain, limits, usage and cost), but eight acceptance bullets and two wiring styles (Genkit + raw `openai-go` v3). Split into eight commit slices below; do not widen into T20 chat or T21 SSE.

### Reality notes

- `internal/model/` does not exist; `go.mod` has no Genkit or `openai-go` yet. README already lists Genkit in the dependencies table.
- F02 PR #3 is merged; T18 is ✅.
- Parent chat left uncommitted D9 scaffolding: `internal/webui/` (placeholder `dist/index.html`, `webui.go`, tests), `http.serve_web_ui` in config, `server.HandlePublic`, `cmd/tributary/serve.go` webui hook, docs configuration row, `.gitignore` for `dist/*` with tracked placeholder, minor planning edits on F03/T22. **Slice S1 lands this handoff** (orchestrator). Do **not** stage `internal/api/f02_proof_integration_test.go` or `.cursor/rules/go.mdc` (unrelated formatting); restore those two files to `HEAD` before S1 unless you touch them for another reason.
- `cmd/tributary/serve.go` does not construct a model client in this task (T20/T21).

### Binding choices

Model surface (F03 D1, D4; `genkit.mdc`, `harness.mdc`):

- Package `internal/model` owns the exported `Model` interface and chain entry type `*Chain`. Only `internal/model` imports Genkit, provider plugins, and `openai-go` v3.
- `Model` methods: `Generate(ctx, GenerateRequest) (GenerateResponse, error)` and `Stream(ctx, GenerateRequest) (TokenStream, error)`. Request carries messages, optional tools, optional structured output schema name, `max_tokens`, role hint (`chat` | `utility`), and optional `Extra map[string]any` for provider-specific body fields (e.g. Z.ai `tool_stream`).
- `GenerateResponse` and stream completion carry text (or structured value), `Usage` (input, output, reasoning, cached tokens), resolved `provider` and `model` ids, and optional `FinishReason`.
- `UsageRecorder` is `Record(ctx, UsageRecord) error` with provider, model, role, prompt version string (empty in T19), and token counts. T19 ships `NopRecorder` and an in-memory test recorder; F05 adds the ledger.
- Cost: `PriceTable` maps `provider/model` to USD per million tokens (input, output, reasoning, cached input); `Usage.WithCost(table)` returns a `Cost` struct. Missing price row → zero cost, no error.
- Typed errors: `ErrNotConfigured` (no chain entries or no key for any entry), `ErrAllProvidersFailed` (wraps last error), `ErrRefused` (classifier or marker). Callers use `errors.Is`.

Genkit init (F03 D1):

- Pin `github.com/firebase/genkit/go` v1.14.0 (plugins ship in the same module). Verified imports: `github.com/firebase/genkit/go`; `github.com/firebase/genkit/go/plugins/compat_oai/deepseek`, `.../kimi`, `.../zai`, `.../compat_oai`; native `.../plugins/anthropic`, `.../plugins/googlegenai`. Raw fallback: `github.com/openai/openai-go/v3` (Genkit core uses v1.8.2 — do not mix v1 option types with v3). Executor: `go get github.com/firebase/genkit/go@v1.14.0` plus `go get github.com/openai/openai-go/v3@latest` and record the resolved v3 version in `go.sum`.
- `genkit.Init(ctx)` once per process build of `*Registry`. Register `compat_oai` plugins only when the matching env API key is non-empty; empty key skips that plugin (Genkit panics on empty keys). Anthropic native plugin only when `anthropic` key set; never register `compat_oai/anthropic` alongside native `anthropic`.
- Plugin `Opts`: `option.WithMaxRetries(0)` on the OpenAI client so Tributary owns retries/fallback. Thaura via `compat_oai.OpenAICompatible{Provider: "thaura", BaseURL: "https://backend.thaura.ai/v1"}`.
- Dotprompt: embed `prompts/` with `//go:embed all:prompts` in `internal/model` or a tiny `prompts` loader package only if needed for the refusal classifier; `genkit.Init` lookup at registry build — nil prompt fails registry construction. **S7** adds `prompts/refusal-classifier.prompt` with `metadata.version` in front matter.

Provider chain (F03 D3):

- YAML lists ordered `chat_chain` and `utility_chain` entries: each item is `{provider: <name>, model: <model id>}` where `provider` names a row in `models.providers`.
- Fail over to the next entry on: network error, HTTP 5xx, 402, 429 after exponential backoff (cap 3 attempts per provider for 429), empty or near-empty text (trimmed length < 16), `FinishReason` failed/other, refusal markers in raw text (configurable substring list, default includes common provider refusal tokens), or refusal classifier positive.
- **Streaming rule (binding):** while streaming, if an error arrives **before the first token** delivered to the consumer, try the next provider and emit no tokens from the failed attempt. After the first token, do **not** switch providers; abort the stream with an error (harness.mdc). Unit tests must cover both cases.
- Classifier runs on `utility_chain` only, one `Generate` call, no nested chain, always recorded on `UsageRecorder`. It does not recurse into chain fallback.

Limits (F03 D3; `genkit.mdc` Thaura):

- Optional per-provider `limits.concurrency` (default unlimited in tests; Thaura default 8 when `providers.thaura` exists) and `limits.requests_per_minute` (Thaura default 60). Implemented with `golang.org/x/sync/semaphore` + token bucket in `limits.go`. Chain acquires before each provider attempt and releases on return.

Raw fallback (F03 D1):

- `internal/model/openai.go` implements the same request/response mapping with `github.com/openai/openai-go/v3` and `option.WithBaseURL` when config sets `implementation: raw` on a provider row (default `genkit`). Tests use `httptest` only.

Config (`internal/config`; `yaml.mdc`):

- New section `models` (non-secret keys only). Allowed keys:

```yaml
models:
  chat_chain: [{provider: deepseek, model: deepseek-flash}]
  utility_chain: [{provider: deepseek, model: deepseek-flash}]
  providers:
    deepseek: {kind: deepseek}
    kimi: {kind: kimi}
    zai: {kind: zai}
    thaura: {kind: openai_compatible, base_url: https://backend.thaura.ai/v1}
    anthropic: {kind: anthropic}
    google: {kind: googlegenai}
  limits:
    thaura: {concurrency: 8, requests_per_minute: 60}
  prices:
    - {provider: deepseek, model: deepseek-flash, input_per_mtok: 0.14, output_per_mtok: 0.28}
```

- `kind` is one of `deepseek`, `kimi`, `zai`, `openai_compatible`, `anthropic`, `googlegenai`. `openai_compatible` requires validated `base_url` (same rules as `embed.ParseBaseURL` host/https). `implementation: raw|genkit` optional (default `genkit`).
- Secret API keys **only** via env `TRIBUTARY_MODELS__<PROVIDER>_API_KEY` where `<PROVIDER>` is the YAML map key uppercased (`deepseek` → `DEEPSEEK`). YAML `models.*.api_key` rejected like `embed.api_key`.
- Defaults: empty `chat_chain` and `utility_chain` (headless API still starts). Empty chains make `Chain.Generate` return `ErrNotConfigured`.
- Env overrides for non-secret keys follow existing `TRIBUTARY_<SECTION>__<KEY>` pattern for chain lengths and price fields only where needed; executor mirrors `rerank`/`embed` patterns in `config_test.go`.

Provider quirks (F03 D2; verify Docs URLs in `genkit.mdc` during S4–S7, update quirks table if drift):

- DeepSeek/Kimi: tool loops must replay `resp.History()`; tests document expectation in a comment, full tool-loop httptest deferred to T20 if too heavy.
- Z.ai: pass `Extra["tool_stream": true]` when streaming tools; never send forced `tool_choice`.
- Thaura: always set `max_tokens`; treat 402 as immediate failover; limiter defaults as above.
- Tool outputs: prefer struct tool results in Genkit paths (issue #5310).

Binding for later tasks (copy; do not implement here):

- T20 constructs `model.Chain` from config in `cmd/tributary` (or a small factory) and passes it to `internal/chat`.
- T21 streams engine events only; no new provider logic.
- Do not enable `GENKIT_ENV=dev`. Do not import Genkit `exp` or MCP plugin.

### Context for executor

Goal: deliver `internal/model` so a prompt can flow through an ordered per-role provider chain and return text plus token usage and computed cost, with Genkit stable APIs, optional raw OpenAI-compatible HTTP, refusal detection, limiters, and fakes — no paid network in unit tests.

Key files (create unless noted):

- `internal/model/model.go` — types, `Model` interface, `GenerateRequest`/`GenerateResponse`, `TokenStream`, errors.
- `internal/model/usage.go`, `price.go`, `recorder.go`
- `internal/model/fake.go` — scripted generate/stream (tokens, tool calls, errors, refusals).
- `internal/model/genkit.go`, `registry.go` — init, plugins, generate/stream adapters.
- `internal/model/openai.go` — raw v3 path.
- `internal/model/chain.go`, `chain_test.go` — failover table tests.
- `internal/model/refusal.go`, `refusal_test.go` — markers + classifier hook.
- `internal/model/limits.go`, `limits_test.go`
- `internal/model/openai_testutil.go` (or `testdata/`) — shared `httptest` OpenAI-compatible server (JSON + SSE, scripted status codes, mid-stream error frame).
- `prompts/refusal-classifier.prompt`
- Edit `internal/config/config.go`, `internal/config/config_test.go`, `tributary.example.yaml`
- Edit `docs/src/content/docs/reference/configuration.md` — replace “Models. Task T19.” with full section; add secrets table rows for model API keys.

Invariants: `//go:build integration` only if a test needs Postgres (none expected in T19). `make verify` green each slice. Stage named paths only. No secrets in YAML or tests.

### Steps

**S1 — Land parent web UI scaffold (handoff)**

1. `git restore internal/api/f02_proof_integration_test.go .cursor/rules/go.mdc` → verify: `git diff` shows no changes in those two paths.
2. Stage only: `.gitignore`, `cmd/tributary/serve.go`, `internal/config/config.go`, `internal/config/config_test.go`, `internal/server/server.go`, `internal/webui/`, `docs/src/content/docs/reference/configuration.md`, `tributary.example.yaml`, and planning files if still modified for D9 (`planning/intents/F03.md`, `planning/phases/T22-web-chat-ui.md`). Commit subject S1 → verify: `go test ./internal/webui/ ./internal/config/ -count=1` passes; `make verify` green.

**S2 — Models config (red then green)**

1. Add failing cases in `config_test.go` for defaults, invalid `kind`, bad `base_url`, YAML secret rejection, env API keys, empty chains → verify: new tests fail.
2. Implement `models` allow-list, load, validation, structs on `Config` → verify: new tests pass; `config: secret key` errors never contain planted key values.

**S3 — Interface, usage, price, fake (red then green)**

1. Add `chain_test.go` (or `fake_test.go`) expecting scripted fake to stream tokens and record usage → verify: fails (package missing).
2. Implement `model.go`, `usage.go`, `price.go`, `recorder.go`, `fake.go` → verify: fake tests pass.

**S4 — Genkit + httptest (red then green)**

1. `go get` Genkit v1.14.0 (+ plugins as needed); add failing `genkit_test.go` calling `httptest` OpenAI-compatible server for generate + stream + usage fields → verify: fails before wiring.
2. Implement `registry.go`, `genkit.go`, test server helper; wire one `openai_compatible` provider against `httptest` → verify: tests pass without external network.

**S5 — Raw openai-go v3 path (red then green)**

1. Failing test: provider row `implementation: raw` hits same `httptest` → verify: fails.
2. Implement `openai.go` → verify: test passes; Genkit and raw both return usage.

**S6 — Provider chain (red then green)**

1. Table tests in `chain_test.go`: 5xx → next; 429 → backoff then next; 402 → next; empty body → next; refusal marker → next; all fail → `ErrAllProvidersFailed`; first success returns usage/provider/model → verify: fail first.
2. Implement `chain.go` using fakes + httptest-backed registry → verify: table passes.

**S7 — Refusal classifier + limiters (red then green)**

1. Tests: classifier positive triggers failover; 9th concurrent Thaura call blocks at concurrency 8; streaming mid-stream error is error not success → verify: fail.
2. Implement `refusal.go`, `limits.go`, embed refusal Dotprompt, default Thaura limits → verify: tests pass.

**S8 — Docs and spoke verification**

1. Fill `configuration.md` Models section (chains, providers, limits, prices, env secrets). Re-open Genkit Docs URLs from `genkit.mdc`; update quirks table if anything drifted → verify: `make docs` succeeds; `scripts/check-private-terms.sh --staged` clean on doc edits.

### Tests to add

- `internal/config/config_test.go` — models section validation, secrets, env keys.
- `internal/model/fake_test.go` — scripted stream, tool call, refusal, error.
- `internal/model/chain_test.go` — failover matrix (fakes + httptest).
- `internal/model/refusal_test.go` — markers and classifier hook with fake utility model.
- `internal/model/limits_test.go` — concurrency cap.
- `internal/model/genkit_test.go`, `openai_test.go` — httptest generate/stream, mid-stream error, usage JSON fields.
- `internal/webui/webui_test.go` — already present from S1.

### Commit subjects

1. `F03 T19 S1 Land the serve_web_ui flag and placeholder static UI.`
2. `F03 T19 S2 Add the models configuration section and validation tests.`
3. `F03 T19 S3 Define the Model interface usage types and scripted fake.`
4. `F03 T19 S4 Wire Genkit OpenAI-compatible generation against httptest fakes.`
5. `F03 T19 S5 Add the raw openai-go v3 generation fallback path.`
6. `F03 T19 S6 Implement the provider chain with failover rules.`
7. `F03 T19 S7 Add refusal detection and per-provider concurrency limiters.`
8. `F03 T19 S8 Document model chains limits and prices in the configuration reference.`

### Verify commands

- `make verify`
- `go test ./internal/model/... -count=1`
- `go test ./internal/config/ -count=1`

### Risks / pitfalls

- Treating partial streamed output as success on provider error (must error after first token policy above).
- Double retry layers (Genkit client + chain) — keep `WithMaxRetries(0)`.
- Registering compat_oai plugins without keys — panic at init.
- Classifier calling `chat_chain` — must use `utility_chain` only once.
- Staging unrelated parent-tree files (f02 proof fmt, go.mdc) in S1.
- Importing Genkit `exp` or MCP plugin.
- Committing API keys or real provider URLs with secrets.

### Pause points

- none

### Out of scope

- `internal/chat`, `POST /v1/chat`, SSE, persistence tables (T20–T21).
- Astro `web/` build, `make web-build`, real embedded UI assets (T22) beyond S1 placeholder.
- Wiring `model.Chain` in `cmd/tributary/serve.go` for live provider calls (T20).
- Paid provider calls, eval prompts, F05 usage ledger storage.
- Prompt corpus for chat/understand (T20 `prompts/`).

### Execute model recommendation

- large — Genkit registry init, streaming failover semantics, httptest SSE framing, and provider quirk knobs are easy to get wrong on a smaller model.

## Test Plan

- Without T20: table tests on the chain with scripted fakes (5xx → next, 429 → backoff then next, 402 → next, empty answer → next, refusal marker → next, all fail → typed error); refusal detector table; limiter test (9th concurrent call blocks at cap 8); price table math; Genkit and raw paths against an `httptest` OpenAI-compatible server including a mid-stream error and usage fields. No real provider calls.
- Commands: `make verify`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] A generate call through the chain returns text, usage, provider and model from the first healthy fake provider
- [x] Errors and refusals from the first provider fall through to the next; an all-failed chain returns a typed error
- [x] Mid-stream errors surface as errors; concurrency caps hold
- [x] `.cursor/rules/genkit.mdc` exists with opened Docs URLs; docs site configuration reference lists model chains, limits and the price table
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

- `make verify` green (lint, unit tests, build) — 2026-12-02 close-out
- `go test ./internal/model/... -count=1` — pass
- `go test ./internal/config/ -count=1` — pass
- security: not applicable (no new untrusted HTTP surface; keys env-only)
- observability: Nothing to observe — T19 has no long-running server path; usage is recorded via `UsageRecorder` for F05

## Files Modified

- `internal/config/` models section and tests
- `internal/model/` interface, Genkit and raw backends, chain, refusal, limits, fakes
- `prompts/refusal-classifier.prompt`
- `docs/src/content/docs/reference/configuration.md`
- `tributary.example.yaml`, `go.mod`, `go.sum`
- `internal/webui/` (S1 scaffold)

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F03 T19 S1 Land the serve_web_ui flag and placeholder static UI. | c6a24c3 |
| S2 | F03 T19 S2 Add the models configuration section and validation tests. | 59227f4 |
| S3 | F03 T19 S3 Define the Model interface usage types and scripted fake. | 218ac71 |
| S4 | F03 T19 S4 Wire Genkit OpenAI-compatible generation against httptest fakes. | cef6c5b |
| S5 | F03 T19 S5 Add the raw openai-go v3 generation fallback path. | 6b476de |
| S6 | F03 T19 S6 Implement the provider chain with failover rules. | 11f4df0 |
| S7 | F03 T19 S7 Add refusal detection and per-provider concurrency limiters. | ba9b76a |
| S8 | F03 T19 S8 Document model chains limits and prices in the configuration reference. | eb9b0c3 |
| S9 | F03 T19 S9 Back off per-provider 429 before chain failover. | 66ae797 |
| S10 | F03 T19 S10 Scope verify targets to cmd and internal packages. | 1201521 |
| S11 | F03 T19 S11 Record close-out for the model layer. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

Nothing to test — `internal/model` is not wired into `serve` until T20; behavior is covered by `go test ./internal/model/... -count=1` and fakes.

Optional (requires model API keys in env and a YAML `models` section, still no `serve` wiring):

```bash
go test ./internal/model/... -count=1 -run Chain
```

Success: all chain, refusal, limiter, and httptest-backed Genkit/raw tests pass with no network.

## Learnings

- Root-owned `deploy/compose/data/` breaks `go list ./...` and golangci-lint on `./...`; verify uses `GO_PKGS` (`./cmd/... ./internal/...`) and `local-stack.mdc` / `general.mdc` operator rails.
- Per-provider 429 backoff lives in `internal/model/retry.go` before chain failover (`genkit.mdc` one retry layer).

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*
