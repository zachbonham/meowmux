#!/bin/sh
# Prints a version's section of CHANGELOG.md, for its GitHub release.
# Usage: scripts/release-notes.sh v1.0.0
set -eu
version=${1#v}
notes=$(awk -v heading="## [$version]" '
	/^## / { found = index($0, heading) == 1; next }
	found
' "$(dirname "$0")/../CHANGELOG.md")
if [ -z "$notes" ]; then
	echo "CHANGELOG.md has nothing under \"## [$version]\"" >&2
	exit 1
fi
printf '%s\n' "$notes"
