# T17 — Publish the research lifecycle diagram

**Status**: Pending
**Feature**: F04
**Origin**: moved from the MVP tree (old F15 T83) on 2026-12-16
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T16
**Next**: T18
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

The research concept page shows the job machine as an interactive lifecycle. The
prose under the current diagram stays. The page's Mermaid `stateDiagram-v2` block
goes, so one picture of the machine remains.

The chain through the architecture task is index order. This diagram does not read the architecture
diagram. It needs the pin from the pin.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-12 | created | — | Pending | Research job machine on the research page | |
| 2026-12-16 | numbered | Pending | Pending | assigned T17 | |

## Requirements

- [ ] `docs/diagrams/research-job.lifecycle.json` and
      `docs/public/diagrams/research-job.html` are a showcase-quality lifecycle of
      `backend/research/state.go`: `planning` to `awaiting_review` to `harvesting`
      to `writing` to `reviewing` to `done`; a follow-up from `planning` to
      `harvesting`; `reviewing` back to `harvesting` at most twice; `failed` and
      `cancelled` from any state that is not already finished; a budget route to
      `writing` when evidence exists and to `failed` when it does not.
- [ ] The diagram does not pin source lines to a commit.
- [ ] `docs/src/content/docs/concepts/research.md` replaces the `stateDiagram-v2`
      block with an iframe of `/tributary/diagrams/research-job.html` and a link to
      that file full page. The prose under the block stays.
- [ ] Finalize uses the the pin pin and runs with the update check and the update notice
      disabled.

## Verification

- `make docs` exits 0, and `docs/dist` contains the lifecycle HTML at the iframe
  address.
- The research page no longer contains a `stateDiagram-v2` fence.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- The edges are `Allowed` and `BudgetRoute` in `backend/research/state.go`. A label
  on the review loop says the cap is two. A label on the budget route says it
  depends on whether evidence has been gathered.
