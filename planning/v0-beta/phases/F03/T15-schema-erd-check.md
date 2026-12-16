# T15 — Check the schema diagram against the migrations

**Status**: Pending
**Feature**: F03
**Origin**: moved from the MVP tree (old F15 T84) on 2026-12-16
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T14
**Next**: T16
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

The published schema diagram is an Archify ERD, and `make verify` fails when that
ERD disagrees with the migrations. The Mermaid generator goes away in the same
change. The chain through the lifecycle task is index order. This task needs the pin from the pin,
not the other two diagrams.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-12 | created | — | Pending | Structural check replaces the Mermaid generator | |
| 2026-12-16 | numbered | Pending | Pending | assigned T15 | |

## Requirements

- [ ] `docs/diagrams/schema.erd.json` and `docs/public/diagrams/schema.html` are a
      standard-quality ERD of every table and column in
      `backend/database/migrations/`. The diagram does not pin source lines to a
      commit.
- [ ] `tributary-cli erd` only checks that JSON. It fails on a missing or extra
      table or column, or a mismatched type, primary key, or foreign-key target.
      The failure names `docs/diagrams/schema.erd.json`. Nullability and cardinality
      are not compared.
- [ ] The Mermaid generator, the marked region in
      `docs/src/content/docs/reference/schema.md`, and `make erd` as a writer are
      gone. `make sqlc` no longer regenerates a diagram. `make erd-check` still runs
      on the verify path.
- [ ] The schema page iframes `/tributary/diagrams/schema.html` and links to that
      file full page. Its intro describes the check, not a generated Mermaid region.
- [ ] Tests cover a missing table, an extra column, a wrong type, a wrong primary
      key, and a wrong foreign key. The same change updates the `erd` sentence in
      `docs/src/content/docs/decisions/0032-operator-cli.md`, the erd analogy in
      `planning/FUTURE.md`, and adds ADR 0034: the published diagram is this ERD and
      the check is structural. The `make erd-check` row in
      `.cursor/rules/enforcement.mdc` stays.

## Verification

- `make erd-check` exits 0 on the committed JSON and exits non-zero on each of the
  five mismatches above.
- `make verify` green.
- `make docs` exits 0, and `docs/dist` contains the schema HTML at the iframe address.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Land the JSON, the HTML, and the removal of the Mermaid writer in one commit.
  Verify already checks the Mermaid region. Removing that region first leaves the
  tree red.
- `backend/erd` keeps the migration parser and drops Mermaid rendering and the
  Markdown splice. The JSON field names come from the pinned ERD schema, read in
  this task.
- A task that later edits a migration updates this JSON and re-finalizes the HTML
  in that same task. The close-out hook in the close-out hook does not do that work.
