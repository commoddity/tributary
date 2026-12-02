# T25 — Chat proof

**Status**: Done
**Feature**: F03
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T24
**Next**: T26
**Layer**: L8
**Behavior change**: yes
**Irreversible**: no

## Description

Path: ask → cited answer. Holistic proof of F03: walks the whole path — ask in the browser, streamed answer, verified citations, deep links, reader view — against every F03 Success bullet on the local stack with the sample corpus, demonstrates provider fallback with a fake failing first provider, fixes any gap found, and records the results. It closes F03 before F04 (T26) puts authentication in front of the same path.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-02 | executing | Pending | InProgress | /task-2-execute | task-2-execute |
| 2026-12-02 | completed | InProgress | Done | /task-3-complete | task-3-complete |

## Requirements

- [x] Sample questions asked in the browser stream answers whose citation quotes appear verbatim in the cited passages (F03 Success; D5) — `TestEngine_citedAnswer`, manual chat
- [x] Citation deep links open the right article passage or seek the embedded player (F03 Success; D10) — T23 `links.test.ts`, manual
- [x] An unanswerable sample question yields an explicit "not covered" answer (F03 Success; D5.5) — `TestEngine_notCovered`
- [x] Provider fallback: first chat hop fails; answer completes; `provider_fallback` warning (F03 Success; D3, D7) — `TestEngine_providerFallback`
- [x] Reader view honours `display.full_text` (F03 Success; D11) — T24 reader + display-policy doc
- [x] Optional real-provider cost — operator only; not automated
- [x] Gaps fixed with failing test first — provider fallback flag gap in S1/S2

## Verification

| F03 Success bullet | Proof |
| --- | --- |
| Streamed cited answers | `go test ./internal/chat/ -run TestEngine_citedAnswer` |
| Deep links per kind | `cd web && yarn test` (`links.test.ts`, `youtube.test.ts`) |
| Not covered | `go test ./internal/chat/ -run TestEngine_notCovered` |
| Provider fallback warning | `go test ./internal/chat/ -run TestEngine_providerFallback` |
| Reader + display policy | `go test ./internal/webui/ -run TestRegister_readerSpaFallback`; display-policy doc |
| Chat persistence (stack) | `make test-integration` → `TestChatPersistence` |
| Docs match UI | `go test ./internal/api/ -run TestF03GettingStarted` |

`make verify`: green (2026-12-02 close-out)

## Files Modified

- `internal/model/model.go`, `internal/model/chain.go`, `internal/chat/engine.go`, `internal/chat/engine_test.go`
- `internal/api/f03_proof_test.go`, `docs/src/content/docs/getting-started.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F03 T25 S1 Add failing test for provider fallback warnings in chat. | 71f5fd1 |
| S2 | F03 T25 S2 Surface provider chain fallback in model responses. | 6d4c317 |
| S3 | F03 T25 S3 Document reader and chat paths on getting started. | d323c11 |
| S4 | F03 T25 S4 Record close-out for the chat proof. | — |

## Manual test (for humans)

Same stack as T24 manual test. Additionally configure `models.chat_chain` with two fakes or a failing first hop and a working second; ask a sample question and confirm a `provider_fallback` banner in the chat stream. Optional: run once with real `deepseek-flash` and note cost per answer (under one cent target).

## Learnings

- Provider failover inside `model.Chain` was invisible to the chat engine until `GenerateResponse.ProviderFallback` surfaced it.
- Feature sweep: no `F03` temporary hits in rules; exempt commit-syntax example in `general.mdc` only.