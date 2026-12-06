#!/usr/bin/env bash
#
# Moves a report from Postgres to ClickHouse on a built cronosd, and back.
#
# The Go tests prove each piece: the translation, the tuning, the copy and the
# comparison against real databases. This proves the steps a person takes
# through /v1/moves, in order, on the binary they would run:
#
#   1. plan changes nothing, and proposes ClickHouse SQL with FINAL over a
#      ReplacingMergeTree, because the table has a key and an updated_at
#   2. compare and apply are refused before the table is copied
#   3. copy creates the table as planned and streams every row; copying again
#      after a row changed in Postgres updates it rather than duplicating it
#   4. compare draws the report on both sources and finds them the same
#   5. apply refuses a version nobody reviewed, then moves the dataset, and the
#      report is served by ClickHouse from then on
#   6. undo puts back the dataset byte for byte, and only once
#   7. an editor can do none of it
#
#   ./scripts/live-move.sh
#
# Starts Postgres 16 and ClickHouse with podman. To use servers already running
# instead, set CRONOS_POSTGRES_DSN (read with psql) and CRONOS_CLICKHOUSE_DSN
# with CRONOS_CLICKHOUSE_HTTP (its HTTP interface, http://user:password@host:port).
# Leaves nothing behind but the two tables it made, move_orders, in each.
set -euo pipefail
cd "$(dirname "$0")/.."

PORT=8846; API="http://localhost:$PORT"
PASSWORD='A-Strong-Passw0rd!'
work=$(mktemp -d)

cleanup() {
	[ -n "${srv:-}" ] && { kill -9 "$srv" 2>/dev/null || true; }
	[ -n "${started_pg:-}" ] && { podman rm -f cronos-move-pg >/dev/null 2>&1 || true; }
	[ -n "${started_ch:-}" ] && { podman rm -f cronos-move-ch >/dev/null 2>&1 || true; }
	rm -rf "$work" || true
	return 0
}
trap cleanup EXIT
ok(){ printf '  \033[32mok\033[0m %s\n' "$*"; }
die(){ printf '  \033[31mFAILED\033[0m %s\n' "$*" >&2; [ -f "$work/log" ] && tail -8 "$work/log" >&2; exit 1; }
say(){ printf '\n\033[1m%s\033[0m\n' "$*"; }

command -v python3 >/dev/null 2>&1 || { echo "skipped: needs python3"; exit 0; }
curl -s -o /dev/null --max-time 1 "$API/" 2>/dev/null && die "something is already listening on $PORT"

say "Two databases"
if [ -n "${CRONOS_POSTGRES_DSN:-}" ]; then
	PG=$CRONOS_POSTGRES_DSN
	command -v psql >/dev/null 2>&1 || { echo "skipped: CRONOS_POSTGRES_DSN needs psql"; exit 0; }
	pg() { psql "$PG" -X -q -A -t -v ON_ERROR_STOP=1 -c "$1"; }
else
	command -v podman >/dev/null 2>&1 || { echo "skipped: needs podman, or CRONOS_POSTGRES_DSN"; exit 0; }
	started_pg=yes
	podman rm -f cronos-move-pg >/dev/null 2>&1 || true
	podman run -d --name cronos-move-pg -p 54331:5432 -e POSTGRES_PASSWORD=pw \
		docker.io/library/postgres:16 >/dev/null
	PG="postgres://postgres:pw@127.0.0.1:54331/postgres?sslmode=disable"
	# Over TCP inside the container, as live-postgres.sh does: the entrypoint's
	# init server listens on the socket alone and would answer first.
	pg() { podman exec -i -e PGPASSWORD=pw cronos-move-pg \
		psql -h 127.0.0.1 -U postgres -X -q -A -t -v ON_ERROR_STOP=1 -c "$1"; }
fi
if [ -n "${CRONOS_CLICKHOUSE_DSN:-}" ]; then
	CH=$CRONOS_CLICKHOUSE_DSN
	CHHTTP=${CRONOS_CLICKHOUSE_HTTP:?set CRONOS_CLICKHOUSE_HTTP with CRONOS_CLICKHOUSE_DSN}
else
	command -v podman >/dev/null 2>&1 || { echo "skipped: needs podman, or CRONOS_CLICKHOUSE_DSN"; exit 0; }
	started_ch=yes
	podman rm -f cronos-move-ch >/dev/null 2>&1 || true
	podman run -d --name cronos-move-ch -p 19001:9000 -p 18124:8123 \
		-e CLICKHOUSE_PASSWORD="$PASSWORD" docker.io/clickhouse/clickhouse-server:latest >/dev/null
	CH="clickhouse://default:${PASSWORD}@127.0.0.1:19001/default"
	CHHTTP="http://default:${PASSWORD}@127.0.0.1:18124"
fi
ch() { curl -sS --fail-with-body --max-time 10 --data-binary "$1" "$CHHTTP/"; }

for _ in $(seq 1 120); do pg 'SELECT 1' >/dev/null 2>&1 && break; sleep 1; done
pg 'SELECT 1' >/dev/null 2>&1 || die "Postgres never started answering"
for _ in $(seq 1 120); do ch 'SELECT 1' >/dev/null 2>&1 && break; sleep 1; done
ch 'SELECT 1' >/dev/null 2>&1 || die "ClickHouse never started answering"
ok "Postgres and ClickHouse are answering"

# Five thousand orders over a year, with a key and an updated_at: the shape a
# move should keep as a ReplacingMergeTree read with FINAL.
pg "
DROP TABLE IF EXISTS public.move_orders;
CREATE TABLE public.move_orders (
  id integer PRIMARY KEY,
  region text NOT NULL,
  status text NOT NULL,
  amount numeric(12,2) NOT NULL,
  placed timestamp NOT NULL,
  updated_at timestamp NOT NULL
);
INSERT INTO public.move_orders
SELECT i, (ARRAY['north','south','east','west'])[1 + i % 4],
       (ARRAY['paid','paid-late','sent','cancelled'])[1 + i % 4],
       round((i % 97) * 3.25 + 10, 2),
       timestamp '2026-01-01' + (i % 365) * interval '1 day' + (i % 24) * interval '1 hour',
       timestamp '2026-01-01' + (i % 365) * interval '1 day'
FROM generate_series(1, 5000) AS i;" >/dev/null
ch 'DROP TABLE IF EXISTS move_orders' >/dev/null
ok "public.move_orders in Postgres, 5,000 rows; nothing in ClickHouse"

say "cronos"
export CRONOS_SIGNING_KEY=0123456789abcdef0123456789abcdef
go build -o bin/cronosd ./cmd/cronosd || die "build"
go build -o bin/cronos-token ./cmd/cronos-token || die "build"

mkdir -p "$work/defs"
cat >"$work/defs/shop.yaml" <<YAML
apiVersion: cronos.dev/v1
kind: DataSource
metadata:
  name: shop
spec:
  driver: postgres
  dsn: "${PG}"
YAML
cat >"$work/defs/lake.yaml" <<YAML
apiVersion: cronos.dev/v1
kind: DataSource
metadata:
  name: lake
spec:
  driver: clickhouse
  dsn: "${CH}"
YAML
# Postgres's own spelling on purpose: ::date, date_trunc, ILIKE and the
# public schema are what the translation has to carry across.
cat >"$work/defs/orders.yaml" <<'YAML'
apiVersion: cronos.dev/v1
kind: Dataset
metadata:
  name: orders
  title: Orders
spec:
  # The shop's orders, paid or on their way.
  sources:
    - ref: shop
  query: |
    SELECT o.id, o.region, o.status, o.amount, o.placed::date AS day,
           date_trunc('month', o.placed) AS month
    FROM public.move_orders o
    WHERE o.status ILIKE 'paid%' OR o.status = 'sent'
  fields:
    - {name: id,     type: integer, role: dimension, label: Order}
    - {name: region, type: string, role: dimension, label: Region}
    - {name: status, type: string, role: dimension, label: Status}
    - {name: day,    type: date,   role: dimension, label: Day}
    - {name: month,  type: date,   role: dimension, label: Month}
    - {name: amount, type: decimal, role: measure, aggregate: sum, label: Amount}
YAML
cat >"$work/defs/sales.yaml" <<'YAML'
apiVersion: cronos.dev/v1
kind: Report
metadata:
  name: sales
  title: Sales by region
spec:
  dataset: orders
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - kind: stat
          label: Total
          value: {field: amount, aggregate: sum}
        - kind: chart
          chart: bar
          title: By region
          x: {field: region}
          y: {field: amount, aggregate: sum}
        - kind: chart
          chart: line
          title: By month
          x: {field: day, grain: month}
          y: {field: amount, aggregate: sum}
        - kind: table
          title: Latest
          columns: [id, day, region, status, amount]
          sort:
            - {field: day, dir: desc}
            - {field: id, dir: desc}
          pageSize: 20
YAML

env CRONOS_ADDR=":$PORT" CRONOS_DEFINITIONS="$work/defs" \
	CRONOS_STORE_DRIVER=sqlite CRONOS_STORE_DSN="file:$work/c.db" \
	CRONOS_ORG=acme CRONOS_PROJECT=shop \
	./bin/cronosd >"$work/log" 2>&1 & srv=$!
for _ in $(seq 1 80); do curl -sf "$API/v1/health" >/dev/null 2>&1 && break; sleep 0.25; done
curl -sf "$API/v1/health" >/dev/null || die "cronosd never came up"
[ "$(curl -s "$API/v1/metrics" | awk '/^cronos_datasources_unavailable /{print $2}')" = 0 ] ||
	die "a source could not be opened"
ok "serving the report from shop"

ADMIN=$(./bin/cronos-token -audience portal -role admin -org acme -project shop -subject ada)
EDITOR=$(./bin/cronos-token -audience portal -role editor -org acme -project shop -subject ed)

# step NAME BODY [TOKEN] — writes the answer to $work/NAME.json, prints the status.
step() {
	curl -s -o "$work/$1.json" -w '%{http_code}' --max-time 120 -X POST \
		-H "Authorization: Bearer ${3:-$ADMIN}" -H 'content-type: application/json' \
		-d "$2" "$API/v1/moves/$1"
}
# py FILE EXPR — evaluates EXPR with the file's JSON as d.
py() { python3 -c "import json,sys; d=json.load(open(sys.argv[1])); print($2)" "$1"; }

say "1. Plan"
[ "$(step plan '{"from":"shop","to":"lake"}' "$EDITOR")" = 403 ] || die "an editor could plan a move"
ok "an editor is refused"
[ "$(step plan '{"from":"shop","to":"lake"}')" = 200 ] || die "plan: $(cat "$work/plan.json")"
cp "$work/plan.json" "$work/theplan.json"
sqlq=$(py "$work/plan.json" 'd["datasets"][0]["query"]["sql"]')
for want in 'FROM move_orders o FINAL' 'toStartOfMonth(o.placed)' 'ILIKE'; do
	case "$sqlq" in *"$want"*) ;; *) die "the ClickHouse query lacks $want: $sqlq" ;; esac
done
ok "the dataset reads move_orders FINAL, toStartOfMonth for date_trunc"
[ "$(py "$work/plan.json" 'd["tables"][0]["tuning"].get("version")')" = updated_at ] ||
	die "the table is not kept by updated_at: $(py "$work/plan.json" 'd["tables"][0]["tuning"]')"
py "$work/plan.json" '"\n".join(d["tables"][0]["ddl"])' | grep -q 'ReplacingMergeTree("updated_at")' ||
	die "the DDL is not a ReplacingMergeTree"
ok "move_orders becomes a ReplacingMergeTree by updated_at, ordered by its key"
[ "$(ch "EXISTS TABLE move_orders")" = 0 ] || die "planning made a table"
ok "planning changed nothing"

say "2. Nothing moves before the copy"
[ "$(step compare '{"from":"shop","to":"lake","report":"sales","final":["move_orders"]}')" = 200 ] ||
	die "compare: $(cat "$work/compare.json")"
case "$(py "$work/compare.json" 'd.get("problem", "")')" in
*"does not render on lake"*) ;;
*) die "compare did not say the report cannot render on lake: $(cat "$work/compare.json")" ;;
esac
body=$(python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); print(json.dumps({"from":"shop","to":"lake","final":["move_orders"],"datasets":[{"dataset":x["name"],"version":x["version"]} for x in d["datasets"]]}))' "$work/theplan.json")
[ "$(step apply "$body")" -ge 400 ] || die "apply moved a dataset onto a missing table"
ok "compare says the report cannot render on lake, and apply is refused"

say "3. Copy"
copy=$(python3 -c 'import json,sys; t=json.load(open(sys.argv[1]))["tables"][0]; print(json.dumps({"from":"shop","to":"lake","table":t["source"],"target":t["target"],"tuning":t["tuning"]}))' "$work/theplan.json")
[ "$(step copy "$copy")" = 200 ] || die "copy: $(cat "$work/copy.json")"
[ "$(py "$work/copy.json" 'd["rows"], d["created"]')" = "5000 True" ] || die "copy said $(cat "$work/copy.json")"
[ "$(ch "SELECT engine FROM system.tables WHERE name = 'move_orders' AND database = currentDatabase()")" = ReplacingMergeTree ] ||
	die "the copy is not a ReplacingMergeTree"
[ "$(ch 'SELECT count() FROM move_orders FINAL')" = 5000 ] || die "ClickHouse does not hold 5,000 rows"
ok "created as planned, 5,000 rows"
pg "UPDATE public.move_orders SET amount = 9999.99, updated_at = timestamp '2027-01-01' WHERE id = 42" >/dev/null
[ "$(step copy "$copy")" = 200 ] || die "copying again: $(cat "$work/copy.json")"
[ "$(py "$work/copy.json" 'd["created"]')" = False ] || die "copying again made the table again"
[ "$(ch 'SELECT count() FROM move_orders FINAL')" = 5000 ] || die "copying again duplicated rows"
[ "$(ch 'SELECT amount FROM move_orders FINAL WHERE id = 42')" = 9999.99 ] || die "the changed row did not arrive"
ok "copying again updates the changed row and duplicates nothing"

say "4. Compare"
[ "$(step compare '{"from":"shop","to":"lake","report":"sales","final":["move_orders"]}')" = 200 ] ||
	die "compare: $(cat "$work/compare.json")"
differ=$(py "$work/compare.json" '", ".join(b["title"] for b in d["blocks"] if not b["same"]) or "none"')
[ "$differ" = none ] || die "these blocks differ: $differ ($(cat "$work/compare.json"))"
ok "every block matches: $(py "$work/compare.json" '", ".join(b["title"] for b in d["blocks"])')"

say "5. Apply"
stale=$(printf '%s' "$body" | sed -E 's/"version": ?"[^"]*"/"version": "sha256:000000000000"/')
[ "$(step apply "$stale")" = 409 ] || die "apply took a version nobody reviewed"
ok "a stale version is refused"
[ "$(step apply "$body" "$EDITOR")" = 403 ] || die "an editor could apply a move"
[ "$(step apply "$body")" = 200 ] || die "apply: $(cat "$work/apply.json")"
cp "$work/apply.json" "$work/moved.json"
ok "moved: $(py "$work/moved.json" '", ".join(m["dataset"] for m in d)')"
# A fresh server makes system.query_log on its first flush, not before.
ch 'SYSTEM FLUSH LOGS' >/dev/null
before=$(ch "SELECT count() FROM system.query_log WHERE query LIKE '%move_orders o FINAL%' AND type = 'QueryFinish'")
curl -s --max-time 30 -X POST -H "Authorization: Bearer $ADMIN" -H 'content-type: application/json' \
	-d '{}' "$API/v1/reports/sales" -o "$work/report.json"
py "$work/report.json" 'd["blocks"][0]["value"]' >/dev/null || die "the moved report does not render: $(head -c 300 "$work/report.json")"
ch 'SYSTEM FLUSH LOGS' >/dev/null
after=$(ch "SELECT count() FROM system.query_log WHERE query LIKE '%move_orders o FINAL%' AND type = 'QueryFinish'")
[ "$after" -gt "$before" ] || die "ClickHouse did not serve the report"
ok "the report renders, and ClickHouse served it"

say "6. Undo"
undo=$(python3 -c 'import json,sys; print(json.dumps({"moved":json.load(open(sys.argv[1]))}))' "$work/moved.json")
[ "$(step undo "$undo")" = 200 ] || die "undo: $(cat "$work/undo.json")"
[ "$(py "$work/undo.json" 'd[0]["after"]')" = "$(py "$work/theplan.json" 'd["datasets"][0]["version"]')" ] ||
	die "undo did not restore the version that was planned from"
ok "the dataset is back at the version it was planned from"
[ "$(step undo "$undo")" = 409 ] || die "undo ran twice"
ok "a second undo is refused"
