# T19 — F04 proof

**Status**: InProgress
**Feature**: F04
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T18
**Next**: T20
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: Simple Retrieval is proved end to end on the real corpus: an answer with
Books/Articles lists, verified citations, work links, a follow-up round, and the
example pool, with all checks green.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-17 | created | — | Pending | stub from the confirmed F04 intent | |
| 2026-12-17 | planned | Pending | Planned | execution plan filled on v0b-F04-T19-f04-proof | |
| 2026-12-17 | started | Planned | InProgress | execution began on the task branch | |

## Requirements

- [ ] A live simple-retrieval session on the home corpus returns Books and/or
      Articles lists with explanations, links and verified citations.
- [ ] A follow-up in the same session runs another round successfully.
- [ ] The example-question pool for simple-retrieval is generated and offered in the
      UI.
- [ ] The setup panel shows no "Include specific sources" control.
- [ ] `make verify-all` green.

## Verification

- `make verify-all` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- 2026-12-17: Human confirmed a $2.00 USD cap for migration 00029, local stack rebuild, simple-retrieval suggestion generation, one live session, and one follow-up.

- Manual proof uses the home stack with a confirmed cost cap.


## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-17
**Codebase snapshot:** T18 closed on `69d6dd39` (`v0b-F04-T18-simple-retrieval-ui`), branch `v0b-F04-T19-f04-proof`. `simple-retrieval` is shipped (catalog, direct pipeline, follow-up, suggestion prompt, migration `00029`, UI hue/order/view/setup panel). The local stack database is at migration 28 with a populated corpus, 300 suggestion rows (100 each for the three older methods, 0 for `simple-retrieval`), one configured subject key, and local images that predate T17/T18. Frontend unit tests cover placement, hue, setup panel, examples, grouping and links. Playwright e2e has mocked coverage for three report shapes and panel timeline controls, but no simple-retrieval view or panel e2e.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F04 (stage-local id)
**Task:** T19
**Behavior change:** no
**Irreversible:** yes (home DB migration, image rebuild, paid live runs — paused for human cap)

### Context for executor

Goal: prove Simple Retrieval end to end on the real home corpus and close F04. Product code stays frozen unless the proof finds a defect.

Key decisions:
- **Add mocked e2e coverage** for the simple-retrieval view (`views.spec.ts`) and setup panel (`setup-panel.spec.ts`): Books/Articles lists, title/reader links, canonical links, interactive citations, and no `scope-works` / `scope-range` for `simple-retrieval`. No paid calls.
- **Live proof touches the local stack database and paid model calls:** applying `00029`, rebuilding/recreating the API and web images from this branch, generating the suggestion pool, and running the live simple-retrieval session + follow-up are all paused for a human-confirmed cost cap via `AskQuestion`. Never print secrets or corpus specifics.
- **Migration:** rebuild the host CLI from this tree if needed (`go build -o ~/.local/bin/tributary-cli ./cmd/tributary-cli` in `backend/`), run `tributary-cli migrate` with `TRIBUTARY_CONFIG="$PWD/tributary.yaml,$PWD/tributary.host.yaml"` after sourcing `.env` in the stack dir; confirm `goose_db_version` = 29 and the `research_suggestions_method` constraint allows `simple-retrieval`.
- **Rebuild stack:** use the operator's local image-rebuild target to recreate the API and web services; confirm healthy and `/readyz` ok.
- **Suggestion pool:** wait for the background `SuggestionRefresher` to see the missing `simple-retrieval` pool for the current fingerprint and generate 100 rows (paid); check DB count, authenticated `GET /v1/research/suggestions`, and the new-chat UI segment. If absent, inspect API logs for `suggestions_refresh` and restart `api`.
- **Live session:** `POST /v1/research` with `method: "simple-retrieval"` must return `state: "done"` on first response with no plan turn; verify Books and/or Articles sections, explanations, reader + canonical links, citations (`kind`, `document_id`, `deep_link`/`source_link`, verified quotes) and interactive popovers in the UI. Run a follow-up with `follow_up_of` (or UI Continue Report → Research) and confirm a second report turn, `follow_up_of` set, parent unchanged and citation offsets correct. Confirm the setup panel shows no "Include specific sources" and no date range.
- **`make verify-all`** needs Docker and a local test DB (`test_evals` or ephemeral ParadeDB); never point `TEST_DATABASE_URL` at the production database. If Docker is down, return `NEEDS_HUMAN: integration/e2e not run`.
- **Feature finish sequence:** write `planning/v0-beta/learnings/F04.md` (glossary table near top, mermaid per flow, file:line refs at HEAD, manual testing commands), run the in-chat claim check, run `/audit-rules` (fix all except PENDING_SCAFFOLD), re-run `make verify-all` green, push once, open PR into `main` with title `V0B F04 Simple Retrieval: direct corpus answers with Books and Articles lists.` Do not merge. Confirm all F04 INDEX rows ✅ and no live F04 rule hits.

Key files:
- `planning/v0-beta/phases/F04/T19-f04-proof.md`, `planning/v0-beta/phases/INDEX.md`
- `frontend/e2e/views.spec.ts`, `frontend/e2e/setup-panel.spec.ts` (mocked)
- `planning/v0-beta/learnings/F04.md` (finish sequence)
- operator local stack directory (untracked and outside this repo)

Invariants:
- No paid API call in tests/lint/CI.
- No secrets, tokens, corpus names or host-specific paths in tracked files.
- `make verify` green before every commit; `make verify-all` green before push/PR.
- Named-path staging only; subjects `V0B F04 T19 Sn <sentence>.`
- Never `docker compose down -v`; never touch other projects' containers.

### Steps

1. **Add mocked e2e coverage.** Extend `frontend/e2e/views.spec.ts` with a `simple-retrieval` report fixture (intro + Books and Articles sections with `identity_kind: "work"`, citations with `kind`, `document_id`, `deep_link`, `source_link`) and a test for lists, links and citations. Extend `frontend/e2e/setup-panel.spec.ts` with a `simple-retrieval` method choice asserting no `scope-works`/`scope-range`. → verify: `cd frontend && yarn playwright test e2e/views.spec.ts e2e/setup-panel.spec.ts` passes.
2. **Run `make verify`.** → verify: green.
3. **Pause point — home stack migration, rebuild and paid live proof.** Ask via `AskQuestion` for the USD cost cap and permission for migration 29, stack rebuild, suggestion generation, and one live session plus follow-up. → verify: explicit human answer with numeric cap recorded in Notes.
4. **Apply migration and rebuild.** Migrate the local stack database to 29 and confirm the constraint; rebuild and recreate the API and web services; confirm healthy and `/readyz` ok. → verify: `max(version_id)` = 29; constraint includes `simple-retrieval`; `curl -s http://127.0.0.1:8080/readyz` ok.
5. **Wait for the simple-retrieval suggestion pool.** Confirm 100 rows for the current fingerprint in DB, authenticated suggestions response contains the pool, and new-chat UI offers the segment. Restart `api` if the refresher did not fire. → verify: DB count 100; suggestions response has pool; UI segment shows questions.
6. **Live simple-retrieval session and follow-up.** Submit a question and verify first-response `done`, lists, links, verified citations and interactive popovers; open reader and popover. Send a follow-up via `follow_up_of` (or UI) and verify second report turn, parent unchanged, citation offsets. Confirm setup panel control exclusions. → verify: recorded observations in Notes with no secrets/corpus specifics.
7. **Run `make verify-all`.** Fix failures properly and re-run. → verify: exit 0; test DB is local/ephemeral, never production.
8. **Close out T19 and F04.** Follow `/task-3-complete` and `/build-entire-feature` finish sequence: Verification/Learnings/Manual test, mark T19 Done and INDEX ✅, dialectic, feature sweep (`rg -n '\bF04\b' .cursor/rules/`), docs/README/FUTURE sync, close-out commit, write `planning/v0-beta/learnings/F04.md`, claim check (`CLAIMS OK`), `/audit-rules` clean except PENDING_SCAFFOLD, `make verify-all` green, push branch, open PR into `main`, report URL. → verify: clean worktree; F04 rows ✅; learnings committed; claim check and audit clean; verify-all green before push; PR open.

### Tests to add
- `frontend/e2e/views.spec.ts`: mocked `simple-retrieval` report renders Books/Articles lists with reader/canonical links and interactive citations.
- `frontend/e2e/setup-panel.spec.ts`: `simple-retrieval` choice keeps method/types/news and hides `scope-works`/`scope-range`.

### Commit subjects
1. `V0B F04 T19 S1 Prove the simple-retrieval UI and setup panel in e2e.`
2. `V0B F04 T19 S2 Record the F04 proof results and close out the task.`
3. `V0B F04 T19 S3 Write the F04 study note.`

### Verify commands
- `make verify`
- `make verify-all`
- `cd frontend && yarn playwright test e2e/views.spec.ts e2e/setup-panel.spec.ts`

### Risks / pitfalls
- Live proof depends on the local auth session and a paid provider key; never print secrets or corpus specifics.
- Suggestion refresher runs every minute; failed generation retries after 5 minutes.
- Live calls may hit daily/monthly caps or provider timeouts; record as findings, do not change product behavior in a proof task.
- Follow-up must use `follow_up_of`/Continue Report → Research, not plain `POST /v1/research` with a conversation id.
- `make verify-all` must not run live Playwright specs (`TRIBUTARY_E2E_LIVE=1` stays unset).

### Pause points
- Step 3: migration 29 on the home DB, stack rebuild, paid suggestion generation, and live simple-retrieval session + follow-up require a human-confirmed cost cap.

### Out of scope
- New simple-retrieval features beyond the F04 intent; changes to other methods; F05 eval loop; non-proof backend changes.
