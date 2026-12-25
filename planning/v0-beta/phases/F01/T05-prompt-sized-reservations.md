# T05 — Estimate usage reservations from assembled prompts

**Status**: Done
**Feature**: F01
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T04
**Next**: T06
**Layer**: L4
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the clarification route reserves from the assembled prompt rather than the raw
question. `backend/api/clarify.go` currently reserves with `PromptBytes: len(question)`,
so a large assembled prompt reserves almost nothing and concurrent requests all pass the
cap. The handler gathers passages and assembles the prompt before opening the SSE
stream, estimates tokens/bytes from the assembled prompt, and reserves before streaming.
Chat and research steps are checked to confirm they reserve from their assembled prompt
bytes too.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F01 intent | |
| 2026-12-16 | planned | Pending | Planned | execution plan filled on v0b-F01-T05-prompt-sized-reservations | |
| 2026-12-16 | started | Planned | InProgress | execution started | |
| 2026-12-16 | closed | InProgress | Done | S1-S4 committed; make verify green | |

## Requirements

- [x] The clarification handler resolves passages and renders the full prompt before
      calling `Reserve`, and passes `PromptBytes` estimated from that assembled prompt,
      not from `len(question)`.
- [x] The reservation happens before the SSE stream is opened, so a cap refusal is a
      normal HTTP error response rather than a mid-stream failure.
- [x] Quick chat and research step reservations are verified to estimate from their
      assembled prompts; any remaining `len(userMessage)` estimate is fixed.
- [x] Tests: a test proving the clarify reservation estimate tracks the assembled prompt
      size, and a test proving a refusal occurs before the stream opens; `make verify`
      green.

## Manual test

Nothing to test — the change is covered by unit tests (`PromptBytes`, `AssemblePrompt`, `TestPostClarify_reservesAssembledPromptSize`) and no paid API is called.

## Verification

- `make verify` green; `make test-integration` green where the ledger is touched.
- Definition of done: `planning/checklists/definition-of-done.md`.
- Reality notes (T04): there is no `POST /v1/chat` quick-chat route in the backend; the metered quick path is `POST /v1/research/{id}/clarify` (`usage.KindQuick`). Research jobs reserve a fixed `research.job_budget_usd` at creation and meter steps via `usage.Recorder`; the suggestion pool (`backend/stack/suggestion_meter.go`) already sums `len(msg.Content)` over all messages. Clarify is the only `len(question)` reservation remaining.
- Tests: `backend/clarify/prompt_test.go` (`PromptBytes` matches `PromptText` and tracks passage size); `backend/research/clarify_test.go` (`AssemblePrompt` counts gathered passages, writes no turn); `backend/api/limits_test.go` (`fakeLimiter.lastPrompt` equals the runner's assembled 48000 bytes rather than `len(question)`, and the cap refusal is 429 JSON with no SSE bytes); `backend/api/clarify_test.go` (missing report still streams the `report_not_found` error event by falling back to `len(question)`).

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-16
**Codebase snapshot:** after T04 (`9301c06`); `backend/api/clarify.go` reserves in `reserveUsage` (line 269) with `PromptBytes: len(question)` before `startSSE`; `research.CorpusClarifier.Clarify` reads the report, starts the chat turn, gathers passages (`Engine.Gather`), then runs `Engine.AnswerFrom` (which fills `answerPrompt`). `model.Chain.Generate` takes `model.GenerateRequest{Messages: [{Role: "system", Content: ...}]}`; `usage.PromptTokens(promptBytes)`/`usage.Estimator` are the single token/byte estimator. There is no `POST /v1/chat` quick-chat route in v0-beta: clarify is the metered quick path (`usage.KindQuick`), research job creation reserves `research.job_budget_usd`, and the suggestion pool (`stack/suggestion_meter.go`) already sums `len(msg.Content)` over `req.Messages`. Research steps do not call `usage.Limiter.Reserve`; they are metered per job through `usage.Recorder`/`spend`.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F01 (stage-local id)
**Task:** T05
**Behavior change:** yes
**Irreversible:** no

### Context for executor

A clarification currently reserves from `len(question)` (tens of bytes) so a large assembled prompt reserves almost nothing and concurrent requests all pass the cap. Change clarify so the prompt is assembled from the report's passages before the reservation, `PromptBytes` is the byte length of that assembled system prompt, and the reservation (and any cap refusal as JSON 429) happens before `startSSE`. Verify chat/utility and research paths reserve from their assembled prompts and fix any remaining `len(userMessage)` estimate.

**Binding design choices:**

1. **Public prompt-preview helper** — add `backend/clarify/prompt.go` with exported `PromptText(tmpl string, question string, in Context) string` that delegates to the existing `answerPrompt` (make `answerPrompt` call `PromptText` or rename; keep one implementation), and `PromptBytes(tmpl string, question string, in Context) int` returning `len(PromptText(tmpl, question, in))`. The token estimate stays `usage.PromptTokens(bytes)` inside `usage.Estimator`; do not add a second estimator. Note: the byte-based estimator (`bytesPerToken = 4`) under-counts CJK text; leave the shared ratio alone, out of scope.
2. **Clarifier preflight** — add to `research.CorpusClarifier` (or its interface) a `Prepare`-style call the API handler uses before `Reserve`. Concretely: add `Get(ctx, owner, id)` (existing) and a new method on `api.ClarifyRunner`: `AssemblePrompt(ctx context.Context, owner string, id uuid.UUID, question string) (int, error)` implemented by `CorpusClarifier` (and by `*research.Service` delegating to `s.Clarifier`). `CorpusClarifier.AssemblePrompt` performs the same steps as the start of `Clarify` up to gathering: `model.WithSubject`, `LatestReport`, `ResearchJobConversation` (missing → `store.ErrReportNotFound`), `documents` dedupe (same order), `Engine.Gather`, then `c.Prompts.Text(clarify.PromptFile)` and returns `clarify.PromptBytes(tmpl, question, passages)`. It writes nothing (no `BeginChatTurn`, no trace, no save). If `Engine.Gather` returns an error, return it. To avoid duplicate gather work, `Clarify` may re-gather (cheap in-memory; passages already in DB) — acceptable; do not thread a cache in v0-beta. Note: `api_limits_test` fake runners (`missingKeyRunner`, `failingRunner`) need the new method returning a small byte count (e.g. 16) so existing tests compile.
3. **Handler order** — in `postClarify`: after `Runner.Get` ownership check, call `Runner.AssemblePrompt(r.Context(), id.Subject, jobID, question)`. Map `store.ErrReportNotFound` to JSON 404 `report_not_found` (existing clarify SSE error code now a plain HTTP error since it happens before the stream; document the message "this job has no report yet") — wait, keep behavior compatible: current clients expect a 200 SSE `report_not_found` error event when no report. To preserve that contract, do NOT turn a missing report into a 404 here: if `AssemblePrompt` returns `store.ErrReportNotFound`, skip the preflight estimate and fall back to `PromptBytes: len(question)` so the stream opens and emits the existing `report_not_found` SSE event. Other `AssemblePrompt` errors: JSON 503/500? Use `h.reject(w, "clarify", http.StatusInternalServerError, "internal", "internal error")` with `error_class: internal` log (matches other pre-stream failures). Pass the resulting `promptBytes` into `reserveUsage(w, r, id.Subject, promptBytes)` (signature takes `int` instead of question string).
4. **Reservation before stream** — keep `reserveUsage` before `startSSE`; its 429 JSON path already satisfies "refusal before stream". Add/adjust tests in `backend/api/limits_test.go` and `backend/api/clarify_test.go`.
5. **Quick chat and research check** — record in this plan: quick chat route does not exist in the current API (clarify is the metered `KindQuick` path); the suggestion pool (`stack/suggestion_meter.go`) already sums `len(msg.Content)` over all request messages; research jobs reserve a fixed `research.job_budget_usd` at creation (`CreateResearchJob`), not per prompt; research steps meter actual spend through `usage.Recorder` per step. No `len(userMessage)` estimate remains in the backend (grep confirms). No product change needed for chat/research beyond the clarify path; note this finding in Verification and the task file.
6. **Tests** — `backend/api/limits_test.go`: a fake runner whose `AssemblePrompt` reports a large byte count (e.g. `100_000`) records the `usage.ReserveInput.PromptBytes` in `fakeLimiter`; assert it equals the assembled size, not `len(question)`. Also assert a cap refusal from that large estimate returns 429 JSON with `Content-Type: application/json` and no SSE bytes (`rec.Body` is JSON, not `event:`). `backend/clarify/prompt_test.go`: `PromptBytes` tracks passage text size (two prompts differing only by a long passage -> byte difference equals `len(passage)`; and the bytes equal `len(PromptText(...))`). `backend/research/clarify_test.go`: `CorpusClarifier.AssemblePrompt` returns the assembled prompt byte count (large with long chunks) and does not write a chat turn/save (assert `saved` empty and no `BeginChatTurn` side effects). `backend/api/clarify_test.go`: update `missingKeyRunner`/`failingRunner` with `AssemblePrompt`; add a case where `AssemblePrompt` returns `store.ErrReportNotFound` and the stream still emits the `report_not_found` error event.

### Steps

1. Add `backend/clarify/prompt.go` (`PromptText`, `PromptBytes`) and `backend/clarify/prompt_test.go`; make `answerPrompt` delegate. → verify: `go -C backend test ./clarify/...` passes (the PromptBytes test initially fails to compile until PromptBytes exists — write the test first and watch it fail).
2. Extend `api.ClarifyRunner` with `AssemblePrompt(ctx, owner, id, question) (int, error)`; implement `CorpusClarifier.AssemblePrompt` in `backend/research/clarify.go` and `(*Service).AssemblePrompt` delegate; add `AssemblePrompt` to fake runners in `backend/api` tests. Write failing tests in `backend/research/clarify_test.go` for `AssemblePrompt` byte count and no writes. → verify: `go -C backend test ./research/...` fails for the missing method, then implement and pass.
3. Thread `promptBytes` through `postClarify`: call `AssemblePrompt` before `reserveUsage`, fall back to `len(question)` only on `store.ErrReportNotFound`, map other errors to JSON 500; change `reserveUsage` to take `promptBytes int`. Add failing tests in `backend/api/limits_test.go` (reservation estimate follows the assembled size; refusal before stream) and `clarify_test.go` (missing-report fallback keeps SSE error). → verify: `go -C backend test ./api/...` passes; `make verify`.
4. Record the chat/research check in the task file (no remaining `len(userMessage)` estimate; suggestion pool sums message content; research reserves budget at creation) and update docs if any page states the old estimate (`docs/.../configuration.md` line 197 says "reserves a cost estimate" without the input; check `decisions/0020-usage-limits.md` wording "the person's daily count and the instance's month-to-date spend plus a reservation" — add that the estimate is sized from the assembled prompt). → verify: grep for stale wording; `make verify` green.

### Tests to add

- `backend/clarify/prompt_test.go`: `PromptBytes` equals `len(PromptText)`; grows by exactly the passage length; includes the question/template.
- `backend/research/clarify_test.go`: `AssemblePrompt` returns the byte count of the filled prompt over gathered passages and writes nothing.
- `backend/api/limits_test.go`: `fakeLimiter` records `PromptBytes`; clarify reserves the assembled byte count (not `len(question)`); over-cap refusal is 429 JSON before any SSE byte.
- `backend/api/clarify_test.go`: update runners with `AssemblePrompt`; missing-report path still emits SSE `report_not_found`.

### Commit subjects

1. `V0B F01 T05 S1 Add the assembled-prompt byte counter for clarifications.`
2. `V0B F01 T05 S2 Assemble the clarification prompt before reserving.`
3. `V0B F01 T05 S3 Reserve clarification usage from the assembled prompt.`
4. `V0B F01 T05 S4 Document prompt-sized usage reservations.`

### Verify commands

- `make verify`
- `make test-integration` (ledger-touching clarify integration test if run; local Compose DB)

### Risks / pitfalls

- Do not turn a missing report into a 404 JSON: existing SSE clients expect the `report_not_found` error event; keep the fallback to `len(question)` for that case.
- `api.ClarifyRunner` is implemented by `research.CorpusClarifier` and `*research.Service`; both need `AssemblePrompt` or the build breaks (`main.go` passes `svc`).
- `lint-comments` bans unexported doc comments and inline comments; exported helpers need doc comments starting with their name.
- `PromptBytes` uses `len(string)` bytes, matching `usage.Estimator`'s `promptBytes` input; keep it byte-based, not rune-based.
- `prompts.Loader.Text` reads embedded `clarify_answer.prompt`; if the template is missing return the error (don't silently use zero).

### Pause points

- none

### Out of scope

- Per-subject monthly cap (T06), changing `usage.Estimator` ratio, adding a quick-chat route, caching gather results between AssemblePrompt and Clarify, streaming-time re-estimation.

## Notes

- This absorbs the old F07 item recorded in the intent (`estimation from the assembled
  prompt`). See the F08 learning note about the reservation using the wrong input.
- The assembled-prompt estimate reuses `usage.Estimator` (via `PromptBytes` →
  `usage.PromptTokens`); no second token count exists.
- Quick chat and research: in v0-beta the metered quick path is
  `POST /v1/research/{id}/clarify` (`usage.KindQuick`) and there is no `POST /v1/chat`
  route. `backend/stack/suggestion_meter.go` already sums `len(msg.Content)` over all
  request messages. Research jobs reserve the fixed `research.job_budget_usd` at
  creation and meter each step through `usage.Recorder`. No `len(userMessage)`
  reservation remains.
- `AssemblePrompt` gathers passages once for the estimate and `Clarify` gathers again
  when the stream runs (both from the same database rows; no shared cache in v0-beta).
- Manual test: `Nothing to test` — covered by unit tests (`PromptBytes`, `AssemblePrompt`,
  `TestPostClarify_reservesAssembledPromptSize`) and no paid API is called.

## Learnings

Nothing to capture — session was routine.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F01 T05 S1 Record the prompt-sized reservations plan. | `7490499` |
| S2 | V0B F01 T05 S2 Assemble the clarification prompt before reserving. | `4eb7b46` |
| S3 | V0B F01 T05 S3 Reserve clarification usage from the assembled prompt. | `b24a1db` |
| S4 | V0B F01 T05 S4 Record prompt-sized reservation verification. | `28c6219` |
| S5 | V0B F01 T05 S5 Record close-out for the prompt-sized reservations. | — |
