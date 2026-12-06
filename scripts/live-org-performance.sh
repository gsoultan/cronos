#!/usr/bin/env bash
# The organization's Performance page on a built cronosd: three projects, two
# of them reading one Postgres database and one reading MySQL, against real
# databases and the real portal.
#
# What it proves, end to end: a fix to the database two projects read is one
# recommendation whose saving is both of theirs, and the database is named by
# driver, host and database without its password; the third project's fix
# stands apart under its own database; the organization's owner sees all of it;
# a project administrator sees their own project's part and only a count of
# the rest, never its name, reports or statements; a project editor is
# refused; and the portal draws the grouped list and opens a fix's evidence,
# plan and SQL. Screenshots land in $SHOTS (default: the scratch directory).
#
# Needs CRONOS_POSTGRES_DSN and CRONOS_MYSQL_DSN, bun, and Playwright.
set -euo pipefail
cd "$(dirname "$0")/.."

PORT=8851; API="http://localhost:$PORT"; WEB=5181
work=$(mktemp -d)
SHOTS=${SHOTS:-$work}
cleanup() {
	[ -n "${srv:-}" ] && { kill -9 "$srv" 2>/dev/null || true; }
	[ -n "${web:-}" ] && { kill "$web" 2>/dev/null || true; pkill -f "vite --port $WEB" 2>/dev/null || true; }
	rm -rf "$work"
}
trap cleanup EXIT
ok(){ printf '  \033[32mok\033[0m %s\n' "$*"; }
die(){ printf '  \033[31mFAILED\033[0m %s\n' "$*" >&2; [ -f "$work/log" ] && tail -8 "$work/log" >&2; exit 1; }
say(){ printf '\n\033[1m%s\033[0m\n' "$*"; }

for v in CRONOS_POSTGRES_DSN CRONOS_MYSQL_DSN; do
	[ -n "${!v:-}" ] || { echo "skipped: set $v"; exit 0; }
done
go build -o "$work/sqlexec" scripts/sqlexec.go || die "build sqlexec"

say "A Postgres warehouse two projects read, and a MySQL one the third reads"
"$work/sqlexec" postgres "$CRONOS_POSTGRES_DSN" "DROP TABLE IF EXISTS org_orders" \
	"CREATE TABLE org_orders (id bigint PRIMARY KEY, sku text NOT NULL, amount numeric(12,2) NOT NULL)" \
	"INSERT INTO org_orders SELECT g, 'S-' || (g % 20000), g % 500 FROM generate_series(1, 400000) g" \
	"ANALYZE org_orders" || die "seeding Postgres"
"$work/sqlexec" mysql "$CRONOS_MYSQL_DSN" "DROP TABLE IF EXISTS org_orders" \
	"CREATE TABLE org_orders (id bigint PRIMARY KEY, sku varchar(16) NOT NULL, amount decimal(12,2) NOT NULL)" \
	"INSERT INTO org_orders WITH d(n) AS (SELECT 0 UNION ALL SELECT 1 UNION ALL SELECT 2 UNION ALL SELECT 3 UNION ALL SELECT 4 UNION ALL SELECT 5 UNION ALL SELECT 6 UNION ALL SELECT 7 UNION ALL SELECT 8 UNION ALL SELECT 9),
	 g(n) AS (SELECT 1 + a.n + 10*b.n + 100*c.n + 1000*e.n + 10000*f.n FROM d a, d b, d c, d e, d f)
	 SELECT n, CONCAT('S-', n % 20000), n % 500 FROM g" \
	"ANALYZE TABLE org_orders" || die "seeding MySQL"
ok "org_orders in each"

declare -A DRIVER=([finance]=postgres [sales]=postgres [portal]=mysql)
declare -A DSN=([finance]=$CRONOS_POSTGRES_DSN [sales]=$CRONOS_POSTGRES_DSN [portal]=$CRONOS_MYSQL_DSN)
for p in finance sales portal; do
	mkdir -p "$work/defs/acme/$p"
	cat >"$work/defs/acme/$p/warehouse.yaml" <<YAML
apiVersion: cronos.dev/v1
kind: DataSource
metadata: {name: warehouse}
spec: {driver: ${DRIVER[$p]}, dsn: "${DSN[$p]}"}
YAML
	cat >"$work/defs/acme/$p/orders.yaml" <<YAML
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: orders}
spec:
  sources: [{ref: warehouse}]
  query: SELECT id, sku, amount FROM org_orders
  fields:
    - {name: sku,    type: string,  role: dimension}
    - {name: amount, type: decimal, role: measure, aggregate: sum}
YAML
	cat >"$work/defs/acme/$p/$p-sales.yaml" <<YAML
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: $p-sales, title: Sales for $p}
spec:
  dataset: orders
  filters:
    - {name: sku, type: string, label: SKU, bind: {orders: sku}}
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - {kind: stat, label: Revenue, value: {field: amount, aggregate: sum}}
YAML
done

say "cronos, serving acme/finance, acme/sales and acme/portal"
go build -o bin/cronosd ./cmd/cronosd || die "build"
go build -o bin/cronos-token ./cmd/cronos-token || die "build"
go build -o bin/cronos-user ./cmd/cronos-user || die "build"
export CRONOS_SIGNING_KEY=0123456789abcdef0123456789abcdef
start() {
	env CRONOS_ADDR=":$PORT" CRONOS_DEFINITIONS="$work/defs" CRONOS_PROJECTS="acme/finance,acme/sales,acme/portal" \
		CRONOS_STORE_DRIVER=sqlite CRONOS_STORE_DSN="file:$work/c.db" CRONOS_EXPLAIN_SLOW=1ms \
		CRONOS_ORIGINS="http://localhost:$WEB" ./bin/cronosd >>"$work/log" 2>&1 & srv=$!
	for _ in $(seq 1 80); do curl -sf "$API/v1/health" >/dev/null 2>&1 && break; sleep 0.25; done
	curl -sf "$API/v1/health" >/dev/null || die "cronosd never came up"
}
restart() { kill -TERM "$srv"; wait "$srv" 2>/dev/null || true; srv=; start; }
start
ok "cronosd is up"

tok() { ./bin/cronos-token -audience portal -role "$2" -org acme -project "$1" -subject "$1-$2"; }
for p in finance sales portal; do
	for sku in S-42 S-43 S-44; do
		code=$(curl -s -o "$work/out" -w '%{http_code}' -X POST -H "Authorization: Bearer $(tok $p admin)" \
			-H 'content-type: application/json' -d "{\"filters\":{\"sku\":{\"op\":\"eq\",\"values\":[\"$sku\"]}}}" \
			"$API/v1/reports/$p-sales")
		[ "$code" = 200 ] || die "$p-sales did not render ($code): $(head -c 300 "$work/out")"
	done
done
sleep 3; restart
ok "each project's report opened three times, filtered by SKU"

say "An owner of the organization, signed in"
printf 'an-owners-password-1' | ./bin/cronos-user -dsn "file:$work/c.db" -driver sqlite \
	-email owner@acme.example -name Olivia -role viewer -org acme -project finance -platform >/dev/null ||
	die "could not create the owner"
login() { curl -s -X POST -H 'content-type: application/json' \
	-d '{"email":"owner@acme.example","password":"an-owners-password-1"}' "$API/v1/auth/login"; }
root=$(login | python3 -c 'import json,sys; print(json.load(sys.stdin)["token"])')
id=$(curl -s -H "Authorization: Bearer $root" "$API/v1/platform/people" |
	python3 -c 'import json,sys; print([p["id"] for p in json.load(sys.stdin)["people"] if p["email"]=="owner@acme.example"][0])')
code=$(curl -s -o "$work/out" -w '%{http_code}' -X PUT -H "Authorization: Bearer $root" \
	-H 'content-type: application/json' -d '{"role":"owner"}' "$API/v1/platform/org-roles/$id")
[ "$code" = 204 ] || [ "$code" = 200 ] || die "granting owner ($code): $(cat "$work/out")"
login >"$work/session.json"
OWNER=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["token"])' "$work/session.json")
ok "owner@acme.example owns acme"

recs() { curl -s -H "Authorization: Bearer $1" "$API/v1/org/performance/recommendations?days=7"; }
say "What the owner sees"
recs "$OWNER" >"$work/owner.json"
python3 - "$work/owner.json" "$CRONOS_POSTGRES_DSN" <<'PY' || die "the owner's view is wrong: $(head -c 800 "$work/owner.json")"
import json, sys, urllib.parse
recs = json.load(open(sys.argv[1]))["recommendations"]
body = open(sys.argv[1]).read()
u = urllib.parse.urlparse(sys.argv[2])
assert not u.password or f":{u.password}@" not in body, "a DSN's credentials reached a recommendation"
idx = [r for r in recs if r["kind"] == "index" and "sku" in r["title"]]
pg = [r for r in idx if r["driver"] == "postgres"]
my = [r for r in idx if r["driver"] == "mysql"]
assert len(pg) == 1 and len(my) == 1, [(r["driver"], r["title"], r["database"]) for r in idx]
pg, my = pg[0], my[0]
assert sorted(s["project"] for s in pg["projects"]) == ["finance", "sales"], pg["projects"]
assert pg["database"].startswith("postgres ") and "@" not in pg["database"], pg["database"]
assert pg["saving"]["runsPerWeek"] == sum(s["saving"]["runsPerWeek"] for s in pg["projects"]), pg
assert sorted(pg["reports"]) == ["finance-sales", "sales-sales"], pg["reports"]
assert [s["project"] for s in my["projects"]] == ["portal"] and my["database"].startswith("mysql "), my
assert not pg.get("otherProjects") and not my.get("otherProjects")
print(f"   {pg['database']:<40} {pg['title']}  for {', '.join(s['project'] for s in pg['projects'])}")
print(f"   {my['database']:<40} {my['title']}  for portal")
PY
ok "one index for the database finance and sales share, its saving theirs together"
ok "portal's MySQL fix stands apart, and no database is named with its password"

say "What a project administrator sees"
recs "$(tok sales admin)" >"$work/sales.json"
python3 - "$work/sales.json" <<'PY' || die "the project admin's view is wrong: $(head -c 800 "$work/sales.json")"
import json, sys
recs = json.load(open(sys.argv[1]))["recommendations"]
body = open(sys.argv[1]).read()
for other in ("finance", "portal"):
    assert other not in body, ("sales sees " + other, body[:400])
pg = [r for r in recs if r["kind"] == "index" and r["driver"] == "postgres"]
assert len(pg) == 1 and pg[0]["otherProjects"] == 1 and [s["project"] for s in pg[0]["projects"]] == ["sales"], pg
assert not [r for r in recs if r["driver"] == "mysql"], "sales sees portal's database"
PY
ok "sales sees its part of the shared fix, that it also helps one other project, and not which"
[ "$(curl -s -o /dev/null -w '%{http_code}' -H "Authorization: Bearer $(tok finance editor)" "$API/v1/org/performance/recommendations")" = 404 ] ||
	die "a project editor read the recommendations"
ok "a project editor is refused"

say "The portal"
( cd apps/portal && VITE_CRONOS_API="$API" bunx vite --port "$WEB" --strictPort >"$work/web.log" 2>&1 ) & web=$!
for _ in $(seq 1 80); do curl -sf "http://localhost:$WEB/" >/dev/null 2>&1 && break; sleep 0.25; done
curl -sf "http://localhost:$WEB/" >/dev/null || die "the portal never came up: $(tail -5 "$work/web.log")"
WEB=$WEB SESSION="$work/session.json" SHOTS="$SHOTS" node scripts/live-org-performance.mjs || die "the page is wrong"
ok "the page groups by database, and the drawer shows the evidence, the plan and the SQL"
