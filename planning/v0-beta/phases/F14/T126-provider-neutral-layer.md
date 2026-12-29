# T126 — Make the provider layer provider-neutral

**Status**: Done
**Feature**: F14
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T107
**Next**: T127
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the app runs on DeepSeek or OpenUncensored from config alone. A signed-in
reader's own key is used whichever provider their chain names, the admin panel
accepts a key for any provider, and a missing key tells the reader which provider
it needed. Today only a `kind: deepseek` hop reads a user key, the key table holds
one key per subject with `CHECK (provider IN ('deepseek'))`, and every stored key is
validated as a DeepSeek key.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-28 | created | — | Pending | stub from the provider-neutrality grilling; provider switch must be config-only | |
| 2026-12-28 | planned | Pending | Planned | execution plan; `subject_keys` config flag, per-kind validation and the live save-time check recorded as binding choices | |
| 2026-12-28 | started | Planned | InProgress | executing the plan | |
| 2026-12-28 | completed | InProgress | Done | six slices; `make verify-all` green; INDEX ✅ | |

## Requirements

- [x] `providers.<name>.subject_keys` is a config field. A hop whose provider
      declares it resolves the signed-in subject's key for that provider; every
      other hop uses the instance key. No code tests a provider kind to decide this.
- [x] Migration: `user_provider_keys` primary key becomes `(subject, provider)`, the
      `CHECK (provider IN ('deepseek'))` is dropped, existing rows are copied
      forward, and a down file restores the previous shape. No destructive drop.
- [x] The store and the admin handler validate a key through a per-provider check
      rather than `ValidateDeepSeekKey` directly. A provider with no specific
      validator gets a generic shape check.
- [x] A key is checked live at save time only: the admin handler calls that
      provider's balance endpoint; 401 or 403 rejects it, a network error or 5xx
      stores it marked unverified. The metered path never makes that call.
- [x] The four `key_missing` messages name the provider the chain needed, taken from
      the refusing hop, instead of saying "DeepSeek".
- [x] Each provider appears at most once per chain and a refusal never loops; the
      last hop's refusal is an error. When the primary is uncensored, the fallback
      is the other uncensored provider.
- [x] Tests: a user key is used by a non-DeepSeek hop; a hop without
      `subject_keys` uses the instance key; save rejects a 401 and accepts a 5xx as
      unverified; the message names the right provider; a chain with a repeated
      provider is refused or de-duplicated; a refusal on the last hop is an error.
- [x] `make verify` green; DB integration test for the migration and the
      per-provider key read.

## Verification

- `make verify` green; integration test for the key table and the resolver.
- A local check: store one key per provider for a subject and confirm each hop
  reads its own.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `database.mdc`, `accounts.mdc`, `zeroauthy.mdc` and `security.mdc`.
- The audit that sized this task is in F14's "Provider neutrality" section.
- The live key check is the only new egress; it runs in an admin request, not a
  reader's answer path.
- This task does not change the shipped default provider; T127 decides it.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F14 T126 S1 Plan the provider-neutral key and refusal work. | 59b4bd4f |
| S2 | V0B F14 T126 S2 Read subject keys from the provider's own config flag. | 2f93c7af |
| S3 | V0B F14 T126 S3 Validate a key by its provider kind. | c30bc4fa |
| S4 | V0B F14 T126 S4 Check a key against its provider when it is saved. | bc266e0a |
| S5 | V0B F14 T126 S5 Store one key per provider for a subject. | c8db7812 |
| S6 | V0B F14 T126 S6 Name the provider a missing key was needed for. | e49ea563 |
| S7 | V0B F14 T126 S7 Refuse a chain that names one provider twice. | 36b0ee57 |
| S8 | V0B F14 T126 S8 Record close-out for the provider-neutral layer. | — |

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-28
**Codebase snapshot:** `d2f0d053` (T107 close-out), branch
`v0b-F14-T126-provider-neutral-layer`
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F14
**Task:** T126
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Goal: a signed-in reader's own key is used whichever provider their chain names, the
admin panel accepts a key for any provider, and a missing key tells the reader which
provider it needed.

The provider-specific surface is exactly six places (audited; recorded in F14's
"Provider neutrality" section):

| Path | Assumption today |
| --- | --- |
| `backend/model/wire.go:46` | only `pc.Kind == "deepseek"` sets `SubjectKey: true` |
| `backend/database/migrations/00028_user_provider_keys.sql` | PK is `subject`; `CHECK (provider IN ('deepseek'))` |
| `backend/keys/keys.go:78` | `ValidateDeepSeekKey` is the only validator |
| `backend/database/store/provider_keys.go:28` | validates every stored key as DeepSeek |
| `backend/admin/provider_keys.go:34,47` | hard-coded `deepSeekProvider`, DeepSeek validation |
| `backend/api/research.go:663,714,941`, `backend/api/clarify.go:190` | "add a DeepSeek API key" |

Invariants:

- No paid call in tests; fakes and `httptest` only.
- The live key check runs in an admin request, never on a reader's answer path.
- A provider with no balance endpoint must not be rejected at save.
- Migrations carry a down file; `make sqlc` output is committed.

### Binding choices (recorded here; the intent does not settle them)

1. **`subject_keys` is a provider-row field.** `config.ProviderConfig` gains
   `SubjectKeys bool` (yaml `subject_keys`). `wire.go` sets `SubjectKey` from that
   field instead of testing `Kind == "deepseek"`. `openai_compatible` providers
   default to false, so an existing config that names no flag keeps today's
   behaviour for DeepSeek only when it sets the flag — the committed template sets
   `subject_keys: true` on `deepseek`.
2. **Validation is per provider kind, with a generic fallback.** Add
   `keys.ValidateKey(providerKind, raw string) error`: `deepseek` keeps the existing
   `sk-` rule; every other kind gets a generic check (printable ASCII, no whitespace,
   16–512 characters). The store and admin call this, never
   `ValidateDeepSeekKey` directly.
3. **The live check is a small client in `backend/keys`.** `keys.CheckKey(ctx,
   kind, baseURL, raw string) (verified bool, err error)` calls DeepSeek
   `GET /user/balance` or OpenUncensored `GET /v1/credits`. 401/403 → `ErrInvalidKey`;
   any other error → `verified=false, err` and the caller stores the key anyway.
   Measured 2026-12-28: a valid OU key returns 200 with `remaining_usd`, a bogus one
   returns 401.
4. **The migration is additive.** `(subject, provider)` becomes the primary key by
   adding a new unique index and dropping the old PK, then dropping the CHECK. The
   down file restores the old PK and CHECK. No row is dropped; the current data has
   at most one key per subject.
5. **The `key_missing` message names the provider.** `api/research.go` and
   `api/clarify.go` take the provider from the hop that returned
   `ErrSubjectKeyMissing`. The chain surfaces it as a typed error carrying the
   provider name; the handler renders "add an API key for <provider> in the admin
   panel".

### Steps

1. Read `model/wire.go`, `model/chain.go`, `keys/keys.go`,
   `database/store/provider_keys.go`, `admin/provider_keys.go` and the two api
   handlers. → verify: you can name the six sites and the test that covers each.
2. Failing test: a chain whose provider is `openai_compatible` with
   `subject_keys: true` uses the subject's stored key, and one without the flag uses
   the instance key. → verify: fails today because `wire.go` tests the kind.
3. Add `ProviderConfig.SubjectKeys` and switch `wire.go` to it; set the flag on
   `deepseek` in `tributary.template.yaml`. → verify: the test passes and
   `TestNewChainFromConfigOnlyDeepSeekHopsUseSubjectKeys` is rewritten to the new
   rule.
4. Failing test: `keys.ValidateKey("openai_compatible", ...)` accepts a
   non-`sk-` key and rejects whitespace. → verify: fails because the function does
   not exist.
5. Add `ValidateKey` and route the store and admin through it.
   → verify: green, including the existing DeepSeek validator tests.
6. Failing test for the live check: an `httptest` server returning 401 makes
   `CheckKey` return `ErrInvalidKey`; one returning 500 returns an error with
   `verified=false`. → verify: fails because the function does not exist.
7. Implement `keys.CheckKey` and call it from the admin save path, storing the key
   on a non-401 failure and recording it unverified.
   → verify: green; a store test proves an unverified key is still usable.
8. Migration + queries: PK `(subject, provider)`, CHECK dropped, down file.
   → verify: `make sqlc` clean, `make test-integration` proves a subject can hold
   two keys and each resolves to its own provider.
9. Failing test: `key_missing` names the provider from the refusing hop.
   → verify: fails on the hard-coded "DeepSeek" string.
10. Make `ErrSubjectKeyMissing` carry the provider and update the four messages.
    → verify: green.
11. Chain bound: a chain naming the same provider twice is refused at startup.
    → verify: a unit test proves the refusal, and a refusal on the last hop is an
    error rather than a loop.
12. `make verify` → verify: green.

### Tests to add

- `backend/model/wire_subject_keys_test.go` — the flag decides subject-key use for a
  non-DeepSeek provider; a hop without it uses the instance key.
- `backend/keys/validate_test.go` — per-kind validation and the generic fallback.
- `backend/keys/check_test.go` — 200 verified, 401 `ErrInvalidKey`, 500 unverified.
- `backend/database/store/provider_keys_integration_test.go` — two providers for one
  subject; each resolves independently.
- `backend/model/chain_bound_test.go` — a repeated provider is refused; a last-hop
  refusal is an error.
- `backend/api/` — `key_missing` names the provider.

### Commit subjects

1. `V0B F14 T126 S2 Read subject keys from the provider's own config flag.`
2. `V0B F14 T126 S3 Validate a key by its provider kind.`
3. `V0B F14 T126 S4 Check a key against its provider when it is saved.`
4. `V0B F14 T126 S5 Store one key per provider for a subject.`
5. `V0B F14 T126 S6 Name the provider a missing key was needed for.`
6. `V0B F14 T126 S7 Refuse a chain that names one provider twice.`

(`S1` is the planning commit.)

### Verify commands

- `make verify`
- `make test-integration`
- `make sqlc-check`

### Risks / pitfalls

- `ProviderKeyMeta` and the admin response carry one provider today; a subject with
  two keys must list both without changing the single-key shape the UI reads.
- The admin key form has no provider selector in the screenshot; adding one is
  required for two providers. Keep it a select with the configured providers.
- The live check must not run inside `make verify`; every test uses `httptest`.
- `subject_keys` on a provider with no stored key must fall back to the instance key
  exactly as today, or every existing deployment breaks on upgrade.

### Pause points

- none. No auth-server change, no secret rotation, no destructive migration (rows are
  copied, not dropped). The new egress is an admin-request call to a provider the
  operator already configured.

### Out of scope

- The three-way comparison (T127) and the balance view (T128).
- Changing the shipped default provider.
- A UI showing an unverified key.

## Learnings

Nothing to capture beyond what is already encoded. Three findings are worth a later
task's attention.

**A provider's key is proven by its own balance endpoint.** `keys.CheckKey` reads
DeepSeek `GET /user/balance` or OpenUncensored `GET /v1/credits`. Measured: a valid
key returns 200, a bogus one returns 401. That same read is what T128 shows per user,
so the client exists once.

**The integration build was already broken.** `store_integration_test.go` referenced
`testStoreKeyring`, which did not exist, so the whole `//go:build integration` package
failed to compile before this task. It is defined now. That is the second time this
feature found the integration suite red before touching it.

**A subject with two keys changes the admin read shape.** `ListProviderKeyMeta`
returns one meta per subject, so the Users screen still shows one key. T128 and the
provider selector need that to become a list per subject; it is out of this task's
scope and recorded here so the next task does not rediscover it.

## Manual test

1. `make test-integration` → success: `TestASubjectHoldsOneKeyPerProvider` passes.
2. `go -C backend test ./keys/ -run TestCheckKey` → success: 200 verified, 401
   `ErrInvalidKey`, 500 unverified.
3. With the local stack up, open the admin Users view, set a key with the provider
   field set to `openuncensored`, and a real key. Success: the key saves; a bogus key
   returns `invalid_key`.
4. Ask a question as that user. Success: the call runs on their key rather than the
   instance key.
