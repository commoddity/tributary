#!/bin/sh
# Proves the ingest schedule cannot originate on the edge.
#
# The importer is a host binary on the state host, so no Compose file should define
# an ingest service, and the edge's config must refuse document writes. Both facts
# are what keep "the edge takes no writes" true rather than merely intended.
set -eu
cd "$(dirname "$0")/.."

failed=0
fail() {
  echo "test-ingest-schedule: $1" >&2
  failed=1
}

for file in docker/deploy/*.compose.yaml docker/deploy/compose.yaml; do
  [ -f "$file" ] || continue
  case "$file" in
  *tunnel*) continue ;;
  esac
  if grep -qE '^\s*ingest:' "$file"; then
    fail "$file defines an ingest service on the edge"
  fi
done

if grep -q 'accept_writes: false' docker/deploy/tributary.yaml; then
  :
else
  fail "the edge config does not refuse document writes"
fi

if grep -q 'import sync' docker/deploy/tributary-ingest.service; then
  :
else
  fail "the state host's unit does not run the import schedule"
fi

if grep -qE '^ExecStart=.*--every ' docker/deploy/tributary-ingest.service; then
  :
else
  fail "the state host's unit is not a repeating schedule"
fi

if [ "$failed" -ne 0 ]; then
  exit 1
fi
echo "test-ingest-schedule: clean (4 checks)"
