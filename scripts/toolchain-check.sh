#!/usr/bin/env bash
# toolchain-check.sh [repo-root]
# Fail when the same tool is pinned to different versions anywhere in the
# monorepo (MR-ROOT-021, 07-peer-dependencies C15). Component pins stay where
# they are, because sdktool repocheck and the deploy Makefile read them; this
# check keeps the copies equal. Sources:
#   - the [tools] table of the root and each component mise.toml and
#     mise.<env>.toml (mise.local.toml and mise.*.local.toml are personal and
#     skipped)
#   - sdk/tools/versions.env (GO/NODE/PNPM/JDK/MAVEN/PYTHON/MISE_VERSION)
#   - server/go.mod's toolchain line
#   - server/Dockerfile's golang:<version>-... base image
#   - web/Dockerfile's node:<version>-... build image (a major-only tag is
#     compared with the major of the node pins)
#   - "packageManager": "pnpm@<version>" in the root and component package.json
#   - .github/workflows: every MISE_VERSION: literal and every literal
#     version: on a jdx/mise-action step (mise itself), and every literal
#     node-version:. A mise-action step without version: installs whatever
#     mise is newest, so it fails, as does ${{ env.MISE_VERSION }} unless the
#     step, its job or the workflow env: sets MISE_VERSION, or an earlier step
#     of the same job loads it from sdk/tools/versions.env into GITHUB_ENV.
# bash 3.2 compatible (no associative arrays).
set -euo pipefail

root=${1:-$(git rev-parse --show-toplevel)}
cd "$root" || exit 2

pins=$(mktemp)
bad=$(mktemp)
trap 'rm -f "$pins" "$bad"' EXIT

# add <tool> <version> <source>
add() {
	printf '%s\t%s\t%s\n' "$1" "$2" "$3" >>"$pins"
}

# mise config files, at the root and one level down.
for f in mise.toml mise.*.toml */mise.toml */mise.*.toml; do
	[ -f "$f" ] || continue
	case $f in
	*.local.toml) continue ;;
	esac
	awk -v src="$f" '
		{
			line = $0
			sub(/#.*/, "", line)
			gsub(/^[ \t]+|[ \t]+$/, "", line)
		}
		line ~ /^\[/ { intools = (line == "[tools]"); next }
		intools && line ~ /=/ {
			k = line; sub(/[ \t]*=.*/, "", k); gsub(/"/, "", k)
			v = line; sub(/^[^=]*=[ \t]*/, "", v); gsub(/"/, "", v)
			if (k != "" && v != "") printf "%s\t%s\t%s\n", k, v, src
		}
	' "$f" >>"$pins"
done

# The SDK's pinned versions (its repocheck keeps them equal to sdk/mise.toml).
if [ -f sdk/tools/versions.env ]; then
	awk -F= -v src=sdk/tools/versions.env '
		BEGIN {
			tool["GO_VERSION"] = "go"; tool["NODE_VERSION"] = "node"
			tool["PNPM_VERSION"] = "pnpm"; tool["JDK_VERSION"] = "java"
			tool["MAVEN_VERSION"] = "maven"; tool["PYTHON_VERSION"] = "python"
			tool["MISE_VERSION"] = "mise"
		}
		($1 in tool) && $2 != "" { printf "%s\t%s\t%s\n", tool[$1], $2, src }
	' sdk/tools/versions.env >>"$pins"
fi

if [ -f server/go.mod ]; then
	v=$(sed -n 's/^toolchain go//p' server/go.mod)
	[ -z "$v" ] || add go "$v" "server/go.mod (toolchain)"
fi

if [ -f server/Dockerfile ]; then
	sed -n -E 's/^FROM .*[/:]golang:([0-9][0-9.]*)-.*/\1/p' server/Dockerfile | while IFS= read -r v; do
		add go "$v" "server/Dockerfile (golang image)"
	done
fi

# web/Dockerfile's node build image. A full version is a pin like any other;
# the usual major-only tag (node:24-alpine) is compared with the major of the
# node pins below, so a Dependabot major bump of the image alone fails here.
node_image_majors=
if [ -f web/Dockerfile ]; then
	while IFS= read -r v; do
		case $v in
		'') ;;
		*.*) add node "$v" "web/Dockerfile (node image)" ;;
		*) node_image_majors="$node_image_majors $v" ;;
		esac
	done <<IMAGES
$(sed -n -E 's/^FROM .*[/:]node:([0-9][0-9.]*)[^0-9.].*/\1/p' web/Dockerfile)
IMAGES
fi

for f in package.json */package.json; do
	[ -f "$f" ] || continue
	v=$(sed -n -E 's/.*"packageManager"[[:space:]]*:[[:space:]]*"pnpm@([^"+]+).*/\1/p' "$f")
	[ -z "$v" ] || add pnpm "$v" "$f (packageManager)"
done

# Workflows install mise and node outside mise.toml. One awk run per file
# prints "pin<TAB>tool<TAB>version<TAB>source" and "bad<TAB>message" lines.
# A step starts at a "- " line and ends at the next line indented no deeper
# than its dash.
for f in .github/workflows/*.yml .github/workflows/*.yaml; do
	[ -f "$f" ] || continue
	awk -v src="$f" -v q="'" '
		function val(s) {
			sub(/^[^:]*:[ \t]*/, "", s)
			if (s !~ /^\$\{\{/) sub(/[ \t]+#.*/, "", s)
			gsub("^[\"" q "]|[\"" q "]$", "", s)
			return s
		}
		function endstep() {
			if (mise) {
				if (ver == "") printf "bad\t%s:%d: jdx/mise-action step without version:\n", src, start
				else if (ver ~ /^\$\{\{[ \t]*env\.MISE_VERSION[ \t]*\}\}$/) {
					# Set in this step, in an earlier step of this job (GITHUB_ENV
					# applies to later steps only), or in the job or workflow env:,
					# which may come after the steps and are settled in endjob.
					if (!slit && !jload) pending = pending " " start
				}
				else if (ver ~ /^\$\{\{/) printf "bad\t%s:%d: jdx/mise-action version: must be a literal or ${{ env.MISE_VERSION }}, not %s\n", src, start, ver
				else printf "pin\tmise\t%s\t%s:%d (mise-action version)\n", ver, src, start
			}
			instep = 0; mise = 0; ver = ""; slit = 0
		}
		function endjob() {
			if (!jlit) unresolved = unresolved pending
			pending = ""; jlit = 0; jload = 0
		}
		/^[ \t]*(#|$)/ { next }
		{
			match($0, /^ */); ind = RLENGTH
			body = substr($0, ind + 1)
			if (instep && ind <= dash) endstep()
			if (ind == 0) {
				if (injobs) endjob()
				injobs = (body ~ /^jobs:/); jobind = -1
			} else if (injobs) {
				if (jobind < 0) jobind = ind
				if (ind == jobind) endjob()
			}
			if (body ~ /^- /) {
				if (!instep) { instep = 1; dash = ind; start = NR }
				body = substr(body, 3); sub(/^[ \t]+/, "", body)
			}
			if (injobs && index($0, "versions.env") && index($0, "GITHUB_ENV")) jload = 1
		}
		instep && body ~ ("^uses:[ \t]*[\"" q "]?jdx/mise-action@") { mise = 1 }
		instep && body ~ /^version:/ { ver = val(body) }
		body ~ /^MISE_VERSION:/ {
			v = val(body)
			if (v ~ /^\$\{\{/) printf "bad\t%s:%d: MISE_VERSION: must be a literal, not %s\n", src, NR, v
			else if (v != "") {
				if (instep) slit = 1; else if (injobs) jlit = 1; else wlit = 1
				printf "pin\tmise\t%s\t%s:%d (MISE_VERSION)\n", v, src, NR
			}
		}
		body ~ /^node-version:/ {
			v = val(body)
			if (v != "" && v !~ /^\$\{\{/) printf "pin\tnode\t%s\t%s:%d (node-version)\n", v, src, NR
		}
		END {
			if (instep) endstep()
			if (injobs) endjob()
			if (unresolved != "" && !wlit) {
				n = split(unresolved, at, " ")
				for (i = 1; i <= n; i++)
					printf "bad\t%s:%s: jdx/mise-action version: ${{ env.MISE_VERSION }}, which neither this step, its job, nor the workflow sets, and no earlier step of the job loads from sdk/tools/versions.env\n", src, at[i]
			}
		}
	' "$f" | while IFS= read -r l; do
		case $l in
		pin"	"*) printf '%s\n' "${l#pin	}" >>"$pins" ;;
		bad"	"*) printf '%s\n' "${l#bad	}" >>"$bad" ;;
		esac
	done
done

if [ ! -s "$pins" ]; then
	echo "toolchain-check: no pins found under $root" >&2
	exit 1
fi

failed=0
tools=$(cut -f1 "$pins" | sort -u)
while IFS= read -r tool; do
	n=$(awk -F'\t' -v t="$tool" '$1 == t { print $2 }' "$pins" | sort -u | wc -l | tr -d ' ')
	if [ "$n" -gt 1 ]; then
		failed=1
		echo "toolchain-check: $tool is pinned to $n different versions:" >&2
		awk -F'\t' -v t="$tool" '$1 == t { printf "  %-28s %s\n", $2, $3 }' "$pins" >&2
	fi
done <<TOOLS
$tools
TOOLS

node_majors=$(awk -F'\t' '$1 == "node" { split($2, p, "."); print p[1] }' "$pins" | sort -u | tr '\n' ' ' | sed 's/ $//')
for m in $node_image_majors; do
	if [ -n "$node_majors" ] && [ "$m" != "$node_majors" ]; then
		failed=1
		echo "toolchain-check: web/Dockerfile builds with node $m, the node pins are major $node_majors" >&2
	fi
done

if [ -s "$bad" ]; then
	failed=1
	sed 's/^/toolchain-check: /' "$bad" >&2
fi

if [ "$failed" -ne 0 ]; then
	echo "toolchain-check: make every pin of a tool the same version" >&2
	exit 1
fi
echo "toolchain-check: ok ($(wc -l <"$pins" | tr -d ' ') pins, $(cut -f1 "$pins" | sort -u | wc -l | tr -d ' ') tools)"
