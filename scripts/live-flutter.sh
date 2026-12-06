#!/usr/bin/env bash
# Drives the Flutter package against a real cronosd: both of its renderers.
#
# Chrome, over the DevTools protocol, plays the WebView: the session the
# package's widget runs speaks to the page cronosd serves, renews its token on
# its own, and hears what the page says back. No CRONOS_ORIGINS on purpose: an app has no origin to list, and the page
# being served from cronos is what makes that work.
set -euo pipefail
cd "$(dirname "$0")/.."

export CRONOS_SIGNING_KEY="${CRONOS_SIGNING_KEY:-development-key-at-least-32-bytes-long}"
export CRONOS_EMBED_KEY="${CRONOS_EMBED_KEY:-development-embed-key-32-bytes-long}"
unset CRONOS_ORIGINS CRONOS_EMBED_KEY_PREVIOUS
export CRONOS_DEFINITIONS=demo/definitions
export CRONOS_SEED=demo/seed.sql
export CRONOS_ADDR="${CRONOS_ADDR:-:8790}"
export CRONOS_ORG=acme
export CRONOS_PROJECT=finance
PORT="${CRONOS_ADDR#:}"

./scripts/embed-bundle.sh
go build -o bin/cronosd ./cmd/cronosd
go build -o bin/cronos-token ./cmd/cronos-token

./bin/cronosd > /tmp/cronosd-flutter.log 2>&1 &
SERVER=$!
trap 'kill $SERVER 2>/dev/null || true' EXIT

for _ in $(seq 1 40); do
  curl -sf -o /dev/null "http://localhost:${PORT}/v1/health" && break
  sleep 0.25
done



export CRONOS_BASE="http://localhost:${PORT}"
export CRONOS_TOKEN="$(./bin/cronos-token -scope customer_id=c-1 -report billing-summary)"
export CRONOS_TOKEN_PNL="$(./bin/cronos-token -report management-pnl)"
export CRONOS_TOKEN_C2="$(./bin/cronos-token -scope customer_id=c-2 -report billing-summary)"
cd packages/flutter
flutter pub get >/dev/null
echo '-- the web renderer: FrameSession through the frame page'
dart run tool/live_frame.dart
echo '-- the native renderer: the client, auto mode, taps and rows'
dart run tool/live_native.dart
