# T107 — The answer says what it did not read

**Status**: Pending
**Feature**: F18
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T106
**Next**: T108
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no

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
- [ ] **S2, a reduced run says so in the answer.** Emit `clarify.Reduced{Possible, Supplied}`
      through `EventWarning`; `CitedAnswer.vue` shows one quiet line under the prose, reusing
      `splitResearchNotes`' `Limit:` vocabulary so it looks like the notes already there.
      `backend/clarify/engine.go`, `backend/api/clarify.go`, `frontend/src/components/CitedAnswer.vue`.
- [ ] The full-run case shows nothing: the line appears only when something was omitted.

## Tests to add

- `TestClarifyPromptStatesTheSelection` — v19 carries the supplied-of-cited counts and no
  exhaustiveness claim.
- `TestReducedSetEmitsOneWarning` — a reduced run emits `Reduced` once; a full run emits none.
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
