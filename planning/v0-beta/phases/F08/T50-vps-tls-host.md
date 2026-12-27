# T50 — Deploy the VPS TLS host

**Status**: Pending
**Feature**: F08
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T114, T87
**Next**: T51
**Layer**: L6
**Behavior change**: yes
**Irreversible**: yes
## Description

Path: the beta instance answers over HTTPS with a tracked, host-agnostic deployment
file. The VPS runs the static web app, the Tributary API and zeroauthy as stateless
processes with explicit memory caps and size-capped logs; the ingress that already
serves other sites terminates TLS for an app host and a separate auth host. `/readyz`
reports the running version so a deploy can prove which build answers. Ingress vhosts,
certificate SANs and host settings are an operator checklist, never part of a deploy.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F08 intent | |
| 2026-12-27 | revised | Pending | Pending | reshape for the split topology, memory caps and the version field | |

## Requirements

- [ ] A tracked deployment Compose file defines web, api and auth only (no database
      service), pins every image by digest, sets a hard memory cap with an equal swap
      limit per service, caps container logs by size, and carries placeholder hostnames
      only; a tracked example env file carries no secrets.
- [ ] `/readyz` reports the running version, documented in `backend/openapi.yaml`, with a
      test proving the field is present and matches the stamped build.
- [ ] zeroauthy runs as a plaintext internal listener behind the TLS-terminating ingress,
      trusting forwarded headers only from the proxy, with the issuer equal to the
      discovery document and carrying no port.
- [ ] The HTTPS URL serves the web app, API and auth; sign-in works with an
      admin-created user.
- [ ] An operator checklist documents the ingress vhosts, the separate certificate
      lineage and the host settings, and states that a deploy never touches them.
- [ ] Auth configuration changes pause for an explicit human yes; the local stack keeps
      its loopback default.
- [ ] No other project's containers or sites are touched.
- [ ] `make verify` green.

## Verification

- `make verify` green; the tracked Compose file parses with its example env file.
- Manual: HTTPS sign-in verified on the VPS.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Auth configuration changes are irreversible; stop and ask before editing any auth or
  public-binding setting.
- The memory caps come from measured idle footprints, not guesses: the API, the static
  web server and the auth server each need roughly a quarter of the cap assigned.
- Required reading before starting F08 and especially database optimization:
  1. [ParadeDB performance tuning overview](https://www.paradedb.com/docs/operate/performance-tuning/overview)
  2. [ParadeDB relevance tuning](https://www.paradedb.com/docs/reference/full-text/relevance-tuning)
  3. [ParadeDB configuration and tuning](https://deepwiki.com/paradedb/paradedb/7.5-configuration-and-tuning)
  4. [ParadeDB faceted search and RAG](https://deepwiki.com/paradedb/sqlalchemy-paradedb/5.3-faceted-search-and-rag)
  5. [ParadeDB indexing and data-modeling strategies](https://medium.com/@firmanbrilian/indexing-and-data-modeling-strategies-in-paradedb-for-scalable-query-performance-ee9cbf022df6)
  6. [RAG parameter tuning](https://dev.to/wonderlab/rag-series-3-tuning-these-4-parameters-to-go-from-it-works-to-it-works-well-2kp6)
