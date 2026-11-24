#!/usr/bin/env bash
# Spike S2 method: run `spec`, validate the 3.0.3 document, generate SDKs with
# the generator the SDK repo pins (ADR-0004 there: openapi-generator-cli 7.25.0
# by digest, run under podman, repo mounted at /local).
#
# Usage: ./run.sh [variant]   (variant names an evidence subdirectory; default "as-written")
set -euo pipefail
cd "$(dirname "$0")"

variant="${1:-as-written}"
ev="evidence/$variant"
gen="docker.io/openapitools/openapi-generator-cli@sha256:2ab0a9680222de65dc9d3baf861aa02b99e1b80c211d8221ebf3ae8f8a102524" # v7.25.0 index
out="out/$variant"

rm -rf "$out" "$ev"
mkdir -p "$out" "$ev"

go run ./cmd/spec "$ev/spec" "$variant" > "$ev/spec.log" 2>&1

run_gen() { podman run --rm -v "$PWD:/local:Z" "$gen" "$@"; }

run_gen validate --recommend -i "/local/$ev/spec/openapi-3.0.yaml" > "$ev/validate.log" 2>&1 || echo "validate exit $?" >> "$ev/validate.log"

for g in go typescript-fetch typescript-angular java python; do
  args=(generate -g "$g" -i "/local/$ev/spec/openapi-3.0.yaml" -o "/local/$out/$g")
  case "$g" in
    go) args+=(--git-user-id spike --git-repo-id "vulnfeed-go-$variant" --additional-properties=packageName=vulnfeed) ;;
    java) args+=(--library native) ;; # the SDK repo requires the JDK HTTP client
    python) args+=(--additional-properties=packageName=vulnfeed) ;;
  esac
  if run_gen "${args[@]}" > "$ev/generate-$g.log" 2>&1; then
    echo "$g: generate exit 0" >> "$ev/summary.txt"
  else
    echo "$g: generate exit $?" >> "$ev/summary.txt"
  fi
  grep -c '\[main\] WARN' "$ev/generate-$g.log" | sed "s/^/$g: WARN lines: /" >> "$ev/summary.txt" || true
done

# Go again with the generator's spec-compliant additionalProperties handling
# (a consumer-side option; recorded as evidence only).
if run_gen generate -g go -i "/local/$ev/spec/openapi-3.0.yaml" -o "/local/$out/go-compliant" \
  --git-user-id spike --git-repo-id "vulnfeed-go-$variant-compliant" \
  --additional-properties=packageName=vulnfeed,disallowAdditionalPropertiesIfNotPresent=false \
  > "$ev/generate-go-compliant.log" 2>&1; then
  echo "go-compliant: generate exit 0" >> "$ev/summary.txt"
else
  echo "go-compliant: generate exit $?" >> "$ev/summary.txt"
fi

# Model names each generator produced, for the readability check.
{
  echo "## go";               ls "$out/go" | grep '^model_' || true
  echo "## typescript-fetch"; ls "$out/typescript-fetch/models" 2>/dev/null || true
  echo "## typescript-angular"; ls "$out/typescript-angular/model" 2>/dev/null || true
  echo "## java";             ls "$out/java/src/main/java/org/openapitools/client/model" 2>/dev/null || true
  echo "## python";           ls "$out/python/vulnfeed/models" 2>/dev/null || true
} > "$ev/model-files.txt"

cat "$ev/summary.txt"
