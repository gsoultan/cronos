#!/usr/bin/env bash
#
# A Synology Office source, read by a built cronosd both ways: against a
# stand-in for Synology's Spreadsheet API container (synology/spreadsheet-api
# 3.4.1), and against a stand-in for DSM's own web API, through Synology Drive.
#
# The stand-in answers in the shapes the container's own OpenAPI document gives,
# and as DSM's entry.cgi does for sign-in, Drive's file lookup and Office's
# export, which it answers with an .xlsx workbook. Proved:
#
#   1. the password is sealed on publish, and the store holds none
#   2. Test reads the sheet, and signs out of DSM afterwards
#   3. a report joins two tabs, typed
#   4. the same, through Synology Drive with no container
#   5. a wrong password answers with what to check, and not the password
#
#   ./scripts/live-synology.sh
#
# Needs go, with cgo for DuckDB. Leaves nothing behind.
set -euo pipefail
cd "$(dirname "$0")/.."

PORT=8799
API="http://127.0.0.1:$PORT"
ID=rLEyyVwkqWABsmKFrn1OiRXogFCTFIAO
work=$(mktemp -d)
cleanup() {
	[ -n "${server:-}" ] && { kill "$server" 2>/dev/null || true; }
	[ -n "${nas:-}" ] && { kill -INT "$nas" 2>/dev/null || true; }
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
source_yaml() { # name, password
	cat <<YAML
apiVersion: cronos.dev/v1
kind: DataSource
metadata:
  name: $1
spec:
  driver: synology-office
  uri: https://nas.acme.lan:5001/oo/r/$ID#tid=1
  credentials: "username=reports;password=$2;api=$(cat "$work/nas-url");dsm=https://nas.acme.lan:5001"
YAML
}

say "A stand-in Spreadsheet API, and cronosd built with federation"
go build -o "$work/fake-synology" scripts/fake-synology.go
"$work/fake-synology" "$work/nas-url" "$ID" "$work/sessions" &
nas=$!
for _ in $(seq 1 40); do [ -s "$work/nas-url" ] && break; sleep 0.25; done
[ -s "$work/nas-url" ] || die "the stand-in never came up"
go build -tags duckdb -o bin/cronosd ./cmd/cronosd || die "build"
mkdir -p "$work/defs"
CRONOS_ADDR=":$PORT" \
	CRONOS_DEFINITIONS="$work/defs" \
	CRONOS_STORE_DRIVER=sqlite \
	CRONOS_STORE_DSN="file:$work/cronos.db" \
	CRONOS_SIGNING_KEY=0123456789abcdef0123456789abcdef \
	CRONOS_SECRETS_KEY=fedcba9876543210fedcba9876543210 \
	./bin/cronosd >"$work/log" 2>&1 &
server=$!
for _ in $(seq 1 60); do curl -sf "$API/v1/health" >/dev/null 2>&1 && break; sleep 0.25; done
curl -sf "$API/v1/health" >/dev/null || { cat "$work/log"; die "cronos never came up"; }
ADMIN=$(curl -s -X POST -H 'content-type: application/json' \
	-d '{"email":"ops@acme.example","name":"Ada Rahayu","password":"a-password-they-chose","org":"acme","project":"ops"}' \
	"$API/v1/setup" | python3 -c 'import json,sys; print(json.load(sys.stdin).get("token",""))')
[ -n "$ADMIN" ] || { cat "$work/log"; die "no session from /v1/setup"; }
ok "both up"

say "Publishing a Synology Office spreadsheet with its password inline"
source_yaml stock s3cret >"$work/source.yaml"
[ "$(publish "$work/source.yaml")" = 200 ] || { cat "$work/out"; die "refused"; }
cat "$work"/cronos.db* | grep -aq "s3cret" && die "the store holds the password"
ok "published, and the store holds no password: it was sealed"
answer=$(curl -s -X POST -H "Authorization: Bearer $ADMIN" "$API/v1/datasources/stock/test")
case "$answer" in *'"ok":true'*) ok "Test reads the sheet: $answer" ;; *) die "Test: $answer" ;; esac
sleep 0.3
[ "$(cat "$work/sessions")" = 0 ] || die "Test left $(cat "$work/sessions") DSM sessions open"
ok "and signed out of DSM afterwards"

say "A report joining two tabs"
cat >"$work/dataset.yaml" <<'YAML'
apiVersion: cronos.dev/v1
kind: Dataset
metadata:
  name: to-reorder
spec:
  sources:
    - ref: stock
  query: |
    SELECT s.item, SUM(s.qty) AS qty, MAX(r.level) AS level, MAX(s.counted) AS counted
    FROM stock.stock s JOIN stock."Reorder at" r USING (item)
    GROUP BY s.item
  fields:
    - {name: item, type: string, role: dimension, label: Item}
    - {name: qty, type: number, role: measure, aggregate: sum, label: On hand}
    - {name: level, type: number, role: measure, aggregate: max, label: Reorder at}
    - {name: counted, type: date, role: dimension, label: Counted}
YAML
[ "$(publish "$work/dataset.yaml")" = 200 ] || { cat "$work/out"; die "dataset refused"; }
cat >"$work/report.yaml" <<'YAML'
apiVersion: cronos.dev/v1
kind: Report
metadata:
  name: reorder
spec:
  dataset: to-reorder
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - kind: table
          title: Reorder
          columns: [item, qty, level, counted]
YAML
[ "$(publish "$work/report.yaml")" = 200 ] || { cat "$work/out"; die "report refused"; }
out=$(curl -s -X POST -H "Authorization: Bearer $ADMIN" -H 'content-type: application/json' \
	-d '{}' "$API/v1/reports/reorder")
case "$out" in *'"Bolt"'*'20'*'25'*) ok "Bolt: 20 on hand against a reorder level of 25" ;; *) die "report: $out" ;; esac
case "$out" in *'2026-12-01'*) ok "and the count date is a date" ;; *) die "no date in: $out" ;; esac

say "The same spreadsheet through Synology Drive, with no container"
cat >"$work/drive.yaml" <<YAML
apiVersion: cronos.dev/v1
kind: DataSource
metadata:
  name: drive
spec:
  driver: synology-office
  uri: $(cat "$work/nas-url")/oo/r/$ID#tid=1
  credentials: "username=reports;password=s3cret;dsm=$(cat "$work/nas-url")"
YAML
[ "$(publish "$work/drive.yaml")" = 200 ] || { cat "$work/out"; die "refused"; }
cat "$work"/cronos.db* | grep -aq "s3cret" && die "the store holds the password"
ok "published, password sealed"
# The report above holds its federation, and so its session, open: what
# matters is that Test adds none.
before=$(cat "$work/sessions")
answer=$(curl -s -X POST -H "Authorization: Bearer $ADMIN" "$API/v1/datasources/drive/test")
case "$answer" in *'"ok":true'*) ok "Test reads the exported workbook: $answer" ;; *) die "Test: $answer" ;; esac
sleep 0.3
[ "$(cat "$work/sessions")" = "$before" ] || die "Test left a DSM session open"
ok "and signed out of DSM afterwards"
sed -e 's/name: to-reorder/name: to-reorder-drive/' -e 's/ref: stock/ref: drive/' \
	-e 's/FROM stock.stock s JOIN stock."Reorder at"/FROM drive.stock s JOIN drive."Reorder at"/' \
	"$work/dataset.yaml" >"$work/dataset-drive.yaml"
sed -e 's/name: reorder$/name: reorder-drive/' -e 's/dataset: to-reorder/dataset: to-reorder-drive/' \
	"$work/report.yaml" >"$work/report-drive.yaml"
[ "$(publish "$work/dataset-drive.yaml")" = 200 ] || { cat "$work/out"; die "dataset refused"; }
[ "$(publish "$work/report-drive.yaml")" = 200 ] || { cat "$work/out"; die "report refused"; }
out=$(curl -s -X POST -H "Authorization: Bearer $ADMIN" -H 'content-type: application/json' \
	-d '{}' "$API/v1/reports/reorder-drive")
case "$out" in *'"Bolt"'*'20'*'25'*) ok "Bolt: 20 on hand against 25, read from the .xlsx" ;; *) die "report: $out" ;; esac
case "$out" in *'2026-12-01'*) ok "and the count date is still a date" ;; *) die "no date in: $out" ;; esac

say "A wrong password"
source_yaml wrong not-the-password >"$work/wrong.yaml"
[ "$(publish "$work/wrong.yaml")" = 200 ] || { cat "$work/out"; die "refused"; }
answer=$(curl -s -X POST -H "Authorization: Bearer $ADMIN" "$API/v1/datasources/wrong/test")
case "$answer" in *'two-factor'*) ok "Test says what to check" ;; *) die "Test: $answer" ;; esac
case "$answer$(cat "$work/log")" in *not-the-password*|*s3cret*) die "a password reached the answer or the log" ;; esac
ok "and neither the answer nor the log holds a password"
sed -e 's/name: drive/name: drive-wrong/' -e 's/password=s3cret/password=not-the-password/' \
	"$work/drive.yaml" >"$work/drive-wrong.yaml"
[ "$(publish "$work/drive-wrong.yaml")" = 200 ] || { cat "$work/out"; die "refused"; }
answer=$(curl -s -X POST -H "Authorization: Bearer $ADMIN" "$API/v1/datasources/drive-wrong/test")
case "$answer" in *'password is current'*) ok "through Drive too: $answer" ;; *) die "Test: $answer" ;; esac
case "$answer$(cat "$work/log")" in *not-the-password*|*s3cret*) die "a password reached the answer or the log" ;; esac
echo
echo "ok  a Synology Office source works both ways, end to end, on a built cronosd"
