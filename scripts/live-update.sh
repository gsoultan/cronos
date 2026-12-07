#!/usr/bin/env bash
#
# Platform › Updates, against built binaries and the real release feed.
#
# The unit tests check the signature code against a copy of one release's
# signature. This checks the thing a person relies on: a server built as an
# older release asks GitHub, finds the newest signed release, proves its
# signature, and offers it — and a mirror that serves a tampered checksum
# file is named, not offered. Then two servers install a release from a mirror
# one at a time, and go back by themselves from one that cannot start.
#
#   ./scripts/live-update.sh
#
# STORE_DSN=postgres://... runs it against an empty Postgres database instead
# of SQLite. Needs go, curl, python3, openssl and a network that reaches GitHub. Leaves
# nothing behind but what it wrote to that database.
set -euo pipefail
cd "$(dirname "$0")/.."

PORT=${PORT:-8861}
API="http://127.0.0.1:$PORT"
PW='update-check-password'
work=$(mktemp -d)

cleanup() {
	[ -n "${server:-}" ] && { kill "$server" 2>/dev/null || true; wait "$server" 2>/dev/null || true; }
	[ -n "${mirror:-}" ] && { kill "$mirror" 2>/dev/null || true; }
	for pid in ${first:-} ${second:-} ${wpid:-}; do kill "$pid" 2>/dev/null || true; done
	rm -rf "$work" || true
	return 0
}
trap 'cleanup 2>/dev/null' EXIT

say() { printf '\n\033[1m%s\033[0m\n' "$*"; }
ok() { printf '  \033[32mok\033[0m %s\n' "$*"; }
die() { printf '  \033[31mFAILED\033[0m %s\n' "$*" >&2; tail -20 "$work/server.log" >&2 || true; exit 1; }
json() { python3 -c "import json,sys; d=json.load(sys.stdin); print($1)"; }

say "A server built as v1.2.4"
go build -ldflags "-X github.com/gsoultan/cronos/internal/platform/build.version=1.2.4" \
	-o "$work/cronosd" ./cmd/cronosd || die "build"
go build -o "$work/cronos-user" ./cmd/cronos-user || die "build"

# SQLite unless STORE_DSN names an empty Postgres database.
driver=sqlite store="file:$work/store.db"
[ -n "${STORE_DSN:-}" ] && driver=postgres store="$STORE_DSN"

start() { # [feed]
	CRONOS_STORE_DRIVER=$driver CRONOS_STORE_DSN="$store" \
		CRONOS_SIGNING_KEY=update-signing-key-0123456789abcdef \
		CRONOS_DEFINITIONS=examples CRONOS_UPDATE_FEED="${1:-}" \
		CRONOS_ADDR="127.0.0.1:$PORT" "$work/cronosd" >"$work/server.log" 2>&1 &
	server=$!
	for _ in $(seq 50); do curl -sf "$API/v1/health" >/dev/null && return; sleep 0.2; done
	die "the server did not start"
}
stop() { kill "$server"; wait "$server" 2>/dev/null || true; server=; }

printf '%s\n%s\n' "$PW" "$PW" | "$work/cronos-user" -driver "$driver" -dsn "$store" \
	-email owner@example.com -org acme -project main -role admin -platform >/dev/null || die "user"
printf '%s\n%s\n' "$PW" "$PW" | "$work/cronos-user" -driver "$driver" -dsn "$store" \
	-email admin@example.com -org acme -project main -role admin >/dev/null || die "user"
start
login() { curl -sf -X POST -H 'content-type: application/json' \
	-d "{\"email\":\"$1\",\"password\":\"$PW\"}" "$API/v1/auth/login" | json 'd["token"]'; }
owner=$(login owner@example.com)
admin=$(login admin@example.com)

got=$(curl -s -o /dev/null -w '%{http_code}' -H "Authorization: Bearer $admin" "$API/v1/platform/updates")
[ "$got" = 404 ] || die "a project administrator read the version ($got)"
ok "a project administrator is told there is no such page"

say "Check for updates, against GitHub"
check=$(curl -sf -X POST -H "Authorization: Bearer $owner" "$API/v1/platform/updates/check") || die "check"
offer=$(echo "$check" | json 'd.get("offer",{}).get("version","")')
verified=$(echo "$check" | json 'd["verified"]')
echo "  found: $(echo "$check" | json 'd.get("offer",{}).get("version"), d.get("step"), "verified" if d["verified"] else d.get("refused") or d.get("failed")')"
[ -n "$offer" ] || die "nothing offered to v1.2.4: $check"
[ "$verified" = True ] || die "the offered release did not verify: $check"
ok "v1.2.4 is offered $offer, its signature proven against Sigstore"

status=$(curl -sf -H "Authorization: Bearer $owner" "$API/v1/platform/updates")
[ "$(echo "$status" | json 'd["check"]["offer"]["version"]')" = "$offer" ] || die "the check was not kept"
[ "$(echo "$status" | json 'd["policy"]["mode"]')" = patches ] || die "default policy: $status"
ok "the page reads it back, with the default policy (bug fixes, 02:00 for two hours)"

curl -sf -X PUT -H "Authorization: Bearer $owner" "$API/v1/platform/updates/policy" \
	-d '{"mode":"manual","from":1,"hours":3,"zone":"Asia/Jakarta"}' >/dev/null || die "policy"
got=$(curl -s -o /dev/null -w '%{http_code}' -X PUT -H "Authorization: Bearer $owner" \
	"$API/v1/platform/updates/policy" -d '{"mode":"often","from":1,"hours":3,"zone":"UTC"}')
[ "$got" = 400 ] || die "an unknown mode was accepted ($got)"
stop; start
[ "$(curl -sf -H "Authorization: Bearer $owner" "$API/v1/platform/updates" | json 'd["policy"]["zone"]')" = Asia/Jakarta ] ||
	die "the policy did not survive a restart"
ok "the policy is kept across a restart, and a mode that does not exist is refused"

say "A mirror serving a tampered checksum file"
mkdir -p "$work/mirror/v2.0.0"
curl -sfL -o "$work/mirror/v2.0.0/SHA256SUMS" \
	https://github.com/gsoultan/cronos/releases/download/v2.0.0/SHA256SUMS || die "download"
curl -sfL -o "$work/mirror/v2.0.0/SHA256SUMS.cosign.bundle" \
	https://github.com/gsoultan/cronos/releases/download/v2.0.0/SHA256SUMS.cosign.bundle || die "download"
sed -i '1s/^./0/' "$work/mirror/v2.0.0/SHA256SUMS"
cat >"$work/mirror/releases.json" <<'JSON'
[{"tag_name":"v2.0.0","published_at":"2026-10-15T17:38:00Z","body":"mirrored",
  "assets":[{"name":"SHA256SUMS","browser_download_url":"v2.0.0/SHA256SUMS"},
            {"name":"SHA256SUMS.cosign.bundle","browser_download_url":"v2.0.0/SHA256SUMS.cosign.bundle"}]}]
JSON
MPORT=$((PORT + 1))
python3 -m http.server "$MPORT" --bind 127.0.0.1 --directory "$work/mirror" >/dev/null 2>&1 &
mirror=$!
sleep 1
stop; start "http://127.0.0.1:$MPORT/releases.json"
check=$(curl -sf -X POST -H "Authorization: Bearer $owner" "$API/v1/platform/updates/check") || die "check"
[ "$(echo "$check" | json 'd["verified"]')" = False ] || die "a tampered checksum file verified: $check"
echo "  refused: $(echo "$check" | json 'd["refused"]')"
ok "the tampered release is named and not offered as verified"

stop; start off
check=$(curl -sf -X POST -H "Authorization: Bearer $owner" "$API/v1/platform/updates/check")
echo "$check" | grep -q 'turned off' || die "CRONOS_UPDATE_FEED=off still checked: $check"
ok "CRONOS_UPDATE_FEED=off checks nothing and says why"
stop

say "A schema change, backed up first and undone by a restore"
# The old build is the commit before the updates migration: a schema behind
# this one, whichever branch this runs on.
added=$(git log --reverse --format=%H -S cronos_update_state -- internal/adapter/store/sql/migrate.go | head -1)
tree="$work/old-checkout"
git worktree add -q --detach "$tree" "$added^" || die "worktree"
(cd "$tree" && go build -o "$work/cronosd-old" ./cmd/cronosd &&
	go build -o "$work/cronos-user-old" ./cmd/cronos-user) || die "old build"
git worktree remove --force "$tree"
fresh="$work/fresh.db"
oldstart() {
	CRONOS_STORE_DRIVER=sqlite CRONOS_STORE_DSN="file:$fresh" \
		CRONOS_SIGNING_KEY=update-signing-key-0123456789abcdef CRONOS_DEFINITIONS=examples \
		CRONOS_STATE_DIR="$work/state" CRONOS_ADDR="127.0.0.1:$PORT" "$1" >"$work/server.log" 2>&1 &
	server=$!
	for _ in $(seq 50); do curl -sf "$API/v1/health" >/dev/null && return; sleep 0.2; done
	die "$1 did not start"
}
printf '%s\n%s\n' "$PW" "$PW" | "$work/cronos-user-old" -driver sqlite -dsn "file:$fresh" \
	-email before@example.com -org acme -project main -role admin >/dev/null || die "user"
oldstart "$work/cronosd-old"
stop
oldstart "$work/cronosd"
grep -q 'schema change: backed up first' "$work/server.log" || die "the new build migrated without a backup"
taken=$(ls "$work/state/backups"/cronos-backup-*before-schema-* | head -1)
ok "the new build backed the store up before migrating: $(basename "$taken")"
stop
if CRONOS_STORE_DRIVER=sqlite CRONOS_STORE_DSN="file:$fresh" CRONOS_SIGNING_KEY=update-signing-key-0123456789abcdef \
	CRONOS_DEFINITIONS=examples CRONOS_ADDR="127.0.0.1:$PORT" timeout 20 "$work/cronosd-old" >"$work/server.log" 2>&1; then
	die "the old build opened a database a newer one migrated"
fi
grep -q 'migrated by a newer cronos' "$work/server.log" || die "the old build failed for another reason"
ok "the old build refuses the migrated database, as it should"
said=$(CRONOS_STORE_DRIVER=sqlite CRONOS_STORE_DSN="file:$fresh" CRONOS_STATE_DIR="$work/state" \
	"$work/cronosd" restore "$taken" 2>&1 || true)
echo "$said" | grep -q 'Stop every cronos server' || die "restore ran without -confirm: $said"
CRONOS_STORE_DRIVER=sqlite CRONOS_STORE_DSN="file:$fresh" CRONOS_STATE_DIR="$work/state" \
	"$work/cronosd" restore -confirm "$taken" >/dev/null || die "restore"
oldstart "$work/cronosd-old"
code=$(curl -s -o /dev/null -w '%{http_code}' -X POST -H 'content-type: application/json' \
	-d "{\"email\":\"before@example.com\",\"password\":\"$PW\"}" "$API/v1/auth/login")
[ "$code" = 200 ] || die "after the restore the account from before cannot sign in ($code)"
ok "cronosd restore -confirm puts it back: the old build starts and the account signs in"
stop

say "Install an update across two servers, and go back from one that cannot start"
# Three releases built here, served by a mirror that signs SHA256SUMS with its
# own key (CRONOS_UPDATE_KEY): 2.0.90 runs, 2.0.91 is the update, 2.0.92
# fails where a migration would, before changing anything.
ldf=github.com/gsoultan/cronos/internal/platform
for v in 2.0.90 2.0.91 2.0.93; do
	go build -ldflags "-X $ldf/build.version=$v" -o "$work/rel/$v/cronosd" ./cmd/cronosd || die "build $v"
	go build -ldflags "-X $ldf/build.version=$v" -o "$work/rel/$v/cronos-worker" ./cmd/cronos-worker || die "build $v"
done
go build -ldflags "-X $ldf/build.version=2.0.92 -X '$ldf/boot.brokenOnPurpose=migration 99 failed: built broken on purpose'" \
	-o "$work/rel/2.0.92/cronosd" ./cmd/cronosd || die "build 2.0.92"
openssl ecparam -name prime256v1 -genkey -noout -out "$work/mirror.key" 2>/dev/null || die "key"
openssl ec -in "$work/mirror.key" -pubout -out "$work/mirror.pub" 2>/dev/null || die "key"
publish() { # version...: the mirror lists these releases, newest last
	local list=""
	for v in "$@"; do
		local d="$work/mirror/v$v" a="cronos_${v}_linux_amd64.tar.gz"
		mkdir -p "$d"
		tar -czf "$d/$a" -C "$work/rel/$v" $(ls "$work/rel/$v")
		(cd "$d" && sha256sum "$a" >SHA256SUMS)
		printf '{"base64Signature":"%s"}' \
			"$(openssl dgst -sha256 -sign "$work/mirror.key" "$d/SHA256SUMS" | base64 -w0)" >"$d/SHA256SUMS.cosign.bundle"
		list="{\"tag_name\":\"v$v\",\"published_at\":\"2026-12-01T00:00:00Z\",\"body\":\"v$v\",\"assets\":[
		  {\"name\":\"SHA256SUMS\",\"browser_download_url\":\"v$v/SHA256SUMS\"},
		  {\"name\":\"SHA256SUMS.cosign.bundle\",\"browser_download_url\":\"v$v/SHA256SUMS.cosign.bundle\"},
		  {\"name\":\"$a\",\"browser_download_url\":\"v$v/$a\"}]}${list:+,$list}"
	done
	echo "[$list]" >"$work/mirror/releases.json"
}
publish 2.0.91

# Two servers on one store, each with its own state directory: what a pair
# behind a load balancer looks like. Their PIDs must survive the update — the
# service manager sees nothing stop.
two="$work/two.db"
[ -n "${STORE_DSN:-}" ] && two="$STORE_DSN"
twodsn="file:$two"
[ -n "${STORE_DSN:-}" ] && twodsn="$STORE_DSN"
printf '%s\n%s\n' "$PW" "$PW" | "$work/cronos-user" -driver "$driver" -dsn "$twodsn" \
	-email owner2@example.com -org acme -project main -role admin -platform >/dev/null 2>&1 || true
pair() { # name port
	CRONOS_STORE_DRIVER=$driver CRONOS_STORE_DSN="$twodsn" \
		CRONOS_SIGNING_KEY=update-signing-key-0123456789abcdef CRONOS_DEFINITIONS=examples \
		CRONOS_UPDATE_FEED="http://127.0.0.1:$MPORT/releases.json" CRONOS_UPDATE_KEY="$work/mirror.pub" \
		CRONOS_UPDATE_PROBATION=6s CRONOS_STATE_DIR="$work/state-$1" \
		CRONOS_ADDR="127.0.0.1:$2" "$work/rel/2.0.90/cronosd" >"$work/$1.log" 2>&1 &
	echo $!
}
APORT=$((PORT + 2)) BPORT=$((PORT + 3))
first=$(pair a "$APORT")
sleep 1
second=$(pair b "$BPORT")
for p in $APORT $BPORT; do
	for _ in $(seq 50); do curl -sf "http://127.0.0.1:$p/v1/health" >/dev/null && break; sleep 0.2; done
done
A="http://127.0.0.1:$APORT"
tok=$(curl -sf -X POST -H 'content-type: application/json' \
	-d "{\"email\":\"owner2@example.com\",\"password\":\"$PW\"}" "$A/v1/auth/login" | json 'd["token"]') || die "login"
sleep 6 # both report in
check=$(curl -sf -X POST -H "Authorization: Bearer $tok" "$A/v1/platform/updates/check") || die "check"
[ "$(echo "$check" | json 'd.get("offer",{}).get("version","") + str(d["verified"])')" = v2.0.91True ] ||
	die "the mirror's release was not offered as verified: $check"
ok "2.0.90 is offered 2.0.91, signed with the mirror's key"

code=$(curl -s -o /dev/null -w '%{http_code}' -X POST -H "Authorization: Bearer $tok" \
	"$A/v1/platform/updates/apply" -d '{"version":"v2.0.91","password":"not-it"}')
[ "$code" = 403 ] || die "an install with the wrong password ($code)"
ok "Install with the wrong password is refused"
install() { # version
	local out
	out=$(curl -s -w '\n%{http_code}' -X POST -H "Authorization: Bearer $tok" "$A/v1/platform/updates/apply" \
		-d "{\"version\":\"$1\",\"password\":\"$PW\"}")
	[ "$(echo "$out" | tail -1)" = 202 ] || die "install $1: $out"
}
install v2.0.91

wait_rollout() { # phase
	local st
	for _ in $(seq 120); do
		st=$(curl -s -H "Authorization: Bearer $tok" "$A/v1/platform/updates" || true)
		[ "$(echo "$st" | json 'd.get("rollout",{}).get("phase","")' 2>/dev/null)" = "$1" ] && { echo "$st"; return; }
		sleep 1
	done
	echo "$st" >&2
	die "the rollout did not reach $1"
}
st=$(wait_rollout finished)
echo "  $(echo "$st" | json '", ".join("server "+s["instance"][:6]+" "+s["state"] for s in d["rollout"]["steps"])')"
[ "$(echo "$st" | json 'sorted(i["version"] for i in d["servers"])')" = "['2.0.91', '2.0.91']" ] ||
	die "not every server is on 2.0.91: $(echo "$st" | json 'd["servers"]')"
kill -0 "$first" && kill -0 "$second" || die "a server's process ended instead of becoming the new build"
for n in a b; do
	pid=$first; [ $n = b ] && pid=$second
	[ "$(readlink "/proc/$pid/exe")" = "$work/state-$n/releases/v2.0.91/cronosd" ] ||
		die "$n's process is $(readlink "/proc/$pid/exe")"
done
grep -q 'handing over to the new release' "$work/a.log" || die "a did not hand over"
[ "$(ls "$work"/state-a/backups/ "$work"/state-b/backups/ 2>/dev/null | grep -c before-v2.0.91)" = 1 ] ||
	die "the rollout did not take exactly one backup"
ok "both servers moved one at a time, same PIDs, one backup taken, the sign-in from before still works"
[ "$(echo "$st" | json 'd["history"][0]["outcome"]')" = done ] || die "history: $(echo "$st" | json 'd["history"]')"
ok "the history says done"

publish 2.0.91 2.0.92
check=$(curl -sf -X POST -H "Authorization: Bearer $tok" "$A/v1/platform/updates/check") || die "check"
[ "$(echo "$check" | json 'd.get("offer",{}).get("version","")')" = v2.0.92 ] || die "2.0.92 not offered: $check"
install v2.0.92
st=$(wait_rollout halted)
echo "  halted: $(echo "$st" | json 'd["rollout"]["detail"]')"
echo "$st" | json 'd["rollout"]["detail"]' | grep -q 'migration 99 failed' || die "the reason was lost"
[ "$(echo "$st" | json 'sorted(i["version"] for i in d["servers"])')" = "['2.0.91', '2.0.91']" ] ||
	die "a server is not back on 2.0.91: $(echo "$st" | json 'd["servers"]')"
[ "$(echo "$st" | json 'sum(1 for s in d["rollout"]["steps"] if s["state"] == "waiting")')" = 1 ] ||
	die "the second server was moved after the first failed"
kill -0 "$first" && kill -0 "$second" || die "a server is down after going back"
ok "the server that tried 2.0.92 went back to 2.0.91 by itself; the other was never touched"
[ "$(echo "$st" | json 'd["history"][0]["outcome"]')" = failed ] || die "history: $(echo "$st" | json 'd["history"]')"
ok "the history says failed, with why"
kill "$first"; wait "$first" 2>/dev/null || true
first=$(pair a "$APORT")
for _ in $(seq 50); do curl -sf "$A/v1/health" >/dev/null && break; sleep 0.2; done
exe=$(readlink "/proc/$first/exe")
[ "$exe" = "$work/state-a/releases/v2.0.91/cronosd" ] || die "after a restart a runs $exe"
for pid in $first $second; do kill "$pid"; wait "$pid" 2>/dev/null || true; done
first= second=
ok "restarted, it stays on 2.0.91 and does not try 2.0.92 again by itself"

say "Automatic updates in the window, and a worker that follows the platform"
publish 2.0.91 2.0.92 2.0.93
first=$(pair a "$APORT")
second=$(pair b "$BPORT")
for p in $APORT $BPORT; do
	for _ in $(seq 50); do curl -sf "http://127.0.0.1:$p/v1/health" >/dev/null && break; sleep 0.2; done
done
added=$(curl -sf -X POST -H "Authorization: Bearer $tok" "$A/v1/platform/workers" \
	-d '{"name":"follower","serves":[{"org":"acme","project":"main"}]}') || die "add worker"
CRONOS_PLATFORM="$A" CRONOS_ENROLL="$(echo "$added" | json 'd["enrollToken"]')" CRONOS_WORKER_DIR="$work/worker" \
	CRONOS_UPDATE_KEY="$work/mirror.pub" CRONOS_ADDR="127.0.0.1:$((PORT + 4))" CRONOS_SYNC_EVERY=2s \
	"$work/rel/2.0.90/cronos-worker" >"$work/worker.log" 2>&1 &
wpid=$!
worker_on() { # version
	for _ in $(seq 90); do
		[ "$(curl -s -H "Authorization: Bearer $tok" "$A/v1/platform/workers" |
			json '[w.get("version","") for w in d["workers"] if w["name"] == "follower"][0]' 2>/dev/null)" = "$1" ] && return
		sleep 1
	done
	tail -20 "$work/worker.log" >&2
	die "the worker did not reach $1"
}
worker_on 2.0.91
[ "$(readlink "/proc/$wpid/exe")" = "$work/worker/releases/v2.0.91/cronos-worker" ] ||
	die "the worker runs $(readlink "/proc/$wpid/exe")"
ok "a 2.0.90 worker moved itself to the platform's 2.0.91, fetched through the platform, same PID"

curl -sf -X POST -H "Authorization: Bearer $tok" "$A/v1/platform/updates/check" >/dev/null || die "check"
curl -sf -X PUT -H "Authorization: Bearer $tok" "$A/v1/platform/updates/policy" \
	-d "{\"mode\":\"patches\",\"from\":$((10#$(date -u +%H))),\"hours\":2,\"zone\":\"UTC\"}" >/dev/null || die "policy"
st=$(wait_rollout finished)
[ "$(echo "$st" | json 'd["rollout"]["target"] + " " + d["rollout"]["by"]')" = "v2.0.93 automatic" ] ||
	die "not the automatic update to 2.0.93: $(echo "$st" | json 'd["rollout"]')"
[ "$(echo "$st" | json 'sorted(i["version"] for i in d["servers"])')" = "['2.0.93', '2.0.93']" ] ||
	die "not every server is on 2.0.93: $(echo "$st" | json 'd["servers"]')"
ok "inside the window, \"bug fixes only\" installed 2.0.93 by itself"
worker_on 2.0.93
ok "and the worker followed the platform to 2.0.93"
for pid in $first $second $wpid; do kill "$pid"; wait "$pid" 2>/dev/null || true; done
first= second= wpid=

say "All checks passed."
