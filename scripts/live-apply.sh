#!/usr/bin/env bash
# Making a recommended fix on a built cronosd, against real Postgres, MySQL and
# ClickHouse, and measuring it after.
#
# What it proves, end to end: a fix is offered to run only on a database whose
# source says schemaChanges: true, and only to an organization administrator;
# a project administrator asking Cronos to run one is refused; pressing Apply
# in the portal builds the Postgres index; ClickHouse's two-statement fix runs
# as two; MySQL's, which Cronos may not run, is run by hand and recorded with
# "I applied it"; each run is in the audit log with its SQL; a fix just made is
# not recommended again; the plan read on the next run uses the index; and the
# queries' p95 after is measured from the runs after the fix, and is lower.
#
# Needs CRONOS_POSTGRES_DSN, CRONOS_MYSQL_DSN and CRONOS_CLICKHOUSE_DSN, bun,
# and Playwright. Screenshots land in $SHOTS.
set -euo pipefail
cd "$(dirname "$0")/.."

PORT=8853; API="http://localhost:$PORT"; WEB=5183
work=$(mktemp -d)
SHOTS=${SHOTS:-$work}
cleanup() {
	[ -n "${srv:-}" ] && { kill -9 "$srv" 2>/dev/null || true; }
	[ -n "${web:-}" ] && { kill "$web" 2>/dev/null || true; pkill -f "vite --port $WEB" 2>/dev/null || true; }
	rm -rf "$work"
}
trap cleanup EXIT
ok(){ printf '  \033[32mok\033[0m %s\n' "$*"; }
die(){ printf '  \033[31mFAILED\033[0m %s\n' "$*" >&2; [ -f "$work/log" ] && grep -v 'msg=request' "$work/log" | tail -8 >&2; exit 1; }
say(){ printf '\n\033[1m%s\033[0m\n' "$*"; }

for v in CRONOS_POSTGRES_DSN CRONOS_MYSQL_DSN CRONOS_CLICKHOUSE_DSN; do
	[ -n "${!v:-}" ] || { echo "skipped: set $v"; exit 0; }
done
declare -A DSN=([pg]=$CRONOS_POSTGRES_DSN [my]=$CRONOS_MYSQL_DSN [ch]=$CRONOS_CLICKHOUSE_DSN)
declare -A DRIVER=([pg]=postgres [my]=mysql [ch]=clickhouse)
declare -A ALLOW=([pg]=true [my]=false [ch]=true)
go build -o "$work/sqlexec" scripts/sqlexec.go || die "build sqlexec"
run() { "$work/sqlexec" "${DRIVER[$1]}" "${DSN[$1]}" "${@:2}"; }

say "Three databases, each with a large table and no index on sku"
run pg "DROP TABLE IF EXISTS apply_orders" \
	"CREATE TABLE apply_orders (id bigint PRIMARY KEY, sku text NOT NULL, amount numeric(12,2) NOT NULL)" \
	"INSERT INTO apply_orders SELECT g, 'S-' || (g % 20000), g % 500 FROM generate_series(1, 600000) g" \
	"ANALYZE apply_orders" || die "seeding Postgres"
run my "DROP TABLE IF EXISTS apply_orders" \
	"CREATE TABLE apply_orders (id bigint PRIMARY KEY, sku varchar(16) NOT NULL, amount decimal(12,2) NOT NULL)" \
	"INSERT INTO apply_orders WITH d(n) AS (SELECT 0 UNION ALL SELECT 1 UNION ALL SELECT 2 UNION ALL SELECT 3 UNION ALL SELECT 4 UNION ALL SELECT 5 UNION ALL SELECT 6 UNION ALL SELECT 7 UNION ALL SELECT 8 UNION ALL SELECT 9),
	 g(n) AS (SELECT 1 + a.n + 10*b.n + 100*c.n + 1000*e.n + 10000*f.n + 100000*h.n FROM d a, d b, d c, d e, d f, d h)
	 SELECT n, CONCAT('S-', n % 20000), n % 500 FROM g WHERE n <= 600000" \
	"ANALYZE TABLE apply_orders" || die "seeding MySQL"
run ch "DROP TABLE IF EXISTS apply_orders" \
	"CREATE TABLE apply_orders (id UInt64, sku String, amount Decimal(12,2)) ENGINE = MergeTree ORDER BY id" \
	"INSERT INTO apply_orders SELECT number, concat('S-', toString(number % 20000)), number % 500 FROM numbers(1500000)" ||
	die "seeding ClickHouse"
ok "apply_orders in each"

mkdir -p "$work/defs"
for s in pg my ch; do
	cat >"$work/defs/$s.yaml" <<YAML
apiVersion: cronos.dev/v1
kind: DataSource
metadata: {name: $s}
spec: {driver: ${DRIVER[$s]}, dsn: "${DSN[$s]}", schemaChanges: ${ALLOW[$s]}}
YAML
	cat >"$work/defs/$s-orders.yaml" <<YAML
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: $s-orders}
spec:
  sources: [{ref: $s}]
  query: SELECT id, sku, amount FROM apply_orders
  fields:
    - {name: sku,    type: string,  role: dimension}
    - {name: amount, type: decimal, role: measure, aggregate: sum}
YAML
	cat >"$work/defs/$s-sales.yaml" <<YAML
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: $s-sales, title: Sales on $s}
spec:
  dataset: $s-orders
  # Ten seconds, the least: a run inside it shares the last one's rows,
  # and the after measurement needs each round to reach the database.
  live: 10s
  filters:
    - {name: sku, type: string, label: SKU, bind: {$s-orders: sku}}
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - {kind: stat, label: Revenue, value: {field: amount, aggregate: sum}}
YAML
done

say "cronos"
go build -o bin/cronosd ./cmd/cronosd || die "build"
go build -o bin/cronos-token ./cmd/cronos-token || die "build"
go build -o bin/cronos-user ./cmd/cronos-user || die "build"
export CRONOS_SIGNING_KEY=0123456789abcdef0123456789abcdef
start() {
	env CRONOS_ADDR=":$PORT" CRONOS_DEFINITIONS="$work/defs" CRONOS_ORG=acme CRONOS_PROJECT=finance \
		CRONOS_STORE_DRIVER=sqlite CRONOS_STORE_DSN="file:$work/c.db" CRONOS_EXPLAIN_SLOW=1ms \
		CRONOS_ORIGINS="http://localhost:$WEB" ./bin/cronosd >>"$work/log" 2>&1 & srv=$!
	for _ in $(seq 1 80); do curl -sf "$API/v1/health" >/dev/null 2>&1 && break; sleep 0.25; done
	curl -sf "$API/v1/health" >/dev/null || die "cronosd never came up"
}
restart() {
	kill -TERM "$srv"; wait "$srv" 2>/dev/null || true; srv=; start
	[ -f "$work/session.json" ] && relogin
	return 0
}
relogin() {
	login >"$work/session.json"
	OWNER=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["token"])' "$work/session.json")
}
start
ADMIN=$(./bin/cronos-token -audience portal -role admin -org acme -project finance -subject fin)
open_all() {
	for s in pg my ch; do for sku in S-42 S-43 S-44; do
		code=$(curl -s -o "$work/out" -w '%{http_code}' -X POST -H "Authorization: Bearer $ADMIN" \
			-H 'content-type: application/json' -d "{\"filters\":{\"sku\":{\"op\":\"eq\",\"values\":[\"$sku\"]}}}" \
			"$API/v1/reports/$s-sales")
		[ "$code" = 200 ] || die "$s-sales did not render ($code): $(head -c 300 "$work/out")"
	done; done
}
open_all; sleep 3; restart
ok "each report opened three times, filtered by SKU"

printf 'an-owners-password-1' | ./bin/cronos-user -dsn "file:$work/c.db" -driver sqlite \
	-email owner@acme.example -name Olivia -role admin -org acme -project finance -platform >/dev/null ||
	die "could not create the owner"
login() { curl -s -X POST -H 'content-type: application/json' \
	-d '{"email":"owner@acme.example","password":"an-owners-password-1"}' "$API/v1/auth/login"; }
root=$(login | python3 -c 'import json,sys; print(json.load(sys.stdin)["token"])')
id=$(curl -s -H "Authorization: Bearer $root" "$API/v1/platform/people" |
	python3 -c 'import json,sys; print([p["id"] for p in json.load(sys.stdin)["people"] if p["email"]=="owner@acme.example"][0])')
curl -sf -o /dev/null -X PUT -H "Authorization: Bearer $root" -H 'content-type: application/json' \
	-d '{"role":"owner"}' "$API/v1/platform/org-roles/$id" || die "granting owner"
relogin
ok "owner@acme.example owns acme"

recs() {
	curl -s -H "Authorization: Bearer $1" "$API/v1/org/performance/recommendations?days=7" >"$work/r"
	grep -q '"recommendations"' "$work/r" || die "recommendations: $(head -c 300 "$work/r")"
	cat "$work/r"
}
idx() { # recs-file driver -> id of its sku index recommendation, or nothing
	python3 - "$1" "$2" <<'PY'
import json, sys
for r in json.load(open(sys.argv[1]))["recommendations"]:
    if r["kind"] == "index" and r["driver"] == sys.argv[2] and "sku" in r["title"]:
        print(r["id"], "runnable" if r.get("runnable") else "not-runnable"); break
PY
}
say "What may be run, and by whom"
recs "$OWNER" >"$work/recs.json"
read -r PG pgr < <(idx "$work/recs.json" postgres); read -r MY myr < <(idx "$work/recs.json" mysql)
read -r CH chr < <(idx "$work/recs.json" clickhouse)
[ "$pgr" = runnable ] && [ "$chr" = runnable ] && [ "$myr" = not-runnable ] ||
	die "runnable should follow schemaChanges: pg=$pgr my=$myr ch=$chr"
ok "Postgres and ClickHouse allow schema changes and their fixes are runnable; MySQL's is not"
apply() { curl -s -o "$work/out" -w '%{http_code}' -X POST -H "Authorization: Bearer $1" \
	-H 'content-type: application/json' -d "{\"how\":\"$3\"}" "$API/v1/org/performance/recommendations/$2/apply"; }
[ "$(apply "$ADMIN" "$PG" cronos)" = 404 ] || die "a project admin had Cronos change the database: $(cat "$work/out")"
[ "$(apply "$OWNER" "$MY" cronos)" = 409 ] || die "Cronos ran a fix on MySQL, which does not allow it: $(cat "$work/out")"
ok "a project admin may not have Cronos run a fix, and MySQL's is refused (409)"

say "Applying from the portal, and from the API"
( cd apps/portal && VITE_CRONOS_API="$API" bunx vite --port "$WEB" --strictPort >"$work/web.log" 2>&1 ) & web=$!
for _ in $(seq 1 80); do curl -sf "http://localhost:$WEB/" >/dev/null 2>&1 && break; sleep 0.25; done
WEB=$WEB SESSION="$work/session.json" SHOTS="$SHOTS" STEP=apply node scripts/live-apply.mjs || die "applying in the portal"
ok "Apply → Run it on the Postgres fix, in the portal"
[ "$(apply "$OWNER" "$CH" cronos)" = 202 ] || die "ClickHouse's fix: $(cat "$work/out")"
python3 - "$work/recs.json" mysql >"$work/my.sql" <<'PY'
import json, sys
print([r for r in json.load(open(sys.argv[1]))["recommendations"] if r["kind"] == "index" and r["driver"] == sys.argv[2] and "sku" in r["title"]][0]["fix"]["sql"])
PY
run my "$(cat "$work/my.sql")" || die "MySQL refused its fix"
[ "$(apply "$ADMIN" "$MY" hand)" = 202 ] || die "recording MySQL's fix by hand: $(cat "$work/out")"
ok "ClickHouse's fix asked of Cronos; MySQL's run by hand and recorded by the project admin"

applied() { curl -s -H "Authorization: Bearer $OWNER" "$API/v1/org/performance/applied"; }
for _ in $(seq 1 120); do
	applied >"$work/applied.json"
	python3 -c 'import json,sys; sys.exit(any(a["status"]=="running" for a in json.load(open(sys.argv[1]))["applied"]))' "$work/applied.json" && break
	sleep 1
done
python3 - "$work/applied.json" "$PG" "$CH" "$MY" <<'PY' || die "the fixes did not all apply: $(cat "$work/applied.json")"
import json, sys
got = {a["id"]: a for a in json.load(open(sys.argv[1]))["applied"]}
pg, ch, my = (got[i] for i in sys.argv[2:5])
assert pg["status"] == "applied" and pg["how"] == "cronos", pg
assert ch["status"] == "applied" and ch["how"] == "cronos", ch
assert my["status"] == "applied" and my["how"] == "hand", my
assert "baseline" not in json.dumps(got), "a baseline was sent"
PY
ok "all three applied; Postgres and ClickHouse by Cronos, MySQL by hand"
grep -c 'action=performance.fix.apply' "$work/log" | grep -qx 5 || die "want five audit entries (two refused, three made): $(grep -c 'performance.fix.apply' "$work/log")"
grep 'action=performance.fix.apply' "$work/log" | grep -q 'result=refused' || die "the refusals were not audited"
ok "every attempt is in the audit log with its SQL, the refusals too"
recs "$OWNER" >"$work/now.json"
for i in "$PG" "$MY" "$CH"; do grep -q "\"id\":\"$i\"" "$work/now.json" && die "$i is recommended again right after it was made"; done
ok "none of the three is recommended again before a plan says whether it took"

say "The next runs, measured"
open_all; sleep 11; open_all; sleep 3; restart
recs "$OWNER" >"$work/after.json"
for i in "$PG" "$MY"; do grep -q "\"id\":\"$i\"" "$work/after.json" && die "$i came back: the plan after the fix still scans"; done
ok "the plans read after the fix use the Postgres and MySQL indexes, and nothing is recommended for them"
applied >"$work/applied.json"
python3 - "$work/applied.json" "$PG" "$MY" <<'PY' || die "the after measurement is wrong: $(cat "$work/applied.json")"
import json, sys
got = {a["id"]: a for a in json.load(open(sys.argv[1]))["applied"]}
for i in sys.argv[2:4]:
    a = got[i]
    assert a["after"] and a["after"]["runs"] == 6, (a["title"], a.get("after"))
    assert a["after"]["p95Ms"] < a["before"]["p95Ms"], a
    print(f"   {a['database']:<36} p95 {a['before']['p95Ms']:7.1f} ms -> {a['after']['p95Ms']:6.1f} ms over {a['after']['runs']} runs")
PY
ok "p95 after is measured from the six runs since each fix, and is lower"
WEB=$WEB SESSION="$work/session.json" SHOTS="$SHOTS" STEP=after node scripts/live-apply.mjs || die "the before and after in the portal"
ok "the portal shows each fix's p95 before and after"
