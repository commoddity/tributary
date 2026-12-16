# T03 — Admin endpoints and view for user provider keys

**Status**: Done
**Feature**: F01
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T02
**Next**: T04
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: an admin invites a user and optionally pastes that user's DeepSeek API key, then
replaces it later. `POST /v1/admin/users` accepts an optional DeepSeek key in the invite
payload, and `PUT /v1/admin/users/{id}/key` sets or replaces a user's key. User read
endpoints return metadata only (last4, label), never the key, hash, or ciphertext. The
admin screen gains the key inputs and a key-metadata column, and the OpenAPI spec is
updated.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F01 intent | |
| 2026-12-16 | planned | Pending | Planned | execution plan filled | |
| 2026-12-16 | started | Planned | InProgress | execution started | |
| 2026-12-16 | executed | InProgress | InProgress | all slices committed, verify green | |
| 2026-12-16 | completed | InProgress | Done | verify green, definition of done applied | |

## Learnings

Nothing to capture — session was routine.

## Manual test

1. Start the local stack with `TRIBUTARY_KEYS__ENCRYPTION_KEY` set (`openssl rand -base64 32`).
2. As an admin, invite a user with `key` and `label`: the response returns `ticket` and
   never the key; `GET /v1/admin/users` shows `key: {provider, label, last4}`.
3. `PUT /v1/admin/users/{id}/key` with a new `sk-...` key returns metadata only; an invalid
   key returns 400 `invalid_key` with no key in the body or logs.
4. Open `/admin` as admin: invite form shows key/label inputs, the users table shows the
   key column, and the per-user replace-key form clears after saving.

## Files Modified

- `backend/database/queries/provider_keys.sql`
- `backend/database/sqlc/provider_keys.sql.go` (regenerated)
- `backend/database/store/provider_keys.go`
- `backend/database/store/provider_keys_integration_test.go`
- `backend/admin/provider_keys.go` (new)
- `backend/admin/writes.go`, `backend/admin/writes_test.go`
- `backend/admin/admin.go`, `backend/admin/admin_test.go`
- `backend/server/routes.go`
- `backend/openapi.yaml`
- `backend/cmd/tributary/main.go`
- `frontend/src/lib/admin.ts`
- `frontend/src/views/AdminView.vue`, `frontend/src/views/AdminView.test.ts`
- `frontend/src/views/AdminPage.vue`
- `docs/src/content/docs/reference/configuration.md`
- `docs/src/content/docs/self-hosting/auth.md`

## Requirements

- [x] `POST /v1/admin/users` accepts an optional DeepSeek key in the invite body, stores
      it through the T02 store against the new user's id, and still returns the ticket
      URL; an invalid key rejects the invite with the validation error.
- [x] `PUT /v1/admin/users/{id}/key` sets or replaces a user's key and returns metadata
      only; the route is admin-gated like the other `/v1/admin/*` routes.
- [x] User list/read responses include key metadata (last4, label) and never the key,
      hash, or ciphertext; no handler logs the submitted key.
- [x] `AdminView.vue` gains an optional key field on the invite form, a replace-key
      action, and a key-metadata column; `backend/openapi.yaml` documents both payloads
      and the new route.
- [x] Tests: handler tests for invite-with-key, replace-key, invalid-key rejection,
      and that responses/logs never contain the key; `make verify` green.

## Verification

- `make verify` green; the admin screen builds and its tests pass.
- `make test-integration`: store provider-key list test passes against Compose DB.
- `yarn --cwd frontend vitest run src/views/AdminView.test.ts`: 11 passed.
- Key-leak tests plant `sk-test-planted-*` strings and assert neither response bodies nor
  captured JSON logs contain them.
- Definition of done: `planning/checklists/definition-of-done.md`.
- Security checklist: secrets stay out of logs/responses (planted-key tests); input
  validated via `keys.ValidateDeepSeekKey` before use; admin routes gated by `auth.AdminManage`;
  bound sqlc parameters; no new deps; no destructive changes; revertable.
- Observability: set_key logs success and failure with operation and error class, no keys.
- Dialectic: nothing to capture — session was routine (comment-policy and typecheck
  failures were caught by existing checks).

## Notes

- Match the existing admin write handler's shape in `backend/admin/writes.go` and the
  Vue admin screen's existing patterns in `frontend/src/views/AdminView.vue`.
- The auth change here is an authorization route under the existing admin gate; if a
  reviewer considers the new route an auth change, pause for explicit human yes.
- Keep the interface minimal: no key listing, no reveal, no per-provider key management
  beyond DeepSeek in v0-beta.

## Commits

| S | Subject | SHA |
| --- | --- | --- |
| S1 | `V0B F01 T03 S1 Record the admin key capture plan.` | `89de2f0` |
| S2 | `V0B F01 T03 S2 Add the provider key metadata list query.` | `3a1a83c` |
| S3 | `V0B F01 T03 S3 Accept provider keys in the admin write handlers.` | `b8497f3` |
| S4 | `V0B F01 T03 S4 Document the admin provider key payloads and route.` | `de899bc` |
| S5 | `V0B F01 T03 S5 Add provider key fields and actions to the admin view.` | `bd21282` |
| S6 | `V0B F01 T03 S6 Record close-out for the admin key capture.` | — |

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-16
**Codebase snapshot:** after T02 (`8033b8a`); `store.SetProviderKey`/`ReadProviderKeyMeta`/`RevealProviderKey` exist; `admin` package has read (`admin.go`) and write (`writes.go`) handlers; no key routes; `AdminView.vue` has invite/users/spend sections; `frontend/src/lib/admin.ts` has the API client; OpenAPI documents `/v1/admin/users` etc.; `main.go` wires admin deps only when Management API is configured.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F01 (stage-local id)
**Task:** T03
**Behavior change:** yes
**Irreversible:** no — new admin route sits behind the existing `auth.AdminManage` gate; it is authorization-scoped like the sibling admin routes, not a change to sign-in/auth-server config. (If a reviewer classifies a new auth-gated route as an auth change, pause for a human yes.)

### Context for executor

An admin invites a user with an optional DeepSeek key (`POST /v1/admin/users` body adds optional `key` and optional `label`), and can set/replace a user's key at `PUT /v1/admin/users/{id}/key` returning metadata only (`{provider, label, last4}`). The user list (`GET /v1/admin/users`) gains `key` metadata (`last4`, `label`) per user and never returns the key, hash, or ciphertext. The admin screen gains an optional key input on the invite form, a replace-key action per user, and a key-metadata column. OpenAPI documents the new payload fields and route. Keys are never logged.

Key files:
- `backend/admin/provider_keys.go` (new): `ProviderKeyStore` interface, path handler `SetKey` (or method on `writeHandler`), key metadata types.
- `backend/admin/writes.go`: add `Keys` dep, optional `Key`/`Label` fields on invite body, `SetKey` route handler; `invalidate`/audit naming.
- `backend/admin/admin.go`: `UsageReader`/`Deps` gains a `Keys` reader (`ReadProviderKeyMeta` per user or a bulk map), `userRow` gains `key` metadata.
- `backend/database/store/provider_keys.go` + `queries/provider_keys.sql` + `make sqlc`: add `ListProviderKeyMetaBySubjects(ctx, subjects []string) (map[string]ProviderKeyMeta, error)` (query `GetProviderKeyMetas` selecting subject, provider, label, last4 `WHERE subject = ANY($1::text[])`).
- `backend/server/routes.go`: mount `PUT /v1/admin/users/{id}/key`.
- `backend/cmd/tributary/main.go`: wire the store into `admin.Deps`/`admin.WriteDeps` (as `ProviderKeyStore`/`ProviderKeyReader`).
- `backend/api/openapi_test.go` fakes: implement the new interface methods on `adminFakeWriter`/`adminFakeUsage` (or new fake).
- `backend/openapi.yaml`: invite body `key`/`label`, `AdminUser.key` schema, `PUT /v1/admin/users/{id}/key`.
- `frontend/src/lib/admin.ts`: `inviteUser(email, role, key?, label?)`, `setUserKey(id, key, label?)`, `AdminUser.key?: {provider, label, last4} | null`.
- `frontend/src/views/AdminView.vue` + `AdminView.test.ts`: invite key input, key column, replace-key action; `AdminPage.vue` passes `setUserKey`.
- `docs/src/content/docs/reference/configuration.md` admin route table + `docs/src/content/docs/self-hosting/auth.md` admin screen paragraph.

Invariants from rules:
- `security.mdc`/intent: never log the submitted key, never echo it in responses/errors; error messages from `keys.ValidateDeepSeekKey` are generic and safe.
- `api` route coverage: `TestRoutesMatchSpec` requires every mounted route in `backend/openapi.yaml`.
- `go.mdc`: ctx first; role-named consumer interfaces; table-driven tests; numeric literals with `_`; sentinel errors in `errors.go` only.
- `vue.mdc`: prop-driven `AdminView` so tests run without network; test ids `data-testid`.
- `comments.mdc`: exported identifiers one doc comment max 3 lines; no inline comments inside function bodies; no feature ids.

### Binding choices for later tasks

- **Provider key store interface** in `backend/admin`:
  ```go
  type ProviderKeyStore interface {
      SetProviderKey(ctx context.Context, subject, provider, label, rawKey string) (store.ProviderKeyMeta, error)
  }
  type ProviderKeyReader interface {
      ListProviderKeyMeta(ctx context.Context, subjects []string) (map[string]store.ProviderKeyMeta, error)
  }
  ```
  `ProviderKeyMeta` in `backend/admin` (JSON-tagged): `Provider string json:"provider"`, `Label string json:"label"`, `Last4 string json:"last4"`. Adapter `ProviderKeyAdapter{Store *store.Store}` implements both by calling `Store.SetProviderKey`/new `Store.ListProviderKeyMeta`. The admin package imports `backend/keys` to map `keys.ErrInvalidKey` → 400 `invalid_key` with message `"the key is not a valid DeepSeek API key"` (never echoing the key). Import alias: admin already imports `keys`? Check: `admin/writes.go` does not; use `keyspkg` alias to avoid confusion with any local identifiers.
- **Provider name constant:** `deepseek` used for all T03 handlers until a multi-provider task exists.
- **`POST /v1/admin/users` body:** add optional `Key string json:"key"` and `Label string json:"label"`. Validate key before creating the auth user: if `Key != ""` call `keys.ValidateDeepSeekKey(Key)` first; on `ErrInvalidKey` return 400 `{"error":"invalid_key","message":"the key is not a valid DeepSeek API key"}` and do not call `Writer.CreateUser`/`SetRoles`/`PasswordChangeTicket` or store anything. Validate format before any provider call; label max 64 bytes, trim spaces; empty label defaults to `""`. After creating the user (`id`), if `Key != ""`, call `ProviderKeyStore.SetProviderKey(ctx, id, "deepseek", label, Key)`; if that fails (store error), return 502 `key_store_unavailable` or 500 internal? Prefer 500 `{"error":"key_store_failed","message":"the provider key could not be stored"}` without leaking the key; still ensure ticket not returned? Order: create user → set roles → store key → ticket, so a key failure returns 500 and no ticket is shown, but the auth user exists (idempotent retry via replace-key route). Alternatively validate + store before ticket; choose: create user → roles → store key → ticket. Tests assert the error path does not leak the key.
- **`PUT /v1/admin/users/{id}/key`:** body `{"key": string, "label": string}` (key required; label optional). Validates key with `keys.ValidateDeepSeekKey`; 400 `invalid_key` without echoing; calls `SetProviderKey(ctx, r.PathValue("id"), "deepseek", label, key)`; on `ErrInvalidKey` 400; on `store.ErrProviderKeyNotFound` shouldn't happen on set; returns 200 JSON `{"provider":"deepseek","label":..., "last4":...}` (metadata only). Admin-gated via `srv.Handle("PUT /v1/admin/users/{id}/key", auth.AdminManage, write.SetKey)`. Audit line `action: "set_key"`, target user id, outcome ok/refused/invalid; never include key/label? Label is non-secret; include label? Keep same shape as other audit lines (`action`, `actor`, `target`, `outcome`) — no key.
- **`GET /v1/admin/users`:** `userRow` gains `Key *providerKeyJSON json:"key"` where `providerKeyJSON` has `provider`, `label`, `last4`; populated from `ListProviderKeyMeta(ctx, ids)` for users in the page; nil/omitted when no key. Never expose hash/ciphertext.
- **Store addition:** `ListProviderKeyMeta(ctx context.Context, subjects []string) (map[string]store.ProviderKeyMeta, error)`; if `len(subjects)==0` return empty map without query. SQL query `ListProviderKeyMetas :many` selecting `subject, provider, label, last4` with `WHERE subject = ANY(sqlc.arg(subjects)::text[])`; run `make sqlc` and commit generated files.
- **Frontend `AdminView.vue` props:** `invite` signature becomes `(email: string, role: string, key?: string, label?: string) => Promise<InviteResult>`; add `setKey?: (id: string, key: string, label: string) => Promise<void>`. Invite form adds optional `invite-key` input (type password) and `invite-label` input; on submit pass trimmed values (empty key omitted as `undefined`). Users table adds `Key` column rendering `${label} ••••${last4}` or `—`; per-row replace-key form/button with `data-testid="user-key-input-<id>"` and `data-testid="user-key-submit-<id>"`; tests in `AdminView.test.ts` for key column, invite-with-key call args, replace-key call args, and never rendering the raw key (input cleared after success; no raw key in DOM after reload because users carry only metadata).
- **OpenAPI:** `POST /v1/admin/users` request body properties add `key: {type: string, description: ...}` and `label: {type: string}`; add 400 note for invalid key; `AdminUser` schema gains `key` object (`{type: object, nullable: true, properties: {provider, label, last4}}`); add path `/v1/admin/users/{id}/key` PUT with request `{key, label}` and 200 metadata schema + 400/401/403/500 responses.
- **Docs:** `configuration.md` admin route table row for `PUT /v1/admin/users/{id}/key` and invite body note; `self-hosting/auth.md` admin screen paragraph mentions optional key on invite and replace-key action. `docs/src/content/docs/reference/admin.md` is still a T37 placeholder — leave it (out of scope; note in Reality notes if needed? No: T37 is later task in v0-beta; do not touch).

### Steps

1. **Store list query.** Add `ListProviderKeyMetas :many` to `backend/database/queries/provider_keys.sql` and `ListProviderKeyMeta` to `backend/database/store/provider_keys.go`; add integration test case (in `provider_keys_integration_test.go`) for list returning metadata for two subjects and empty slice. Run `make sqlc`. → verify: `go -C backend test -tags integration ./database/store -run TestProviderKeys` fails before implementation? (write test first, see fail, then implement), then passes; `make sqlc` regenerates; `make sqlc-check` clean.
2. **Admin write handlers.** Add failing tests in `backend/admin/writes_test.go` (fake `ProviderKeyStore`): invite with key calls store with created id, provider `deepseek`, label, raw key and returns 201 ticket; invite with invalid key returns 400 without calling `Writer.CreateUser` and without echoing key in body/log; `PUT /v1/admin/users/{id}/key` stores key and returns metadata only (status 200, body fields, no raw key); invalid key on replace returns 400; route requires `admin:manage` (403 for chat token); log capture asserts no log line contains planted key. → verify: tests fail (new fields/route absent). Implement `backend/admin/provider_keys.go` + edits to `writes.go`, `admin.go` (key metadata column), `server/routes.go` (new route). → verify: `go -C backend test ./admin/...` passes.
3. **Wiring and OpenAPI.** Update `main.go` admin deps to include `ProviderKeyAdapter{Store: st}`; update `backend/api/openapi_test.go` fakes with new methods; add OpenAPI schema/path changes; update `docs/src/content/docs/reference/configuration.md` and `self-hosting/auth.md`. → verify: `go -C backend test ./api/ -run TestRoutesMatchSpec` passes; `make verify` green (after frontend slice also green).
4. **Frontend.** Add failing tests in `frontend/src/views/AdminView.test.ts`: user row with key metadata shows label/last4; invite submits key when filled; replace-key button calls `setKey` with id/key/label and clears input; no raw key in DOM after save. Implement `frontend/src/lib/admin.ts` (`inviteUser` optional key/label, `setUserKey`), `AdminView.vue`, `AdminPage.vue`, and types. → verify: `yarn --cwd frontend test` (or `make web-test`) passes; `make web-typecheck` clean.
5. **Commit slices** after each green step; run `make verify` before each commit.

### Tests to add

- `backend/admin/writes_test.go`: invite-with-key (success), invite with invalid key (400, no provider call, no key in response/log), replace-key success (metadata only), replace-key invalid (400), replace-key requires admin (403), invite with key store failure (500, no ticket, no key leak).
- `backend/admin/admin_test.go`: user list includes key metadata from reader and omits key when absent; response never contains raw key/hash/ciphertext (fake only has metadata).
- `backend/database/store/provider_keys_integration_test.go`: list metadata for multiple subjects; empty list.
- `frontend/src/views/AdminView.test.ts`: key column render, invite with key, replace key action, input cleared/no raw key rendered.

### Commit subjects

1. `V0B F01 T03 S1 Add the provider key metadata list query.`
2. `V0B F01 T03 S2 Accept provider keys in the admin write handlers.`
3. `V0B F01 T03 S3 Expose provider key metadata on the admin user list.`
4. `V0B F01 T03 S4 Document the admin provider key payloads and route.`
5. `V0B F01 T03 S5 Add provider key fields and actions to the admin view.`

### Verify commands

- `make verify`
- `make test-integration`
- `yarn --cwd frontend test` (or `make web-test`)

### Risks / pitfalls

- Never put the raw key in an error, log, audit line, or response; use `keys.ErrInvalidKey` mapping and `slog` capture tests with a planted `sk-test-...` string.
- `TestRoutesMatchSpec` fails unless `backend/openapi.yaml` includes `PUT /v1/admin/users/{id}/key` and the openapi_test fake implements new interfaces.
- `lint-comments` bans inline comments inside function bodies in new Go code; `lint-numerals` wants `_` in 5+ digit literals.
- `admin.WriteDeps` is used by tests in `backend/admin/writes_test.go` and `backend/api/openapi_test.go`; adding fields with nil defaults must not panic when `Keys` is nil (return 500 `key_store_unavailable` or skip? For GET list, nil Keys → users with nil key; for writes, nil Keys + key supplied → 500 `keys_not_configured`). Tests without Keys and without key remain passing.
- Public interface compatibility: `admin.WriteDeps`/`admin.Deps` structs gain fields (additive, Go struct literals in existing tests compile); `UsageReader` unchanged if list reader lives on `Deps` separate interface (`KeyReader`).
- `frontend/src/lib/admin.ts` invite signature change affects `AdminPage.vue` and existing tests; keep optional params so existing `inviteUser(email, role)` calls compile.

### Pause points

- none (route under existing admin gate; no sign-in/auth-server config change; no destructive migration; no real secrets). If a reviewer treats a new admin-gated route as an auth change, pause for human yes before mounting it.

### Out of scope

- Using the user's key for generation (`T04`), reservation sizing (`T05`), per-subject monthly cap (`T06`), key listing/reveal, providers beyond DeepSeek, `backend/openapi` client codegen.
