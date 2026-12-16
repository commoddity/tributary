# T07 — F01 proof

**Status**: InProgress
**Feature**: F01
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T06
**Next**: T08
**Layer**: L8
**Behavior change**: no
**Irreversible**: yes

## Description

Path: admin invites a user, hands over the ticket URL, the invitee sets a password and
signs in, the admin sets the user's DeepSeek key, and a metered call runs with it — end
to end against the real local ZeroAuthy stack. This task also reviews sign-in rate-limit
and password policy for cheap config hardening and updates the self-hosting docs for
admin-only onboarding, the ticket handoff, and the limits UI.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F01 intent | |
| 2026-12-16 | planned | Pending | Planned | execution plan filled on v0b-F01-T07-f01-proof | |
| 2026-12-16 | started | Planned | InProgress | execution started | |

## Requirements

- [ ] Manual walkthrough on the local stack: admin invite → ticket URL → invitee sets
      password and signs in → admin sets the user's DeepSeek key → a metered call uses
      that key; spend is recorded against the subject.
- [ ] A user with no key is refused with a clear message; an invited user's role and
      limits behave as configured in the admin screen.
- [ ] Sign-in rate-limit and password-policy settings are reviewed and cheap config
      hardening applied (any auth-setting change pauses for explicit human yes).
- [ ] Self-hosting auth docs describe the admin-only onboarding policy, the ticket
      handoff, the sign-up guard, and the limits UI; gaps found while walking the path
      are fixed here rather than deferred.
- [ ] `make verify-all` green.

## Verification

- `make verify-all` green.
- The walkthrough is recorded in this task's completion notes (no secrets in the record).
- Definition of done: `planning/checklists/definition-of-done.md`.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F01 T07 S1 Record the F01 proof plan. | `f09b31d` |
| S2 | V0B F01 T07 S2 Add role and limit controls to the admin view. | — |

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-16
**Codebase snapshot:** after T06 (`fede845`), branch `v0b-F01-T07-f01-proof`. Prior tasks T01–T06 are ✅: startup sign-up guard + seed `disable_signup: true`, encrypted per-user provider keys, admin invite/key endpoints + view metadata, per-subject DeepSeek key chain resolution (`model.ErrSubjectKeyMissing` → clarify SSE `key_missing` / research HTTP 400 `key_missing`), prompt-sized clarify reservations, per-subject monthly cap + spend. Running local stack: `tributary-auth-zeroauthy-1`, `tributary-tributary-1`, `tributary-web-1`, `tributary-db-1` healthy (`/healthz` 200 on `:8080` and `https://localhost:8443`).
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F01 (stage-local id)
**Task:** T07
**Behavior change:** yes (AdminView role/limit controls; docs + auth review)
**Irreversible:** yes (auth-server config edits pause for explicit human yes)

### Context for executor

Goal: prove F01 end to end on the real local ZeroAuthy stack without calling a paid API, fix gaps found while walking the path in this task, review sign-in rate-limit and password policy for cheap config hardening, and make the self-hosting auth docs match what ships.

**Reality check / gaps found while planning:**

1. **AdminView controls gap.** `frontend/src/views/AdminView.vue` declares `setRole?` and `setLimits?` props and `AdminPage.vue` passes `setUserRole` and `setUserLimits`, and `docs/src/content/docs/self-hosting/auth.md` says the admin screen has "a role select, per-user daily limits" — but the template only renders static text (`<td>{{ u.role || '—' }}</td>`, `<td>{{ daily_quick_limit }} …</td>`). The role select, per-user daily-limit input and save actions must be rendered and tested in S2.
2. **`setLimits` prop shape.** `AdminView.vue` currently types `setLimits?: (id: string, limits: { daily_quick?: number }) => Promise<void>`, while `frontend/src/lib/admin.ts` `setUserLimits` also accepts `daily_research?: number`. Keep the view prop to `{ daily_quick?: number; daily_research?: number }` and send both fields (the admin row shows `daily_quick`; an empty/0 field means default per the API). Do not add a new page.
3. **Running auth container is stale for sign-up.** `tributary-auth-zeroauthy-1` has been up 3 days, started before T01 added `disable_signup: true` to `docker/auth/seed.yaml`; its live connection list still reports `disable_signup: false`. Restarting the auth stack (`make auth-up`, which restarts the API to reload JWKS) applies the committed seed. Note: `make auth-down && make auth-up` resets `memory://` data (seed users recreated).
4. **Sign-in rate-limit and password policy defaults (unverified against binary strings unless noted; official zeroauthy docs opened this session):**
   - zeroauthy server defaults: `security.login_max_attempts: 10`, `security.login_lockout_seconds: 900`; attack-protection brute-force default is 10 failures / 30-day block (docs/attack-protection.md); general Authentication API token-bucket rate limit `security.rate_limit` (default 50 req/s, burst 200 per group/IP/tenant); connection `options.brute_force_protection: true` is the default (live connection confirmed). Default password policy for database connections: complexity `min_length: 8`, `character_type_rule: all` (all four character types), `identical_characters: allow`, `sequential_characters: allow`, dictionary/history/profile_data `active: false` (live connection confirmed).
   - **Cheap config hardening candidate** for `docker/auth/seed.yaml` `Username-Password-Authentication` connection options (S4 — PAUSE for explicit human yes before editing): raise `password_options.complexity.min_length` from 8 to 12 (local seed users already use 20+ char passwords), and optionally enable dictionary/history checks only if zeroauthy's seed schema accepts them. If the seed schema rejects an option, record the attempt and fall back to documenting the defaults. Do not change client/tenant auth behavior beyond the connection password policy, and never touch auth-server settings outside this project.
   - **No change without yes:** if the human answers no in S4, record the reviewed defaults in docs and skip the seed edit. The rating/pause decision must be explicit in the task Notes.
5. **Auth docs gaps** in `docs/src/content/docs/self-hosting/auth.md`: missing explicit admin-only onboarding policy statement (no public sign-up), ticket handoff steps (operator copies the one-time link; invitee sets password and signs in), sign-up guard description (partially present, verify it names `disable_signup: true` and fail-closed behavior), limits UI description (must match S2 controls: role select, per-user daily limit, monthly cap), duplicated "month-to-date spend" wording around the admin screen paragraph, and a section for sign-in rate-limit/password policy review outcomes.

**Binding choices for this task:**

- **Local stack walkthrough (S3):** run against the already-running local stack, restart auth if needed to apply seed. Use the local admin (management API) client and local user token flow; no paid model call. For the metered call, point the DeepSeek provider at a local fake HTTP endpoint (or verify the existing `model` tests + admin/usage integration proof) rather than calling a paid API. Record every step's observable result (HTTP status/JSON/UI text), never write real API keys, live ticket URLs, or session tokens in the task file or docs; redact ticket values to `https://localhost:8443/…` placeholder. If the local stack cannot run the metered call without a paid API, the walkthrough proves invite → ticket URL → invitee sets password and signs in → admin sets key → user with no key refused clearly → role/limits configured in admin screen behave; the metered-call-with-subject-key proof is covered by unit/integration tests (`TestSubjectKey*`, clarify refusal tests).
- **Role/limits UI (S2):** implement in `AdminView.vue` only; add role `<select>` per user with `data-testid="user-role-${u.id}"`, limit `<input type="number" min="0">` per user with `data-testid="user-limit-${u.id}"` and save button `data-testid="user-limit-submit-${u.id}"`; role change calls `setRole(u.id, role)` and reloads; save calls `setLimits(u.id, { daily_quick: n })` and reloads. Empty/0 means default (server treats 0 as default). Errors surface as a redacted message (never raw provider text). Do not render controls when the optional prop is absent.
- **Auth config hardening (S4):** before editing `docker/auth/seed.yaml`, call `AskQuestion` with the exact proposed edit and risk; wait for an explicit human yes in the same chat. In autonomous `/build-entire-feature`, end the run with `NEEDS_HUMAN` with question + options instead of editing. After edit, restart auth stack and verify the live connection shows the hardened policy; add/extend `TestCompose_authSeedDisablesSignUp` if the seed shape changes.
- **Docs (S4/S5):** update `docs/src/content/docs/self-hosting/auth.md` in place (no new page needed unless a gap requires it); ensure "Public sign-up guard", "The admin screen", new "Onboarding policy and ticket handoff" and "Sign-in limits and password policy" content is accurate; fix the duplicate spend sentence.
- **Walkthrough record (S3):** record in `T07-f01-proof.md` Notes/Verification as a redacted table (step, command or UI action, observable result). Do not include secrets.

### Steps

1. **Plan commit (S1).** Write this execution plan and set Status `Planned`, INDEX row `InProgress` when execute starts (per task-2-execute) or keep index update in S1 as previous tasks did. → verify: `git diff` only touches `planning/v0-beta/phases/F01/T07-f01-proof.md` and `planning/v0-beta/phases/INDEX.md`; `grep -n 'Planned' planning/.../T07-f01-proof.md`.

2. **AdminView role + limits controls (S2).** Add failing tests in `frontend/src/views/AdminView.test.ts`: (a) role select renders with current role and calling it with a new role invokes `setRole('auth0|a', 'researcher')`; (b) per-user daily limit input renders current `daily_quick_limit`, submitting a new value invokes `setLimits('auth0|a', { daily_quick: 7 })`; (c) controls absent when props omitted. Run `yarn --cwd frontend test src/views/AdminView.test.ts` and see failure. Implement in `frontend/src/views/AdminView.vue` (props type widen, handlers, template). → verify: `make web-test` or scoped vitest green; `make verify` green.

3. **Local stack walkthrough (S3).** Restart auth stack so seed's `disable_signup: true` is live: `make auth-up` (verify `GET /api/v2/connections` shows `disable_signup: true` via management token; do not print token). Exercise with the local stack (admin sign-in via `tributary-admin` management client or UI admin): admin invites a throwaway test user through `POST /v1/admin/users` (uses local API; verify response has `ticket` and user appears in `GET /v1/admin/users`), hand ticket to invitee flow (fetch ticket URL with curl to confirm it resolves; do not log full ticket, redact to prefix), invitee sets password via ticket and signs in (use `tributary-local-user` password grant or browser flow; verify token has configured role permission), admin sets user's DeepSeek key via `PUT /v1/admin/users/{id}/key` with a non-secret synthetic `sk-...` format test key and verifies metadata only in `GET /v1/admin/users`; verify a user with no key gets the clear refusal (`key_missing` message) from a metered endpoint without a paid API; verify role/per-user daily limit changes in admin screen reflect in behavior (e.g., role change changes token permissions; daily limit override appears in admin users row and governs a local limiter check where possible without paid API). Remove the throwaway user afterwards if possible (`DELETE /api/v2/users/{id}` via management API with existing scopes — check scopes allow delete; if not, record leave-as-seed-reset on `make auth-down`). Record redacted results in `T07-f01-proof.md` Verification/Notes (no secrets/tokens/ticket URLs). → verify: each step's expected HTTP/UI result recorded; no paid API called; no secret in record.

4. **Auth rate-limit/password-policy review + docs (S4).** Write the review findings and docs updates in `docs/src/content/docs/self-hosting/auth.md` (onboarding policy, ticket handoff, sign-up guard, limits UI, sign-in rate-limit/password policy defaults + hardening outcome, duplicate spend fix). For the seed hardening candidate: **PAUSE** — call `AskQuestion` with the proposed `docker/auth/seed.yaml` change (`password_options.complexity.min_length: 12` etc.) and risk/options; wait for explicit yes. If yes: edit `docker/auth/seed.yaml`, restart auth stack, verify live policy; extend `TestCompose_authSeedDisablesSignUp` or add seed-shape test if useful. If no: record decision in task Notes and docs. → verify: `make verify` green; docs grep shows no stale duplicate; auth docs describe all four required topics.

5. **Close-out (S5, task-3-complete).** Run `make verify-all` (verify + test-integration + test-e2e) and see green; fill Verification, Manual test, Dialectic, DoD; mark `T07` ✅ in INDEX and task Done; commit close-out. Then proceed to feature finish sequence (`planning/v0-beta/learnings/F01.md`, claim check, `/audit-rules`, `make verify-all`, push proof branch, open PR).

### Tests to add

- `frontend/src/views/AdminView.test.ts`: role select renders + calls `setRole`; per-user daily limit input renders + calls `setLimits`; controls hidden when props absent.
- `backend/cmd/tributary/compose_stack_test.go`: extend seed test if auth seed gains `password_options` hardening; otherwise no Go test change.
- Walkthrough is manual on local stack (recorded); no paid API in tests. Existing F01 tests cover `key_missing` refusal and per-subject key usage.

### Commit subjects

1. `V0B F01 T07 S1 Record the F01 proof plan.`
2. `V0B F01 T07 S2 Add role and limit controls to the admin view.`
3. `V0B F01 T07 S3 Record the local auth walkthrough.`
4. `V0B F01 T07 S4 Document the auth hardening review.`
5. `V0B F01 T07 S5 Record close-out for the F01 proof.`

### Verify commands

- `make verify`
- `make verify-all` (before feature PR)
- Scoped: `yarn --cwd frontend test --run src/views/AdminView.test.ts`

### Risks / pitfalls

- **Irreversible pause:** any edit to `docker/auth/seed.yaml` (auth-server config) requires explicit human yes via `AskQuestion`; in autonomous mode return `NEEDS_HUMAN` with risk + options instead of editing. Do not change auth settings other than the connection password-policy candidate after yes.
- **No paid APIs:** never pass a real DeepSeek/DeepInfra/Voyage key or call paid endpoints; synthetic `sk-...` key format passes validation only (`^sk-[A-Za-z0-9_-]{20,}$`) and must not be logged in full; use redacted placeholders in task docs.
- **No secrets in record:** ticket URL contains a one-time token; redact host/path prefix and never commit full ticket, bearer token, management client secret, or session cookie.
- **Restarting auth stack** resets `memory://` users; `make auth-up` also restarts API when running to reload JWKS. Do not touch other projects' containers.
- **AdminView test fixtures** include both users with `setRole`/`setLimits` async stubs; keep existing tests passing. Role select values must use the existing `roles` list `['reader', 'researcher', 'admin']`; if current role is empty, select shows default/blank safely.
- `make lint-comments` bans inline comments in `.vue`/`.ts`; keep new code comment-free (the existing file has one allowed comment in `catch`; do not add more).
- The docs file has a duplicate "month-to-date spend" phrase on the admin screen paragraph; fix it while updating.
- `auth-bootstrap.sh` assigns roles for seed users only (reader@example.test/admin@example.test); a new invited user's role is assigned by `POST /v1/admin/users` through the API.

### Pause points

- **Pause 1 (S4):** Editing `docker/auth/seed.yaml` connection `password_options` (auth-server sign-in/password policy). Auth changes are irreversible per hub/intent; stop, present exact change and options via `AskQuestion`, wait for explicit yes. If no, document the reviewed defaults and skip the edit.
- **Pause 2 (S3, only if needed):** Restarting the local auth stack with `make auth-up` resets ephemeral `memory://` auth users (not destructive to tracked state). Running it is part of local stack operation; if the walkthrough requires deleting a throwaway auth user and the management client lacks delete scope, avoid destructive calls and rely on `make auth-down` reset instead.
- Any finding that requires touching a container outside this project or changing auth authorization behavior must pause.

### Out of scope

- New admin pages, self-service sign-up, invitation email delivery, MFA/passkeys/social login changes beyond existing seed, payments/billing, production VPS deployment, changing limits defaults (`daily_quick` 20, `daily_research` 1, `monthly_cap_usd` 20), paid API evaluation runs.
- Editing product code beyond `AdminView.vue` / tests and docs unless the walkthrough reveals a concrete gap that blocks the F01 acceptance criteria.

## Notes

- This proof task is the feature's push branch for `/task-3-complete` /
  `/build-entire-feature`; it touches auth settings (`Irreversible: yes`), so pause for
  explicit human yes before any auth-config edit.
- Do not record real API keys, ticket URLs with live secrets, or session tokens in the
  walkthrough record.
