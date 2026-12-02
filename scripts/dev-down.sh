#!/usr/bin/env bash
# Stop processes started by scripts/dev-up.sh (not the Compose database).
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
STATE_DIR="${TRIBUTARY_DEV_STATE:-$ROOT/.tributary-dev}"

stop_pid() {
	local name=$1
	local pidfile="$STATE_DIR/$name.pid"
	[[ -f "$pidfile" ]] || return 0
	local pid
	pid=$(<"$pidfile")
	if kill -0 "$pid" 2>/dev/null; then
		kill "$pid" 2>/dev/null || true
		wait "$pid" 2>/dev/null || true
	fi
	rm -f "$pidfile"
}

# Release :8080 when an old manual `go run ./cmd/tributary serve` is still listening.
free_port_8080_if_needed() {
	if ! curl -sf "http://127.0.0.1:8080/healthz" >/dev/null 2>&1; then
		return 0
	fi
	if command -v fuser >/dev/null 2>&1; then
		echo "→ freeing port 8080"
		fuser -k 8080/tcp 2>/dev/null || true
		sleep 0.5
	fi
}

stop_pid fakeembed
stop_pid serve
free_port_8080_if_needed
# Compose app (if stack-up was used) can hold :8080 without a pid file.
docker compose -f deploy/compose/compose.yaml stop tributary 2>/dev/null || true
echo "Stopped dev fakeembed and serve. Database still up — run make stack-down to stop Compose."