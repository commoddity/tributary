# T126 — Make the provider layer provider-neutral

**Status**: Pending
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

## Requirements

- [ ] `providers.<name>.subject_keys` is a config field. A hop whose provider
      declares it resolves the signed-in subject's key for that provider; every
      other hop uses the instance key. No code tests a provider kind to decide this.
- [ ] Migration: `user_provider_keys` primary key becomes `(subject, provider)`, the
      `CHECK (provider IN ('deepseek'))` is dropped, existing rows are copied
      forward, and a down file restores the previous shape. No destructive drop.
- [ ] The store and the admin handler validate a key through a per-provider check
      rather than `ValidateDeepSeekKey` directly. A provider with no specific
      validator gets a generic shape check.
- [ ] A key is checked live at save time only: the admin handler calls that
      provider's balance endpoint; 401 or 403 rejects it, a network error or 5xx
      stores it marked unverified. The metered path never makes that call.
- [ ] The four `key_missing` messages name the provider the chain needed, taken from
      the refusing hop, instead of saying "DeepSeek".
- [ ] Each provider appears at most once per chain and a refusal never loops; the
      last hop's refusal is an error. When the primary is uncensored, the fallback
      is the other uncensored provider.
- [ ] Tests: a user key is used by a non-DeepSeek hop; a hop without
      `subject_keys` uses the instance key; save rejects a 401 and accepts a 5xx as
      unverified; the message names the right provider; a chain with a repeated
      provider is refused or de-duplicated; a refusal on the last hop is an error.
- [ ] `make verify` green; DB integration test for the migration and the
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
