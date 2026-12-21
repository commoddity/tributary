# T68 — Make writer and reviewer thinking toggles independent and code-overridable

**Status**: ✅
**Feature**: F05
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T64
**Next**: T69
**Layer**: L5
**Behavior change**: no
**Irreversible**: no

## Description

Path: the writer and reviewer thinking switches needed for an A/B comparison cannot
be varied without editing code. The assistant adds `research.writer_thinking` and
`research.reviewer_thinking` to the YAML config and exposes call-site overrides on
`WriteDeps`, recording the resolved setting in the debug bundle.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-21 | created | — | Pending | stub from F05 intent decision 17 | |
| 2026-12-21 | started | Pending | InProgress | implementation and tests | |
| 2026-12-21 | completed | InProgress | ✅ | S1 committed; `make verify-fast` green | |

## Requirements

- [ ] `research.writer_thinking` and `research.reviewer_thinking` accept `on` or
      `off`, default `on`, and reject anything else at config load.
- [ ] The resolved setting flows into the writer, draft repair, and reviewer model
      calls through `WriteDeps` fields that can be overridden in code at the call
      site without editing the config file.
- [ ] The debug bundle records the resolved writer and reviewer thinking policy.
- [ ] `make verify` green; tests pin config parsing and the request fields at both
      call sites; no test calls a paid API.

## Verification

- `go -C backend test ./config/ ./research/` and `make verify` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Default stays thinking-on; toggling off is an experiment setting for the
  off-peak writer/reviewer comparison, not a policy change.
- Writer and reviewer switches stay independent so one can be off while the other
  stays on.

## Commits

| S | Subject | SHA |
| --- | --- | --- |
| 1 | `V0B F05 T68 S1 Add independent writer and reviewer thinking toggles.` | `cbb52fe2` |
| 2 | `V0B F05 T68 S2 Record the thinking-toggle completion.` | `0306214d` |
| 3 | `V0B F05 T68 S3 Record the writer and reviewer thinking-off A/B result.` | `28ebaf92` |

## Learnings

- Toggles work end-to-end: the overlay is merged last, so a non-secret
  experiment setting needs no code change.
- Off-peak writer+reviewer-off A/B scored 38/48 (79%) vs 46/48 (96%) on the
  same 3 questions, at $0.5255 vs $1.0915. Faithfulness, citation precision and
  dialectical structure regress; both toggles stay default `on`.
