#!/bin/sh
# Refuses the product's name in the built web bundle.
#
# A deployed instance serves its whole bundle to any visitor, so a brand string in
# it is a direct link from that deployment to this repository. The name belongs in
# the repo, the README and the docs; it does not belong in what a browser downloads.
#
# Scans the build output, so it runs after web-build and before a push. A missing
# dist is a skip rather than a failure: the build step owns producing it.
set -eu
cd "$(dirname "$0")/.."

dist=frontend/dist
if [ ! -d "$dist" ]; then
  echo "check-web-bundle: $dist not built; skipping"
  exit 0
fi

if hits=$(grep -ril 'tributary' "$dist" 2>/dev/null) && [ -n "$hits" ]; then
  echo "check-web-bundle: the product name reaches a browser:" >&2
  printf '%s\n' "$hits" | sed 's|^|  |' >&2
  echo "check-web-bundle: rename the key, asset or default; the bundle is public." >&2
  exit 1
fi

echo "check-web-bundle: clean (no product name in $dist)"
