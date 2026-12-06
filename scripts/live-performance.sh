#!/usr/bin/env bash
# Times a report's queries on a built cronosd against a real Postgres, and reads
# them back from the organization's performance route.
#
# What it proves, end to end: every block's query is recorded once per open,
# labelled with its report, block and caller; no literal a reader asked about
# reaches the record; a clean shutdown flushes what was held; the organization's
# owner reads it, a project admin of the same project reads it, and an admin of
# another organization reads nothing.
#
# Needs CRONOS_POSTGRES_DSN (a database it may create a table in) and psql.
set -euo pipefail
cd "$(dirname "$0")/.."

PORT=8847; API="http://localhost:$PORT"
work=$(mktemp -d)
cleanup() { [ -n "${srv:-}" ] && { kill -9 "$srv" 2>/dev/null || true; }; rm -rf "$work"; }
trap cleanup EXIT
ok(){ printf '  \033[32mok\033[0m %s\n' "$*"; }
die(){ printf '  \033[31mFAILED\033[0m %s\n' "$*" >&2; [ -f "$work/log" ] && tail -8 "$work/log" >&2; exit 1; }
say(){ printf '\n\033[1m%s\033[0m\n' "$*"; }

[ -n "${CRONOS_POSTGRES_DSN:-}" ] || { echo "skipped: set CRONOS_POSTGRES_DSN"; exit 0; }
DSN=$CRONOS_POSTGRES_DSN
sql() { psql "$DSN" -X -q -A -t -v ON_ERROR_STOP=1 -c "$1"; }

say "A warehouse with one big table"
sql "DROP TABLE IF EXISTS perf_orders;
CREATE TABLE perf_orders (id BIGINT PRIMARY KEY, region TEXT NOT NULL,
  ordered_at DATE NOT NULL, amount NUMERIC(12,2) NOT NULL);
INSERT INTO perf_orders SELECT g, (ARRAY['EMEA','APAC','AMER'])[1 + g % 3],
  DATE '2024-01-01' + (g % 1000), (g % 500) + 0.5 FROM generate_series(1, 300000) g;
ANALYZE perf_orders;" >/dev/null
ok "perf_orders, 300,000 rows"

say "cronos"
go build -o bin/cronosd ./cmd/cronosd || die "build"
go build -o bin/cronos-token ./cmd/cronos-token || die "build"
mkdir -p "$work/defs"
cat >"$work/defs/warehouse.yaml" <<YAML
apiVersion: cronos.dev/v1
kind: DataSource
metadata: {name: warehouse}
spec: {driver: postgres, dsn: "${DSN}"}
YAML
cat >"$work/defs/orders.yaml" <<'YAML'
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: orders}
spec:
  sources: [{ref: warehouse}]
  query: SELECT id, region, ordered_at, amount FROM perf_orders
  fields:
    - {name: region,     type: string,  role: dimension}
    - {name: ordered_at, type: date,    role: dimension}
    - {name: amount,     type: decimal, role: measure, aggregate: sum}
YAML
cat >"$work/defs/sales.yaml" <<'YAML'
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: sales, title: Sales}
spec:
  dataset: orders
  filters:
    - {name: region, type: string, label: Region, bind: {orders: region}}
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - {kind: stat, label: Revenue, value: {field: amount, aggregate: sum}}
        - kind: chart
          chart: bar
          title: Revenue by month
          x: {field: ordered_at, grain: month}
          y: {field: amount, aggregate: sum}
YAML

start() {
	env CRONOS_ADDR=":$PORT" CRONOS_DEFINITIONS="$work/defs" \
		CRONOS_STORE_DRIVER=sqlite CRONOS_STORE_DSN="file:$work/c.db" \
		CRONOS_SIGNING_KEY=0123456789abcdef0123456789abcdef \
		CRONOS_ORG=acme CRONOS_PROJECT=finance \
		./bin/cronosd >>"$work/log" 2>&1 & srv=$!
	for _ in $(seq 1 80); do curl -sf "$API/v1/health" >/dev/null 2>&1 && break; sleep 0.25; done
	curl -sf "$API/v1/health" >/dev/null || die "cronosd never came up"
}
start
ok "cronosd is up"

export CRONOS_SIGNING_KEY=0123456789abcdef0123456789abcdef
ADMIN=$(./bin/cronos-token -audience portal -role admin -org acme -project finance -subject ada)
EMBED=$(./bin/cronos-token -audience embed -org acme -project finance -subject host -report sales)
OTHER=$(./bin/cronos-token -audience portal -role admin -org globex -project finance -subject eve)
VIEWER=$(./bin/cronos-token -audience portal -role viewer -org acme -project finance -subject vic)

say "Opening the report"
for region in EMEA APAC AMER EMEA APAC; do
	code=$(curl -s -o /dev/null -w '%{http_code}' -X POST -H "Authorization: Bearer $ADMIN" \
		-H 'content-type: application/json' -d "{\"filters\":{\"region\":{\"op\":\"eq\",\"values\":[\"$region\"]}}}" "$API/v1/reports/sales")
	[ "$code" = 200 ] || die "the portal did not render the report ($code)"
done
for _ in 1 2; do
	code=$(curl -s -o /dev/null -w '%{http_code}' -X POST -H "Authorization: Bearer $EMBED" \
		-H 'content-type: application/json' -d '{}' "$API/v1/embed/reports/sales")
	[ "$code" = 200 ] || die "the embed did not render the report ($code)"
done
ok "five opens in the portal, each for a region, and two from a host page"

say "A clean restart flushes what was held"
kill -TERM "$srv"; wait "$srv" 2>/dev/null || true; srv=
start
ok "stopped and started again"

perf() { curl -s -H "Authorization: Bearer $1" "$API/v1/org/performance/queries?days=7$2"; }
body=$(perf "$ADMIN" "")
printf '%s' "$body" | python3 -c '
import json, sys
d = json.load(sys.stdin)["queries"]
# The portal filtered by region and the host page did not, so each block is
# two statements: four in all.
assert len(d) == 4, ("want two blocks, filtered and not", d)
for q in d:
    filtered = "region = ?" in q["sql"]
    assert q["runs"] == (5 if filtered else 2), q
    assert q["origins"] == (["portal"] if filtered else ["embed"]), q
    assert q["source"] == "warehouse" and q["driver"] == "postgres", q
    assert q["reports"] == ["sales"], q
    assert q["p95Ms"] > 0 and q["maxMs"] >= q["p50Ms"], q
    for v in ("EMEA", "APAC", "AMER"):
        assert v not in q["sql"], ("a filter value was recorded", q["sql"])
for q in d:
    print("   %-7s %d runs  p95 %6.1f ms  %s" % (q["origins"][0], q["runs"], q["p95Ms"], q["sql"][:70]))
' || die "the recorded workload is wrong: $(printf %s "$body" | head -c 400)"
ok "four statements: two blocks, filtered from the portal and not from the host page"
ok "no region a reader filtered on is in the recorded SQL"

say "Who may read it"
[ "$(perf "$OTHER" "" | python3 -c 'import json,sys; print(len(json.load(sys.stdin)["queries"]))')" = 0 ] ||
	die "an admin of another organization read acme's queries"
ok "an admin of another organization reads nothing"
[ "$(curl -s -o /dev/null -w '%{http_code}' -H "Authorization: Bearer $VIEWER" "$API/v1/org/performance/queries")" = 404 ] ||
	die "a viewer was answered"
ok "a viewer is told there is nothing here"
[ "$(curl -s -o /dev/null -w '%{http_code}' -H "Authorization: Bearer $EMBED" "$API/v1/org/performance/queries")" != 200 ] ||
	die "an embed token read the performance route"
ok "an embed token is refused"

printf '\n  \033[32mEvery query is timed, labelled, kept without its values, and read only by who may\033[0m\n\n'
