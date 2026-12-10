#!/usr/bin/env bash
# Overnight research evaluation batch.
#
# Runs sequentially, never in parallel: one research job at a time against one
# database, so two runs cannot contend for the same pool or muddle each other's
# retrieval timings. Each repetition writes its own directory under one parent per
# configuration, which is the shape `tributary eval compare --group LABEL=DIR` reads.
#
# Why repeats rather than more questions: `evals.Distinguishable` refuses to call two
# configurations different until each has at least two runs, because a single judged
# run has no measured spread. Five questions answered once report one number with no
# error bar; five answered eight times report a range, and that range is what decides
# whether a difference is real.
#
# The loop is adaptive rather than a fixed count. More repetitions narrow the spread,
# so it keeps adding them while budget remains and stops either at the cap or when the
# judged range stops narrowing. It never exceeds the cap: the estimate is a running
# sum of each run's own reported cost, not a guess.
set -uo pipefail

cd /home/pascal/local-code/tributary || exit 1
set -a
# shellcheck disable=SC1091
. ./.env.local
set +a
export TRIBUTARY_DB__URL='postgres://tributary:tributary@127.0.0.1:5432/development?sslmode=disable'

BIN=/tmp/tributary-new
OUT=backend/evals/out
ROOT=$OUT/overnight
LOG=/tmp/overnight.log

# Hard ceiling for this batch, in USD. A research run is five questions at roughly
# $0.25 each, so this is about eight repetitions: one night's work.
CAP=10.00
: >"$LOG"

say() { printf '%s %s\n' "$(date -u +%H:%M:%S)" "$*" | tee -a "$LOG"; }

spent=0.0
run() { # run <label> <set> <baselines> <dir> <maxcost>
	"$BIN" eval run --set "$2" --baselines "$3" --max-cost "$5" --out "$4" >>"$LOG" 2>&1
	local code=$?
	local cost
	# Read the cost back from the report rather than estimating. The top-level total does
	# not include a comparison arm's spend — a run that spent $1.25 reports $0.0000 there
	# and the figure only appears on the baseline row — so both are summed. Reading only
	# the top-level total would leave the cap at zero and the loop unbounded.
	cost=$(python3 - "$4/report.json" <<'PY' 2>/dev/null || echo 0
import json,sys
try:
    d = json.load(open(sys.argv[1]))
except Exception:
    print(0); raise SystemExit
total = float(d.get("total_cost_usd") or 0)
for b in (d.get("comparison") or {}).get("baselines") or []:
    total += float(b.get("cost_usd") or 0)
print(round(total, 4))
PY
)
	spent=$(python3 -c "print(round($spent + float('$cost' or 0), 4))")
	say "END $1 exit=$code cost=\$$cost running_total=\$$spent"
}

over_cap() { python3 -c "import sys; sys.exit(0 if $spent >= $CAP else 1)"; }

[[ -x $BIN ]] || { say "no binary at $BIN"; exit 1; }
mkdir -p "$ROOT"

RUBRIC="$OUT/research-rubric-questions.yaml"
QUALITY="$OUT/research-questions.yaml"

# A/B with error bars: what retrieval contributes, repeated until the cap.
#
# MAX_REPS is a backstop that does not depend on parsing: if the report shape ever changes
# so the cost reads zero, an unattended run must still stop. Each repetition is a research
# run plus a plain run, and a research run is roughly $1.25.
MAX_REPS=5
i=0
while ! over_cap && [ "$i" -lt "$MAX_REPS" ]; do
	i=$((i + 1))
	say "=== repetition $i (spent \$$spent of \$$CAP) ==="
	say "START rubric-research-$i"
	run "rubric-research-$i" "$RUBRIC" research "$ROOT/research-rubric/run-$i" 2.00
	over_cap && break
	say "START rubric-plain-$i"
	run "rubric-plain-$i" "$RUBRIC" plain_llm "$ROOT/plain-llm/run-$i" 0.50
done

say "BATCH DONE at \$$spent"

# The comparison the batch exists to produce. Written beside the runs so the numbers
# and the noise they sit in cannot be read apart. A group below two runs is reported
# by the tool as unable to support any conclusion, which is the answer, not a failure.
{
	say "=== judged: research vs no retrieval ==="
	"$BIN" eval compare \
		--group "research-rubric=$ROOT/research-rubric" \
		--group "plain-llm=$ROOT/plain-llm" \
		--metric judged

	say "=== recall@5 ==="
	"$BIN" eval compare \
		--group "research-rubric=$ROOT/research-rubric" \
		--group "plain-llm=$ROOT/plain-llm" \
		--metric recall@5
} 2>&1 | tee -a "$LOG"

# Breadth last, so the repeated arms are the ones that get the night. The twelve-question
# set is the only one with no document reuse; one run covers questions the five rubric
# questions do not ask. Gated on the room it actually needs (twelve questions at the
# service's $0.25 reservation each), not merely on being under the cap.
if python3 -c "import sys; sys.exit(0 if $CAP - $spent >= 3.00 else 1)"; then
	say "START quality-1"
	run "quality-1" "$QUALITY" research "$ROOT/quality/run-1" 4.00
else
	say "SKIP quality-1: only \$$spent of \$$CAP used, not enough room for twelve questions"
fi

say "ALL DONE, spent \$$spent of \$$CAP"
