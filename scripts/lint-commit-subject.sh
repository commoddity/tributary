#!/bin/sh
# Refuses a commit subject that is not the hub's shape. Usage:
#   lint-commit-subject.sh <message-file>     from the commit-msg hook
#   lint-commit-subject.sh --subject "..."    ad hoc
#   lint-commit-subject.sh --selftest         from `make verify`
# Accepts Fnn Tnn Sn (MVP history), a stage-prefixed V0B/V1 Fnn Tnn Sn subject,
# or a debug:/cleanup: subject for work outside the feature flow. A second
# paragraph is refused: git would keep it, and the hub forbids a body.
set -eu

FEATURE='^F[0-9][0-9][0-9]* T[0-9][0-9][0-9]* S[1-9][0-9]* [A-Z][^.!?]*\.$'
STAGE='^(V0B|V1) F[0-9][0-9][0-9]* T[0-9][0-9][0-9]* S[1-9][0-9]* [A-Z][^.!?]*\.$'
OUTSIDE='^(debug|cleanup): [A-Z][^.!?]*\.$'
MERGE='^Merge (branch|pull request) .+$'

usage() {
	echo "usage: lint-commit-subject.sh <message-file> | --subject \"...\" | --selftest" >&2
	return 2
}

# body_of prints the message with comment lines and surrounding blanks removed.
body_of() {
	sed -e '/^#/d' -e 's/[[:space:]]*$//' "$1" | sed -e '/./,$!d'
}

refuse() {
	echo "lint-commit-subject: $1" >&2
	echo "  subject: $2" >&2
	echo "  want:    V0B F01 T01 S1 Add the document contract types." >&2
	echo "           F01 T05 S1 <sentence>. (MVP history)  or  debug: / cleanup: <sentence>." >&2
	return 1
}

# accepted reports whether one subject line is in the hub's shape.
accepted() {
	printf '%s' "$1" | grep -Eq "$STAGE" && return 0
	printf '%s' "$1" | grep -Eq "$FEATURE" && return 0
	printf '%s' "$1" | grep -Eq "$OUTSIDE" && return 0
	printf '%s' "$1" | grep -Eq "$MERGE" && return 0
	return 1
}

check_subject() {
	if accepted "$1"; then
		return 0
	fi
	refuse "subject does not match the hub's shape" "$1"
}

main() {
	case "${1:-}" in
	--subject)
		[ $# -eq 2 ] || { usage; return; }
		# An empty subject is git's own refusal, not this one.
		[ -n "$2" ] || { usage; return; }
		check_subject "$2"
		return
		;;
	--selftest)
		selftest
		return
		;;
	'')
		usage
		return
		;;
	esac
	[ $# -eq 1 ] || { usage; return; }
	[ -f "$1" ] || { usage; return; }

	body=$(body_of "$1")
	[ -n "$body" ] || { usage; return; }

	subject=$(printf '%s\n' "$body" | head -n 1)
	rest=$(printf '%s\n' "$body" | sed -e '1d' -e '/./,$!d')
	if [ -n "$rest" ]; then
		refuse "the message has a second paragraph" "$subject"
		return
	fi
	check_subject "$subject"
}

# selftest is the guard against a script that runs and refuses nothing, which is
# what an unreferenced pattern does: `set -eu` with no body exits 0, so the hook
# passed every subject until this check existed.
selftest() {
	fail=0
	for subject in \
		"F01 T05 S1 Add the document contract types." \
		"V0B F01 T01 S1 Add the admin invite walkthrough." \
		"V1 F02 T04 S1 Upload a source from the composer." \
		"debug: Give the planner its parent report." \
		"cleanup: Sweep the comments from the scripts." \
		"Merge branch 'main' of github.com:commoddity/tributary into T95-two-views-proof" \
		"Merge pull request #45 from commoddity/T95-two-views-proof"
	do
		if ! accepted "$subject"; then
			echo "lint-commit-subject: refused a valid subject: $subject" >&2
			fail=1
		fi
	done
	for subject in \
		"nonsense" \
		"F01 T05 S1" \
		"F01 T05 S1 lower case start." \
		"F01 T05 S0 A zero slice." \
		"V0B F01 T01 S0 A zero slice." \
		"V0B F01 S1 A missing task." \
		"V0B T01 S1 A missing feature." \
		"V2 F01 T01 S1 A wrong stage." \
		"v0b F01 T01 S1 Lower case stage." \
		"debug:no space." \
		"chore: A wrong prefix."
	do
		if accepted "$subject"; then
			echo "lint-commit-subject: accepted an invalid subject: $subject" >&2
			fail=1
		fi
	done
	if [ "$fail" -ne 0 ]; then
		return 1
	fi
	echo "lint-commit-subject: clean"
}

main "$@"
