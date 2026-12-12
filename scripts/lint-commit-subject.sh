#!/bin/sh
# Refuses a commit subject that is not the hub's shape. Usage:
#   lint-commit-subject.sh <message-file>     from the commit-msg hook
#   lint-commit-subject.sh --subject "..."    ad hoc
# Accepts Fnn Tnn Sn, or cleanup: on a maintenance branch. A second paragraph is
# refused: git would keep it, and the hub forbids a body.
set -eu

FEATURE='^F[0-9][0-9][0-9]* T[0-9][0-9][0-9]* S[1-9][0-9]* [A-Z][^.!?]*\.$'
CLEANUP='^cleanup: [A-Z][^.!?]*\.$'
