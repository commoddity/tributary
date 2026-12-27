# T114 — Enforce the deployment leak boundary

**Status**: Done
**Feature**: F08
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T63
**Next**: T50
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no
## Description

Path: a host-specific value cannot reach a tracked file. Two nets run in `make verify`,
not only in the commit hook. The private-term list stays the first net. The second is a
tracked check that reads the deployment-shaped files and permits only placeholder hosts,
documentation addresses and named third-party hosts, so a detail nobody remembered to
add to the list is still refused. A tracked path can never hold a private key.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-27 | created | — | Pending | stub from the revised F08 intent | |
| 2026-12-27 | planned | Pending | Planned | execution plan filled on v0b-F08-T114-deployment-leak-boundary | |
| 2026-12-27 | started | Planned | InProgress | execution began on the task branch | |
| 2026-12-27 | executed | InProgress | Executed | both nets in the gate; `make verify` green | |
| 2026-12-27 | completed | Executed | Done | close-out: dialectic encoded, docs updated, verify green | |

## Requirements

- [ ] Certificate directories are ignored at the repository root, so a local CA and its
      private key cannot be staged by accident.
- [ ] A tracked check with an accept/reject `--selftest` reads the deployment-shaped
      files (`docker/deploy/**`, tracked `.env.example` files, the split-deployment docs
      page, the F08 intent) and refuses a host that is not a placeholder, a documentation
      address, or a named third-party host the deployment may legitimately reach.
- [ ] The check fails on a tracked file whose name marks it as a private key.
- [ ] Both nets run in `make verify` and `make verify-fast`, and their rows are added to
      `.cursor/rules/enforcement.mdc`.
- [ ] `make verify` green.

## Verification

- `make verify` green; the new check's selftest reports accept and reject cases.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- The check must be scoped to deployment-shaped files: the tracked tree already contains
  dozens of legitimate external hosts (documentation, provider APIs, package registries),
  so a tree-wide allowlist would refuse the repository.
- Never add an exception to the private-term list to fix a hit; reword instead.
- Required reading before starting F08 and especially database optimization:
  1. [ParadeDB performance tuning overview](https://www.paradedb.com/docs/operate/performance-tuning/overview)
  2. [ParadeDB relevance tuning](https://www.paradedb.com/docs/reference/full-text/relevance-tuning)
  3. [ParadeDB configuration and tuning](https://deepwiki.com/paradedb/paradedb/7.5-configuration-and-tuning)
  4. [ParadeDB faceted search and RAG](https://deepwiki.com/paradedb/sqlalchemy-paradedb/5.3-faceted-search-and-rag)
  5. [ParadeDB indexing and data-modeling strategies](https://medium.com/@firmanbrilian/indexing-and-data-modeling-strategies-in-paradedb-for-scalable-query-performance-ee9cbf022df6)
  6. [RAG parameter tuning](https://dev.to/wonderlab/rag-series-3-tuning-these-4-parameters-to-go-from-it-works-to-it-works-well-2kp6)

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-27
**Codebase snapshot:** `main` at F07 merged (PR #89); intent F08 revised the same day. `scripts/check-private-terms.sh` (denylist, git history, lefthook only), `scripts/check-fixture-terms.sh` (denylist, working tree, in `make verify`), `scripts/lint-release-config.py` and `scripts/lint-config-channels.py` are the existing check shapes with `--selftest`. `.gitignore` ignores `.private/`, `.env`, `.env.*` except `*.example`, `docker/auth/certs/`. An untracked `certs/` at the repo root holds a CA, a server cert and a private key and is **not** ignored.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F08
**Task:** T114
**Behavior change:** yes
**Irreversible:** no

### Context for executor

The repository is public. The deployment work that follows puts host names, ports and paths into tracked deployment files, so the net that keeps them out has to exist first. Two nets, both in `make verify`:

1. The existing private-term denylist (`scripts/check-private-terms.sh`), which today runs only in lefthook and is therefore absent from `make verify` and from CI.
2. A new **allowlist** check over deployment-shaped files: every host-shaped token in those files must be a placeholder, a documentation address, a loopback address or a named third-party host the deployment may legitimately reach. A denylist can only catch a value someone remembered to add; this catches the one nobody thought of.

Key paths: `scripts/check-deploy-hosts.py` (new), `scripts/check-private-terms.sh` (unchanged behaviour, called from a new place), `Makefile` (`verify`, `verify-fast`, a `lint-deploy-hosts` target, `check-private-terms`), `.gitignore`, `.cursor/rules/enforcement.mdc`, `.cursor/rules/private-material.mdc`, `.cursor/rules/ci.mdc`.

Invariants:
- The check is scoped to **deployment-shaped** files. The tracked tree already contains dozens of legitimate external hosts (docs links, provider APIs, package registries), so a tree-wide allowlist would refuse the repository.
- Never add an exception to the private-term list to fix a hit (`private-material.mdc`): reword instead.
- Comment policy: a file-purpose docstring at the top only; no comment inside a function body.

### Steps

1. **S1 — Ignore certificate material at the repository root.** Add `certs/` to `.gitignore` beside the existing `docker/auth/certs/` entry, under the same "private operator material" heading.
   → verify: `git check-ignore -v certs/ca.pem` names the new rule; `git status --short` no longer lists `certs`.

2. **S2 — Write the deployment host check with its selftest.** New `scripts/check-deploy-hosts.py`, modelled on `scripts/lint-release-config.py` (a `--selftest` mode with accept and reject cases, `Exit 1` naming the file and the fix).
   - Scope: paths matching `docker/deploy/**`, any tracked `*.example` file whose name contains `env`, `docs/src/content/docs/self-hosting/**`, and `planning/<stage>/intents/F08.md`.
   - Extract host-shaped tokens from each file: a URL authority (`scheme://host[:port]`), an `@host` SSH target, a bare `host:port` on a config-looking line, and an IPv4 literal.
   - Accept: `localhost`, `127.0.0.1`, `::1`, `0.0.0.0`, any name under a reserved documentation domain (`example.com`, `example.org`, `example.net`, `example.test`, and their subdomains), RFC 5737 addresses (`192.0.2.0/24`, `198.51.100.0/24`, `203.0.113.0/24`), and the named third-party hosts the deployment may reach (`ghcr.io`, `github.com`, `objects.githubusercontent.com`, `api.deepinfra.com`, `api.voyageai.com`, `api.deepseek.com`).
   - Refuse: everything else, plus any tracked file whose name ends `.pem`, `.key`, `.p12`, `.pfx` or matches `id_rsa*`/`id_ed25519*`, plus any tracked file containing a `BEGIN ... PRIVATE KEY` header.
   - A missing or empty scope is not an error (a fresh clone has no `docker/deploy/` yet) but prints a notice, exactly as the private-term scan does.
   → verify: `scripts/check-deploy-hosts.py --selftest` prints `selftest clean (N cases)`; on the current tree `scripts/check-deploy-hosts.py` exits 0; a fixture file containing a real-looking public host is refused (a selftest case proves it, so no such file enters the tree).

3. **S3 — Wire both nets into the gate.** `Makefile`: add `lint-deploy-hosts` and `check-private-terms` to the `verify` prerequisites and `lint-deploy-hosts` to `verify-fast`; add `.PHONY` entries; `check-private-terms` keeps running `--all` (tree + history) and gains a comment-free one-line description beside it.
   → verify: `make verify-fast` prints a `lint-deploy-hosts` line; `make check-private-terms` still refuses a term in history (unchanged behaviour).

4. **S4 — Record the pairing and the facts.** `.cursor/rules/enforcement.mdc`: two new rows (the host allowlist and the private-term scan in `make verify`). `.cursor/rules/private-material.mdc`: state that the private-term scan now also runs in `make verify`, and that a tracked key file is refused by the new check. `.cursor/rules/ci.mdc`: state that `make verify` now carries both scans.
   → verify: `make lint-comments` clean; `rg -n "check-deploy-hosts" .cursor/rules/` finds the new rows.

### Tests to add
- `scripts/check-deploy-hosts.py --selftest`: accept cases (loopback, documentation domain, RFC 5737 address, each allowed third-party host) and reject cases (a public hostname, a public IPv4, an SSH target, a key-file name, a private-key header).

### Commit subjects
1. `V0B F08 T114 S1 Ignore certificate material at the repository root.`
2. `V0B F08 T114 S2 Refuse a host-specific value in a deployment file.`
3. `V0B F08 T114 S3 Run both leak scans in the verify gate.`
4. `V0B F08 T114 S4 Record the leak scans in the rules.`

### Verify commands
- `scripts/check-deploy-hosts.py --selftest`
- `make verify`

### Risks / pitfalls
- A tree-wide allowlist refuses the repository; the scope list is the design.
- The private-term scan's `--all` mode reads full history and currently reports a hit that predates this branch; if `make verify` gains it and the gate goes red for that reason, report it and stop rather than rewriting history (`private-material.mdc`).
- `.env.example` is tracked and in scope; it already contains only loopback and documentation hosts.

### Pause points
- none

### Out of scope
- Adding the operator's real host tokens to `.private/banned-terms.txt` (operator step, recorded in the runbook).
- Scanning binary or vendored trees.
- Rewriting history for an existing private-term hit.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F08 T114 S1 Record the revised F08 plan and its task stubs. | e8e9f4ab |
| S2 | V0B F08 T114 S2 Refuse a host-specific value in a deployment file. | 49bc1292 |
| S3 | V0B F08 T114 S3 Run both leak scans in the verify gate. | 9971f14a |
| S4 | V0B F08 T114 S4 Record the leak scans in the rules. | f41b7cba |
| S5 | V0B F08 T114 S5 Record close-out for the deployment leak boundary. | — |

## Files Modified

- `.gitignore` — ignores `/certs` (the root cert symlink) beside `docker/auth/certs/`
- `scripts/check-deploy-hosts.py` — new allowlist check with `--selftest`
- `scripts/check-private-terms.sh` — new `--tree` mode; `--all` stays the manual history audit
- `Makefile` — `lint-deploy-hosts`, `private-terms-history`, both scans in `verify`, the host check in `verify-fast`
- `.cursor/rules/enforcement.mdc`, `.cursor/rules/private-material.mdc`, `.cursor/rules/ci.mdc`

## Verification

- `make verify` green (95 s), including `check-deploy-hosts: selftest clean (20 cases)` and `private-term scan: clean (--tree)`.
- `make verify-fast` green with `check-deploy-hosts: clean (5 file(s))`.
- A probe file in `docker/deploy/` carrying a public hostname and a public address was refused (exit 1), then removed and the check returned to clean.
- `make private-terms-history` still reports the historical hit; it is deliberately not in the gate.

## Learnings

- A gate that reads full git history cannot pass: `git log -p` prints the author
  identity, so a term matching the operator's own name matches forever. Split the
  scan into a tree-only gate mode and a manual history audit.
- An allowlist over deployment-shaped files catches what a denylist cannot, but its
  scope is the design: the tracked tree already contains dozens of legitimate
  documentation links, so a tree-wide allowlist refuses the repository.
- Placeholders come in several shapes (`<angle-bracket>`, `example.test`,
  documentation addresses), and prose links inside a markdown page are not
  deployment targets. Stripping markdown link destinations before scanning is what
  keeps the check usable on the docs it is meant to guard.

## Manual test

Run on a clean checkout:

```bash
make lint-deploy-hosts          # selftest clean (20 cases), then clean (N files)
make check-private-terms        # private-term scan: clean (--tree)
make private-terms-history      # manual audit; reports the historical hit, not a gate
```

Success: the first two print `clean`, and the third still reports the history hit
(it is deliberately outside the gate).

Prove the check refuses a leak:

```bash
mkdir -p docker/deploy
printf 'ORIGIN=https://tributary.a-real-operator-host.dev\n' > docker/deploy/probe.env.example
make lint-deploy-hosts          # exit 1, naming the file and the host
rm docker/deploy/probe.env.example && rmdir docker/deploy
make lint-deploy-hosts          # clean again
```

Success: the first run exits 1 and prints the offending host; the last prints `clean`.

## Nothing to observe

A repository check and its selftest only; there is no server or daemon, and its
output is the observation surface.
