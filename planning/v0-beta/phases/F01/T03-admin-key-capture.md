# T03 — Admin endpoints and view for user provider keys

**Status**: Pending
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

## Requirements

- [ ] `POST /v1/admin/users` accepts an optional DeepSeek key in the invite body, stores
      it through the T02 store against the new user's id, and still returns the ticket
      URL; an invalid key rejects the invite with the validation error.
- [ ] `PUT /v1/admin/users/{id}/key` sets or replaces a user's key and returns metadata
      only; the route is admin-gated like the other `/v1/admin/*` routes.
- [ ] User list/read responses include key metadata (last4, label) and never the key,
      hash, or ciphertext; no handler logs the submitted key.
- [ ] `AdminView.vue` gains an optional key field on the invite form, a replace-key
      action, and a key-metadata column; `backend/openapi.yaml` documents both payloads
      and the new route.
- [ ] Tests: handler tests for invite-with-key, replace-key, invalid-key rejection,
      and that responses/logs never contain the key; `make verify` green.

## Verification

- `make verify` green; the admin screen builds and its tests pass.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Match the existing admin write handler's shape in `backend/admin/writes.go` and the
  Vue admin screen's existing patterns in `frontend/src/views/AdminView.vue`.
- The auth change here is an authorization route under the existing admin gate; if a
  reviewer considers the new route an auth change, pause for explicit human yes.
- Keep the interface minimal: no key listing, no reveal, no per-provider key management
  beyond DeepSeek in v0-beta.
