# T115 — Deploy both sides at one version in one command

**Status**: Pending
**Feature**: F08
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T113
**Next**: T53
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no
## Description

Path: one command takes a release from its published artifacts to a verified deployment
of both sides at that version. It resolves and verifies the release artifacts, pins the
digests into both environment files, migrates both databases, recreates the home side
then the VPS side, and proves the seams. It stops at the first failure and names which
side moved, printing the digests to roll back to.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-27 | created | — | Pending | stub from the revised F08 intent | |

## Requirements

- [ ] One command deploys a named version to both sides, refusing when the two sides
      would disagree on the version.
- [ ] It reads published release artifacts and verifies them, pins their digests, and
      never builds from a local checkout.
- [ ] It migrates the Tributary database and the auth database as explicit steps before
      recreating anything, and backs up before a migration.
- [ ] It recreates the home side first, then the VPS side, and stops at the first failure
      while naming which side moved and printing the previous digests.
- [ ] Its seam checks cover container health, `/readyz` ok **and** reporting the deployed
      version on both sides, the web app answering with its content-security policy, and
      the auth host's discovery document naming the expected issuer.
- [ ] A dry run prints every action and changes nothing; the seam checks are exercised
      against a fake so a broken check fails offline.
- [ ] A side whose image did not change is not restarted.
- [ ] `make verify` green.

## Verification

- `make verify` green; the dry run and the fake-backed seam checks run offline.
- Manual: a real deploy of one version, then a failure case proving the report names the
  side that moved.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- `serve` starts and answers `/healthz` even when the schema is behind, so gating on
  health alone reports success for a broken deploy; that is why the version field and
  `/readyz` are the checks that matter.
- A deploy never touches the ingress, the certificates or host settings.
- Required reading before starting F08 and especially database optimization:
  1. [ParadeDB performance tuning overview](https://www.paradedb.com/docs/operate/performance-tuning/overview)
  2. [ParadeDB relevance tuning](https://www.paradedb.com/docs/reference/full-text/relevance-tuning)
  3. [ParadeDB configuration and tuning](https://deepwiki.com/paradedb/paradedb/7.5-configuration-and-tuning)
  4. [ParadeDB faceted search and RAG](https://deepwiki.com/paradedb/sqlalchemy-paradedb/5.3-faceted-search-and-rag)
  5. [ParadeDB indexing and data-modeling strategies](https://medium.com/@firmanbrilian/indexing-and-data-modeling-strategies-in-paradedb-for-scalable-query-performance-ee9cbf022df6)
  6. [RAG parameter tuning](https://dev.to/wonderlab/rag-series-3-tuning-these-4-parameters-to-go-from-it-works-to-it-works-well-2kp6)
