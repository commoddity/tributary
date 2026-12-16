# T02 — Store encrypted per-user provider keys

**Status**: Pending
**Feature**: F01
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T01
**Next**: T03
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the server stores a user's DeepSeek API key against their subject. A new
Postgres table `user_provider_keys` keyed by subject (the token's `sub` claim /
auth-server user id) holds one active key per user, storing a SHA-256 hash for
verification and an AES-256-GCM encrypted copy whose key comes from the new
environment secret `TRIBUTARY_KEYS__ENCRYPTION_KEY`. Keys are validated for format
(DeepSeek `sk-` keys), never logged, and never returned by any read path.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F01 intent | |

## Requirements

- [ ] Migration `00028_user_provider_keys.sql` creates the table keyed by subject with
      provider, label, last4, key hash, ciphertext/nonce, and timestamps; one active
      row per `(subject, provider)`; `make sqlc` regenerates the store queries.
- [ ] `TRIBUTARY_KEYS__ENCRYPTION_KEY` is loaded only from the environment, added to
      the `SECRET` allowlist in `scripts/lint-config-channels.py`, and the service
      refuses to start with a missing or malformed key when the store is enabled.
- [ ] Encryption package: AES-256-GCM seal/open with a random nonce, SHA-256 hash for
      comparison, and format validation that rejects malformed keys without echoing
      the key value in any error or log.
- [ ] Store methods set/read/delete a subject's key; read methods expose metadata only
      (`last4`, `label`), never the raw key, hash, or ciphertext.
- [ ] Tests: integration test for set → encrypt → decrypt → read metadata; malformed key
      rejected; no test or log line contains the planted key; `make test-integration`
      green.

## Verification

- `make verify` and `make test-integration` green against the local Compose DB.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `database.mdc`: edit migrations/queries, then `make sqlc`, commit both.
- The encryption key is a new secret channel; check `.cursor/rules/yaml.mdc` and
  `config.yaml` conventions for how existing model API keys come from the environment.
- Never copy a real key into a fixture; tests use a planted fake such as
  `sk-test-...` that the private-term/fixture-term scans accept.
