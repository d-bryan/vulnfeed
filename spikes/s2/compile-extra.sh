#!/usr/bin/env bash
# Extra evidence beyond the S2 method: type-check typescript-fetch with tsc
# (TypeScript 5.9.3, the last 5.x; chosen here, not by the SDK repo) and
# syntax-check the Python package. Java and Angular are generated only.
set -uo pipefail
cd "$(dirname "$0")"

for v in as-written tuned open; do
  d="out/$v/typescript-fetch"
  if (cd "$d" && npx -y -p typescript@5.9.3 tsc --noEmit --strict --target es2020 \
      --lib es2020,dom --moduleResolution node index.ts) > "out/$v/tsc.log" 2>&1; then
    echo "$v typescript-fetch tsc 5.9.3 --strict: exit 0"
  else
    echo "$v typescript-fetch tsc 5.9.3 --strict: FAILED"; head -5 "out/$v/tsc.log"
  fi
  if python3 -m compileall -q "out/$v/python/vulnfeed" > "out/$v/pyc.log" 2>&1; then
    echo "$v python compileall ($(python3 --version)): exit 0"
  else
    echo "$v python compileall: FAILED"; head -5 "out/$v/pyc.log"
  fi
done
