# T56 — Beta-feedback config flag and beta-tester permission

**Status**: Pending
**Feature**: F10
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T49
**Next**: T57
**Layer**: L3
**Behavior change**: yes
**Irreversible**: yes
## Description

Path: an operator turns on the beta-feedback switch in the config file and grants the
beta-tester permission to a user through the existing admin role flow, so the app can
offer beta-feedback controls and accept submissions. The credential change is an auth
change and is paused for an explicit human yes before it is applied.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-18 | created | — | Pending | stub from the confirmed F10 intent | |

## Requirements

- [ ] `beta.feedback` is a file-only config key, default `false`, with startup validation
      and no environment-variable channel (`lint-config-channels.py` stays clean).
- [ ] `GET /v1/runtime` reports the beta-feedback capability only when the flag is on,
      and a test covers on/off.
- [ ] A new auth-server permission `beta:feedback` is defined in `backend/auth` and
      propagated through identity validation, the admin role flow and docs.
- [ ] The permission change is recorded as an auth change awaiting explicit human yes
      before the auth server configuration is changed.
- [ ] `make verify` green.

## Verification

- `make verify` green.
- Config test covers the file-only key and the no-env refusal; runtime test covers
  on/off; permission test covers unknown/known permission handling.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `accounts.mdc`, `zeroauthy.mdc` and `yaml.mdc`; never add an environment
  channel for a non-secret setting.
- Pause for an explicit human yes before changing auth-server configuration or role
  membership behaviour.
