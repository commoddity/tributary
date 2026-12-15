# T108 — A report's revision rounds are one block in its card

**Status**: Pending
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

- [ ] **S1, the payload carries the round.** `progressPayload` gains `rounds`, `gaps` (all of
      them, not the 3 the current line shows), `unsupported` and `unresolved`.
- [ ] **S2, the card draws them as one block.** `ResearchReportMessage.vue` takes a `revisions`
      prop fed by the thread's `research_progress` turns whose `payload.job_id` matches the
      report's job, and draws them with `Collapsible` under a header — *"How this report was
      revised · 2 rounds · 19 open"* — open while the job runs, collapsed once done. Unresolved
      items are deduped across rounds before rendering.
- [ ] **S3, the flat paragraphs stop.** `ChatView.vue` stops rendering those turns as flat
      paragraphs **when a report exists for that job**. No `created_at` change and no migration.
- [ ] A `research_progress` turn with `payload.failed` stays a paragraph outside the card: it is
      the terminal line a job wrote, not a revision of a report that exists.

## Tests to add

- `ResearchReportMessage.test.ts` — a report with two rounds renders one collapsed block listing
  the deduped unresolved items, and draws nothing when it has no rounds.
- `ChatView.test.ts` — this thread's eight messages render the report with one collapsed block
  above its prose, in place of three paragraphs below it; a failed job's line still renders
  outside the card.
- A Go test that `progressPayload` carries the four fields and that `gaps` is the whole list.

## Verify commands

```bash
yarn --cwd frontend vitest run src/components/ResearchReportMessage.test.ts src/views/ChatView.test.ts
go -C backend test ./research/ -v
make verify
```

## Risks / pitfalls

- **This changes a shape a browser test pins.** The spec in `ChatView.test.ts` that asserts the
  flat paragraphs moves with the block rather than being deleted.
- **PR #45 is open on this same file.** `ResearchReportMessage.vue` is where T93 and T94's views
  live and what #45 rewrote, so this task is the one likely conflict when the branch rebases.
- The dedupe is per unresolved item across rounds, not per round: the same gap reported in three
  rounds is one line, which is what makes "19 open" mean nineteen distinct items.
- A job that is still running keeps the block open; a finished one collapses it. That is the only
  state distinction, and it follows `payload.failed` and the report's existence, not a timestamp.
