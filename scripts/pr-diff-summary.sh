#!/usr/bin/env bash
# Print the pull-request body header: one fenced diff block that splits the
# branch's changes into functional code, test files and Markdown, with added and
# removed line totals per category.
#
#   scripts/pr-diff-summary.sh                 against origin/main
#   scripts/pr-diff-summary.sh --base main     an explicit base ref
#
# A rename contributes nothing: its content did not change, so counting it would
# inflate every total the reviewer reads.
set -euo pipefail

base="origin/main"
while [ $# -gt 0 ]; do
  case "$1" in
    --base) base=${2:?--base needs a ref}; shift 2 ;;
    -h|--help) sed -n '2,9p' "$0"; exit 0 ;;
    *) echo "pr-diff-summary: unknown argument $1" >&2; exit 2 ;;
  esac
done

root="$(git rev-parse --show-toplevel)"
cd "$root"

if ! git rev-parse --verify --quiet "$base" >/dev/null; then
  echo "pr-diff-summary: base ref $base not found" >&2
  exit 1
fi

# numstat is one row per file: added, removed, path. A binary file reports "-".
git diff --numstat "$base"...HEAD | awk -F'\t' '
  function category(path) {
    if (path ~ /\.(md|mdx)$/) return "markdown"
    if (path ~ /(^|\/)testdata\//) return "test"
    if (path ~ /_test\.go$/ || path ~ /\.(test|spec)\.[cm]?[jt]sx?$/ || path ~ /(^|\/)tests?\//) return "test"
    return "functional"
  }
  {
    added = $1; removed = $2; path = $3
    if (added == "-" || removed == "-") { binary++ ; next }
    cat = category(path)
    add[cat] += added
    del[cat] += removed
    files[cat]++
    totalAdd += added
    totalDel += removed
    totalFiles++
  }
  END {
    printf "+%d -%d across %d file(s)\n", totalAdd, totalDel, totalFiles
    printf "\n"
    printf "%-10s %8s %8s %7s %8s\n", "category", "added", "removed", "files", "percent"
    split("functional test markdown", order, " ")
    changed = totalAdd + totalDel
    for (i = 1; i <= 3; i++) {
      c = order[i]
      share = changed > 0 ? (add[c] + del[c]) * 100 / changed : 0
      printf "%-10s %+8d %+8d %7d %7.1f%%\n", c, add[c] + 0, del[c] + 0, files[c] + 0, share
    }
    if (binary > 0) printf "\n%d binary file(s) not counted\n", binary
  }
'
