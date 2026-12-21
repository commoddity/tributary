#!/bin/sh
# Refuses a pull request title the pr-title CI job would fail. Mirrors the types
# and subjectPattern in .github/workflows/ci.yml. Usage:
#   lint-pr-title.sh --title "<title>"   validate a title before gh pr create/edit
#   lint-pr-title.sh --selftest          from `make lint-subject`
set -eu

TYPES='feat|fix|perf|docs|ci|chore|refactor|test|build|revert'
TITLE='^('"$TYPES"')(\([^)]+\))?(!)?: [a-z][^.]*[^.]$|^('"$TYPES"')(\([^)]+\))?(!)?: [a-z]$'

usage() {
	echo 'usage: lint-pr-title.sh --title "<title>" | --selftest' >&2
	return 2
}

refuse() {
	echo "lint-pr-title: invalid title: $1" >&2
	echo "  got:  $1" >&2
	echo '  want: feat(v0b-f06): polish the beta UI and instance branding' >&2
	echo "        <type>(<scope>): <lowercase subject without a trailing period>" >&2
	return 1
}

accepted() {
	printf '%s' "$1" | grep -Eq "$TITLE"
}

check_title() {
	if accepted "$1"; then
		return 0
	fi
	refuse "$1"
}

selftest() {
	fail=0
	for title in \
		"feat(v0b-f06): polish the beta UI and instance branding" \
		"feat: add the report export" \
		"fix: correct the citation link" \
		"docs: document first-run migration" \
		"chore(deps): bump x" \
		"feat!: replace the chunk schema" \
		"feat(ui)!: replace the chunk schema"
	do
		if ! accepted "$title"; then
			echo "lint-pr-title: refused a valid title: $title" >&2
			fail=1
		fi
	done
	for title in \
		"" \
		"V0B F06 Beta UI polish and instance branding." \
		"feat: Add the report export" \
		"feat: add the report export." \
		"feat:add the report export" \
		"feature: add the report export" \
		"feat(scope): " \
		"feat:  two spaces"
	do
		if accepted "$title"; then
			echo "lint-pr-title: accepted an invalid title: $title" >&2
			fail=1
		fi
	done
	if [ "$fail" -ne 0 ]; then
		return 1
	fi
	echo "lint-pr-title: clean"
}

main() {
	case "${1:-}" in
	--title)
		[ $# -eq 2 ] || { usage; return; }
		[ -n "$2" ] || { usage; return; }
		check_title "$2"
		;;
	--selftest)
		selftest
		;;
	*)
		usage
		;;
	esac
}

main "$@"
