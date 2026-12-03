# T38 — Accounts proof

**Status**: Planned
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
| 2026-12-03 | planned | Pending | Planned | /task-1-plan (autonomous): three slices; password sign-in, scripted model, every bullet recorded with its command | |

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

**Date:** 2026-12-03
**Codebase snapshot:** `929cc68` on branch `T38-accounts-proof`, opened from `T37-admin-screen` (T37 is `✅`).
**Feature:** F05
**Execute model:** medium (default)
**Behavior change:** yes (proof and gap fixes only)
**Irreversible:** no — unless a gap found during the walk needs an auth change, which pauses.

### Size note

The task is a proof: walk every F05 Success bullet, fix small gaps, record results. It adds no
new capability. Three slices: the walk itself, the gap fixes it produces, and the docs/close-out.

### Binding choices

1. **The walk runs against the local stack with the scripted model.** No paid calls: the
   `tributary.dev.yaml` chain reports `mode: fake`, so a "21st answer" costs nothing and the
   limit path is still exercised end to end. A live-model walk stays an operator step.
2. **Sign-in is proved with the password grant and the browser.** Email-link and passkey are
   operator tenant configuration (F05 D3, D9), not a Tributary deliverable: the seeded local
   tenant creates only the database connection, and creating a passwordless one needs a
   `create:connections` scope the local client does not hold. T38's Success 1 was reworded
   accordingly.
3. **Every claim in the Verification section names the command and the observed output.** A
   bullet checked without a recorded observation does not count.
4. **Gaps that need more than a small fix become follow-ups, not scope creep.** Each is recorded
   in FUTURE.md with what it is, why, what it depends on and how to start.

### Context for executor

**Goal.** Prove F05's four Success bullets and its Quality bar on the local stack, fix small
gaps found, and record the evidence in this file.

**Key commands**
- `make auth-up`, `make dev-up-auth`, `make auth-status`
- `TRIBUTARY_DB__URL=… psql` for ledger checks
- `curl` against `http://127.0.0.1:8080` and `https://localhost:8443`
- `go test -tags integration ./internal/store/`

**Invariants**
- accounts.mdc: 401 vs 403 distinct; 429 `limit_reached` never 500; retrieval stays unmetered.
- security.mdc: no secret in a tracked file or a log line.
- local-stack.mdc: only this project's Compose services; the auth CA is gitignored.

### Steps

**S1: the walk.**

1. **Success 3 — 401, 403, dev token.** Record: no token → 401 with `WWW-Authenticate: Bearer`;
   a token lacking the route permission → 403; `TRIBUTARY_AUTH__DEV_TOKEN=x` → startup refusal.
   → verify: each command's status recorded.
2. **Success 4 — M2M.** Mint an `mcp:read` token and an `ingest:write` token. Record:
   `/mcp` accepts the first and refuses the second with 403; `PUT /v1/documents` does the
   reverse. → verify: four statuses recorded.
3. **Success 1 — invite, sign in, chat, 21st refused, admin raises, next succeeds.** Record:
   invite returns a ticket; a password token for the invited user works; set the daily limit to
   a small number through the admin API; drive that many answers; the next returns 429 with
   `resets_at`; raise the limit; the next succeeds. → verify: each step's output recorded.
4. **Success 2 — cap pauses model calls, retrieval keeps working.** Record: set the cap to 0;
   chat answers 429 `limit_reached`; `/v1/search`, `/v1/facets`, `/v1/documents/{id}` and
   `/mcp` still answer. → verify: recorded.
5. **Quality bar.** Record: the router enumeration test fails on a route with no permission
   (prove by temporarily removing one); the token table tests cover bad signature, iss, aud,
   exp, nbf, non-RS256; the reservation concurrency test admits exactly the cap; no secret in
   `git ls-files`. → verify: each proven and reverted.
6. → verify: `make verify` green throughout.

**S2: gap fixes.**

7. Fix whatever the walk exposes, one commit per fix, each with a test that failed first.
   → verify: every fix has a red-then-green test.

**S3: docs and close-out.**

8. Confirm the auth page covers the full local setup (tenant, API identifier, SPA app, M2M for
   MCP/ingest/management, roles and permissions, MFA) and that the configuration reference
   matches the routes. → verify: `make docs`.
9. Record every result in **Verification**, fill **Manual test**, run the dialectic, mark INDEX
   `✅`. → verify: `make verify` green.

### Tests to add
- A gap fix adds a test that failed first; the walk itself is recorded evidence, not a test.
- `cmd/tributary/routes_test.go` already proves the enumeration; the walk re-proves it by
  removing a permission temporarily.

### Commit subjects
1. `F05 T38 S1 Record the accounts proof plan.`
2. `F05 T38 S2 Prove the four accounts success paths.` (or one commit per gap fix)
3. `F05 T38 Sn Fix <the gap the walk found>.`
4. `F05 T38 Sn Record close-out for the accounts proof.`

### Verify commands
- `make verify`
- `make test-integration`
- `make docs`

### Risks / pitfalls
- **A checked bullet with no recorded observation is not proof.** Every line in Verification
  names a command and its output.
- **The fake model still costs nothing but still meters.** Confirm `cost_usd` is 0 and the daily
  count still increments, or the limit proof is meaningless.
- **The cap set to 0 must not break retrieval.** That is the whole point of Success 2.
- **Do not leave the cap or a user's limit changed.** Restore them at the end of the walk.

### Pause points
- none, unless a gap needs an auth or authorization change: that pauses for an explicit yes.

### Out of scope
- Email-link and passkey sign-in (operator tenant configuration; recorded as such).
- A live-model walk (operator step with a cost cap).

### Execute model recommendation
- medium. Mostly recording evidence, with small targeted fixes.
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
| S1 | F05 T38 S1 Record the accounts proof plan. | — |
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
