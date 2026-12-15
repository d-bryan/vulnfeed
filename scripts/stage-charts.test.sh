#!/usr/bin/env bash
# Tests for scripts/stage-charts.sh: both charts are packaged from a copy at
# the version in VERSION, with the three image references rewritten to the
# digests of --digests FILE, and the working tree is never touched. Which Helm
# runs is tested too: HELM, then the pin of deploy/mise.toml through mise, and
# a Helm on PATH only where mise is absent. Needs that pinned Helm installed
# (mise install -C deploy helm), or a helm on PATH when mise is not there.
# bash 3.2 compatible.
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

# Which Helm packages the charts. The runner images ship their own, so a helm
# on PATH must lose to the pin of deploy/mise.toml whenever mise exists. The
# stubs: a helm that records its use and fails, and a mise that records its
# arguments one per line and runs the real Helm in place of "helm".
if command -v mise >/dev/null 2>&1; then
	real_helm=$(mise which -C "$root/deploy" helm 2>/dev/null || true)
else
	real_helm=
fi
[ -n "$real_helm" ] || real_helm=$(command -v helm || true)
if [ -z "$real_helm" ]; then
	bad "no Helm to test the choice of Helm with (mise install -C deploy helm)"
else
	stubs=$tmp/stubs
	mkdir -p "$stubs"
	cat >"$stubs/helm" <<'EOF'
#!/bin/sh
echo used >>"$FAKE_HELM_LOG"
exit 1
EOF
	cat >"$stubs/mise" <<'EOF'
#!/bin/sh
printf '%s\n' "$@" >>"$MISE_LOG"
dir=$3
while [ "$1" != -- ]; do shift; done
shift 2
cd "$dir" || exit 1
exec "$REAL_HELM" "$@"
EOF
	chmod +x "$stubs/helm" "$stubs/mise"
	export REAL_HELM=$real_helm FAKE_HELM_LOG=$tmp/fake-helm.log MISE_LOG=$tmp/mise.log

	: >"$FAKE_HELM_LOG"
	: >"$MISE_LOG"
	if PATH="$stubs:$PATH" bash "$script" "$tmp/pinned" >"$tmp/log" 2>&1 && [ ! -s "$FAKE_HELM_LOG" ] &&
		[ "$(head -5 "$MISE_LOG")" = "$(printf 'exec\n-C\n%s\n--\nhelm' "$root/deploy")" ]; then
		ok "with mise installed, deploy's pinned Helm runs and a helm on PATH is not used"
	else
		bad "with mise installed, the pinned Helm must run through mise exec -C deploy and a helm on PATH must not"
		sed 's/^/     /' "$tmp/log"
		sed 's/^/     mise: /' "$MISE_LOG"
	fi

	: >"$FAKE_HELM_LOG"
	: >"$MISE_LOG"
	if HELM=$real_helm PATH="$stubs:$PATH" bash "$script" "$tmp/override" >"$tmp/log" 2>&1 && [ ! -s "$FAKE_HELM_LOG" ] && [ ! -s "$MISE_LOG" ]; then
		ok "HELM overrides both mise and a helm on PATH"
	else
		bad "HELM must win over mise and over a helm on PATH"
		sed 's/^/     /' "$tmp/log"
	fi

	# The packages are read back. This Helm packages the repository's charts, in
	# which no image has a digest, instead of the rewritten copy.
	cat >"$stubs/wrong-helm" <<'EOF'
#!/bin/sh
shift 3
exec "$REAL_HELM" package "$CHARTS/vulnfeed" "$CHARTS/vulnfeed-client" "$@"
EOF
	chmod +x "$stubs/wrong-helm"
	if CHARTS=$root/deploy/charts HELM=$stubs/wrong-helm bash "$script" --digests "$tmp/digests.txt" "$tmp/unpinned" >"$tmp/log" 2>&1; then
		bad "a package without the digest: exit 0, want a failure"
	elif ! grep -qF "ghcr.io/d-bryan/vulnfeed:$version@$d_serve" "$tmp/log"; then
		bad "a package without the digest: the message does not name the reference it wants"
		sed 's/^/     /' "$tmp/log"
	elif ls "$tmp/unpinned"/*.tgz >/dev/null 2>&1; then
		bad "a package without the digest: a .tgz was left"
	else
		ok "a package that does not name its image by the digest fails, with no .tgz left"
	fi

	# mise exec -C deploy runs Helm in deploy/, so a relative OUTDIR must still
	# land where the caller's directory says, not under deploy/.
	mkdir -p "$tmp/cwd"
	: >"$MISE_LOG"
	if (cd "$tmp/cwd" && PATH="$stubs:$PATH" bash "$script" relative-out) >"$tmp/log" 2>&1 &&
		[ -f "$tmp/cwd/relative-out/vulnfeed-$version.tgz" ] && [ -f "$tmp/cwd/relative-out/vulnfeed-client-$version.tgz" ]; then
		ok "a relative OUTDIR is relative to the caller's directory"
	else
		bad "a relative OUTDIR is resolved from another directory"
		sed 's/^/     /' "$tmp/log"
	fi

	# A path with a space reaches helm and mise as one argument.
	spaced="$tmp/with space"
	mkdir -p "$spaced/scripts" "$spaced/deploy"
	cp "$script" "$spaced/scripts/"
	cp "$root/VERSION" "$spaced/"
	cp -R "$root/deploy/charts" "$spaced/deploy/charts"
	: >"$MISE_LOG"
	if PATH="$stubs:$PATH" bash "$spaced/scripts/stage-charts.sh" "$tmp/spaced-out" >"$tmp/log" 2>&1 && grep -qxF "$spaced/deploy" "$MISE_LOG"; then
		ok "a repository path with a space works"
	else
		bad "a repository path with a space fails"
		sed 's/^/     /' "$tmp/log"
	fi
fi

exit $fail
