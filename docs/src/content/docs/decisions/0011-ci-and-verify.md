---
title: Continuous integration and the verify gate
description: What CI runs, and what the local gate runs.
sidebar:
  order: 11
---

## Context

Every commit needs the same checks a person can run locally, and those checks must not call a paid API.

## Decision

`make verify` is lint, unit tests, and the Go build. When `frontend/` exists, the Makefile builds it before `go build` embeds it. [0027](/tributary/decisions/0027-separate-web-app/) supersedes embedding the web app in the Go binary. `make test-integration`, `make samples-push`, and `make docs` are separate targets. GitHub Actions runs `ci.yml` for lint, unit tests, build, and integration tests, `docs.yml` to build this site and deploy it from `main`, and later `release.yml` to publish a container image to GHCR on version tags. Dependabot covers Go modules and GitHub Actions. CI never calls a paid API. A separate `e2e` job runs `make test-e2e`, and `make verify` does not.

## Consequences

A docs change is gated by `make docs` and `docs.yml`, not by `make verify`. Integration tests run against a ParadeDB service container. The release workflow is a later task.

Intent: [F01](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F01.md) decisions 17 and 20.
