#!/usr/bin/env bash
#
# Moving a session from one organization to another.
#
# docs/tenancy.md has always said a user belongs to many organizations and
# switches between them, and until this check nothing let them: the project
# switch was bounded to the organization in the token. What is proved here is
# the contract the portal's organization switcher depends on:
#
#   - the list names every organization the account is in, with its role
#     there, and none it is not in
#   - entering a project in another organization mints a session there, with
#     the role that membership gives, and none of the home organization's role
#   - what they can read changes with it, and nothing of the tenant they left
#     comes along
#   - the owner of one organization is nobody in the next
#
#   ./scripts/live-orgs.sh
#
# Needs go and python3. Leaves nothing behind.
set -euo pipefail

cd "$(dirname "$0")/.."

PORT=8803
API="http://127.0.0.1:$PORT"

work=$(mktemp -d)
cleanup() {
	[ -n "${server:-}" ] && { kill "$server" 2>/dev/null || true; }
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
id_of() { python3 -c 'import sqlite3,sys; print(sqlite3.connect(sys.argv[1]).execute("SELECT id FROM cronos_users WHERE email=?", (sys.argv[2],)).fetchone()[0])' "$work/cronos.db" "$1"; }
owner_id=$(id_of owner@acme.example)
dewi_id=$(id_of dewi@acme.example)
sql "INSERT INTO cronos_org_roles (org, user_id, role, granted_at, granted_by) VALUES ('acme', '$owner_id', 'owner', '2026-12-06T00:00:00Z', 'live')"
sql "INSERT INTO cronos_memberships (user_id, org, project, role, granted_at, granted_by) VALUES ('$dewi_id', 'globex', 'retail', 'viewer', '2026-12-06T00:00:00Z', 'live')"
ok "acme's owner; globex's admin; Dewi, an editor in acme and a viewer in globex"

owner=$(signin owner@acme.example a-long-enough-password)
dewi=$(signin dewi@acme.example a-long-enough-password)
[ -n "$owner" ] && [ -n "$dewi" ] || die "somebody could not sign in"

say "Where the account belongs"
listed=$(curl -s -H "Authorization: Bearer $dewi" "$API/v1/auth/orgs")
echo "$listed" | grep -q '"org":"acme","role":"member","projects":1' || die "acme is not listed right: $listed"
echo "$listed" | grep -q '"org":"globex","role":"member","projects":1' || die "globex is not listed right: $listed"
echo "$listed" | grep -q '"current":"acme"' || die "the list does not say where she is: $listed"
ok "Dewi sees acme and globex, a member of each, and that she is in acme"

listed=$(curl -s -H "Authorization: Bearer $owner" "$API/v1/auth/orgs")
echo "$listed" | grep -q '"org":"acme","role":"owner"' || die "the owner's own organization: $listed"
echo "$listed" | grep -q 'globex' && die "acme's owner was told about globex: $listed"
ok "acme's owner sees acme, as its owner, and nothing of globex"

offered=$(curl -s -H "Authorization: Bearer $dewi" "$API/v1/auth/project?org=globex")
echo "$offered" | grep -q '"project":"retail","role":"viewer"' || die "globex's projects for Dewi: $offered"
offered=$(curl -s -H "Authorization: Bearer $owner" "$API/v1/auth/project?org=globex")
echo "$offered" | grep -q '"projects":\[\]' || die "acme's owner was offered globex's projects: $offered"
ok "globex offers Dewi retail as a viewer, and acme's owner nothing"

say "Moving to another organization"
before=$(reports "$dewi")
case "$before" in *customer-overview*) ok "in acme she reads $before" ;; *) die "acme: $before" ;; esac

moved=$(curl -s -X POST -H "Authorization: Bearer $dewi" -H 'content-type: application/json' \
	-d '{"org":"globex","project":"retail"}' "$API/v1/auth/project")
there=$(printf '%s' "$moved" | token)
[ -n "$there" ] || die "no token came back: $moved"
printf '%s' "$moved" | grep -q '"role":"viewer"' || die "not a viewer there: $moved"
printf '%s' "$moved" | grep -q '"orgRole":""' || die "an org role travelled: $moved"
ok "a session for globex/retail came back, as a viewer with no org role"

after=$(reports "$there")
case "$after" in *deliveries*) ok "and she reads globex's reports: $after" ;; *) die "globex: $after" ;; esac
case "$after" in *customer-overview*) die "acme's reports came along: $after" ;; *) ok "and none of acme's came with her" ;; esac

listed=$(curl -s -H "Authorization: Bearer $there" "$API/v1/auth/orgs")
echo "$listed" | grep -q '"current":"globex"' || die "the new session does not say it is in globex: $listed"
ok "the switcher's list now says she is in globex"

back=$(curl -s -X POST -H "Authorization: Bearer $there" -H 'content-type: application/json' \
	-d '{"org":"acme","project":"finance"}' "$API/v1/auth/project")
printf '%s' "$back" | grep -q '"role":"editor"' || die "going home: $back"
ok "and back to acme, an editor again"

say "The owner of one tenant is nobody in the next"
refused=$(curl -s -o /dev/null -w '%{http_code}' -X POST -H "Authorization: Bearer $owner" \
	-H 'content-type: application/json' -d '{"org":"globex","project":"retail"}' "$API/v1/auth/project")
[ "$refused" = 404 ] || die "acme's owner entering globex answered $refused"
ok "acme's owner naming globex/retail is refused ($refused)"
refused=$(curl -s -o /dev/null -w '%{http_code}' -X POST -H "Authorization: Bearer $dewi" \
	-H 'content-type: application/json' -d '{"org":"globex","project":"payroll"}' "$API/v1/auth/project")
[ "$refused" = 404 ] || die "a globex project she is not in answered $refused"
ok "and a globex project Dewi is not in is refused ($refused)"

say "A session goes to every organization the account belongs to, and takes nothing with it"
