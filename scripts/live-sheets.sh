#!/usr/bin/env bash
#
# A Google Sheets source, read by a built cronosd, against a stand-in Google.
#
# The stand-in checks what Google checks: that the assertion is signed by the
# service account's key, that it asks only to read spreadsheets, and that the
# bearer on the read is the token it minted. What this proves on top of the
# unit tests is the product path:
#
#   1. a key pasted inline is sealed on publish, and the store holds no key
#   2. the Test button reads the sheet
#   3. a report joins two tabs of one spreadsheet, typed
#   4. an edit to the sheet reaches the report after the refresh, not before
#   5. a sheet nobody shared answers with the address to share it with
#
#   ./scripts/live-sheets.sh
#
# Needs go, with cgo for DuckDB. Leaves nothing behind. Takes about a minute,
# most of it waiting out the shortest refresh a source may ask for.
set -euo pipefail
cd "$(dirname "$0")/.."

PORT=8797
API="http://127.0.0.1:$PORT"
ID=1LiveSheetCronos0123456789abcdef
work=$(mktemp -d)
cleanup() {
	[ -n "${server:-}" ] && { kill "$server" 2>/dev/null || true; }
	[ -n "${google:-}" ] && { kill -INT "$google" 2>/dev/null || true; }
	rm -rf "$work" || true
	return 0
}
trap 'cleanup 2>/dev/null' EXIT

say() { printf '\n\033[1m%s\033[0m\n' "$*"; }
ok() { printf '  \033[32mok\033[0m %s\n' "$*"; }
die() { printf '  \033[31mFAILED\033[0m %s\n' "$*" >&2; exit 1; }
publish() {
	curl -s -o "$work/out" -w '%{http_code}' -X POST \
		-H "Authorization: Bearer $ADMIN" -H 'content-type: application/yaml' \
		--data-binary @"$1" "$API/v1/definitions"
}
run() {
	curl -s -X POST -H "Authorization: Bearer $ADMIN" -H 'content-type: application/json' \
		-d '{}' "$API/v1/reports/$1"
}

say "A stand-in Google, and cronosd built with federation"
go build -o "$work/fake-google" scripts/fake-google.go
"$work/fake-google" "$work/key.json" "$work/google-url" "$ID" "$work/edit-the-sheet" &
google=$!
for _ in $(seq 1 40); do [ -s "$work/google-url" ] && break; sleep 0.25; done
[ -s "$work/google-url" ] || die "the stand-in never came up"
go build -tags duckdb -o bin/cronosd ./cmd/cronosd || die "build"
mkdir -p "$work/defs"

CRONOS_ADDR=":$PORT" \
	CRONOS_DEFINITIONS="$work/defs" \
	CRONOS_STORE_DRIVER=sqlite \
	CRONOS_STORE_DSN="file:$work/cronos.db" \
	CRONOS_SIGNING_KEY=0123456789abcdef0123456789abcdef \
	CRONOS_SECRETS_KEY=fedcba9876543210fedcba9876543210 \
	CRONOS_GOOGLE_SHEETS_API="$(cat "$work/google-url")" \
	./bin/cronosd >"$work/log" 2>&1 &
server=$!
for _ in $(seq 1 60); do curl -sf "$API/v1/health" >/dev/null 2>&1 && break; sleep 0.25; done
curl -sf "$API/v1/health" >/dev/null || { cat "$work/log"; die "cronos never came up"; }
ADMIN=$(curl -s -X POST -H 'content-type: application/json' \
	-d '{"email":"ops@acme.example","name":"Ada Rahayu","password":"a-password-they-chose","org":"acme","project":"finance"}' \
	"$API/v1/setup" | python3 -c 'import json,sys; print(json.load(sys.stdin).get("token",""))')
[ -n "$ADMIN" ] || { cat "$work/log"; die "no session from /v1/setup"; }
ok "both up"

say "Publishing a spreadsheet with its key inline"
python3 - "$work/key.json" "$ID" >"$work/source.yaml" <<'PY'
import json, sys
key = open(sys.argv[1]).read()
print(f"""apiVersion: cronos.dev/v1
kind: DataSource
metadata:
  name: budget
  title: Budget sheet
spec:
  driver: google-sheets
  uri: https://docs.google.com/spreadsheets/d/{sys.argv[2]}/edit#gid=0
  credentials: {json.dumps(key)}
  refresh: 30s
""")
PY
[ "$(publish "$work/source.yaml")" = 200 ] || { cat "$work/out"; die "the source was refused"; }
cat "$work"/cronos.db* | grep -aq "PRIVATE KEY" && die "the store holds the private key"
ok "published, and the store holds no key: it was sealed"

answer=$(curl -s -X POST -H "Authorization: Bearer $ADMIN" "$API/v1/datasources/budget/test")
case "$answer" in *'"ok":true'*) ok "Test reads the sheet: $answer" ;; *) die "Test: $answer" ;; esac

say "A report joining two tabs"
cat >"$work/dataset.yaml" <<'YAML'
apiVersion: cronos.dev/v1
kind: Dataset
metadata:
  name: against-target
spec:
  sources:
    - ref: budget
  query: |
    SELECT o.region, SUM(o.amount) AS amount, MAX(t.target) AS target, MIN(o.day) AS first_day
    FROM budget.orders o JOIN budget."Q1 Targets" t USING (region)
    GROUP BY o.region
  fields:
    - {name: region, type: string, role: dimension, label: Region}
    - {name: amount, type: number, role: measure, aggregate: sum, label: Amount}
    - {name: target, type: number, role: measure, aggregate: max, label: Target}
    - {name: first_day, type: date, role: dimension, label: First day}
YAML
[ "$(publish "$work/dataset.yaml")" = 200 ] || { cat "$work/out"; die "the dataset was refused"; }
cat >"$work/report.yaml" <<'YAML'
apiVersion: cronos.dev/v1
kind: Report
metadata:
  name: sales-vs-target
spec:
  dataset: against-target
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - kind: table
          title: Against target
          columns: [region, amount, target, first_day]
YAML
[ "$(publish "$work/report.yaml")" = 200 ] || { cat "$work/out"; die "the report was refused"; }
first=$(run sales-vs-target)
echo "$first" >"$work/first.json"
case "$first" in *'150'*'200'*|*'200'*'150'*) ok "EU sums to 150 against a target of 200" ;;
*) die "report: $first" ;; esac
case "$first" in *'2026-12-01'*) ok "and the date column is a date" ;; *) die "no date in: $first" ;; esac

say "Editing the sheet"
touch "$work/edit-the-sheet"
sleep 1
case "$(run sales-vs-target)" in *'1050'*) die "read again before its refresh was due" ;; esac
ok "inside the refresh the report reads the copy"
sleep 31
case "$(run sales-vs-target)" in *'1050'*) ok "after it, the edit is there: EU is 1050" ;;
*) die "the edit never arrived" ;; esac

say "A spreadsheet nobody shared"
sed "s/$ID/1NobodySharedThis0123456789abcd/; s/name: budget/name: unshared/" \
	"$work/source.yaml" >"$work/unshared.yaml"
[ "$(publish "$work/unshared.yaml")" = 200 ] || { cat "$work/out"; die "refused"; }
answer=$(curl -s -X POST -H "Authorization: Bearer $ADMIN" "$API/v1/datasources/unshared/test")
case "$answer" in *'iam.gserviceaccount.com'*) ok "Test names the address to share it with" ;;
*) die "Test: $answer" ;; esac

grep -q "PRIVATE KEY\|ya29\." "$work/log" && die "the log holds a key or a token"
ok "and the server's log holds neither the key nor a token"
echo
echo "ok  a Google Sheets source works end to end on a built cronosd"
