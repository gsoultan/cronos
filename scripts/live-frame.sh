#!/usr/bin/env bash
# Drives /v1/embed/frame against a real cronosd, as a native app's WebView would.
#
# The app's side is played by a browser page that defines the CronosHost
# channel a WebView's JavaScript bridge would, and calls cronosFrame through
# it. No CRONOS_ORIGINS on purpose: an app has no origin to list, and the page
# being served from cronos is what makes that work.
set -euo pipefail
cd "$(dirname "$0")/.."

export CRONOS_SIGNING_KEY="${CRONOS_SIGNING_KEY:-development-key-at-least-32-bytes-long}"
export CRONOS_EMBED_KEY="${CRONOS_EMBED_KEY:-development-embed-key-32-bytes-long}"
unset CRONOS_ORIGINS CRONOS_EMBED_KEY_PREVIOUS
export CRONOS_DEFINITIONS=demo/definitions
export CRONOS_SEED=demo/seed.sql
export CRONOS_ADDR="${CRONOS_ADDR:-:8789}"
export CRONOS_ORG=acme
export CRONOS_PROJECT=finance
PORT="${CRONOS_ADDR#:}"

./scripts/embed-bundle.sh
go build -o bin/cronosd ./cmd/cronosd
go build -o bin/cronos-token ./cmd/cronos-token

./bin/cronosd > /tmp/cronosd-frame.log 2>&1 &
SERVER=$!
trap 'kill $SERVER 2>/dev/null || true' EXIT

for _ in $(seq 1 40); do
  curl -sf -o /dev/null "http://localhost:${PORT}/v1/health" && break
  sleep 0.25
done



CRONOS_BASE="http://localhost:${PORT}" \
CRONOS_TOKEN="$(./bin/cronos-token -scope customer_id=c-1 -report billing-summary)" \
CRONOS_TOKEN_C2="$(./bin/cronos-token -scope customer_id=c-2 -report billing-summary)" \
  bun packages/embed/scripts/live-frame.mjs
