# T13 — Publish the runtime architecture diagram

**Status**: Pending
**Feature**: F03
**Origin**: moved from the MVP tree (old F15 T82) on 2026-12-16
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T12
**Next**: T14
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

The Architecture page shows the running system as an interactive diagram. The
directory tree already on that page stays. The README sketch stays.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-12 | created | — | Pending | Runtime architecture on the Architecture page | |
| 2026-12-16 | numbered | Pending | Pending | assigned T13 | |

## Requirements

- [ ] `docs/diagrams/architecture.json` and `docs/public/diagrams/architecture.html`
      are a showcase-quality architecture of the running system: browser, Vue app,
      API, auth server, database, embedding provider, model provider, optional
      reranker, and the operator CLI.
- [ ] The diagram does not pin source lines to a commit.
- [ ] `docs/src/content/docs/architecture.md` iframes
      `/tributary/diagrams/architecture.html` and links to that file full page. The
      directory tree on the page stays.
- [ ] The README Mermaid sketch is unchanged.
- [ ] Finalize uses the the pin pin and runs with the update check and the update notice
      disabled.

## Verification

- `make docs` exits 0, and `docs/dist` contains the architecture HTML at the iframe
  address.
- `git diff README.md` for this task is empty.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Author from the code that is built, not from F11–F14's pending intents. A later
  feature close-out updates the picture when that feature makes it false.
- The field names come from the pinned architecture schema, read in this task.
