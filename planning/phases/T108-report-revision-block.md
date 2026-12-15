# T108 — A report's revision rounds are one block in its card

**Status**: Done
**Feature**: F18
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T107
**Next**: T109
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no
**Branch**: commits on `T95-two-views-proof`, as T106 does. Subjects are `F18 T108 Sn …`.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-15 | created | — | Pending | One thread's eight messages render the report with three revision paragraphs *below* the prose they explain | |
| 2026-12-15 | planned | Pending | Planned | The payload carries the round; the card groups the job's own turns; a failure and a report-less round keep their lines | |
| 2026-12-15 | completed | Planned | Done | One block above the prose, deduped unresolved items, and the hasReport guard proven necessary by reverting it | |

## Description

Path: a job revises its report twice → the reader sees the report, with one collapsed block
above its prose saying how it was revised → the three paragraphs that used to sit below it are
inside that block.

Measured: the report row keeps `created_at` 12:23:43 while the revision lines land at 12:24,
12:27 and 12:30, and `ListMessagesByConversation` orders by `created_at`. So the lines render
below the report they describe. The order is not repairable by a timestamp; grouping is what
fixes it, and grouping needs the report to know which turns are its own.

`progressPayload` (`backend/research/conversation.go:527`) carries only `job_id` and `failed`,
so the card cannot yet draw a round.

## Requirements

- [x] **S1, the payload carries the round.** `progressPayload` gains `rounds`, `gaps` (all of
      them, not the 3 the current line shows), `unsupported` and `unresolved`.
- [x] **S2, the card draws them as one block.** `ResearchReportMessage.vue` takes a `revisions`
      prop fed by the thread's `research_progress` turns whose `payload.job_id` matches the
      report's job, and draws them with `Collapsible` under a header — *"How this report was
      revised · 2 rounds · 19 open"* — open while the job runs, collapsed once done. Unresolved
      items are deduped across rounds before rendering.
- [x] **S3, the flat paragraphs stop.** `ChatView.vue` stops rendering those turns as flat
      paragraphs **when a report exists for that job**. No `created_at` change and no migration.
- [x] A `research_progress` turn with `payload.failed` stays a paragraph outside the card: it is
      the terminal line a job wrote, not a revision of a report that exists.
- [x] A round whose job never wrote a report keeps its line too: there is no card to group it
      into, so hiding it would delete the only record of what the job did.
- [x] **S4, the docs say where a report keeps its history.** `research.md` states the block, why a
      timestamp could not fix the order, and the two cases that stay outside the card.
- [x] **S5, close-out.** Verification, Files Modified, Learnings and Manual test above, and the
      INDEX row marked ✅. The three client cases that pin the block's behaviour were written before
      the component changed, and the `hasReport` guard was proved by reverting it.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-15
**Codebase snapshot:** `0b995b7` on `T95-two-views-proof`
**Feature:** F18
**Behavior change:** yes
**Irreversible:** no

### Context for executor

A job that revises its report writes a `research_progress` turn per round (`noteReviewLoop`,
`noteRewrite`, `noteUnresolved`, `backend/research/conversation.go:548-605`). Those turns are
appended after the report row, and `ListMessagesByConversation` orders by `created_at`, so the three
paragraphs render *below* the prose they explain. No timestamp repair is honest: the report row
genuinely predates them. Grouping is the fix, and grouping needs the report card to know which
progress turns belong to its job.

Key files: `backend/research/conversation.go` (payload + the four note writers),
`backend/research/service.go:760-790` (where each is called), `frontend/src/lib/api.ts`
(`ResearchTurnPayload`), `frontend/src/components/ResearchReportMessage.vue`,
`frontend/src/views/ChatView.vue` (`:2029` the progress paragraph, `:1140` `planStopped`).

Invariants (`vue.mdc`): a component test that asserts rendered prose needs `await flushPromises()`
and `vi.waitFor`; `make web-typecheck` must be given `-p tsconfig.app.json`; `Collapsible` comes from
`@/components/ui/collapsible` (`PlanSection.vue:4` is the pattern). No new dependency.

### Reality check

- `progressPayload` is unexported and marshalled straight into the turn payload, so adding fields is
  backward compatible: an older stored turn simply has none, which reads as "no rounds".
- All five writers share the shape `AppendResearchTurn{Kind, Content, Payload: progressPayload{...}}`;
  each one already has the items it prints in hand, so the payload gains them without new plumbing.
- `service.go:760` already builds `payload := map[string]any{"unsupported", "gaps", "draft_notes",
  "rounds", "prompt_version"}` for the trace, so the four numbers exist at the same call site.
- `ChatView.vue:2029` renders the progress paragraph for every such turn, and `:1140`
  (`planStopped`) already matches a failed progress turn by `payload.job_id` — the same lookup this
  task needs, so it is one helper away.
- `ResearchReportMessage.vue` takes `payload`, `citations` and `content` today; `Collapsible` is
  already used by `PlanSection.vue`, so the block needs no new primitive.

### Steps

1. **S1 — the payload carries the round.**
   - In `backend/research/conversation.go`, `progressPayload` gains `Rounds int json:"rounds,omitempty"`,
     `Gaps []string json:"gaps,omitempty"`, `Unsupported []string json:"unsupported,omitempty"` and
     `Unresolved []string json:"unresolved,omitempty"`. Keep `JobID` and `Failed` as they are.
   - `noteReviewLoop` fills `Rounds: job.ReviewRounds+1`, `Gaps: gaps` — the whole list, not the
     three the visible sentence shows. `noteRewrite` fills `Rounds` and `Unsupported: notes`.
     `noteUnresolved` fills `Rounds`, `Unresolved: append(gaps, notes...)` **and** `Gaps`/`Unsupported`
     split at the call site, so the card can label each item. `noteFailure` sets `Failed` only.
   → verify: `TestProgressPayloadCarriesTheRound` fails first (no such fields, so the JSON has no
     `rounds`), then passes: a job with `ReviewRounds` 2 and seven gaps writes a payload whose
     `gaps` has seven entries, where the sentence names three.

2. **S2 — the card draws one block.**
   - In `frontend/src/lib/api.ts`, add `rounds`, `gaps`, `unsupported`, `unresolved` to
     `ResearchTurnPayload` as optional fields, with the `job_id` already present making a progress
     turn's payload the same type.
   - `ResearchReportMessage.vue` gains a `revisions` prop
     (`{ rounds: number; unresolved: string[] } | null`). When it is present and non-empty, render
     one `Collapsible` **above the `SectionHeading`** and above `CitedAnswer`, with a trigger
     reading `How this report was revised · N rounds · M open`, open while `payload` names a live
     job (`revisionOpen` prop, default false), collapsed otherwise. Its content lists the deduped
     unresolved items, one per row.
   - Dedupe happens in the component over a case-insensitive trimmed key, so the same gap reported in
     three rounds is one row — which is what makes "19 open" mean nineteen distinct items.
   → verify: `ResearchReportMessage.test.ts` gains a case for two rounds whose `unresolved` share one
     item: the block renders `2 rounds`, lists the deduped rows, and draws nothing when `revisions`
     is null.

3. **S3 — the flat paragraphs stop.**
   - In `ChatView.vue`, add `revisionsFor(jobId)` returning the merged rounds/unresolved for a job's
     progress turns, and pass it to `ResearchReportMessage` as `:revisions="revisionsFor(message.payload.job_id)"`.
   - The `v-else-if="message.kind === 'research_progress'"` paragraph gains
     `&& !revisionsFor(message.payload?.job_id).rounds` (or equivalently keeps rendering only when
     the turn is a failure or has no rounds), so a failed job's terminal line still renders outside
     the card.
   → verify: `ChatView.test.ts` gains a case where the thread holds a report plus two progress turns:
     the report renders one collapsed block and no `research-progress` paragraph exists; a third case
     with a failed progress turn still finds `research-progress-failed`.

4. **S4 — the docs say a report carries its history.**
   - `docs/src/content/docs/concepts/research.md` near line 165's follow-up section, or the report
     section's "A thread holds one report per job" paragraph: one sentence saying a report's revision
     rounds are one block above its prose, open while the job runs.
   → verify: `make verify` green, `make docs` builds.

### Tests to add

- `backend/research/report_revision_test.go` (exists): `TestProgressPayloadCarriesTheRound` — a job
  with `ReviewRounds: 2` and seven gaps writes a `research_progress` payload carrying
  `rounds`, `gaps` (all seven), and, for an unresolved note, `unresolved`.
- `frontend/src/components/ResearchReportMessage.test.ts`: `renders two rounds as one block` and
  `draws no revision block without rounds`.
- `frontend/src/views/ChatView.test.ts`: `a report carries its revision rounds above its prose`, and
  the existing failed-progress case still passes.

### Commit subjects

1. `F18 T108 S1 Carry each revision round on the progress turn.`
2. `F18 T108 S2 Draw a report's revision rounds as one block.`
3. `F18 T108 S3 Show a report with its history, not three paragraphs below it.`
4. `F18 T108 S4 Describe where a report keeps its revision history.`

### Verify commands

```bash
go -C backend test ./research/ -run TestProgressPayloadCarriesTheRound -v
yarn --cwd frontend vitest run src/components/ResearchReportMessage.test.ts src/views/ChatView.test.ts
make web-typecheck
make verify
```

### Risks / pitfalls

- **This changes a shape a browser test pins.** The spec in `ChatView.test.ts` that asserts the flat
  paragraphs moves with the block rather than being deleted: it becomes "the paragraph is gone and
  the block is there", not a deleted assertion.
- **A failed progress turn stays outside the card.** It is the terminal sentence a job wrote about
  itself, not a revision of a report that exists — so the condition is `failed || no rounds`, and the
  case is tested.
- The dedupe is per unresolved item across rounds, not per round.
- **`revisionsFor` must not merge another job's turns.** Two reports can live in one thread, so the
  match is on `payload.job_id` exactly as `planStopped` already does.

### Pause points

- none. No auth, no migration, no deletion, no paid run; the change is a payload field and a render.

### Out of scope

- A `created_at` change or a migration: the order is not repairable by a timestamp.
- Re-asking the writer or the reviewer for anything (T109 covers the reviewer's evidence).
- A per-item expand/collapse inside the block.

## Verification

- `make verify` green on `T95-two-views-proof`: golangci-lint, the comment, boundary, numeral,
  subject, guard, channel, e2e-live and sqlc checks, `go test ./...`, web lint/typecheck/test/build,
  Go build, fixture-term scan.
- `go -C backend vet -tags integration ./...` clean.
- `go -C backend test ./research/ ./report/ ./prompts/ ./stack/ ./api/` green.
- `yarn --cwd frontend vitest run`: **826 tests, 79 files**, all green. The three files this task
  touches directly are `ResearchReportMessage.test.ts` (21), `ChatView.test.ts` (69), and the new
  `report-view-revisions.test.ts` (4).
- `yarn vue-tsc --noEmit -p tsconfig.app.json` clean. A bare `vue-tsc` would have reported a pass
  having checked nothing (`vue.mdc`).
- `make docs` builds 60 pages.
- `make verify-all` stays for T110: this task added no route and no browser path.
- The `hasReport` guard was proven necessary, not assumed: reverting it to
  `failed || !revisionsFor(...)` fails `keeps a round's line when the job never wrote a report`
  (`1 failed | 68 passed`), and restoring it passes.

### Definition of done

- **Security**: no untrusted input path, auth or secret changed. The payload fields are written by
  the server from lists it already holds and rendered as text; `v-for` interpolation cannot inject
  markup.
- **Observability**: `Nothing to observe` — the block renders a payload the server already writes,
  and the progress turns it groups were already logged. The round number is the one new fact, and it
  is persisted on the turn.


## Files Modified

- `backend/research/conversation.go` (`progressPayload`, the four note writers)
- `backend/research/report_revision_test.go`
- `frontend/src/lib/api.ts` (`rounds`, `gaps`, `unsupported`, `unresolved`)
- `frontend/src/lib/report-view.ts` (`Revisions`, `mergeRevisions`), `report-view-revisions.test.ts` (new)
- `frontend/src/components/ResearchReportMessage.vue`, `ResearchReportMessage.test.ts`
- `frontend/src/views/ChatView.vue` (`revisionsFor`, `hasReport`, `jobRunning`, the progress paragraph), `ChatView.test.ts`
- `docs/src/content/docs/concepts/research.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Carry each revision round on the progress turn. | `90df0be` |
| S2 | Draw a report's revision rounds as one block. | `12976f4` |
| S3 | Show a report with its history, not three paragraphs below it. | `a0a2b37` |
| S4 | Describe where a report keeps its revision history. | `4df86bc` |
| S5 | Record close-out for the report that keeps its history. | — |

## Notes

**PR #45 is open on this same file.** `ResearchReportMessage.vue` is where T93 and T94's views live
and what #45 rewrote, so this task is the one likely conflict when the branch rebases. The file is
already this branch's, so the conflict is against `main`, not against the task.

## Learnings

**An order that is wrong in the data cannot be fixed in the view.** The three revision paragraphs sat
below the report because the report row genuinely predates them: it keeps the `created_at` of its
first write while each review round appends a fresh turn. Sorting by timestamp is therefore correct
and useless. The fix a reader wanted was not a new order but a grouping — the history belongs *with*
the thing it explains, and once the turns are grouped by job id the sort inside the group stops
mattering.

**Grouping needs an identity the payload did not carry.** `progressPayload` held only `job_id` and
`failed`, so the card could find its turns but could not say what any of them found. Adding `rounds`,
`gaps`, `unsupported` and `unresolved` is what turned "three paragraphs" into "2 rounds · 2 open":
the count comes from a field, not from counting DOM nodes or parsing the sentence the model-free
formatter wrote.

**A guard that hides content needs its own test, or it deletes records.** The first version of the
`ChatView` condition hid *every* progress turn that had a round, including one whose job never wrote
a report — so a job that revised and then failed lost the only line saying what it had done.
`hasReport` is the missing condition, and reverting it is how the test was proved to bite rather than
being written to pass.

**`v-if` on a collapsed `Collapsible` hides its children from the DOM.** Two test cases failed for
that reason before the fixture set `revisionOpen: true`, which is the component being honest: a
shut block's rows are not rendered, so a test that asserts on them must open it, exactly as a reader
would.

## Manual test

1. Start the local stack with the debug export on, run a research question, and let the job reach
   `done`. If its review found gaps, it will have revised at least once.

2. Open the thread. Success: above the report's prose, one block headed:

   ```text
   How this report was revised · 2 rounds · 2 open
   ```

   with a chevron; and **no** italic progress paragraph below the report's sources list.

3. Press the header. Success: it expands to a list of the items still open, each printed once even
   when two rounds reported it.

4. Confirm a running job keeps it open: start a second question and watch the card while the job is
   in `writing`/`reviewing`. Success: the block is unfolded while the job runs and folds once the
   report is final.

5. Force the failure case. Cancel or fail a job after it has written one revision round (the easiest
   way is a question whose budget runs out mid-review). Success: the revision line still appears as a
   paragraph in the thread, because there is no finished report to group it into, and a failed job's
   terminal line appears as a paragraph too.

6. Reload. Success: the block is still there with the same counts, because it is derived from the
   stored turns rather than from live state.

