#!/usr/bin/env bash
# The root pin check (MR-ROOT-040): "pin everything" across the repository,
# with the rules of deploy/scripts/pin-check.sh (actions by commit SHA, no
# -latest runners, images by @sha256: except localhost/<name>:<tag>, no
# :latest). This script only chooses the files; deploy's script checks them.
#
#   scripts/pin-check.sh            the repository's files (below)
#   scripts/pin-check.sh <file...>  only these files
#
# Runs from any directory; paths are relative to the repository root.
# Exit codes are deploy's: 0 pinned, 1 findings, 2 a named file is missing.
set -euo pipefail
shopt -s nullglob

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"

if [ $# -eq 0 ]; then
	set -- .github/workflows/*.yml .github/workflows/*.yaml \
		deploy/kind/*.yaml deploy/charts/*/values.yaml deploy/values/*/*.yaml \
		server/deploy/*.yaml deploy/compose/*.yaml sdk/test/compose.yaml
fi
exec deploy/scripts/pin-check.sh "$@"
