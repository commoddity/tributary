# T22 — Web chat UI

**Status**: Pending
**Feature**: F03
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T21
**Next**: T23
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: ask → cited answer. This task proves the ask step in a browser: a user opens the app served by the `tributary` binary, types a question, watches the answer stream in, opens numbered citation cards, and returns to earlier conversations. It delivers the Astro project in `web/` (TypeScript, Yarn 4, static output), its build into `internal/webui/dist` embedded with `go:embed` and served with SPA fallback, and `make verify` extended with the web build and lint/type check. It follows T21 because it is a client of the SSE protocol; deep-link behavior (T23) and the reader view (T24) build on its citation cards.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] `web/` Astro project, TypeScript, Yarn 4 via corepack (no npm/npx/pnpm), `output: 'static'`; no analytics or third-party trackers (F03 D9, Constraint)
- [ ] `make web-build` builds `web/` and copies output into `internal/webui/dist`; `internal/webui` embeds it with `go:embed`; served by the Go server with SPA-style fallback for client routes when `http.serve_web_ui` is true, and never shadows `/v1/*`, `/mcp`, `/healthz`, `/readyz` (F03 D9; F01 D20)
- [ ] `make verify` runs the web build plus lint and type check (`astro check` or equivalent) before `go build` (F03 Quality bar; F01 D20)
- [ ] Chat view: message stream rendering `token` events incrementally, composer, `status` indicator, numbered citation markers opening cards (quote, source, author, date, deep link), `warning` and `error` display (F03 D9)
- [ ] Conversation list view backed by the T21 read endpoints (F03 D9)
- [ ] Interactive islands in vanilla TypeScript or a small UI library chosen during `/task-1-plan` (F03 D9)
- [ ] SSE over `fetch` + `ReadableStream` (POST body; `EventSource` cannot POST); how the browser presents the dev token until F04 chosen during `/task-1-plan` (F03 Constraint)
- [ ] Keyboard operable, labelled controls, visible empty/loading/error states (F03 Quality bar)
- [ ] Model output rendered without HTML injection (escape or sanitize; renderer chosen during `/task-1-plan`) (security.mdc)

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Suggested files: `web/{package.json,astro.config.mjs,tsconfig.json,src/pages/index.astro,src/lib/sse.ts,src/components/*}`, `internal/webui/{webui.go,webui_test.go}`, `Makefile` targets `web-build` and `verify`.
- Consider splitting: (a) Astro scaffold + embed + SPA fallback + verify wiring, (b) chat view + citation cards + conversation list — decide in `/task-1-plan`.
- Read `.cursor/rules/astro.mdc` (static output, islands, Yarn 4), `.cursor/rules/security.mdc`, `.cursor/rules/ci.mdc` (CI needs Node 24 + corepack for the web build).
- Pitfalls: `go:embed` fails on a missing directory — commit a placeholder in `internal/webui/dist` or guarantee build order; SSE parser must handle events split across chunks and `:` heartbeat comments; *View only covers the happy path*.
- Reference: `planning/intents/F03.md` D7, D9; docs site (T04) already uses the Astro toolchain.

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

- Without T23: Go tests for `internal/webui` (index served at `/`, unknown client route → index, `/v1/*` and `/mcp` never fall back, correct content types). Web unit tests (runner chosen during `/task-1-plan`, run via `yarn`) for the SSE parser (split chunks, heartbeats, `error`/`done`). Manual browser run on the local stack with the server's model chain pointed at a fake OpenAI-compatible endpoint: ask, stream, open a citation card, switch conversations, keyboard-only pass, error state by stopping the fake.
- Commands: `make verify` (now includes web build + lint/type check); `make web-build`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] `tributary serve` serves the web app at `/`; client routes fall back to the app; API routes are unaffected
- [ ] A question typed in the composer streams an answer with numbered citations that open cards showing quote, source, author, date and link
- [ ] The conversation list shows earlier conversations and reopens them
- [ ] Empty, loading and error states are visible and all controls work by keyboard; docs site getting-started and configuration pages describe the web app and `make web-build`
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

- 2026-12-02 (T04 close-out): `.github/dependabot.yml` has one `npm` block with `directory: "/docs"`. This task adds `/web` in the same change as `web/package.json`, switching that block to `directories: ["/docs", "/web"]` (decision "Dependabot ecosystems" in `.cursor/rules/decisions.mdc`). The docs site lives in `docs/` with its own Yarn project; `web/` does not share it.
