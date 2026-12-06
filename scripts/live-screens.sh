#!/usr/bin/env bash
# Many screens left open on one dashboard, against a built cronosd and Postgres.
#
# What it answers: with hundreds of screens open — wall TVs, browser tabs —
# showing a report that updates itself, how many queries reach the database,
# what cronosd costs in memory and CPU, and how long a change takes to appear.
# Screens here are fetch loops speaking the embed element's protocol (the
# interval from the report, a tenth of jitter, If-None-Match); the element
# itself is driven in a browser by packages/embed's checks.
#
# Needs a Postgres it may create tables in, with pg_stat_statements loaded
# (shared_preload_libraries), which is how statements are counted: PGDSN,
# default the local one.
set -euo pipefail
cd "$(dirname "$0")/.."

PGDSN="${PGDSN:-postgres://cronos:cronos@localhost:5432/screens?sslmode=disable}"
CUSTOMERS="${CUSTOMERS:-30}"      # distinct row scopes on screen
SCREENS="${SCREENS:-300}"         # screens, spread evenly over the customers
SECONDS_RUN="${SECONDS_RUN:-90}"
PORT="${PORT:-8786}"
WORK="$(mktemp -d)"
trap 'kill $SERVER 2>/dev/null || true; rm -rf "$WORK"' EXIT

echo "loading 1,000 customers and 100,000 invoices into postgres…"
psql -q "$PGDSN" <<'SQL'
CREATE EXTENSION IF NOT EXISTS pg_stat_statements;
DROP TABLE IF EXISTS invoices, customers CASCADE;
CREATE TABLE customers (id TEXT PRIMARY KEY, name TEXT, city TEXT);
CREATE TABLE invoices (id TEXT PRIMARY KEY, customer_id TEXT, issued_at DATE,
  currency TEXT, total REAL, status TEXT);
INSERT INTO customers SELECT 'c-'||i, 'Customer '||i, 'City '||(i % 7) FROM generate_series(1, 1000) i;
INSERT INTO invoices SELECT 'i-'||k, 'c-'||(k % 1000 + 1), DATE '2025-01-01' + (k % 700),
  'EUR', (k * 37) % 40000 + 100,
  (ARRAY['paid','sent','overdue','draft'])[k % 4 + 1]
  FROM generate_series(1, 100000) k;
CREATE INDEX invoices_by_customer ON invoices (customer_id);
ANALYZE;
SQL

go build -o bin/cronosd ./cmd/cronosd
go build -o bin/cronos-token ./cmd/cronos-token

cp -r demo/definitions "$WORK/definitions"
cat > "$WORK/definitions/warehouse.yaml" <<'YAML'
apiVersion: cronos.dev/v1
kind: DataSource
metadata: {name: warehouse, title: Screens warehouse}
spec:
  driver: postgres
  dsn: "${secret:pg_dsn}"
  limits: {statementTimeout: 30s, maxRows: 1000000}
YAML
# The shortest interval a report may ask for, so the run sees several rounds.
sed -i 's/^  dataset: invoices$/  dataset: invoices\n  live: 10s/' "$WORK/definitions/billing-summary.yaml"

export CRONOS_SECRET_PG_DSN="$PGDSN"
export CRONOS_SIGNING_KEY="${CRONOS_SIGNING_KEY:-development-key-at-least-32-bytes-long}"
unset CRONOS_EMBED_KEY CRONOS_EMBED_KEY_PREVIOUS CRONOS_SEED
export CRONOS_DEFINITIONS="$WORK/definitions"
export CRONOS_ORG=acme CRONOS_PROJECT=finance
export CRONOS_ADDR=":$PORT"
export CRONOS_STORE_DRIVER=sqlite CRONOS_STORE_DSN="file:$WORK/store.db"
export CRONOS_AUDIT=off

./bin/cronosd > "$WORK/server.log" 2>&1 &
SERVER=$!
for _ in $(seq 1 60); do
  curl -sf -o /dev/null "http://localhost:$PORT/v1/health" && break
  sleep 0.5
done

: > "$WORK/tokens"
for i in $(seq 0 $((SCREENS - 1))); do
  echo "c-$((i % CUSTOMERS + 1)) $(./bin/cronos-token -org acme -project finance -for 2h \
    -subject "screen-$i" -scope "customer_id=c-$((i % CUSTOMERS + 1))" -report billing-summary)" >> "$WORK/tokens"
done

# A customer no screen shows, rendered once: what one render costs unshared.
BASELINE_TOKEN="$(./bin/cronos-token -org acme -project finance -subject baseline \
  -scope customer_id=c-999 -report billing-summary)" \
API="http://localhost:$PORT" TOKENS="$WORK/tokens" PID="$SERVER" PGDSN="$PGDSN" \
  SECONDS_RUN="$SECONDS_RUN" bun scripts/screens-check.mjs

echo
echo "--- what the server said about itself ---"
grep -E "level=(WARN|ERROR)" "$WORK/server.log" | head -10 || echo "  nothing at warn or above"
