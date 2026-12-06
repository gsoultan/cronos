#!/usr/bin/env bash
# Every Go file opens with the copyright line and the SPDX identifier of the
# license that covers it, followed by a one-line description of the file:
#
#   // Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
#   // SPDX-License-Identifier: BUSL-1.1
#   //
#   // What this file holds, in a sentence.
#
#   package x
#
# The blank line keeps the header out of the package's documentation.
# ee/ is LicenseRef-cronos-EE (ee/LICENSE); internal/platform/h3/ is a port of
# Uber's H3 and Apache-2.0 (its LICENSE). Everything else is BUSL-1.1.
set -euo pipefail

cd "$(dirname "$0")/.."
owner='// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>'
status=0

while IFS= read -r f; do
	case "$f" in
	ee/*) want='LicenseRef-cronos-EE' ;;
	internal/platform/h3/*) want='Apache-2.0' ;;
	*) want='BUSL-1.1' ;;
	esac
	head=$(head -n 8 "$f")
	if [ "$(head -n 1 "$f")" != "$owner" ]; then
		echo "missing copyright line: $f" >&2
		status=1
	elif ! grep -qxF "// SPDX-License-Identifier: $want" <<<"$head"; then
		echo "missing or wrong SPDX identifier (want $want): $f" >&2
		status=1
	elif ! awk 'NR>1 && /^\/\/$/ {getline; if ($0 ~ /^\/\/ ./) ok=1; exit} END {exit !ok}' "$f"; then
		echo "missing description under the header: $f" >&2
		status=1
	fi
done < <(git ls-files --cached --others --exclude-standard -- '*.go' | grep -v '/node_modules/')

if [ "$status" -eq 0 ]; then
	echo "ok: every Go file carries the copyright header"
fi
exit "$status"
