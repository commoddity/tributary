# T64 — Method requirements in front matter

**Status**: Pending
**Feature**: F11
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T63
**Next**: T65
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

A method document declares what its plan must contain, in front matter beside the
prose it already carries, and the loader validates the declaration against a closed
set of requirement kinds. This is the task that turns "requirements" from a Go
`if` statement into something an operator can declare.

F07 left one hard-coded rule: `Validate` refuses a single named source under
`compare-sources`. This task replaces it with the declared form, so the existing rule
becomes the first instance rather than a special case.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-06 | created | — | Pending | from the F11 intent | |

## Requirements

- [ ] Front matter gains a `requires` block: a closed set of requirement kinds, each with the
      message a reader should see when it is unmet.
- [ ] The loader rejects a method declaring an unknown requirement kind, at load time, naming
      the file. An operator typo fails where it was made, not three minutes into a harvest.
- [ ] `Plan.Validate` checks every requirement of the plan's method and returns the declared
      message.
- [ ] The hard-coded `compare-sources` rule in `internal/research/plan.go` becomes a declared
      requirement in `internal/skills/examples/compare-sources.md`, and the rule's existing
      test still passes.
- [ ] A method declaring no requirements behaves exactly as today.
- [ ] Tests: a plan violating a requirement is refused with the declared message; a plan
      meeting it is accepted; an unknown requirement kind fails to load.

## Verification

- `make verify` green.
- Removing `requires` from the shipped `compare-sources.md` makes its existing test fail,
  proving the rule is now declared rather than coded.

## Notes

- Keep the requirement set small and closed. Three methods do not justify a rules engine;
  if exactly one method needs a field, declare the field rather than generalising it.
