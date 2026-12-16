# T07 — F01 proof

**Status**: Done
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
| 2026-12-16 | done | InProgress | Done | make verify-all green; docs and seed hardening committed | |

## Requirements

- [x] Manual walkthrough on the local stack: admin invite → ticket URL → invitee sets
      password and signs in → admin sets the user's DeepSeek key → a metered call uses
      that key; spend is recorded against the subject.
- [x] A user with no key is refused with a clear message; an invited user's role and
      limits behave as configured in the admin screen.
- [x] Sign-in rate-limit and password-policy settings are reviewed and cheap config
      hardening applied (any auth-setting change pauses for explicit human yes).
- [x] Self-hosting auth docs describe the admin-only onboarding policy, the ticket
      handoff, the sign-up guard, and the limits UI; gaps found while walking the path
      are fixed here rather than deferred.
- [x] `make verify-all` green.

## Verification

- `make verify-all` green: golangci-lint + comment/boundary/subject/e2e checks + `go test ./...` + web lint/build + `make test-integration` + 16 Playwright e2e tests passing.
- Local ZeroAuthy walkthrough recorded in Notes (redacted): invite → ticket → password set → invitee sign-in → role/limits behave → keyless refusal (`400 key_missing`) → key set → metered call used the user's stored key and spend recorded against the subject.
- Live auth connection verified after approved seed hardening: `disable_signup: true`, `brute_force_protection: true`, `password_options.complexity.min_length: 12`.
- Docs updated in `docs/src/content/docs/self-hosting/auth.md` (onboarding policy and ticket handoff, sign-up guard, limits UI, sign-in limits/password policy, duplicate-spend fix).
- Definition of done: `planning/checklists/definition-of-done.md` — accepted. Security: reviewed (`planning/checklists/security.md`); raw keys never returned by read routes or logged; ticket URLs redacted in records; seed edit paused for explicit human yes. Observability: key refusal logged as `key_missing` on clarify and existing admin/usage logging unchanged.

## Manual test

Run on the local stack without paid APIs. Walkthrough table is in Notes. Results: admin invite returned `201` with redacted ticket; invitee set password and signed in as `reader` (403 on research); role change replaced `reader` with `researcher`; limits override appeared in admin row; keyless research refused `400 key_missing` and cancelled the job; synthetic key stored metadata-only; metered research against a local fake DeepSeek endpoint used the stored subject key and recorded spend against the subject.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F01 T07 S1 Record the F01 proof plan. | `f09b31d` |
| S2 | V0B F01 T07 S2 Add role and limit controls to the admin view. | `fe61096` |
| S3 | V0B F01 T07 S3 Fix the role replacement and keyless research refusal. | `d2fafc6` |
| S4 | V0B F01 T07 S4 Record the local auth walkthrough. | `f83d9f4` |
| S5 | V0B F01 T07 S5 Document the auth hardening review. | `5da3847` |
| S6 | V0B F01 T07 S6 Record close-out for the F01 proof. | `29fc988` |
| S7 | V0B F01 T07 S7 Write the F01 study note. | `1f82904` |
| S8 | V0B F01 T07 S8 Cover the remaining auth and key claims with tests. | `0c94c45` |
| S9 | V0B F01 T07 S9 Correct the auth policy claim in the docs. | `c440440` |
| S10 | V0B F01 T07 S10 Route the provider key package to its spoke. | — |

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

### Local stack walkthrough (S4, 2026-12-16)

Run against the real local stack (ZeroAuthy on `https://localhost:8443`, API on
`:8080`, ParadeDB on `:5432`) with the API container rebuilt from `d2fafc6` and
`00028_user_provider_keys.sql` applied. No paid API called; all ticket URLs, tokens,
and keys below are placeholders.

| Step | Action | Observable result |
| ---- | ------ | ----------------- |
| Signup guard | `GET /api/v2/connections` (management token, redacted) | `Username-Password-Authentication` reports `disable_signup: true` and `options.brute_force_protection: true` (server default) |
| Signup guard | `POST /dbconnections/signup` for a new email | `400 {"error":"invalid_signup","error_description":"sign-up is disabled for this connection"}` |
| Admin invite | `POST /v1/admin/users` `{"email":"walk-…@example.test","role":"reader"}` with admin user token | `201` with `id: auth0|…` and `ticket: https://localhost:8443/…` (redacted); `GET /v1/admin/users` lists the user as `reader`, `daily_quick_limit: 20`, `limit_is_override: false`, `key: null`, `spend_usd: 0` |
| Ticket handoff | `GET` ticket URL (with `za_reset` cookie jar) | `200` password form at `/u/reset-password` with hidden `ticket` + `csrf` fields |
| Password set | `POST /u/reset-password` with new password | `200` page title `Password changed · Tributary (local)` |
| Invitee sign-in | password grant on `tributary-local-user` | `200`; access token for `reader` carries `permissions: ["chat:use"]` only |
| Role gate | `POST /v1/research` as `reader` | `403 {"error":"forbidden","message":"token lacks the required permission"}` |
| Role change | `PUT /v1/admin/users/{id}/roles` `{"role":"researcher"}` | `204`; ZeroAuthy `GET /api/v2/users/{id}/roles` returns only `["researcher"]` (old role removed); new token carries `chat:use` + `research:run` |
| Limits override | `PUT /v1/admin/users/{id}/limits` `{"daily_quick":7,"daily_research":2}` | `204`; admin row shows `daily_quick_limit: 7`, `limit_is_override: true` |
| No key refusal | `POST /v1/research` as keyless `researcher` | `400 {"error":"key_missing","message":"add a DeepSeek API key in the admin panel before starting research"}`; created job is cancelled and its reservation released |
| Key set | `PUT /v1/admin/users/{id}/key` with synthetic `sk-test-…` key | `200 {"provider":"deepseek","label":"walkthrough key","last4":"0001"}`; admin list shows metadata only (no raw key; raw key absent from API logs); malformed key returns `400 invalid_key` |
| Sign-in limits / password policy review | `GET /api/v2/connections` after `make auth-down && make auth-up` with approved seed | `disable_signup: true`, `options.brute_force_protection: true` (server default), `password_options.complexity.min_length: 12` |
| Metered call | API pointed at a local fake DeepSeek endpoint; keyed `researcher` creates research | `200` plan created; fake received 1 `chat/completions` call with the user's stored key (suffix `0004`), not the instance env key; `GET /v1/admin/spend` records non-zero `spend_usd` against that subject (`outstanding_usd: 0`) |

Gaps found and fixed while walking the path:
- `Management.SetRoles` deleted the new roles instead of the user's existing memberships, so a role change appended rather than replaced; now reads current roles and removes them before assigning the target role (`backend/identity/management.go`, test in `management_test.go`).
- A keyless research start wrapped `ErrSubjectKeyMissing` with `%v` into `422 plan_invalid` and retried the planner, leaving a planning job behind; now the planner does not retry a missing key, `Service.start` cancels the job and returns the sentinel, and the route answers `400 key_missing` (`backend/research/planner.go`, `service.go`, tests in `planner_test.go`/`service_test.go`).
- The running local API container predated T02–T06 and lacked `TRIBUTARY_KEYS__ENCRYPTION_KEY`; rebuilt with a local gitignored `.env.local` secret and applied migration 00028.
- Throwaway walkthrough users (`walk-*`, `meter*`) remain in the auth server's in-memory store; `make auth-down` / next auth start resets them.

### Auth rate-limit and password-policy review (S5)

Reviewed live local connection `Username-Password-Authentication`:
- `disable_signup: true` (fail-closed startup guard in the API).
- `brute_force_protection: true` (auth-server throttling; no separate Tributary limiter).
- `password_options.complexity.min_length` defaulted to 8, `character_type_rule: all`,
  dictionary/history inactive.

**Pause decision:** explicit human yes obtained via `AskQuestion` before editing
`docker/auth/seed.yaml`. Applied `password_options.complexity.min_length: 12` on the
connection, added the seed-shape assertion in
`TestCompose_authSeedDisablesSignUp`, recreated the auth stack (`make auth-down && make
auth-up`, which also restarts the API for new signing keys), and verified the live
connection reports `min_length 12`. Dictionary/history checks were left off (not needed
for a cheap local hardening and not verified accepted by the seed schema).

Docs updated in `docs/src/content/docs/self-hosting/auth.md`: new "Onboarding policy and
ticket handoff" and "Sign-in limits and password policy" sections, sign-up guard updated,
admin screen paragraph de-duplicated and matched to the S2 controls, and `key_missing`
refusal behavior documented. No throwaway auth users remain after the auth reset.
