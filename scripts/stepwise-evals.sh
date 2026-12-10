#!/usr/bin/env bash
# Measure each step against the one before it, on the question the step targets.
#
# Sequential, never parallel: one research job at a time against one database.
#
# r04 is the yardstick because it is the only question that moves. Overnight, five identical
# runs of the five-question set scored r04 at 8/15, 15/15, 8/15, 14/15, 9/15 while the other
# four moved by at most two verdicts. A change that does not move r04 has not touched the
# instability.
set -uo pipefail

cd /home/pascal/local-code/tributary || exit 1
set -a
# shellcheck disable=SC1091
. ./.env.local
set +a
export TRIBUTARY_DB__URL='postgres://tributary:tributary@127.0.0.1:5432/development?sslmode=disable'

OUT=backend/evals/out/stepwise
LOG=/tmp/stepwise/driver.log
SET=backend/evals/out/research-rubric-questions.yaml
Q=r04-struggle-site-and-concept
REPS=${REPS:-3}
: >"$LOG"

say() { printf '%s %s\n' "$(date -u +%H:%M:%S)" "$*" | tee -a "$LOG"; }

# run <label> <binary> <outdir> [only-question]
run() {
	local label=$1 bin=$2 dir=$3 only=${4:-}
	[[ -x $bin ]] || { say "MISSING BINARY $bin"; return 1; }
	say "START $label ($bin)"
	local args=(eval run --set "$SET" --baselines research --max-cost 2.00 --out "$dir")
	if [[ -n $only ]]; then args+=(--only "$only"); fi
	"$bin" "${args[@]}" >>"$LOG" 2>&1
	say "END $label exit=$?"
}

[[ -d $OUT ]] || mkdir -p "$OUT"
mkdir -p /tmp/stepwise

case ${1:-all} in
baseline)
	# Already run by hand when this script was written; this exists so the sequence is
	# reproducible from scratch.
	run "baseline-full" /tmp/tributary-s74 "$OUT/baseline-full"
	;;
step1)
	# Step 1 alone: the writer is given the provenance the judge gets.
	for i in $(seq 1 "$REPS"); do
		run "step1-r04-$i" /tmp/tributary-s75 "$OUT/step1-r04/run-$i" "$Q"
	done
	;;
step5)
	# Step 5 alone, against the current head: the planner is told what kinds the library
	# holds. Rebuild first so the binary matches the tree.
	go -C backend build -o /tmp/tributary-head ./cmd/tributary-cli || exit 1
	for i in $(seq 1 "$REPS"); do
		run "step5-r04-$i" /tmp/tributary-head "$OUT/step5-r04/run-$i" "$Q"
	done
	;;
all)
	"$0" step1
	"$0" step5
	;;
*)
	say "usage: $0 [baseline|step1|step5|all]"
	exit 2
	;;
esac
say "DONE ${1:-all}"
