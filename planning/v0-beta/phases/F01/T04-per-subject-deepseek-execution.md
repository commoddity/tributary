# T04 — Execute metered generation with the subject's DeepSeek key

**Status**: Pending
**Feature**: F01
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T03
**Next**: T05
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a signed-in subject asks a question and the model chain resolves the DeepSeek hop
with that subject's stored key. `model.Chain` resolves DeepSeek API keys dynamically per
request/step from the subject's key stored in T02, with no fallback to an instance
DeepSeek key; a subject with no key is refused with a clear message. Embedding and
reranking keep the single instance DeepInfra key, and utility work without a reader
subject (for example `system:suggestions`) keeps the instance environment key.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F01 intent | |

## Requirements

- [ ] A key resolver interface resolves a provider key for a subject from the T02 store;
      the chain consults it per request/step instead of a fixed map for DeepSeek hops.
- [ ] A subject with a stored key calls DeepSeek with that key; a subject with no key is
      refused with a clear, user-facing message and never falls back to the instance
      DeepSeek env key.
- [ ] Clarify, quick chat and research steps all pass the reader subject through to the
      chain; embeddings and reranking still use the single instance DeepInfra key;
      subjectless utility work uses the instance env key.
- [ ] Tests: per-subject key selection, missing-key refusal at each entry point, no
      fallback to the instance env key, and the subjectless utility path keeping the
      env key; `make verify` green.

## Verification

- `make verify` green; no paid API calls in any test.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- `model.NewChainFromConfig` currently bakes one API key per provider into each hop
  (`backend/model/wire.go`); this task changes how DeepSeek hops obtain their key.
- Research steps can make several calls per job; the subject flows through the job's
  `owner_subject`, so the resolver must work for both the request paths and the research
  service.
- Check the harness/model spokes (`genkit.mdc`, `harness.mdc`, `accounts.mdc`) before
  editing the chain and service wiring.
