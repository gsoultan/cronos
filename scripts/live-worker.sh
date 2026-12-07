#!/usr/bin/env bash
#
# A worker serving two organizations from one machine, and keeping them apart.
#
# The platform is where reports are built; a worker is where viewers open
# them, at each organization's own address. One worker here serves Impack and
# Mulford, which is the shared case and the one that has to hold:
#
#   - a worker enrolls once with a token, and the token is spent
#   - it syncs each organization's published reports, people and secrets, and
#     serves each from its own process
#   - Mulford's viewer reads Mulford's report at Mulford's address, with the
#     database password the platform stored, sealed again on the worker
#   - the same viewer's session opens nothing at Impack's address, and their
#     password does not sign in there
#   - an address the worker does not serve answers 404
#   - a report changed on the platform is what the worker serves a sync later
#   - taking Mulford off the worker deletes Mulford's copy from the machine
#
#   ./scripts/live-worker.sh
#
# Needs go and python3. Leaves nothing behind.
set -euo pipefail

cd "$(dirname "$0")/.."

PORT=8811
WPORT=8812
API="http://127.0.0.1:$PORT"
WK="http://127.0.0.1:$WPORT"
# Impack's second worker, its own alone: in the scenario, the one on the same
# network as the platform, while the shared one is in AWS behind a tunnel.
OPORT=8813
OK="http://127.0.0.1:$OPORT"
PW="a-long-enough-password"

work=$(mktemp -d)
cleanup() {
	[ -n "${worker:-}" ] && { kill "$worker" 2>/dev/null || true; sleep 1; }
	[ -n "${onprem:-}" ] && { kill "$onprem" 2>/dev/null || true; sleep 1; }
	[ -n "${server:-}" ] && { kill "$server" 2>/dev/null || true; }
	rm -rf "$work" || true
	return 0
}
trap 'cleanup 2>/dev/null' EXIT

say() { printf '\n\033[1m%s\033[0m\n' "$*"; }
ok() { printf '  \033[32mok\033[0m %s\n' "$*"; }
die() { printf '  \033[31mFAILED\033[0m %s\n' "$*" >&2; tail -20 "$work/worker.log" >&2 || true; exit 1; }
json() { python3 -c "import json,sys; print(json.load(sys.stdin)$1)"; }

signin() { # email [host]
	curl -s -X POST -H 'content-type: application/json' ${2:+-H "Host: $2"} \
		-d "{\"email\":\"$1\",\"password\":\"$PW\"}" "${3:-$API}/v1/auth/login"
}
publish() { # token file
	curl -sf -X POST -H "Authorization: Bearer $1" -H 'content-type: application/yaml' \
		--data-binary @"$2" "$API/v1/definitions" >/dev/null || die "publish $2"
}

say "A platform serving Impack and Mulford"
go build -o "$work/cronosd" ./cmd/cronosd || die "build"
go build -o "$work/cronos-user" ./cmd/cronos-user || die "build"
go build -o "$work/cronos-worker" ./cmd/cronos-worker || die "build"

mkdir -p "$work/defs/impack/main" "$work/defs/mulford/main"
for org in impack mulford; do
	python3 - "$work/$org.db" "$org" <<'PY'
import sqlite3, sys
db = sqlite3.connect(sys.argv[1])
db.execute("CREATE TABLE sales (store TEXT, amount INTEGER)")
db.execute("INSERT INTO sales VALUES (?, ?)", (sys.argv[2].upper() + " ONLY", 1234))
db.commit()
PY
done

# The platform's store: SQLite unless PLATFORM_DSN names an empty Postgres
# database, which is what a platform in production runs on.
driver=sqlite store="file:$work/platform.db"
[ -n "${PLATFORM_DSN:-}" ] && driver=postgres store="$PLATFORM_DSN"
CRONOS_STORE_DRIVER=$driver CRONOS_STORE_DSN="$store" \
	CRONOS_SIGNING_KEY=platform-signing-key-0123456789abcdef \
	CRONOS_EMBED_KEY=platform-embed-key-0123456789abcdef01 \
	CRONOS_SECRETS_KEY=platform-secrets-key-0123456789abcdef \
	CRONOS_PROJECTS=impack/main,mulford/main CRONOS_DEFINITIONS="$work/defs" \
	CRONOS_SCHEDULER=1 CRONOS_DELIVERIES="$work/out" \
	CRONOS_ADDR="127.0.0.1:$PORT" "$work/cronosd" >"$work/platform.log" 2>&1 &
server=$!
for _ in $(seq 50); do curl -sf "$API/v1/health" >/dev/null && break; sleep 0.2; done

user() { printf '%s\n%s\n' "$PW" "$PW" | "$work/cronos-user" -driver "$driver" -dsn "$store" \
	-email "$1" -org "$2" -project main -role "$3" ${4:-} >/dev/null || die "user $1"; }
user ops@impack.example impack admin -platform
user admin@mulford.id mulford admin
user budi@mulford.id mulford viewer
user rina@impack.example impack viewer
ok "accounts in both organizations"

cat >"$work/ds.yaml" <<'YAML'
apiVersion: cronos.dev/v1
kind: DataSource
metadata: {name: stores}
spec: {driver: sqlite, dsn: "${secret:stores_dsn}"}
YAML
cat >"$work/dset.yaml" <<'YAML'
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: sales}
spec:
  sources: [{ref: stores}]
  query: SELECT store, amount FROM sales
  fields:
    - {name: store, type: string, role: dimension}
    - {name: amount, type: number, role: measure, aggregate: sum}
YAML
report() { cat <<YAML
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: sales, title: "$1"}
spec:
  dataset: sales
  outputs:
    - {name: interactive, renderer: interactive, layout: [{kind: table, columns: [store, amount]}]}
YAML
}
for who in ops@impack.example:impack admin@mulford.id:mulford; do
	t=$(signin "${who%%:*}" | json '["token"]')
	curl -sf -X PUT -H "Authorization: Bearer $t" -d "{\"value\":\"file:$work/${who##*:}.db\"}" \
		"$API/v1/secrets/stores_dsn" >/dev/null || die "secret"
	report "${who##*:} sales" >"$work/rep.yaml"
	publish "$t" "$work/ds.yaml"; publish "$t" "$work/dset.yaml"; publish "$t" "$work/rep.yaml"
done
ok "each organization published a report reading its own database"

say "One worker, shared by both"
ops=$(signin ops@impack.example | json '["token"]')
added=$(curl -sf -X POST -H "Authorization: Bearer $ops" "$API/v1/platform/workers" -d '{"name":"shared","serves":[
	{"org":"impack","project":"main","host":"dashboard.impack.test"},
	{"org":"mulford","project":"main","host":"dashboard.mulford.test"}]}') || die "add worker"
id=$(echo "$added" | json '["worker"]["id"]')
enroll=$(echo "$added" | json '["enrollToken"]')

CRONOS_PORTAL_DIR="$PWD/apps/portal/dist" CRONOS_SECRETS_DIR="$work/worker-secrets" \
	CRONOS_PLATFORM="$API" CRONOS_ENROLL="$enroll" CRONOS_WORKER_DIR="$work/worker" \
	CRONOS_ADDR="127.0.0.1:$WPORT" CRONOS_SYNC_EVERY=2s "$work/cronos-worker" >"$work/worker.log" 2>&1 &
worker=$!
for _ in $(seq 100); do
	[ "$(curl -s -o /dev/null -w '%{http_code}' -H 'Host: dashboard.mulford.test' "$WK/v1/health")" = 200 ] &&
		[ "$(curl -s -o /dev/null -w '%{http_code}' -H 'Host: dashboard.impack.test' "$WK/v1/health")" = 200 ] && break
	sleep 0.3
done
[ "$(ls "$work/worker/orgs" | tr '\n' ' ')" = "impack mulford " ] || die "one folder per organization"
ok "enrolled and serving both, each from its own folder and process"

again=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$API/v1/worker/enroll" -d "{\"token\":\"$enroll\"}")
[ "$again" = 401 ] || die "the enrollment token worked twice ($again)"
ok "the enrollment token is spent"

say "Impack's second worker, its own"
added=$(curl -sf -X POST -H "Authorization: Bearer $ops" "$API/v1/platform/workers" -d '{"name":"impack-onprem","serves":[
	{"org":"impack","project":"main","host":"dashboard.impack.test"}]}') || die "add the second worker"
CRONOS_PLATFORM="$API" CRONOS_ENROLL="$(echo "$added" | json '["enrollToken"]')" \
	CRONOS_WORKER_DIR="$work/onprem" CRONOS_ADDR="127.0.0.1:$OPORT" CRONOS_SYNC_EVERY=2s \
	"$work/cronos-worker" >"$work/onprem.log" 2>&1 &
onprem=$!
for _ in $(seq 100); do
	[ "$(curl -s -o /dev/null -w '%{http_code}' -H 'Host: dashboard.impack.test' "$OK/v1/health")" = 200 ] && break
	sleep 0.3
done
[ "$(ls "$work/onprem/orgs" | tr '\n' ' ')" = "impack " ] || die "the second worker holds more than Impack"
got=$(curl -s -o /dev/null -w '%{http_code}' -H "Host: dashboard.mulford.test" "$OK/v1/health")
[ "$got" = 404 ] || die "Impack's own worker answered for Mulford ($got)"
ok "it serves Impack alone, holds nothing of Mulford, and answers Impack's address too"

say "Mulford's viewer, at Mulford's address"
budi=$(signin budi@mulford.id dashboard.mulford.test "$WK" | json '["token"]')
[ -n "$budi" ] || die "Budi cannot sign in at Mulford's address"
got=$(curl -s -H "Host: dashboard.mulford.test" -H "Authorization: Bearer $budi" "$WK/v1/reports/sales")
echo "$got" | grep -q "MULFORD ONLY" || die "Mulford's report: $got"
ok "reads Mulford's rows, through the password the platform stored"

say "And nowhere else"
got=$(curl -s -o /dev/null -w '%{http_code}' -H "Host: dashboard.impack.test" -H "Authorization: Bearer $budi" "$WK/v1/reports/sales")
[ "$got" = 401 ] || die "Budi's session at Impack's address answered $got"
ok "Budi's session opens nothing at Impack's address"
signin budi@mulford.id dashboard.impack.test "$WK" | grep -q token && die "Budi signed in at Impack's address"
ok "Budi's password does not sign in there"
got=$(curl -s -o /dev/null -w '%{http_code}' -H "Host: elsewhere.test" "$WK/v1/health")
[ "$got" = 404 ] || die "an unknown address answered $got"
ok "an address the worker does not serve is 404"
rina=$(signin rina@impack.example dashboard.impack.test "$WK" | json '["token"]')
curl -s -H "Host: dashboard.impack.test" -H "Authorization: Bearer $rina" "$WK/v1/reports/sales" |
	grep -q "IMPACK ONLY" || die "Impack's viewer"
ok "Impack's viewer reads Impack's rows at Impack's address"
curl -s -H "Host: dashboard.impack.test" -H "Authorization: Bearer $rina" "$OK/v1/reports/sales" |
	grep -q "IMPACK ONLY" || die "Impack's viewer at the second worker"
ok "and at the second worker, so either can be behind Impack's address"
got=$(curl -s -o /dev/null -w '%{http_code}' -H "Authorization: Bearer $rina" "$API/v1/reports/sales")
[ "$got" = 401 ] || die "a session from a worker opened the platform ($got)"
ok "a session signed at a worker opens nothing on the platform"

say "A viewing address, not a second platform"
for call in "POST /v1/definitions" "PUT /v1/secrets/anything" "GET /v1/people" \
	"POST /v1/groups" "PUT /v1/reports/sales/grants" "POST /v1/shares" "POST /v1/preview"; do
	got=$(curl -s -o /dev/null -w '%{http_code}' -X "${call% *}" -H "Host: dashboard.impack.test" \
		-H "Authorization: Bearer $rina" -H 'content-type: application/json' -d '{}' "$WK${call#* }")
	[ "$got" = 403 ] || die "$call at Impack's address answered $got"
done
ok "building, sharing, people and secrets are refused at the worker"
page=$(curl -s -H "Host: dashboard.impack.test" "$WK/reports/sales")
echo "$page" | grep -q '"viewer":true' || die "the portal at Impack's address: $page"
ok "the portal is served at the address, told it is a viewer's"

say "A change on the platform reaches the worker"
madmin=$(signin admin@mulford.id | json '["token"]')
report "mulford sales, revised" >"$work/rep.yaml"; publish "$madmin" "$work/rep.yaml"
for _ in $(seq 40); do
	curl -s -H "Host: dashboard.mulford.test" -H "Authorization: Bearer $budi" "$WK/v1/reports/sales" |
		grep -q "revised" && break
	sleep 0.5
done
curl -s -H "Host: dashboard.mulford.test" -H "Authorization: Bearer $budi" "$WK/v1/reports/sales" |
	grep -q "revised" || die "the revised report never arrived"
ok "the revised report is served, and Budi's session survived the reload"

say "A database only the worker reaches"
# Mulford's office database, with its address kept on the worker alone: the
# platform holds the definition and never the means to open it.
python3 - "$work/office.db" <<'PY'
import sqlite3, sys
db = sqlite3.connect(sys.argv[1])
db.execute("CREATE TABLE visits (branch TEXT, n INTEGER)")
db.execute("INSERT INTO visits VALUES ('OFFICE ONLY', 42)")
db.commit()
PY
mkdir -p "$work/worker-secrets/mulford/main"
echo "file:$work/office.db" >"$work/worker-secrets/mulford/main/office_dsn"
cat >"$work/office.yaml" <<'YAML'
apiVersion: cronos.dev/v1
kind: DataSource
metadata: {name: office}
spec: {driver: sqlite, dsn: "${secret:office_dsn}", worker: shared}
---
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: visits}
spec:
  sources: [{ref: office}]
  query: SELECT branch, n FROM visits
  fields:
    - {name: branch, type: string, role: dimension}
    - {name: n, type: number, role: measure, aggregate: sum}
---
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: visits, title: Office visits}
spec:
  dataset: visits
  outputs:
    - {name: interactive, renderer: interactive, layout: [{kind: table, columns: [branch, n]}]}
YAML
for doc in 1 2 3; do
	python3 -c "import sys; print(open(sys.argv[1]).read().split('---\n')[int(sys.argv[2])-1])" \
		"$work/office.yaml" "$doc" >"$work/office-$doc.yaml"
	publish "$madmin" "$work/office-$doc.yaml"
done
for _ in $(seq 40); do
	curl -s -H "Host: dashboard.mulford.test" -H "Authorization: Bearer $budi" "$WK/v1/reports/visits" |
		grep -q "OFFICE ONLY" && break
	sleep 0.5
done
curl -s -H "Host: dashboard.mulford.test" -H "Authorization: Bearer $budi" "$WK/v1/reports/visits" |
	grep -q "OFFICE ONLY" || die "the worker's viewer did not read the office database"
ok "Mulford's viewer reads it at Mulford's address, straight from the source"
got=$(curl -s -X POST -H "Authorization: Bearer $madmin" "$API/v1/datasources/office/test")
echo "$got" | grep -q '"ok":true' || die "Test on the platform: $got"
ok "Test on the platform asks the worker: $got"
curl -s -H "Authorization: Bearer $madmin" "$API/v1/reports/visits" | grep -q "OFFICE ONLY" ||
	die "the platform could not read the office database through the worker"
ok "the platform renders the report through the worker, with no way to open the database itself"

say "Schedules run once, on the platform"
cat >"$work/statement.yaml" <<'YAML'
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: office-statement, title: Office statement}
spec:
  dataset: visits
  outputs:
    - name: pdf
      renderer: paginated
      page: {size: A4, orientation: portrait, margins: 18mm}
      layout: [{kind: table, title: Visits, columns: [branch, n]}]
YAML
cat >"$work/schedule.yaml" <<'YAML'
apiVersion: cronos.dev/v1
kind: Schedule
metadata: {name: office-monthly, title: Office monthly}
spec:
  report: office-statement
  output: pdf
  cron: "0 6 1 1 *"
  timezone: Asia/Jakarta
  deliver:
    - via: file
      to: office
      attach: {filename: "office.pdf"}
YAML
publish "$madmin" "$work/statement.yaml"; publish "$madmin" "$work/schedule.yaml"
got=$(curl -s -X POST -H "Authorization: Bearer $madmin" "$API/v1/schedules/office-monthly/run")
echo "$got" | grep -q '"ran"' || die "running the schedule: $got"
pdf=$(find "$work/out" -name '*.pdf' -size +1k | head -1)
[ -n "$pdf" ] || die "no statement was delivered: $(ls -R "$work/out" 2>&1)"
python3 - "$pdf" <<'PY' || die "the statement is not a document"
import sys; sys.exit(0 if open(sys.argv[1], 'rb').read(5) == b'%PDF-' else 1)
PY
grep -q '"answering relayed queries"\|answering relayed queries' "$work/worker.log" || die "the worker never answered"
ok "the platform's scheduler delivered a statement read through the worker"
[ -z "$(find "$work/worker" -path '*deliver*' -type f 2>/dev/null)" ] || die "a worker delivered something itself"
grep -q 'scheduler=true' "$work/worker.log" && die "a worker's process armed a scheduler"
ok "no worker process arms a scheduler, so nothing is delivered twice"

say "Taking Mulford off the worker"
curl -sf -X PUT -H "Authorization: Bearer $ops" "$API/v1/platform/workers/$id" \
	-d '{"serves":[{"org":"impack","project":"main","host":"dashboard.impack.test"}]}' >/dev/null || die "edit"
for _ in $(seq 40); do [ -d "$work/worker/orgs/mulford" ] || break; sleep 0.5; done
[ -d "$work/worker/orgs/mulford" ] && die "Mulford's copy is still on the machine"
got=$(curl -s -o /dev/null -w '%{http_code}' -H "Host: dashboard.mulford.test" "$WK/v1/health")
[ "$got" = 404 ] || die "Mulford's address answered $got"
ok "Mulford's copy, keys and secrets are deleted, and its address answers nothing"
got=$(curl -s -X POST -H "Authorization: Bearer $madmin" "$API/v1/datasources/office/test")
echo "$got" | grep -q 'worker \\"shared\\" does not serve mulford/main' ||
	die "Test on the platform, with no worker serving Mulford: $got"
ok "with no worker serving Mulford, Test on the platform says which worker to look at"

say "All good"
