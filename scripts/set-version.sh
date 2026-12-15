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

# Whether CHANGELOG.md has a section for the version is the question of
# changelog-section.sh (one heading rule), whatever the owner did to the heading.
section_exists() { [ "$(CHANGELOG_FILE="$version_root/CHANGELOG.md" "$here/changelog-section.sh" --count "$new")" -gt 0 ]; }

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
# Before the first write: what the owner had changed already, and a copy of
# every file this script overwrites, so a failed run can be undone without
# losing the owner's own uncommitted work.
status() { git status --porcelain --untracked-files=all 2>/dev/null || true; }
before_status=$(status)
backup=$(mktemp -d "${TMPDIR:-/tmp}/set-version-backup.XXXXXX")
written=""
started=0

# in_list <word> <list>: the word is one of the space separated words.
in_list() { case " $2 " in *" $1 "*) return 0 ;; *) return 1 ;; esac; }

# restore_hint: on a failure after the first write, print commands that undo
# what this run did and nothing else. Three kinds of file:
#   - the files this script wrote: their content from before is in $backup,
#     so cp puts back exactly that, the owner's uncommitted edits included;
#   - files a generator changed that had no uncommitted change before the run
#     (git status did not list them): git restore is exact for them;
#   - files that already had uncommitted changes: a generator may have changed
#     them too, and nothing can tell its change from the owner's, so they are
#     only listed.
restore_hint() {
	local rc=$? after line path tracked="" fresh="" dirty=""
	if [ "$rc" -ne 0 ] && [ "$started" -eq 1 ]; then
		after=$(status)
		while IFS= read -r line; do
			[ -n "$line" ] || continue
			path=${line:3}
			if grep -qxF -- "$line" <<<"$before_status"; then
				case $path in sdk/* | deploy/charts/*) dirty="$dirty  $path"$'\n' ;; esac
			elif in_list "$path" "$written" || [[ $version_root/$path == "$backup"/* ]]; then
				continue
			elif [ "${line:0:2}" = '??' ]; then
				fresh="${fresh:+$fresh }$path"
			else
				tracked="${tracked:+$tracked }$path"
			fi
		done <<<"$after"
		{
			echo "set-version: failed after files were changed. Run these in $version_root to undo this run:"
			[ -z "$written" ] || {
				echo "Files the script wrote; their content from before the run is in $backup, uncommitted edits included:"
				echo "  cp -R '$backup'/. ."
			}
			[ -z "$tracked" ] || {
				echo "Files a generator changed, with no uncommitted change before this run (git restore discards every uncommitted change in them):"
				echo "  git restore -- $tracked"
			}
			[ -z "$fresh" ] || {
				echo "New files a generator left (rm deletes them):"
				echo "  rm -- $fresh"
			}
			[ -z "$dirty" ] || {
				echo "Files that already had uncommitted changes before this run are in none of the commands above. A generator may have changed them too; compare with git diff:"
				printf '%s' "$dirty"
			}
		} >&2
		rm -rf "$tmp"
		return
	fi
	rm -rf "$tmp" "$backup"
}
trap restore_hint EXIT

started=1
for f in $version_files; do
	if ! cmp -s "$out/$f" "$f"; then
		mkdir -p "$backup/$(dirname "$f")"
		cp -p "$f" "$backup/$f"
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
