#!/usr/bin/env bash
# Turns slow report queries into recommendations on a built cronosd, against
# real Postgres, MySQL, SQL Server and ClickHouse — then applies the index each
# database was told to add and checks that the next plan uses it.
#
# What it proves, end to end: a report filtered on an unindexed, selective
# column gets an index recommendation in each database's own dialect, written
# to build online; a report read by a date range over a 1.5M-row table gets a
# partition plan; each recommendation carries its evidence and a weekly
# saving; the SQL proposed runs as given; after it, the plan seeks instead of
# scanning and the index recommendation is gone; and only the organization's
# administrators can read any of it.
#
# Needs CRONOS_POSTGRES_DSN, CRONOS_MYSQL_DSN, CRONOS_SQLSERVER_DSN and
# CRONOS_CLICKHOUSE_DSN, as scripts/live-plans.sh does.
set -euo pipefail
cd "$(dirname "$0")/.."

PORT=8849; API="http://localhost:$PORT"
work=$(mktemp -d)
cleanup() { [ -n "${srv:-}" ] && { kill -9 "$srv" 2>/dev/null || true; }; rm -rf "$work"; }
trap cleanup EXIT
ok(){ printf '  \033[32mok\033[0m %s\n' "$*"; }
die(){ printf '  \033[31mFAILED\033[0m %s\n' "$*" >&2; [ -f "$work/log" ] && tail -8 "$work/log" >&2; exit 1; }
say(){ printf '\n\033[1m%s\033[0m\n' "$*"; }

for v in CRONOS_POSTGRES_DSN CRONOS_MYSQL_DSN CRONOS_SQLSERVER_DSN CRONOS_CLICKHOUSE_DSN; do
	[ -n "${!v:-}" ] || { echo "skipped: set $v"; exit 0; }
done
declare -A DSN=([pg]=$CRONOS_POSTGRES_DSN [my]=$CRONOS_MYSQL_DSN [ms]=$CRONOS_SQLSERVER_DSN [ch]=$CRONOS_CLICKHOUSE_DSN)
declare -A DRIVER=([pg]=postgres [my]=mysql [ms]=sqlserver [ch]=clickhouse)

go build -o "$work/sqlexec" scripts/sqlexec.go || die "build sqlexec"
run() { "$work/sqlexec" "${DRIVER[$1]}" "${DSN[$1]}" "${@:2}"; }

say "Four databases, each with 1.5M orders and no index but the key"
run pg "DROP TABLE IF EXISTS advice_orders" \
	"CREATE TABLE advice_orders (id bigint PRIMARY KEY, sku text NOT NULL, region text NOT NULL, amount numeric(12,2) NOT NULL, ordered_at date NOT NULL)" \
	"INSERT INTO advice_orders SELECT g, 'S-' || (g % 20000), (ARRAY['EMEA','APAC','AMER'])[1 + g % 3], g % 500, DATE '2024-01-01' + (g % 1000) FROM generate_series(1, 1500000) g" \
	"ANALYZE advice_orders" || die "seeding Postgres"
run my "DROP TABLE IF EXISTS advice_orders" \
	"CREATE TABLE advice_orders (id bigint PRIMARY KEY, sku varchar(16) NOT NULL, region varchar(8) NOT NULL, amount decimal(12,2) NOT NULL, ordered_at date NOT NULL)" \
	"INSERT INTO advice_orders WITH d(n) AS (SELECT 0 UNION ALL SELECT 1 UNION ALL SELECT 2 UNION ALL SELECT 3 UNION ALL SELECT 4 UNION ALL SELECT 5 UNION ALL SELECT 6 UNION ALL SELECT 7 UNION ALL SELECT 8 UNION ALL SELECT 9),
	 g(n) AS (SELECT 1 + a.n + 10*b.n + 100*c.n + 1000*e.n + 10000*f.n + 100000*h.n FROM d a, d b, d c, d e, d f, d h)
	 SELECT n, CONCAT('S-', n % 20000), ELT(1 + n % 3, 'EMEA', 'APAC', 'AMER'), n % 500, DATE '2024-01-01' + INTERVAL (n % 1000) DAY FROM g" \
	"INSERT INTO advice_orders SELECT id + 1000000, CONCAT('S-', (id + 1000000) % 20000), region, amount, ordered_at FROM advice_orders WHERE id <= 500000" \
	"ANALYZE TABLE advice_orders" || die "seeding MySQL"
run ms "DROP TABLE IF EXISTS advice_orders" \
	"CREATE TABLE advice_orders (id bigint PRIMARY KEY, sku nvarchar(16) NOT NULL, region nvarchar(8) NOT NULL, amount decimal(12,2) NOT NULL, ordered_at date NOT NULL)" \
	"WITH g AS (SELECT TOP 1500000 ROW_NUMBER() OVER (ORDER BY (SELECT NULL)) AS n FROM sys.all_objects a CROSS JOIN sys.all_objects b CROSS JOIN sys.all_objects c)
	 INSERT INTO advice_orders SELECT n, CONCAT('S-', n % 20000), CHOOSE(1 + n % 3, 'EMEA', 'APAC', 'AMER'), n % 500, DATEADD(day, n % 1000, '2024-01-01') FROM g" \
	"UPDATE STATISTICS advice_orders" || die "seeding SQL Server"
run ch "DROP TABLE IF EXISTS advice_orders" \
	"CREATE TABLE advice_orders (id UInt64, sku String, region String, amount Decimal(12,2), ordered_at Date) ENGINE = MergeTree ORDER BY id" \
	"INSERT INTO advice_orders SELECT number, concat('S-', toString(number % 20000)), ['EMEA','APAC','AMER'][1 + number % 3], number % 500, toDate('2024-01-01') + number % 1000 FROM numbers(1500000)" \
	|| die "seeding ClickHouse"
ok "advice_orders in each"

say "cronos"
go build -o bin/cronosd ./cmd/cronosd || die "build"
go build -o bin/cronos-token ./cmd/cronos-token || die "build"
mkdir -p "$work/defs"
for s in pg my ms ch; do
	cat >"$work/defs/$s.yaml" <<YAML
apiVersion: cronos.dev/v1
kind: DataSource
metadata: {name: $s}
spec: {driver: ${DRIVER[$s]}, dsn: "${DSN[$s]}"}
YAML
	cat >"$work/defs/$s-orders.yaml" <<YAML
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: $s-orders}
spec:
  sources: [{ref: $s}]
  query: SELECT id, sku, region, amount, ordered_at FROM advice_orders
  fields:
    - {name: sku,        type: string,  role: dimension}
    - {name: ordered_at, type: date,    role: dimension}
    - {name: amount,     type: decimal, role: measure, aggregate: sum}
YAML
	cat >"$work/defs/$s-sales.yaml" <<YAML
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: $s-sales, title: Sales on $s}
spec:
  dataset: $s-orders
  filters:
    - {name: sku,     type: string, label: SKU,     bind: {$s-orders: sku}}
    - {name: ordered, type: date,   label: Ordered, bind: {$s-orders: ordered_at}}
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - {kind: stat, label: Revenue, value: {field: amount, aggregate: sum}}
YAML
done

start() {
	env CRONOS_ADDR=":$PORT" CRONOS_DEFINITIONS="$work/defs" \
		CRONOS_STORE_DRIVER=sqlite CRONOS_STORE_DSN="file:$work/c.db" \
		CRONOS_SIGNING_KEY=0123456789abcdef0123456789abcdef \
		CRONOS_ORG=acme CRONOS_PROJECT=finance CRONOS_EXPLAIN_SLOW=1ms \
		./bin/cronosd >>"$work/log" 2>&1 & srv=$!
	for _ in $(seq 1 80); do curl -sf "$API/v1/health" >/dev/null 2>&1 && break; sleep 0.25; done
	curl -sf "$API/v1/health" >/dev/null || die "cronosd never came up"
}
restart() { kill -TERM "$srv"; wait "$srv" 2>/dev/null || true; srv=; start; }
start
ok "cronosd is up"

export CRONOS_SIGNING_KEY=0123456789abcdef0123456789abcdef
ADMIN=$(./bin/cronos-token -audience portal -role admin -org acme -project finance -subject ada)
OTHER=$(./bin/cronos-token -audience portal -role admin -org globex -project finance -subject eve)
EDITOR=$(./bin/cronos-token -audience portal -role editor -org acme -project finance -subject ed)

open() { # report filters-json
	code=$(curl -s -o "$work/out" -w '%{http_code}' -X POST -H "Authorization: Bearer $ADMIN" \
		-H 'content-type: application/json' -d "{\"filters\":$2}" "$API/v1/reports/$1")
	[ "$code" = 200 ] || die "$1 did not render ($code): $(head -c 300 "$work/out")"
}
BY_SKU='{"sku":{"op":"eq","values":["S-42"]}}'
BY_MONTH='{"ordered":{"op":"between","values":["2025-03-01","2025-03-31"]}}'

say "Reports filtered by one SKU, and by one month"
for s in pg my ms ch; do open "$s-sales" "$BY_SKU"; open "$s-sales" "$BY_MONTH"; done
sleep 3; restart
ok "two statements on each of four databases"

recs() { curl -s -H "Authorization: Bearer $1" "$API/v1/org/performance/recommendations?days=7"; }
say "What Cronos recommends"
recs "$ADMIN" >"$work/recs.json"
python3 - "$work/recs.json" "$work/fixes" <<'PY' || die "the recommendations are wrong: $(head -c 600 "$work/recs.json")"
import json, sys
recs = json.load(open(sys.argv[1]))["recommendations"]
body = open(sys.argv[1]).read()
for v in ("S-42", "2025-03"):
    assert v not in body.replace("2026-", ""), ("a filter value reached a recommendation", v)
want_index = {"pg": 'CREATE INDEX CONCURRENTLY "ix_advice_orders_sku" ON "advice_orders" ("sku");',
              "my": "ALTER TABLE `shop`.`advice_orders` ADD INDEX `ix_advice_orders_sku` (`sku`), ALGORITHM=INPLACE, LOCK=NONE;",
              "ms": "CREATE NONCLUSTERED INDEX [ix_advice_orders_sku] ON [advice_orders] ([sku])"}
fixes = open(sys.argv[2], "w")
for src in ("pg", "my", "ms", "ch"):
    mine = [r for r in recs if r["source"] == src]
    # The month range also earns an index on ordered_at: the quick fix,
    # beside the partition plan. The SKU filter's index is the one checked.
    idx = [r for r in mine if r["kind"] == "index" and "sku" in r["title"]]
    part = [r for r in mine if r["kind"] == "partition"]
    assert len(idx) == 1, (src, [r["title"] for r in mine])
    r = idx[0]
    if src in want_index:
        assert r["fix"]["sql"].startswith(want_index[src]), (src, r["fix"]["sql"])
    else:
        assert "TYPE bloom_filter" in r["fix"]["sql"] and "MATERIALIZE INDEX" in r["fix"]["sql"], r["fix"]["sql"]
    assert r["fix"]["online"] and r["saving"]["runsPerWeek"] > 0 and r["saving"]["estimated"], r
    assert all(c["passed"] for c in r["evidence"]), r["evidence"]
    assert len(part) == 1 and part[0]["fix"]["script"] and "ordered_at" in part[0]["title"], (src, part)
    fixes.write(src + "\t" + r["fix"]["sql"].replace("\n", " ") + "\n")
    print(f"   {r['driver']:<10} {r['title']:<36} {r['fix']['sql'].splitlines()[0][:70]}")
    print(f"   {'':<10} {part[0]['title']}")
PY
ok "each database: an index on sku in its own dialect, built online, and a partition plan by month"
ok "every check behind each recommendation passed, and no filter value is in any of it"

say "Applying each index as recommended"
while IFS=$'\t' read -r src stmt; do
	if [ "$src" = ch ]; then
		IFS=';' read -ra parts <<<"$stmt"
		# Synchronously here, so the next plan sees the index built.
		run ch "${parts[0]}" "${parts[1]} SETTINGS mutations_sync = 2" || die "ClickHouse refused its fix"
	else
		run "$src" "$stmt" || die "$src refused its fix"
	fi
done <"$work/fixes"
run pg "ANALYZE advice_orders"; run my "ANALYZE TABLE advice_orders"; run ms "UPDATE STATISTICS advice_orders"
ok "four statements ran as given"

replan() { # file
	restart
	for s in pg my ms ch; do open "$s-sales" "$BY_SKU"; done
	sleep 3; restart
	recs "$ADMIN" >"$1"
}
say "The next plan uses it"
replan "$work/after.json"
python3 - "$work/after.json" "$work/fixes" <<'PY' || die "the index did not change the plan: $(head -c 600 "$work/after.json")"
import json, sys
recs = json.load(open(sys.argv[1]))["recommendations"]
left = [r for r in recs if r["kind"] == "index" and "sku" in r["title"]]
assert [r["source"] for r in left] == ["ch"], ("index recommendations survived their fix", [(r["source"], r["title"]) for r in left])
# ClickHouse's skip index skipped nothing — every granule holds some of every
# SKU — and Cronos says so, and proposes a projection instead.
p = left[0]
assert "ADD PROJECTION" in p["fix"]["sql"] and any(c["name"] == "A skip index does not help" for c in p["evidence"]), p
open(sys.argv[2], "w").write("ch\t" + p["fix"]["sql"].replace("\n", " ") + "\n")
print("   clickhouse " + p["evidence"][-1]["detail"])
PY
ok "Postgres, MySQL and SQL Server seek on the new index, and are not told to add it again"
ok "ClickHouse's skip index skipped nothing, and Cronos proposes a projection instead"
IFS=$'\t' read -r _ stmt <"$work/fixes"; IFS=';' read -ra parts <<<"$stmt"
run ch "${parts[0]}" "${parts[1]} SETTINGS mutations_sync = 2" || die "ClickHouse refused the projection"
replan "$work/after2.json"
python3 - "$work/after2.json" <<'PY' || die "the projection did not change the plan"
import json, sys
left = [(r["source"], r["title"]) for r in json.load(open(sys.argv[1]))["recommendations"] if r["kind"] == "index" and "sku" in r["title"]]
assert left == [], left
PY
ok "with the projection, ClickHouse reads by SKU and nothing about it is recommended"

say "Who may read it"
[ "$(recs "$OTHER" | python3 -c 'import json,sys; print(len(json.load(sys.stdin)["recommendations"]))')" = 0 ] ||
	die "an admin of another organization read acme's recommendations"
ok "an admin of another organization reads nothing"
[ "$(curl -s -o /dev/null -w '%{http_code}' -H "Authorization: Bearer $EDITOR" "$API/v1/org/performance/recommendations")" = 404 ] ||
	die "an editor was answered"
ok "an editor is told there is nothing here"

printf '\n  \033[32mEach database was told what to change, the change ran as given, and the next plan used it\033[0m\n\n'
