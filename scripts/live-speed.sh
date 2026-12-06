#!/usr/bin/env bash
# A report's Speed panel and the hint over a slow report, and a recommendation
# explained in plain words, on a built cronosd against real Postgres and a
# stand-in for the model.
#
# What it proves, end to end: the report's time is each block's p95, measured
# from the opens people waited for; the block an index would help is marked
# with that fix and the report's predicted time drops by what it saves; the
# hint over a report that takes three seconds names the block the time goes
# to, rather than a fix that saves twenty milliseconds of it; a viewer gets
# neither;
# and the plain-language paragraph is asked of the model with the finding's
# checks and never its SQL or the project's name.
#
# Needs CRONOS_POSTGRES_DSN, python3, bun and Playwright. Screenshots land in $SHOTS.
set -euo pipefail
cd "$(dirname "$0")/.."

PORT=8855; API="http://localhost:$PORT"; WEB=5185; MODEL_PORT=8856
work=$(mktemp -d)
SHOTS=${SHOTS:-$work}
cleanup() {
	[ -n "${srv:-}" ] && { kill -9 "$srv" 2>/dev/null || true; }
	[ -n "${model:-}" ] && { kill "$model" 2>/dev/null || true; }
	[ -n "${web:-}" ] && { kill "$web" 2>/dev/null || true; pkill -f "vite --port $WEB" 2>/dev/null || true; }
	[ -n "${KEEP:-}" ] || rm -rf "$work"
}
trap cleanup EXIT
ok(){ printf '  \033[32mok\033[0m %s\n' "$*"; }
die(){ printf '  \033[31mFAILED\033[0m %s\n' "$*" >&2; [ -f "$work/log" ] && grep -v 'msg=request' "$work/log" | tail -8 >&2; exit 1; }
say(){ printf '\n\033[1m%s\033[0m\n' "$*"; }

[ -n "${CRONOS_POSTGRES_DSN:-}" ] || { echo "skipped: set CRONOS_POSTGRES_DSN"; exit 0; }
go build -o "$work/sqlexec" scripts/sqlexec.go || die "build sqlexec"

say "Orders with no index on sku, and a pipeline that takes three and a half seconds"
"$work/sqlexec" postgres "$CRONOS_POSTGRES_DSN" "DROP TABLE IF EXISTS speed_orders" \
	"CREATE TABLE speed_orders (id bigint PRIMARY KEY, sku text NOT NULL, amount numeric(12,2) NOT NULL)" \
	"INSERT INTO speed_orders SELECT g, 'S-' || (g % 20000), g % 500 FROM generate_series(1, 600000) g" \
	"ANALYZE speed_orders" || die "seeding Postgres"
ok "speed_orders"

mkdir -p "$work/defs"
cat >"$work/defs/warehouse.yaml" <<YAML
apiVersion: cronos.dev/v1
kind: DataSource
metadata: {name: warehouse}
spec: {driver: postgres, dsn: "$CRONOS_POSTGRES_DSN"}
YAML
cat >"$work/defs/orders.yaml" <<'YAML'
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: orders}
spec:
  sources: [{ref: warehouse}]
  query: SELECT id, sku, amount FROM speed_orders
  fields:
    - {name: sku,    type: string,  role: dimension}
    - {name: amount, type: decimal, role: measure, aggregate: sum}
YAML
cat >"$work/defs/pipeline.yaml" <<'YAML'
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: pipeline}
spec:
  sources: [{ref: warehouse}]
  query: SELECT 'won' AS stage, 3 AS deals FROM (SELECT 1 FROM pg_sleep(3.5)) AS pause
  fields:
    - {name: stage, type: string,  role: dimension}
    - {name: deals, type: integer, role: measure, aggregate: sum}
YAML
cat >"$work/defs/sales.yaml" <<'YAML'
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: sales, title: Sales}
spec:
  dataset: orders
  filters:
    - {name: sku, type: string, label: SKU, bind: {orders: sku}}
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - {kind: stat, label: Revenue, value: {field: amount, aggregate: sum}}
        - {kind: table, title: Pipeline, dataset: pipeline, columns: [stage, deals]}
YAML

cat >"$work/model.py" <<'PY'
import json, sys
from http.server import BaseHTTPRequestHandler, HTTPServer
log = sys.argv[2]
class Model(BaseHTTPRequestHandler):
    def do_POST(self):
        body = json.loads(self.rfile.read(int(self.headers["content-length"])))
        with open(log, "a") as f:
            f.write(json.dumps(body) + "\n")
        text = ("Each time Sales opens, the database reads all 600,000 orders to find the few for one SKU. "
                "An index is a sorted list of SKUs that lets it jump straight to them. "
                "It is built without blocking anyone who is writing orders.")
        out = json.dumps({"id": "msg_1", "type": "message", "role": "assistant", "model": "stand-in",
                          "content": [{"type": "text", "text": text}], "stop_reason": "end_turn",
                          "usage": {"input_tokens": 1, "output_tokens": 1}}).encode()
        self.send_response(200)
        self.send_header("content-type", "application/json")
        self.send_header("content-length", str(len(out)))
        self.end_headers()
        self.wfile.write(out)
    def log_message(self, *a):
        pass
HTTPServer(("127.0.0.1", int(sys.argv[1])), Model).serve_forever()
PY
python3 "$work/model.py" "$MODEL_PORT" "$work/sent.jsonl" & model=$!

say "cronos"
go build -o bin/cronosd ./cmd/cronosd || die "build"
go build -o bin/cronos-token ./cmd/cronos-token || die "build"
go build -o bin/cronos-user ./cmd/cronos-user || die "build"
export CRONOS_SIGNING_KEY=0123456789abcdef0123456789abcdef
start() {
	env CRONOS_ADDR=":$PORT" CRONOS_DEFINITIONS="$work/defs" CRONOS_ORG=acme CRONOS_PROJECT=finance \
		CRONOS_STORE_DRIVER=sqlite CRONOS_STORE_DSN="file:$work/c.db" CRONOS_EXPLAIN_SLOW=1ms \
		CRONOS_AI_API_KEY=sk-stand-in CRONOS_AI_BASE_URL="http://127.0.0.1:$MODEL_PORT" \
		CRONOS_ORIGINS="http://localhost:$WEB" ./bin/cronosd >>"$work/log" 2>&1 & srv=$!
	for _ in $(seq 1 80); do curl -sf "$API/v1/health" >/dev/null 2>&1 && break; sleep 0.25; done
	curl -sf "$API/v1/health" >/dev/null || die "cronosd never came up"
}
start
ADMIN=$(./bin/cronos-token -audience portal -role admin -org acme -project finance -subject fin)
VIEWER=$(./bin/cronos-token -audience portal -role viewer -org acme -project finance -subject viewer)
for sku in S-42 S-43 S-44 S-45; do
	code=$(curl -s -o "$work/out" -w '%{http_code}' -X POST -H "Authorization: Bearer $ADMIN" \
		-H 'content-type: application/json' -d "{\"filters\":{\"sku\":{\"op\":\"eq\",\"values\":[\"$sku\"]}}}" \
		"$API/v1/reports/sales")
	[ "$code" = 200 ] || die "sales did not render ($code): $(head -c 300 "$work/out")"
done
sleep 3; kill -TERM "$srv"; wait "$srv" 2>/dev/null || true; srv=; start
ok "Sales opened four times, each filtered by SKU"

say "The report's speed"
speed() { curl -s -o "$work/speed.json" -w '%{http_code}' -H "Authorization: Bearer $1" "$API/v1/org/performance/reports/sales/speed?days=7"; }
[ "$(speed "$ADMIN")" = 200 ] || die "speed: $(cat "$work/speed.json")"
python3 - "$work/speed.json" <<'PY' || die "the speed is wrong: $(cat "$work/speed.json")"
import json, sys
s = json.load(open(sys.argv[1]))
b = {x["block"]: x for x in s["blocks"]}
assert set(b) == {"Revenue", "Pipeline"}, b
assert s["opens"] == 4 and b["Revenue"]["runs"] == 4, s
assert b["Pipeline"]["p95Ms"] >= 3000 and not b["Pipeline"].get("fixes"), b["Pipeline"]
assert b["Revenue"].get("fixes") and b["Revenue"]["predictedMs"] < b["Revenue"]["p95Ms"], b["Revenue"]
assert len(s["fixes"]) == 1 and "sku" in s["fixes"][0]["title"], s["fixes"]
assert s["predictedMs"] < s["p95Ms"] and s["p95Ms"] >= 3000, s
print(f"   Revenue {b['Revenue']['p95Ms']:.0f} ms -> {b['Revenue']['predictedMs']:.0f} ms; "
      f"Pipeline {b['Pipeline']['p95Ms']:.0f} ms; report {s['p95Ms']:.0f} ms -> {s['predictedMs']:.0f} ms")
PY
ok "each block's p95, and the index marked on the block it helps"
[ "$(speed "$VIEWER")" = 404 ] || die "a viewer read the report's speed"
ok "a viewer is told nothing"

say "In the portal, and in plain words"
printf 'an-owners-password-1' | ./bin/cronos-user -dsn "file:$work/c.db" -driver sqlite \
	-email owner@acme.example -name Olivia -role admin -org acme -project finance >/dev/null ||
	die "could not create the admin"
curl -s -X POST -H 'content-type: application/json' \
	-d '{"email":"owner@acme.example","password":"an-owners-password-1"}' "$API/v1/auth/login" >"$work/session.json"
( cd apps/portal && VITE_CRONOS_API="$API" bunx vite --port "$WEB" --strictPort >"$work/web.log" 2>&1 ) & web=$!
for _ in $(seq 1 80); do curl -sf "http://localhost:$WEB/" >/dev/null 2>&1 && break; sleep 0.25; done
WEB=$WEB SESSION="$work/session.json" SHOTS="$SHOTS" node scripts/live-speed.mjs || die "the portal"
ok "the hint over Sales, its Speed panel, and the fix in plain words"
python3 - "$work/sent.jsonl" "$CRONOS_POSTGRES_DSN" <<'PY' || die "what reached the model is wrong"
import json, sys
sent = [json.loads(l) for l in open(sys.argv[1])]
assert len(sent) == 1, f"want one request, got {len(sent)}"
text = json.dumps(sent[0])
assert "Full scan" in text or "full scan" in text.lower(), "the checks were not sent"
for never in ("CREATE INDEX", "finance", "SELECT"):
    assert never not in text, f"{never!r} reached the model"
PY
ok "the model was sent the checks, and no SQL or project name"
