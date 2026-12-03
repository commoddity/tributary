# T38 — Accounts proof

**Status**: Pending
**Feature**: F05
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T37
**Next**: T39
**Layer**: L8
**Behavior change**: yes
**Irreversible**: no — unless a gap found during the walk requires an authentication/authorization change; that fix pauses for an explicit human yes.

## Description

Path: end-to-end walk (holistic proof of F05). Walk every F05 Success bullet on the local stack with the operator's local auth server: invite → sign in → chat → 21st quick answer refused → admin raises limit → next request succeeds; monthly cap pauses model calls while retrieval works; 401/403 and dev-token refusal; M2M MCP search and ingest push. Fix small gaps found; record results. Last in F05 because it needs every prior F05 task, and F07 builds per-user research state on this identity model.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] Success 1: with a local auth server, admin invites a user; the user signs in through the auth server; chat works; 21st quick answer of the day refused with a friendly message; admin raises the limit; next request succeeds (F05 D3, D4, D5, D7, D10).
- [ ] The proof signs in with the **password** connection. Email-link and passkey connections are operator configuration (F05 D3, D9), not a Tributary deliverable: the seeded local tenant creates only the database connection, and creating a passwordless connection needs a `create:connections` scope the local management client does not hold. Requiring MFA is verified to enforce (`403 mfa_required`) and is documented in the auth page; it makes the password grant unusable for scripting, so the local seed ships with it off.
- [ ] Success 2: month-to-date spend at the cap pauses model calls for everyone with a notice; search/fetch/facets/MCP keep working (F05 D7). Use a tiny configured cap, not real spend.
- [ ] Success 3: no token → 401; missing permission → 403; the dev token no longer works outside tests (F05 D2, D8).
- [ ] Success 4: M2M token with `mcp:read` can search via MCP; connector token with `ingest:write` can `push` documents; each refused with the other's token (F05 D8).
- [ ] Quality bar re-checked: router enumeration test, token table tests, reservation concurrency test, secrets only from env (F05 Quality bar).
- [ ] Docs complete for the full local auth setup (tenant, API identifier, SPA app, M2M apps for MCP/ingest/management, roles and permissions, passwordless/passkey connections) and configuration reference (F05 D9).
- [ ] Results recorded in this file (Verification) with commands and observed outcomes; gaps fixed or listed as follow-ups.

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Scope: proof and gap fixes only; touch `internal/auth`, `internal/identity`, `internal/usage`, `internal/admin`, `web/`, `docs/` only where a Success bullet fails.
- Spokes: `accounts.mdc`, `security.mdc`, `astro.mdc`, `local-stack.mdc`, `docs.mdc`, `zeroauthy.mdc`.
- Operator dependency: the local auth server runs in its own Compose project (HTTPS); agents must not start/stop/reconfigure it (local-stack.mdc inv. 2). Live-auth-server steps are human-run unless the human grants explicit permission.
- Cost: no paid model calls by agents; use the fake/cheapest configured model with a tiny cap; any real-model walk is human-run with an explicit cost cap.
- Reference: `planning/intents/F05.md` (Success, Quality bar, D1–D10).

## Execution plan (filled by /task-1-plan)

**Date:**
**Codebase snapshot:**
**Feature:** F05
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
- none planned. If a gap fix changes authentication or authorization, pause for an explicit human yes before it.

### Out of scope
- …

### Execute model recommendation
- medium/small (default) | large — rationale: …

## Test Plan

- Automated: `make verify`; `make test-integration` (ledger, reservations, usage queries); an end-to-end Go test with a fake JWKS server and fake model covering 401/403, 21st-request 429, override raise → success, cap → model paused + search 200.
- Manual (human-run, documented): full Success walk against the operator's local auth server and the local Compose stack with the sample corpus; record each bullet's command/URL and observed result.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] Every F05 Success bullet walked end to end and recorded as pass (or gap fixed and re-walked).
- [ ] Automated end-to-end test covers 401/403, daily limit 429, limit raise, cap pause with retrieval still working.
- [ ] M2M `mcp:read` search and `ingest:write` push verified; dev token refused by a running server.
- [ ] Docs updated: auth/local setup page complete and followed verbatim during the walk; configuration reference matches all F05 keys.
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F05 T38 Sn One sentence.`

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
