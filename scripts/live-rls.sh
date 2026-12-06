#!/usr/bin/env bash
#
# The row-level security sample, on every database it claims to install into.
#
# The sample's promise is that its access rules are ordinary tables and
# ordinary SQL — joins, IN, OR, string comparison — so they work in any
# database cronos reads. A promise like that is only true where it was run.
# This loads demo/row-level-security/seed/<driver>.sql into a real Postgres,
# MySQL, SQL Server and ClickHouse with each one's own client, the way
# somebody installing the sample would, and then runs
# `scripts/rls-sample.sh --check` against each: seven people signing in to the
# portal and seven embed tokens, every one reading exactly the rows their rules
# reach and no other. DuckDB and SQLite need no server: cronosd seeds a file of
# its own, and DuckDB is built with -tags duckdb for it.
#
#   ./scripts/live-rls.sh                     all four, then DuckDB and SQLite
#   ./scripts/live-rls.sh mysql clickhouse    just those
#
# Needs podman or docker (CRONOS_CONTAINER picks). A database whose image will
# not start is reported and the rest still run. Leaves nothing behind.
set -uo pipefail
cd "$(dirname "$0")/.."

ENGINE="${CRONOS_CONTAINER:-}"
if [ -z "$ENGINE" ]; then
	if command -v podman >/dev/null 2>&1; then ENGINE=podman
	elif command -v docker >/dev/null 2>&1; then ENGINE=docker
	fi
fi

say() { printf '\n\033[1;36m== %s ==\033[0m\n' "$*"; }
note() { printf '  %s\n' "$*"; }

PASSWORD='Rls-Sample-Passw0rd!'
NAME=cronos-rls-db
SEED=demo/row-level-security/seed

cleanup() { [ -n "$ENGINE" ] && $ENGINE rm -f "$NAME" >/dev/null 2>&1; return 0; }
trap cleanup EXIT

# wait_for runs a command until it succeeds, for up to two minutes. A log line
# says the process started; an answered question says it will answer.
wait_for() {
	for _ in $(seq 1 120); do "$@" >/dev/null 2>&1 && return 0; sleep 1; done
	$ENGINE logs --tail 20 "$NAME" 2>&1 | sed 's/^/    /' >&2
	return 1
}

# Each database: start it, load the seed with its own client, export RLS_DSN.
up_postgres() {
	$ENGINE run -d --name "$NAME" -p 55432:5432 -e POSTGRES_PASSWORD="$PASSWORD" \
		-e POSTGRES_DB=rls docker.io/library/postgres:16 >/dev/null || return 1
	wait_for $ENGINE exec "$NAME" pg_isready -h 127.0.0.1 -U postgres || return 1
	$ENGINE exec -i -e PGOPTIONS=--client-min-messages=warning "$NAME" psql -q -h 127.0.0.1 -U postgres -d rls -v ON_ERROR_STOP=1 <"$SEED/postgres.sql" >/dev/null || return 1
	RLS_DSN="postgres://postgres:$PASSWORD@127.0.0.1:55432/rls?sslmode=disable"
}
up_mysql() {
	$ENGINE run -d --name "$NAME" -p 53306:3306 -e MYSQL_ROOT_PASSWORD="$PASSWORD" \
		-e MYSQL_DATABASE=rls docker.io/library/mysql:8 >/dev/null || return 1
	# Over TCP, so the entrypoint's temporary init server — which has none —
	# cannot be mistaken for the real one. See live-mysql.sh.
	wait_for $ENGINE exec "$NAME" mysql -h 127.0.0.1 -uroot -p"$PASSWORD" -e 'SELECT 1' rls || return 1
	$ENGINE exec -i "$NAME" mysql -h 127.0.0.1 -uroot -p"$PASSWORD" rls <"$SEED/mysql.sql" 2>/dev/null || return 1
	RLS_DSN="root:$PASSWORD@tcp(127.0.0.1:53306)/rls?parseTime=true"
}
up_sqlserver() {
	$ENGINE run -d --name "$NAME" -p 51433:1433 -e ACCEPT_EULA=Y -e MSSQL_SA_PASSWORD="$PASSWORD" \
		mcr.microsoft.com/mssql/server:2022-latest >/dev/null || return 1
	local cmd=(/opt/mssql-tools18/bin/sqlcmd -C -S 127.0.0.1 -U sa -P "$PASSWORD" -b)
	wait_for $ENGINE exec "$NAME" "${cmd[@]}" -Q 'SELECT 1' || return 1
	$ENGINE exec "$NAME" "${cmd[@]}" -Q 'CREATE DATABASE rls' >/dev/null || return 1
	$ENGINE exec -i "$NAME" "${cmd[@]}" -d rls -i /dev/stdin <"$SEED/sqlserver.sql" >/dev/null || return 1
	RLS_DSN="sqlserver://sa:$(python3 -c 'import urllib.parse,sys; print(urllib.parse.quote(sys.argv[1], safe=""))' "$PASSWORD")@127.0.0.1:51433?database=rls&encrypt=disable"
}
up_clickhouse() {
	# No CLICKHOUSE_DB: with it the entrypoint answers from a temporary server
	# before it has made the database, and the seed lands on "Database rls
	# does not exist". Without it there is one server, and the database is ours.
	$ENGINE run -d --name "$NAME" -p 59000:9000 -e CLICKHOUSE_PASSWORD="$PASSWORD" \
		docker.io/clickhouse/clickhouse-server:latest >/dev/null || return 1
	wait_for $ENGINE exec "$NAME" clickhouse-client --password "$PASSWORD" -q 'SELECT 1' || return 1
	$ENGINE exec "$NAME" clickhouse-client --password "$PASSWORD" -q 'CREATE DATABASE IF NOT EXISTS rls' || return 1
	$ENGINE exec -i "$NAME" clickhouse-client --password "$PASSWORD" -d rls --multiquery <"$SEED/clickhouse.sql" || return 1
	RLS_DSN="clickhouse://default:$PASSWORD@127.0.0.1:59000/rls"
}

passed=() failed=() skipped=()
targets=("$@")
[ ${#targets[@]} -eq 0 ] && targets=(postgres mysql sqlserver clickhouse duckdb sqlite)

for db in "${targets[@]}"; do
	say "$db"
	if [ "$db" != sqlite ] && [ "$db" != duckdb ]; then
		if [ -z "$ENGINE" ]; then
			note "skipped: needs podman or docker"; skipped+=("$db"); continue
		fi
		cleanup
		if ! "up_$db"; then
			note "could not start $db and load its seed"; failed+=("$db"); continue
		fi
		note "seeded from $SEED/$db.sql"
	fi
	if RLS_DRIVER="$db" RLS_DSN="${RLS_DSN:-}" scripts/rls-sample.sh --check; then
		passed+=("$db")
	else
		failed+=("$db")
	fi
	cleanup
	unset RLS_DSN
done

say "summary"
note "passed:  ${passed[*]:-none}"
[ ${#skipped[@]} -gt 0 ] && note "skipped: ${skipped[*]}"
[ ${#failed[@]} -gt 0 ] && { note "failed:  ${failed[*]}"; exit 1; }
exit 0
