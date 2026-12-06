#!/usr/bin/env bash
# Schedules that start together on one database, found across an
# organization's projects, on a built cronosd against real Postgres and MySQL.
#
# What it proves, end to end: three projects' schedules that start at 06:00 UTC
# on one Postgres database are one recommendation, with a new time for each;
# a fourth at 06:00 on MySQL and one at 07:30 are left alone, because they do
# not share a database or a minute with them; the times are the ones the
# schedules measured when they ran; a project administrator sees only their
# own schedule and the rest as a count; moving one schedule through the API
# is seen at once; and the portal shows the new times and records the change
# by hand.
#
# Needs CRONOS_POSTGRES_DSN and CRONOS_MYSQL_DSN, typst, bun, and Playwright.
# Screenshots land in $SHOTS.
set -euo pipefail
cd "$(dirname "$0")/.."

PORT=8854; API="http://localhost:$PORT"; WEB=5184
work=$(mktemp -d)
SHOTS=${SHOTS:-$work}
cleanup() {
	[ -n "${srv:-}" ] && { kill -9 "$srv" 2>/dev/null || true; }
	[ -n "${web:-}" ] && { kill "$web" 2>/dev/null || true; pkill -f "vite --port $WEB" 2>/dev/null || true; }
	[ -n "${KEEP:-}" ] || rm -rf "$work"
}
trap cleanup EXIT
ok(){ printf '  \033[32mok\033[0m %s\n' "$*"; }
die(){ printf '  \033[31mFAILED\033[0m %s\n' "$*" >&2; [ -f "$work/log" ] && grep -v 'msg=request' "$work/log" | tail -8 >&2; exit 1; }
say(){ printf '\n\033[1m%s\033[0m\n' "$*"; }

for v in CRONOS_POSTGRES_DSN CRONOS_MYSQL_DSN; do
	[ -n "${!v:-}" ] || { echo "skipped: set $v"; exit 0; }
done
go build -o "$work/sqlexec" scripts/sqlexec.go || die "build sqlexec"

say "One Postgres warehouse three projects read, and a MySQL one a fourth reads"
"$work/sqlexec" postgres "$CRONOS_POSTGRES_DSN" "DROP TABLE IF EXISTS stagger_orders" \
	"CREATE TABLE stagger_orders (id bigint PRIMARY KEY, sku text NOT NULL, amount numeric(12,2) NOT NULL)" \
	"INSERT INTO stagger_orders SELECT g, 'S-' || (g % 20000), g % 500 FROM generate_series(1, 300000) g" \
	"ANALYZE stagger_orders" || die "seeding Postgres"
"$work/sqlexec" mysql "$CRONOS_MYSQL_DSN" "DROP TABLE IF EXISTS stagger_orders" \
	"CREATE TABLE stagger_orders (id bigint PRIMARY KEY, sku varchar(16) NOT NULL, amount decimal(12,2) NOT NULL)" \
	"INSERT INTO stagger_orders VALUES (1, 'S-1', 10), (2, 'S-2', 20)" || die "seeding MySQL"
ok "stagger_orders in each"

declare -A DRIVER=([finance]=postgres [sales]=postgres [ops]=postgres [portal]=mysql)
declare -A DSN=([finance]=$CRONOS_POSTGRES_DSN [sales]=$CRONOS_POSTGRES_DSN [ops]=$CRONOS_POSTGRES_DSN [portal]=$CRONOS_MYSQL_DSN)
schedule() { # project name cron
	cat >"$work/defs/acme/$1/$2.yaml" <<YAML
apiVersion: cronos.dev/v1
kind: Schedule
metadata: {name: $2, title: "$2 for $1"}
spec:
  report: totals
  output: pdf
  cron: "$3"
  timezone: UTC
  deliver:
    - {via: file, to: "$1-$2", attach: {filename: "$2.pdf"}}
YAML
}
for p in finance sales ops portal; do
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
  query: SELECT sku, sum(amount) AS amount FROM stagger_orders WHERE sku IN ('S-1', 'S-2', 'S-3') GROUP BY sku
  fields:
    - {name: sku,    type: string,  role: dimension}
    - {name: amount, type: decimal, role: measure, aggregate: sum}
YAML
	cat >"$work/defs/acme/$p/totals.yaml" <<YAML
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: totals, title: Totals for $p}
spec:
  dataset: orders
  outputs:
    - name: pdf
      renderer: paginated
      page: {size: A4, orientation: portrait, margins: 18mm}
      layout:
        - {kind: table, title: Totals, columns: [sku, amount]}
YAML
	schedule "$p" morning "0 6 * * *"
done
schedule ops evening "30 7 * * *"

say "cronos, serving acme/finance, acme/sales, acme/ops and acme/portal"
go build -o bin/cronosd ./cmd/cronosd || die "build"
go build -o bin/cronos-token ./cmd/cronos-token || die "build"
go build -o bin/cronos-user ./cmd/cronos-user || die "build"
export CRONOS_SIGNING_KEY=0123456789abcdef0123456789abcdef
start() {
	env CRONOS_ADDR=":$PORT" CRONOS_DEFINITIONS="$work/defs" CRONOS_PROJECTS="acme/finance,acme/sales,acme/ops,acme/portal" \
		CRONOS_STORE_DRIVER=sqlite CRONOS_STORE_DSN="file:$work/c.db" CRONOS_SCHEDULER=1 \
		CRONOS_DELIVERIES="$work/out" CRONOS_ORIGINS="http://localhost:$WEB" ./bin/cronosd >>"$work/log" 2>&1 & srv=$!
	for _ in $(seq 1 80); do curl -sf "$API/v1/health" >/dev/null 2>&1 && break; sleep 0.25; done
	curl -sf "$API/v1/health" >/dev/null || die "cronosd never came up"
}
restart() {
	kill -TERM "$srv"; wait "$srv" 2>/dev/null || true; srv=; start
	[ -f "$work/session.json" ] && relogin
	return 0
}
start
tok() { ./bin/cronos-token -audience portal -role "$2" -org acme -project "$1" -subject "$1-$2"; }
fire() {
	code=$(curl -s -o "$work/out.json" -w '%{http_code}' -X POST -H "Authorization: Bearer $(tok "$1" admin)" "$API/v1/schedules/$2/run")
	[ "$code" = 202 ] || [ "$code" = 200 ] || die "running $1's $2 ($code): $(cat "$work/out.json")"
}
for p in finance sales ops portal; do fire "$p" morning; done
fire ops evening
for _ in $(seq 1 80); do [ "$(find "$work/out" -name '*.pdf' 2>/dev/null | wc -l)" -ge 5 ] && break; sleep 0.5; done
[ "$(find "$work/out" -name '*.pdf' | wc -l)" -ge 5 ] || die "the schedules did not all deliver: $(find "$work/out" -type f)"
sleep 2; restart
ok "each schedule ran once, so its own timing is known"

printf 'an-owners-password-1' | ./bin/cronos-user -dsn "file:$work/c.db" -driver sqlite \
	-email owner@acme.example -name Olivia -role admin -org acme -project finance -platform >/dev/null ||
	die "could not create the owner"
login() { curl -s -X POST -H 'content-type: application/json' \
	-d '{"email":"owner@acme.example","password":"an-owners-password-1"}' "$API/v1/auth/login"; }
relogin() {
	login >"$work/session.json"
	OWNER=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["token"])' "$work/session.json")
}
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
say "What the owner sees"
recs "$OWNER" >"$work/owner.json"
python3 - "$work/owner.json" <<'PY' || die "the owner's stagger is wrong: $(head -c 1500 "$work/owner.json")"
import json, sys
recs = [r for r in json.load(open(sys.argv[1]))["recommendations"] if r["kind"] == "stagger"]
assert len(recs) == 1, f"want one stagger, got {len(recs)}"
r = recs[0]
assert r["database"].startswith("postgres "), r["database"]
assert r["title"] == "Stagger 3 schedules starting at 06:00 UTC", r["title"]
assert sorted(s["project"] for s in r["projects"]) == ["finance", "ops", "sales"], r["projects"]
moves = {m["title"]: m for m in r["moves"]}
assert set(moves) == {"morning for finance", "morning for ops", "morning for sales"}, moves
assert [moves[t]["to"] for t in ("morning for finance", "morning for ops", "morning for sales")] == \
    ["0 6 * * *", "5 6 * * *", "10 6 * * *"], moves
assert not r.get("runnable"), "a schedule change is not SQL for Cronos to run"
for m in r["moves"]:
    print(f"   {m['title']:<20} {m['cron']:<12} -> {m['to']}")
PY
ok "one recommendation for the three on Postgres; MySQL's and the 07:30 one are left alone"

say "What sales's administrator sees"
recs "$(tok sales admin)" >"$work/sales.json"
python3 - "$work/sales.json" <<'PY' || die "sales saw too much: $(head -c 1500 "$work/sales.json")"
import json, sys
body = open(sys.argv[1]).read()
r = [r for r in json.load(open(sys.argv[1]))["recommendations"] if r["kind"] == "stagger"][0]
assert [m["title"] for m in r["moves"]] == ["morning for sales"], r["moves"]
assert r["otherProjects"] == 2, r
assert "finance" not in body and '"ops"' not in body and "for ops" not in body, "another project's name reached sales"
PY
ok "its own schedule and a count of two others, no names"

say "Moving a schedule, through the API, as its project would"
publish() { # project cron
	sed "s/cron: \".*\"/cron: \"$2\"/" "$work/defs/acme/$1/morning.yaml" >"$work/pub.yaml"
	code=$(curl -s -o "$work/out.json" -w '%{http_code}' -X POST -H "Authorization: Bearer $(tok "$1" admin)" \
		-H 'content-type: application/yaml' --data-binary @"$work/pub.yaml" "$API/v1/definitions")
	[ "$code" = 200 ] || [ "$code" = 201 ] || die "publishing $1's morning ($code): $(cat "$work/out.json")"
}
publish ops "5 6 * * *"
recs "$OWNER" | grep -q '"kind":"stagger"' && die "still recommended once ops moved: the two left are quick"
ok "ops moves to 06:05, and the two left at 06:00 are too quick to be worth moving"
publish ops "0 6 * * *"
recs "$OWNER" | grep -q '"kind":"stagger"' || die "not recommended again once ops moved back"
ok "ops moves back, and the recommendation is back"

say "In the portal"
( cd apps/portal && VITE_CRONOS_API="$API" bunx vite --port "$WEB" --strictPort >"$work/web.log" 2>&1 ) & web=$!
for _ in $(seq 1 80); do curl -sf "http://localhost:$WEB/" >/dev/null 2>&1 && break; sleep 0.25; done
WEB=$WEB SESSION="$work/session.json" SHOTS="$SHOTS" node scripts/live-stagger.mjs || die "the stagger in the portal"
ok "the drawer shows each schedule's new time, and records the change by hand"
curl -s -H "Authorization: Bearer $OWNER" "$API/v1/org/performance/applied" | grep -q '"kind":"stagger","title":"Stagger 3' ||
	die "the change is not under Fixes made"
recs "$OWNER" | grep -q '"kind":"stagger"' && die "recommended again right after it was recorded"
ok "it is under Fixes made, and not recommended again"
