#!/usr/bin/env bash
#
#> The row-level security sample: one dashboard, seven people, and each of them
#> reads a different part of the same company. See demo/row-level-security.
#>
#>   scripts/rls-sample.sh            start it with the portal, add the people, leave it running
#>   scripts/rls-sample.sh --check    start it, prove what each person reads, stop
#>
#> SQLite by default, seeded for you. Any other database: load
#> demo/row-level-security/seed/<driver>.sql into it with its own client, then
#>
#>   RLS_DRIVER=postgres RLS_DSN='postgres://user:pass@host/db' scripts/rls-sample.sh
#>
#> RLS_DRIVER is postgres, mysql, sqlserver, clickhouse, duckdb or sqlite; SQLite
#> and DuckDB need no RLS_DSN, and are seeded for you. Everybody's
#> password is rls-sample-password; the administrator is admin@rls.example.
#> The API listens on RLS_API_PORT (8090), the portal on CRONOS_WEB_PORT (5173).
#
# One script for both because they are the same thing: the people, their
# groups and their scopes are created through the API a real administrator
# uses, and --check then asks that API, as each of them, what they can see.
# A sample whose instructions drift from what the code does is worse than no
# sample, and the check is what stops the drift.
#
# Written for bash 3.2, like dev.sh.
set -euo pipefail
cd "$(dirname "$0")/.."
ROOT="$(pwd)"

CHECK=0
case "${1:-}" in
--check) CHECK=1 ;;
'') ;;
-h | --help) sed -n 's/^#> \{0,1\}//p' "$0"; exit 0 ;;
*) echo "unknown option: $1 (try --help)" >&2; exit 2 ;;
esac

DRIVER="${RLS_DRIVER:-sqlite}"
PORT="${RLS_API_PORT:-8090}"
WEB_PORT="${CRONOS_WEB_PORT:-5173}"
API="http://127.0.0.1:$PORT"
PASSWORD=rls-sample-password
SAMPLE=demo/row-level-security

say() { printf '\n\033[1m%s\033[0m\n' "$*"; }
ok() { printf '  \033[32mok\033[0m %s\n' "$*"; }
die() { printf '  \033[31mFAILED\033[0m %s\n' "$*" >&2; [ -f "${work:-}/log" ] && tail -15 "$work/log" >&2; exit 1; }

case "$DRIVER" in
sqlite | postgres | mysql | sqlserver | clickhouse | duckdb) ;;
*) die "RLS_DRIVER=$DRIVER is not one the sample is written for" ;;
esac
case "$DRIVER" in
sqlite | duckdb) ;;
*) [ -n "${RLS_DSN:-}" ] ||
	die "RLS_DRIVER=$DRIVER needs RLS_DSN, for a database seeded with $SAMPLE/seed/$DRIVER.sql" ;;
esac

# A fresh deployment every run. The sample is somewhere to look, not somewhere
# to keep work, and starting over is what makes the people it prints true.
if [ "$CHECK" = 1 ]; then
	work=$(mktemp -d)
else
	work="$ROOT/.dev-rls"
	rm -rf "$work"
	mkdir -p "$work"
fi
cleanup() {
	[ -n "${server:-}" ] && { kill "$server" 2>/dev/null || true; }
	[ -n "${portal:-}" ] && { kill "$portal" 2>/dev/null || true; }
	[ "$CHECK" = 1 ] && rm -rf "$work"
	return 0
}
trap 'cleanup 2>/dev/null' EXIT

# --- the server ---------------------------------------------------------------

say "cronosd, over the sample on $DRIVER"
curl -s -o /dev/null --max-time 1 "$API/" 2>/dev/null && die "something is already listening on $PORT"
# DuckDB is cgo and a build tag, like `make duckdb`: the default binary does
# not carry it, and a datasource naming it would be reported unavailable.
tags=''
[ "$DRIVER" = duckdb ] && tags='-tags duckdb'
go build $tags -o bin/cronosd ./cmd/cronosd || die "build"
go build -o bin/cronos-token ./cmd/cronos-token || die "build"

mkdir -p "$work/defs"
cp "$SAMPLE"/definitions/*.yaml "$work/defs/"
seed=''
if [ "$DRIVER" = duckdb ] && [ -z "${RLS_DSN:-}" ]; then
	# A file of our own, which cronosd seeds the way it seeds SQLite.
	RLS_DSN="$work/rls.duckdb"
	seed="$SAMPLE/seed/duckdb.sql"
fi
if [ "$DRIVER" = sqlite ]; then
	seed="$SAMPLE/seed/sqlite.sql"
else
	# The DSN is a secret, so the definition names it rather than holds it —
	# the same as any datasource with a password in it.
	cat >"$work/defs/rls.yaml" <<YAML
apiVersion: cronos.dev/v1
kind: DataSource
metadata:
  name: rls
  title: Row-level security sample
  description: The sample's company, on $DRIVER.
spec:
  driver: $DRIVER
  dsn: \${secret:rls_dsn}
  limits:
    statementTimeout: 30s
    maxRows: 100000
YAML
fi

export CRONOS_SIGNING_KEY="${CRONOS_SIGNING_KEY:-development-key-at-least-32-bytes-long}"
export CRONOS_EMBED_KEY="${CRONOS_EMBED_KEY:-development-embed-key-32-bytes-long}"
CRONOS_ADDR=":$PORT" \
	CRONOS_DEFINITIONS="$work/defs" \
	CRONOS_STORE_DRIVER=sqlite \
	CRONOS_STORE_DSN="file:$work/cronos.db" \
	CRONOS_SECRET_RLS_DSN="${RLS_DSN:-}" \
	CRONOS_SEED="$seed" CRONOS_SEED_SOURCE=rls \
	CRONOS_ORIGINS="http://localhost:$WEB_PORT" \
	./bin/cronosd >"$work/log" 2>&1 &
server=$!
for _ in $(seq 1 80); do
	curl -sf "$API/v1/health" >/dev/null 2>&1 && break
	sleep 0.25
done
curl -sf "$API/v1/health" >/dev/null || die "cronosd never came up"
grep -q 'datasource unavailable' "$work/log" && die "cronosd could not open the $DRIVER database"
ok "listening on $PORT"

json() { python3 -c "import json,sys; d=json.load(sys.stdin); print($1)"; }
post() { curl -s -X POST -H "Authorization: Bearer $1" -H 'content-type: application/json' -d "$3" "$API$2"; }

ADMIN=$(curl -s -X POST -H 'content-type: application/json' \
	-d "{\"email\":\"admin@rls.example\",\"name\":\"Administrator\",\"password\":\"$PASSWORD\",\"org\":\"sample\",\"project\":\"rls\"}" \
	"$API/v1/setup" | json 'd.get("token","")')
[ -n "$ADMIN" ] || die "the deployment could not be set up"
ok "admin@rls.example, an administrator, who is exempt and reads everything"

# --- the people ---------------------------------------------------------------
#
# Each is a viewer in a group of their own, and the group's scope is
# {viewer: <key>}: the key rls_access_rules is written against. A group rather
# than a person's own scope because that is what the portal's Access settings
# set. Their access is the rows in that table, not anything here — this only
# says whose rules they are.

say "Seven people, each confined to their own rules"
person() { # key, name
	local id group
	id=$(post "$ADMIN" /v1/people \
		"{\"email\":\"$1@rls.example\",\"name\":\"$2\",\"role\":\"viewer\",\"password\":\"$PASSWORD\"}" |
		json 'd.get("id","")')
	[ -n "$id" ] || die "could not add $1@rls.example"
	group=$(post "$ADMIN" /v1/groups "{\"name\":\"$2\",\"scope\":{\"viewer\":\"$1\"}}" | json 'd.get("id","")')
	[ -n "$group" ] || die "could not make $2's group"
	[ "$(post "$ADMIN" "/v1/groups/$group/members" "{\"user\":\"$id\"}" | json 'd.get("ok")')" = True ] ||
		die "could not put $2 in their group"
}
person ana "Ana Wijaya"
person budi "Budi Santoso"
person citra "Citra Maharani"
person dewi "Dewi Lestari"
person eko "Eko Prasetyo"
person fajar "Fajar Nugraha"
person gita "Gita Prameswari"
ok "ana, budi, citra, dewi, eko, fajar and gita @rls.example"

# --- what each of them reads --------------------------------------------------

REPORT=rls-who-sees-what
# People, claims and the amount claimed: the dashboard's first three figures.
figures() { json '" ".join([b.get("value","?") for b in d.get("blocks",[]) if b.get("kind")=="stat"][:3])'; }
signin() {
	curl -s -X POST -H 'content-type: application/json' \
		-d "{\"email\":\"$1@rls.example\",\"password\":\"$PASSWORD\"}" "$API/v1/auth/login" | json 'd.get("token","")'
}
portal() {
	local body='{}'
	if [ $# -gt 1 ]; then body=$2; fi
	post "$1" "/v1/reports/$REPORT" "$body" | figures
}
embed() {
	local t
	t=$(./bin/cronos-token -org sample -project rls -subject "$1" -scope "viewer=$1" -report "$REPORT")
	curl -s -X POST -H "Authorization: Bearer $t" -H 'content-type: application/json' \
		-d '{}' "$API/v1/embed/reports/$REPORT" | figures
}

if [ "$CHECK" = 1 ]; then
	say "What each person reads: people, expense claims, amount claimed"
	# Nothing, in any database's words. ClickHouse sums no rows to 0 where the
	# others say NULL, so an empty dashboard reads "$0" there and "—" elsewhere;
	# both are no people and no claims, which is the part that matters.
	same() { [ "$1" = "$2" ] || { [ "$2" = "0 0 —" ] && [ "$1" = "0 0 \$0" ]; }; }
	expect() { # key, figures, why
		local seen
		seen=$(portal "$(signin "$1")")
		same "$seen" "$2" || die "$1 signed in to the portal and read '$seen', not '$2' — $3"
		seen=$(embed "$1")
		same "$seen" "$2" || die "$1 through an embed token read '$seen', not '$2' — $3"
		ok "$1 reads $2 in the portal and embedded — $3"
	}
	expect ana "6 45 \$12,516" "Jakarta, Retail, Sales"
	expect budi "40 280 \$70,496" "all of Retail"
	expect citra "26 185 \$43,755" "all of Surabaya"
	expect dewi "13 93 \$26,725" "her position and everyone under it"
	expect eko "24 177 \$43,831" "Fleet everywhere, and his own team"
	expect fajar "0 0 —" "no rules, so nothing"
	expect gita "81 570 \$144,672" "the top of the chart"
	[ "$(portal "$ADMIN")" = "81 570 \$144,672" ] || die "the administrator does not read the whole company"
	ok "the administrator reads all 81 people and 570 claims, exempt as an administrator"

	say "What nobody can do"
	ana=$(signin ana)
	seen=$(portal "$ana" '{"filters":{"location":{"op":"eq","values":["Surabaya"]}}}')
	same "$seen" "0 0 —" || die "a filter widened Ana's rows to Surabaya: $seen"
	ok "a filter narrows inside the rules and never widens them: Ana asking for Surabaya reads nothing"
	t=$(./bin/cronos-token -org sample -project rls -report "$REPORT")
	seen=$(curl -s -X POST -H "Authorization: Bearer $t" -d '{}' "$API/v1/embed/reports/$REPORT" | figures)
	same "$seen" "0 0 —" || die "an embed token with no viewer read '$seen'"
	ok "an embed token that names no viewer reads nothing, rather than everything"
	t=$(./bin/cronos-token -org sample -project rls -scope viewer=nobody -report "$REPORT")
	seen=$(curl -s -X POST -H "Authorization: Bearer $t" -d '{}' "$API/v1/embed/reports/$REPORT" | figures)
	same "$seen" "0 0 —" || die "a viewer with no rules read '$seen'"
	ok "and neither does a viewer nobody wrote a rule for"
	for r in rls-claim-list; do
		[ "$(post "$ana" "/v1/reports/$r" '{}' | json 'next(b["value"] for b in d["blocks"] if b["kind"]=="stat")')" = '$12,516' ] ||
			die "$r does not apply Ana's rules"
	done
	ok "the claim list applies the same rules: Ana's total is the dashboard's"
	# A DATE column is a string in SQLite and a timestamp in most of the rest,
	# and a table has to read the same either way.
	day=$(post "$ana" /v1/reports/rls-claim-list '{}' | json 'next(b["rows"][0][0] for b in d["blocks"] if b["kind"]=="table")')
	case "$day" in
	[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]) ok "and its dates read as days: $day" ;;
	*) die "a date in the claim list reads '$day'" ;;
	esac
	exit 0
fi

# --- leave it running ---------------------------------------------------------

say "The portal"
CRONOS_API_PORT="$PORT" CRONOS_WEB_PORT="$WEB_PORT" scripts/dev.sh --web &
portal=$!
cat <<EOF

  Open http://localhost:$WEB_PORT and sign in as any of these, password $PASSWORD.
  Open "Who sees what" in the "Row-level security" folder; sign out and in as
  somebody else and open it again.

    admin@rls.example   administrator, exempt         81 people, 570 claims
    ana@rls.example     Jakarta · Retail · Sales        6 people,  45 claims
    budi@rls.example    all of Retail                  40 people, 280 claims
    citra@rls.example   all of Surabaya                26 people, 185 claims
    dewi@rls.example    her position and below         13 people,  93 claims
    eko@rls.example     Fleet, and his own team        24 people, 177 claims
    fajar@rls.example   no rules at all                 0 people,   0 claims
    gita@rls.example    the top of the chart           81 people, 570 claims

  The same as an embedded report, which is how a web or Android app shows it:
    ./bin/cronos-token -org sample -project rls -scope viewer=dewi -report $REPORT

  Ctrl-C stops both.
EOF
wait "$portal"
