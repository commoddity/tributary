# T50 — Deploy the VPS TLS host

**Status**: Pending
**Feature**: F06
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T44, T49
**Next**: T51
**Layer**: L6
**Behavior change**: yes
**Irreversible**: yes
## Description

Path: the beta instance answers over HTTPS. The VPS runs the static Vue app behind the
existing ingress nginx, the Tributary API and zeroauthy; secrets come from environment
files or a secret store, never the image, and a tracked example env file carries no
secrets. The local stack stays on loopback by default; public binding is explicit
config.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F06 intent | |

## Requirements

- [ ] The HTTPS URL serves the web app, API and auth; sign-in works with an
      admin-created user.
- [ ] The VPS uses the existing ingress nginx as reverse proxy; an example env file is
      tracked without secrets and real secrets stay out of images and tracked files.
- [ ] Auth configuration changes pause for an explicit human yes; the local stack keeps
      its loopback default.
- [ ] No other project's containers on the home server or VPS are touched.
- [ ] Compose/config tests or checks cover the deployment files; `make verify` green.

## Verification

- `make verify` green; HTTPS sign-in verified manually on the VPS.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Auth configuration changes are irreversible; stop and ask before editing any auth or
  public-binding setting.
