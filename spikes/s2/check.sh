#!/usr/bin/env bash
# After ./run.sh <variant> for each variant: build every generated Go SDK and
# run sdkcheck/walk_test.go.tmpl against it (cursor walk on the spike server,
# then an additive response field). Writes evidence/go-sdkcheck.log.
set -euo pipefail
cd "$(dirname "$0")"

mod=out/sdkcheck
rm -rf "$mod"
mkdir -p "$mod"
cat > "$mod/go.mod" <<EOF
module vulnfeed.spike/s2/sdkcheck

go 1.27

require vulnfeed.spike/s2 v0.0.0

replace vulnfeed.spike/s2 => ../..
EOF

for dir in out/*/go out/*/go-compliant; do
  [ -d "$dir" ] || continue
  variant=$(basename "$(dirname "$dir")")
  kind=$(basename "$dir")
  module=$(head -1 "$dir/go.mod" | awk '{print $2}')
  pkg=$(echo "${variant}_${kind}" | tr -- '-' '_')
  case "$variant" in as-written) v=as-written ;; *) v=$variant ;; esac
  mkdir -p "$mod/$pkg"
  sed -e "s|__PKG__|$pkg|" -e "s|__MODULE__|$module|" -e "s|__VARIANT__|$v|" \
    sdkcheck/walk_test.go.tmpl > "$mod/$pkg/walk_test.go"
  (cd "$mod" && go mod edit -require "$module@v0.0.0" -replace "$module=../../$dir")
done

(cd "$mod" && go mod tidy && go vet ./... && go test -count=1 -v ./... ) > evidence/go-sdkcheck.log 2>&1 || true
grep -E '^(=== RUN|--- |ok|FAIL|PASS)|walk_test.go:[0-9]+:' evidence/go-sdkcheck.log
