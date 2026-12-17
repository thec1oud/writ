#!/bin/sh
#
# adr-numbers.sh — find ADR numbers that are taken twice.
#
# The one implementation of the rule, shared by .githooks/pre-push at push time
# and .github/workflows/adr-numbers.yml on pull requests and pushes (ADR 0015).
# The hook and CI decide which branches to compare against; this decides what
# counts as a collision.
#
# Usage:
#
#     adr-numbers.sh collisions <tip> <base ref>...
#
#         ADRs that <tip> adds relative to each base whose number is already
#         taken on that base by another file, or that it adds more than once.
#
#     adr-numbers.sh duplicates <ref>
#
#         Numbers held by more than one ADR on <ref>. Run after a merge, this
#         catches the collision that two pull requests passed separately.
#
# Each finding is one line on stdout. Anything that only prevented a check from
# running goes to stderr and is not a finding: a check that cannot run says so
# and lets work continue, and a caller that must not tolerate that (CI) checks
# its refs first.
#
# Exit status: 0 for no findings, 1 for findings, 2 for a usage error, and 3
# when git failed partway, so the absence of findings proves nothing. The hook
# treats 3 as a check that could not run; CI fails on it.
#
# POSIX sh, so it runs under the hook's /bin/sh on macOS and Ubuntu alike. A
# caller that is reading its own stdin must not hand it to this script:
# pre-push runs it with </dev/null for that reason.

ADR_PATHSPEC='docs/adr/[0-9][0-9][0-9][0-9]-*.md'

# refs/remotes/origin/dev -> dev, refs/heads/dev -> dev; anything else as given.
display() {
	case "$1" in
		refs/remotes/*/*)
			rest=${1#refs/remotes/}
			echo "${rest#*/}"
			;;
		refs/heads/*) echo "${1#refs/heads/}" ;;
		*) echo "$1" ;;
	esac
}

# Each check runs in a command substitution, so this ends only that subshell;
# the status is picked up where the substitution is assigned.
fail() {
	echo "adr-numbers: $1; ADR numbers not checked." >&2
	exit 3
}

resolvable() {
	git rev-parse --verify --quiet "$1^{commit}" >/dev/null
}

collisions() {
	tip=$1
	shift

	for base_ref in "$@"; do
		base=$(display "$base_ref")

		if ! resolvable "$base_ref"; then
			echo "adr-numbers: no $base_ref here; ADR numbers not checked against $base." >&2
			continue
		fi

		# Added files only. An ADR the branch merely edits has taken no new
		# number, and renaming one to free a number must not be reported as
		# taking it. Names are NNNN-kebab-case.md by convention, so none can
		# contain whitespace and the unquoted expansions below are safe.
		added=$(git diff --name-only --diff-filter=A "$base_ref...$tip" -- "$ADR_PATHSPEC") ||
			fail "could not compare $tip with $base"
		[ -n "$added" ] || continue

		taken=$(git ls-tree -r --name-only "$base_ref" -- docs/adr/) ||
			fail "could not list the ADRs on $base"

		seen=''
		for path in $added; do
			name=${path##*/}
			number=${name%%-*}

			# Taken on the base branch already, by some other file.
			for other in $taken; do
				other_name=${other##*/}
				case "$other_name" in
					"$number"-*) ;;
					*) continue ;;
				esac
				[ "$other_name" = "$name" ] && continue
				echo "ADR $number is already $other_name on $base, so $name collides."
			done

			# Taken twice within this branch.
			for prior in $seen; do
				[ "$prior" = "$number" ] || continue
				echo "ADR $number is claimed by more than one file in this branch."
			done
			seen="$seen $number"
		done
	done
	# Explicitly: a loop's status is its last command's, and a failed test
	# there would read as git having failed.
	return 0
}

duplicates() {
	ref=$1

	if ! resolvable "$ref"; then
		echo "adr-numbers: no $ref here; ADR numbers not checked." >&2
		return 0
	fi

	listing=$(git ls-tree -r --name-only "$ref" -- docs/adr/) ||
		fail "could not list the ADRs on $(display "$ref")"
	names=$(printf '%s\n' "$listing" | sed -n 's|^docs/adr/\([0-9][0-9][0-9][0-9]-[^/]*\.md\)$|\1|p')
	[ -n "$names" ] || return 0

	for number in $(printf '%s\n' "$names" | cut -c1-4 | sort | uniq -d); do
		files=$(printf '%s\n' "$names" | grep "^$number-" | tr '\n' ' ')
		echo "ADR $number is taken by more than one file on $(display "$ref"): ${files% }."
	done
	return 0
}

usage() {
	echo 'usage: adr-numbers.sh collisions <tip> <base ref>...' >&2
	echo '       adr-numbers.sh duplicates <ref>' >&2
	exit 2
}

case "${1-}" in
	collisions)
		[ "$#" -ge 3 ] || usage
		shift
		findings=$(collisions "$@") || exit
		;;
	duplicates)
		[ "$#" -eq 2 ] || usage
		findings=$(duplicates "$2") || exit
		;;
	*) usage ;;
esac

[ -n "$findings" ] || exit 0
printf '%s\n' "$findings"
exit 1
