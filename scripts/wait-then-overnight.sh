#!/usr/bin/env bash
# Wait for the in-flight B2 run to finish, then start the overnight batch.
#
# Separate from the batch so the batch itself stays a pure sequence of runs: two
# research evaluations sharing one database would contend for connections and would
# also muddle each other's retrieval latencies, which is one of the numbers being read.
set -uo pipefail

INFLIGHT_PID=${1:?usage: wait-then-overnight.sh <pid-of-inflight-run>}
HERE=$(cd "$(dirname "$0")" && pwd)

printf '%s waiting for pid %s\n' "$(date -u +%H:%M:%S)" "$INFLIGHT_PID"
while kill -0 "$INFLIGHT_PID" 2>/dev/null; do
	sleep 20
done
printf '%s in-flight run finished\n' "$(date -u +%H:%M:%S)"

exec "$HERE/overnight-research-evals.sh"
