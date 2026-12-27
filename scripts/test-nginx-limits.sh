#!/bin/sh
# Proves the tracked ingress limits still stop a flood and still admit a person.
#
# The files cannot be parsed by nginx in CI (no binary, no host), so the check reads
# them: every limited location names a declared zone, the login rate is not looser
# than the documented ceiling, each limited location carries its own Retry-After,
# and neither file names a host or an address.
set -eu
cd "$(dirname "$0")/.."

limits=docker/deploy/nginx/limits.conf
sites=docker/deploy/nginx/site-limits.conf
failed=0

fail() {
  echo "test-nginx-limits: $1" >&2
  failed=1
}

for file in "$limits" "$sites"; do
  [ -f "$file" ] || {
    echo "test-nginx-limits: missing $file" >&2
    exit 1
  }
done

zones=$(sed -n 's/^limit_req_zone .*zone=\([a-z_]*\):.*$/\1/p' "$limits")
[ -n "$zones" ] || fail "no limit_req_zone in $limits"
echo "$zones" | grep -qx auth_login || fail "auth_login zone is not declared"
echo "$zones" | grep -qx auth_api || fail "auth_api zone is not declared"
echo "$zones" | grep -qx app_auth || fail "app_auth zone is not declared"

grep -q '^limit_conn_zone ' "$limits" || fail "no limit_conn_zone in $limits"

login_rate=$(sed -n 's/^limit_req_zone .*zone=auth_login:[^ ]* rate=\([0-9]*\)r\/m;.*$/\1/p' "$limits")
[ -n "$login_rate" ] || fail "the login zone has no per-minute rate"
if [ -n "$login_rate" ] && [ "$login_rate" -gt 12 ]; then
  fail "the login rate is ${login_rate}r/m, looser than the 12r/m ceiling"
fi

login_burst=$(sed -n 's/.*zone=auth_login burst=\([0-9]*\).*/\1/p' "$sites" | head -1)
[ -n "$login_burst" ] || fail "no burst on the login zone"
if [ -n "$login_burst" ] && [ "$login_burst" -gt 12 ]; then
  fail "the login burst is ${login_burst}, looser than a person retyping a password"
fi

grep -q '^limit_req_status 429;' "$limits" || fail "a refused request does not answer 429"
grep -q '^limit_conn_status 429;' "$limits" || fail "a refused connection does not answer 429"

for zone in $(sed -n 's/^.*limit_req zone=\([a-z_]*\).*$/\1/p' "$sites"); do
  echo "$zones" | grep -qx "$zone" || fail "a location names the undeclared zone $zone"
done

limited=$(grep -c 'limit_req zone=' "$sites" || true)
retry=$(grep -c 'add_header Retry-After' "$sites" || true)
[ "$limited" -gt 0 ] || fail "no location is limited"
[ "$limited" -eq "$retry" ] || fail "a limited location has no Retry-After of its own"

for file in "$limits" "$sites"; do
  if grep -Eq '^[[:space:]]*server_name ' "$file"; then
    fail "$file names a server"
  fi
  if grep -Eq '^[[:space:]]*ssl_certificate ' "$file"; then
    fail "$file names a certificate"
  fi
  if grep -Eq '(^|[^0-9])([0-9]{1,3}\.){3}[0-9]{1,3}([^0-9]|$)' "$file"; then
    fail "$file names an address"
  fi
done

if [ "$failed" -ne 0 ]; then
  exit 1
fi

echo "test-nginx-limits: clean ($(echo "$zones" | wc -l | tr -d ' ') zones, $limited limited locations)"
