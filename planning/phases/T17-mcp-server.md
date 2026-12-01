# T17 — MCP server

**Status**: Pending
**Feature**: F02
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T16
**Next**: T18
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no

## Description

Delivers `internal/mcp`: a stateless streamable-HTTP MCP server at `POST /mcp` built on the official Go SDK, exposing four read-only tools (`search`, `fetch`, `expand`, `list_facets`) over the same `Retriever` and policy helper as the HTTP API, behind the shared auth middleware. It follows T16 because the `Retriever` is complete there, and is the last F02 surface before the holistic proof (T18).

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] `github.com/modelcontextprotocol/go-sdk` v1.9+, streamable HTTP at `POST /mcp` with `Stateless: true` and JSON responses; protocol 2026-07-28 (`server/discover`) with 2025-11-25 compatibility as the SDK provides (F02 D10)
- [ ] `search`: `query` + optional filters → results with `id`, `title`, `url` (deep link), `snippet`, `locator`, `score`, `kind`, `source`, `date`; structured content plus the same JSON as text (F02 D10)
- [ ] `fetch`: `id` → `{id, title, text, url, metadata}`; `offset`/`max_chars` paging with `next_offset`; policy-trimmed (F02 D8, D10)
- [ ] `expand`: `chunk_id` → reading unit with locator, policy-trimmed; `list_facets`: topics, sources, kinds, date range (F02 D10)
- [ ] All tools annotated read-only with neutral descriptions; tool arguments validated with the same limits as T16 (F02 D10, Quality bar)
- [ ] Config `mcp.name` (default `tributary`) and `mcp.instructions` (generic search → fetch workflow and citation expectations) (F02 D10)
- [ ] Bearer token through the shared `internal/auth` middleware (dev token now) (F02 D10)

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Suggested files: `internal/mcp/{server.go,tools.go,tools_test.go,http_test.go}`; mount in `internal/server`.
- Read `.cursor/rules/mcp-go-sdk.mdc` (stateless handler options, tool annotations, in-memory transport, protocol versions). Re-open its Docs URL before relying on an API detail.
- Read `.cursor/rules/retrieval.mdc`, `.cursor/rules/security.mdc`, `.cursor/rules/go.mdc`.
- Pitfalls: the SDK's typed tool handlers infer JSON Schema from Go structs — keep argument structs explicit and bounded; stateless mode means no per-session state; auth middleware must wrap the SDK handler, not run inside a tool.
- Reference: `planning/intents/F02.md` D10, D11; MCP specification 2026-07-28.

## Execution plan (filled by /task-1-plan)

**Date:**
**Codebase snapshot:**
**Feature:** F02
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

- Without T18: SDK in-memory transport tests with a fake `Retriever` — list tools (four, read-only annotations), call each tool, invalid arguments → tool error, `fetch` pages to exhaustion, policy table per value on `fetch`/`expand`. HTTP tests via `httptest` + SDK client over streamable HTTP: missing token → 401, valid token → tool call succeeds, configured name/instructions returned. Optional integration (`//go:build integration`) against the sample corpus.
- Commands: `make verify`; `make test-integration`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] An MCP client lists and calls `search`, `fetch`, `expand` and `list_facets` over `POST /mcp`
- [ ] `fetch` pages through a long book section with `next_offset`, trimmed per `display.full_text`
- [ ] Requests without a valid bearer token are rejected
- [ ] `.cursor/rules/mcp-go-sdk.mdc` exists with an opened Docs URL; docs site MCP tools reference page and configuration reference updated (client setup example included)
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
