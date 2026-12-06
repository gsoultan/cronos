#!/usr/bin/env bash
# Reads how each kind of database planned a slow report query, on a built
# cronosd against real Postgres, MySQL, SQL Server and ClickHouse.
#
# What it proves, end to end: a report query slower than CRONOS_EXPLAIN_SLOW
# has its plan read through the same executor that ran it; each database's
# plan comes back as a full scan of the table on the filtered column, with the
# table's size and indexes; SQL Server's own missing-index hint is kept; no
# value a reader filtered on is stored; a statement is read once, not on every
# open; and only the organization's administrators can read any of it.
#
# Needs CRONOS_POSTGRES_DSN, CRONOS_MYSQL_DSN, CRONOS_SQLSERVER_DSN and
# CRONOS_CLICKHOUSE_DSN, in the forms the live tests of
# internal/adapter/driver/explain take. Those tests seed explain_orders in each.
set -euo pipefail
cd "$(dirname "$0")/.."

PORT=8848; API="http://localhost:$PORT"
work=$(mktemp -d)
cleanup() { [ -n "${srv:-}" ] && { kill -9 "$srv" 2>/dev/null || true; }; rm -rf "$work"; }
trap cleanup EXIT
ok(){ printf '  \033[32mok\033[0m %s\n' "$*"; }
die(){ printf '  \033[31mFAILED\033[0m %s\n' "$*" >&2; [ -f "$work/log" ] && tail -8 "$work/log" >&2; exit 1; }
say(){ printf '\n\033[1m%s\033[0m\n' "$*"; }

for v in CRONOS_POSTGRES_DSN CRONOS_MYSQL_DSN CRONOS_SQLSERVER_DSN CRONOS_CLICKHOUSE_DSN; do
	[ -n "${!v:-}" ] || { echo "skipped: set $v"; exit 0; }
done

say "Four databases, each with explain_orders and an index on customer_id only"
go test -count=1 -run 'Postgres|MySQL|SQLServer|ClickHouse' ./internal/adapter/driver/explain/ >/dev/null || die "seeding"
ok "seeded by the explain package's live tests"

say "cronos"
go build -o bin/cronosd ./cmd/cronosd || die "build"
go build -o bin/cronos-token ./cmd/cronos-token || die "build"
mkdir -p "$work/defs"
source_yaml() { # name driver dsn
	cat >"$work/defs/$1.yaml" <<YAML
apiVersion: cronos.dev/v1
kind: DataSource
metadata: {name: $1}
spec: {driver: $2, dsn: "$3"}
YAML
	cat >"$work/defs/$1-orders.yaml" <<YAML
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: $1-orders}
spec:
  sources: [{ref: $1}]
  query: SELECT id, customer_id, region, amount FROM explain_orders
  fields:
    - {name: region,      type: string,  role: dimension}
    - {name: customer_id, type: integer, role: dimension}
    - {name: amount,      type: decimal, role: measure, aggregate: sum}
YAML
	cat >"$work/defs/$1-sales.yaml" <<YAML
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: $1-sales, title: Sales on $1}
spec:
  dataset: $1-orders
  filters:
    - {name: region, type: string, label: Region, bind: {$1-orders: region}}
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - {kind: stat, label: Revenue, value: {field: amount, aggregate: sum}}
YAML
}
source_yaml pg postgres "$CRONOS_POSTGRES_DSN"
source_yaml my mysql "$CRONOS_MYSQL_DSN"
source_yaml ms sqlserver "$CRONOS_SQLSERVER_DSN"
source_yaml ch clickhouse "$CRONOS_CLICKHOUSE_DSN"

env CRONOS_ADDR=":$PORT" CRONOS_DEFINITIONS="$work/defs" \
	CRONOS_STORE_DRIVER=sqlite CRONOS_STORE_DSN="file:$work/c.db" \
	CRONOS_SIGNING_KEY=0123456789abcdef0123456789abcdef \
	CRONOS_ORG=acme CRONOS_PROJECT=finance CRONOS_EXPLAIN_SLOW=1ms \
	./bin/cronosd >>"$work/log" 2>&1 & srv=$!
for _ in $(seq 1 80); do curl -sf "$API/v1/health" >/dev/null 2>&1 && break; sleep 0.25; done
curl -sf "$API/v1/health" >/dev/null || die "cronosd never came up"
ok "cronosd is up, reading the plan of anything slower than a millisecond"

export CRONOS_SIGNING_KEY=0123456789abcdef0123456789abcdef
ADMIN=$(./bin/cronos-token -audience portal -role admin -org acme -project finance -subject ada)
OTHER=$(./bin/cronos-token -audience portal -role admin -org globex -project finance -subject eve)
VIEWER=$(./bin/cronos-token -audience portal -role viewer -org acme -project finance -subject vic)

open() { # report
	code=$(curl -s -o "$work/out" -w '%{http_code}' -X POST -H "Authorization: Bearer $ADMIN" \
		-H 'content-type: application/json' -d '{"filters":{"region":{"op":"eq","values":["EMEA"]}}}' "$API/v1/reports/$1")
	[ "$code" = 200 ] || die "$1 did not render ($code): $(head -c 300 "$work/out")"
}
say "Opening each report, filtered to EMEA"
for s in pg my ms ch; do open "$s-sales"; done
sleep 2
ok "four reports, one per database"

say "A clean restart flushes the timings"
kill -TERM "$srv"; wait "$srv" 2>/dev/null || true; srv=
env CRONOS_ADDR=":$PORT" CRONOS_DEFINITIONS="$work/defs" \
	CRONOS_STORE_DRIVER=sqlite CRONOS_STORE_DSN="file:$work/c.db" \
	CRONOS_SIGNING_KEY=0123456789abcdef0123456789abcdef \
	CRONOS_ORG=acme CRONOS_PROJECT=finance CRONOS_EXPLAIN_SLOW=1ms \
	./bin/cronosd >>"$work/log" 2>&1 & srv=$!
for _ in $(seq 1 80); do curl -sf "$API/v1/health" >/dev/null 2>&1 && break; sleep 0.25; done
ok "up again"

say "What each database said"
curl -s -H "Authorization: Bearer $ADMIN" "$API/v1/org/performance/queries?days=7" >"$work/queries.json"
python3 - "$work/queries.json" "$API" "$ADMIN" "$work/plans.json" <<'PY' || die "the plans are wrong"
import json, sys, urllib.request
queries = json.load(open(sys.argv[1]))["queries"]
api, token, out = sys.argv[2], sys.argv[3], sys.argv[4]
assert len(queries) == 4, queries
plans = {}
for fp in {q["fingerprint"] for q in queries}:
    req = urllib.request.Request(f"{api}/v1/org/performance/plans/{fp}",
                                 headers={"Authorization": f"Bearer {token}"})
    body = urllib.request.urlopen(req).read().decode()
    assert "EMEA" not in body, ("a filtered value was stored", body[:400])
    for p in json.loads(body)["plans"]:
        assert p["source"] not in plans, ("one plan per statement and source", p["source"])
        plans[p["source"]] = p
assert sorted(plans) == ["ch", "ms", "my", "pg"], sorted(plans)
json.dump(plans, open(out, "w"))
for src, p in sorted(plans.items()):
    assert not p.get("error"), (src, p.get("error"))
    scan = next(n for n in p["nodes"] if n.get("table", "").lower() == "explain_orders")
    table = next(t for t in p["tables"] if t["name"].lower() == "explain_orders")
    assert scan["full"], (src, scan)
    assert table["rows"] > 1000, (src, table)
    if src != "ch":
        assert "region" in scan.get("columns", []), (src, scan)
        assert any(i["columns"] == ["customer_id"] for i in table.get("indexes", [])), (src, table)
    else:
        assert scan["granulesRead"] == scan["granulesTotal"] > 0, scan
        assert table["sortKey"] and table["partitionKey"], table
    extra = ""
    if src == "ms":
        assert p["missing"][0]["equality"] == ["region"], p.get("missing")
        extra = f"; SQL Server suggests an index on {p['missing'][0]['equality']}"
    if src == "ch":
        extra = f"; read {scan['granulesRead']} of {scan['granulesTotal']} granules"
    print(f"   {p['driver']:<10} {scan['op']:<22} {table['rows']:>7} rows  on {scan.get('columns') or scan.get('condition')}{extra}")
PY
ok "each database's plan: a full scan of explain_orders on the region filter"
ok "SQL Server's own missing-index hint is kept"
ok "no value a reader filtered on is stored"

say "A statement is read once, not on every open"
fp=$(python3 -c 'import json,sys; print([q["fingerprint"] for q in json.load(open(sys.argv[1]))["queries"] if q["source"]=="pg"][0])' "$work/queries.json")
readat() { curl -s -H "Authorization: Bearer $ADMIN" "$API/v1/org/performance/plans/$fp?source=pg" |
	python3 -c 'import json,sys; p=json.load(sys.stdin)["plans"]; assert len(p)==1 and p[0]["source"]=="pg", p; print(p[0]["readAt"])'; }
# What has been read is remembered in memory, so the first slow run after a
# restart reads its plan again: once per statement per restart.
open pg-sales; sleep 1
first=$(readat)
for _ in 1 2 3; do open pg-sales; done
sleep 1
again=$(readat)
[ "$first" = "$again" ] || die "the plan was read again: $first then $again"
ok "three more opens, the same plan from $first"

say "Who may read it"
n=$(curl -s -H "Authorization: Bearer $OTHER" "$API/v1/org/performance/plans/$fp" | python3 -c 'import json,sys; print(len(json.load(sys.stdin)["plans"]))')
[ "$n" = 0 ] || die "an admin of another organization read acme's plans"
ok "an admin of another organization reads nothing"
[ "$(curl -s -o /dev/null -w '%{http_code}' -H "Authorization: Bearer $VIEWER" "$API/v1/org/performance/plans/$fp")" = 404 ] ||
	die "a viewer was answered"
ok "a viewer is told there is nothing here"

printf '\n  \033[32mEach database said how it ran the slow query, and nothing a reader asked about was kept\033[0m\n\n'
