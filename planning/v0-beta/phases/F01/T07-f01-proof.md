# T07 — F01 proof

**Status**: Pending
**Feature**: F01
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T06
**Next**: T08
**Layer**: L8
**Behavior change**: no
**Irreversible**: yes

## Description

Path: admin invites a user, hands over the ticket URL, the invitee sets a password and
signs in, the admin sets the user's DeepSeek key, and a metered call runs with it — end
to end against the real local ZeroAuthy stack. This task also reviews sign-in rate-limit
and password policy for cheap config hardening and updates the self-hosting docs for
admin-only onboarding, the ticket handoff, and the limits UI.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F01 intent | |

## Requirements

- [ ] Manual walkthrough on the local stack: admin invite → ticket URL → invitee sets
      password and signs in → admin sets the user's DeepSeek key → a metered call uses
      that key; spend is recorded against the subject.
- [ ] A user with no key is refused with a clear message; an invited user's role and
      limits behave as configured in the admin screen.
- [ ] Sign-in rate-limit and password-policy settings are reviewed and cheap config
      hardening applied (any auth-setting change pauses for explicit human yes).
- [ ] Self-hosting auth docs describe the admin-only onboarding policy, the ticket
      handoff, the sign-up guard, and the limits UI; gaps found while walking the path
      are fixed here rather than deferred.
- [ ] `make verify-all` green.

## Verification

- `make verify-all` green.
- The walkthrough is recorded in this task's completion notes (no secrets in the record).
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- This proof task is the feature's push branch for `/task-3-complete` /
  `/build-entire-feature`; it touches auth settings (`Irreversible: yes`), so pause for
  explicit human yes before any auth-config edit.
- Do not record real API keys, ticket URLs with live secrets, or session tokens in the
  walkthrough record.
