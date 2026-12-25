# T50 — Deploy the VPS TLS host

**Status**: Pending
**Feature**: F08
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T63, T87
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
| 2026-12-16 | created | — | Pending | stub from the confirmed F08 intent | |

## Requirements

- [ ] The HTTPS URL serves the web app, API and auth; sign-in works with an
      admin-created user.
- [ ] The VPS uses the existing ingress nginx as reverse proxy; an example env file is
      tracked without secrets and real secrets stay out of images and tracked files.
- [ ] Auth configuration changes pause for an explicit human yes; the local stack keeps
      its loopback default.
- [ ] No other project's containers on the home server or VPS are touched.
- [ ] Compose/config tests or checks cover the deployment files; `make verify` green.
- [ ] The Go API container supports an opt-in, disabled-by-default `pprof` profiling
      surface for load profiling and VPS sizing: enable only via explicit startup flag
      (`tributary serve --pprof` or dedicated opt-in flag/config; no always-on route or
      non-secret env override), dedicated loopback-only/bind-restricted listener never
      exposed through public ingress or remote beta clients, outside the product
      auth/OpenAPI surface, tests for default-off/enabled behavior, config/route/
      security/checklist updates, and docs for capturing CPU/heap/goroutine/block/
      mutex profiles under load and tuning the VPS API with no secrets/PII in logs;
      `make verify` and `make verify-all` green.

## Verification

- `make verify` green; HTTPS sign-in verified manually on the VPS.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Auth configuration changes are irreversible; stop and ask before editing any auth or
  public-binding setting.
- Do not touch other projects' containers on the home server or VPS; keep the tracked
  example env file free of secrets and keep real secrets only in untracked env files or
  a secret store.
- Required reading before starting F08 and especially database optimization:
  1. [ParadeDB performance tuning overview](https://www.paradedb.com/docs/operate/performance-tuning/overview)
  2. [ParadeDB relevance tuning](https://www.paradedb.com/docs/reference/full-text/relevance-tuning)
  3. [ParadeDB configuration and tuning](https://deepwiki.com/paradedb/paradedb/7.5-configuration-and-tuning)
  4. [ParadeDB faceted search and RAG](https://deepwiki.com/paradedb/sqlalchemy-paradedb/5.3-faceted-search-and-rag)
  5. [ParadeDB indexing and data-modeling strategies](https://medium.com/@firmanbrilian/indexing-and-data-modeling-strategies-in-paradedb-for-scalable-query-performance-ee9cbf022df6)
  6. [RAG parameter tuning](https://dev.to/wonderlab/rag-series-3-tuning-these-4-parameters-to-go-from-it-works-to-it-works-well-2kp6)
