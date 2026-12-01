#!/usr/bin/env bash
# Install the pinned helm-unittest plugin into $HELM_DATA_HOME/plugins.
#
# The Makefile points HELM_DATA_HOME at a git-ignored directory in the repo, so
# the user's own Helm plugins are never read or changed. (Helm 4.3.2's
# `plugin install` ignores HELM_PLUGINS and writes under HELM_DATA_HOME, so
# HELM_DATA_HOME is the variable that isolates it.)
#
# The release tarball is checked against a pinned SHA-256 before it is
# installed. That hash is the one in the release's signed provenance file
# (unittest-<version>.tgz.prov, checked with the project's public key), so
# Helm's own signature check is skipped with --verify=false.
#
# Env: HELM_DATA_HOME, HELM_UNITTEST_VERSION, HELM_UNITTEST_SHA256 (all
# required; the Makefile sets them).
set -euo pipefail

: "${HELM_DATA_HOME:?HELM_DATA_HOME must be set (run through make tools)}"
: "${HELM_UNITTEST_VERSION:?HELM_UNITTEST_VERSION must be set}"
: "${HELM_UNITTEST_SHA256:?HELM_UNITTEST_SHA256 must be set}"

installed=$(helm plugin list 2>/dev/null | awk '$1 == "unittest" { print $2 }')
if [ "$installed" = "$HELM_UNITTEST_VERSION" ]; then
	echo "helm-unittest $HELM_UNITTEST_VERSION already installed"
	exit 0
fi
if [ -n "$installed" ]; then
	echo "replacing helm-unittest $installed with $HELM_UNITTEST_VERSION"
	helm plugin uninstall unittest
fi

sha256() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | awk '{ print $1 }'
	else
		shasum -a 256 "$1" | awk '{ print $1 }'
	fi
}

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
tgz="$tmp/unittest-$HELM_UNITTEST_VERSION.tgz"
url="https://github.com/helm-unittest/helm-unittest/releases/download/v$HELM_UNITTEST_VERSION/unittest-$HELM_UNITTEST_VERSION.tgz"

curl -fsSL --retry 3 -o "$tgz" "$url"
got=$(sha256 "$tgz")
if [ "$got" != "$HELM_UNITTEST_SHA256" ]; then
	echo "helm-unittest $HELM_UNITTEST_VERSION: sha256 $got does not match the pinned $HELM_UNITTEST_SHA256" >&2
	exit 1
fi

mkdir -p "$HELM_DATA_HOME"
helm plugin install "$tgz" --verify=false >/dev/null
echo "installed helm-unittest $HELM_UNITTEST_VERSION"
