# T12 — Pin the Archify renderer

**Status**: Pending
**Feature**: F03
**Origin**: moved from the MVP tree (old F15 T81) on 2026-12-16
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T11
**Next**: T13
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no

## Description

Archify `v3.3.5` is available to an agent at a pin, in a gitignored cache, with the
update check off. The skill and the spoke say how to finalize a diagram. `make verify`
does not download the tool and does not render.

This task does not draw a diagram. F11–F14 do not block it: the pictures are of the
system that is built when the later tasks run.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-12 | created | — | Pending | Pinned renderer, skill, and spoke | |
| 2026-12-16 | numbered | Pending | Pending | assigned T12 | |

## Requirements

- [ ] `docs/diagrams/ARCHIFY_VERSION` is `v3.3.5`. `make archify-fetch` curls that tag
      and extracts the `archify/` directory into a gitignored cache. The skill tree is
      not committed. The target does not use `npx`.
- [ ] The fetch documents finalize with `ARCHIFY_UPDATE_CHECK_DISABLED=1` and
      `ARCHIFY_UPDATE_NOTICE_DISABLED=1`.
- [ ] `.cursor/skills/archify-diagrams/SKILL.md` names the cache path, the pin file,
      those two flags, and the finalize invocation for `architecture`, `lifecycle`,
      and `erd`.
- [ ] `.cursor/rules/archify.mdc` records the pin, the cache, and that verify does not
      render. The hub spoke table links to it.
- [ ] `.archify/` and the cache directory are gitignored.

## Verification

- `make verify` green, and its log shows no fetch and no Node render of a diagram.
- `make archify-fetch` is not a dependency of `make verify`.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Finalize's browser check needs Chromium on the machine that renders. That need
  belongs to the diagram tasks. This task only makes the binary reachable.
- Read the pinned package's own skill for the finalize command. Do not invent flags.
- Docs opened for the pin: https://github.com/tt-a1i/archify (tag `v3.3.5`, stable
  line stated in the README as of 2026-12-12).
