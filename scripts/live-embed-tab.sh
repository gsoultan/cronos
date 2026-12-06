#!/usr/bin/env bash
# Share › Embed in an app, against a real cronosd.
#
# The tab hands out snippets. This copies them out of the portal, pastes them
# into a page on another origin and checks that page shows the report, scoped
# to one customer — so a snippet that has drifted from the element, the route
# or the server fails here rather than in somebody's product.
set -euo pipefail
cd "$(dirname "$0")/.."

export CRONOS_SIGNING_KEY="${CRONOS_SIGNING_KEY:-development-key-at-least-32-bytes-long}"
export CRONOS_DEFINITIONS=demo/definitions
export CRONOS_SEED=demo/seed.sql
export CRONOS_ADDR="${CRONOS_ADDR:-:8795}"
export CRONOS_ORG=acme CRONOS_PROJECT=finance
unset CRONOS_EMBED_KEY CRONOS_EMBED_KEY_PREVIOUS
# Somebody signs in, so the tab fills in the session's organisation and project.
export CRONOS_STORE_DRIVER=sqlite
export CRONOS_STORE_DSN="file:${TMPDIR:-/tmp}/cronos-embed-tab.db"
rm -f "${TMPDIR:-/tmp}/cronos-embed-tab.db"
PORT="${CRONOS_ADDR#:}"
WEB_PORT="${PORTAL_PORT:-5175}"
HOST_PORT="${HOST_PORT:-5176}"
# The portal, and the page the copied snippets are pasted into.
export CRONOS_ORIGINS="http://localhost:${WEB_PORT},http://localhost:${HOST_PORT}"

free_port() {
  if lsof -ti "tcp:$1" >/dev/null 2>&1; then
    lsof -ti "tcp:$1" | xargs kill 2>/dev/null || true
    sleep 1
  fi
}
for p in "$PORT" "$WEB_PORT" "$HOST_PORT"; do free_port "$p"; done

# The element the pasted page loads comes from cronosd itself.
./scripts/embed-bundle.sh
go build -o bin/cronosd ./cmd/cronosd
go build -o bin/cronos-token ./cmd/cronos-token
go build -o bin/cronos-user ./cmd/cronos-user

./bin/cronosd > /tmp/cronosd-embed-tab.log 2>&1 &
SERVER=$!
trap 'kill $SERVER 2>/dev/null || true; free_port "$WEB_PORT"' EXIT

for _ in $(seq 1 40); do
  curl -sf -o /dev/null "http://localhost:${PORT}/v1/health" && break
  sleep 0.25
done

echo "correct horse battery staple" | ./bin/cronos-user \
  -email dewi@acme.example -name Dewi -org acme -project finance -role editor >/dev/null
( cd apps/portal && VITE_CRONOS_API="http://localhost:${PORT}" \
  bunx vite --port "$WEB_PORT" --strictPort > /tmp/portal-embed-tab.log 2>&1 ) &

for _ in $(seq 1 60); do
  curl -sf -o /dev/null "http://localhost:${WEB_PORT}/" && break
  sleep 0.5
done

HOST_PORT="$HOST_PORT" BASE="http://localhost:${WEB_PORT}" API="http://localhost:${PORT}" \
EMBED_TOKEN="$(./bin/cronos-token -scope customer_id=c-1 -report billing-summary)" \
  bun apps/portal/scripts/live-embed-tab-check.mjs
