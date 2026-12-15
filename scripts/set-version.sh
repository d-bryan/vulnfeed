#!/usr/bin/env bash
# Sets the repository's version everywhere (design section 6, ADR-M009):
#
#   scripts/set-version.sh X.Y.Z        (or: make version VERSION=X.Y.Z)
#
# Writes VERSION, sdk/VERSION, web/package.json, both charts' version and
# appVersion, the tag of the three published images in the files that name them
# (never a digest, never vulnfeed-data or a localhost/ image), and a section
# "## X.Y.Z - <today>" in CHANGELOG.md, drafted from the commit subjects since
# the newest v* tag (Features, Fixes, Other; no merge commits) for the owner to
# edit. Then it regenerates what carries the version: the SDK files and the
# chart READMEs. The list of files is scripts/version-files.sh; version-check.sh
# reads the same list.
#
# Running it again with the same version changes nothing and keeps the owner's
# edits to the changelog section. The new version may equal VERSION, never be
# lower. All input is checked and every new file is built in a temporary
# directory before the first write, so a refusal changes nothing. If something
# fails after the writes began, it says which command restores the tree.
#
# Exit 0 done, 1 an input file is not as expected or a step failed, 2 a usage
# error (the version is not X.Y.Z without leading zeros, or is lower than
# VERSION). Env: SET_VERSION_SKIP_GENERATE=1 leaves out the generators (tests).
# bash 3.2 and BSD tool compatible.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
# shellcheck source=version-files.sh
. "$here/version-files.sh"
cd "$version_root"

usage() {
	echo "usage: set-version.sh X.Y.Z" >&2
	exit 2
}
fail() {
	echo "set-version: $*" >&2
	exit 1
}

[ $# -eq 1 ] || usage
new=$1
version_valid "$new" || {
	echo "set-version: '$new' is not X.Y.Z (three numbers, no v, no leading zeros, no suffix)" >&2
	exit 2
}
current=$(version_read) || fail "VERSION does not hold X.Y.Z"

# older <a> <b>: success when a is lower than b.
older() {
	local a1 a2 a3 b1 b2 b3
	IFS=. read -r a1 a2 a3 <<<"$1"
	IFS=. read -r b1 b2 b3 <<<"$2"
	[ "$a1" -lt "$b1" ] && return 0
	[ "$a1" -gt "$b1" ] && return 1
	[ "$a2" -lt "$b2" ] && return 0
	[ "$a2" -gt "$b2" ] && return 1
	[ "$a3" -lt "$b3" ]
}
if older "$new" "$current"; then
	echo "set-version: $new is lower than VERSION ($current); a version never goes backwards" >&2
	exit 2
fi

# --- check every file before building anything ---------------------------------
for f in $version_files; do
	[ -f "$f" ] || fail "$f does not exist (scripts/version-files.sh lists it)"
done
[ "$(grep -cE '^  "version": "[^"]*",?$' web/package.json)" -eq 1 ] ||
	fail "web/package.json needs exactly one top-level \"version\" line"
for f in $version_charts; do
	[ "$(grep -cE '^version:' "$f")" -eq 1 ] && [ "$(grep -cE '^appVersion:' "$f")" -eq 1 ] ||
		fail "$f needs exactly one version: and one appVersion: line"
done
for f in $version_image_files; do
	grep -qE "$version_image_re" "$f" ||
		fail "$f names none of the images ($version_images) with a tag (scripts/version-files.sh lists it)"
done

section_exists() { grep -qE "^## ${new//./\\.} - [0-9]{4}-[0-9]{2}-[0-9]{2}\$" CHANGELOG.md; }

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
out="$tmp/new"

# edit <file> <sed -E expression...>: the file with the expressions applied,
# into $out. sed writes a temporary file, never the file itself, so every
# edit is built before the first one is written (no sed -i: BSD and GNU differ).
edit() {
	local f=$1
	shift
	mkdir -p "$out/$(dirname "$f")"
	sed -E "$@" "$f" >"$out/$f"
}

printf '%s\n' "$new" >"$tmp/version"
mkdir -p "$out/sdk"
cp "$tmp/version" "$out/VERSION"
cp "$tmp/version" "$out/sdk/VERSION"
edit web/package.json "s/^(  \"version\": \")[^\"]*(\",?)\$/\\1$new\\2/"
for f in $version_charts; do
	# The release-please marker goes with the tool.
	edit "$f" -e "s/^version:.*\$/version: $new/" -e "s/^appVersion:.*\$/appVersion: \"$new\"/"
done
for f in $version_image_files; do
	edit "$f" "s#$version_image_re#\\1$version_registry/\\2:$new#g"
done

# The newest release tag of the one series, v<X.Y.Z>: other series (server/v,
# sdk/go/v) never count. Read from git's refs, so no tag is created or listed
# with the tag command.
last_tag() {
	local t
	while IFS= read -r t; do
		if [[ $t =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
			printf '%s' "$t"
			return 0
		fi
	done < <(git for-each-ref --sort=-v:refname --format='%(refname:short)' 'refs/tags/v*')
}

# draft_section: the new changelog section, to stdout. A feat or fix subject
# loses its type and keeps its scope ("sdk: add x"); any other subject, a
# conventional one included, stays as written.
draft_section() {
	local since range subject line feat="" fixes="" other=""
	local re='^([a-z]+)(\(([^)]*)\))?!?: (.*)$'
	since=$(last_tag)
	range=${since:+$since..}HEAD
	while IFS= read -r subject; do
		if [[ $subject =~ $re ]] && [[ ${BASH_REMATCH[1]} == feat || ${BASH_REMATCH[1]} == fix ]]; then
			line="- ${BASH_REMATCH[3]:+${BASH_REMATCH[3]}: }${BASH_REMATCH[4]}"
			if [ "${BASH_REMATCH[1]}" = feat ]; then feat="$feat$line"$'\n'; else fixes="$fixes$line"$'\n'; fi
		else
			other="$other- $subject"$'\n'
		fi
	done < <(git log --no-merges --format=%s "$range")
	printf '## %s - %s\n' "$new" "$(date +%Y-%m-%d)"
	[ -z "$feat" ] || printf '\n### Features\n\n%s' "$feat"
	[ -z "$fixes" ] || printf '\n### Fixes\n\n%s' "$fixes"
	[ -z "$other" ] || printf '\n### Other\n\n%s' "$other"
	printf '\n'
}

if section_exists; then
	cp CHANGELOG.md "$out/CHANGELOG.md"
else
	git rev-parse --git-dir >/dev/null 2>&1 || fail "CHANGELOG.md has no section for $new and this is not a git repository to draft it from"
	draft_section >"$tmp/section"
	first=$(grep -n -m1 '^## ' CHANGELOG.md | cut -d: -f1 || true)
	{
		if [ -n "$first" ]; then
			head -n $((first - 1)) CHANGELOG.md
			cat "$tmp/section"
			tail -n +"$first" CHANGELOG.md
		else
			cat CHANGELOG.md
			printf '\n'
			cat "$tmp/section"
		fi
	} >"$out/CHANGELOG.md"
fi

# --- write ------------------------------------------------------------------------
written=""
started=0
restore_hint() {
	local rc=$?
	if [ "$rc" -ne 0 ] && [ "$started" -eq 1 ]; then
		echo "set-version: failed after the files were changed. To restore the tree, run in $version_root:" >&2
		echo "  git restore --staged --worktree -- $written sdk deploy/charts" >&2
		echo "  git status --short    # and delete any new file the generators left" >&2
	fi
	rm -rf "$tmp"
}
trap restore_hint EXIT

started=1
for f in $version_files; do
	if ! cmp -s "$out/$f" "$f"; then
		cp "$out/$f" "$f"
		written="${written:+$written }$f"
	fi
done

if [ -z "${SET_VERSION_SKIP_GENERATE:-}" ]; then
	# The SDK carries the version in about twenty generated files, the charts'
	# READMEs in their generated tables. Their own generators write them, and
	# their own drift checks judge them.
	make -C sdk spec-intake generate docs compat
	make -C deploy docs
fi
echo "set-version: $new"
