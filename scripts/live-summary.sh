#!/usr/bin/env bash
# The summary recommendation on a built cronosd, against real Postgres and
# MySQL, followed through to the summary in use.
#
# What it proves, end to end: a report readers open often, which sums a large
# quiet table to one row, is offered a summary grouped by its filter; the
# offer is a script to review, never run by Cronos; a table just written to
# is not offered one, because a summary of it would be behind already; the
# script runs on Postgres as written, its refresh too; and once the report
# reads the summary, it opens far faster and the offer is gone.
#
# Needs CRONOS_POSTGRES_DSN and CRONOS_MYSQL_DSN, bun, and Playwright.
# Screenshots land in $SHOTS.
set -euo pipefail
cd "$(dirname "$0")/.."

PORT=8855; API="http://localhost:$PORT"; WEB=5185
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

for v in CRONOS_POSTGRES_DSN CRONOS_MYSQL_DSN; do
	[ -n "${!v:-}" ] || { echo "skipped: set $v"; exit 0; }
done
declare -A DSN=([pg]=$CRONOS_POSTGRES_DSN [my]=$CRONOS_MYSQL_DSN)
declare -A DRIVER=([pg]=postgres [my]=mysql)
go build -o "$work/sqlexec" scripts/sqlexec.go || die "build sqlexec"
run() { "$work/sqlexec" "${DRIVER[$1]}" "${DSN[$1]}" "${@:2}"; }

say "A large table on each, read by SKU"
run pg "DROP MATERIALIZED VIEW IF EXISTS summary_sales_by_sku" "DROP TABLE IF EXISTS summary_sales" \
	"CREATE TABLE summary_sales (id bigint PRIMARY KEY, sku text NOT NULL, amount numeric(12,2) NOT NULL)" \
	"INSERT INTO summary_sales SELECT g, 'S-' || (g % 40), g % 500 FROM generate_series(1, 6000000) g" \
	"ALTER TABLE summary_sales SET (parallel_workers = 0)" \
	"ANALYZE summary_sales" || die "seeding Postgres"
run my "DROP TABLE IF EXISTS summary_sales" \
	"CREATE TABLE summary_sales (id bigint PRIMARY KEY, sku varchar(16) NOT NULL, amount decimal(12,2) NOT NULL)" \
	"INSERT INTO summary_sales WITH d(n) AS (SELECT 0 UNION ALL SELECT 1 UNION ALL SELECT 2 UNION ALL SELECT 3 UNION ALL SELECT 4 UNION ALL SELECT 5 UNION ALL SELECT 6 UNION ALL SELECT 7 UNION ALL SELECT 8 UNION ALL SELECT 9),
	 g(n) AS (SELECT 1 + a.n + 10*b.n + 100*c.n + 1000*e.n + 10000*f.n + 100000*h.n + 1000000*i.n FROM d a, d b, d c, d e, d f, d h, d i)
	 SELECT n, CONCAT('S-', n % 40), n % 500 FROM g WHERE n <= 2000000" \
	"ANALYZE TABLE summary_sales" || die "seeding MySQL"
ok "summary_sales: 6M rows on Postgres, read without parallel workers so a scan is as slow as on a busy server, 2M on MySQL, 40 SKUs"

mkdir -p "$work/defs"
dataset() { # source query measure
	cat >"$work/defs/$1-sales.yaml" <<YAML
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: $1-sales}
spec:
  sources: [{ref: $1}]
  query: $2
  fields:
    - {name: sku,  type: string,  role: dimension}
    - {name: $3, type: decimal, role: measure, aggregate: sum}
YAML
	cat >"$work/defs/$1-revenue.yaml" <<YAML
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: $1-revenue, title: Revenue on $1}
spec:
  dataset: $1-sales
  filters:
    - {name: sku, type: string, label: SKU, bind: {$1-sales: sku}}
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - {kind: stat, label: Revenue, value: {field: $3, aggregate: sum}}
YAML
}
for s in pg my; do
	cat >"$work/defs/$s.yaml" <<YAML
apiVersion: cronos.dev/v1
kind: DataSource
metadata: {name: $s}
spec: {driver: ${DRIVER[$s]}, dsn: "${DSN[$s]}", schemaChanges: true}
YAML
	dataset "$s" "SELECT id, sku, amount FROM summary_sales" amount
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
READER=$(./bin/cronos-token -audience portal -role viewer -org acme -project finance -subject reader)
# Sixty opens a source, each SKU its own question, so no two share a read.
open_all() {
	for s in "$@"; do for n in $(seq 0 59); do
		code=$(curl -s -o "$work/out" -w '%{http_code}' -X POST -H "Authorization: Bearer $READER" \
			-H 'content-type: application/json' -d "{\"filters\":{\"sku\":{\"op\":\"eq\",\"values\":[\"S-$n\"]}}}" \
			"$API/v1/reports/$s-revenue")
		[ "$code" = 200 ] || die "$s-revenue did not render ($code): $(head -c 300 "$work/out")"
	done; done
}
open_all pg my; sleep 3; restart
ok "each report opened sixty times by a reader, one SKU at a time"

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
	curl -s -H "Authorization: Bearer $OWNER" "$API/v1/org/performance/recommendations?days=7" >"$work/r"
	grep -q '"recommendations"' "$work/r" || die "recommendations: $(head -c 300 "$work/r")"
	cat "$work/r"
}
say "What is offered"
recs >"$work/recs.json"
curl -s -H "Authorization: Bearer $OWNER" "$API/v1/org/performance/queries?days=7" >"$work/q.json"
myfp=$(python3 - "$work/q.json" <<'PY'
import json, sys
my = [q for q in json.load(open(sys.argv[1]))["queries"] if q["source"] == "my"][0]
assert my["p95Ms"] >= 250 and my["origins"] == ["portal"], my
print(my["fingerprint"])
PY
) || die "MySQL's report should be slow enough to summarize: $(head -c 400 "$work/q.json")"
curl -s -H "Authorization: Bearer $OWNER" "$API/v1/org/performance/plans/$myfp?project=finance&source=my" >"$work/myplan.json"
grep -q '"written":' "$work/myplan.json" || die "MySQL's catalogue did not say when it was written: $(head -c 400 "$work/myplan.json")"
python3 - "$work/recs.json" "$work/fix.sql" >"$work/id" <<'PY' || die "the summary for Postgres: $(python3 -c 'import json,sys; print([(q["source"],q["p95Ms"],q["rowsPerRun"]) for q in json.load(open(sys.argv[1]))["queries"]])' "$work/q.json")"
import json, sys
recs = json.load(open(sys.argv[1]))["recommendations"]
pg = [r for r in recs if r["kind"] == "summary" and r["driver"] == "postgres"]
assert len(pg) == 1, [(r["kind"], r["driver"], r["title"]) for r in recs]
r = pg[0]
assert r["title"] == "Keep a summary of summary_sales by sku", r["title"]
assert r["fix"]["script"] and not r.get("runnable"), r["fix"]
checks = {c["name"]: c for c in r["evidence"]}
assert checks["Opened often"]["passed"] and "60 times a week" in checks["Opened often"]["detail"], checks
assert checks["Changes slowly"]["passed"], checks["Changes slowly"]
assert "about 40 rows" in checks["Summary is small"]["detail"], checks["Summary is small"]
assert any("live: 5m" in n for n in r["fix"]["notes"]), r["fix"]["notes"]
assert not [x for x in recs if x["kind"] == "summary" and x["driver"] == "mysql"], "MySQL's table was just written"
open(sys.argv[2], "w").write(r["fix"]["sql"])
print(r["id"])
for c in r["evidence"]:
    print(f"   {c['name']:<28} {c['detail']}", file=sys.stderr)
PY
SUM=$(cat "$work/id")
ok "Postgres's quiet table is offered a summary by sku: a script to review, which Cronos does not run"
ok "MySQL's, as slow but written moments ago, is not: a summary of it would be behind from the start"
code=$(curl -s -o "$work/out" -w '%{http_code}' -X POST -H "Authorization: Bearer $OWNER" \
	-H 'content-type: application/json' -d '{"how":"cronos"}' "$API/v1/org/performance/recommendations/$SUM/apply")
[ "$code" = 409 ] || die "Cronos ran a summary script ($code): $(cat "$work/out")"
ok "asking Cronos to run it is refused (409), though the source allows schema changes"

say "The summary, made and used"
mapfile -t stmts < <(python3 - "$work/fix.sql" <<'PY'
import sys
sql = open(sys.argv[1]).read()
body = "\n".join(l for l in sql.splitlines() if not l.strip().startswith("--"))
for s in body.split(";"):
    if s.strip():
        print(" ".join(s.split()))
refresh = [l.strip()[3:] for l in sql.splitlines() if l.strip().startswith("-- REFRESH")]
print(refresh[0].rstrip(";"))
PY
)
run pg "${stmts[@]}" || die "the script, as written: ${stmts[*]}"
ok "the script ran on Postgres as written, and so did its refresh: ${#stmts[@]} statements"
# The dataset reads the summary, keeping its field's name: the report's
# sum(amount) is then a sum of each SKU's sums, and the report is unchanged.
dataset pg "SELECT sku, amount_sum AS amount FROM summary_sales_by_sku" amount
code=$(curl -s -o "$work/out" -w '%{http_code}' -X POST \
	-H "Authorization: Bearer $(./bin/cronos-token -audience portal -role admin -org acme -project finance -subject fin)" \
	-H 'content-type: application/yaml' --data-binary @"$work/defs/pg-sales.yaml" "$API/v1/definitions")
[ "$code" = 200 ] || [ "$code" = 201 ] || die "publishing the dataset ($code): $(cat "$work/out")"
ok "the report's dataset reads summary_sales_by_sku, published"

say "The portal"
( cd apps/portal && VITE_CRONOS_API="$API" bunx vite --port "$WEB" --strictPort >"$work/web.log" 2>&1 ) & web=$!
for _ in $(seq 1 80); do curl -sf "http://localhost:$WEB/" >/dev/null 2>&1 && break; sleep 0.25; done
WEB=$WEB SESSION="$work/session.json" SHOTS="$SHOTS" STEP=offer node scripts/live-summary.mjs || die "the summary in the portal"
ok "the drawer shows why, the script, how the report reads the summary, and I applied it"

say "Measured after"
open_all pg; sleep 3; restart
recs >"$work/after.json"
grep -q "\"id\":\"$SUM\"" "$work/after.json" && die "the summary is still offered once it is made"
ok "once made, the summary is no longer offered"
curl -s -H "Authorization: Bearer $OWNER" "$API/v1/org/performance/applied" >"$work/applied.json"
python3 - "$work/applied.json" "$SUM" <<'PY' || die "the after measurement: $(head -c 600 "$work/applied.json")"
import json, sys
a = [x for x in json.load(open(sys.argv[1]))["applied"] if x["id"] == sys.argv[2]][0]
assert a["how"] == "hand" and "known" not in a and "baseline" not in a, a
assert a["after"] and a["after"]["runs"] == 60, a.get("after")
assert a["after"]["p95Ms"] * 10 < a["before"]["p95Ms"], a
print(f"   p95 {a['before']['p95Ms']:7.1f} ms over the table -> {a['after']['p95Ms']:5.1f} ms over the summary, {a['after']['runs']} runs")
PY
ok "the report's sixty reads of the summary are measured as the fix's after, and are over ten times faster"
WEB=$WEB SESSION="$work/session.json" SHOTS="$SHOTS" STEP=after node scripts/live-summary.mjs || die "the before and after in the portal"
ok "Fixes made shows the summary's before and after"
