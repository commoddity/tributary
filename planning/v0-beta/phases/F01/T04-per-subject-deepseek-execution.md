# T04 — Execute metered generation with the subject's DeepSeek key

**Status**: Done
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
| 2026-12-16 | planned | Pending | Planned | execution plan filled | |
| 2026-12-16 | started | Planned | InProgress | execution started | |
| 2026-12-16 | closed | InProgress | Done | S1-S5 committed; make verify green | |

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

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-16
**Codebase snapshot:** after T03 (`88e1ed0`); `store.RevealProviderKey(ctx, subject, provider)` exists; `model.Chain` has statically built hops in `wire.go`; `GenerateRequest` has no subject; clarifier and research carry `owner`; suggestion pool is subjectless; genkit `compat_oai.RequestConfig.APIKey` supports per-request override, but the plan builds the DeepSeek caller per call instead.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F01 (stage-local id)
**Task:** T04
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Every metered DeepSeek call for a signed-in subject must use that subject's stored DeepSeek key (T02/T03) and never fall back to `TRIBUTARY_MODELS__DEEPSEEK_API_KEY`. A subject with no stored key is refused with a clear message. Embedding/rerank keep the instance DeepInfra key (unchanged; not on `model.Chain`). Subjectless utility work (`system:suggestions` pool, evals) keeps the instance env key. All tests use fakes/httptest — never a paid API.

**Binding design choices:**

1. **Subject in context** — new `backend/model/subject.go`: `WithSubject(ctx, subject) context.Context` and `SubjectFromContext(ctx) string`. The chain reads it per call.
   - `api/clarify.go` `postClarify`: after `usage.WithRecorder`, set `engineCtx = model.WithSubject(engineCtx, id.Subject)`.
   - `research/engine.go` `run`: `step(usage.WithRecorder(model.WithSubject(stepCtx, job.Owner), calls), job)` so every research step carries the job owner.
   - `research/clarify.go` `CorpusClarifier.Clarify`: set `ctx = model.WithSubject(ctx, owner)` at the top.
   - Suggestions and evals set no subject.
2. **Sentinel** — `model.ErrSubjectKeyMissing = errors.New("model: subject has no provider key")`; `model.ProviderKeyResolver interface { ResolveProviderKey(ctx context.Context, provider string) (string, error) }` in `backend/model/keyresolver.go`. A resolver reports a missing key with `ErrSubjectKeyMissing` (wrapped or direct).
3. **Dynamic DeepSeek hop** — `Hop` gains `ProviderKind string`, `ProviderConfig config.ProviderConfig`, `SubjectKey bool`. `Chain` gains `resolver ProviderKeyResolver` and `UseResolver(r ProviderKeyResolver)`. `buildHops` appends DeepSeek hops (`pc.Kind == "deepseek"`) with `SubjectKey: true` and no static caller, even when the env key is missing. Other providers keep the current env-key skip. `hopCaller(ctx, hop)`:
   - `hop.SubjectKey` and `SubjectFromContext(ctx) != ""`: if `c.resolver == nil` return `ErrSubjectKeyMissing`; call `c.resolver.ResolveProviderKey(ctx, hop.Provider)`; on error return it; else `newCaller(ctx, hop.Provider, hop.ProviderConfig, key)`.
   - `hop.SubjectKey` and no subject: use the env-key caller built at chain construction; if the env key was empty return `ErrNotConfigured` for that hop path (preserving today's skip semantics; build the env caller only when present).
   - otherwise use `hop.Caller`.
   - A resolver/`ErrSubjectKeyMissing` failure stops `Generate`/`Stream` immediately (no further hops, no env fallback). `wire.go` and `chain.go` change; `wire.go` already imports config.
4. **Per-call DeepSeek caller** — build with existing `newCaller` (genkit DeepSeek backend) using the resolved key; no cache in v0-beta (record as risk).
5. **Wiring** — `main.go` after `NewChainFromConfig`: `if st != nil { chain.UseResolver(stack.ProviderKeyResolver{Store: st}) }`. `backend/stack/provider_key_resolver.go`: `type KeyRevealer interface { RevealProviderKey(ctx context.Context, subject, provider string) (string, error) }`; `ProviderKeyResolver struct{ Store KeyRevealer }`; `ResolveProviderKey` reads `model.SubjectFromContext(ctx)`, calls `RevealProviderKey(ctx, subject, provider)`, maps `store.ErrProviderKeyNotFound` → `model.ErrSubjectKeyMissing`.
6. **Refusal copy** — clarify SSE: `error` event `{code: "key_missing", message: "add a DeepSeek API key in the admin panel before asking questions"}` with log `outcome=failure operation=clarify error_class=key_missing` (no key). Research start/edit/patchPlan: HTTP 400 `{"error":"key_missing","message":"add a DeepSeek API key in the admin panel before starting research"}` via `errors.Is(err, model.ErrSubjectKeyMissing)`.
7. **DescribeChat** — `TestNewChainFromConfig_skipsMissingKey` currently expects empty chain for DeepSeek without env key; update it to expect the subject-key hop present. Check `describe_test.go` and adjust `Ready`/`MissingAPIKeys` expectations to match (runtime ready; per-subject refusal happens at call time).

### Steps

1. Subject context + resolver interface + sentinel and failing chain tests (`backend/model/subject_key_test.go`; extend `openai_testutil.go` `OAIServer` to record `Authorization` headers). → verify: new tests fail for the intended missing API.
2. Implement `Hop` fields, `UseResolver`, `hopCaller`, `buildHops` change; update `wire_test.go` and `describe_test.go`. → verify: `go -C backend test ./model/...` passes and `go -C backend test ./...` compiles.
3. Add `backend/stack/provider_key_resolver.go` + unit test with a fake `KeyRevealer`; wire in `main.go`. → verify: `go -C backend test ./stack/...` passes.
4. Failing tests for subject propagation and refusal mapping (`api/clarify_test.go`, `api/research_test.go`, `research/engine_test.go`); implement `WithSubject` propagation in `api/clarify.go`, `research/engine.go`, `research/clarify.go` and `key_missing` mapping in `api/clarify.go` and `api/research.go` (`writeStartErr`, `edit`, `patchPlan`). → verify: `go -C backend test ./api/... ./research/...` passes.
5. Docs: grep `TRIBUTARY_MODELS__DEEPSEEK_API_KEY` / `DEEPSEEK_API_KEY` / model key text in `docs/`, `tributary.example.yaml`, `README.md`; update pages describing chat model keys to state signed-in generation uses the user's stored key and the env key serves subjectless utility/evals. Add `key_missing` to OpenAPI error descriptions where clarify/research error codes are enumerated. → verify: grep shows no stale claim; `make verify` green.

### Tests to add

- `backend/model/subject_key_test.go`: subject key appears in `Authorization` header; subjectless uses env key; missing key → `ErrSubjectKeyMissing` with zero upstream calls; DeepSeek hop kept without env key; `Stream` path uses subject key.
- `backend/stack/provider_key_resolver_test.go`: resolves via fake revealer; maps `store.ErrProviderKeyNotFound` → `model.ErrSubjectKeyMissing`; missing subject errors.
- `backend/api/clarify_test.go`: clarify sets subject on runner ctx; `ErrSubjectKeyMissing` yields SSE `key_missing` event.
- `backend/api/research_test.go`: `writeStartErr` maps `ErrSubjectKeyMissing` → 400 `key_missing`.
- `backend/research/engine_test.go`: step ctx carries `job.Owner` as model subject.

### Commit subjects

1. `V0B F01 T04 S1 Add the subject context and key resolver interface.`
2. `V0B F01 T04 S2 Resolve DeepSeek hop keys per subject in the chain.`
3. `V0B F01 T04 S3 Wire the store-backed provider key resolver.`
4. `V0B F01 T04 S4 Propagate the subject and map missing-key refusals.`
5. `V0B F01 T04 S5 Document per-subject DeepSeek key execution.`

### Verify commands

- `make verify`

### Risks / pitfalls

- Never log or return the resolved key; test with planted `sk-test-...` strings.
- `newCaller` for genkit DeepSeek initializes a genkit instance per call; acceptable for v0-beta volume, note in verification.
- `ErrSubjectKeyMissing` must not be swallowed by `shouldFailover`/`ErrAllProvidersFailed`; return it before the retry loop.
- `DescribeChat` and `wire_test.go` assumptions about missing env keys need updating, not weakening.
- `lint-comments` bans unexported doc comments and inline comments; `lint-numerals` needs `_` in 5+ digit literals.

### Pause points

- none

### Out of scope

- Reservation-from-assembled-prompt (T05), per-subject monthly cap (T06), key rotation UI (done), DeepInfra/embedding/rerank key changes, caching decrypted keys, multi-provider key resolution beyond DeepSeek.
