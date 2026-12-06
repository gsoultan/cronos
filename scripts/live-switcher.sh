#!/usr/bin/env bash
#
# The portal's organization and project switchers, on a built cronosd where
# one account belongs to two organizations. The server half is
# scripts/live-orgs.sh; this drives the header and the menu in Chrome.
#
#   ./scripts/live-switcher.sh      (SHOTS=/some/dir keeps screenshots)
#
# Needs go, bun and python3. Leaves nothing behind.
set -euo pipefail

cd "$(dirname "$0")/.."

PORT=8804
WEB_PORT=5175
API="http://127.0.0.1:$PORT"

work=$(mktemp -d)
cleanup() {
	[ -n "${server:-}" ] && { kill "$server" 2>/dev/null || true; }
	fuser -k "$WEB_PORT/tcp" >/dev/null 2>&1 || true
	rm -rf "$work" || true
	return 0
}
trap 'cleanup 2>/dev/null' EXIT

say() { printf '\n\033[1m%s\033[0m\n' "$*"; }
ok() { printf '  \033[32mok\033[0m %s\n' "$*"; }
die() { printf '  \033[31mFAILED\033[0m %s\n' "$*" >&2; exit 1; }

token() { python3 -c 'import json,sys; print(json.load(sys.stdin).get("token",""))'; }
signin() {
	curl -s -X POST -H 'content-type: application/json' \
		-d "{\"email\":\"$1\",\"password\":\"$2\"}" "$API/v1/auth/login" | token
}
reports() {
	curl -s -H "Authorization: Bearer $1" "$API/v1/catalog" |
		python3 -c 'import json,sys; print(" ".join(sorted(r["name"] for r in json.load(sys.stdin).get("reports",[]))))'
}
# sql runs one statement against the store, for the grants no endpoint makes
# yet: an org role, and a membership in another organization.
sql() { python3 -c 'import sqlite3,sys; c=sqlite3.connect(sys.argv[1]); c.execute(sys.argv[2]); c.commit()' "$work/cronos.db" "$1"; }

say "One deployment, two organizations"
go build -o bin/cronosd ./cmd/cronosd || die "build"
go build -o bin/cronos-user ./cmd/cronos-user || die "build"

mkdir -p "$work/defs/acme/finance" "$work/defs/globex/retail"
cp demo/definitions/warehouse.yaml demo/definitions/customers.yaml \
	demo/definitions/customer-list.yaml demo/definitions/customer-overview.yaml \
	"$work/defs/acme/finance/"
cp demo/definitions/shipments.yaml "$work/defs/globex/retail/"
sed 's/cronos-demo/cronos-globex/' demo/definitions/warehouse.yaml >"$work/defs/globex/retail/warehouse.yaml"
cat >"$work/defs/globex/retail/deliveries.yaml" <<'YAML'
apiVersion: cronos.dev/v1
kind: Report
metadata:
  name: deliveries
  title: Deliveries
spec:
  dataset: shipments
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - kind: table
          title: Shipments
          columns: [id]
YAML

CRONOS_ADDR=":$PORT" \
	CRONOS_ORIGINS="http://localhost:$WEB_PORT" \
	CRONOS_DEFINITIONS="$work/defs" \
	CRONOS_PROJECTS="acme/finance,globex/retail" \
	CRONOS_STORE_DRIVER=sqlite \
	CRONOS_STORE_DSN="file:$work/cronos.db" \
	CRONOS_SIGNING_KEY=0123456789abcdef0123456789abcdef \
	./bin/cronosd >"$work/log" 2>&1 &
server=$!
for _ in $(seq 1 60); do
	curl -sf "$API/v1/health" >/dev/null 2>&1 && break
	sleep 0.25
done
curl -sf "$API/v1/health" >/dev/null || { cat "$work/log"; die "cronos never came up"; }
ok "serving acme/finance and globex/retail"

user() {
	printf 'a-long-enough-password' | ./bin/cronos-user \
		-dsn "file:$work/cronos.db" -driver sqlite \
		-email "$1" -name "$1" -role "$2" -org "$3" -project "$4" >/dev/null 2>&1 ||
		die "could not create $1"
}
user owner@acme.example admin acme finance
user admin@globex.example admin globex retail
user dewi@acme.example editor acme finance
printf 'a-long-enough-password' | ./bin/cronos-user -dsn "file:$work/cronos.db" -driver sqlite \
	-email ops@acme.example -name ops -role viewer -org acme -project finance -platform >/dev/null 2>&1 ||
	die "could not create the platform administrator"
id_of() { python3 -c 'import sqlite3,sys; print(sqlite3.connect(sys.argv[1]).execute("SELECT id FROM cronos_users WHERE email=?", (sys.argv[2],)).fetchone()[0])' "$work/cronos.db" "$1"; }
owner_id=$(id_of owner@acme.example)
dewi_id=$(id_of dewi@acme.example)
sql "INSERT INTO cronos_org_roles (org, user_id, role, granted_at, granted_by) VALUES ('acme', '$owner_id', 'owner', '2026-12-06T00:00:00Z', 'live')"
sql "INSERT INTO cronos_memberships (user_id, org, project, role, granted_at, granted_by) VALUES ('$dewi_id', 'globex', 'retail', 'viewer', '2026-12-06T00:00:00Z', 'live')"
ok "acme's owner; globex's admin; Dewi, an editor in acme and a viewer in globex; ops, who administers the deployment"

owner=$(signin owner@acme.example a-long-enough-password)
dewi=$(signin dewi@acme.example a-long-enough-password)
[ -n "$owner" ] && [ -n "$dewi" ] || die "somebody could not sign in"

say "The switchers, in a browser"
( cd apps/portal && VITE_CRONOS_API="$API" \
	bunx vite --port "$WEB_PORT" --strictPort >"$work/vite.log" 2>&1 ) &
for _ in $(seq 1 80); do
	curl -sf "http://localhost:$WEB_PORT" >/dev/null 2>&1 && break
	sleep 0.25
done
BASE="http://localhost:$WEB_PORT" SHOTS="${SHOTS:-}" bun apps/portal/scripts/live-switcher-check.mjs ||
	die "the switchers"
