#!/usr/bin/env bash
# Stop the API and Vite containers and fakeembed. Leave the Compose database up.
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

# Release :8080 when an old manual `go run ./backend/cmd/tributary serve` is still listening.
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
docker compose -f docker/compose/compose.yaml -f docker/compose/compose.dev.yaml stop tributary web 2>/dev/null || true
echo "Stopped dev API, web, and fakeembed. Database still up — run make stack-down to stop Compose."
