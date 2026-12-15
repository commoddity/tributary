# T109 — A quote belongs to the chunk that holds it

**Status**: Pending
**Feature**: F18
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T108
**Next**: T110
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no
**Branch**: commits on `T95-two-views-proof`, as T106 does. Subjects are `F18 T109 Sn …`.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-15 | created | — | Pending | 13 of 95 quotes in one run are absent from the chunk their evidence row names, and the reviewer judged 240-rune clips instead of passages | |

## Description

Path: the harvest reads a joined passage → the row stores the chunk the quote actually came from
→ the reviewer is given the same full evidence the writer had → its "unsupported" verdict means
what it says.

Two defects, and the one that must land first is the attribution:

- **Evidence rows name the wrong chunk.** 13 of 95 quotes in one run are absent from their own
  chunk. Citation 6's quote (Jordan/Beirut) is in chunk `2672`, not `2671`. The prompt labels a
  joined hit with **its first chunk id** — `fmt.Fprintf(&b, "\n[chunk %d] %s",
  hit.ChunkIDs[0], …)` (`backend/research/harvest.go:892`) — and `byID` keys on the same id
  (`:683`). The model therefore echoes the first id for a quote drawn from any constituent, and
  `quoteIn` then checks the quote against the **joined** `hit.Passage` (`:688`), which contains
  the quote even when the named chunk does not. So the row is validated against one text and
  attributed by another.
- **The reviewer reads clippings.** `Review` is handed `rep.Markdown()` (`write.go:496`), whose
  footnote lines carry `clip(s.Quote, 240)` (`report.go:394`) instead of the evidence. This is
  why the reviewer called the Cairo claim unsupported against a chunk that states it, and why
  unsupported claims ran 16 → 27 → 10 across three rounds.

The fix is *not* in `evidenceOf`, which stores the id it is given: the id is wrong before it
arrives. It is in what the prompt labels and what the save loop validates against.

**Pause point.** `make eval-run MAX_COST=…` before slice 2's prompt version bump lands.

## Requirements

- [ ] **S1, a quote is stored with the chunk that holds it.** Label each constituent chunk in the
      read prompt rather than the hit's first, or locate the quote within the constituents at
      save time and store that chunk id and its locator. A quote found in no constituent is
      **dropped**, never attributed to the first. `backend/research/harvest.go` (`:683`, `:688`,
      `:892`), `evidenceOf`.
- [ ] **S2, the reviewer gets the writer's evidence.** `Review` receives the evidence block
      `Write` builds — full chunk text per cited id, clipped at `evidenceContextChars` — instead
      of `rep.Markdown()`'s 240-rune quotes. `backend/research/write.go` (`Review`, `writeDeps`),
      `backend/prompts/research_review.prompt` v1 → v2.
- [ ] The 240-rune clip stays for *rendering*: it is a footnote line, and shortening it is not
      this task's business. Only the reviewer's input changes.

## Tests to add

- `TestAJoinedHitStoresTheChunkThatHoldsTheQuote` — `//go:build integration`; a multi-chunk hit
  whose quote sits in the second constituent stores that chunk's id and locator, and the stored
  chunk's own text contains the stored quote. The 13 misattributed rows in this run would have
  failed it.
- `TestAQuoteInNoConstituentIsDropped` — it is not saved against the first chunk.
- `TestReviewIsGivenTheEvidenceNotTheMarkdown` — the review prompt carries the passage text and
  no 240-rune clipping.
- `TestReviewPromptName` — `research_review.prompt` is v2 and the version reaches the job's
  `prompt_versions`.

## Verify commands

```bash
go -C backend test -tags integration ./research/ -run 'TestAJoinedHitStoresTheChunkThatHoldsTheQuote|TestAQuoteInNoConstituentIsDropped'
go -C backend test ./research/ ./report/ -v
make eval-run MAX_COST=<cap>    # pause point: green before the bump lands
make verify-all
```

## Risks / pitfalls

- **This changes evidence rows that reports were written from.** It cannot rewrite stored rows;
  old jobs keep their misattribution and only new runs are correct. Say so wherever the finding
  is quoted, rather than presenting the 13 as current.
- **Slice order is causal, not numbered.** Attribution lands before the reviewer rework: handing
  the reviewer full text from wrongly-attributed rows would give it a confident wrong passage,
  which is worse than a clipping.
- A joined hit becomes several labels in one prompt. That lengthens the prompt for those hits;
  the read budget already counts `len(hit.Passage)` and is unchanged.
- The eval run is paid and needs an explicit cap. If a floor moves, the prompt wording is
  reverted, not the evidence fix.
