#!/bin/sh
# Proves the tunnel health check tells its three states apart. Run by
# `make lint-tunnel`.
#
# A health check that only asks "is the ssh process alive" reports success for a
# dead tunnel, which is the failure this check exists to catch. The three states
# are simulated: no client, a client with no forward, a client with a bound port.
set -eu
cd "$(dirname "$0")/.."

script="$PWD/docker/deploy/healthcheck-tunnel.sh"
failed=0

fail() {
  echo "test-tunnel-healthcheck: $1" >&2
  failed=1
}

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

cat >"$tmp/ssh" <<'EOF'
#!/bin/sh
# Stands in for ssh: prints the far side's listeners the test wants it to.
printf '%s\n' "$FAKE_LISTENERS"
EOF
chmod +x "$tmp/ssh"

cat >"$tmp/pgrep" <<'EOF'
#!/bin/sh
# Stands in for pgrep: exit 1 when the test says no client is running.
[ "${FAKE_CLIENT:-running}" = "running" ] || exit 1
exit 0
EOF
chmod +x "$tmp/pgrep"

run() {
  PATH="$tmp:$PATH" \
    SSH_TUNNEL_PORT=15432 \
    SSH_REMOTE_USER=deploy \
    SSH_REMOTE_HOST=app.example.test \
    SSH_KEY_FILE="$tmp/key" \
    SSH_KNOWN_HOSTS_FILE="$tmp/known_hosts" \
    FAKE_CLIENT="$1" FAKE_LISTENERS="$2" \
    sh "$script" >"$tmp/out" 2>"$tmp/err" || echo $? >"$tmp/code"
}

rm -f "$tmp/code"
run stopped ""
code=$(cat "$tmp/code" 2>/dev/null || echo 0)
[ "$code" = "2" ] || fail "no client: exit $code, want 2"
grep -q "no ssh client process" "$tmp/err" || fail "no client: message does not name the missing process"

rm -f "$tmp/code"
run running "LISTEN 0 128 127.0.0.1:22 0.0.0.0:*"
code=$(cat "$tmp/code" 2>/dev/null || echo 0)
[ "$code" = "3" ] || fail "unbound forward: exit $code, want 3"
grep -q "is not bound" "$tmp/err" || fail "unbound forward: message does not name the unbound port"

rm -f "$tmp/code"
run running "LISTEN 0 128 172.17.0.1:15432 0.0.0.0:*"
code=$(cat "$tmp/code" 2>/dev/null || echo 0)
[ "$code" = "0" ] || fail "bound forward: exit $code, want 0"
grep -q "is bound" "$tmp/out" || fail "bound forward: no success line"

if [ "$failed" -ne 0 ]; then
  exit 1
fi
echo "test-tunnel-healthcheck: clean (3 states)"
