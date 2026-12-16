# T02 — Store encrypted per-user provider keys

**Status**: Done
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
| 2026-12-16 | planned | Pending | Planned | execution plan filled | |
| 2026-12-16 | started | Planned | InProgress | execution started | |
| 2026-12-16 | completed | InProgress | Done | close-out recorded | |

## Requirements

- [x] Migration `00028_user_provider_keys.sql` creates the table keyed by subject with
      provider, label, last4, key hash, ciphertext/nonce, and timestamps; one active
      row per `(subject, provider)`; `make sqlc` regenerates the store queries.
- [x] `TRIBUTARY_KEYS__ENCRYPTION_KEY` is loaded only from the environment, added to
      the `SECRET` allowlist in `scripts/lint-config-channels.py`, and the service
      refuses to start with a missing or malformed key when the store is enabled.
- [x] Encryption package: AES-256-GCM seal/open with a random nonce, SHA-256 hash for
      comparison, and format validation that rejects malformed keys without echoing
      the key value in any error or log.
- [x] Store methods set/read/delete a subject's key; read methods expose metadata only
      (`last4`, `label`), never the raw key, hash, or ciphertext.
- [x] Tests: integration test for set → encrypt → decrypt → read metadata; malformed key
      rejected; no test or log line contains the planted key; `make test-integration`
      green.

## Verification

- `make verify` green across all seven slices. `TestNewKeyring`, `TestSealOpenRoundTrip`,
  `TestOpenRejectsTampering`, `TestHashHex`, `TestValidateDeepSeekKey`,
  `TestProviderKeys`, `TestProviderKeyRejectsMalformed`, and `TestCheckStartupKeys` pass.
- `python3 scripts/lint-config-channels.py --selftest` clean (8 cases).
- Definition of done: `planning/checklists/definition-of-done.md` — checked: acceptance
  criteria, failing tests first for behavior, verify toolchain present, verify green,
  no secrets/debug output, routes unchanged (no OpenAPI change needed), docs updated,
  security checklist applied (env-only secret, no key echoed in errors/logs, malformed
  keys rejected), observability: startup refusal names the missing/malformed env var,
  no new long-running path besides existing store methods.
- `make test-integration`: see the integration run log (same suite as T01).

## Learnings

- The store package already had a test-level `keys` identifier
  (`journalism_integration_test.go`), so importing `backend/keys` needs an alias
  (`keyspkg`) in `store` production and integration test files.
- `store.Store` gained an optional `keyring` field set via `UseKeyring`; wiring happens
  in `main()` before `buildServer`, so existing tests that construct `Store` or call
  `buildServer` keep working.
- The `TRIBUTARY_KEYS__ENCRYPTION_KEY` must be standard base64 of exactly 32 decoded
  bytes; config load allows empty so DB-less instances start, and `checkStartupKeys`
  refuses when `DatabaseURL` is set without a valid key.

## Manual test

1. Generate a test key: `openssl rand -base64 32`.
2. Without `TRIBUTARY_KEYS__ENCRYPTION_KEY` set, start the API with `TRIBUTARY_DB__URL`
   set: success: it refuses to start naming `TRIBUTARY_KEYS__ENCRYPTION_KEY`.
3. With the key exported and a DB configured, start the API: success: it starts and
   `/readyz` reports `db` `ok` (after `tributary-cli migrate` if pending).
4. Run `make test-integration` against the local Compose DB: success:
   `TestProviderKeys` and `TestProviderKeyRejectsMalformed` pass.

## Notes

- Follow `database.mdc`: edit migrations/queries, then `make sqlc`, commit both.
- The encryption key is a new secret channel; check `.cursor/rules/yaml.mdc` and
  `config.yaml` conventions for how existing model API keys come from the environment.
- Never copy a real key into a fixture; tests use a planted fake such as
  `sk-test-...` that the private-term/fixture-term scans accept.

## Commits

| S | Subject | SHA |
| --- | --- | --- |
| S1 | `V0B F01 T02 S1 Record the operating files and phase stubs.` | `2835247` |
| S2 | `V0B F01 T02 S2 Load the key-encryption secret from the environment.` | `266637c` |
| S3 | `V0B F01 T02 S3 Add the provider key sealing package.` | `4d6a37b` |
| S4 | `V0B F01 T02 S4 Add the user provider keys migration and queries.` | `6d358ce` |
| S5 | `V0B F01 T02 S5 Store encrypted user provider keys in the database.` | `7e8e4b3` |
| S6 | `V0B F01 T02 S6 Refuse to start without a valid key-encryption secret.` | `d7b54fd` |
| S7 | `V0B F01 T02 S7 Document the key-encryption secret.` | `695a8cf` |
| S8 | `V0B F01 T02 S8 Record close-out for the provider key store.` | — |

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-16
**Codebase snapshot:** after T01 (`ef01177`); migration 00027 is latest; no `backend/keys` package; config has no `keys` section; `store` opens in `main()` only when `cfg.DatabaseURL != ""`.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F01 (stage-local id)
**Task:** T02
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Goal: store one active DeepSeek API key per subject in a new Postgres table `user_provider_keys`, keeping a SHA-256 hash for verification and an AES-256-GCM encrypted copy (nonce + ciphertext) whose 32-byte key comes from the environment-only secret `TRIBUTARY_KEYS__ENCRYPTION_KEY`. Stores validate DeepSeek format (`sk-...`), never log the key, and read methods return metadata only (`provider`, `label`, `last4`) — never raw key, hash, or ciphertext.

Key files:
- `backend/keys/keys.go`, `backend/keys/errors.go`, `backend/keys/keys_test.go` (new)
- `backend/database/migrations/00028_user_provider_keys.sql` (new)
- `backend/database/queries/provider_keys.sql` (new) + `make sqlc`
- `backend/database/store/provider_keys.go`, `backend/database/store/errors.go`, `backend/database/store/provider_keys_integration_test.go` (new)
- `backend/config/config.go`, `backend/config/config_test.go`
- `scripts/lint-config-channels.py` (SECRET allowlist + selftest)
- `backend/cmd/tributary/keys_guard.go`, `backend/cmd/tributary/keys_guard_test.go`, `backend/cmd/tributary/main.go`
- `docker/compose/compose.dev.yaml` (pass-through `${TRIBUTARY_KEYS__ENCRYPTION_KEY:-}`)
- `docs/src/content/docs/reference/configuration.md`; `docs/src/content/docs/reference/schema.md` (ERD, regenerated)
- `tributary.example.yaml` (comment only)

Invariants from rules:
- `database.mdc`: edit only `migrations/` and `queries/`, run `make sqlc` (also regenerates the ERD), commit generated `backend/database/sqlc/*` in the same commit; never hand-edit sqlc output. Plain `CREATE TABLE`. Integration tests use `//go:build integration` and clean up.
- `yaml.mdc` + `lint-config-channels.py`: only `backend/config` reads env. `TRIBUTARY_KEYS__ENCRYPTION_KEY` is env-only; add to `SECRET` with a reason. There is no `keys` YAML section (so `keys:` in YAML is an unknown key error and must not echo values).
- `go.mdc`: sentinel errors in `errors.go`; stdlib crypto only (`crypto/aes`, `crypto/cipher`, `crypto/rand`, `crypto/sha256`); `ctx` first; table-driven tests; numeric literals with `_`; never log secrets.
- `security.mdc`: validate at boundary; credentials never in logs/errors/tracked config; never echo key values in errors.

### Binding choices for later tasks

- **Encryption key format:** 32 random bytes encoded as standard base64 (`base64.StdEncoding`), decoded length exactly 32. `config.Load` stores the raw env string in `Config.KeysEncryptionKey` (empty allowed at load so DB-less instances still start). `main()` refuses to start when `cfg.DatabaseURL != ""` and the key is missing or malformed. Errors never echo the value.
- **`backend/keys` API:** `Keyring` via `NewKeyring(encoded string) (*Keyring, error)`; `Seal(plaintext string) (nonce, ciphertext []byte, err error)`; `Open(nonce, ciphertext []byte) (string, error)`; `HashHex(plaintext string) string` (SHA-256 hex); `ValidateDeepSeekKey(raw string) error` accepting trimmed-free `^sk-[A-Za-z0-9_-]{20,}$` (20–200 chars), rejecting empty/whitespace/wrong prefix/short with `ErrInvalidKey` and no value echo. Sentinels in `backend/keys/errors.go`: `ErrKeyMissing`, `ErrKeyMalformed`, `ErrDecrypt`, `ErrInvalidKey`.
- **Table (`00028_user_provider_keys.sql`):** `subject text PRIMARY KEY`, `provider text NOT NULL CHECK (provider IN ('deepseek'))`, `label text NOT NULL DEFAULT ''`, `last4 text NOT NULL`, `key_hash bytea NOT NULL`, `nonce bytea NOT NULL`, `ciphertext bytea NOT NULL`, `created_at timestamptz NOT NULL DEFAULT now()`, `updated_at timestamptz NOT NULL DEFAULT now()`. `Set` upserts on `subject`. Down: `DROP TABLE IF EXISTS user_provider_keys;`.
- **Queries (`provider_keys.sql`):** `UpsertProviderKey :exec` (ON CONFLICT subject DO UPDATE ... updated_at = now()), `GetProviderKey :one` (all columns by subject + provider), `GetProviderKeyMeta :one` (provider, label, last4 only), `DeleteProviderKey :exec` (by subject + provider).
- **Store API:** `UseKeyring(k *keys.Keyring)` sets the keyring; `SetProviderKey(ctx, subject, provider, label, rawKey string) (ProviderKeyMeta, error)` validates via `keys.ValidateDeepSeekKey`, seals, upserts (errors if no keyring); `RevealProviderKey(ctx, subject, provider string) (string, error)` decrypts (used by T04); `ReadProviderKeyMeta(ctx, subject, provider string) (ProviderKeyMeta, error)` metadata only; `DeleteProviderKey(ctx, subject, provider string) error`. `ProviderKeyMeta struct { Provider, Label, Last4 string }`. Missing row → `ErrProviderKeyNotFound` in `store/errors.go`. Reads return metadata only; hash/ciphertext never leave the store except decrypted plaintext through `RevealProviderKey`.
- **Startup:** `checkStartupKeys(cfg config.Config) (*keys.Keyring, error)` in `backend/cmd/tributary/keys_guard.go`: when `DatabaseURL == ""` returns `nil, nil`; otherwise requires `KeysEncryptionKey` and returns `keys.NewKeyring` result (wrap error naming `TRIBUTARY_KEYS__ENCRYPTION_KEY`, no value). Called in `main()` after `checkStartupSignUp`; if `st != nil && kr != nil`, `st.UseKeyring(kr)` before `buildServer`.

### Steps

1. **Config secret channel.** Add failing tests in `backend/config/config_test.go`: `TRIBUTARY_KEYS__ENCRYPTION_KEY=canary-...` populates `KeysEncryptionKey`; `TRIBUTARY_KEYS__PLAIN=x` refused as not a secret; YAML `keys:\n  encryption_key: canary` refused as unknown key and does not contain `canary`; absent leaves empty. → verify: new tests fail for intended reasons. Implement field + `case "TRIBUTARY_KEYS__ENCRYPTION_KEY": cfg.KeysEncryptionKey = value`, extend `lint-config-channels.py` `SECRET` and selftest, add compose.dev pass-through. → verify: config tests pass; `python3 scripts/lint-config-channels.py` and `--selftest` clean.
2. **`backend/keys` package.** Add failing tests `keys_test.go`: keyring accept 32-byte base64, reject empty (`ErrKeyMissing`), reject wrong length/non-base64 (`ErrKeyMalformed`, no input echo); seal→open round trip; unique nonces; tampered ciphertext/nonce fails (`ErrDecrypt`); deterministic SHA-256 hex; `ValidateDeepSeekKey` accepts `sk-` + 24 chars and rejects empty, short, wrong prefix, whitespace/newline, with error text never containing planted `sk-test-...`. → verify: tests fail (package missing). Implement `keys.go`/`errors.go` with AES-256-GCM (`cipher.NewGCM`, 12-byte nonce) and `crypto/sha256`. → verify: `go -C backend test ./keys/...` passes.
3. **Migration, queries, sqlc.** Add `00028_user_provider_keys.sql` and `provider_keys.sql` as specified. Run `make sqlc`. → verify: `make sqlc` succeeds; generated `backend/database/sqlc/provider_keys.sql.go` and updated ERD `docs/src/content/docs/reference/schema.md` appear; `make sqlc-check` clean.
4. **Store methods.** Add failing integration test `provider_keys_integration_test.go` (`//go:build integration`): deterministic test keyring; `UseKeyring`; `SetProviderKey` returns meta with `Last4` == last 4 and `Label`; raw `SELECT key_hash, nonce, ciphertext` shows hash == sha256 hex of planted key, ciphertext != plaintext, nonce 12 bytes; `RevealProviderKey` returns planted key; `ReadProviderKeyMeta` returns metadata only; replacing the key updates last4/hash/ciphertext; `DeleteProviderKey` removes so `RevealProviderKey` returns `ErrProviderKeyNotFound`; malformed key returns `keys.ErrInvalidKey` and writes no row; unique subject per test + cleanup delete. → verify: test fails (methods undefined). Implement `store/provider_keys.go` and `ErrProviderKeyNotFound` in `errors.go`; `UseKeyring` guards with a mutex or set-before-serve; convert hash hex to `[]byte`. → verify: scoped `go -C backend test -tags integration ./database/store -run TestProviderKeys` passes against local Compose DB; `make verify` green.
5. **Startup refusal.** Add failing unit test `backend/cmd/tributary/keys_guard_test.go`: DB URL + empty key → error naming `TRIBUTARY_KEYS__ENCRYPTION_KEY`; malformed/wrong length → error with no planted value; valid key → non-nil keyring, nil err; empty DB URL + empty key → nil, nil. → verify: test fails (func undefined). Implement `checkStartupKeys` and wire in `main()` after `checkStartupSignUp`, calling `st.UseKeyring(kr)` before `buildServer`. → verify: unit test passes; `make verify` green.
6. **Docs.** Add Secrets table row for `TRIBUTARY_KEYS__ENCRYPTION_KEY` in `configuration.md` (base64 of 32 random bytes; required when `TRIBUTARY_DB__URL` is set; startup refuses missing/malformed; no YAML section); add a short comment near the top of `tributary.example.yaml` noting the env-only secrets (existing secrets style). → verify: `make verify`.
7. Commit each green slice with the subjects below.

### Tests to add

- `backend/config/config_test.go`: env secret read; non-secret refusal; YAML `keys:` unknown; no value echo.
- `backend/keys/keys_test.go`: parse errors, seal/open round trip, unique nonces, tamper detection, hash determinism, validation accept/reject, no key echo in errors.
- `backend/database/store/provider_keys_integration_test.go`: set → decrypt → metadata; replace; delete; malformed rejected; hash/ciphertext checks; cleanup.
- `backend/cmd/tributary/keys_guard_test.go`: missing/malformed/valid/DB-off cases, no value echo.

### Commit subjects

1. `V0B F01 T02 S1 Load the key-encryption secret from the environment.`
2. `V0B F01 T02 S2 Add the provider key sealing package.`
3. `V0B F01 T02 S3 Add the user provider keys migration and queries.`
4. `V0B F01 T02 S4 Store encrypted user provider keys in the database.`
5. `V0B F01 T02 S5 Refuse to start without a valid key-encryption secret.`
6. `V0B F01 T02 S6 Document the key-encryption secret.`

### Verify commands

- `make verify`
- `go -C backend test -tags integration ./database/store -run TestProviderKeys` (or `make test-integration`)
- `python3 scripts/lint-config-channels.py --selftest`

### Risks / pitfalls

- Slices 2 and 3 must be committed together with `make sqlc` output; never hand-edit `sqlc/*.sql.go`.
- `lint-boundaries.py` refuses `os.Getenv` outside `backend/config` and sentinel errors outside `errors.go`.
- `lint-numerals.py` wants `_` in 5+ digit literals (use e.g. `2_000` not `2000` in new Go).
- `check-fixture-terms.sh` scans `backend/**.go` — use neutral planted keys like `sk-test-...`; never a real key.
- `make verify` runs `sqlc-check` and `erd-check`, so the migration, generated code, and `schema.md` must all be committed.

### Pause points

- none (no destructive migration, auth change, or real secret; test values are planted fakes)

### Out of scope

- Admin API/UI capture (`T03`), per-subject generation (`T04`), reservation sizing (`T05`), per-subject cap (`T06`), rotating/listing keys, providers other than DeepSeek.
