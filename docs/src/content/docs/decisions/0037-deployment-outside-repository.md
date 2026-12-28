---
title: Deployment lives outside the repository
description: Why the repository publishes images and carries no deployment material.
sidebar:
  order: 10
---

## Context

The repository once carried a local Compose stack, a local auth server, and a
single-host deployment: compose files, an ingress, fail2ban jails, seed files and
deployment checks. Two problems followed. A tracked seed file is where client
secrets get written down, and a public repository is the wrong place for them. And
deployment material is specific to one operator's machine, network and host, so it
cannot be kept true by the repository that publishes the software.

## Decision

The repository publishes two container images per release and carries no
deployment material. `docker/` holds only `Dockerfile` and `frontend.Dockerfile`.
A deployment — its Compose file, database, auth server, ingress, TLS certificates,
secrets and backups — lives outside the repository, owned by whoever runs the
instance.

The local development stack is also a deployment concern: a developer runs it from
their own directory, beside their own secrets. The repository keeps the tooling
that does not need a database: build, lint, unit tests, and the integration suite
against a database named in `TEST_DATABASE_URL`.

## Consequences

- A deployment pins the two release digests rather than following a tag.
- No seed file, `.env`, certificate or ingress rule can be committed by accident,
  because none of them has a home in the tree.
- The self-hosting docs state what the repository publishes and defer the detailed
  path to the v1 self-hosting runbook.
- The checks that validated deployment files are gone with the files they read.
  What remains is the private-term scan and the fixture-term scan, which protect
  the public repository itself.
- A developer supplies their own database; `make test-integration` reads
  `TEST_DATABASE_URL`, and the suite defaults to the loopback `test_evals`
  database when it is unset.

Intent: [F04](https://github.com/commoddity/tributary/blob/main/planning/v1/intents/F04.md).
