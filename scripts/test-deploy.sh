#!/bin/sh
# Proves the deploy command's resolution and its refusal cases, offline.
#
# The release is a fixture: a body with the digest table the workflow appends,
# and a checksums file for the CLI. Nothing here reaches the network, and nothing
# here deploys.
set -eu
cd "$(dirname "$0")/.."

lib="$PWD/scripts/lib/deploy-release.sh"
failed=0

fail() {
  echo "test-deploy: $1" >&2
  failed=1
}

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

cat >"$tmp/body.md" <<'EOF'
## What's changed

Nothing notable.

## Container images

| Image | Manifest-list digest |
| --- | --- |
| `ghcr.io/commoddity/tributary` | `sha256:1111111111111111111111111111111111111111111111111111111111111111` |
| `ghcr.io/commoddity/tributary-web` | `sha256:2222222222222222222222222222222222222222222222222222222222222222` |
EOF

printf 'cli-binary-bytes\n' >"$tmp/tributary-cli_0.1.0_linux_amd64"
good_sum=$(sha256sum "$tmp/tributary-cli_0.1.0_linux_amd64" | cut -d' ' -f1)
printf '%s  tributary-cli_0.1.0_linux_amd64\n' "$good_sum" >"$tmp/checksums.txt"

digests=$(DEPLOY_FIXTURE_DIR="$tmp" sh -c ". '$lib'; release_digests")
echo "$digests" | grep -q "BACKEND_IMAGE=ghcr.io/commoddity/tributary@sha256:1111" \
  || fail "backend digest not parsed from the release body"
echo "$digests" | grep -q "WEB_IMAGE=ghcr.io/commoddity/tributary-web@sha256:2222" \
  || fail "web digest not parsed from the release body"

if DEPLOY_FIXTURE_DIR="$tmp" sh -c ". '$lib'; verify_cli_checksum tributary-cli_0.1.0_linux_amd64" >/dev/null 2>&1; then
  :
else
  fail "a matching checksum was refused"
fi

printf 'tampered\n' >"$tmp/tributary-cli_0.1.0_linux_amd64"
if DEPLOY_FIXTURE_DIR="$tmp" \
  sh -c ". '$lib'; verify_cli_checksum tributary-cli_0.1.0_linux_amd64" >/dev/null 2>&1; then
  fail "a mismatched checksum was accepted"
fi

printf '## Container images\n\n| Image | Manifest-list digest |\n| --- | --- |\n| `ghcr.io/commoddity/tributary` | `sha256:1111` |\n' >"$tmp/partial.md"
if DEPLOY_FIXTURE_DIR="$tmp" DEPLOY_BODY_FILE=partial.md \
  sh -c ". '$lib'; release_digests" >/dev/null 2>&1; then
  fail "a release body without the web digest was accepted"
fi

cat >"$tmp/body.md" <<'EOF'
## Container images

| Image | Manifest-list digest |
| --- | --- |
| `ghcr.io/commoddity/tributary` | `sha256:1111111111111111111111111111111111111111111111111111111111111111` |
| `ghcr.io/commoddity/tributary-web` | `sha256:2222222222222222222222222222222222222222222222222222222222222222` |
EOF

plan=$(DEPLOY_FIXTURE_DIR="$tmp" DEPLOY_BODY_FILE=body.md \
  sh scripts/deploy.sh --dry-run VERSION=v0.1.0)
order=$(printf '%s\n' "$plan" | grep '^would ' | sed 's/^would //')
expected_order="back up the state host's databases
migrate the corpus database
migrate the auth database
recreate the state host's API
recreate the edge stack
check readiness on both sides"
if [ "$order" != "$expected_order" ]; then
  fail "the deploy order changed"
  printf 'got:\n%s\n' "$order" >&2
fi

if printf '%s\n' "$plan" | grep -q 'BACKEND_IMAGE=.*sha256:1111'; then
  :
else
  fail "the dry run did not print the resolved digest"
fi

if [ "$failed" -ne 0 ]; then
  exit 1
fi
echo "test-deploy: clean (6 cases)"
