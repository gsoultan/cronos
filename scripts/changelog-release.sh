#!/usr/bin/env bash
#
# Names a version in CHANGELOG.md: the "## Unreleased" section becomes
# "## <version> — <date>", and an empty "## Unreleased" goes back above it.
#
#   scripts/changelog-release.sh v2.1.9 [2026-12-29]
#
# The release workflow refuses a tag whose CHANGELOG has no entry for it, and
# that refusal stopped every tag from v2.1.0 to v2.1.8: each was cut from a
# commit whose notes still sat under "Unreleased", so the gate failed and no
# archive or package was ever built. Renaming the heading by hand is the step
# that kept being missed, so .github/workflows/cut-release.yml runs this
# instead, and `make release` names it.
#
# Refuses rather than guesses: a malformed version, a version the file already
# names, and an Unreleased section with nothing in it — a release with nothing
# to say is a release an operator cannot tell apart from the one before.
set -euo pipefail
cd "$(dirname "$0")/.."

version="${1:-}"
date="${2:-$(date -u +%F)}"
file=CHANGELOG.md

[[ "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] ||
	{ echo "usage: $0 vMAJOR.MINOR.PATCH [YYYY-MM-DD]" >&2; exit 1; }
[[ "$date" =~ ^[0-9]{4}-[0-9]{2}-[0-9]{2}$ ]] ||
	{ echo "the date must be YYYY-MM-DD, not '$date'" >&2; exit 1; }
if grep -q "^## ${version} " "$file"; then
	echo "$file already has a '## ${version}' entry" >&2
	exit 1
fi
[ "$(grep -c '^## Unreleased$' "$file")" = 1 ] ||
	{ echo "$file needs exactly one '## Unreleased' heading" >&2; exit 1; }

# Whether anything but blank lines sits between Unreleased and the next heading.
body=$(awk '
	/^## Unreleased$/ { inside = 1; next }
	inside && /^## / { exit }
	inside && NF { n++ }
	END { print n + 0 }
' "$file")
[ "$body" -gt 0 ] ||
	{ echo "the Unreleased section of $file is empty — say what changed first" >&2; exit 1; }

tmp=$(mktemp)
awk -v heading="## ${version} — ${date}" '
	!done && /^## Unreleased$/ { print; print ""; print heading; done = 1; next }
	{ print }
' "$file" > "$tmp"
mv "$tmp" "$file"
echo "$file: Unreleased is now '## ${version} — ${date}'"
