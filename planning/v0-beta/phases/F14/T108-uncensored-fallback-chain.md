# T108 — Insert the uncensored hop and remove Llama

**Status**: Pending
**Feature**: F14
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T125
**Next**: T109
**Layer**: L5
**Behavior change**: yes
**Irreversible**: yes

## Description

Path: a DeepSeek refusal, empty answer, `blocked` finish or `content_filter`
finish fails over to the uncensored model T125 chose, and **Llama is removed
from the chain**. Chat and utility share that order. Peak hours still start on
DeepSeek. A missing OpenUncensored key skips that hop, leaving DeepSeek alone. A
configured hop with no price row refuses startup. A provider error that is not a
refusal retries DeepSeek once, then the uncensored hop once, then surfaces an
error naming the failed hop. If the 2026-12-27 blocked-finish failover and job
pin are not already on the branch, this task lands them before inserting the new
hop. A refused start must not surface as `plan_invalid`.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-27 | created | — | Pending | stub from the confirmed F14 intent | |
| 2026-12-28 | amended | Pending | Pending | Llama removed from the chain; depends on T125's model choice; retry-then-error recorded | |

## Requirements

- [ ] T107 recorded a pass against the citation and JSON bar. If it did
      not, stop.
- [ ] Pause for an explicit human yes before adding the provider egress
      and the instance key.
- [ ] Chat and utility chains are DeepSeek, then the uncensored id T125 chose.
      Llama is removed from the template, the configuration docs and the chain
      builder.
- [ ] Fail over on refusal, near-empty answer, `blocked`, `content_filter`
      and `sensitive`, including when `AllowShort` is set. A network error
      still fails over and does not pin the job.
- [ ] After a sensitive refusal, later calls on the same research job start
      on the next hop while the prompt still carries the question's
      distinctive terms. Persist that pin on the job.
- [ ] A non-refusal provider error retries DeepSeek once, then the uncensored
      hop once, then errors with the failed hop named. An uncensored refusal, an
      empty answer, or a second provider error ends the job as an error rather
      than silently.
- [ ] A missing OpenUncensored key skips that hop. A configured hop with
      no price row refuses startup. Uncensored calls use the instance key,
      the OpenUncensored price sheet, and the user's monthly cap.
- [ ] A signed-in call still requires the user's DeepSeek key. Missing key
      remains `key_missing`.
- [ ] One uncensored model id — the one T125 chose — with the existing thinking
      flags. If T125 chose GLM, record the residual-thinking caveat in the debug
      bundle rather than assuming `reasoning_effort: none` suppressed it.
- [ ] The reader sees the completed answer. A refused start does not
      return `plan_invalid`.
- [ ] Docs delete the different-family rule rather than rewriting it: the chain
      is two DeepSeek hops and the uncensored build is the last one.
- [ ] Tests use fakes: chain order, blocked failover, pin, missing-key
      skip, missing price row, and `key_missing`.

## Verification

- `make verify` green; chain tests prove DeepSeek → uncensored, that Llama is
  absent, that a retry-then-error path names the failed hop, and that a
  content-filter finish does not become `plan_invalid`.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `harness.mdc`, `yaml.mdc` and `security.mdc`. Open the provider
  docs in this session before writing a spoke; ask before adding one.
- Peak-all-to-uncensored routing stays out of scope.
- Resolve the Open section on the subjectless eval/utility key path
  before landing this task, or record the chosen default in the intent.
