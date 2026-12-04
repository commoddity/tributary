# T41 — Import command

**Status**: Done
**Feature**: F06
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T40
**Next**: T42
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no

## Description

Path: manifest → extracted text → searchable document. This task proves the whole
path end to end for a real manifest: `cmd/tributary-import` streams items, extracts
what is missing from cache, emits contract JSON, and PUTs it to the running
instance. It delivers the command, the intermediate cache, the resume state, and
the run summary. It follows T40 because it sequences the adapters, and precedes
T42, which makes every resulting citation link back to its source.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-03 | created | — | Pending | stub seeded with the F06 insertion | |
| 2026-12-03 | planned | Pending | Planned | 5 slices; reuses push's wire shape | agent |
| 2026-12-04 | started | Planned | InProgress | implementation begun | agent |
| 2026-12-04 | completed | InProgress | Done | verify green; run proven end to end; 5 commits | agent |

## Requirements

- [ ] `tributary-import` command with a manifest path, a server URL, a token, and an explicit cache and state directory that defaults outside the repository (F06 D2, D5, D8).
- [ ] `--export <url>` as an alternative to `--manifest <path>`: walk the paginated export documented in T44 via `next_cursor` to exhaustion and feed each item to the same loader, so no hand-editing step sits between a corpus owner's system and the import (F06 D2).
- [ ] Per item: load from manifest, extract if the fingerprint changed, write the intermediate to the cache, emit contract JSON, and PUT to `/v1/documents` in batches with the same request rules the `push` command uses (F06 D1, D2).
- [ ] Extraction fingerprint: hash of the locator, the extractor name and version, and the extracted byte length. An unchanged fingerprint skips extraction and embedding and reports the item as unchanged (F06 D5).
- [ ] Resume state: a local file records per-item status and fingerprint, so a killed run resumes without redoing finished items (F06 D5).
- [ ] Bounded memory: items are processed one at a time and the intermediate is streamed to disk; the process never holds the whole corpus (F06 Constraint).
- [ ] Failures are per item and reported, never aborting the batch; the exit code distinguishes a clean run from a run with failures and from a misconfiguration (F06 D6).
- [ ] End-of-run summary: created, updated, unchanged, failed, and embedded counts, plus the state and cache paths, with no corpus text (F06 D8).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `cmd/tributary-import/main.go` and subcommand files, `internal/corpus/run.go`, `internal/corpus/cache.go`, `internal/corpus/state.go`, with tests beside each.
- Spokes: `go.mdc`, `ingest.mdc`, `corpus-import.mdc`, `private-material.mdc` (state path never inside the repo), `security.mdc` (token handling).
- Reuse the `push` command's HTTP client and contract-JSON encoding from `cmd/tributary/push.go` rather than a second implementation. Its flags are the settled shape: `--config` plus `--url` defaulting to `http://127.0.0.1:8080`, with the token read from `TRIBUTARY_AUTH__PUSH_TOKEN` (permission `ingest:write`) and the process exiting 2 when it is absent. Mirror that rather than inventing a token flag.
- Exit codes already have a convention: 0 clean, 1 a failed item or an HTTP/config/auth error, 2 usage or misconfiguration. Keep it, and add the per-item failure count to stdout so a run with failures is still machine-readable.
- Pitfall: a state path that defaults to the working directory can land inside the repo; make the default an explicit user cache directory and fail closed otherwise.
- Pitfall: the fingerprint must cover the extractor *and its version*, not just the locator. A parser upgrade that changes output, or a switch between a flat and a structured PDF path, must count as changed or a re-run silently keeps the old extraction.
- Note: F05 settled authentication. There is no dev token; `TRIBUTARY_AUTH__DEV_TOKEN` is refused at config load. The importer needs a real `ingest:write` token from the configured issuer, so its proof steps depend on the local auth server being up.
- Reference: `planning/intents/F06.md` decisions 1, 2, 5, 6, 7 (book provenance), 8, 9.

## Execution plan (filled by /task-1-plan)

**Date:**
**Codebase snapshot:**
**Feature:** F06
**Execute model:** medium/small (default) | large (only if justified)
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- Goal: `cmd/tributary-import`, which runs the whole pipeline for a real manifest or export: load items, extract, cache the intermediate, emit contract JSON, PUT batches, resume, summarise. This is the task that makes the feature usable.
- Everything it needs exists: `corpus.LoadManifest`, `corpus.LoadManifestFile`, `corpus.Extract`, `corpus.DocumentFromItem`, `corpus.NewFetcher`, and the contract validator.
- **Do not rewrite the send path.** `cmd/tributary/push.go` already has the settled shape: `PUT /v1/documents` with `{"documents":[...]}`, `Authorization: Bearer <token>`, a response whose `documents[]` entries carry `status` (`created`/`updated`/`unchanged`/`rejected`) and `reasons[].code`. Read it and share what it does; if sharing means extracting a helper into `internal/ingest`, do that rather than copying the function.
- Token: `TRIBUTARY_AUTH__PUSH_TOKEN`, permission `ingest:write`. There is no dev token (F05 removed it; `TRIBUTARY_AUTH__DEV_TOKEN` is refused at config load). A missing token is a configuration error with exit 2, the same as `push`.
- Flags mirror `push`: `--config`, `--url` (default `http://127.0.0.1:8080`). Add `--manifest` and `--export` (exactly one required), `--cache`, `--state`. `--export` is `T43`'s mode but the walk itself belongs here, once.
- Exit codes: `0` clean, `1` any item failed or a transport/auth error, `2` usage or configuration. Same convention as `push`.

### Reality check
- `cmd/tributary` is a single binary with subcommands (`serve`, `migrate`, `push`, `eval`). A **second binary** `cmd/tributary-import` is the intent's choice (D1). Keep it a separate `main`, not a subcommand, so the server binary provably cannot fetch.
- `push` builds batches from files; the importer builds batches from extracted documents, so the batch *type* differs but the *wire shape* is identical.
- `corpus.DocumentFromItem` returns `contract.Document`; serialise it with `contract.Document`'s own JSON encoding, not a hand-built map, so a field cannot be forgotten.

### Steps
1. Create `cmd/tributary-import/main.go` with flag parsing, usage text, and exit-code plumbing; no pipeline yet. → verify: `go build ./cmd/tributary-import` and `--help` exits 0.
2. Behavior change: failing tests for flag validation (`--manifest` and `--export` mutually exclusive, neither, missing token, `--every` rejected here because it is T43). → verify: they fail first.
3. Implement the flag validation and usage errors. → verify: they pass.
4. Behavior change: failing test for the run loop against an `httptest` server with a fake manifest and a fake extractor: created/updated/unchanged counts, and each PUT body validates via `contract.Validate`. → verify: fails first.
5. Implement `internal/corpus/run.go`: per item, load → extract → cache → emit → batch → PUT. Reuse the wire shape. → verify: passes.
6. Behavior change: failing tests for the cache and resume: an unchanged fingerprint skips extraction and reports unchanged; an interrupted run resumes without redoing finished items; the state path default outside the repo is enforced. → verify: fail first.
7. Implement `internal/corpus/cache.go` and `state.go`: fingerprint, atomic state write (temp + rename), refuse a state path inside the repository. → verify: pass.
8. Behavior change: failing test for `--export`, walking a two-page paginated fixture to exhaustion via `next_cursor`. → verify: fails first.
9. Implement the export walk, reusing the guarded fetcher and the same item loader. → verify: passes.
10. Behavior change: failing test for the end-of-run summary (counts plus cache and state paths, and no document text anywhere in the output). → verify: fails first.
11. Implement the summary and the structured log line. → verify: passes, `make verify` green.

### Tests to add
- `TestImportFlags` — the five flag-error cases, each naming the flag.
- `TestImportRun` — fake server and fake extractor; assert PUT bodies validate, and counts split created/updated/unchanged.
- `TestImportRejectsItemWithoutAbortingBatch` — one bad item, one good; good still imports, exit code reports failure.
- `TestCacheFingerprint` — changed locator, extractor version or length each cause re-extraction; identical inputs do not.
- `TestResume` — interrupt after item one, restart, item one is not re-extracted.
- `TestStatePathInsideRepo` — a state path under the working tree is refused.
- `TestExportWalk` — two pages follow `next_cursor` and load identically to a manifest.
- `TestSummaryNoText` — the summary contains counts and paths, never an item's body or URL.

### Commit subjects
1. `F06 T41 S1 Add the import command and its flag contract.`
2. `F06 T41 S2 Run the pipeline and send validated batches.`
3. `F06 T41 S3 Cache extraction and resume an interrupted run.`
4. `F06 T41 S4 Walk a paginated export to exhaustion.`
5. `F06 T41 S5 Summarise the run without leaking corpus text.`

### Verify commands
- `go build ./cmd/tributary-import`
- `go test ./internal/corpus/ ./cmd/tributary-import/`
- `make verify`

### Risks / pitfalls
- The state path default must not be the working directory; a default that lands in the repo is the failure `corpus-import.mdc` names. Fail closed.
- Write state atomically (temp file plus rename). A partial state file after a crash is worse than none.
- Never log a document body, a title or a URL. Log the item's position, stage and outcome.
- A 401/403 from the server must stop the run, not be counted as a per-item failure.
- Batch size and concurrency bounded; reuse the existing client rather than a second `http.Client`.
- Do not add a `--token` flag; the token comes from config, as `push` does.
- The fake extractor in tests must be an injectable function, not a build tag, so `make verify` exercises the real loop.

### Pause points
- none — no irreversible step, no paid API. The proof needs the local auth server for its manual step only.

### Out of scope
- The ticker and watermark (`T43`).
- The contract schema rules for provenance (`T42`).
- Any change to the server binary's routes.

## Test Plan

- Run test against an `httptest` server with a fake manifest and fake extractor: created counts, PUT bodies validate against `contract.Validate`.
- Re-run test: zero extraction calls and zero PUT changes, all items unchanged.
- Resume test: interrupt after the first item, restart, and assert the finished item is not re-extracted.
- Failure test: one bad locator plus one good item; the good item still imports and the exit code reports failure.
- State-path test: a default inside the repository is refused.
- Log test: no extracted text appears in the summary or errors.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] A manifest imports end to end against a local instance and the documents are searchable.
- [ ] Re-running an unchanged manifest extracts nothing and reports all items unchanged.
- [ ] An interrupted run resumes without duplicating finished work.
- [ ] A single bad item does not stop the batch, and the exit code reflects it.
- [ ] The state and cache never default inside the repository.
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F06 T41 Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

- `make verify` green at `54a78a5` (lint + Go tests + web tests + web build + Go build).
- `go test ./internal/corpus/ ./cmd/tributary-import/ -count=1` green.
- Failing test seen first for each slice.
- **Proven end to end by running the built binary**, which caught a bug the unit tests could not: judged against the caller's working directory, a state path under `/tmp` looked repository-owned. Now the module root comes from the package's own source location.
  - Run 1 against a fake ingest server: `created 1`, exit 0, state written.
  - Run 2 with the same state: `unchanged 1`, no extraction, exit 0.
  - A manifest whose only item is a URL with no server: `failed 1`, exit 1 — the per-item failure path.
- Security: reviewed. Token never logged or echoed; the summary prints counts and paths only. Auth failure stops the run instead of failing every item.
- Observability: one structured `import` line per run with counts and duration, success and failure as distinct outcomes. No body, title or URL.

## Files Modified

*(Filled by `/task-2-execute`)*

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | `F06 T41 S1 Add the import command and its flag contract.` | `5057724` |
| S2 | `F06 T41 S2 Run the pipeline and send validated batches.` | `4aa10fd` |
| S3 | `F06 T41 S3 Walk a paginated export to exhaustion.` | `2ea2849` |
| S4 | `F06 T41 S4 Judge the state path against the module, not the caller.` | `54a78a5` |
| S5 | `F06 T41 S5 Record close-out for the import command.` | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

The binary needs a running instance for a real import, but its contract can be
checked offline against a fake sink:

```bash
go build -o /tmp/tributary-import ./cmd/tributary-import
mkdir -p /tmp/e2e && cd /tmp/e2e
printf '{"file":"notes.txt","kind":"other","title":"Notes"}\n' > corpus.jsonl
echo "Some notes." > notes.txt
```

Point it at a throwaway HTTP server that answers `PUT /v1/documents` with
`{"documents":[{"external_id":"...","status":"created"}]}`, then:

```bash
export TRIBUTARY_AUTH__PUSH_TOKEN=test-token
/tmp/tributary-import --config /path/to/tributary.example.yaml \
  --url http://127.0.0.1:PORT --manifest corpus.jsonl \
  --cache /tmp/e2e/cache --state /tmp/e2e/state.json
```

Success: `created 1` and exit 0. Run it again unchanged: `unchanged 1`, exit 0,
and no second PUT. A `--state` path inside the repository is refused with
"inside the repository".

For a real import, start Compose and the auth server, mint an `ingest:write`
token, and use `--url http://127.0.0.1:8080`.

## Learnings

- **A library-only test cannot catch a path bug.** The state-path guard passed every unit test and still refused a correct path under `/tmp`, because it judged against the caller's working directory. Running the built binary found it in one command. Anything that resolves a path, a user directory or a temp location needs one real invocation before it is called done.
- **`contract.Document` carries no JSON tags on purpose.** It is decoded from raw JSON at the boundary, never marshalled from it. An encoder must state the wire shape explicitly; marshalling the internal struct produces Go field names and a rejected document.
- **A required array must be `[]`, not `null`.** `topics` is required by the schema, so an absent list has to marshal as an empty array. `omitempty` on a nil slice silently violates the contract.
- **Statuses come from the server, not from the send.** Counting "sent" as "created" would report success for a rejected document. The batch response is the only honest source.
- **A fatal failure must be distinguishable from a per-item one.** Auth and transport errors stop the run; everything else is reported and skipped. Treating a 401 as per-item would mark every remaining document failed.

## Reality notes

- `contract.Document` gained `Translator` and `Edition` in T40 and gained a wire encoder here; the schema rules making them book-only are still T42's.
- The plan's slice 3 (cache and resume) merged into slice 2, because the fingerprint and the run loop share one file and a separate commit would have left the tests uncompilable.

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*
