# T08 — Home-server Compose project and stack config

**Status**: Pending
**Feature**: F02
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T07
**Next**: T09
**Layer**: L4
**Behavior change**: yes
**Irreversible**: no

## Description

Path: home Compose up. A single namespaced Docker Compose project on the Ubuntu home
server runs `tributary-backend` (Go API), `tributary-auth` (zeroauthy), `tributary-db`
(ParadeDB, volume `tributary-prod-db`), and the built Vue web app, with pin digests,
`restart: unless-stopped`, healthchecks, the shared `proxy` network, and ollama/fakeembed
only as an optional profile. Existing `make dev-up` and the scratch DB path stay
untouched.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F02 intent | |

## Requirements

- [ ] A home Compose file defines the `tributary-*` services with the shared `proxy`
      network, pin digests, `restart: unless-stopped`, and healthchecks; the DB uses the
      new volume `tributary-prod-db`, never the scratch volume.
- [ ] The stack starts sign-in against the home auth server with an admin-created user;
      `.env` stays gitignored and an example env file is tracked without secrets.
- [ ] ollama/fakeembed are reachable only through an optional profile; production
      embeddings use the configured DeepInfra endpoint, never fakeembed/ollama.
- [ ] `make dev-up`, `make verify` and integration tests are unchanged on the scratch
      DB; any optional target uses explicit config only.
- [ ] Tests or config checks for the Compose change; the home stack comes up and
      survives a container restart with data intact.

## Verification

- `make verify` green; home stack brought up manually and restarted with data intact.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `local-stack.mdc`: do not touch other projects' containers on the home server,
  and never delete the scratch volume or the legacy `docker/compose/data/` directory.
- Privacy: no corpus specifics in tracked files, logs or docs.
