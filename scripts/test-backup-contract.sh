#!/bin/sh
# Proves the backup contract a split deployment depends on: both databases are
# named, the auth master key travels with the dump, and the restore procedure says
# so.
#
# A database dump without the master key cannot be restored into a working auth
# server: the key seals signing keys and client secrets, so the dump alone is
# unreadable. That is the fact this check keeps true.
set -eu
cd "$(dirname "$0")/.."

failed=0
fail() {
  echo "test-backup-contract: $1" >&2
  failed=1
}

env_example=docker/deploy/.env.example
if grep -q 'zeroauthy:.*@' "$env_example" || grep -q 'ZEROAUTHY_STORAGE__DSN' "$env_example"; then
  :
else
  fail "the deployment config names no auth database"
fi

if grep -q 'ZEROAUTHY_SECURITY__MASTER_KEY_FILE' "$env_example"; then
  :
else
  fail "the deployment config names no auth master key"
fi

doc=docs/src/content/docs/self-hosting/split-deployment.md
section=$(awk '/^## Backing up both databases/{flag=1} /^## /{if(flag && $0 !~ /^## Backing up both databases/) flag=0} flag' "$doc")
if [ -z "$section" ]; then
  fail "the docs have no backup section"
fi
if printf '%s' "$section" | grep -qi 'master key'; then
  :
else
  fail "the backup section does not name the auth master key"
fi

if printf '%s' "$section" | grep -qi 'throwaway'; then
  :
else
  fail "the backup section does not describe the non-destructive verify"
fi

if printf '%s' "$section" | grep -qiE '7 daily|seven daily'; then
  :
else
  fail "the backup section does not state the retention"
fi

if [ "$failed" -ne 0 ]; then
  exit 1
fi
echo "test-backup-contract: clean (5 checks)"
