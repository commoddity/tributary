#!/usr/bin/env bash
# Wait for the in-flight baseline run, then measure each step in sequence.
#
# Separate from the step script so the steps stay a pure sequence of runs: two research
# evaluations sharing one database contend for connections and muddle each other's retrieval
# latencies, which is one of the numbers being read.
set -uo pipefail

INFLIGHT_PID=${1:?usage: wait-then-stepwise.sh <pid>}
HERE=$(cd "$(dirname "$0")" && pwd)

printf '%s waiting for pid %s\n' "$(date -u +%H:%M:%S)" "$INFLIGHT_PID"
while kill -0 "$INFLIGHT_PID" 2>/dev/null; do
	sleep 20
done
printf '%s baseline finished\n' "$(date -u +%H:%M:%S)"

"$HERE/stepwise-evals.sh" step1
"$HERE/stepwise-evals.sh" step5
