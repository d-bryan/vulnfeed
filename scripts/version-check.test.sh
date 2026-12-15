#!/usr/bin/env bash
# Tests for scripts/version-check.sh on a copy of the files it reads, brought
# to a new version by set-version.sh in a throwaway repository. bash 3.2
# compatible.
set -u
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/.." && pwd)
# shellcheck source=version-files.sh
. "$here/version-files.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0
# No file-system monitor daemon for a repository that is deleted at the end.
export GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.fsmonitor GIT_CONFIG_VALUE_0=false

old=$(version_read) || {
	echo "FAIL the repository's VERSION is not X.Y.Z"
	exit 1
}
new="${old%%.*}.$(($(echo "$old" | cut -d. -f2) + 1)).0"

repo="$tmp/repo"
mkdir -p "$repo/scripts"
for f in version-files.sh set-version.sh version-check.sh changelog-section.sh; do
	cp "$here/$f" "$repo/scripts/$f"
done
for f in $version_files; do
	mkdir -p "$repo/$(dirname "$f")" "$tmp/orig/$(dirname "$f")"
	cp "$root/$f" "$repo/$f"
	cp "$root/$f" "$tmp/orig/$f"
done
git init -q -b master "$repo"
git -C "$repo" add -A
git -C "$repo" -c user.name=test -c user.email=test@example.com -c commit.gpgsign=false commit -q -m 'feat: a change (T-1)'
(cd "$repo" && SET_VERSION_SKIP_GENERATE=1 scripts/set-version.sh "$new" >/dev/null) || {
	echo "FAIL set-version.sh $new on the fixture"
	exit 1
}
mkdir -p "$tmp/good"
for f in $version_files; do
	mkdir -p "$tmp/good/$(dirname "$f")"
	cp "$repo/$f" "$tmp/good/$f"
done

# check_case <description> <expected rc> <expected text in the output or -> <args...>
check_case() {
	local desc=$1 want=$2 msg=$3 out rc
	shift 3
	out=$(cd / && "$repo/scripts/version-check.sh" "$@" 2>&1)
	rc=$?
	if [ "$rc" -ne "$want" ]; then
		echo "FAIL $desc: exit $rc, want $want"
	elif [ "$msg" != - ] && [[ $out != *"$msg"* ]]; then
		echo "FAIL $desc: output lacks '$msg'"
	else
		echo "ok   $desc"
		return
	fi
	printf '%s\n' "$out" | sed 's/^/     /'
	fail=1
}

# put_back <file>: the file as it was at the old version; good <file>: back to
# the new one.
put_back() { cp "$tmp/orig/$1" "$repo/$1"; }
good() { cp "$tmp/good/$1" "$repo/$1"; }

check_case "everything at $new passes" 0 "ok ($new)"
check_case "--tag v$new passes" 0 "tag v$new" --tag "v$new"
check_case "--tag v$new.1 fails" 1 "tag v$new.1 is not v$new" --tag "v$new.1"
check_case "--tag of another version fails" 1 "is not v$new" --tag "v${new%.*}.1"
check_case "--tag without the v fails" 1 "is not v$new" --tag "$new"
check_case "--tag of another series fails" 1 "is not v$new" --tag "sdk/v$new"
check_case "--tag with an empty value is a usage error" 2 usage --tag ""
check_case "an unknown option is a usage error" 2 usage --bogus
check_case "a lone --tag is a usage error" 2 usage --tag

# Each listed file put back to the old version is named.
for f in $version_files; do
	put_back "$f"
	check_case "$f at $old fails and is named" 1 "$f"
	good "$f"
done
check_case "restored: passes again" 0 "ok ($new)"

# Only the file that is wrong is named.
put_back web/package.json
out=$(cd / && "$repo/scripts/version-check.sh" 2>&1)
if [[ $out == *web/package.json* ]] && [[ $out != *deploy/* ]] && [[ $out != *CHANGELOG* ]]; then
	echo "ok   only the wrong file is named"
else
	echo "FAIL only the wrong file is named"
	printf '%s\n' "$out" | sed 's/^/     /'
	fail=1
fi
good web/package.json

# A chart that has only one of the two.
sed -i.bak "s/^appVersion:.*/appVersion: \"$old\"/" "$repo/deploy/charts/vulnfeed/Chart.yaml" && rm "$repo/deploy/charts/vulnfeed/Chart.yaml.bak"
check_case "appVersion alone at the old version fails" 1 "deploy/charts/vulnfeed/Chart.yaml: appVersion"
good deploy/charts/vulnfeed/Chart.yaml

# Images: a digest, another tag, a longer tag.
v=deploy/charts/vulnfeed/values.yaml
sed -E "s#(${version_registry}/vulnfeed:[0-9.]+)\$#\\1@sha256:$(printf '0%.0s' $(seq 1 64))#" "$tmp/good/$v" >"$repo/$v"
check_case "an image with a digest fails" 1 "$v:"
good "$v"
c=deploy/compose/compose.published.yaml
sed -E "s#(${version_registry}/vulnfeed-ingest:)[0-9.]+#\\1${new}1#" "$tmp/good/$c" >"$repo/$c"
check_case "an image tag that only starts like the version fails" 1 "$c:"
good "$c"
sed -E "s#(${version_registry}/vulnfeed-client:)[0-9.]+#\\1$new-rc1#" "$tmp/good/$c" >"$repo/$c"
check_case "an image tag with a suffix fails" 1 "$c:"
good "$c"
# vulnfeed-data has its own version and may keep its digest.
printf '# %s/vulnfeed-data:0.1.3-demo@sha256:%s\n' "$version_registry" "$(printf '0%.0s' $(seq 1 64))" >>"$repo/$c"
check_case "the demo data image is not checked" 0 "ok ($new)"
good "$c"
printf 'image: ghcr.io/other/vulnfeed:0.1.3\n' >>"$repo/$c"
check_case "an image of another owner is not checked" 0 "ok ($new)"
good "$c"

# The changelog: a section with no body, and no section.
cl=CHANGELOG.md
# Everything of the section removed, but its heading.
awk -v v="$new" '$0 ~ "^## " v " - " {print; skip=1; next} skip && /^## / {skip=0} !skip {print}' "$tmp/good/$cl" >"$repo/$cl"
check_case "a changelog section with no body fails" 1 "CHANGELOG.md: the section for $new is empty"
good "$cl"
# Two sections for the version: the second run of an old set-version, or a copy
# of a heading, would leave one that nothing reads.
{
	cat "$tmp/good/$cl"
	printf '\n## %s - 2000-01-01 (copy)\n\n- again\n' "$new"
} >"$repo/$cl"
check_case "two changelog sections for the version fail" 1 "CHANGELOG.md: 2 sections for $new"
good "$cl"
put_back "$cl"
check_case "a changelog without the section fails" 1 "CHANGELOG.md: no section"
good "$cl"

# A listed file that is gone, and a VERSION that is not X.Y.Z.
rm "$repo/sdk/VERSION"
check_case "a missing file is named" 1 "sdk/VERSION does not exist"
good sdk/VERSION
printf 'v%s\n' "$new" >"$repo/VERSION"
check_case "a VERSION that is not X.Y.Z fails" 1 "VERSION does not hold X.Y.Z"
good VERSION

# Run from the repository root and from elsewhere, the result is the same.
out=$(cd "$repo" && scripts/version-check.sh 2>&1)
rc=$?
if [ "$rc" -eq 0 ]; then echo "ok   from the repository root"; else
	echo "FAIL from the repository root: exit $rc"
	fail=1
fi

exit $fail
