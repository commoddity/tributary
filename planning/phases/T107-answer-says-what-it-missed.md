# T107 — The answer says what it did not read

**Status**: Pending
**Feature**: F18
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T106
**Next**: T108
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no
**Branch**: commits on `T95-two-views-proof`, as T106 does. Subjects are `F18 T107 Sn …`.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-15 | created | — | Pending | `clarify_answer.prompt` v18 told the model it had *the report's evidence* while the selection supplied 4 of 57 passages | |

## Description

Path: a reader asks a follow-up that the supplied passages only partly answer → the answer reads
what it has, and one quiet line says it read a subset → the reader knows an absence is not a
finding.

`clarify_answer.prompt` v18 opens: *"The numbered passages below are that report's evidence: the
passages it cited, and further passages from the same works."* That is an exhaustiveness claim
the selection does not deliver, and the run above supplied four passages of fifty-seven. A model
told it has the whole evidence answers as though an absence were a conclusion.

**Pause point.** `make eval-run MAX_COST=…` before the version bump lands, because the eval
suite scores chat answers through `clarify.Engine`. If the floor moves, revert the wording — not
the fix.

## Requirements

- [ ] **S1, the prompt states the selection, not the whole.** v18 → v19 replaces the
      exhaustiveness claim with: these are N of the report's M cited passages, others were
      omitted for length, an absence here is not evidence about the report.
      The sentence *"the passages it cited, and further passages from the same works"* must be
      gone.
- [ ] **S2, a reduced run says so, in the stored answer.** Append one `Limit:` line to the
      answer content when the selection was reduced — e.g. `Limit: this answer read 12 of the
      report's 57 cited passages; the rest were left out for length, so an absence here is not
      evidence about the report.` `splitResearchNotes` already parses a trailing `Limit:` line
      and `CitedAnswer.vue` already renders it in the notes block, so the line survives a
      reload and needs no new client state.
      **The plan this task absorbed proposed an `EventWarning` instead; that was wrong.**
      `CorpusClarifier.Clarify` persists only `save.Content` and `save.Citations`
      (`backend/research/clarify.go:118-121`), so a warning event renders once and is gone on
      the next load — for a fact about what the answer did *not* read, that is the wrong
      lifetime. A warning may still be emitted for a live-only signal, but the durable record is
      the line in the content.
- [ ] The full-run case shows nothing: the line is appended only when something was omitted.

## Tests to add

- `TestClarifyPromptStatesTheSelection` — v19 carries the supplied-of-cited counts and no
  exhaustiveness claim.
- `TestReducedAnswerEndsWithALimitLine` — a run that omitted passages stores a content ending in
  one `Limit:` line naming the supplied and cited counts; a full run stores none. The assertion
  is on the **stored** content, which is what makes the line survive a reload.
- `research-notes.test.ts` — a content whose last line is the reduced-set `Limit:` line parses to
  that one note and a body without it; two `Limit:` lines are still two notes, so appending one
  cannot eat a note the answer wrote itself.
- `CitedAnswer.test.ts` — a reduced payload renders the line once; a full payload renders no
  line, and the existing notes still render.

## Verify commands

```bash
make eval-run MAX_COST=<cap>    # pause point: green before the bump lands
go -C backend test ./clarify/... -v
yarn --cwd frontend vitest run src/components/CitedAnswer.test.ts
make verify
```

## Risks / pitfalls

- **A prompt version bump lands only after its eval run is green.** If the floor moves, the
  wording is reverted, not the fix.
- The line must not read as an error. It is a scope note, in the same voice as the existing
  `Limit:` notes, and it disappears when nothing was omitted.
- **The answer may already end with its own `Limit:` line.** `clarify_answer.prompt` asks for one
  ("what they do establish, and what they do not", line 66), so a reduced answer can legitimately
  carry two: the model's about the evidence's limits, ours about the selection. `splitResearchNotes`
  collects every trailing note line rather than one, so both render and neither overwrites the
  other — which is why the parser test asserts two stay two. If they read as redundant in
  practice, fold the selection into the prompt's own instruction instead of appending a line, and
  the counts have to be in the prompt for that to work.
