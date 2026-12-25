# T66 — Beta experiments and per-conversation variant assignment

**Status**: Pending
**Feature**: F10
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T65
**Next**: T67
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no
## Description

Path: an operator defines a research call-policy experiment in the file-only
`beta.experiments` config (for example writer or reviewer thinking on versus off),
beta-tester research conversations are assigned to one arm at random when they are
created, the assigned arm is applied to that conversation's calls and recorded on the
research job, and a controlled run can force a specific arm explicitly for paired A/B
comparison. When the config is unset, nothing extra happens and the behavior is
exactly today's.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-21 | created | — | Pending | stub from the confirmed F10 intent grilling | |

## Requirements

- [ ] `beta.experiments` is a file-only config key under `beta:` (default empty/off,
      no env channel): an experiment id, a description, named arms each mapping to
      call-policy overrides (starting with the F05 writer/reviewer thinking toggles
      plus a prompt/model override only if trivial), and arm weights (default equal);
      startup validation refuses an unknown setting or an arm with no overrides.
- [ ] A research conversation created while an experiment is active is assigned an arm
      by random draw weighted by the config; the assignment is stable for that
      conversation and its follow-up jobs.
- [ ] An explicit arm override (API request field and `tributary-cli` flag) wins over
      random assignment and is recorded as forced rather than random; without an
      explicit override the server's assignment applies. The skill's paired mode uses
      this override to run both arms on the same questions.
- [ ] The assigned or forced experiment id and arm are applied to every research call
      in the job through the existing per-call policy plumbing (F05 T64), and recorded
      on the research job row (migration, no destructive change), the debug bundle,
      the telemetry record (T65) and the JSONL export/API; never shown in the tester
      chat UI.
- [ ] With `beta.experiments` unset, assignment, recording and call policy are
      unchanged and no new row data is written.
- [ ] Tests cover config validation, weighted assignment determinism, explicit
      override precedence, call-policy application, recording in job/bundle/telemetry
      and the flag-off no-op path; `make verify` green.

## Verification

- `make verify` green; unit tests cover config parsing/validation, weighted
  assignment, forced override and call-policy wiring.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `yaml.mdc`, `database.mdc` and `go.mdc`: config keys are additive and
  documented in `tributary.template.yaml`; the migration is additive and regenerated
  with `make sqlc`.
- Builds on T65 telemetry rows and F05 T64's per-call policy (thinking/temperature
  and its debug-bundle record); do not invent a second policy mechanism.
- No multi-experiment concurrency and no user segmentation beyond the conversation
  assignment in v1.
