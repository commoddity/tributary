---
title: Self-hosting
description: What this repository publishes, and what a deployment owns.
sidebar:
  order: 1
---

This repository publishes two container images for every release: the API
(`ghcr.io/commoddity/tributary`) and the web app
(`ghcr.io/commoddity/tributary-web`). Each release body carries a `Container
images` table with the manifest-list digest for both.

Deploying an instance is out of scope here. A deployment owns its own Compose
file, database, auth server, ingress, TLS certificates and backups, kept outside
this repository. That split is deliberate: a deployment holds credentials, and a
public repository does not.

## What a deployment provides

| Piece | What it is |
| --- | --- |
| Database | ParadeDB, the Postgres image carrying `pg_search` and `pgvector` |
| Auth server | A zeroauthy instance, or any OIDC provider the API can validate against |
| Ingress | TLS termination in front of the web app and the auth host |
| Config | A `tributary.yaml` overlay merged over the image's shipped config |
| Secrets | Environment variables: database URL, client secrets, provider keys |

The API reaches the database by hostname. Nothing in this repository assumes a
particular host, port, or network path.

## Pinning a release

Every release names both image digests, so a deployment pins them rather than
following a tag:

```yaml
services:
  api:
    image: ghcr.io/commoddity/tributary@sha256:<digest from the release body>
  web:
    image: ghcr.io/commoddity/tributary-web@sha256:<digest from the release body>
```

The [releases](/tributary/self-hosting/releases/) page describes the release
workflow and the assets it publishes. The [auth](/tributary/self-hosting/auth/)
page describes the issuer a deployment stands up.

Detailed self-hosting instructions arrive in v1. Until then this page states
only what the repository guarantees: two images per release, and no deployment
material in the repository itself.
