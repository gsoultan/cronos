#!/usr/bin/env bash
#
# An account in one organization is invited to a project in another, and joins
# it with the password it already has.
#
# A real cronosd against SQLite, a mail sink that keeps what it is sent
# (scripts/smtp-sink.py), and Chrome for the invitation page and the header
# afterwards. acme's admin invites Dewi, whose account lives in globex.
#
#   ./scripts/live-join.sh      (SHOTS=/some/dir keeps screenshots)
#
# Needs go, bun and python3. Leaves nothing behind.
set -euo pipefail

cd "$(dirname "$0")/.."

PORT=8805
WEB_PORT=5176
SMTP_PORT=2526
API="http://127.0.0.1:$PORT"
PORTAL="http://localhost:$WEB_PORT"

work=$(mktemp -d)
cleanup() {
	[ -n "${server:-}" ] && { kill "$server" 2>/dev/null || true; }
	[ -n "${sink:-}" ] && { kill "$sink" 2>/dev/null || true; }
	fuser -k "$WEB_PORT/tcp" >/dev/null 2>&1 || true
	rm -rf "$work" || true
	return 0
}
trap 'cleanup 2>/dev/null' EXIT

say() { printf '\n\033[1m%s\033[0m\n' "$*"; }
ok() { printf '  \033[32mok\033[0m %s\n' "$*"; }
die() { printf '  \033[31mFAILED\033[0m %s\n' "$*" >&2; exit 1; }

say "A deployment with two organizations and a mail server"
python3 scripts/smtp-sink.py "$SMTP_PORT" "$work/mail" &
sink=$!
go build -o bin/cronosd ./cmd/cronosd || die "build"
go build -o bin/cronos-user ./cmd/cronos-user || die "build"

mkdir -p "$work/defs/acme/finance" "$work/defs/globex/retail"
cp demo/definitions/warehouse.yaml demo/definitions/customers.yaml \
	demo/definitions/customer-overview.yaml "$work/defs/acme/finance/"
cp demo/definitions/shipments.yaml "$work/defs/globex/retail/"
sed 's/cronos-demo/cronos-globex/' demo/definitions/warehouse.yaml >"$work/defs/globex/retail/warehouse.yaml"

CRONOS_ADDR=":$PORT" \
	CRONOS_ORIGINS="$PORTAL" \
	CRONOS_PORTAL_URL="$PORTAL" \
	CRONOS_SMTP_HOST="127.0.0.1:$SMTP_PORT" \
	CRONOS_SMTP_FROM="cronos@acme.example" \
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

user() {
	printf '%s' "$5" | ./bin/cronos-user -dsn "file:$work/cronos.db" -driver sqlite \
		-email "$1" -name "$1" -role "$2" -org "$3" -project "$4" >/dev/null 2>&1 ||
		die "could not create $1"
}
user ada@acme.example admin acme finance an-administrators-password
user dewi@globex.example admin globex retail dewis-own-long-password
ok "acme's admin Ada; Dewi, whose account is in globex"

json() { python3 -c "import json,sys; print(json.load(sys.stdin)$1)"; }
ada=$(curl -s "$API/v1/auth/login" -H 'content-type: application/json' \
	-d '{"email":"ada@acme.example","password":"an-administrators-password"}' | json '["token"]')

say "Inviting an address that has an account elsewhere"
# A password typed for an account in another organization is not used: the
# answer is an invitation, the same as for an address nobody has.
out=$(curl -s -w '\n%{http_code}' -X POST "$API/v1/people" \
	-H "Authorization: Bearer $ada" -H 'content-type: application/json' \
	-d '{"email":"dewi@globex.example","name":"Dewi","role":"editor","password":"ada-chose-this-one"}')
[ "$(printf '%s' "$out" | tail -1)" = 201 ] || { printf '%s\n' "$out"; die "inviting was refused"; }
printf '%s' "$out" | grep -q '"expires"' || { printf '%s\n' "$out"; die "the answer was not an invitation"; }
printf '%s' "$out" | grep -q 'retail' && die "the answer described Dewi's account in globex"
ok "answered with an invitation, saying nothing about the account"

code=$(curl -s -o /dev/null -w '%{http_code}' "$API/v1/auth/login" -H 'content-type: application/json' \
	-d '{"email":"dewi@globex.example","password":"ada-chose-this-one"}')
[ "$code" != 200 ] || die "the password Ada typed signs in as Dewi"
ok "and the password Ada typed was not set on Dewi's account"

for _ in $(seq 1 40); do
	ls "$work/mail"/*.eml >/dev/null 2>&1 && break
	sleep 0.25
done
body=$(python3 -c '
import email, glob, sys
path = sorted(glob.glob(sys.argv[1] + "/*.eml"))[-1]
message = email.message_from_bytes(open(path, "rb").read())
part = next(p for p in message.walk() if p.get_content_type() == "text/plain")
print(part.get_payload(decode=True).decode("utf-8", "replace"))' "$work/mail")
printf '%s' "$body" | grep -q 'already sign in' || { printf '%s\n' "$body"; die "the email does not say an account can join"; }
secret=$(printf '%s' "$body" | grep -o "invitation#secret=[A-Za-z0-9_%-]*" | head -1 | sed 's/.*secret=//')
[ -n "$secret" ] || { printf '%s\n' "$body"; die "no link in the email"; }
ok "the email arrived, with a link"

described=$(curl -s "$API/v1/auth/invitation?secret=$secret")
printf '%s' "$described" | grep -q '"existing":true' || { printf '%s\n' "$described"; die "the invitation does not know the account exists"; }
ok "the invitation says the address has an account"

code=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$API/v1/auth/invitation" \
	-H 'content-type: application/json' -d "{\"secret\":\"$secret\",\"password\":\"not-dewis-password\"}")
[ "$code" = 401 ] || die "a wrong password answered $code"
curl -s "$API/v1/auth/invitation?secret=$secret" | grep -q '"existing":true' || die "a wrong password spent the invitation"
ok "a wrong password is refused, and spends nothing"

say "Joining, in a browser"
( cd apps/portal && VITE_CRONOS_API="$API" \
	bunx vite --port "$WEB_PORT" --strictPort >"$work/vite.log" 2>&1 ) &
for _ in $(seq 1 80); do
	curl -sf "$PORTAL" >/dev/null 2>&1 && break
	sleep 0.25
done
BASE="$PORTAL" SECRET="$secret" SHOTS="${SHOTS:-}" bun apps/portal/scripts/live-join-check.mjs ||
	die "joining in the browser"

say "Afterwards"
dewi=$(curl -s "$API/v1/auth/login" -H 'content-type: application/json' \
	-d '{"email":"dewi@globex.example","password":"dewis-own-long-password"}' | json '["token"]')
orgs=$(curl -s -H "Authorization: Bearer $dewi" "$API/v1/auth/orgs")
printf '%s' "$orgs" | grep -q '"acme"' && printf '%s' "$orgs" | grep -q '"globex"' ||
	{ printf '%s\n' "$orgs"; die "Dewi does not belong to both organizations"; }
ok "Dewi belongs to globex and acme"
printf '%s' "$orgs" | python3 -c '
import json, sys
home = json.load(sys.stdin)["current"]
sys.exit(0 if home == "globex" else 1)' || die "signing in no longer starts in globex"
ok "signing in still starts where the account lives"

code=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$API/v1/auth/invitation" \
	-H 'content-type: application/json' -d "{\"secret\":\"$secret\",\"password\":\"dewis-own-long-password\"}")
[ "$code" = 410 ] || die "the link worked twice: $code"
ok "and the link is spent"
