#!/bin/sh
# Proves a deployed release answers: the version on both sides, the web app's
# policy header, and the auth host's issuer.
#
#   deploy-verify.sh <state-base-url> <edge-base-url> <version> <issuer>
#
# A base URL is any address whose /readyz answers for that side; the test passes a
# fake, the deploy passes the side's own loopback address.
set -eu

state_url=${1:?state base url is required}
edge_url=${2:?edge base url is required}
version=${3:?version is required}
issuer=${4:?issuer is required}

fail() {
  echo "deploy-verify: $1" >&2
  exit 1
}

version_at() {
  curl -fsS "${1}/readyz" | python3 -c 'import json,sys; print(json.load(sys.stdin).get("version",""))'
}

state_version=$(version_at "$state_url") || fail "${state_url} did not answer /readyz"
[ "$state_version" = "$version" ] || fail "state side runs ${state_version}, want ${version}"

edge_version=$(version_at "$edge_url") || fail "${edge_url} did not answer /readyz"
[ "$edge_version" = "$version" ] || fail "edge side runs ${edge_version}, want ${version}"

headers=$(curl -fsSI "${edge_url}/") || fail "the web app did not answer"
printf '%s' "$headers" | grep -qi '^content-security-policy:' || fail "the web app answered without a content-security policy"

reported_issuer=$(curl -fsS "${edge_url}/.well-known/openid-configuration" \
  | python3 -c 'import json,sys; print(json.load(sys.stdin).get("issuer",""))') \
  || fail "the auth host did not answer discovery"
[ "$reported_issuer" = "$issuer" ] || fail "discovery names ${reported_issuer}, want ${issuer}"

echo "deploy-verify: both sides run ${version}, and the edge answers with its policy and issuer"
