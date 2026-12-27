---
title: Session storage
description: Sessions live in Postgres with the refresh token sealed at rest, and only the edge process caches a read.
sidebar:
  order: 36
---

## Context

The browser holds one opaque `HttpOnly` cookie and the API holds the tokens. Those
tokens lived in the API's memory, so restarting the process signed every browser out.
That was a deliberate trade while the service ran on one machine: writing a session down
means writing down a refresh token, which is the one credential that outlives an access
token.

A deployment that recreates a container per release cannot pay that price. It also puts
the database on another machine over a tunnel, which changes what a session read costs:
a process at the edge pays a round trip per authenticated request.

## Decision

Sessions are rows in the `web_sessions` table. The row carries the subject, the access
token and its expiry, and the refresh token **sealed** by the AES-256-GCM keyring that
already seals stored provider keys. A database dump alone cannot mint a token; the key
lives in the environment, and losing it makes the stored sessions unreadable.

The refresh policy is unchanged: a 12-hour absolute TTL from creation, a refresh when
the access token is within 30 seconds of expiry, and the rotated refresh token written
back in the same save. A failed refresh deletes the session rather than leaving a browser
retrying a dead token.

`web_auth.session_cache_ttl` puts a read-through cache in front of the store and is off
by default. The edge process sets it; the process that serves ingest does not, because
it serves no browser traffic and a cache would only add a staleness window. `Delete`
evicts the entry, so signing out takes effect on the next request rather than when the
entry expires, and a refresh replaces the cached token before returning.

## Consequences

- A restart no longer signs anyone out, which is what makes a per-release container
  recreate acceptable.
- The keyring becomes load-bearing for sign-in as well as for stored provider keys: the
  key must be in every process that serves a session, and in the backup.
- Two processes sharing the database each keep their own cache. That is why only one of
  them caches: a cache in both would need invalidation between them, and a signed-out
  session would keep working in the other process for one TTL.
- The access token is stored in the clear. It is short-lived, useless after expiry, and
  the row is only readable by the API role; sealing it would add a decryption per
  request for no gain.
- Session rows are swept by age, so the table stays bounded without a scan per request.
