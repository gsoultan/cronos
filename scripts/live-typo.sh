#!/usr/bin/env bash
#
# One editor's typo took the whole deployment down.
#
# A schedule's timezone was checked for being non-empty and never for existing.
# So "Europe/Berln" published with a 200 and the running instance carried on
# perfectly well — a schedule is parsed when the process starts, not when it is
# stored. Then the next restart found a schedule that would not arm and refused
# to start at all.
#
# That is an outage for every project in the deployment, triggered by anybody
# who can edit, landing days later on a deploy that looks like it broke
# something. And with the API down, the only way to remove the definition was a
# prompt on the database — the shape of every unrecoverable failure, where
# fixing the broken thing needs the broken thing.
#
# Both halves are checked here, because either alone is not enough:
#
#   1. the typo is refused where the person who typed it can still see it
#   2. a store that already holds one still starts, still serves, and can be
#      repaired through the API
#
#   ./scripts/live-typo.sh
#
# Needs go. Leaves nothing behind.
set -euo pipefail
cd "$(dirname "$0")/.."

PORT=8821; API="http://localhost:$PORT"
work=$(mktemp -d)
cleanup() {
	[ -n "${srv:-}" ] && { kill -9 "$srv" 2>/dev/null || true; }
	rm -rf "$work" || true
	return 0
}
trap cleanup EXIT
ok(){ printf '  \033[32mok\033[0m %s\n' "$*"; }
die(){ printf '  \033[31mFAILED\033[0m %s\n' "$*" >&2; [ -f "$work/log" ] && tail -8 "$work/log" >&2; exit 1; }
say(){ printf '\n\033[1m%s\033[0m\n' "$*"; }

curl -s -o /dev/null --max-time 1 "$API/" 2>/dev/null && die "something is already listening on $PORT"

export CRONOS_SIGNING_KEY=0123456789abcdef0123456789abcdef
go build -o bin/cronosd ./cmd/cronosd
go build -o bin/cronos-token ./cmd/cronos-token

mkdir -p "$work/defs"
cp demo/definitions/*.yaml "$work/defs/"

start() {
	env CRONOS_ADDR=":$PORT" CRONOS_DEFINITIONS="$work/defs" \
		CRONOS_STORE_DRIVER=sqlite CRONOS_STORE_DSN="file:$work/c.db" \
		CRONOS_SIGNING_KEY=0123456789abcdef0123456789abcdef \
		CRONOS_SECRETS_KEY=fedcba9876543210fedcba9876543210 \
		CRONOS_SEED=demo/seed.sql CRONOS_ORG=acme CRONOS_PROJECT=finance \
		CRONOS_SCHEDULER=1 "$@" \
		./bin/cronosd >>"$work/log" 2>&1 &
	srv=$!
	local i
	for i in $(seq 1 80); do curl -sf "$API/v1/health" >/dev/null 2>&1 && return 0; sleep 0.25; done
	return 1
}
stop() { kill "${srv:-}" 2>/dev/null || true; wait "${srv:-}" 2>/dev/null || true; srv=""; sleep 1; }
code() { curl -s -o /dev/null -w '%{http_code}' --max-time 10 "$@"; }

start || { tail -5 "$work/log"; die "no server"; }
TOK=$(./bin/cronos-token -audience portal -role editor -org acme -project finance -subject sam)
ADMIN=$(./bin/cronos-token -audience portal -role admin -org acme -project finance -subject ada)

# -- 1. The door ---------------------------------------------------------------

say "Publishing a misspelled timezone"
sed -e 's|timezone: Europe/Berlin|timezone: Europe/Berln|' \
	-e 's|name: monthly-statements|name: typo-schedule|' \
	demo/definitions/monthly-statements.yaml >"$work/typo.yaml"

got=$(code -X POST -H "Authorization: Bearer $TOK" -H 'content-type: application/yaml' \
	--data-binary @"$work/typo.yaml" "$API/v1/definitions")
[ "$got" = 422 ] ||
	die "a schedule with timezone Europe/Berln published with $got — the next restart would not come back"
ok "is refused ($got), where the person who typed it can still see it"

said=$(curl -s -X POST -H "Authorization: Bearer $TOK" -H 'content-type: application/yaml' \
	--data-binary @"$work/typo.yaml" "$API/v1/definitions")
case "$said" in
*Europe/Berln*timezone* | *timezone*Europe/Berln*) ok "and told what was wrong with it" ;;
*) die "refused without naming the timezone: $(printf %s "$said" | head -c 120)" ;;
esac

# The same hole, in the other field a schedule needs to arm. definition.Validate
# counts five fields, because the core is standard library only; the parser that
# has to arm it is stricter, and every expression they disagreed about published
# with a 200 and never fired. "0 25 1 * *" is five fields and hour twenty-five.
for expr in "0 25 1 * *" "0 6 32 * *" "0 6 1 13 *" "* * * * 8" "0 6 1 * MOO"; do
	sed -e "s|cron: .*|cron: \"$expr\"|" -e 's|name: monthly-statements|name: cron-typo|' \
		demo/definitions/monthly-statements.yaml >"$work/cron.yaml"
	got=$(code -X POST -H "Authorization: Bearer $TOK" -H 'content-type: application/yaml' \
		--data-binary @"$work/cron.yaml" "$API/v1/definitions")
	[ "$got" = 422 ] ||
		die "a schedule with cron \"$expr\" published with $got, and it will never fire"
done
ok "and so is every cron expression the scheduler cannot parse"

# A real one still publishes, so the check is a check and not a wall.
sed -e 's|timezone: Europe/Berlin|timezone: Asia/Jakarta|' \
	-e 's|name: monthly-statements|name: jakarta-schedule|' \
	demo/definitions/monthly-statements.yaml >"$work/ok.yaml"
[ "$(code -X POST -H "Authorization: Bearer $TOK" -H 'content-type: application/yaml' \
	--data-binary @"$work/ok.yaml" "$API/v1/definitions")" = 200 ] ||
	die "a schedule in Asia/Jakarta was refused too"
ok "and a real timezone still publishes"

# -- 2. The net ----------------------------------------------------------------
#
# What is already stored: published by a build before the check existed, or
# restored from an older backup. The deployment has to come back from it, or
# the only repair is a prompt on the database.

say "A store that already holds one"
stop
# One of them, not all: the story is one editor's typo sitting among
# definitions that are fine, and the point is that the fine ones still serve.
python3 - "$work/c.db" <<'BREAK'
import sqlite3, sys
db = sqlite3.connect(sys.argv[1])
db.text_factory = bytes
patched = 0
rows = db.execute(
    "SELECT rowid, body FROM cronos_definitions WHERE kind='Schedule' AND name='jakarta-schedule'"
).fetchall()
for rid, body in rows:
    broken = body.replace(b"Asia/Jakarta", b"Europe/Berln")
    if broken != body:
        db.execute("UPDATE cronos_definitions SET body=? WHERE rowid=?", (broken, rid))
        patched += 1
db.commit()
raise SystemExit(0 if patched else "no schedule to break")
BREAK
ok "broke one stored schedule's timezone, the way an older build would have left it"

start || die "the deployment did not come back — one stored definition took every project off the air"
ok "it starts"

[ "$(code -H "Authorization: Bearer $ADMIN" "$API/v1/catalog")" = 200 ] || die "the catalogue does not answer"
figure=$(curl -s --max-time 15 -X POST -H "Authorization: Bearer $ADMIN" \
	-H 'content-type: application/json' -d '{}' "$API/v1/reports/billing-summary" |
	python3 -c 'import json,sys
d = json.load(sys.stdin)
print(d["blocks"][0]["value"] if "blocks" in d else "refused")')
[ "$figure" != refused ] || die "reports do not render, and none of them mention a timezone"
ok "and reports still render, reading $figure — a schedule is not a report"

# Loud, which is the whole risk of not refusing. A definition that silently
# disappeared is the failure this is not allowed to become.
grep -q "definition refused" "$work/log" ||
	die "nothing in the log says a definition was dropped"
ok "the log says which definitions it would not serve"

refused=$(curl -s "$API/v1/metrics" | awk '/^cronos_definitions_refused /{print $2}')
[ "$refused" = 1 ] ||
	die "cronos_definitions_refused is $refused, and exactly one definition was broken"
ok "and cronos_definitions_refused is $refused, which is alertable"

# The rest are still being served, which is the whole trade this makes.
kept=$(curl -s -H "Authorization: Bearer $ADMIN" "$API/v1/definitions" |
	python3 -c 'import json,sys; print(len(json.load(sys.stdin)["definitions"]))')
[ "$kept" -ge 9 ] || die "only $kept definitions survived one bad schedule"
ok "and the other $kept definitions are being served"

# -- 2b. And a datasource this build cannot open ------------------------------
#
# The same shape one definition kind over, and the one that was still open after
# the schedule work: `driver: mysql` was accepted by validation long before any
# MySQL driver was registered, so an editor could publish one, get a 200, and
# take the deployment down at its next start.

say "A datasource this build cannot open"
cat >"$work/lake.yaml" <<'YAML'
apiVersion: cronos.dev/v1
kind: DataSource
metadata:
  name: lake
spec:
  driver: duckdb
  dsn: "duckdb://reader:a-password-in-the-clear@lake.internal/warehouse"
YAML

# duckdb is a real driver behind a build tag, so an ordinary build cannot open
# one — which is exactly the situation: a definition naming something this
# binary has no import for.
[ "$(code -X POST -H "Authorization: Bearer $ADMIN" -H 'content-type: application/yaml' \
	--data-binary @"$work/lake.yaml" "$API/v1/definitions")" = 200 ] ||
	die "a duckdb datasource could not be published at all"

# Published, and not stored as it arrived: the username and password are
# sealed into the project's secrets and the definition names them.
grep -qa "a-password-in-the-clear" "$work/c.db" &&
	die "the store holds the datasource password in the clear"
ok "and the store holds the password sealed, not as it was written"

stop
start || die "the deployment did not come back — one datasource took every project off the air"
ok "it starts, with a source it cannot open stored"

figure=$(curl -s --max-time 15 -X POST -H "Authorization: Bearer $ADMIN" \
	-H 'content-type: application/json' -d '{}' "$API/v1/reports/billing-summary" |
	python3 -c 'import json,sys
d = json.load(sys.stdin)
print(d["blocks"][0]["value"] if "blocks" in d else "refused")')
[ "$figure" != refused ] || die "a report that does not read that source stopped working"
ok "and a report reading a different source still reads $figure"

unavailable=$(curl -s "$API/v1/metrics" | awk '/^cronos_datasources_unavailable /{print $2}')
[ "$unavailable" = 1 ] ||
	die "cronos_datasources_unavailable is $unavailable, and exactly one source cannot be opened"
ok "cronos_datasources_unavailable is $unavailable, which is alertable"

# The DSN is not in the log. It printed the definition's own text, which says
# ${secret:…} only when somebody used a secret reference — and an inline
# password is allowed, and is what a first deployment writes.
grep -q "a-password-in-the-clear" "$work/log" &&
	die "the startup log contains the datasource password"
ok "and the reason names the source and the driver, without the DSN"

# And readiness says so, which is the part that was missing.
#
# A source this build cannot open is not in the registry, so nothing probed it
# and /v1/ready answered healthy for a project holding a definition that fails
# every report reading it. Degraded rather than down, because the reports that
# do not read it still work — the same answer a warehouse being off gets.
#
# Retried, because the readiness answer is cached for a few seconds and this
# publish may have landed inside one somebody already asked for.
for _ in $(seq 1 12); do
	ready=$(curl -s "$API/v1/ready")
	case "$ready" in *lake*) break ;; esac
	sleep 1
done
case "$ready" in
*'"status":"degraded"'*) ;;
*) die "readiness is not degraded with a source that cannot be opened: $ready" ;;
esac
case "$ready" in
*lake*) ok "and /v1/ready is degraded, naming the source" ;;
*) die "readiness does not name the source that failed: $ready" ;;
esac
# Ready, not down: a deployment is still worth sending traffic to.
[ "$(code "$API/v1/ready")" = 200 ] ||
	die "one unopenable source took the instance out of the load balancer"
ok "and still answers 200, so it stays in rotation"

curl -s -o /dev/null -X DELETE -H "Authorization: Bearer $ADMIN" "$API/v1/definitions/DataSource/lake"

# Deleting it makes the deployment ready again, rather than leaving a reason
# nobody can clear without a restart.
for _ in $(seq 1 12); do
	ready=$(curl -s "$API/v1/ready")
	case "$ready" in *lake*) sleep 1 ;; *) break ;; esac
done
case "$ready" in
*lake*) die "a deleted source still holds readiness degraded: $ready" ;;
*) ok "and deleting it clears that, with no restart" ;;
esac

# -- 3. And it can be repaired -------------------------------------------------

say "Repairing it, through the API"
[ "$(code -X DELETE -H "Authorization: Bearer $ADMIN" \
	"$API/v1/definitions/Schedule/jakarta-schedule")" = 204 ] ||
	die "the bad definition cannot be deleted"
[ "$(code -X POST -H "Authorization: Bearer $ADMIN" -H 'content-type: application/yaml' \
	--data-binary @"$work/ok.yaml" "$API/v1/definitions")" = 200 ] ||
	die "the corrected definition cannot be published"
ok "the bad one is deleted and a corrected one published — no database prompt"

# And the delete took effect now, not at the next restart.
#
# It used to reach the store and stop there: the definition was gone from the
# database, gone from the boot after next, and still being served by the
# process somebody had just deleted it from. A report is the clearest case —
# it renders for anybody who asks — so this deletes one and asks.
[ "$(code -X POST -H "Authorization: Bearer $ADMIN" -H 'content-type: application/json' \
	-d '{}' "$API/v1/reports/billing-summary")" = 200 ] ||
	die "the fixture is wrong: billing-summary does not render"
[ "$(code -X DELETE -H "Authorization: Bearer $ADMIN" \
	"$API/v1/definitions/Report/billing-summary")" = 204 ] ||
	die "a report nothing points at cannot be deleted"
gone=$(code -X POST -H "Authorization: Bearer $ADMIN" -H 'content-type: application/json' \
	-d '{}' "$API/v1/reports/billing-summary")
[ "$gone" = 404 ] ||
	die "a deleted report still rendered ($gone) — the delete needs a restart to take effect"
ok "a deleted report stops rendering on the next request, not the next restart"

stop
start || die "it does not come back after the repair"
[ "$(curl -s "$API/v1/metrics" | awk '/^cronos_definitions_refused /{print $2}')" = 0 ] ||
	die "something is still refused after the repair"
ok "and the next restart refuses nothing"

printf '\n  \033[32ma typo is refused, and one already stored is survivable\033[0m\n\n'
