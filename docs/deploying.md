# Deploying cronos

One process serves one project. `CRONOS_ORG` and `CRONOS_PROJECT` pin it, and
every token it accepts is checked against them. The definition store is
multi-tenant — every statement is scoped by organization and project taken from
the caller's identity — but the process is not, so a deployment serving several
projects runs several processes against one database. That is a deliberate
shape: the blast radius of a bad definition, a runaway query or a leaked
signing key is one customer's project.

## The image

```bash
make image                     # builds, and proves the typesetter is in it
docker build -t cronos:1.0 --build-arg CRONOS_VERSION="$(git describe --tags --always --dirty)" .
```

**Pass `CRONOS_VERSION`.** `go build` stamps the commit into a binary by itself,
but only when `.git` is present, and `.dockerignore` excludes it on purpose — it
is a large directory that invalidates a layer on every commit. Without the build
arg the image answers `unknown`, which is the one answer nobody wants from the
copy of cronos running in somebody else's cluster. CI passes it and then refuses
an `unknown` in the result, because an image that cannot say what it is still
builds and still serves.

The image needs no writable filesystem to start and serve, which the CI job
checks by running it `--read-only`. Paginated output is the exception: the
typesetter works in a directory under `/tmp`, so a read-only container wants
`--tmpfs /tmp` beside it — the same thing `PrivateTmp=true` does for the systemd
unit under A host install.

`cronosd -version` prints it, the startup log carries it as `build=`, and
`cronos_build_info{version="…"}` is a constant labelled with it — so "how much of
the fleet is on the new one" is a query, which during a rolling deploy is the
question.

Three stages: the portal's static files, the server binaries, and `typst`.
That last one is the only thing an image can be missing without saying so —
every path except paginated output works without it, so a PDF schedule fails
at six in the morning on the first of the month and nowhere earlier. Both
`make image` and CI run `typst --version` inside the result for exactly that
reason.

The image is CGO-free and runs as an unprivileged user. A deployment that
federates across databases needs `-tags duckdb`, which needs cgo, and builds
its own image from a base with the runtime.

Federation is one query across two engines — a customer list from the CRM's
Postgres joined to invoices somewhere else, with no ETL between them. Every
source is attached `READ_ONLY`, and that is checked against DuckDB rather than
against the string cronos generates: a delete through a mounted Postgres is
refused and the row is still there afterwards. cronos reads other people's
production databases, so a federation that can write to one is a different
product with a different risk. DuckDB downloads its `postgres` and `sqlite`
extensions on first use, which is why the CI job for it has a network and the
rest of the suite does not.

`TZ` is set and `tzdata` is installed, because "the first of the month at six"
is a local claim. A container with no zoneinfo resolves every timezone to UTC,
which is a statement dated an hour early in the wrong month.

Being a local claim, it meets the two days a year a clock is not a clock. When
the clocks go back, the hour happens twice — a schedule whose time falls inside
it used to fire in both, so everybody on the list was sent a second copy an
hour after the first. It now fires once, the same rule Vixie cron has had for
decades, while a schedule on a cadence still fires at every occurrence, because
a 25-hour day has 25 hours in it. When the clocks go forward, the missing hour
takes any firing inside it: that run is a day late, and the run that follows
covers both days and is labelled with both dates rather than pretending to be
one. Pick a time outside 01:00–03:00 local and neither applies to you.

## A host install

The other channel. A deployment that already has systemd, a package mirror and a
backup story wants binaries rather than a runtime to adopt, and `make dist`
produces them — see Cutting a release for what is in each archive and why there
are two.

**A package, where the host has a package manager.** It installs the binaries,
a systemd unit that is already correct, and an environment file the next
upgrade will not overwrite.

```bash
# .deb, .rpm and .apk, for amd64 and arm64.
sudo dpkg -i cronos_1.1.0_linux_amd64.deb      # or: rpm -i / apk add --allow-untrusted
sudo systemctl enable --now cronos

# It starts unconfigured and serves one page. The token proves you are on this
# machine — see First run, below.
sudo cat /var/lib/cronos/setup-token
```

Then open `http://<host>:8787/setup`, paste the token, and set the
administrator. cronos writes its configuration and restarts into it.

The package creates a `cronos` system account with no login, owns
`/var/lib/cronos` to it, and installs `/etc/cronos/env` as a config file at
`0640` — so an upgrade replaces the binary and leaves your signing key alone.
`typst` is a recommendation rather than a dependency: every path except
paginated output works without it, so a package that refused to install without
it would be wrong more often than right.

**An archive, where it does not.**

```bash
sha256sum --ignore-missing -c SHA256SUMS   # the archive, before it is opened
tar xzf cronos_1.1.0_linux_amd64.tar.gz
install -m 0755 cronos_1.1.0_linux_amd64/cronos* /usr/local/bin/
cronosd -version
```

Check the signature first — see **Verifying a download**. A `SHA256SUMS`
published beside the archives it describes is checked by an attacker who can
replace one and can therefore replace both; the signature is what makes the
checksums worth reading.

The binaries are `CGO_ENABLED=0`, so they do not depend on the host's libc
version and a release built anywhere runs here. They carry their own copy of the
timezone database (`time/tzdata`), so "the first of the month at six" resolves
without `tzdata` installed — though Go reads the system database first where
there is one, which is what a host that updates for a DST law change should do.
Federation is absent for the same reason it is absent from the image: DuckDB
needs cgo, so it is a build tag and a deployment that federates builds its own.

**Install `typst` as well, and prove it.** It is not in the archive — a host
install takes it from [the typesetter's own
releases](https://github.com/typst/typst/releases), the way it takes any other
system dependency — and it is the one thing whose absence says nothing. Nothing
outside the renderer looks for it: readiness does not, startup does not, and
every path except paginated output works without it. So a missing `typst` is a
PDF schedule failing at six in the morning on the first of the month and nowhere
earlier, which is exactly the failure `make image` and CI run `typst --version`
inside the container to prevent. Do the same here:

```bash
typst --version                            # before anything is scheduled, not after
```

**The portal is not in the archive either**, and `cronosd` does not serve it:
it is static files on their own origin in every real deployment, which is why
`CRONOS_PORTAL_URL` is a URL rather than a directory. Build it with `bun run
build` in `apps/portal` and serve `dist/` from whatever already serves static
files. The image bundles a copy only because a single-container demo has nowhere
else to put one.

A unit to start from — and the one the `.deb` and `.rpm` already install, from
`packaging/linux/cronos.service`. There is one of it rather than a copy here
and a copy in the package, because the two would drift and the one that drifts
is the one nobody runs. The environment goes in a file rather than the unit,
because `CRONOS_SIGNING_KEY` in a unit is a secret in a world-readable file:

```ini
[Unit]
Description=cronos
# Wants as well as After: After alone orders against a target nothing pulled in,
# so it is reached immediately and the unit starts before there is a route.
Wants=network-online.target
After=network-online.target

[Service]
User=cronos
EnvironmentFile=/etc/cronos/env
ExecStart=/usr/local/bin/cronosd
Restart=on-failure

ProtectSystem=strict
ProtectHome=true
PrivateTmp=true
NoNewPrivileges=true
# ProtectSystem=strict makes everything read-only, and cronosd writes in three
# places. Name the ones this deployment uses, or publishing fails at the point
# somebody saves a definition:
#
#   the definitions directory, on every publish, if CRONOS_DEFINITIONS is the
#   store rather than a bootstrap — a publish writes the file and a copy under
#   .versions/
#   the store file, if CRONOS_STORE_DSN is SQLite rather than Postgres
#   the output directory of any `via: file` delivery
#
# Renders need none of it: the typesetter works in its own directory under /tmp,
# which PrivateTmp already provides.
ReadWritePaths=/var/lib/cronos

[Install]
WantedBy=multi-user.target
```

The cleanest deployment needs no `ReadWritePaths` at all — a Postgres store, and
delivery by email or object storage, leaves nothing on local disk to write. That
is worth aiming at for a second reason: it is also the deployment that survives
losing the host, which Backing up is about.

`cronosd` listens on `:8787` unless `CRONOS_ADDR` says otherwise, and answers
`/v1/ready` — point the load balancer at that rather than at liveness, and see
Probes for the difference. What has to be in `/etc/cronos/env` is the next
section.

`cronos-import` is in the archive too, so an estate migrating off JasperReports
does not need a container to do it — see
[migrating-from-jasper.md](migrating-from-jasper.md).

## What has to be set

| Variable | Why |
|---|---|
| `CRONOS_SIGNING_KEY` | 32 bytes minimum. Every portal session is signed with it, and it is never given to a host application. Rotate it through `CRONOS_SIGNING_KEY_PREVIOUS` rather than replacing it outright — see Rotating the signing key. |
| `CRONOS_ORG`, `CRONOS_PROJECT` | The one project this process serves. |
| `CRONOS_STORE_DSN` | The definition store. Without it, definitions are files and there is no sign-in, no run history and no sharing. |
| `CRONOS_ORIGINS` | The host applications allowed to call the API, and to load the embed element from it. Never `*` — the API reads an Authorization header. |

And what should be:

| Variable | Why |
|---|---|
| `CRONOS_SECRETS_KEY` | 32 bytes minimum. Seals the secrets people store in the portal — a Mapbox token set on a map, the password typed into the datasource wizard. Without it the portal stores none, and says what to set. First-run setup generates one. Rotate it through `CRONOS_SECRETS_KEY_PREVIOUS` — see Rotating the secrets key. |
| `CRONOS_SECRETS_DIR` | A directory of files, one per secret. Preferred over the environment: an environment variable is visible in `/proc` to anything running as the same user and appears in a crash dump. |
| `CRONOS_HISTORY_RETENTION` | e.g. `2160h`. Unset keeps run history for ever. |
| `CRONOS_BEHIND_PROXY=1` | Required behind a terminating proxy, and only there — see Terminating TLS. It keys rate limits on `X-Forwarded-For` and makes the SSO state cookie `Secure`. Believing it without a proxy keys every limit by a value the caller chooses; omitting it behind one sends that cookie without `Secure`. |
| `CRONOS_SIGNING_KEY_PREVIOUS` | Comma-separated keys accepted but never minted with, for a rotation. Unset outside one. |
| `CRONOS_EMBED_KEY` | 32 bytes minimum, and not the signing key. The key a host application's backend signs embed tokens with — the only key a host is given. Without it embed tokens are signed with `CRONOS_SIGNING_KEY` and startup warns: a host holding that key can sign a portal session. First-run setup generates one. See The embed key. |
| `CRONOS_EMBED_KEY_PREVIOUS` | Comma-separated embed keys accepted but never minted with, for a rotation. Unset outside one. |
| `CRONOS_SECRETS_KEY_PREVIOUS` | Comma-separated keys that open stored secrets and seal none, for a rotation. Unset outside one. |
| `CRONOS_SHARED_SECRETS` | With `CRONOS_PROJECTS`: the deployment secrets every project may read, e.g. `mapbox-token`. No other deployment secret is readable by any project — see Secrets. |
| `CRONOS_AUDIT` | `log` by default, `off` to stop it. |
| `CRONOS_SMTP_HOST`, `CRONOS_SMTP_FROM` | A mail relay. Needed to deliver a schedule by email, and to invite anybody. |
| `CRONOS_SFTP_ADDR`, `CRONOS_SFTP_USER`, `CRONOS_SFTP_KNOWN_HOSTS` | An SFTP server to drop documents on, with `CRONOS_SFTP_PASSWORD` or `CRONOS_SFTP_KEY_FILE`, and optionally `CRONOS_SFTP_ROOT`. The known_hosts file is required. See Delivering by SFTP. |
| `CRONOS_WEBHOOK_SECRET`, `CRONOS_WEBHOOK_HOSTS` | A signing secret of 32 bytes or more and the comma-separated hosts documents may be posted to. Both, or startup refuses. See Delivering by webhook. |
| `CRONOS_UPDATE_FEED` | Where Platform › Updates looks for newer releases. GitHub's releases by default; a URL on your own network answering the same JSON for a mirror; `off` to never look. See Updating from the console. |
| `CRONOS_UPDATE_KEY` | For a mirror that re-signs releases: its cosign public key, as PEM or the path of a file holding it. Replaces the release workflow's signature rather than adding to it. |
| `CRONOS_UPDATE_PROBATION` | e.g. `30s`. How long a server must stay up on a new release before Install moves the next one; two minutes by default. |
| `CRONOS_AI_API_KEY` | Lets readers ask what a report means, answered by a language model. Off without it. With `CRONOS_AI_MODEL` (`claude-opus-5-5` by default) and optionally `CRONOS_AI_PROVIDER` and `CRONOS_AI_BASE_URL`. See [Explaining reports](explaining.md) for exactly what is sent. |
| `CRONOS_PORTAL_URL` | Where the portal is served, for links in email. Without it, invitations are not offered — there would be nothing to put in the link. |
| `CRONOS_SCHEDULER=1` | Arms schedules. Off by default. Safe to set on every replica — see Running several. |
| `CRONOS_SCHEDULER_TICK` | e.g. `10s`. How often armed schedules are checked; a minute by default, which is cron's own resolution. Lower it if "06:00" has to mean 06:00 rather than some time in the minute after. |
| `CRONOS_EXPLAIN_SLOW` | e.g. `2s`. How long a report's query takes before Cronos reads its plan from the database for the performance pages; `500ms` by default. Reading a plan never runs the query, and each statement is read at most every six hours. `off` sends no plan statements at all. Needs a database store. |
| `CRONOS_METRICS_ADDR` | e.g. `127.0.0.1:9090`. Serves the exposition there and nowhere else — see Probes. |
| `CRONOS_SECRET_MAPBOX_TOKEN` | A Mapbox **public** token (`pk.`), for maps drawn over `provider: mapbox`, for every project that has not set its own. See Map basemaps. |
| `CRONOS_GOOGLE_SHEETS_API` | Where `google-sheets` sources reach the Sheets API, for an egress proxy that fronts Google. Unset is Google's own, which is what almost every deployment wants. The service account's access token is sent there. |
| `CRONOS_SECRET_GOOGLE_MAPS_KEY` | A Google Maps Platform key with the Map Tiles API enabled, for maps drawn over `provider: google`, likewise. See Map basemaps. |
| `CRONOS_TILES_URL` | Your own map tile server, for maps drawn over `provider: self-hosted`: its raster tile template as cronosd reaches it, with `{style}`, `{z}`, `{x}`, `{y}` and `{r}`, e.g. `http://tiles:8080/styles/{style}/{z}/{x}/{y}{r}.png`. Unset, those maps are drawn without a basemap. See Your own map server. |
| `CRONOS_TILES_ATTRIBUTION` | The credit line your tiles require. `© OpenMapTiles © OpenStreetMap contributors` by default, which is what tiles built by `packaging/maps` need. |
| `CRONOS_TILES_MAX_ZOOM` | The deepest zoom your tile server renders; 18 by default. Readers cannot zoom past it. |

## The embed element

`cronosd` serves the element host applications embed, at
`/v1/embed/cronos-embed.js`. Plain HTML and any framework load it with one tag,
and `@cronos/react` loads it from the `endpoint` it is given:

```html
<script type="module" src="https://reports.example.com/v1/embed/cronos-embed.js"></script>
```

It is compiled into the binary, so the element a page runs is always the one
that matches this server's API. Every release archive and image carries it;
startup logs `embed-script=true`. A `go build` of your own carries it only after
`scripts/embed-bundle.sh` (which `make build` runs), and without it the route is
not mounted and the log says `embed-script=false`.

Two things the host has to allow, or the element never runs:

- its origin in `CRONOS_ORIGINS` — a module script is fetched in CORS mode, so
  the script goes through the same allow-list as the API;
- this server in its Content-Security-Policy, under `script-src` and
  `connect-src`.

The script carries no data and needs no token. It is revalidated on every page
load (an unchanged one is a 304), so an upgrade reaches every host page on its
next load, with no cache to wait out.

## The embed key

A host application's backend signs a token for each of its users, so it holds a
key. `CRONOS_EMBED_KEY` is that key, and it is deliberately not the signing
key: whoever holds a key chooses every claim it signs, and with one key for
both, a host's backend could sign `aud: portal` with a platform role and
administer the deployment it was given to embed one report from.

With a key of its own, an embed token is verified with the embed key and
nothing else, and the embed key is refused for a portal session. A host that
leaks it has leaked the reports its own users could already read. Startup logs
`embed-key=true`, and refuses to start if the two keys are the same, or if the
embed key is one the portal still accepts from a rotation.

cronos also refuses any token that lives longer than twenty-four hours or does
not say when it was issued, whoever signed it. A host-signed token has no id to
revoke it by, so its expiry is the only way it stops.

`cronos-token` signs an embed token with `CRONOS_EMBED_KEY` where it is set.
`integrations/token.ts` is the same thing for a host's backend, in thirty lines.

### Moving hosts off the signing key

A deployment from before this had one key, and every host has it. In order:

1. Generate a key and set `CRONOS_EMBED_KEY` to it, with
   `CRONOS_EMBED_KEY_PREVIOUS` set to the current signing key. Nothing breaks:
   tokens hosts sign with the old key still open reports.
2. Give each host the new embed key, and have it sign with that.
3. A day after the last host has changed, unset `CRONOS_EMBED_KEY_PREVIOUS`.
4. Rotate `CRONOS_SIGNING_KEY` — see Rotating the signing key. Until this step
   every host still holds a key the portal accepts, so the move is not finished
   before it. Where a host is not trusted with that for a day, replace the
   signing key outright instead of rotating it: everybody signs in again, and
   the old key is worth nothing from that moment.

## Secrets

A definition never holds a password. It holds `${secret:name}`, and the value is
looked up when a connection is opened or a map is drawn — first in what the
project stored, then in a file named `name` in `CRONOS_SECRETS_DIR`, then in
`CRONOS_SECRET_NAME` (upper-cased, dots and dashes as underscores).

**Stored in the project** is what the portal does: Project settings → Security, the
password field of the datasource wizard, and a map's "Set key". An editor sets a
value and nobody reads it back — there is no request, for anybody, that returns
one. Settings lists every name the project's definitions use, and says for each
whether the project stores it, the deployment supplies it, or nothing does: a
map with no basemap and a source that will not open are both a secret nobody
set, and that list is where they show. A pipeline sets them with the admin key:

```bash
curl -X PUT "$CRONOS/v1/secrets/warehouse_password" \
  -H "Authorization: Bearer $CRONOS_ADMIN_KEY" -d '{"value":"…"}'
```

A password inside a connection string that is a URL is named
`${secret:name|url}`, and the server percent-encodes it as it goes in: a space,
an `@` or a `/` in a password otherwise ends the URL's userinfo early and the
driver connects to an address nobody wrote. The value stored is the password
itself. The datasource wizard writes it that way for Postgres and SQL Server;
MySQL's connection string is not a URL and takes the password as it is.

A change takes effect at once. The datasources that read the secret are opened
again — a source that would not open for want of its password opens — and the
next render of a map uses the new key. Every other replica notices within thirty
seconds.

Values are sealed before they reach the database: AES-256-GCM under a key derived
from `CRONOS_SECRETS_KEY`, each bound to its organisation, project and name, so
a value copied into another project's row does not open there. A dump of the
database is ciphertext; see Backing up for what that makes of the key.

**A username or password written into a datasource is sealed too.** Publish
`postgres://report:hunter2@db/wh` — from a pipeline, the API or a typed
connection string — and the store keeps
`postgres://${secret:wh_user|url}:${secret:wh_password|url}@db/wh`, with
`report` and `hunter2` in the project's secrets under those names. The same holds
for MySQL's `user:password@tcp(…)`, Postgres `user=… password=…`, SQL Server's
`user id=…;password=…` and an object store's `credentials`. The rest of the
document is stored as written, comments included.

At startup every datasource the store still holds in the clear — written by an
earlier build, or adopted from a definitions directory — is sealed the same way,
and its earlier versions are rewritten with the references so no copy of the
password stays in its history. A version id then names the edit rather than
those exact bytes. The log says which sources it sealed, by name.

Without `CRONOS_SECRETS_KEY` and a database store there is nowhere sealed to put
one, so a datasource carrying a credential is refused at publish with a message
saying so, and any already stored is named at startup as an error. Write
`${secret:name}` in its place and set the value in the environment or the
secrets directory instead.

**With several projects** (`CRONOS_PROJECTS`) the environment and the secrets
directory are the deployment's, and no project reads them — except names listed
in `CRONOS_SHARED_SECRETS`, and files under `CRONOS_SECRETS_DIR/<org>/<project>/`,
which are that project's. Before this, any project could name any deployment
secret: an editor could publish a datasource whose DSN points at a host of their
own and names another customer's warehouse password, and the process would send
it there.

## Map basemaps

A provider's basemap is fetched by the reader's browser, straight from the
provider — not proxied through cronos. (Your own map server is the exception;
see below.) Google's terms forbid caching or rehosting its
tiles, and a tile proxy is a bandwidth bill and a latency hop on every pan. So
the key a provider needs is in every tile request, and every reader who opens
the network tab has it. That is how these keys are designed to work; it decides
how to restrict them.

- **Mapbox**: a *public* token with the `styles:tiles` scope. cronos refuses a
  secret `sk.` token rather than send it to every browser. Restrict it by URL to
  the origins that show your reports — the host applications that embed them
  and the portal — without a path: the viewer sends only the page's origin as
  the Referer (see below), which is also what a URL restriction checks.
- **Google**: a key restricted to the Map Tiles API, with a daily quota. Google
  documents IP restrictions for this API, which cannot work for tiles a reader's
  browser requests, so the API restriction and the quota are the controls that
  hold. cronos mints the tile session with it on first use, keeps it for the two
  weeks Google allows, and renews it behind readers before it lapses. Satellite
  tiles are refused to projects billed in the EEA created after July 2025; a
  roadmap or terrain style still works there. Google's terms also forbid a
  Google map beside another provider's on one screen, which cronos enforces
  when a report is saved.
- **OpenStreetMap**: no key, and a [usage policy](https://operations.osmfoundation.org/policies/tiles/)
  that forbids heavy use. Fine for a demo or a quiet internal report; for an
  embedded product, run your own map server (below), or point a URL basemap at
  a tile service you pay for.

A key comes from the same places a datasource's password does — see Secrets —
under the names above, or under a name a report gives it. The simplest is the
map itself: the builder shows whether its key is set and takes one. The name
must start `mapbox-`, `google-`, or `tiles-` for a URL basemap: a basemap's key
is published to every reader, so a report can only name a secret somebody made
to be published. A missing key does not fail the report. The map is drawn
without its basemap, the reader is told the basemap is not set up, Settings →
Secrets lists it as missing, and the log says which secret to set and for which
project — once every ten minutes, not once per render.

Each project's key is its own, and its readers' tile requests are billed to its
account. A deployment serving several projects can give them one key by setting
it in the environment and listing it in `CRONOS_SHARED_SECRETS`.

The viewer sends each tile request with `referrerpolicy="strict-origin"`: the
page's origin and nothing past it. OpenStreetMap blocks a tile request with no
Referer at all, and a URL-restricted Mapbox token refuses one — so the policy
this used to be, `no-referrer`, drew a basemap of refusal tiles. The path, which
names our customer's own pages and often their customer, still goes nowhere.

A host page with a Content-Security-Policy has to allow what a basemap loads:

    img-src   'self' data: https://tile.openstreetmap.org https://api.mapbox.com https://tile.googleapis.com;
    connect-src ... https://tile.googleapis.com;

`data:` is the provider logos, which arrive inline in the report rather than as
a request cronos would have to serve; `connect-src` is Google's copyright line,
which the viewer asks for again as the reader pans, because it names whoever
supplied the imagery in view. Only the providers a deployment uses need listing.
A `self-hosted` basemap needs only cronos's own origin, which the embed already
needs.

### Your own map server

`provider: self-hosted` draws maps over OpenStreetMap tiles you render
yourself: no key, no account, no usage policy, no per-tile bill, and no
reader's browser telling a third party where your data is. Because the tiles
are yours, cronos does two things it does for no provider:

- **It serves them.** A reader's browser asks cronosd, under
  `/v1/tiles/{style}/{z}/{x}/{y}.png`, and cronosd asks your tile server. The
  tile server can stay on a private network, an embedding page's
  Content-Security-Policy needs no new origin, and nothing about your readers
  reaches anybody else. cronosd keeps the last 64 MB of tiles in memory, and
  limits each address to 60 tiles a second with bursts of 400 — a map opening on
  a large screen asks for forty at once. No token is needed, as no token is
  needed for the embed script: a tile is a picture of streets.
- **It prints them.** A PDF's map is drawn over the same tiles, stitched into
  one picture behind the marks, with the credit line under it. See "Maps" in
  [report-format.md](report-format.md).

`packaging/maps` is a working setup: a Compose file with
[Planetiler](https://github.com/onthegomap/planetiler), which turns an
OpenStreetMap extract into vector tiles in the OpenMapTiles schema, and
[TileServer GL](https://github.com/maptiler/tileserver-gl), which renders them
as pictures, with a `light` and a `dark` style made to sit under cronos's
charts. Build the tiles once for the area your reports show, then run the
server:

    cd packaging/maps
    AREA=indonesia docker compose --profile build run --rm build
    docker compose up -d tiles

`AREA` is a [Geofabrik](https://download.geofabrik.de/) extract name — a
country such as `germany` or `united-kingdom`, a region, or `planet`. Then
start cronosd with

    CRONOS_TILES_URL=http://tiles:8080/styles/{style}/{z}/{x}/{y}{r}.png

or `http://localhost:8080/…` where cronosd runs on the host. The tile server
is published on the host's loopback only. Rerun the build to refresh the map;
the tiles change when OpenStreetMap does, so monthly is plenty for most
reports.

What it takes:

| | Building (once, then on refresh) | Serving |
| :--- | :--- | :--- |
| A city or small country | Minutes; 2–4 GB of memory (`MEMORY=4g`, the default) | 1–2 cores, 1–2 GB of memory, the tiles' few hundred MB of disk |
| A large country or continent | Under an hour; 8–16 GB (`MEMORY=12g`) | 2–4 cores, 2–4 GB, a few to tens of GB |
| The planet | Hours; 32 GB or more, and about 300 GB of free disk while it runs | 4+ cores, 4–8 GB, about 80 GB |

Rendering a tile is the work, and cronosd's cache and the browser's day-long
cache take most of it: a few dozen reports read by a few hundred people a day
is comfortably within the smallest row. The build machine need not be the
serving one; copy `data/map.mbtiles` across.

Any other server that answers raster tiles by `{style}/{z}/{x}/{y}` works the
same — set its template and, with tiles that are not OpenMapTiles,
`CRONOS_TILES_ATTRIBUTION` to the credit they require. A style a report names
that the server does not publish is a blank map, not an error.

## Delivering by SFTP

`via: sftp` drops each document into a folder on one server — the server is
the deployment's, and a schedule's `to:` names only the folder under
`CRONOS_SFTP_ROOT`, so a value resolved from a customer's row cannot send a
statement to a host somebody else chose.

```bash
CRONOS_SFTP_ADDR=files.bank.example:22
CRONOS_SFTP_USER=acme
CRONOS_SFTP_KEY_FILE=/etc/cronos/sftp_ed25519        # or CRONOS_SFTP_PASSWORD
CRONOS_SFTP_KNOWN_HOSTS=/etc/cronos/known_hosts       # ssh-keyscan files.bank.example
CRONOS_SFTP_ROOT=inbound
```

```yaml
deliver:
  - via: sftp
    to: "statements/{{ .row.id }}"
    attach: {filename: "statement-{{ .row.id }}-{{ .run.periodEnd }}.pdf"}
```

The server's key must be in the known_hosts file. A key that is missing or
different is a refusal, every time, and not retried: a statement handed to a
server that is not the bank is a breach, and there is nobody at six in the
morning to answer "are you sure". Check the key you put there against one the
other side gave you, not only against what `ssh-keyscan` printed.

A file appears whole or not at all. It is written as `.name.part` and renamed,
so software polling the folder never collects half a PDF, and a retried or
resumed burst replaces what it delivered before. A burst shares one
connection, opened again if the server drops it. Each folder and filename is
cleaned as the file channel cleans them — no separators beyond the folder's own
slashes, no dots at the start, never `..`.

## Delivering by webhook

`via: webhook` POSTs each document to an https URL, the document itself as the
body, to hosts the deployment lists and nowhere else.

```bash
CRONOS_WEBHOOK_SECRET=$(openssl rand -hex 32)
CRONOS_WEBHOOK_HOSTS=portal.acme.example,archive.acme.example
```

```yaml
deliver:
  - via: webhook
    to: "https://portal.acme.example/statements/{{ .row.id }}"
```

The host list is the point. A URL is resolved from a schedule and often from a
customer's row, and a server that will POST wherever a string says will post
its customers' statements — signed with its secret — to anybody, including to
services on the network it sits in. So a host not in the list is refused before
any request is made, plain http is refused except to loopback, credentials in a
URL are refused, and a redirect is not followed.

Each request carries:

| Header | |
| :--- | :--- |
| `Content-Type`, `Content-Disposition` | `application/pdf` or the spreadsheet type, and the filename the schedule resolved. |
| `Cronos-Signature` | `t=<unix seconds>,v1=<hex>` — HMAC-SHA256 under the secret of the timestamp, a dot, and the body. |
| `Idempotency-Key` | The same on every attempt at one delivery. A receiver that has it already answers 200 and keeps one copy. |
| `Cronos-Subject` | The schedule's subject line, if it has one. |

A receiver verifies before it stores:

```python
import hmac, hashlib, time

def verify(secret: bytes, header: str, body: bytes, tolerance=300) -> bool:
    parts = dict(p.split("=", 1) for p in header.split(","))
    if abs(time.time() - int(parts["t"])) > tolerance:
        return False                                  # a replay
    want = hmac.new(secret, parts["t"].encode() + b"." + body, hashlib.sha256)
    return hmac.compare_digest(want.hexdigest(), parts["v1"])
```

2xx is delivered. A 5xx, a 408, a 429 or no answer within thirty seconds is
retried under the schedule's `onFailure.retries`; any other answer is final and
recorded as failed with the first 512 bytes of what the receiver said.

## Terminating TLS

`cronosd` speaks plain HTTP and has no TLS flag. That is deliberate — a
certificate is a renewal, a reload and a private file, and every deployment
already has something that does all three. Put that something in front.

Two things have to be true, and the second is the one that gets missed.

**Bind cronosd where only the proxy can reach it.** `CRONOS_ADDR=127.0.0.1:8787`
on a host install, or an internal network on a container one. A process serving
plaintext on a public interface is one a client can reach directly, and every
protection below is then optional from the caller's side.

**Set `CRONOS_BEHIND_PROXY=1`.** It is not only about rate limiting. cronos
cannot see the browser's connection — behind a terminating proxy every request
arrives over HTTP, so `r.TLS` is nil and the process has no way to know the
deployment is served over TLS. This variable is how it is told, and two things
read it: the rate limiter keys on `X-Forwarded-For`, and the SSO state cookie
goes out `Secure`. Leave it unset behind a proxy and that cookie is one the
browser will also send over `http://`.

Set it on a proxy that does *not* terminate TLS and you get the opposite
problem, with a symptom worth recognising: the cookie is `Secure`, the browser
declines to send it back over `http://`, and every SSO sign-in fails at the
callback with "this sign-in did not start here". `CRONOS_BEHIND_PROXY=1` means
*there is TLS in front*, not merely *there is a proxy in front*.

Nginx:

```nginx
server {
    listen 443 ssl;
    server_name reports.example.com;

    ssl_certificate     /etc/letsencrypt/live/reports.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/reports.example.com/privkey.pem;

    add_header Strict-Transport-Security "max-age=31536000; includeSubDomains" always;

    # The portal is static files served from here, so its security headers are
    # this server's job — cronosd serves the API and never the page.
    #
    # frame-ancestors is the one that is not boilerplate. cronos has no iframe
    # path on purpose: embedding is a custom element in a shadow root, because
    # an iframe is third-party HTML in a browsing context and clickjacking is
    # the first thing that goes wrong with one. Refusing to be framed is that
    # decision applied to our own portal, which is the page with the publish
    # button on it.
    add_header Content-Security-Policy "frame-ancestors 'none'" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header Referrer-Policy "strict-origin-when-cross-origin" always;

    location / {
        proxy_pass http://127.0.0.1:8787;
        proxy_set_header Host              $host;
        # set, not add. proxy_add_x_forwarded_for appends to whatever the
        # caller sent, and the limiter reads the first value — so a client
        # sending its own X-Forwarded-For picks its own rate-limit bucket.
        proxy_set_header X-Forwarded-For   $remote_addr;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header X-Request-Id      $request_id;

        # A render of a large report is not a slow client.
        proxy_read_timeout 300s;
        # An export is streamed. Buffering it puts the whole file on the
        # proxy's disk before the browser sees a byte.
        proxy_buffering off;
    }
}

# Anything arriving on 80 is redirected, not served.
server {
    listen 80;
    server_name reports.example.com;
    return 308 https://$host$request_uri;
}
```

Caddy, which gets the certificate itself:

```caddy
reports.example.com {
    header Strict-Transport-Security "max-age=31536000; includeSubDomains"
    header Content-Security-Policy "frame-ancestors 'none'"
    header X-Content-Type-Options "nosniff"
    header Referrer-Policy "strict-origin-when-cross-origin"
    reverse_proxy 127.0.0.1:8787 {
        header_up X-Forwarded-For {remote_host}
        flush_interval -1
    }
}
```

cronosd sets `X-Content-Type-Options` on its own responses; the rest of the
list above is for the portal, which this server delivers and cronosd never
sees. `add_header` in nginx does not inherit into a `location` block that has
its own, so keep them at `server` level as above or repeat them.

`X-Forwarded-For` is the one header where the proxy has to overwrite rather
than append. Everything cronos trusts from it, it trusts because the proxy is
the last one to write it — see the rate-limit note under What has to be set.

**`CRONOS_ORIGINS` names the scheme.** `https://app.example.com`, not
`app.example.com` and not the `http://` the host application used in
development. An origin that does not match exactly is a CORS refusal that looks
like an outage.

## First run

A deployment with no signing key starts anyway and serves `/setup` and nothing
else. That is new: `CRONOS_SIGNING_KEY` used to have no default and cronosd
refused without one, which is right for a container — configuration arrives
with the container — and a wall for whoever installed a package and was handed
a URL.

```
$ sudo systemctl enable --now cronos
$ sudo journalctl -u cronos -n 3
  WARN this deployment has no configuration — open /setup to configure it
       token=/var/lib/cronos/setup-token
$ sudo cat /var/lib/cronos/setup-token
  9f3c…
```

Paste that into `/setup` along with an administrator and where the data lives.
cronos writes `/var/lib/cronos/config.yaml`, records the administrator, and
exits; systemd starts it again and the second boot is an ordinary one.

**The token is the whole of the security here.** Setting the signing key
through a web page means that for a moment the deployment's root of trust
belongs to whoever finishes the form, and nothing else in the request proves
who they are. The token is a random secret in a file only the `cronos` account
can read, so the bar to bootstrap is what it has always been — shell access on
the box. It is single use and deleted the moment setup succeeds.

Setup mode answers `/v1/ready` with **503**, so a load balancer does not send
anybody to a server that cannot render a report and is about to restart.

### What setup writes, and what overrides it

`/var/lib/cronos/config.yaml`, mode 0600. Under the state directory rather than
`/etc` because the process writes it and the unit runs `ProtectSystem=strict` —
`/etc` is read-only to it, and widening that so a server can rewrite its own
configuration is a larger permission than this is worth.

**The environment wins.** Anything in `/etc/cronos/env` overrides the file, so
a deployment that already sets `CRONOS_SIGNING_KEY` never sees `/setup` at all
and behaves exactly as it did before this existed. That is what makes it safe
to upgrade into: there is no deployment whose behaviour changes. The setup form
shows any variable the environment has already fixed as read-only, because a
field you fill in that is then ignored is worse than one you were told you
cannot change.

The signing key is **generated**, not typed. It is the root of trust for every
token the deployment will issue, and a person choosing one chooses a memorable
one. So is the secrets key, beside it — a second key rather than the first one
used twice, so that rotating the signing key, the routine answer to a leaked
token, does not also make every stored password unreadable.

cronos refuses to start if `config.yaml` is readable by anybody but its owner.
It holds the key, and a key every account on the host can read is one that has
been published.

### Configuring by hand instead

Nothing here is required. Put the variables in `/etc/cronos/env` before the
first start and cronosd boots straight into them — no setup page, no token, no
`config.yaml`. That is what a container deployment does, and what a
configuration-managed host should keep doing.

## Probes

- `/v1/health` — liveness. Unconditional: a liveness probe that fails because
  a database is unreachable restarts a healthy process and does not fix the
  database.
- `/v1/ready` — readiness, which asks. 503 when the store is unreachable or at
  a schema this build does not know; 200 and `degraded` when a datasource is
  down, because the reports that do not read it still work. The datasource
  check is one per project — `datasources:acme/finance` — and it asks the
  project which sources it holds each time rather than the list it started
  with, so one connected this afternoon is probed like the rest. Its message
  names each source that did not answer.
What survives an outage of cronos's own database is worth knowing before one
happens: **reports keep rendering.** Definitions are held in memory and the
warehouse is a different database entirely, so a store outage takes out sign-in,
the run history and publishing, and leaves every reader — including an ISV's
embedded end customers — reading reports as normal. Readiness says 503 so an
instance can be routed around; liveness stays 200 so nothing restarts a process
that is perfectly healthy; and when the store comes back it recovers by itself
in about a second, with no restart. `scripts/live-failover.sh` stops a real
Postgres and starts it again to keep all of that true.

- `/v1/metrics` — Prometheus exposition. On the API listener by default, which
  means anybody who can reach the API can read it. It carries no customer data
  and no report names, but it is a running commentary on the business: which
  routes are used and how often, how many scheduled runs failed, how many
  deliveries did not arrive. Set `CRONOS_METRICS_ADDR` to serve it on an address
  of its own — `127.0.0.1:9090`, or a private interface — and it comes off the
  public listener entirely. Both `/v1/metrics` and `/metrics` answer there, so
  moving it is one variable rather than a change to every scrape config.

  Not the admin key, deliberately: that credential can publish definitions, and
  a Prometheus scraper should not hold one.

  `cronos_goroutines` is the one to alert on. A Go service fails in production
  by leaking goroutines — something is started per request, per run, per burst
  recipient, and one path forgets to finish — and cronos has the shape that
  hides one, because a burst starts a goroutine per recipient and a run is
  deliberately detached from the loop's context so a shutdown cannot cancel it.
  It should be flat at rest and return to flat after a burst; a count that
  climbs across days is a leak, and it is the only symptom until the process
  dies of memory nobody allocated on purpose. `cronos_heap_bytes` beside
  `cronos_heap_reserved_bytes` tells a leak from a fragmented heap, which is
  the question actually being asked at three in the morning. The container
  runtime knows the RSS of the container; it does not know which of the things
  inside it grew.

### Alert on the scheduler stopping

The first three of these are about *absence*, and they are the ones with no
substitute. Every other alert here counts something that happened — runs,
deliveries, failures — and a scheduler that is not running produces none of
them. Zero failures is what a perfect night looks like and also what a dead loop
looks like, so no alert written against a counter can tell them apart.

The process stays healthy the whole time. `/v1/health` is 200, `/v1/ready` is
ok, every request is served. The first person to notice is a customer who did
not get an invoice.

```promql
# 1. Nobody is scheduling. Across the fleet, no instance is armed —
#    CRONOS_SCHEDULER is off everywhere, which is its default.
max(cronos_scheduler_armed) == 0

# 2. Armed, and the loop has stopped going round. Above a few times
#    CRONOS_SCHEDULER_TICK, which is a minute unless you lowered it.
cronos_scheduler_seconds_since_tick > 180

# 3. Going round, and behind: something was due and has not run. Small values
#    are ordinary — a run takes time. Growing ones are a burst that cannot
#    finish inside its own interval.
cronos_schedule_overdue_seconds > 900
```

Then the ones that count what happened, in order of how much they cost when
missed:

1. `cronos_deliveries_total{result="failed"}` rising. Somebody's invoice did
   not arrive, and nothing else will tell you.
2. `cronos_runs_total{result="failed"}` — a schedule that ran and did not work.
3. `/v1/ready` returning `degraded` for longer than a deploy takes.
4. `cronos_request_duration_seconds` at the 99th percentile crossing whatever
   your customers' patience is.

### Where a slow burst went

`cronos_stage_duration_seconds{stage="render"|"deliver"}` is the histogram the
request one cannot be: a burst is started by the scheduler, so nothing about it
is a request and none of its hours are counted above.

Two stages, because the two things that go slow have their fixes in different
places. `render` is this machine and the typesetter — the answer is CPU, or a
lower `concurrency`, or a report doing more work per recipient than anybody
meant. `deliver` is somebody else's server, and no amount of local capacity
moves it. Comparing the two is the whole diagnosis:

```promql
# The p99 of each, which says which half the four hours were in.
histogram_quantile(0.99,
  sum by (stage, le) (rate(cronos_stage_duration_seconds_bucket[5m])))

# And the total time each stage is costing per second of wall clock, which is
# the one that finds a slow channel hiding behind a fast median.
sum by (stage) (rate(cronos_stage_duration_seconds_sum[5m]))
```

`deliver` spans the retries and their backoff, because that is the wall-clock
the burst actually spent waiting. How many attempts a delivery took is in the
run history per recipient, so a rise here that is really a retry storm is one
query away from being identified as one.

This is not distributed tracing and does not try to be. There are no spans and
nothing to correlate with another service, because a burst does not call one —
it reads a database, typesets, and hands bytes to a channel. If cronos ever
sits in the middle of somebody else's traced request path, OpenTelemetry is the
answer then; two histograms are the answer to the question that is actually
being asked now, and they cost no dependency.

## Running several

Set `CRONOS_SCHEDULER=1` on every replica. They elect one leader per project
through a Postgres advisory lock, and only the leader fires; the others arm
nothing and wait. If the leader goes away — a deploy, a crash, a node — another
takes over on its next tick.

This used to be a rule you held in your head: on for exactly one instance. Set
it twice and every customer got two copies of their statement; forget it and
nobody got one. Both are quiet, because the only party who notices either is the
recipient.

```promql
# Nobody is leading. The one alert that matters here — with several replicas
# armed, this should never be true for longer than a hand-over.
max(cronos_scheduler_leader) == 0
```

The lock is held on a session, so it is released when that session ends —
including when the process holding it is killed, because the socket closes and
Postgres notices. There is no lease to expire and no clock to agree on, and two
instances cannot both hold it.

What it does not give is instant failover in every case. A host that freezes
without closing its sockets keeps the lock until Postgres' keepalives give up,
which is minutes. That is the safe direction — nobody schedules for a while
rather than two instances scheduling at once — and the gauge above makes the gap
visible while it lasts.

On SQLite there is no election and none is needed: that deployment is one
process by construction, and it leads unconditionally.

## Workers

A worker is a machine that serves the platform's projects to the people who
view them, at each project's own address: `dashboard.mulford.id` for Mulford,
`dashboard.impack-pratama.com` for Impack. Reports are built and people are
managed on the platform; a worker holds a copy of what each organization it
serves has published, and answers viewers from it.

It dials the platform and is never dialled. Every thirty seconds it checks in
over HTTPS and fetches what changed, so a worker behind a firewall, a NAT or a
Cloudflare Tunnel needs no open port to the platform. The tunnel, if there is
one, only publishes the worker's own addresses to viewers.

**Adding one** is a platform administrator's job:

```
curl -X POST https://cronos.example.com/v1/platform/workers \
  -H "authorization: Bearer $PLATFORM_ADMIN_SESSION" \
  -d '{"name":"impack-aws","serves":[
        {"org":"impack","project":"main","host":"dashboard.impack-pratama.com"},
        {"org":"mulford","project":"main","host":"dashboard.mulford.id"}]}'
# {"worker":{...},"enrollToken":"cwe_..."}
```

The token is shown once, works once, and expires in an hour. Start the worker
with it:

```
docker run -d --restart=always -p 8090:8090 --no-healthcheck \
  --entrypoint /usr/local/bin/cronos-worker \
  -e CRONOS_PLATFORM=https://cronos.example.com \
  -e CRONOS_ENROLL=cwe_... \
  -v cronos-worker:/var/lib/cronos-worker \
  cronos:1.0
```

The same image as the platform, started as `cronos-worker`; it renders, so it
needs the typesetter and the fonts exactly as `cronosd` does. From a release
archive it is the `cronos-worker` binary beside `cronosd`.

It trades the token for a key of its own, kept in `CRONOS_WORKER_DIR`
(`/var/lib/cronos-worker`), and never needs the token again. Keep that volume:
a worker that loses its key needs a new token
(`POST /v1/platform/workers/{id}/enrollment`).

| Variable | |
| :--- | :--- |
| `CRONOS_PLATFORM` | The platform, `https://…`. Plain `http` only for localhost: the sync carries secrets. |
| `CRONOS_ENROLL` | The one-time token. Needed until the worker has a key. |
| `CRONOS_WORKER_DIR` | The key, and one folder per organization. Default `/var/lib/cronos-worker`. |
| `CRONOS_ADDR` | Where viewers reach it. Default `:8090`. |
| `CRONOS_SYNC_EVERY` | How often it checks in. Default `30s`. |
| `CRONOS_SECRETS_DIR` | Secrets kept on this worker alone, as `<org>/<project>/<name>` files. |
| `CRONOS_PORTAL_DIR` | The portal to serve at its addresses. Default `/srv/portal`, which the image ships. |

**An address belongs to one project.** The platform refuses to give an
address that answers for Impack to Mulford on any worker. Two workers may share
one project's address, which is how that project stays up when one is down.

**A shared worker keeps organizations apart by process.** Each organization it
serves runs in a `cronosd` of its own, with its own store file, its own secrets
key and that organization's signing keys under `CRONOS_WORKER_DIR/orgs/<org>`. The worker's
front door reads the request's host and passes it to that organization's
process and no other; a session signed by Mulford's process opens nothing in
Impack's, and an address the worker does not serve answers 404. What a worker
is sent is one organization's served projects and the people in them, never
another's (`TestAnOrganizationsSnapshotHoldsNothingOfAnother`).

**Two workers can answer one address.** Impack can run one worker beside the
platform and another in AWS behind a tunnel, both serving `dashboard.impack-pratama.com`,
with whatever balances between them in front. A session signed at either
opens the other, because the platform sends each organization's session and
embed keys to every worker serving it. Those keys are derived per
organization from the platform's signing key, so Mulford's workers cannot
accept Impack's sessions and no worker session opens the platform.

Secrets travel opened inside the sync, over TLS, and are sealed again on the
worker under that organization's own key; they are never written down in the
clear. Taking an organization off a worker stops its process and deletes its
folder from the machine on the next sync.

A report published on the platform reaches its workers within one sync. The
organization's process is replaced by a new one that has loaded it, and the
front door switches over when the new one answers ready, so viewers see no gap
and keep their sessions. If the platform cannot be reached, a worker keeps
serving the last copy it has.

**A database only a worker can reach.** A source on Mulford's own network,
which the platform cannot see, names the worker in that network:

```yaml
kind: DataSource
metadata: {name: office}
spec: {driver: postgres, dsn: "${secret:office_dsn}", worker: mulford-office}
```

Viewers at that worker's addresses are answered straight from the source. On
the platform, Test, preview and every report reading it work too: the platform
compiles the query as always, the worker collects it over the connection it
already dials out on, runs it under the source's own timeout and row cap, and
sends back the rows. No port is opened anywhere. The worker must serve the
project, and a source reached this way cannot be joined with another source in
one dataset. When the worker is offline or no longer serves the project, Test
on the platform says so by name.

**Schedules run on the platform, once.** A worker's processes never arm a
scheduler, so a statement is never delivered twice by two machines that both
serve the project. A schedule whose report reads a source only a worker
reaches runs on the platform like any other and reads through that worker; if
the worker is offline at that moment the run fails, is retried as its
`onFailure` says, and alerts.

The password can stay on the worker. Set the secret on the platform as usual,
or leave it unset there and give the worker a file instead, at
`$CRONOS_SECRETS_DIR/<org>/<project>/<name>`: each organization's process reads
only its own projects' folder.

**An address is for viewing.** People sign in there, open the reports and
dashboards they were given, refresh, drill in and send themselves a copy, from
a browser or from an app calling the same API. Building reports, connecting
sources, managing people, sharing and setting secrets are done on the platform,
and a worker refuses them with 403: its copy is replaced by the next sync, so a
change made there would be lost. Platform owners and administrators manage
everything from the platform's own pages, never from an address.

A browser opening an address gets the portal the image ships (`/srv/portal`,
or `CRONOS_PORTAL_DIR`), told as it is served that the API is at the same
address and that it is a viewer's.

`scripts/live-worker.sh` runs all of this against real binaries.

## Stopping

On `SIGTERM`, in this order:

1. The listener stops accepting, and requests already in flight finish. Up to
   20 seconds.
2. The schedulers stop starting new runs. A burst already delivering keeps
   going, with its own 20-second grace, and shutdown waits up to 25 seconds for
   it.
3. The process exits.

So allow at least 50 seconds before anything sends `SIGKILL`. Kubernetes
defaults to 30, which cuts the burst:

```yaml
spec:
  terminationGracePeriodSeconds: 60
```

The order matters and is deliberate. HTTP drains first because a scheduled run
may call this deployment's own API; stopping the schedulers first would fail the
run the drain exists to let finish.

What this buys is worth stating plainly, because the failure it prevents is
quiet. A burst is one document per recipient. Killed halfway, half a customer
list has a statement and half does not — and the run record, which is the only
thing that could say which half, is written at the end.
`scripts/live-drain.sh` interrupts a burst of eight hundred and counts what
arrived; two defects lived under it that no unit test could see.

A burst too large to finish inside the grace is cut, and the run record says so.
If that happens often the schedule is too big for one instance, rather than the
grace being too short — raising it past the orchestrator's patience only adds
confusion before the same `SIGKILL`.

### Repairing a burst that stopped halfway

Whatever cut it — the grace, a warehouse, a mail relay refusing for ten minutes
— the run is recorded as `partial` and names how many were reached. Resume it:

```
POST /v1/runs/{id}/resume
```

It sends the same period's documents to whoever does not have one, and to
nobody else. The skip is read from every attempt at that period rather than from
the run you point at, so a burst that was cut, resumed and cut again can be
resumed a third time without anybody receiving two.

Only the deliveries that worked count as done: a failed one is exactly what a
resume exists to retry. Rows nobody needs are skipped before rendering, so
resuming eight hundred where twenty are outstanding typesets twenty documents.

Available on any replica with run history, not only the one that schedules —
during an incident, hunting for the leader is the last thing anybody needs.

## What one instance does

`scripts/load.sh` generates a corpus, stands a cronosd up against a real
Postgres, and measures. These are four runs of it, and the ranges are the point:

| In flight | p50 | p99 | requests/s | in use |
|---|---|---|---|---|
| 1 | 4.0–4.2 ms | 6.9–10.4 ms | 227–237 | — |
| 4 | 4.6–5.5 ms | 11.1–17.7 ms | 621–834 | 2–3 |
| 16 | 9.3–10.7 ms | 33.6–40.5 ms | 1,332–1,533 | 4–6 |
| 64 | 32.9–35.2 ms | 80.9–88.1 ms | 1,611–1,726 | 16 |

Bursting: **560–650 PDFs per second**, so five thousand statements is about
eight seconds of wall clock. Each is about 19 KB.

The report is the demo's `billing-summary` over a thousand customers and five
thousand invoices. The machine is a laptop with the database in a virtual
machine, which is why the ranges are two to three times wide, and why **you
should run this on your own hardware rather than size anything from this table**.
What it is good for is the shape:

- Throughput climbs steeply and then flattens between sixteen and sixty-four in
  flight, for about 12% more at four times the concurrency. The connection pool
  is the ceiling: in-use sits at 16, which is the limit, while p50 triples. So
  `maxOpen` on the datasource is the lever, not the instance count — and that is
  now a number a deployment can watch rather than one only this harness could
  see. `cronos_datasource_connections_in_use` against
  `cronos_datasource_connections_limit` answers it in production; in-use well
  below the limit means the ceiling is elsewhere and raising `maxOpen` will only
  open more connections on a database somebody else operates.
- The last row is the useful one for sizing. Nothing failed at any level, so the
  flattening is queueing rather than refusing.
- A burst is bounded by the typesetter, not by the warehouse: it is one render
  per recipient, and the query behind each is small.

One caveat about the harness itself, because it bit: the render limit is per
bearer, so load sent as one reader measures the rate limiter. An earlier run of
this table was 57% HTTP 429 and reported throughput five times higher than the
real figure, because a refusal is fast. `load.sh` mints sixty-four readers and
spreads requests across them, which is also the truer shape — one token
hammering is what the limiter exists to stop.

## Editing the same thing twice

Two people editing one report is a Monday. `GET /v1/definitions/{kind}/{name}`
returns an `ETag`; send it back as `If-Match` on the publish and a save built on
a version somebody else has already replaced is refused:

```
409  publish: changed since you read it: Report "billing-summary" is at
     sha256:85574a696982 and you started from sha256:a1d5787e332b —
     somebody else saved it
```

The portal's editors do this already. Without an `If-Match` the publish is
unconditional, which is what a deployment pipeline needs: it publishes from a
git repository that *is* the source of truth, and refusing it because the
running copy differs would refuse the deploy for doing its job.

What this closes is the window that matters — two people editing for ten
minutes — and not every window. Two saves landing milliseconds apart can still
both read the same current version and both succeed. Closing that needs a
conditional write in each store, which is worth doing when somebody has hit it.

## Drawing a draft

`POST /v1/preview` draws a report nobody has published. It is how the builder's
canvas shows a map block — the one block sample rows cannot draw, since a map
is its places:

```json
{"report": "apiVersion: cronos.dev/v1\nkind: Report\n…", "filters": {}}
```

It answers as `POST /v1/reports/{name}` does, for the bar publishing sets: an
editor or administrator of the project. The draft is checked as a publish checks
it and refused with the same sentence — `422`, and the field, layer or dataset
to fix — then drawn through the caller's own project and row scope, and kept
nowhere. A reader and an embed token are refused, and so is an editor of
another project, before the draft is looked at, so the refusal says nothing
about which datasets exist here. It draws on the same allowance as a render,
and the audit records it as `report.preview`. A large map comes back as it
opens and is not refined as it is zoomed: a draft has no name to ask for a view
of.

`POST /v1/preview/document` takes the same body and answers with the PDF the
draft's paginated output would be — `application/pdf`, `no-store` — typeset by
the renderer a schedule attaches with, so the preview is the document a
schedule would deliver. `output` names the profile; without it, the first
paginated one. The bar, the order of the checks and the audit are those of
`/v1/preview`, and so is the row scope: the rows are read as the caller. Filters
are ignored, because a delivered document is not filtered by its reader;
`params` go through, and a report that needs one says which. A draft with no
paginated output is `422`; a server built without a typesetter answers `501`.
The builder's Preview uses both: the page a reader would open, with its filter
bar, and the PDF of the same blocks.

## Dependencies

`govulncheck` and `bun audit` run in CI and fail a build. govulncheck traces
from this code's own call graph rather than listing everything a dependency ever
shipped, so what it reports is what an attacker could actually reach — which is
the difference between a gate people act on and a weekly list they stop reading.

It found six open against the standard library the first time it ran: the
toolchain was one patch behind and nothing was looking. `go.mod` names the patch
now, and the Dockerfile's builder names the same one, so the two cannot drift.

Two remain, and neither is reachable from this code: an out-of-bounds read in
`klauspost/compress/s2`, and `x/crypto/openpgp` being unmaintained. Both arrive
through the S3 client. They are reported and not called, so the gate stays
green; if either becomes reachable it will fail the build that makes it so.

Dependabot proposes the updates weekly, grouped rather than one pull request per
dependency — a stream of individual bumps is a stream nobody reviews, and an
unreviewed dependency bump is the risk it was meant to reduce.

## Verifying a download

Every release is built by the `release` workflow from the tag, and `SHA256SUMS`
— which covers the archives **and** the SBOMs — is signed there. Checking it
takes one command and answers a question the checksums alone cannot: not "is
this file intact" but "did this file come from that tag".

There is no public key to fetch, because there is no key. Signing is keyless:
the certificate attests an identity — *the release workflow of this repository,
at this tag* — issued to the workflow run and valid for minutes. That identity
is what you check against, and unlike a key it cannot be copied out of somebody's
password manager.

```bash
# Needs cosign: https://github.com/sigstore/cosign/releases
VERSION=v1.0

cosign verify-blob \
  --bundle SHA256SUMS.cosign.bundle \
  --certificate-identity "https://github.com/gsoultan/cronos/.github/workflows/release.yml@refs/tags/$VERSION" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  SHA256SUMS

# Then the files, which SHA256SUMS now vouches for.
sha256sum --ignore-missing -c SHA256SUMS
```

**`--certificate-identity` is the check.** Omitting it, or passing
`--certificate-identity-regexp '.*'`, verifies that *somebody* signed the file
and tells you nothing about who — which is the mistake that makes a signature
decorative. The workflow runs the same two commands against the artifacts
before it publishes them, so the instructions above are known to work at the
moment the release is cut rather than the first time somebody follows them.

### The SBOM

One SPDX 2.3 document per archive, `<archive>.spdx.json`, listing every Go
module in the binaries beside it.

Taken from the built binaries rather than from `go.mod`, and the difference is
the point. A Go binary carries the module list it was actually built with, so
what is catalogued is what shipped; `go.mod` describes what a build would
resolve today, which is a different question and the wrong one to hand a
security review.

```bash
# What is in it, and whether a given module is.
grep -o '"name": "[^"]*"' cronos_v1.0_linux_amd64.spdx.json | sort -u
grype sbom:./cronos_v1.0_linux_amd64.spdx.json   # or any SPDX-aware scanner
```

`govulncheck` runs in CI on every push and fails the build on a vulnerability
this code can actually reach, which is the stronger check because it follows
the call graph rather than the dependency list. The SBOM is the other half: it
answers "are you affected by this CVE" for somebody who is asking about your
deployment and cannot run your test suite.

## Cutting a release

From GitHub: **Actions → cut release → Run workflow**, on `main`, with the
version (`v2.1.9`). It renames the changelog's `## Unreleased` section to
`## v2.1.9 — <date>`, commits that to `main`, tags it, and runs the release
workflow on the tag. The Release appears once that run has verified what it
built, with the archives, the `.deb`, `.rpm` and `.apk` packages, the SBOMs,
`SHA256SUMS` and its signature.

Do not create the Release in GitHub's "Draft a new release" form instead. That
creates the tag from a commit whose changelog has no entry for it, the release
workflow refuses it, and the Release is left with no files — which is what
happened to every tag from v2.1.0 to v2.1.8.

From a terminal, the same thing by hand:

```bash
scripts/changelog-release.sh v0.5.1   # Unreleased becomes "## v0.5.1 — <today>"; commit it to main
RELEASE=v0.5.1 make release           # checks the tree and the changelog, then says what to run
git tag -a v0.5.1 -m v0.5.1
git push origin v0.5.1                # and the release workflow does the rest
```

**The artifacts are built by CI, not on your laptop.** Pushing a `v*` tag runs
`.github/workflows/release.yml`, which runs `goreleaser` against
`.goreleaser.yaml`: it cross-compiles the archives, builds `.deb`, `.rpm` and
`.apk` for Linux, generates an SBOM per archive, signs `SHA256SUMS` with the
workflow's own identity, and publishes the lot as a GitHub Release. It re-checks
the changelog first, because `make release` is a local check and a tag can be
pushed without it, and it runs the parity gate before building anything so a
config that would ship `cronosd-ee` beside the community binaries fails in ten
seconds rather than after a cross-compile.

Building somewhere public is most of the value. An archive built on a developer
machine rests on trusting whoever ran the command; one built from the tag in a
log anybody can read does not. The signature is what lets a person downloading
it check that — see **Verifying a download**.

`make dist` still works and is still what CI runs on every push to prove the
artifacts build. It is `goreleaser release --snapshot --skip=sign`, so it
produces everything a real release does except the signature — which is keyless
and wants an OIDC token only the workflow has. Building locally therefore needs
`goreleaser` and `syft` on PATH.

The container image is still `make image`, built and pushed by hand. There is
no registry in this repository — a published image is a distribution channel to
keep current, and that is a decision rather than an omission.

**Two channels, and they carry the same commands.** The image is one way to run
cronos and not the only one: a deployment that already has systemd, a package
mirror and a backup story wants binaries rather than a runtime to adopt. So
`make dist` cross-compiles `linux/amd64` and `linux/arm64` archives, and
anything that ships has to be in both — a tool that exists in the
image and not the tarball is documentation that is wrong for half its readers.

**Two archives per platform, because there are two licenses.**

Plus `.deb`, `.rpm` and `.apk` for `linux/amd64` and `linux/arm64`, holding the
community binaries only — a package in a public repository is the wrong shape
for something somebody has to be sold.

| Archive | Holds | License |
| :--- | :--- | :--- |
| `cronos_<v>_linux_<arch>.tar.gz` | `cronosd`, `cronos-token`, `cronos-user`, `cronos-worker`, `cronos-import` | BSL 1.1 |
| `cronos-ee_<v>_linux_<arch>.tar.gz` | `cronosd-ee` | Commercial |

**Linux only.** cronos is a server and the hosts it runs on are Linux, so a
release builds nothing else; `scripts/check-release-parity.sh` fails if a build
in `.goreleaser.yaml` names another `goos`, or names none and so gets
goreleaser's defaults. On a Mac, run the image or build from source with
`make build`. A server built from source there cannot update itself — the
release has no archive for its platform, and the update says so rather than
staging anything.

The split is not presentation. `scripts/check-license-boundary.sh` enforces in
the build graph that the community binary cannot reach `ee/`, and distribution
is the other half of that: one tarball holding both would put
commercially-licensed code inside the artifact somebody downloads expecting the
community edition. Each archive carries the LICENSE covering the binary next to
it, and `dist/SHA256SUMS` covers the archives so a download can be checked.

The binaries are `CGO_ENABLED=0`, so a release runs on a host that is not the
one that built it and does not depend on a glibc version. Federation needs cgo
and is a build tag, so it is not in a release archive for the same reason — a
deployment that wants DuckDB builds with `-tags duckdb`.

Neither archive holds the portal. It is static files served from its own origin
in every real deployment — see **What has to be set** — and the image bundles a
copy only because a single-container demo has nowhere else to put it. Nor does
either hold `typst`: paginated output shells out to it, and a host install gets
it from the typesetter's own releases.

`make release` refuses two things and only two, because both produce a version
nobody can act on: a dirty tree, which tags a build that cannot be rebuilt from
the tag, and a `CHANGELOG.md` with no entry for the version, which is a number
an operator can read off `cronosd -version` and then not look up.

`VERSION` in the Makefile is `git describe --tags --always --dirty`, so once a
tag exists every build downstream of it names that tag, and `make image` passes
it as the `CRONOS_VERSION` build arg. Untagged builds report the commit, which
is the right answer for a build from a branch.

CHANGELOG.md is written for the person running cronos, not the person who
changed it: what behaviour is different, what a deployment has to do about it,
and what breaks if they do nothing. Anything a reader cannot act on belongs in
the git history instead.

## Upgrading

Migrations are forward-only and run at startup, each in a transaction. A
database at a schema newer than the binary is refused rather than written to,
so a rollback needs the old data and a restore, not a downgrade.

Instances starting together is fine. On Postgres, one takes an advisory lock and
migrates while the rest wait — up to five minutes, which is a large migration on
a large table rather than a number worth tuning. Without it, four instances
against a fresh database left three unable to start, and not at some exotic
migration: `CREATE TABLE IF NOT EXISTS` is not concurrency-safe in Postgres, so
they collided on the very first statement.

### A backup before every schema change

A build that is about to change the schema copies the store first, however it
arrived — the console, a package upgrade, a new image. Into
`/var/lib/cronos/backups` (`CRONOS_BACKUP_DIR`, or `backups` under
`CRONOS_STATE_DIR`), readable only by the cronos account, kept 30 days, the
newest always kept. A start that changes nothing takes none.

SQLite is copied with `VACUUM INTO`. Postgres needs `pg_dump` on the server
(the `postgresql-client` package), and copies cronos's own tables only, in
pg_dump's custom format, so it is a dump any Postgres operator can inspect. If
the copy cannot be taken, the server says so in a warning and starts anyway:
refusing would make a package upgrade an outage on a host without pg_dump.
The in-app update is stricter and will not begin without one.

```bash
cronosd backup                                   # now, by hand
sudo systemctl stop cronos                       # every server, then
cronosd restore -confirm /var/lib/cronos/backups/cronos-backup-…-before-schema-21.dump
# start the build that took it
```

`cronosd restore` reads the same environment as the server, refuses without
`-confirm`, and is a shell command only — nothing over the web can ask for
one. On Postgres it restores in a single transaction and then drops any cronos
table the backup did not have, so tables a newer version added do not linger
for the next update to adopt. On SQLite the file restored over is kept as
`.before-restore`.

### Updating from the console

Platform › Updates, for platform administrators, says which release this server
runs, whether a newer one is out, and what the Owner has chosen to install
without being asked. Every server checks once a day, and **Check for updates**
checks now.

A release is offered only when it proves itself. The server downloads the
release's `SHA256SUMS` and `SHA256SUMS.cosign.bundle` and does what Verifying a
download asks a person to do, with Sigstore's roots compiled in: the
certificate chains to Fulcio, names this repository's release workflow at that
release's tag, signed those exact bytes, and was recorded in Rekor. A release
whose signature fails is named on the page with the reason, and not offered. A
server that was not built from a release — a commit, `unknown` — is offered
nothing, because it cannot tell which release is newer than itself.

What installs by itself is the policy: bug-fix releases inside a window
(02:00 for two hours, by default), every release, or nothing. It is kept in the
database, so every replica follows the same one.

**Behind a firewall.** Copy each release into your network, check it with the
two commands under Verifying a download, and serve a `releases.json` in the
shape of GitHub's release list (`tag_name`, `published_at`, `body`, and
`assets` with `name` and `browser_download_url`, which may be relative to the
file). Point `CRONOS_UPDATE_FEED` at it. If the mirror re-signs `SHA256SUMS`
with its own key (`cosign sign-blob --key cosign.key --bundle
SHA256SUMS.cosign.bundle SHA256SUMS`), give the servers the public half as
`CRONOS_UPDATE_KEY`; that key is then the only signature accepted. The feed
itself is never trusted: a changed archive fails its checksum and a changed
checksum file fails the signature. `scripts/live-update.sh` runs both, against
GitHub and against a mirror serving a tampered `SHA256SUMS`.

### Installing an update

**Install** on Platform › Updates moves every server to the release the last
check proved, one at a time. It asks for your password again: it restarts every
server the deployment has. Before anything changes it checks the signature once
more and that a backup can be taken, and it refuses while another update is
running.

Then, server by server, oldest first:

1. The first one backs the store up (see A backup before every schema change).
2. It downloads its archive, checks it against the signed `SHA256SUMS`, unpacks
   `cronosd` into `/var/lib/cronos/releases/<version>/` and asks it its version.
   A mismatch stops here, and the server carries on as it was.
3. It drains like a stop does — in-flight reports finish — and becomes the new
   build in the same process. The PID does not change, so systemd sees nothing
   stop, and signed-in people stay signed in.
4. The new build runs on probation for two minutes
   (`CRONOS_UPDATE_PROBATION`). Only once it has served that long does the
   next server go.

The package's own binary stays where it was. On every start it hands over to
the release named in `/var/lib/cronos/releases/current`, unless the package is
the newer of the two — an `apt upgrade` past it wins, and the staged release is
forgotten.

**When the new build cannot start**, and has not changed the schema yet, it
goes back to the build it came from by itself, and the update stops: the page
says which server, and why, and no other server is touched. That release is
marked failed and is not tried again by itself. A build that starts and then
keeps dying is given three starts. If the new build has already migrated the
store, it cannot go back — the previous build would refuse the newer schema —
so it stays and says so loudly; restoring the backup the update took is the way
back, and the page names it.

A server in a container cannot replace its own binary. It is listed as
**deploy**, and the update waits for whatever deploys it to bring it up on the
new release. `scripts/live-update.sh` runs all of this against two servers on
one store: an update that goes through, and one built to fail where a migration
would, which goes back.

### Automatic updates

With the policy at **bug fixes only** or **every release**, the servers start
the same rollout Install does, by themselves, inside the window. The window is
in the zone you choose; when it opens and the last check is more than six hours
old, they check again first. Bug fixes only means a patch release (2.1.0 to
2.1.1), never a minor or major one and never a pre-release. A release that an
update already stopped on is not tried again by itself — press Install for
that. **Manual** installs nothing; the daily check still runs, so the page
still says what is out.

### Workers

A worker follows its platform: it is told the release the platform runs on
every check-in, once no update is moving the platform, and is never ahead of it.
An older worker fetches the release through the platform — `SHA256SUMS`, its
signature and the archive, so a worker that cannot reach GitHub still updates —
checks the signature itself (with `CRONOS_UPDATE_KEY` for a mirror, as on the
platform), stages `cronos-worker` under `CRONOS_WORKER_DIR/releases` and
restarts into it in the same process. Its organizations come back up on the new
build. A worker in a container cannot replace itself: it logs once that the
platform is ahead, and Platform › Workers shows the version it runs.

### A rolling deploy

Different versions running together is the other half, and it is what a rollout
is for the length of one. `scripts/live-upgrade.sh` builds two binaries from two
commits and runs them side by side against one database; what it finds:

**Instances already running keep working, completely.** The old build serves
every route after a newer one has migrated — the catalogue, run history, the
roster, rendering, and publishing and signing people in, which is the half that
matters, because a rollout where the old instances can only read is a rollout
with a write outage in the middle of it. That is not luck. Migrations only ever
add tables, never a column to an existing one, so code that has never heard of
the new tables is unaffected. It is why they are written that way.

**The migration is the point of no return.** It happens on the first new
instance to start, and from that moment an old build will not open the database
— it refuses at startup rather than writing to a schema it does not understand,
and says which version it found. So an old instance that restarts mid-rollout
does not come back: a node eviction, an OOM, or a rollback. Take the backup
immediately before the deploy, not the night before; a rollback is a restore.

**Publish definitions that use new fields after the rollout, not during it.**
A definition naming a field a build does not know is refused by that build, at
startup, naming the field — the same strictness that catches a typo in a report
nobody would otherwise notice. It is the right behaviour for a document somebody
wrote by hand, and it means a document written for the new version is one the old
one will not open.

That does not disturb the instances already running: they read the definitions
at startup and keep serving what they have. It is the *restart* that does not
come back, which is the hazard above wearing different clothes — a node
eviction or an OOM during the window, and the instance refuses on a definition
instead of on a schema. So: roll out first, publish second. The order is the
whole of the mitigation, and there is nothing to undo if it is followed.

**Upgrading from a version before this one has a capacity cliff.** Builds up to
and including the one that added the tenancy table report readiness `503` when a
newer cronos has migrated. Readiness is what keeps an instance in the load
balancer, so the first new instance to migrate takes every old one out of
rotation at once, and the whole of the traffic lands on the single new pod for
the rest of the rollout. Nothing is wrong with those instances — they are
answering every request correctly, as above — but the probe says otherwise.
This release reports not-ready only when the schema is *behind* what the build
reads, which is a restore of an older dump underneath a running process and is
genuinely unservable. Upgrading past this version once fixes it for every
upgrade after. Until then: scale up before deploying, or accept the window.

Two versions against one database is ordinary during a deploy; what is not is an
old binary writing to a schema a new one has already changed, which is what the
refusal above prevents. So roll forward normally, and roll back by restoring.

## Backing up

Two things hold state, and they are not equally replaceable.

**The definition store.** Definitions, their version history, users, shares and
run history. Back it up the way you back up any Postgres — this schema has no
special requirement, and every table carries the tenant it belongs to. Restore
is a restore.

**The signing key.** Not in the database, and losing it is not recoverable:
every session ends, every share link stops opening, and every embed token a
host application holds becomes invalid. Keep it wherever you keep the thing
that would end your business if you lost it.

**The secrets key.** Also not in the database, and it is the only thing that
opens the secrets the database holds. Lose it and every stored password and
tile key has to be typed in again; keep it beside the database's backups and a
stolen backup is a stolen set of passwords. So back it up, and not there. A
deployment set up through first-run setup has it in the configuration file,
next to the signing key.

### Rotating the signing key

`CRONOS_SIGNING_KEY_PREVIOUS` is a comma-separated list of keys that are
verified against and never signed with, so a rotation is a rolling change
rather than an outage. Without it, replacing the key invalidates every token in
every host application at the instant it takes effect — which is an outage in
somebody else's product, caused by our housekeeping, and the reason a key that
cannot be rotated gently is a key that never gets rotated at all.

```bash
# 1. The new key signs; the old one is still honoured.
CRONOS_SIGNING_KEY="<new>"
CRONOS_SIGNING_KEY_PREVIOUS="<old>"
```

Roll that out. From the moment the last replica has it, everything minted is
signed by the new key and everything already in the wild still verifies.

```bash
# 2. After 24 hours — token.MaxLifetime, the longest any token can live.
CRONOS_SIGNING_KEY="<new>"
# CRONOS_SIGNING_KEY_PREVIOUS unset
```

Nothing signed by the old key can still be valid by then, because `Mint` would
not have issued it: 24 hours is the ceiling on every token cronos produces.
Waiting is what makes the second step safe, and skipping it is the outage the
first step existed to avoid.

Two things do not wait out. **Sessions and share links** are the tokens
that are held longest in practice, and they are bounded by the same 24 hours.
And a key retired here still has to be a real key — one under 32 bytes is
refused at boot rather than ignored, because a weak key on the way out is a
weak key.

### Rotating the secrets key

The same shape, with one difference: stored secrets are sealed again rather than
waited out. Every instance that starts with a previous key reseals whatever that
key sealed, and says how many in its startup line.

```bash
# 1. Roll out the new key as a previous one, so every replica can open what
#    the new key will seal. Nothing is resealed yet.
CRONOS_SECRETS_KEY="<old>"
CRONOS_SECRETS_KEY_PREVIOUS="<new>"

# 2. Swap them. The first instance to start reseals everything under <new>;
#    the rest can still open both.
CRONOS_SECRETS_KEY="<new>"
CRONOS_SECRETS_KEY_PREVIOUS="<old>"

# 3. Once every instance runs step 2, drop the old key.
CRONOS_SECRETS_KEY="<new>"
```

A single instance can go straight to step 2. A key replaced without step 2 is
the failure worth knowing the look of: startup logs every secret no configured
key can open, by project and name, and each has to be set again.

The definitions directory is not state. It is a bootstrap: once the store holds
anything, the directory is not consulted again.

## Restoring, and proving you can

A backup nobody has restored is a hypothesis. The drill, in full:

```bash
# 1. Restore into an empty database.
psql "$RESTORE_DSN" < backup.sql

# 2. Point a cronosd at it with the real signing key, on a port nobody uses.
CRONOS_STORE_DSN="$RESTORE_DSN" CRONOS_ADDR=:9999 cronosd

# 3. It must reach ready, which proves the schema is the one this build knows.
curl -sf localhost:9999/v1/ready

# 4. And a report must render, which proves the definitions came back whole.
curl -sf -X POST localhost:9999/v1/reports/<a-real-report> \
  -H "authorization: Bearer $(cronos-token -audience portal -role viewer …)" \
  -d '{}'
```

Step 4 is the one that matters. A database that restores and a product that
serves are different claims, and only the second is the one anybody is asking
about.

Take the backup with a `pg_dump` no newer than the server you will restore
into. A newer one writes settings an older server rejects — 17 began emitting
`SET transaction_timeout`, and Postgres 16 refuses the whole file on it.

`scripts/live-restore.sh` runs all four on every push, against a real Postgres:
it stands a deployment up, backs it up, **drops the original**, restores into an
empty schema, and renders the same report out of it — comparing the number, not
just the status code. A drill nobody runs is a drill that drifts, and what
drifts is the schema: a migration that adds a NOT NULL column with no default
breaks a restore and nothing else, because the forward path keeps working
perfectly and the failure waits for the day the backup is the only copy left.

## Adding people

Two ways, and the first is the one to use.

**An invitation.** `POST /v1/people` with an email, a name and a role and *no*
password. Nothing is created: a single-use secret is mailed to them, and the
account comes into being when they set a password only they have ever seen.
Needs `CRONOS_SMTP_HOST`, `CRONOS_SMTP_FROM` and `CRONOS_PORTAL_URL`; the portal
asks whether they are set and offers the choice only where they are.

**A password you choose.** The same endpoint with a password. The account exists
immediately and somebody other than its owner knows its credential — which then
lives in whatever carried it, a chat message or a ticket or a sent folder, known
to at least two people from the moment it exists. Kept because a deployment
without a mail relay has to be able to add its second administrator somehow, and
because the first one is created by `cronos-user` the same way.

The invitation's secret is 256 bits from `crypto/rand`, stored as a SHA-256 hash
and never in the clear, spent by the `UPDATE` that accepts it, and dead after a
week. It travels in the link's **fragment** — after the `#` — which a browser
sends to no server, so it is not in the portal's access log, its CDN's, or a
`Referer` header. `GET /v1/auth/invitation` answers the same for expired, spent
and never-issued, because that endpoint has no session by design and telling
them apart would say which addresses somebody is onboarding.

Rows are swept hourly: unusable ones as soon as they expire, accepted ones after
thirty days, by which point the audit log is the record and what is left here is
an address kept by accident.

```bash
./scripts/live-invite.sh
```

Runs a real SMTP server and a real database, invites somebody, reads the message
out of the mailbox, follows the link, and then checks the two things that matter
most: that the link does not work twice, and that replaying it changes nothing.

## Forgetting a password

Until recently there was no way back. `cronos-user` creates accounts and
deliberately will not reset one, so the answer to the commonest support request
in software was a shell on the server and a bcrypt hash written by hand — an
outage for the person, and a standing reason for somebody to keep a production
DSN on a laptop.

**Forgot your password?** on the sign-in page, where the deployment can send
mail. It is absent where it cannot: a link that turns into "no mail server is
configured" is a promise made to somebody who is already locked out, so
`/v1/auth/methods` says whether a reset is possible at all and the page asks
before offering.

Five things decide whether it is safe, and each is asserted by
`scripts/live-reset.sh`:

- **Asking says nothing.** The answer is identical for an address with an
  account, one without, a disabled account, five links already sent this hour,
  and a mail server that refused — the same words, and sent before any of the
  work, so the time taken carries nothing either. An endpoint that answered
  differently is a way to ask, one address at a time, who a customer's staff are.
- **The secret travels in the fragment**, not the query string. A browser sends
  a fragment to no server, so it reaches no proxy log, no access log and no
  `Referer` header — the same reasoning an invitation link already followed.
- **One use.** The link is spent by the UPDATE that redeems it, so two clicks
  arriving together produce one reset. Every other outstanding link for that
  account is spent at the same time: the second email is still in the mailbox,
  and "ask again, wait for the owner to reset, use the older link" is an attack
  rather than a hypothesis.
- **Every session ends**, in the same transaction as the password. "I cannot get
  in" and "somebody else is in" are the same sentence from outside, and a reset
  that leaves the intruder signed in has recovered nothing.
- **It is not a way around a second factor.** No session is handed back — signing
  in afterwards still asks for the code. A reset proves control of a mailbox,
  which is the exact thing a second factor exists because it is not enough.

An hour, not renewed, and asking again is free. Rows are pruned an hour after
they are finished with, by the same sweep that clears invitations.

## A definition this build will not accept

Two things decide what happens, and they used to be one.

**At publish**, a definition is validated and refused where the person who wrote
it can still see it — and a schedule is parsed by the same function that arms
it, rather than by a second rule kept in step with the first. That arrangement
is what produced the bug: the core is standard library only, so it could count
five fields in a cron expression and check that a timezone resolves, and the
parser that actually has to arm the schedule ran at startup. Everything the two
disagreed about published with a 200. `0 25 1 * *` is five fields, is hour
twenty-five, and is a plausible typo for a monthly job at six; `Europe/Berln`
was checked for being non-empty and never for existing. The
running instance carried on perfectly well — a schedule is parsed when the
process starts, not when it is stored — and then the next restart found a
schedule that would not arm and refused to start at all. Anybody who could edit
could take the whole deployment down with a typo, days in advance, and the
outage would land on a deploy that looked like it broke something.

The two fields that were reachable this way are closed. A datasource's DSN is
not checked at publish and deliberately so — a warehouse being unreachable is
not a reason to refuse a definition — but neither is it fatal: `sql.Open` is
lazy, so a bad one costs the reports that read it rather than the process. A
delivery channel nobody registered is the same shape, failing the run that uses
it, where the schedule's alert address is there to say so.

**At startup**, a stored definition this build will not accept is skipped rather
than fatal. Adoption is still all or nothing on the ordinary path; this is the
fallback when that refuses. It matters because validation gets stricter and the
store outlives any one build, so a definition published under laxer rules
becomes, one release later, a process that will not start — and with the API
down, the only way to remove it is a prompt on the database. That is the shape
of every unrecoverable failure: fixing the broken thing needs the broken thing.

A **datasource** this build cannot open is the same, and was the last one open.
`driver: mysql` was accepted by validation long before any MySQL driver was
registered, so an editor could publish one, get a 200, and take the deployment
down at its next start. MySQL is registered now — the dialect, the registry and
the federation mount had all been built, and the feature was a blank import away
from working — and a source this build still cannot open is skipped. Reports
that read it fail with a message naming it; reports that do not keep working.
The reason names the source and the driver and **not** the DSN, which used to be
printed on the reasoning that it says `${secret:…}` where the password goes:
true for a definition using a secret reference, false for an inline password,
which is allowed and is what a first deployment writes.

It is not quiet, which was the real fear behind refusing:

- every refusal is logged at error, naming the definition and why
- `cronos_definitions_refused` counts the ones not being served at all
- `cronos_schedules_unarmed` counts the ones stored that will never run
- `cronos_datasources_unavailable` counts the sources that would not open

All three should be zero. When they are not, the deployment is up, the other
definitions are being served, and the bad one can be deleted and republished
through the API. `scripts/live-typo.sh` drives exactly that, including the
repair.

`cronos_federations_mounted` is the fourth number here and the only one that is
not a failure. It counts the query engines held open over other people's
databases — a deployment that joins a warehouse to a lake mounts one and keeps
it, so zero is what a build that cannot federate reports rather than what a
healthy one does.

What matters is that it settles. Mounts are cached per set of sources, so a
number that climbs means datasets are mounting per query instead of sharing a
mount, and the first anybody hears of that otherwise is a connection limit
reached on a database this deployment does not operate.

## Ending sessions

A portal token is signed and stateless: nothing is written when one is minted,
so there is no list of sessions to show and no way to end one and keep another.
The account page used to offer "sign out everywhere else" over a list of devices
and cities that were invented in the browser — a control that did nothing beside
data that was not true.

What replaced it is one timestamp per account, in `cronos_sessions_cut`. Every
request already asks whether the account is still active; it now also asks when
its sessions were cut, and refuses any token minted before that. `POST
/v1/auth/sessions/end` draws the line and hands the calling browser a fresh
token dated at it — so the person who pressed the button stays signed in and
every other machine is signed out.

The line falls on the **next second boundary**, not on the current instant. A
token's `iat` has second granularity, so a line drawn part-way through a second
cannot be told from a session minted earlier in that same second — driving it
with two real browsers found exactly that, and rounding up removes the ambiguity
instead of narrowing it. The replacement token's `iat` is therefore up to a
second in the future, well inside the 30 seconds of skew every token is already
verified with.

It takes effect within about five seconds, which is how long the standing answer
is cached — the same trade already made for disabling somebody.

```bash
./scripts/live-sessions.sh
```

## Two-factor authentication

TOTP, RFC 6238, against any authenticator app. Enabled per account by its owner;
there is deliberately no path by which an administrator enrols, inspects or
removes somebody else's — enrolling for another person is meaningless, they hold
the phone, and removing one is exactly what a social-engineering call asks for.

The portal has shown an enrolment wizard since before there was a server to
enrol against. It accepted any six digits, the QR code beside it was noise with
finder squares drawn in the corners, and the recovery codes were generated in
the browser and stored nowhere. An account could finish that wizard and be
marked as protected by a secret that existed in no app anywhere — which is worse
than offering nothing, because its owner then picks a weaker password.

What is enforced now:

- **Enrolment is proved.** Nothing is switched on until a code computed from the
  stored secret comes back. `confirmed_at` is NULL until then and `Protected`
  reads it, so an abandoned enrolment protects nothing and is replaced by the
  next attempt.
- **A code is spent.** It is valid for a whole thirty-second step, long enough to
  be read off a shoulder or a screenshot. The step is recorded, and the check is
  inside the `UPDATE` — two sign-ins racing with one stolen code let one in.
- **The secret is write-once.** Readable while enrolment is in progress, so a
  reloaded page can show the QR again, and never afterwards. An endpoint that
  hands it back turns a stolen session into a permanent second factor of the
  attacker's own.
- **Turning it off takes a code**, or a recovery code. Without that, a stolen
  session strips the factor off the account it stole at the moment the factor is
  all that is left.
- **Recovery codes are passwords.** Ten, from Crockford's alphabet so nothing is
  misread, shown once at confirmation, stored as SHA-256 hashes, spent by the
  `DELETE` that checks them, and deleted with the factor.

Sign-in sends the password and the code together. A two-step exchange would need
a challenge that says "this password was right", and that challenge is a
credential to steal, expire, rate limit, and — worst — a way to learn which
accounts have a factor by watching which ones issue one. Instead, an attempt
with the password alone against a protected account answers `{"factorRequired":
true}`, which is only ever said to somebody who already proved the password.

The two steps have **separate rate limits**, which a live run forced: they shared
one, so three mistyped codes locked somebody out of their own password. The
password limit stays tight because password lists are long; the code limit is
looser because the legitimate retry is common and guessing six digits is
hopeless at any rate a person would tolerate.

```bash
./scripts/live-2fa.sh
```

Enrols against a running server and computes every code independently, in
Python, from the `otpauth://` URI — because a test that checks cronos against
cronos passes just as well when both halves are wrong, which is how the old
wizard shipped. It takes about forty seconds: most of that is waiting for the
sign-in rate limit to refill, which is the limiter working.

## Checking the portal itself

```bash
./scripts/live-portal-2fa.sh
```

Starts a server on a fresh database, starts the portal against it, and drives
two-factor enrolment through a real browser — computing every code in Node
rather than asking cronos what to type.

It exists because the type checker, the linter and the API checks all passed
while the enrolment wizard was rendering *inside* the account page, between the
password and the sessions, with two sets of Back/Continue on screen; and while
two sibling panels were keyed by the same counter, so React was quietly
discarding one. Neither is a thing any of those tools can see.

## The first run

A fresh install has a database, a server and no accounts. Until there was a
`/setup`, the only way to create the first one was `cronos-user` on the machine —
fine for somebody with shell access, impossible for anybody handed a URL.

Open the portal. It offers to set the deployment up, takes an email, a password
and the names of the first organisation and project, and signs you in as an
account that administers both the deployment and that project.

It is the most dangerous endpoint in the product, so:

- It is open only while **no account exists at all** — not "no administrator",
  no account, anywhere. The first success closes it and nothing reopens it short
  of emptying the users table.
- The check happens inside the write, and the write is one transaction in the
  database — a marker row with a fixed key, inserted alongside the account and
  the grant. Two people sent the same URL create one administrator; so do two
  cronos processes brought up against one empty database before anybody has the
  address, which a mutex in one process could not have managed. A losing request
  writes nothing at all, so the address it used is not consumed.
- An upgrade is not a first run. Deployments that predate the marker row have
  accounts and no marker, so the check counts them too — without that, every
  upgrade would offer its next visitor a deployment administrator.
- It needs a store. A file-backed deployment has nowhere to keep an account, so
  the page is not offered rather than offered and broken.
- There is no token in the log and no environment variable to unlock it. Both
  are things people leave switched on.

The names you type become identifiers — "Acme Logistics" is stored as
`acme-logistics` — because they are half of every tenancy check and part of a
path when definitions live on disk. A single-project process adopts the name it
is given at that moment; one told what to serve by `CRONOS_PROJECTS` keeps what
it was told, and says so in the log if a first run names something else.

```bash
./scripts/live-setup.sh
```

## Administering the deployment

A tier above organisations, for whoever runs the servers. **Settings →
Deployment**, visible only to an account that holds it.

It can list every tenant and every account, **create the first account of an
organisation that has none**, move somebody from one organisation to another,
turn access off anywhere, and grant or revoke itself.

Creating one names the organisation and project, which is the single thing no
project administrator may do — `/v1/people` always creates into the caller's own
project. The password is chosen rather than emailed: an invitation is addressed
to a project's own people by somebody who works with them, and this is a
deployment operator standing up a customer who has no account, no project and
nobody to invite them yet.

It **cannot read any project's data**. Opening a report, running a query or
seeing a dataset still requires membership in that project — `Principal.Platform`
is deliberately absent from `CanRead`, `CanEdit`, `CanAdminProject` and
`CanAdminOrg`, and there is no route under `/v1/platform` that returns a row of
anybody's warehouse. That is what makes a leaked platform credential a
control-plane problem rather than every customer's data at once. Support that
needs to see what a customer sees adds itself to that project, and the audit log
records that it did.

Somebody without the permission is answered **404**, not 403: a "you may not"
would confirm to anybody probing that the tier exists and that some account
holds it.

The last administrator cannot be revoked. A deployment with none cannot make
another over HTTP, because the endpoints that grant it require the permission
being granted. The way back is the command line:

```bash
cronos-user -dsn "$CRONOS_STORE_DSN" -email ops@acme.example -platform
```

It grants the permission to an account that already exists and asks for no
password: the account being rescued is somebody else's, and a command that reset
their password in order to grant a permission would lock its owner out to let
them back in. On a new account, `-platform` alongside the usual flags creates
and grants in one go — which is what it says here and, for a while, not what it
did: the grant used an ID the creation had not handed back, so it failed with
"no such person" after the account was already written, and the command exited 1
having half done the job.

`-if-empty` does nothing if the deployment already has an account. It is for a
provisioning script that runs on every start rather than once by hand — a
container's entrypoint, or `scripts/dev.sh` in this repository — where the
second run should be a no-op instead of an error the script has to tell apart
from a real one. There is deliberately no `-revoke`: removing it is the
API's job, where the guard against taking the last one lives. Revoking anybody
else ends their sessions in the same transaction, because the permission travels
in the token and would otherwise outlive the revocation by up to eight hours.

Every cross-tenant action is audited under its own `platform.*` prefix, so "who
reached across tenants, and when" is a question the log answers directly.

## Requiring a second factor of everyone

**Project settings → Security**, per project, by a project administrator.

The flag was never the hard part. What made this wait is that somebody with no
second factor cannot enrol without signing in and cannot sign in without
enrolling — so refusing the sign-in locks a team out of its own reporting on the
afternoon it is switched on, and puts an administrator on the phone being asked
to turn a second factor off. That is the exact call a second factor exists to
make suspicious.

So nobody is refused. Somebody without one signs in normally and gets a session
that reaches the enrolment routes and **nothing else** — every other route
answers 403, and the portal shows the wizard instead of a shell of refusals.
Finishing it hands back an ordinary session in the same response, so they are not
asked to sign in again thirty seconds after proving a password and a code.

The gate is an allow-list wrapped around the whole API rather than a check per
handler, and the direction matters: a route added tomorrow is refused to these
sessions until somebody deliberately lists it. A deny-list would let every new
route through and nobody would be looking.

Turning it on does not touch sessions that already exist, including the one that
turned it on — the requirement bites at the next sign-in. The panel shows how
many people have one before you switch it, because "12 people, 4 without" is the
whole decision.

```bash
./scripts/live-require-2fa.sh
```

## The live checks

`scripts/live-*.sh` drive a running cronos the way a person or a browser would.
Between them they have found around a dozen defects no unit test could: a QR code
that encoded nothing, a session cut that spared the phone it was meant to end, a
chart that compiled to `GROUP BY 1` against a database that reads the `1` as a
constant, an enrolment wizard rendering inside the account page, and one
organisation's report catalogue shown to another organisation's administrator
out of a browser cache that nothing ever emptied.

| Script | What it drives | Needs |
|---|---|---|
| `live-setup.sh` | first run, platform administration, the CLI recovery path | go |
| `live-sessions.sh` | ending every other session | go |
| `live-2fa.sh` | enrolment and sign-in, with codes computed in Python | go, python3 |
| `live-require-2fa.sh` | turning the requirement on, and the enrolment-only session | go, python3 |
| `live-invite.sh` | inviting somebody and reading the mail | a mail server |
| `live-drain.sh` | SIGTERM in the middle of a burst of eight hundred | go, typst |
| `live-disconnect.sh` | hanging up on a slow report, watched from `pg_stat_activity` | go, Postgres, psql |
| `live-scheduler-stalls.sh` | a scheduler that stops inside a process that stays healthy | go |
| `live-leader.sh` | three replicas all armed, one scheduling, and failover | go, typst, Postgres |
| `live-resume.sh` | resuming a partly delivered burst, without sending anybody two | go, typst, Postgres |
| `live-restore.sh` | the restore drill below, end to end | go, Postgres, pg_dump |
| `live-boundaries.sh` | row scope, audiences, tenancy, forged tokens, share links | go |
| `live-access.sh` | assigning people and groups to a report, on every path that opens one | go |
| `live-datasources.sh` | connecting a second and third datasource while the server runs | go |
| `live-projects.sh` | one process serving two projects, and a session moving between them | go |
| `live-failover.sh` | the definition store going away and coming back | go, podman |
| `live-sso.sh` | a whole OIDC sign-in and single log-out | Keycloak |
| `live-sqlserver.sh` | a report against SQL Server | Azure SQL Edge |
| `live-mysql.sh` | a report against MySQL | MySQL 8 |
| `live-portal-2fa.sh` | the same enrolment, through a browser | bun, chrome |
| `live-handover.sh` | one browser, two people, two organisations | bun, chrome |
| `live-reset.sh` | forgetting a password and getting back in | a mail server, bun, chrome |
| `live-typo.sh` | a bad definition that used to stop the process starting | go |
| `live-upgrade.sh` | two versions against one database, through a migration | go, podman, git |
| `live-update.sh` | a server built as an older release finds, proves and offers the newest one; a tampered mirror is refused | go, python3, GitHub |

All of them run in CI on every push. Six share a job and take about a minute,
`live-disconnect.sh` runs beside the Go tests because it wants the same
Postgres; SQL Server, Keycloak and the browser suites have their own, because a
1.7 GB image or a two-minute realm setup should never be the reason a typo takes
ten minutes to fail.

Two of them ran nowhere but on the machine of whoever remembered, for a while,
which is how `live-sso.sh` came to be asserting things about a stale Python
server left behind by an earlier run. It now refuses to start if anything is
already listening on its ports — a check that quietly talks to the wrong server
is worse than one that stops.

A script that finds a server already listening uses it and leaves it alone, so
CI's service containers work without the script knowing it is CI. The exception
is `live-sqlserver.sh`, which needs telling: set `CRONOS_SQLSERVER_RUNNING=1`.
Without it the script starts its own Azure SQL Edge and removes it afterwards —
Edge because it is the SQL Server engine and the only one of the family that
runs on arm64, where `mssql/server:2022` is amd64 and segfaults under emulation.
Both paths are exercised: the ten assertions include `@p1` binding where the
compiler expects, `DATEADD`/`DATEDIFF` bucketing months the way a person would,
and a `DECIMAL` arriving as a number rather than as bytes.
Locally it starts Azure SQL Edge instead, because `mssql/server:2022` is amd64
and segfaults on an arm64 laptop under emulation — the same engine either way.

## Development

```bash
./scripts/dev.sh
```

The API on 8080 and the portal on 5173, **connected**, over the demo
definitions and the demo warehouse — and already set up. It seeds an
administrator into `.dev/cronos.db` before the API opens its listener and prints
what to sign in with:

```
│ cronos dev
│   api    http://localhost:8080
│   portal http://localhost:5173
│   sign in  dev@cronos.local / cronos-dev-password
│   reports  demo/definitions over demo/seed.sql, already published
│   accounts in .dev/cronos.db — delete it to start over
```

So a fresh clone is two commands from a report with real numbers in it, and the
credentials are the same on every machine, which means they can be written down
here. `CRONOS_DEV_EMAIL` and `CRONOS_DEV_PASSWORD` change them. Delete `.dev/`
to start over.

The account is created by `cronos-user -if-empty -platform`, the same command an
operator runs on a real install, against the same store the API is about to
open. Nothing about the server is relaxed for development: the portal signs this
account in through the ordinary password path, there is no development bypass to
leave switched on by accident, and the only reason the password can be published
is that it belongs to a gitignored SQLite file on one laptop.

`-if-empty` is what makes it safe to run on every start: a store that already
has accounts is somebody's work and is left alone. A store this script seeded
before is its own, and it repairs it — an account somebody deleted comes back on
the next start, with the password untouched.

It did not used to connect. The script started both halves and never told the
portal where the API was, so it ran on sample data beside a server nobody was
talking to — and every part of cronos that needs an account was invisible in
development: signing in, signing out, setup, invitations, second factors, the
people list, the deployment tab. `CRONOS_ORIGINS` had always allowed the portal
to call the API; nothing ever told the portal to.

That is worth naming as the cause rather than a detail. It is how a two-factor
wizard that accepted any six digits and a device list invented in the browser
both survived: anybody running the development command saw the sample portal,
where neither was ever shown.

```bash
./scripts/dev.sh --setup
```

The first-run setup instead, which is a real page with real consequences: the
organisation it names is the one the deployment adopts. It used to be what every
fresh clone got, and that was the wrong default — a form to fill in before the
first report, different credentials on every machine, and nothing that could be
documented. It is worth seeing deliberately, which is what this flag is for.

```bash
./scripts/dev.sh --samples
```

Sample data and no server, which is what the browser suites exercise and what
makes the interface workable before a server exists. Still available, no longer
the default.

```bash
bun run --cwd apps/portal walk
```

Walks every page of a connected portal, reporting console errors and any API
call that did not answer 2xx. The first time it ran it found that the Reports
page — the landing page of the product — had no live path at all.


