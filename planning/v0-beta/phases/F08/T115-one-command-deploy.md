# T115 — Deploy both sides at one version in one command

**Status**: Planned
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
| 2026-12-27 | planned | Pending | Planned | execution plan filled on v0b-F08-T115-one-command-deploy | |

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

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-27
**Codebase snapshot:** T113 closed. The release body ends with a `## Container images` table whose rows are `` `ghcr.io/commoddity/<name>` | `<sha256:…>` ``, and the release assets include `tributary-cli_<version>_<os>_<arch>` plus `checksums.txt`. `docker/deploy/compose.yaml` (T50) runs `web`, `api`, `auth` with `${BACKEND_IMAGE}`, `${WEB_IMAGE}` and `${AUTH_IMAGE}`; `docker/deploy/.env.example` names every variable. `tributary-cli migrate` is the documented one-shot migration, and `zeroauthy migrate` is the auth equivalent with `auto_migrate` off. `/readyz` reports `version` (T50). The operator's real values live outside the repo.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F08
**Task:** T115
**Behavior change:** yes
**Irreversible:** no (the tracked work; a real deploy is operator-run)

### Context for executor

One command takes a release from its published artifacts to a verified deployment of both sides at that version. The script is the only place the order matters: migrations before recreate, the side with no users before the side with users, and a failure that names which side moved rather than leaving a half-deployed pair.

Key paths: `scripts/deploy.sh` (new), `scripts/lib/deploy-release.sh` (new, the artifact resolution and verification, so it can be tested without a network), `scripts/test-deploy.sh` (new, the offline test), `Makefile` (`deploy` target), `docs/src/content/docs/self-hosting/split-deployment.md` (the deploy section already written in T50; extend it), `docs/src/content/docs/self-hosting/releases.md` (point at the command).

Invariants:
- The script reads **published artifacts** and pins their digests; it never builds from a checkout.
- It refuses when the two sides would disagree on the version.
- It backs up before migrating, because zeroauthy's migrations are forward-only.
- It never touches the ingress, the certificates or host settings.
- It stops at the first failure and prints the previous digests, so a rollback is one command.
- A side whose image did not change is not restarted.
- No paid API call, no credential in a tracked file, and every host is a placeholder.

### Steps

1. **S1 — Resolve and verify a release without deploying it.** `scripts/lib/deploy-release.sh`: given a version, fetch the release body and the `checksums.txt`, extract the three image digests, and verify the CLI asset's checksum. A `--dry-run` prints every action. Write `scripts/test-deploy.sh` first: a fake release body and checksum file in a temp dir, asserting the parsed digests, a refusal on a mismatched checksum, and a refusal when a digest is missing.
   → verify: `scripts/test-deploy.sh` fails before the library exists and passes after; `scripts/deploy.sh --dry-run VERSION=v0.0.0` prints the resolved digests and changes nothing.

2. **S2 — Deploy both sides in the safe order.** `scripts/deploy.sh`: back up, migrate Tributary, migrate zeroauthy, recreate home, recreate the VPS stack, then run the seam checks (health, `/readyz` version on both sides, web 200 with the CSP header, auth discovery issuer). On failure print which side moved and the previous digests and exit non-zero. A side whose digest did not change is skipped.
   → verify: `scripts/test-deploy.sh` covers the order (a recorded command log asserts migrate before recreate and home before edge), the skip case, and the failure message.

3. **S3 — Wire the command and document it.** `make deploy VERSION=…` plus `make deploy-dry-run`, and the releases page points at it. The split-deployment page's deploy section states the order and what a failure means.
   → verify: `make -n deploy VERSION=v0.0.0` shows the invocation; `make docs` builds; `make verify` green.

### Tests to add
- `scripts/test-deploy.sh`: digest parsing, checksum mismatch refusal, missing-digest refusal, the command order, the unchanged-side skip, and the failure message naming the side that moved.

### Commit subjects
1. `V0B F08 T115 S1 Resolve and verify a release without deploying it.`
2. `V0B F08 T115 S2 Deploy both sides in the safe order.`
3. `V0B F08 T115 S3 Wire the deploy command and document its order.`

### Verify commands
- `scripts/test-deploy.sh`
- `make verify`

### Risks / pitfalls
- The script must not need a network to be tested; every fetch goes through one function the test replaces.
- `gh` may be absent on a host; the script should name the missing tool rather than failing obscurely.
- Migrating before backing up inverts the safety rule; the backup step comes first and its failure stops the run.
- A `--dry-run` that still writes a file is a bug: it must print and change nothing.

### Pause points
- **Pause — a real deploy.** Running the command against the operator's machines changes a deployed instance; it waits for an explicit yes.

### Out of scope
- Building images locally.
- Rolling replacement with two API processes.
- Notification on success.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F08 T115 S1 Record the one-command deploy plan. | a4c48049 |
| S2 | V0B F08 T115 S2 Resolve, verify and deploy a release in one command. | 760cb2c5 |
| S3 | V0B F08 T115 S3 Document the deploy order and its seams. | 07dc9bfc |
| S4 | V0B F08 T115 S4 Record close-out for the one-command deploy. | — |

## Learnings

- A shell `run ... || stop` construct cannot see a failure when `run` returns 0 for a
  dry run, so the failure path has to live inside the wrapper that runs the command.
- A fixture that answers GET but not HEAD makes a header check fail for the fixture's
  reason, not the code's. The fake has to answer the verb the check uses.
- Parsing a JSON field with `sed` breaks on whitespace the producer chose; a
  JSON-aware read is the same length and cannot be surprised by a space.
- A test that asserts an ordered list of steps is what makes "deploy in the safe order"
  a check rather than a comment: swapping two steps fails it immediately.
- A shell test can prove its own refusals: weaken the code, watch the test fail, restore.
  Without that step a green test may be asserting nothing.

## Manual test

Local, offline:

```bash
make lint-deploy
make deploy-dry-run VERSION=v0.1.0
```

Success: `test-deploy: clean (6 cases)`, `test-deploy-verify: clean (3 cases)`, and a
dry run that prints the resolved digests and every step in order, changing nothing.

Prove the refusals:

```bash
tmp=$(mktemp -d)
printf '## Container images\n\n| Image | Manifest-list digest |\n| --- | --- |\n' >"$tmp/body.md"
DEPLOY_FIXTURE_DIR="$tmp" DEPLOY_BODY_FILE=body.md sh scripts/deploy.sh --dry-run VERSION=v0.1.0
```

Success: exit 1 with `the release body has no digest for the backend or the web app`.

A real deploy (operator, needs both hosts configured):

```bash
DEPLOY_STATE_DIR=<state-host-dir> DEPLOY_EDGE_DIR=<edge-host-dir> make deploy VERSION=vX.Y.Z
```

Success: the last line names the version deployed on both sides, and both `/readyz`
responses report it.

## Nothing to observe

The command's own output is the observation surface: one line per step, and a failure
that names the side that moved.
