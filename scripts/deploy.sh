#!/bin/sh
# Deploy one release to both halves of a split deployment.
#
#   scripts/deploy.sh VERSION=v0.1.0            # deploy
#   scripts/deploy.sh --dry-run VERSION=v0.1.0  # print every action, change nothing
#
# Order, and why: back up, migrate both databases, recreate the side with no users
# (the state host), then the edge. A failure stops the run and names the side that
# moved, so a half-deployed pair is never mistaken for a finished one.
#
# The script reads published release artifacts and pins their digests. It never
# builds from a checkout, and it never touches the ingress, the certificates or any
# host setting.
set -eu

here=$(cd "$(dirname "$0")" && pwd)
. "$here/lib/deploy-release.sh"

dry_run=0
version=""
for arg in "$@"; do
  case "$arg" in
  --dry-run) dry_run=1 ;;
  VERSION=*) version=${arg#VERSION=} ;;
  *)
    echo "deploy: unknown argument '$arg'" >&2
    exit 2
    ;;
  esac
done

if [ -z "$version" ]; then
  echo "deploy: pass VERSION=vX.Y.Z" >&2
  exit 2
fi
DEPLOY_VERSION=$version
DEPLOY_REPO=${DEPLOY_REPO:-commoddity/tributary}
DEPLOY_OWNER=${DEPLOY_OWNER:-commoddity}
export DEPLOY_VERSION DEPLOY_REPO DEPLOY_OWNER

state_dir=${DEPLOY_STATE_DIR:-}
edge_dir=${DEPLOY_EDGE_DIR:-}
if [ "$dry_run" -eq 0 ] && { [ -z "$state_dir" ] || [ -z "$edge_dir" ]; }; then
  echo "deploy: set DEPLOY_STATE_DIR and DEPLOY_EDGE_DIR, or run with --dry-run" >&2
  exit 2
fi

side="nothing"
stop() {
  echo "deploy: stopped after the ${side} side moved" >&2
  if [ -n "${previous_digests:-}" ]; then
    printf 'deploy: roll back with:\n%s\n' "$previous_digests" >&2
  fi
  exit 1
}

step() {
  label=$1
  shift
  if [ "$dry_run" -eq 1 ]; then
    printf 'would %s\n' "$label"
    return 0
  fi
  printf 'deploy: %s\n' "$label"
  if ! "$@"; then
    stop
  fi
}

echo "deploy: resolving ${version}"
digests=$(release_digests) || exit 1
printf '%s\n' "$digests"

cli_asset="tributary-cli_${version#v}_$(uname -s | tr '[:upper:]' '[:lower:]')_$(uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')"

if [ "$dry_run" -eq 0 ]; then
  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT
  step "download ${cli_asset}" fetch_release_asset "$cli_asset" "$tmp/$cli_asset"
  step "download checksums.txt" fetch_release_asset checksums.txt "$tmp/checksums.txt"
  DEPLOY_FIXTURE_DIR=$tmp verify_cli_checksum "$cli_asset" || stop
  previous_digests=$(grep -h '_IMAGE=' "$state_dir/.env" "$edge_dir/.env" 2>/dev/null || true)
else
  previous_digests="(read from both .env files)"
fi

side="state"
step "back up the state host's databases" sh -c "cd '$state_dir' && ./backup.sh backup"
step "migrate the corpus database" sh -c "cd '$state_dir' && tributary-cli migrate --config tributary.yaml"
step "migrate the auth database" sh -c "cd '$state_dir' && docker run --rm --env-file .env ghcr.io/occupysaas/zeroauthy:${version} migrate"
step "recreate the state host's API" sh -c "cd '$state_dir' && docker compose --env-file .env up -d --no-deps api"

side="edge"
step "recreate the edge stack" sh -c "cd '$edge_dir' && docker compose --env-file .env up -d"

side="checks"
step "check readiness on both sides" "$here/deploy-verify.sh" "$state_dir" "$edge_dir" "$version"

echo "deploy: ${version} is deployed on both sides"
