#!/usr/bin/env bash
set -euo pipefail

REGISTRY="localhost"
OWNER="${GITHUB_REPOSITORY_OWNER:-d-bryan}"
REPO_URL="https://github.com/${OWNER}/vulnfeed"
PLATFORMS="linux/amd64,linux/arm64"
CONTAINERFILE="${CONTAINERFILE:-Dockerfile}"

# Tuple format: "<stage-target>:<image-name>:<build-context>"
MATRIX=(
  "serve:vulnfeed:."
  "ingest:vulnfeed-ingest:."
  "data:vulnfeed-data:./data"
)

# Resolve semver tag from first argument or exact git tag on HEAD. The
# monorepo's server tags are server/vX.Y.Z (the older ones are vX.Y.Z); the
# server/ prefix is dropped, and --match leaves out the sdk/, web/ and charts/
# tags a bare `git describe` would also take.
RAW_TAG="${1:-$(git describe --tags --exact-match --match 'server/v[0-9]*' --match 'v[0-9]*' 2>/dev/null || true)}"
RAW_TAG="${RAW_TAG#server/}"
TARGET_FILTER="${2:-}"

if [[ -z "$RAW_TAG" || ! "$RAW_TAG" =~ ^v([0-9]+)\.([0-9]+)\.([0-9]+)(-[0-9A-Za-z.-]+)?$ ]]; then
  echo "Usage: $0 <[server/]vX.Y.Z> [serve|ingest|data]" >&2
  echo "Error: Pass a valid semver tag (e.g., server/v0.1.0 or v0.1.0) or check out a tagged commit." >&2
  exit 1
fi

# Release images: the binary inside reports exactly this X.Y.Z (the Dockerfile
# feeds the VERSION build argument into -ldflags -X) and the OCI label says the
# same. A pre-release (X.Y.Z-rc.1) keeps its suffix. Build metadata (+...) is
# refused above: the version is also the image tag, and a tag cannot hold a +.
VERSION="${RAW_TAG#v}"
MINOR_VERSION="${BASH_REMATCH[1]}.${BASH_REMATCH[2]}"
REVISION="$(git rev-parse HEAD)"
CREATED="$(date -u +"%Y-%m-%dT%H:%M:%SZ")"

# Authenticate to GHCR via GITHUB_TOKEN or active GitHub CLI session
# GH_USER="${GITHUB_ACTOR:-$OWNER}"
# GH_TOKEN="${GITHUB_TOKEN:-$(gh auth token 2>/dev/null || true)}"
# if [[ -z "$GH_TOKEN" ]]; thenp
#   echo "Error: Export GITHUB_TOKEN (with write:packages scope) or run 'gh auth login' first." >&2
#   exit 1
# fi

# printf '%s' "$GH_TOKEN" | podman login "$REGISTRY" --username "$GH_USER" --password-stdin

matched=0
for entry in "${MATRIX[@]}"; do
  IFS=':' read -r target image context <<< "$entry"

  if [[ -n "$TARGET_FILTER" && "$target" != "$TARGET_FILTER" ]]; then
    continue
  fi
  matched=1

  if [[ "$target" == "data" && ! -f "${context}/SHA256SUMS" ]]; then
    echo "Error: ${context}/SHA256SUMS is missing. Normalize feeds and generate SHA256SUMS before building data." >&2
    exit 1
  fi

  image_repo="${REGISTRY}/${image}"
  version_ref="${image_repo}:${VERSION}"
  minor_ref="${image_repo}:${MINOR_VERSION}"

  echo "==> Building ${image} (target=${target}, context=${context}) for ${PLATFORMS} [${VERSION}, ${MINOR_VERSION}]"

  # Clear any stale local manifest list so Podman does not append duplicate digests
#   podman manifest rm "$version_ref" 2>/dev/null || true

  podman build \
    --jobs=2 \
    --file="$CONTAINERFILE" \
    --platform="$PLATFORMS" \
    --target="$target" \
    --manifest="$version_ref" \
    --build-arg "CREATED=${CREATED}" \
    --build-arg "REVISION=${REVISION}" \
    --build-arg "URL=${REPO_URL}" \
    --build-arg "VERSION=${VERSION}" \
    "$context"

  echo "==> Finished ${version_ref} and ${minor_ref}"
#   podman manifest push --all "$version_ref" "docker://${version_ref}"
#   podman manifest push --all "$version_ref" "docker://${minor_ref}"
done

if [[ "$matched" -eq 0 ]]; then
  echo "Error: Unknown target '${TARGET_FILTER}'. Expected one of: serve, ingest, data." >&2
  exit 1
fi