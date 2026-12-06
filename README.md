# cronos

A report engine and repository. Definitions are files, queries are governed,
and a report can be embedded in someone else's application.

Licensed under the [Business Source License 1.1](LICENSE) — internal
production use is unrestricted; offering cronos itself as a service to third
parties needs a commercial licence. It converts to Apache 2.0 on 2030-08-10.

## Run it

```bash
make setup          # verify the toolchain, install dependencies
make dev            # the API and the portal together
```

There is nothing to set up. `make dev` seeds an administrator into a gitignored
SQLite file and prints it — `dev@cronos.local` / `cronos-dev-password` — so the
portal on http://localhost:5173 opens on the sign-in page rather than a form,
and the demo serves `demo/definitions` over `demo/seed.sql`, so there is real
data behind the first report you open. Besides the billing and parcel-network
reports it carries four a business would recognise — sales performance, a
management P&L, customer service and people — which between them use nearly every
chart type cronos draws.

```bash
export CRONOS_SIGNING_KEY="development-key-at-least-32-bytes-long"
# The key a host application is given. It signs embed tokens and nothing else.
export CRONOS_EMBED_KEY="development-embed-key-32-bytes-long"
CRONOS_DEFINITIONS=demo/definitions CRONOS_SEED=demo/seed.sql go run ./cmd/cronosd

# What a host application's backend does, with the embed key:
TOKEN=$(go run ./cmd/cronos-token -scope customer_id=c-1 -report billing-summary)

curl -s -X POST localhost:8787/v1/embed/reports/billing-summary \
  -H "Authorization: Bearer $TOKEN" -H 'content-type: application/json' \
  -d '{"filters":{"period":{"op":"between","values":["2026-01-01","2026-12-31"]}}}'
```

Change `-scope customer_id=c-2` and the same report returns a different
customer's invoices. Drop `-scope` and it returns none — see
[docs/tenancy.md](docs/tenancy.md).

For people who each read a different slice — by location, organization,
department, or their place in the org chart — `make rls-sample` signs in seven
of them over the same dashboard, on any of the six databases cronos reads. See
[demo/row-level-security](demo/row-level-security/README.md).

## Embedding a report in your application

A report goes into another application as one element, `<cronos-report>`, and
the cronos server serves that element itself — so a front end loads it from the
server it talks to and installs nothing.

**Any front end, no build step:**

```html
<script type="module" src="https://reports.acme.com/v1/embed/cronos-embed.js"></script>

<cronos-report
  endpoint="https://reports.acme.com"
  token="…from your backend…"
  report="billing-summary"></cronos-report>
```

**React**, with [`@cronos/react`](packages/react/README.md), which loads the
same element from `endpoint` and adds props, callbacks and types:

```tsx
import { CronosReport } from '@cronos/react'

<CronosReport endpoint="https://reports.acme.com" token={token} report="billing-summary"
  onError={(e) => toast(e.message)} />
```

**The token comes from your backend**, signed with `CRONOS_EMBED_KEY`. It names
one report and the rows this user may read; the browser can neither read it
nor change it. The whole of it is thirty lines in any language —
[`integrations/token.ts`](integrations/token.ts):

```ts
const { token, expiresAt } = mintEmbedToken(process.env.CRONOS_EMBED_KEY, {
  org: 'acme', project: 'finance',
  subject: session.user,                       // who, in your application
  report: 'billing-summary',
  scope: { customer_id: customerOf(session) }, // decided here, never by the browser
})
```

Both of the above are runnable, with that backend, in
[`integrations/`](integrations/README.md):

```bash
./scripts/live-integrations.sh     # builds, starts cronosd and the host, drives both in Chrome
```

What keeps it safe, and what each part is for:

| | |
| :--- | :--- |
| **Two keys** | `CRONOS_EMBED_KEY` is the only key a host application is given. It signs embed tokens and nothing else: cronos refuses it for a portal session, so a host that leaks it has leaked reports its own users could already read, not the deployment. `CRONOS_SIGNING_KEY` never leaves cronos. |
| **Short tokens** | Fifteen minutes in the examples, twenty-four hours at most — refused past that whoever signed it. The page asks its backend for the next one before the last runs out. |
| **One report, one scope** | A token is pinned to a report and a row scope. A filter narrows what it allows and can never widen it; a copied token opens what that user was already looking at. |
| **An allow-list, not `*`** | `CRONOS_ORIGINS` names the host's origin exactly. The element and the API both answer through it. |
| **A policy on the host page** | `script-src` and `connect-src` naming the cronos server, nothing inline. Both examples run under one. |
| **No iframe, no `innerHTML`** | The element is a shadow root in your page, built from nodes and text. A customer's name is data from whoever signed up, and it stays text. |

The longer account is in [packages/embed/README.md](packages/embed/README.md),
and what an operator sets is under "The embed element" and "The embed key" in
[docs/deploying.md](docs/deploying.md).

## Publishing definitions

Set `CRONOS_ADMIN_KEY` and the management API is mounted. Without it the server
is read-only and the endpoints do not exist — an endpoint that only ever says
no is one somebody will spend an afternoon probing.

```bash
curl -X POST localhost:8787/v1/definitions \
  -H "Authorization: Bearer $CRONOS_ADMIN_KEY" --data-binary @report.yaml
# {"kind":"Report","name":"billing-summary","version":"sha256:85574a696982"}
```

Publishing validates before it stores, and it goes as far as compiling every
block: a field the dataset does not publish, a filter bound to a column nobody
has, a report reading a dataset that does not exist. Each of those otherwise
fails identically at 6am in the middle of a burst.

Then it asks the database. Every block is prepared against the source it will
actually read — a parse that resolves every name and every type, touching no
rows and holding no lock — because compiling cannot see a column the warehouse
does not have, a permission the connection lacks, or a date grain over a column
stored as text, which works on SQLite and MySQL and is a type error on the
Postgres it was written for. A warehouse that is unreachable is not the
definition's fault and does not refuse the publish: a deployment whose database
is down should still be able to fix the report waiting for it.

The version is the document's content hash, so republishing unchanged bytes
returns the same one and a run record naming a version can be replayed against
exactly what produced it. Previous versions are kept under `.versions/`, and
deleting a definition does not remove them — a run that used it must still be
reproducible.

Changes are live immediately; there is no restart.

By default definitions are files, because a definitions directory is somebody's
git repository and a publish is a commit they can review. Set `CRONOS_STORE_DSN`
and they go to a database instead, which is what makes management
multi-tenant: every statement is scoped by organization and project taken from
the caller's identity, never from an argument. The file store holds one project
and refuses a principal acting anywhere else, rather than serving it to whoever
asks.

A password never appears in a definition. The format carries a reference —
`${secret:warehouse_password}` — and it is resolved where the connection is
opened, from a file in `CRONOS_SECRETS_DIR` if there is one and from
`CRONOS_SECRET_<NAME>` otherwise. Files first, because an environment variable
is visible in `/proc` to anything running as the same user and appears in a
crash dump. A reference nothing can supply stops the server at startup, naming
what was missing, rather than becoming a connection error at six in the
morning; and the resolved value exists between the resolver and `database/sql`
and nowhere else — not in the management API's copy, not in a log line.

One process serves one project. `CRONOS_PROJECTS=acme/finance,globex/ops`
serves several — definitions under `$CRONOS_DEFINITIONS/<org>/<project>`, a
database store, and a runtime each — with every handler resolving its project
from the caller's own token. One process per project remains the stronger
isolation and is still the default; see [docs/tenancy.md](docs/tenancy.md).

## Operating it

Running it is [docs/deploying.md](docs/deploying.md): the image, what has to be
set, the probes, the alerts worth having, and a restore drill that ends by
rendering a report rather than by the database coming back.

`/v1/health` is liveness: this process is running, do not restart it.
Unconditional on purpose — a liveness probe that fails because a database is
unreachable restarts a healthy process and does not fix the database.

`/v1/ready` is readiness, and it asks. The store is required; a process that
cannot reach it cannot publish, sign anybody in or record a run. Datasources
are not: one warehouse of four being unreachable leaves three-quarters of the
reports working, so the answer is `degraded` and still 200 — taking the
instance out of rotation would fail those too. Probes are cached for a few
seconds, because a readiness check every second from each of several load
balancers, each opening a connection to every warehouse, is a denial of service
performed on your customers' databases.

`/v1/metrics` is Prometheus exposition: requests by route and status, how long
they took, and runs and deliveries by result — the last of which has no other
source, since a burst that failed at 06:00 is over by the time anybody looks.
Labelled by route and never by path: a path carries a report name, and one
series per report is one series per customer of your customer.

Run history grows without bound. `CRONOS_HISTORY_RETENTION=2160h` prunes daily;
unset keeps everything, because how long a business must be able to show what
it sent its customers is a legal question with a different answer in every
jurisdiction, and answering it on their behalf is not this product's job.

Every read, publish, delete, share and sign-in is recorded — who, in which
project, against what, and whether it was allowed. Refusals too: an audit that
only shows what succeeded answers the wrong half of every question. A read
records the row scope it ran under, because "somebody read a report" is not the
question anybody asks; "which customer's rows went to whom" is. It goes to the
log by default (`CRONOS_AUDIT=off` to stop it), because every deployment
already collects, indexes and retains stdout — and a commercial sink registered
at build time wins over it. Each entry carries the id of the request that
caused it, so the audit and the request log are one story.

The schema is versioned and forward-only. Each migration runs once, inside a
transaction, and records itself in the same transaction — so a failure halfway
leaves the database where it started, and a database migrated by a newer cronos
is refused rather than written to by an older one.

With both configured, the store is the truth once it holds anything, and the
directory is the bootstrap: an empty store adopts it whole, and from then on
what runs is what the store holds. That is what makes editing in the portal
safe — an edit is not reverted by the next deploy, and a definition deleted
through the API does not come back because its file is still on disk. The
startup log says which happened, so a file you changed and a server that
ignored it is a line you can read rather than a mystery.

The SQL store runs against both, and is tested against both. SQLite for the
logic — tenancy, versioning, history — and a real Postgres in CI for what
SQLite cannot show: `BLOB` is not a type Postgres has, a boolean column
declared `INTEGER` does not scan into a Go `bool`, and neither of those is
visible until a Postgres runs the same code.

```bash
CRONOS_POSTGRES_DSN=postgres://…  go test ./internal/adapter/store/sql/
```

Without the variable those tests skip, loudly. A skip that reads like a pass is
how the gap survived.

## Datasources

A dataset's parameters are editable in the portal — name, type, whether it is
required, a default, and for an enum the values it permits. They were carried
through an edit before they were modelled, so a parameterised dataset survived
being opened and saved and could only be created by editing the file, which
made the portal a second-class way to author exactly the datasets that need the
most care.

A dataset names the sources it reads, and that is where its rows come from:

```yaml
spec:
  sources:
    - ref: warehouse
```

Each datasource is opened once, with its own pool bound, its own statement
timeout and its own row cap — somebody else operates that database and decided
what a reasonable answer from it looks like. Once at startup for the sources a
deployment boots with, and once on publication for a source connected through
the portal afterwards: a project's second warehouse is a form, not a deploy.

A source this build cannot open — a driver it has no import for, a
`${secret:…}` nobody set — is named in the log and counted for
`cronos_datasources_unavailable` rather than stopping the server. The reports
that do not read it keep working, and the one that does fails with a message
naming the source. Refusing to start would mean one publishable definition
could take a deployment down at its next restart, with the API down and the
only way to remove it a prompt on the database.

The pool defaults to sixteen connections, kept idle rather than churned, and
retired after thirty minutes. All four are overridable per source, and all four
have defaults because the alternative was database/sql's — the first of which
is unlimited. Bounding it made cronos faster, which is the ordinary result:
measured against Postgres, throughput at sixty-four concurrent renders went
from 889/s to 2,008/s and p50 from 62ms to 31ms, because unbounded concurrency
against a database is congestion rather than parallelism.

A burst's worker count follows the machine too, bounded between four and
thirty-two: eight on every host was a fifth of the throughput unused on fifteen
cores, and four typesetters per core on a two-core container. Measured, the
demo's thousand statements went from 315 a second to 666.

Nothing caches, and that is a finding rather than an omission. A report against
a real Postgres is five milliseconds — a cache would save less than the hop
that delivers it, in exchange for the one property a reporting tool cannot
trade, which is that the number on the page is the number in the warehouse. A
deployment whose queries are slower than that wants an index on their side or a
materialised view in the dataset, not a stale copy on ours.

`make load` is the harness all of those numbers came from.

The row cap **refuses** rather than truncates. A report that quietly stopped at
a million rows is a wrong answer presented as a right one, and the reader has
no way to tell.

A dataset naming two sources is a join across databases and needs
`-tags duckdb`. Without it the error says so, rather than failing to find a
driver.

With no datasources defined, every dataset reads `CRONOS_DSN`. That is the
development path, and it stays because a demo needing four YAML files before it
shows a number is a demo nobody runs. It ends at the first source a project
connects: from then on a dataset naming a source that is not there is an error,
rather than a quiet read of the development database.

## The portal, on real data

With no `VITE_CRONOS_API` the portal runs on **sample data** — which is what
makes the interface workable before a server exists, and what every browser
suite exercises. Connected, it shows real numbers.

```bash
TOKEN=$(go run ./cmd/cronos-token -audience portal -role editor \
  -org acme -project finance -subject dewi)

cd apps/portal && VITE_CRONOS_API=http://localhost:8787 VITE_CRONOS_TOKEN=$TOKEN bun run dev
```

The mode is announced in the shell rather than inferred. A reporting tool
showing invented figures that look real is the worst thing this product could
do, so "these are samples" is a statement the interface makes.

### Signing in

```bash
export CRONOS_STORE_DSN=postgres://…        # users live in the definition store
echo "correct horse battery staple" | go run ./cmd/cronos-user \
  -email dewi@acme.example -name Dewi -org acme -project finance -role editor
```

Single sign-on is in the enterprise build — OIDC, authorization code with
PKCE, roles mapped from the groups the provider asserts. See
[docs/sso.md](docs/sso.md). The directory is authoritative about who somebody
is; this project stays authoritative about whether they may read it, so an
account that signed in through Okta appears on the People page and is refused
at the next sign-in once somebody turns it off there.

A command rather than a first-run web form: a deployment that shows "create the
first admin" to whoever reaches it is a deployment where the first visitor is
whoever found the port. The password is read from a terminal or piped, never
from a flag — a password on a command line is in the shell history, in the
process list, and in whatever shipped that history somewhere.

Sign-in is rate limited twice: by address, which stops one machine working
through a password list, and by account, which stops a thousand machines each
trying twice against one known address. A rate rather than a lockout — a
lockout is a denial of service anybody can trigger against a real person by
guessing wrong on their behalf. Being throttled reads exactly like a wrong
password, because a different answer would tell somebody the account exists.
Opening a share is limited too: the id is the credential and there is no other,
so that rate is what stands between the id space and somebody enumerating it.
Set `CRONOS_BEHIND_PROXY=1` only where something in front sets
`X-Forwarded-For` — believing it without a proxy keys every limit by a value
the caller chooses, which is not a limit.

A report can be sent from the share panel — rendered once, as the sender, and
handed to the same delivery channels a schedule uses. The panel offers the
channels this deployment has configured and the output profiles this report
actually declares, rather than everything the format supports: offering PDF for
an interactive-only report produced a refusal after somebody had typed eight
addresses. More than fifty recipients is a schedule, which is recorded and
resumable; this is not.

Who has access is managed from Project settings → People, by a project administrator
and nobody else — the list included, because who works here and when each of
them last signed in is a description of your organisation. Adding somebody
means handing them a first password they then change themselves; an emailed
invitation needs a token, a configured channel and a set-password page that
works with no session, and half of that shipped is a link that does not open.

Access is turned off rather than deleted: the row stays, so a run somebody
started in March is still attributable to a person. And it takes effect on
their next request rather than when their session expires — a portal token is
checked against the account it names, cached for five seconds, because
"revoked" that means "revoked by this evening" is not what anybody means on the
afternoon somebody is walked out of a building.

A session lasts eight hours and does not refresh; a token that renews itself is
a permanent credential wearing an expiry. Every sign-in failure reads the same,
and an unknown address costs the same to refuse as a known one — otherwise a
stopwatch tells you who has an account.

The portal never holds the admin key. That is a shared secret a deployment
pipeline has, and a browser is the one place it must not be — anything in a
browser is in a devtools console, a screenshot and a support ticket. It uses a
**portal token**, and the server refuses to accept one for the embed endpoints
or an embed token for the portal's. Real sign-in is not built yet; the
mechanism it will issue against is, and it is enforced now so nothing is open
in the meantime.

## Run history

Set `CRONOS_STORE_DSN` and every burst is recorded: which definition version
ran, what period it covered, and where each document went.

```bash
curl -H "Authorization: Bearer $CRONOS_ADMIN_KEY" localhost:8787/v1/runs/run_1786458499_322e1a57
#   c-1 | file | c-1 | delivered | attempts 1 | 25063 bytes | sha256 4f1c…
```

That is the auditor's question — what did this customer receive, at which
address, after how many attempts — and it is why the version is recorded
alongside: a run naming one can be replayed against exactly the document that
produced it. Each delivery also carries the SHA-256 of the file that went out.
A render is reproducible, so a PDF a customer forwards can be checked against
the record without cronos keeping a copy — see docs/rendering.md.

A run is written when it *starts*. A burst that crashed halfway is precisely
the one somebody needs to look at, and a history that only contains finished
runs is a log of successes. Recording never fails a delivery: a document that
reached a customer has reached them whatever the audit table thinks.

The endpoint is behind the admin key and never the embed token — a run record
names every recipient of a burst.

## Schedules

`CRONOS_SCHEDULER=1` arms them. Off by default, because two instances both
running the same bursts deliver every customer two documents — which one
schedules is a deployment decision, not a default.

```bash
CRONOS_SCHEDULER=1 CRONOS_DELIVERIES=/tmp/out ./bin/cronosd
# armed schedule=monthly-statements next=2026-09-01T06:00:00+02:00
# schedule delivered schedule=monthly-statements period="August 2026" recipients=3
```

It does not catch up. A server down for a week comes back and runs each
schedule once, at its next due time — nobody wants seven copies of last week's
invoices. It does not overlap either: a run still going when the next is due is
skipped and logged, because two bursts of the same statements racing each other
deliver every customer two documents that disagree.

The period comes from the cadence rather than being declared. The span between
the previous firing and this one *is* the period, whatever the cron expression
happens to be, which is what `{{ .run.periodStart }}` and `{{ .run.periodEnd }}`
resolve to.

`onFailure.retries` retries transient failures with exponential backoff.
Permanent ones are not retried: a relay that is down and an address that does
not exist both fail, and retrying the second is three more rejections and a
burst that takes an hour longer to reach the same answer.

Delivery channels register only when configured — `CRONOS_SMTP_HOST` and
`CRONOS_SMTP_FROM` for email, `CRONOS_S3_ACCESS_KEY` and `CRONOS_S3_SECRET_KEY`
for object storage. A channel nobody set up is absent rather than present and
always failing.

## What is here

| | |
| :--- | :--- |
| `internal/core/` | Definitions, validation, query compilation. No external dependencies. |
| `internal/app/run/` | Report → SQL → rows → what a viewer draws |
| `internal/adapter/` | YAML, `database/sql`, the Typst renderer, the HTTP API |
| `internal/adapter/codec/jrxml/` | JasperReports in — the common 80%, and a report of what it refused |
| `internal/adapter/driver/duckdb/` | Federation — one query over a warehouse, a lake and a spreadsheet. cgo, so `-tags duckdb` |
| `apps/portal/` | The authoring UI — React 19, Mantine, Tailwind, PWA |
| `packages/embed/` | `<cronos-report>`, 36.7 KB gzipped, framework-agnostic. Compiled into `cronosd`, which serves it |
| `packages/react/` | A React wrapper for it, 0.9 KB — the element is loaded from the server |
| `integrations/` | Two example host applications, plain JavaScript and React, and the backend that signs their tokens |
| `ee/` | Commercially licensed. Nothing under `internal/core` may import it. |

## Coming from JasperReports

Community Edition was discontinued in January 2024. `cronos-import` reads a
directory of `.jrxml` files and writes cronos definitions — one `Dataset` and
one `Report` each, with identical queries shared rather than copied forty times.

```bash
go run ./cmd/cronos-import examples/jasper           # a report to try it on, over the demo warehouse
go run ./cmd/cronos-import ./jasper-reports          # read yours, print the work list, write nothing
go run ./cmd/cronos-import -datasource warehouse \
  -out ./definitions ./jasper-reports                # do it
```

`cronos-import` ships in both release channels — the Linux archives and the
container image — so an estate does not need a Go toolchain to move.

It carries the query and its parameters, the fields, the grouping, the
subtotals, the page setup, the table the detail band drew and a crosstab, as a
pivot. It does not carry subreports, images or a column computed in Java — and
it says which
files had them, graded so an estate can be triaged rather than trusted. Two
things it refuses rather than importing wrong: a `$P!{}` parameter spliced into
the SQL as text, and a query that is not SQL.

**An imported dataset has no row-level security**, because a `.jrxml` has none
to give it. Add a predicate before publishing anything an end customer can
reach. [docs/migrating-from-jasper.md](docs/migrating-from-jasper.md) is the
whole of it: what comes across, what does not, and what to do instead.


## Checks

```bash
make check          # build, vet, gofmt, test, licence boundary, typecheck, budgets
make ui             # every browser suite, plus the embed against a real server
make live           # the embed, and the example host applications, against a real cronosd
make pdf            # render a sample statement and open it
make duckdb         # build and test federation (cgo, several hundred MB)
make xlsx-oracle    # install openpyxl, so the spreadsheet tests run rather than skip
```

Federation is behind a build tag on purpose. DuckDB is a C++ library, so it
needs cgo and adds several hundred megabytes to a module download — neither
cost belongs in a build that only ever reads one Postgres. Without the tag
cronos is pure Go, cross-compiles to anything, and asking for federation is a
clear error rather than a missing symbol.

All of it runs on every push — `.github/workflows/check.yml`, split so a
bundle over budget and a broken query compiler are different conversations. The
Go job runs with `-race`.

`make live` is the one that matters most. The Go tests prove the server
computes the right numbers and the package checks prove the component renders
what it is handed; only this proves they agree about the shape in between.

## Reading order

[docs/product.md](docs/product.md) — what this is for, and for whom ·
[docs/report-format.md](docs/report-format.md) — the file format ·
[docs/tenancy.md](docs/tenancy.md) — the three levels of scope, and how they
fail · [docs/rendering.md](docs/rendering.md) — paginated PDF ·
[docs/migrating-from-jasper.md](docs/migrating-from-jasper.md) — the `.jrxml`
importer, and where it stops ·
[docs/moving-sources.md](docs/moving-sources.md) — moving reports to a
database of another vendor ·
[AGENTS.md](AGENTS.md) — the rules the code is held to.
