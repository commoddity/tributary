# T119 — Limit sign-in attempts at the ingress

**Status**: ✅
**Feature**: F08
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T50
**Next**: —
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no
## Description

Path: an operator applies the tracked ingress snippets and a scripted flood of sign-in
requests is refused at the proxy before it reaches the auth server, while a person
mistyping a password a few times is unaffected. The snippets live in the tracked
deployment directory, so the limits are reviewable and reproducible rather than one
host's settings.

Two layers, because they answer different attacks: nginx's `limit_req` and `limit_conn`
stop a flood from one address cheaply, and the auth server's own brute-force policy counts
failures per identity and locks the account out. The first is what this task ships; the
second is documented and turned on in the same operator step.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-27 | created | — | Pending | stub from the live-instance follow-ups | |
| 2026-12-27 | planned | Pending | Planned | execution plan filled on v0b-F08-T119-ingress-limits | |
| 2026-12-27 | complete | Planned | ✅ | tracked includes, parse test, two-layer docs; the reload is the operator's step | |

## Requirements

- [ ] `docker/deploy/nginx/limits.conf` defines the zones and the limits; a per-host
      snippet includes it and applies `limit_req` to the auth host's `/u/`, `/oauth/token`
      and `/api/v2/` locations, and to the app host's `/v1/auth/` locations.
- [ ] `limit_req_status 429` with a `Retry-After` header, and `limit_conn` per address, so a
      flood gets a definite answer rather than a hung connection.
- [ ] The snippets are proven by a test that parses them: the zones exist, every limited
      location names a zone, and the burst and rate are the documented numbers.
- [ ] `docs/src/content/docs/self-hosting/split-deployment.md` carries the two-layer
      explanation, the auth server's brute-force settings, and the operator step.
- [ ] `make lint-deploy-hosts` passes: the snippets name no real host.
- [ ] `make verify` green.

## Verification

- `make verify` green, including the snippet test.
- Manual, on a real host: `ab` or a short loop of `curl` against the auth host's login
  endpoint from one address reaches the limit and then gets 429 with `Retry-After`.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- `limit_req_zone` belongs in `http {}`, so the snippet is an include for that block and a
  separate one for the server blocks; the docs say which file each goes in.
- The auth server's own limits are the second layer and are already on by default (ten
  failures, a thirty-day block); the doc names them so an operator does not assume nginx
  alone is the protection.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-27
**Codebase snapshot:** T50 closed. `docker/deploy/` holds the Compose file, the config overlay, the seed example and the ingest environment example. The split-deployment page describes the ingress in prose and an operator checklist, with no configuration. `scripts/check-deploy-hosts.py` scans `docker/deploy` and `docs/src/content/docs/self-hosting`.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F08
**Task:** T119
**Behavior change:** yes
**Irreversible:** no

### Context for executor

The ingress is the operator's, not the deployment's: `deploy.sh` never restarts the proxy.
What this task ships is the configuration to paste into it, in two files, plus a check that
they still say what the docs say.

Key paths: `docker/deploy/nginx/limits.conf` (new, `http {}` include),
`docker/deploy/nginx/site-limits.conf` (new, server-location include),
`scripts/test-nginx-limits.sh` (new), `Makefile` (`lint-nginx-limits`),
`docs/src/content/docs/self-hosting/split-deployment.md`.

Invariants:
- The snippets name no host: a `server_name` or a certificate path would be a real
  deployment value, and `check-deploy-hosts.py` refuses one.
- The auth server is rate-limited per address by zeroauthy already (50 r/s burst 200 per
  group); nginx is the cheaper outer wall, so its numbers are tighter, not looser.
- A person who mistypes a password twice must never see a 429: the burst is sized for a
  human, and the sustained rate is what stops a flood.

### Steps

1. **S1 — Write the two includes and prove them.** `limits.conf` defines
   `limit_req_zone $binary_remote_addr zone=auth_login:10m rate=12r/m`,
   `auth_api:10m rate=120r/m` and `app_auth:10m rate=60r/m`, plus
   `limit_conn_zone $binary_remote_addr zone=perip:10m`. `site-limits.conf` applies them to
   the named locations with `burst=8 nodelay` on the login pair, `limit_req_status 429`,
   `limit_conn perip 24`, and an `add_header Retry-After 60 always`. The test parses both
   files: every `limit_req` names a declared zone, the login rate is not looser than 12r/m,
   and neither file contains `server_name`, `ssl_certificate` or an IP literal.
   → verify: `scripts/test-nginx-limits.sh` fails on a loosened rate and passes on the
   shipped files; `nginx -t` is not available in CI, so the test is the gate.

2. **S2 — Document the two layers and the operator step.** The split-deployment page gains
   the include paths, the numbers and why they differ per location, the auth server's own
   brute-force defaults, and a checklist line. The page says plainly that the ingress is
   the operator's and that a deploy never touches it.
   → verify: `make lint-deploy-hosts` green; `make verify` green.

### Tests to add
- `scripts/test-nginx-limits.sh`: zone declarations, every `limit_req` naming a zone, the
  login rate ceiling, the 429 status and `Retry-After`, and the refusal of a host or key.

### Commit subjects
1. `V0B F08 T119 S1 Limit sign-in attempts at the ingress.`
2. `V0B F08 T119 S2 Document the two layers that stop a sign-in flood.`

### Verify commands
- `scripts/test-nginx-limits.sh`
- `make verify`

### Risks / pitfalls
- `limit_req_zone` in a `server {}` block is a configuration error, so the two files cannot
  be merged into one include.
- `add_header` is inherited only when the child block has none, so a location that already
  adds a header needs `Retry-After` repeated there; the test asserts it per limited
  location rather than once.
- A proxy in front of nginx makes every request look like one address; the doc says to use
  `real_ip` only when the front is trusted, and the snippet leaves it out.

### Pause points
- **Pause**: applying the snippets restarts the shared ingress, which serves other sites on
  that host. The task ships and proves the files; the reload is the operator's step.

### Out of scope
- A WAF or CAPTCHA.
- Changing zeroauthy's brute-force policy.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F08 T119 S1 Limit sign-in attempts at the ingress. | e38601f2 |
| S2 | V0B F08 T119 S2 Document the two layers that stop a sign-in flood. | 2e47f1a6 |
