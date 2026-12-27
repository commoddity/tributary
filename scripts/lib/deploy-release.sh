# Release resolution for the deploy command: turn a version into the three image
# digests and a verified CLI binary, without deploying anything.
#
# Sourced by scripts/deploy.sh and by scripts/test-deploy.sh. Every network read
# goes through fetch_release_asset, so a test replaces that one function.
#
# Requires: sh, curl, sha256sum. gh is used when present, never required.

DEPLOY_IMAGES="tributary tributary-web"
DEPLOY_AUTH_IMAGE="zeroauthy"

release_body_file() {
  printf '%s\n' "${DEPLOY_BODY_FILE:-body.md}"
}

fetch_release_asset() {
  asset=$1
  dest=$2
  if [ -n "${DEPLOY_FIXTURE_DIR:-}" ]; then
    cp "${DEPLOY_FIXTURE_DIR}/${asset}" "$dest"
    return 0
  fi
  if ! command -v gh >/dev/null 2>&1; then
    echo "deploy: gh is required to download ${asset}" >&2
    return 1
  fi
  gh release download "${DEPLOY_VERSION:?DEPLOY_VERSION is required}" \
    --repo "${DEPLOY_REPO:?DEPLOY_REPO is required}" \
    --pattern "$asset" --dir "$(dirname "$dest")" --clobber
}

release_body() {
  if [ -n "${DEPLOY_FIXTURE_DIR:-}" ]; then
    cat "${DEPLOY_FIXTURE_DIR}/$(release_body_file)"
    return 0
  fi
  gh release view "${DEPLOY_VERSION:?DEPLOY_VERSION is required}" \
    --repo "${DEPLOY_REPO:?DEPLOY_REPO is required}" --json body --jq .body
}

digest_for_image() {
  image=$1
  body=$(release_body)
  printf '%s\n' "$body" |
    grep -F "\`ghcr.io/${DEPLOY_OWNER:-commoddity}/${image}\`" |
    grep -o 'sha256:[0-9a-f]\{64\}' |
    head -1
}

release_digests() {
  backend=$(digest_for_image tributary)
  web=$(digest_for_image tributary-web)
  auth=$(digest_for_image "${DEPLOY_AUTH_IMAGE}" || true)
  if [ -z "$backend" ] || [ -z "$web" ]; then
    echo "deploy: the release body has no digest for the backend or the web app" >&2
    return 1
  fi
  printf 'BACKEND_IMAGE=ghcr.io/%s/tributary@%s\n' "${DEPLOY_OWNER:-commoddity}" "$backend"
  printf 'WEB_IMAGE=ghcr.io/%s/tributary-web@%s\n' "${DEPLOY_OWNER:-commoddity}" "$web"
  if [ -n "$auth" ]; then
    printf 'AUTH_IMAGE=ghcr.io/occupysaas/zeroauthy@%s\n' "$auth"
  fi
}

verify_cli_checksum() {
  asset=$1
  dir=${DEPLOY_FIXTURE_DIR:-.}
  expected=$(awk -v name="$asset" '$2 == name { print $1 }' "${dir}/checksums.txt")
  if [ -z "$expected" ]; then
    echo "deploy: checksums.txt has no entry for ${asset}" >&2
    return 1
  fi
  actual=$(sha256sum "${dir}/${asset}" | cut -d' ' -f1)
  if [ "$actual" != "$expected" ]; then
    echo "deploy: ${asset} does not match checksums.txt" >&2
    return 1
  fi
}
