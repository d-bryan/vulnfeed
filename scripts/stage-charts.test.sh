#!/usr/bin/env bash
# Tests for scripts/stage-charts.sh: both charts are packaged from a copy at
# the version in VERSION, with the three image references rewritten to the
# digests of --digests FILE, and the working tree is never touched. Needs the
# Helm the deploy component pins (on PATH, or through mise). bash 3.2
# compatible.
set -u
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/.." && pwd)
script="$here/stage-charts.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0

version=$(tr -d '[:space:]' <"$root/VERSION")
d_serve=sha256:1111111111111111111111111111111111111111111111111111111111111111
d_ingest=sha256:2222222222222222222222222222222222222222222222222222222222222222
d_client=sha256:3333333333333333333333333333333333333333333333333333333333333333

printf 'vulnfeed %s\nvulnfeed-ingest %s\nvulnfeed-client %s\n' "$d_serve" "$d_ingest" "$d_client" >"$tmp/digests.txt"
printf 'vulnfeed %s\nvulnfeed-client %s\n' "$d_serve" "$d_client" >"$tmp/missing-ingest.txt"
printf 'vulnfeed %s\nvulnfeed-ingest sha256:abc\nvulnfeed-client %s\n' "$d_serve" "$d_client" >"$tmp/short-digest.txt"
printf 'vulnfeed %s\nvulnfeed-ingest %s\nvulnfeed-client %s\nvulnfeed-data %s\n' "$d_serve" "$d_ingest" "$d_client" "$d_serve" >"$tmp/extra-image.txt"

ok() { echo "ok   $1"; }
bad() {
	echo "FAIL $1"
	fail=1
}

# The files a run must leave alone, by content.
tree_state() { (cd "$root" && git status --porcelain -- deploy && git diff -- deploy | shasum -a 256); }

# values_of <outdir> <chart>: values.yaml of the packaged chart.
values_of() { tar -xzOf "$1/$2-$version.tgz" "$2/values.yaml"; }

before=$(tree_state)

out=$tmp/with-digests
bash "$script" --digests "$tmp/digests.txt" "$out" >"$tmp/log" 2>&1
rc=$?
if [ "$rc" -ne 0 ]; then
	bad "with a full digest file: exit $rc"
	sed 's/^/     /' "$tmp/log"
else
	if values_of "$out" vulnfeed | grep -qE "^ +image: ghcr\.io/d-bryan/vulnfeed:$version@$d_serve\$"; then
		ok "the server chart's values.yaml names vulnfeed:$version at its digest"
	else
		bad "the server chart's values.yaml lacks vulnfeed:$version@$d_serve"
	fi
	if values_of "$out" vulnfeed-client | grep -qE "^image: ghcr\.io/d-bryan/vulnfeed-client:$version@$d_client\$"; then
		ok "the client chart's values.yaml names vulnfeed-client:$version at its digest"
	else
		bad "the client chart's values.yaml lacks vulnfeed-client:$version@$d_client"
	fi
	if values_of "$out" vulnfeed | grep -qE "ghcr\.io/d-bryan/vulnfeed-data:[^ ]*@sha256:[0-9a-f]{64}\$"; then
		ok "the demo data image reference is left alone"
	else
		bad "the demo data image reference changed"
	fi
	if values_of "$out" vulnfeed | grep -q "busybox:.*@sha256:"; then
		ok "third-party references are left alone"
	else
		bad "a third-party reference changed"
	fi
	for c in vulnfeed vulnfeed-client; do
		chart=$(tar -xzOf "$out/$c-$version.tgz" "$c/Chart.yaml")
		if grep -qE "^version: $version\$" <<<"$chart" && grep -qE "^appVersion: \"?$version\"?\$" <<<"$chart"; then
			ok "$c: Chart.yaml version and appVersion are $version"
		else
			bad "$c: Chart.yaml does not carry $version"
		fi
	done
fi
if [ "$(tree_state)" = "$before" ]; then
	ok "the working tree is unchanged"
else
	bad "the working tree changed"
fi

# Without --digests the references are what the repository has.
out=$tmp/plain
bash "$script" "$out" >"$tmp/log" 2>&1
rc=$?
if [ "$rc" -ne 0 ]; then
	bad "without --digests: exit $rc"
	sed 's/^/     /' "$tmp/log"
else
	same=1
	for c in vulnfeed vulnfeed-client; do
		packaged=$(values_of "$out" "$c" | grep -E '^ *image: ghcr\.io/d-bryan/vulnfeed(-client)?:')
		committed=$(grep -E '^ *image: ghcr\.io/d-bryan/vulnfeed(-client)?:' "$root/deploy/charts/$c/values.yaml")
		[ "$packaged" = "$committed" ] || same=0
	done
	if [ "$same" -eq 1 ]; then
		ok "without --digests the image references are unchanged"
	else
		bad "without --digests an image reference changed"
	fi
fi

# expect_refusal <description> <message fragment> <script args...>
expect_refusal() {
	local desc=$1 frag=$2 out
	shift 2
	out=$tmp/refused-$RANDOM
	if bash "$script" "$@" "$out" >"$tmp/log" 2>&1; then
		bad "$desc: exit 0, want a refusal"
	elif ! grep -qF -- "$frag" "$tmp/log"; then
		bad "$desc: the message lacks '$frag'"
		sed 's/^/     /' "$tmp/log"
	elif ls "$out"/*.tgz >/dev/null 2>&1; then
		bad "$desc: a .tgz was written"
	else
		ok "$desc"
	fi
}

expect_refusal "an image missing from the file: exit 1, named, no .tgz" "vulnfeed-ingest" --digests "$tmp/missing-ingest.txt"
expect_refusal "a malformed digest is refused" "vulnfeed-ingest" --digests "$tmp/short-digest.txt"
expect_refusal "an image that is not one of the three is refused" "vulnfeed-data" --digests "$tmp/extra-image.txt"
expect_refusal "a digest file that does not exist is refused" "none.txt" --digests "$tmp/none.txt"

# A reference that is expected in a values.yaml and is not there must fail:
# a chart can never ship with an unreplaced reference.
fake=$tmp/fake-root
mkdir -p "$fake/scripts" "$fake/deploy"
cp "$script" "$fake/scripts/"
cp "$root/VERSION" "$fake/"
cp -R "$root/deploy/charts" "$fake/deploy/charts"
sed -i.bak 's|ghcr.io/d-bryan/vulnfeed-client:|ghcr.io/example/vulnfeed-client:|' "$fake/deploy/charts/vulnfeed-client/values.yaml"
rm -f "$fake/deploy/charts/vulnfeed-client/values.yaml.bak"
if bash "$fake/scripts/stage-charts.sh" --digests "$tmp/digests.txt" "$tmp/fake-out" >"$tmp/log" 2>&1; then
	bad "an expected reference is not in values.yaml: exit 0, want a failure"
elif ! grep -qF "vulnfeed-client" "$tmp/log"; then
	bad "an expected reference is not in values.yaml: the message does not name it"
	sed 's/^/     /' "$tmp/log"
elif ls "$tmp/fake-out"/*.tgz >/dev/null 2>&1; then
	bad "an expected reference is not in values.yaml: a .tgz was written"
else
	ok "an expected reference that is not in values.yaml fails, with no .tgz"
fi

exit $fail
