# T19 — Model layer

**Status**: Pending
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

## Requirements

- [ ] `Model` interface in `internal/model` (generate + stream, tools, structured output) over Genkit Go v1.14+ stable APIs only (`genkit.Init`, `genkit.Generate`/streaming, tools, Dotprompt, OpenTelemetry); no `exp` packages, no Genkit MCP plugin (F03 D1)
- [ ] Providers: `compat_oai` `deepseek`, `kimi`, `zai`, and generic `OpenAICompatible{Provider, APIKey, BaseURL}` for Thaura and any other compatible endpoint; optional `anthropic`, `googlegenai`; keys from env only (F03 D1)
- [ ] Raw `openai-go` v3 path (`option.WithBaseURL`) behind the same interface for steps a Genkit quirk blocks (F03 D1)
- [ ] Provider quirks handled and verified against docs during `/task-1-plan`: `reasoning_content` round-trip with tools (DeepSeek, Kimi); Z.ai `tool_stream` extra field, no forced `tool_choice`; Thaura 60 rpm / 8 concurrent / HTTP 402 / mid-stream errors; tool results as structured objects (upstream issue #5310) (F03 D2)
- [ ] Ordered chain per role (`chat`, `utility`) in config; next provider on network error, 5xx, 402/429 after backoff, empty/near-empty answer, refusal markers, or refusal phrasing flagged by a small classifier prompt (F03 D3)
- [ ] Per-provider concurrency and rate limiters from config (F03 D3)
- [ ] Every call returns usage (input, output, reasoning, cached tokens), provider, model; cost from a configurable price table; a `UsageRecorder` interface for F04's ledger (F03 D4)
- [ ] Mid-stream provider error is an error, never a finished answer (harness.mdc)
- [ ] Fake `Model` (scripted tokens, tool calls, errors, refusals) for downstream tests; no network in unit tests (F03 Quality bar)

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

**Date:**
**Codebase snapshot:**
**Feature:** F03
**Execute model:** medium/small (default) | large (only if justified)
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- …

### Steps
1. … → verify: …
2. Behavior change: failing test → verify: it fails for the intended reason
3. Implementation → verify: the test passes

### Tests to add
- …

### Commit subjects
1. `Fnn Tnn S1 One imperative sentence.`

### Verify commands
- `make verify`

### Risks / pitfalls
- …

### Pause points
- none

### Out of scope
- …

### Execute model recommendation
- medium/small (default) | large — rationale: …

## Test Plan

- Without T20: table tests on the chain with scripted fakes (5xx → next, 429 → backoff then next, 402 → next, empty answer → next, refusal marker → next, all fail → typed error); refusal detector table; limiter test (9th concurrent call blocks at cap 8); price table math; Genkit and raw paths against an `httptest` OpenAI-compatible server including a mid-stream error and usage fields. No real provider calls.
- Commands: `make verify`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] A generate call through the chain returns text, usage, provider and model from the first healthy fake provider
- [ ] Errors and refusals from the first provider fall through to the next; an all-failed chain returns a typed error
- [ ] Mid-stream errors surface as errors; concurrency caps hold
- [ ] `.cursor/rules/genkit.mdc` exists with opened Docs URLs; docs site configuration reference lists model chains, limits and the price table
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `Fnn Tnn Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

*(Filled by `/task-2-execute`; re-confirmed by `/task-3-complete`)*

## Files Modified

*(Filled by `/task-2-execute`)*

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| | | |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

*(Filled by `/task-3-complete` — runnable commands and what to look for, or
`Nothing to test — <why>`)*

## Learnings

*(Filled by `/task-3-complete` / dialectic — link rule entries)*

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*
