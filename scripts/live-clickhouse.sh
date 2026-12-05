#!/usr/bin/env bash
#
# Runs a report against a real ClickHouse.
#
# ClickHouse is read through caduceus's native-protocol driver
# (caduceus-clickhouse). The portal offered a ClickHouse card long before any
# build could open one: it wrote the source as `driver: postgres` with a
# clickhouse:// URL, which no Postgres driver connects with. This proves the
# whole path on the built cronosd:
#
#   1. cronos opens a `driver: clickhouse` source at all
#   2. `?` binds where the compiler thinks it does, as a server-side parameter
#   3. toStartOfMonth buckets the months a person would expect
#   4. a Decimal comes back as a number the renderer can read, not as bytes
#   5. the histogram's and box plot's SQL — FLOOR, CASE, window functions —
#      runs in ClickHouse's own dialect
#
#   ./scripts/live-clickhouse.sh
#
# Uses the official clickhouse/clickhouse-server image. Leaves nothing behind.
set -euo pipefail
cd "$(dirname "$0")/.."

PORT=8843; API="http://localhost:$PORT"
DBPORT=19000
HTTPPORT=18123
PASSWORD='A-Strong-Passw0rd!'
work=$(mktemp -d)

cleanup() {
	[ -n "${srv:-}" ] && { kill -9 "$srv" 2>/dev/null || true; }
	[ -n "${started_db:-}" ] && { podman rm -f cronos-clickhouse >/dev/null 2>&1 || true; }
	rm -rf "$work" || true
	return 0
}
trap cleanup EXIT
ok(){ printf '  \033[32mok\033[0m %s\n' "$*"; }
die(){ printf '  \033[31mFAILED\033[0m %s\n' "$*" >&2; [ -f "$work/log" ] && tail -8 "$work/log" >&2; exit 1; }
say(){ printf '\n\033[1m%s\033[0m\n' "$*"; }

command -v podman >/dev/null 2>&1 || { echo "skipped: needs podman for a ClickHouse"; exit 0; }
curl -s -o /dev/null --max-time 1 "$API/" 2>/dev/null && die "something is already listening on $PORT"

DSN="clickhouse://default:${PASSWORD}@127.0.0.1:${DBPORT}/erp"
# Over the HTTP interface from here, not clickhouse-client inside the container:
# rootless podman, which is what CI runs, refuses `podman exec` into this image
# with "crun: cannot setresgid to 0", and the server answered fine all along.
# One request per statement, because the HTTP interface takes one at a time.
sql() {
	local stmt out=""
	while IFS= read -r -d ';' stmt || [ -n "$stmt" ]; do
		[ -z "${stmt//[[:space:]]/}" ] && continue
		out+=$(curl -sS --fail-with-body --max-time 10 -u "default:$PASSWORD" \
			--data-binary "$stmt" "http://127.0.0.1:$HTTPPORT/?database=erp") || return 1
	done <<<"$1"
	printf '%s\n' "$out"
}

say "ClickHouse"
started_db=yes
podman rm -f cronos-clickhouse >/dev/null 2>&1 || true
podman run -d --name cronos-clickhouse -p "$DBPORT:9000" -p "$HTTPPORT:8123" \
	-e CLICKHOUSE_PASSWORD="$PASSWORD" -e CLICKHOUSE_DB=erp \
	docker.io/clickhouse/clickhouse-server:latest >/dev/null
for _ in $(seq 1 120); do sql 'SELECT 1' >/dev/null 2>&1 && break; sleep 1; done
if ! sql 'SELECT 1' >/dev/null 2>&1; then
	# What it was doing, rather than only that it did not answer: the
	# container's state, its last words, and what asking it says.
	printf '  the container is: %s\n' "$(podman inspect -f '{{.State.Status}} {{.State.ExitCode}}' cronos-clickhouse 2>&1)" >&2
	printf '  and last said:\n' >&2
	podman logs --tail 30 cronos-clickhouse 2>&1 | sed 's/^/    /' >&2
	printf '  and asking it a question says:\n' >&2
	sql 'SELECT 1' 2>&1 | sed 's/^/    /' >&2
	die "ClickHouse never started answering"
fi
ok "running and answering"

# Three months, so a month bucket has something to be wrong about, and Decimal
# rather than a float, because that is what money is stored as.
sql "
DROP TABLE IF EXISTS invoices;
CREATE TABLE invoices (
  id String,
  customer_id String,
  total Decimal(12,2),
  issued_at Date
) ENGINE = MergeTree ORDER BY id;
INSERT INTO invoices VALUES
  ('i-1','c-1',100.50,'2026-01-15'),
  ('i-2','c-1', 49.50,'2026-01-20'),
  ('i-3','c-2',200.00,'2026-02-10'),
  ('i-4','c-2', 25.25,'2026-03-05'),
  ('i-5','c-1', 74.75,'2026-03-28');" >/dev/null
[ "$(sql 'SELECT COUNT(*) FROM invoices')" = 5 ] || die "the fixture is not there"
ok "erp.invoices, five rows across three months"

months=$(sql "SELECT toStartOfMonth(issued_at) AS m, SUM(total) FROM invoices GROUP BY m ORDER BY m" | tr '\t' ' ')
case "$months" in
*"2026-01-01 150"*) ok "toStartOfMonth buckets to the first of each month" ;;
*) die "January did not bucket to 150: $months" ;;
esac

say "cronos"
export CRONOS_SIGNING_KEY=0123456789abcdef0123456789abcdef
go build -o bin/cronosd ./cmd/cronosd || die "build"
go build -o bin/cronos-token ./cmd/cronos-token || die "build"

mkdir -p "$work/defs"
cat >"$work/defs/erp.yaml" <<YAML
apiVersion: cronos.dev/v1
kind: DataSource
metadata:
  name: erp
spec:
  driver: clickhouse
  dsn: "${DSN}"
YAML
cat >"$work/defs/invoices.yaml" <<'YAML'
apiVersion: cronos.dev/v1
kind: Dataset
metadata:
  name: invoices
spec:
  sources: [{ref: erp}]
  query: SELECT id, customer_id, total, issued_at FROM invoices
  fields:
    - {name: id,          type: string,  role: dimension}
    - {name: customer_id, type: string,  role: dimension}
    - {name: issued_at,   type: date,    role: dimension, label: Issued}
    - {name: total, type: decimal, role: measure, aggregate: sum, label: Amount}
YAML
cat >"$work/defs/billing.yaml" <<'YAML'
apiVersion: cronos.dev/v1
kind: Report
metadata:
  name: billing
  title: Billing
spec:
  dataset: invoices
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - kind: stat
          label: Total billed
          value: {field: total, aggregate: sum}
        - kind: chart
          chart: bar
          title: Billed by month
          x: {field: issued_at, grain: month}
          y: {field: total, aggregate: sum}
        # FLOOR and CASE for the bins, and window functions for the ranks:
        # the two statements a chart writes that bucketing does not.
        - kind: chart
          chart: histogram
          title: Invoice sizes
          x: {field: total}
        - kind: chart
          chart: boxplot
          title: Their spread
          y: {field: total}
YAML

env CRONOS_ADDR=":$PORT" CRONOS_DEFINITIONS="$work/defs" \
	CRONOS_STORE_DRIVER=sqlite CRONOS_STORE_DSN="file:$work/c.db" \
	CRONOS_SIGNING_KEY=0123456789abcdef0123456789abcdef \
	CRONOS_ORG=acme CRONOS_PROJECT=finance \
	./bin/cronosd >"$work/log" 2>&1 & srv=$!
for _ in $(seq 1 80); do curl -sf "$API/v1/health" >/dev/null 2>&1 && break; sleep 0.25; done
curl -sf "$API/v1/health" >/dev/null || { tail -8 "$work/log"; die "cronosd never came up"; }

grep -q 'driver=clickhouse' "$work/log" ||
	die "cronos did not open the ClickHouse source — check that the driver is registered"
[ "$(curl -s "$API/v1/metrics" | awk '/^cronos_datasources_unavailable /{print $2}')" = 0 ] ||
	die "the ClickHouse source could not be opened"
ok "opened the source and loaded the definitions"

TOK=$(./bin/cronos-token -audience portal -role admin -org acme -project finance -subject ada)
[ "$(curl -s -o /dev/null -w '%{http_code}' -X POST -H "Authorization: Bearer $TOK" \
	"$API/v1/datasources/erp/test")" = 200 ] || die "the connection test does not answer"
curl -s -X POST -H "Authorization: Bearer $TOK" "$API/v1/datasources/erp/test" |
	grep -q '"ok":true' || die "the connection test says the source is not reachable"
ok "the connection test passes"

say "A report"
body=$(curl -s --max-time 30 -X POST -H "Authorization: Bearer $TOK" \
	-H 'content-type: application/json' -d '{}' "$API/v1/reports/billing")

printf '%s' "$body" | python3 -c '
import json, sys
d = json.load(sys.stdin)
blocks = d.get("blocks")
if not blocks:
    print("REFUSED", d); raise SystemExit(1)

# The total, as a number rather than as the character codes a DECIMAL becomes
# when a driver hands back []byte and nobody turns it into what it is.
total = blocks[0]["value"]
digits = "".join(c for c in str(total) if c.isdigit() or c == ".")
if abs(float(digits) - 450.00) > 0.005:
    print("TOTAL", total); raise SystemExit(1)

months = [pt for b in blocks if b.get("series") for pt in b["series"]]
if len(months) != 3:
    print("MONTHS", months); raise SystemExit(1)
# January is two invoices summed, which is the arithmetic the dialect does and
# the one a wrong month boundary would break.
jan = next((m for m in months if "Jan" in str(m.get("label"))), None)
if jan is None or abs(float(jan["value"]) - 150.0) > 0.005:
    print("JANUARY", jan); raise SystemExit(1)

# Every invoice in a bin, and a box whose quartiles are in order.
hist = next((b for b in blocks if b.get("chart") == "histogram"), None)
if not hist or round(sum(float(x["value"]) for x in hist["bins"])) != 5:
    print("HISTOGRAM", hist); raise SystemExit(1)
box = next((b for b in blocks if b.get("chart") == "boxplot"), None)
if not box or box["boxes"][0]["n"] != 5 or not (
        box["boxes"][0]["low"] <= box["boxes"][0]["median"] <= box["boxes"][0]["high"]):
    print("BOXPLOT", box); raise SystemExit(1)
print("ok")' >/dev/null || die "the report is wrong: $(printf %s "$body" | head -c 2000)"
ok "renders, and the five invoices total 450.00 across three months"
ok "and they bin, and their quartiles rank, in ClickHouse's own SQL"

# A Decimal that arrived as bytes prints as a list of character codes, which is
# a number-shaped thing that is not the number.
printf '%s' "$body" | grep -q '\[49,' &&
	die "a Decimal came back as bytes rather than as a number"
ok "and the Decimal survived as a number rather than as bytes"

printf '\n  \033[32mClickHouse is read through caduceus, end to end\033[0m\n\n'
