#!/usr/bin/env bash
# Compare retrieval with and without the reranker.
#
# The question this answers is not "is the code correct" — the unit tests cover
# that — but "does paying for a cross-encoder change what a reader sees". It runs
# each question twice: once against the live server with the reranker configured,
# and once against the same corpus with the reranker skipped.
#
# Why two runs rather than editing config: the skip flag is per request
# (`SkipRerank` on the search request, which is what research harvest uses), so
# nothing has to restart between the two halves. If the two orderings agree, the
# reranker is buying nothing on that question; if they disagree, the top of the
# fused list is what the reader would have got for free.
#
# Usage:
#   scripts/rerank-probe.sh                      # the built-in question set
#   scripts/rerank-probe.sh questions.txt        # one question per line
#   TRIBUTARY_TOKEN=... scripts/rerank-probe.sh   # skip sign-in
#
# Requires a running stack (`make dev-up-auth`) with a reranker configured
# (`rerank.provider` set, plus TRIBUTARY_RERANK__API_KEY). Exits non-zero when no
# reranker is configured, because a comparison against nothing is not a result.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

API="${TRIBUTARY_API:-http://127.0.0.1:8080}"
# Keep is what reaches the prompt; comparing beyond it measures nothing.
TOP="${TRIBUTARY_PROBE_TOP:-10}"

if ! command -v jq >/dev/null 2>&1; then
	echo "rerank-probe: jq is required" >&2
	exit 1
fi

if ! curl -sf "$API/healthz" >/dev/null 2>&1; then
	echo "rerank-probe: no API at $API (start it with 'make dev-up-auth')" >&2
	exit 1
fi

if [[ -z "${TRIBUTARY_TOKEN:-}" ]]; then
	cat >&2 <<'MSG'
rerank-probe: set TRIBUTARY_TOKEN to a bearer token with chat:use.

Mint one from the local auth server (needs `make auth-up`):

  export TRIBUTARY_TOKEN="$(curl -sk -X POST https://localhost:8443/oauth/token \
    -H 'content-type: application/json' \
    -d '{"grant_type":"password","client_id":"tributary-web",
         "audience":"https://api.example.test",
         "username":"admin@example.test",
         "password":"Local-Admin-Password-1"}' \
    | jq -r .access_token)"

If that answers unauthorized_client, the seeded web client allows only the
authorization-code flow; sign in through the app instead and take the token
from the browser, or use a client that holds the password grant.
MSG
	exit 1
fi

# The reranker must be configured, or both halves are the same run.
PROBE="$(curl -sS -H "Authorization: Bearer $TRIBUTARY_TOKEN" \
	-H 'Content-Type: application/json' \
	-d '{"q":"probe rerank configuration","limit":1}' \
	"$API/v1/search")"
if [[ "$(jq -r '.meta.reranked // false' <<<"$PROBE")" != "true" ]]; then
	echo "rerank-probe: the server did not rerank (meta.reranked=false)." >&2
	echo "rerank-probe: set rerank.provider and TRIBUTARY_RERANK__API_KEY, restart serve," >&2
	echo "rerank-probe: then run again. Comparing against nothing proves nothing." >&2
	echo "$PROBE" | jq -r '.warnings[]? | "  warning: " + .' >&2
	exit 1
fi

# One question per line. A file argument wins over the built-in set.
questions_file="${1:-}"
builtin_questions=(
	"What is the relation between the socialisation of labour and the rising organic composition of capital?"
	"How does the value-form differ from exchange-value in the first chapter of Capital?"
	"What does primitive accumulation mean, and how is it different from the concentration of capital?"
	"How do the Grundrisse and Capital Volume I treat the tendency of the rate of profit to fall?"
	"What does Marx mean when he says labour-power is a commodity with a peculiar use-value?"
)

questions=()
if [[ -n "$questions_file" ]]; then
	if [[ ! -f "$questions_file" ]]; then
		echo "rerank-probe: no such file: $questions_file" >&2
		exit 1
	fi
	while IFS= read -r line; do
		[[ -z "${line// }" ]] && continue
		[[ "$line" == \#* ]] && continue
		questions+=("$line")
	done <"$questions_file"
else
	questions=("${builtin_questions[@]}")
fi

if [[ ${#questions[@]} -eq 0 ]]; then
	echo "rerank-probe: no questions to run" >&2
	exit 1
fi

# Ids in one list, in order, as rank:chunk_id.
ranked_ids() {
	jq -r --argjson top "$TOP" '
		.results[:$top] | to_entries[]
		| "\(.key + 1):\(.value.chunk_id)\t\(.value.title // "")"
	' | cut -f1 | paste -sd' ' -
}

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

printf '%-4s %-9s %-9s %-9s %s\n' "#" "reranked" "fused" "changed" "question"
printf '%-4s %-9s %-9s %-9s %s\n' "---" "--------" "-----" "-------" "--------"

total=0
changed=0
same_top=0
for i in "${!questions[@]}"; do
	q="${questions[$i]}"
	n=$((i + 1))

	# Reranked: the server's own configuration.
	body="$(jq -nc --arg q "$q" --argjson l "$TOP" '{q:$q, limit:$l}')"
	reranked="$(curl -sS -H "Authorization: Bearer $TRIBUTARY_TOKEN" \
		-H 'Content-Type: application/json' -d "$body" "$API/v1/search")"
	# Fused: the same query with the reranker skipped for this request.
	skip="$(curl -sS -H "Authorization: Bearer $TRIBUTARY_TOKEN" \
		-H 'Content-Type: application/json' \
		-d "$(jq -nc --arg q "$q" --argjson l "$TOP" '{q:$q, limit:$l, skip_rerank:true}')" \
		"$API/v1/search")"

	mapfile -t r_ids < <(ranked_ids <<<"$reranked")
	mapfile -t f_ids < <(ranked_ids <<<"$fused")

	r_top="${r_ids[0]:-none}"
	f_top="${f_ids[0]:-none}"
	differ="$(
		[[ "${r_ids[*]}" == "${f_ids[*]}" ]] && echo "no" || echo "yes"
	)"
	if [[ "$differ" == "yes" ]]; then
		changed=$((changed + 1))
	fi
	if [[ "$r_top" == "$f_top" ]]; then
		same_top=$((same_top + 1))
	fi
	total=$((total + 1))

	printf '%-4s %-9s %-9s %-9s %s\n' "$n" "$r_top" "$f_top" "$differ" "${q:0:60}"

	# The disagreement in detail is the finding: which chunk the reranker
	# promoted, and what it displaced.
	if [[ "$differ" == "yes" ]]; then
		{
			echo "question $n: ${q}"
			echo "  reranked: ${r_ids[*]}"
			echo "  fused:    ${f_ids[*]}"
			only_reranked="$(comm -23 <(tr ' ' '\n' <<<"${r_ids[*]}" | sort) <(tr ' ' '\n' <<<"${f_ids[*]}" | sort) | tr '\n' ' ')"
			only_fused="$(comm -13 <(tr ' ' '\n' <<<"${r_ids[*]}" | sort) <(tr ' ' '\n' <<<"${f_ids[*]}" | sort) | tr '\n' ' ')"
			[[ -n "${only_reranked// }" ]] && echo "  promoted by rerank: ${only_reranked}"
			[[ -n "${only_fused// }" ]] && echo "  dropped by rerank:  ${only_fused}"
			echo
		} >>"$work/detail.txt"
	fi
done

echo
if [[ -s "$work/detail.txt" ]]; then
	echo "Where the two orderings disagreed (read these and judge relevance):"
	echo
	sed 's/^/  /' "$work/detail.txt"
fi

echo "Summary: ${changed}/${total} questions changed order; ${same_top}/${total} kept the same first hit."
cat <<'MSG'

How to read this:
  - Same order everywhere: the reranker is buying nothing on this corpus.
    Set rerank.provider: none and stop paying for it.
  - Different order: the second list is what a reader would have got for free.
    Open the promoted chunks above and judge whether they are genuinely better.
  - Only the tail differs: the window is too large. Everything past search.keep
    was paid for and then discarded.

This measures ordering, not answer quality. To score the answers themselves, run
the eval set with the reranker on and off and compare the judge's dimensions:
  ./dist/tributary eval run --config tributary.yaml --set evals/theory/questions.yaml --max-cost 1.00
MSG
