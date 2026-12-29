# Changelog

What changed between builds, for somebody deciding whether to upgrade.

Every entry is written for the person running cronos rather than the person who
changed it: what behaviour is different, what a deployment has to do about it,
and what breaks if they do nothing. A line nobody can act on does not belong
here — the git history is where the reasoning lives.

`cronosd -version` prints the build. It is a tag on a release and the commit
otherwise, with `+dirty` where the tree had uncommitted changes. The container
answers the same, provided the image was built with `--build-arg
CRONOS_VERSION=…`; see "The image" in [docs/deploying.md](docs/deploying.md).

Versions are `MAJOR.MINOR.PATCH`. Up to 1.0 the minor was the roadmap release in
[docs/product.md](docs/product.md), and a minor could change behaviour a
deployment depended on. From 1.0 that stops: a breaking change to the API, the
definition format or a configuration variable takes a major, and anything that
needs a deployment to act says so under **Upgrading**.

---

## Unreleased

## v2.1.9 — 2026-12-29

**A stat filtered to a period compares the whole period.** Filtered to
October, a trended stat's change is October against September, rather than
October's last day against the day before; with "same period last year" it is
October against October 2025. A range of whole months compares with as many
months before it, and any other range with as many days.

**A dataset can carry calculated fields.** A field with `formula: {left,
op, right}` is worked out from two numeric fields or a field and a number:
add, subtract, multiply or divide. It is a column like any other, so blocks
chart it, filters bind to it and row scope reads it. Division by zero gives no
value instead of failing the report, and whole numbers divide with their
fraction kept. The dataset editor adds them under Fields → Add calculated
field, and its role picker now asks how a measure is summarised (total,
average, lowest, highest, count). See "Calculated fields" in
[docs/report-format.md](docs/report-format.md).

**Saving a dataset from the editor keeps each measure's aggregate, currency
and decimal places.** It used to write every measure back as a sum and drop
`currency:` and `decimals:`, so an average rating became a total.

**A dataset whose query ends in a semicolon draws.** With no row scope or
filter to wrap it, every block over it failed with a syntax error.

**Edit screens have a version history with restore.** History lists every
version a report, dataset, source or schedule was saved at, with who saved it,
and restores any earlier one through the normal validated save. The API is
`GET /v1/definitions/{kind}/{name}/versions` and
`.../versions/{version}`, for editors. Saving bytes the history already holds
now stamps that version with the new save's time and author, so a restore
shows as the newest change.

**The report builder adds text blocks: a heading over a section, or a
note.** `style: heading` spans the page without a panel, a note keeps its line
breaks, and `style` is now checked: `heading`, `note`, or the importer's `h1`
and `h2`. A text block's style used to reach no viewer, so every heading was
drawn as a captioned note in half the width.

**Each chart in the portal has a menu: full screen, copy as picture, download
CSV.** The ⋯ in a chart's corner puts it alone on the screen, copies its drawing
to the clipboard as a PNG (or saves one where the browser will not), and saves
the figures it plots as a CSV file. A map is not copied as a picture, and a chart
with no table shape (a flow, a tree) offers no CSV.

**A chart can take the whole row, or half of it.** `width: full` or `width:
half` on a chart, set in the report builder under **Look**, is honoured by the
portal and the embed; unset keeps each viewer's own layout. Any other value, or
a width on a block that is not a chart, is refused when the report is saved.

**A report can set its own chart colours.** `colors:` on a report's spec, up to
eight `#rrggbb` values, replaces the house palette's series colours, first
series first, in the portal, the embed and the PDF. Anything else is refused
when the report is saved.

**Alerts.** A schedule with `when: {stat: Revenue, below: 500000}` reads that
one stat before it sends, and sends nothing while the figure is inside its
lines. Such a run is recorded with the new status `quiet` ("Nothing to send"
in Activity); anything reading `/v1/runs` should expect it beside `delivered`,
`partial` and `failed`. The schedule form has the same control. `when` cannot
be combined with `burst`. See "Sending only when a number crosses a line" in
[docs/report-format.md](docs/report-format.md).

**Ask for a chart.** Where a model is configured (`CRONOS_AI_API_KEY`), the
report builder's Add tab has a box: "revenue by month per region" adds that
chart as an ordinary block, which the author can change. Only the dataset's
visible fields and the question are sent, never rows, and the block is checked
against the dataset before it is added. `POST /v1/ask`, audited as
`dataset.ask`, on the explanations' limit. See "Asking for a chart" in
[docs/explaining.md](docs/explaining.md).

**BigQuery and Snowflake are datasources.** `driver: bigquery` takes
`bigquery://project/dataset?location=…&maximumBytesBilled=…&credentials=…`, read
as a service account or as the machine's own Google credentials; `driver:
snowflake` takes gosnowflake's `user:password@account/database/schema?warehouse=…`.
Both are read-only, and the portal's BigQuery card, which until now saved a
definition the server refused, writes one it accepts; Snowflake has a card of
its own. See "BigQuery and Snowflake" in
[docs/report-format.md](docs/report-format.md). The two client libraries take
the binary and the image from about 27 MB to about 75 MB; `-tags nowarehouse`
builds without them.

**A map can be shaded by country with no geometry in the dataset.**
`map: {countries: country}` reads a field of country names or ISO codes and
draws the countries from an atlas cronos now carries (Natural Earth, public
domain). Names it cannot place are listed
under the map. The builder offers it as "Countries, by name or code", and picks
it for a new map over a field named `country`, `country_code` or similar.

**Smoothed lines.** A `line` or an `area` chart takes `smooth: true` to draw a
curve through its points instead of straight segments. The curve never rises
or dips past the points it joins, so it shows no peak the data lacks. Stacking,
tooltips and the PDF follow it. The builder offers "Smooth the line" beside
"Draw as steps"; a chart takes one or the other, and a definition asking for
both is refused.

**Tables colour their cells by value.** A table's `heat:` names columns whose
cells take the heatmap's ramp, darkest for the highest, each column classed on
its own. On screen, in the embed and in the PDF. The builder offers "Colour by
value" under the table's data bars. A column can't be both coloured and barred;
a definition asking for both is refused.

**Reports can be sent as Excel.** Share → Send now → Excel, and a schedule
naming a spreadsheet output, were refused with "renders spreadsheet, not a
document" — no workbook ever left cronos, though the panel offered it. They now
deliver the workbook, under the sender's row scope, named `.xlsx` by the
output's renderer rather than its name.

**A reader chooses what a stat's change is compared with.** Above a report
with a trended stat, the portal offers "Period before" or "Same period last
year". Last year compares October with the October before — a day or week
with the one 52 weeks earlier — even when the reader's period filter leaves
that year out, under the same row scope and other filters. Where there is
nothing a year before, the tile says so. The render API takes it as
`"compare": "year"`; an unknown value is refused with 400.

**On a phone, a report's filters fold behind one button.** The filter bar used
to fill the first screen before any figure. Below the small breakpoint it is
now a "Filters" button with what is applied said beside it — "Region: Europe"
— and the controls open under it. Wider screens are unchanged.

**Report filters you pick apply by themselves.** In the portal, ticking a
chip, choosing from a list, picking a preset or a date, and picking both ends
of a date range now narrow the report without pressing Apply — as the embed's
filter bar always has. Clicks a moment apart are sent as one request. Filters
you type into (text, numbers) still apply on Enter or Apply, and the Apply
button only appears on a report that has one.

**The report editor keeps every output on save.** Opening a report with a PDF
or Excel profile in the portal's editor and saving it used to delete those
profiles — the editor warned "Saving here drops … parts of this file" and then
did. They are now written back whole, in their places. The Outputs checkboxes
in the editor's rail also take effect: they open ticked for the profiles a
report has, ticking PDF adds a PDF laid out like the screen, ticking Excel adds
a workbook of the dataset's visible fields, and unticking one removes it. A
decimal like `1.0` in a definition is no longer written back as the text
`"1.0"`, which the server refused.

**The embed bundle's budget is 48 KB gzip**, up from 45, to carry the
distribution charts; it is 45.1 KB with ridgelines and 46.0 KB with all six. A
host that budgeted its page around 45 KB should allow for the rest.

**Dot plots.** `chart: dotplot` cuts `x`'s range into bins as a histogram does
and stacks a dot in each for every row, so the counts are dots to tally. Past
twenty rows in the fullest bin a dot stands for a round number of rows, which
a key under the chart says. Fields as a histogram's, with no `y`; `bins`
defaults to 24. The dots pop in as the chart comes into view, and the PDF
draws the same stacks. Offered in the builder under Spread and relation, and
added to the demo's people report. The embed bundle grows by 0.3 KB gzip.

**Cumulative share charts.** `chart: ecdf` draws each category of `x` as the
share of its rows at or below each value of `y`, a line climbing from none on
the left to all on the right, with the share up the left in quarters: read
across from 50% for a category's median or from 90% for its slow tail, or up
from a threshold for the share inside it. No bins or smoothing to choose. A
rise is a row up to a hundred rows a category and a hundredth of them past
that. Fields as a box plot's; the lines draw in as the chart comes into view,
and the PDF draws the same lines. Offered in the builder under Spread and
relation, and added to the demo's service desk report. The embed bundle grows
by 0.2 KB gzip.

**Beeswarm charts.** `chart: beeswarm` draws each category of `x` as a swarm of
dots up `y`'s scale, each pushed sideways where it would overlap another, with
a rule at the median: where the rows cluster and which ones stand apart. A dot
is a row up to a hundred rows a category and a hundredth of them past that, at
their mean, so a swarm costs at most a hundred dots. Fields as a box plot's;
the dots pop in as the chart comes into view, and the PDF draws the same
swarms. Offered in the builder under Spread and relation, and added to the
demo's people report. The embed bundle grows by 0.4 KB gzip.

**Ridgeline charts.** `chart: ridgeline` draws a density curve for each
category of `x` in a row of its own, first at the top and named down the
left, each rising into the row behind it: many categories' shapes in order
without the tangle of laying them over each other. Fields as a box plot's; the
rows wipe in as the chart comes into view, and the PDF draws the same rows.
Offered in the builder under Spread and relation, and added to the demo's
people report. The embed bundle grows by 0.1 KB gzip.

**Violin charts.** `chart: violin` draws each category of `x` as its density
mirrored about the middle of its column, on the scale a box plot uses, with its
middle half a firm bar and its median a dot: a box plot that shows where the
rows actually are. Fields as a box plot's; the shapes settle in one after
another as the chart comes into view, and the PDF draws the same. Offered in
the builder under Spread and relation, and added to the demo's people report.
The embed bundle grows by 0.3 KB gzip.

**Density charts.** `chart: density` draws how a number spreads as a smooth
curve — where it bunches and where it thins out — one curve for each category
of `x`, laid over each other, with a dashed rule at each median. It reads its
fields as a box plot does: `y` the number, with no aggregate, and `x` optional.
Each category's rows are ranked in the database and read as a hundred groups,
so a curve costs a hundred rows however many it stands for. The curves wipe in
and draw themselves as the chart comes into view; the PDF draws the same.
Offered in the builder under Spread and relation, and added to the demo's
people report. The embed bundle grows by 0.5 KB gzip.

**Releases are Linux only.** The `darwin/arm64` archives are gone: a release
now ships `linux/amd64` and `linux/arm64` archives for both editions, and the
`.deb`, `.rpm` and `.apk` packages as before. Nothing changes for a Linux host
or the image, and a running server's self-update finds its archive under the
same name. On a Mac, run the image or build from source; a source build there
cannot update itself, and says the release has no archive for it.

**Maps over your own map server, on screen and in PDFs.** `basemap: {provider:
self-hosted}` draws a map over OpenStreetMap tiles you render yourself — no
key, no account, no usage policy, and no reader's browser asking a third
party. Set `CRONOS_TILES_URL` to your tile server (and optionally
`CRONOS_TILES_ATTRIBUTION` and `CRONOS_TILES_MAX_ZOOM`); cronosd serves its
tiles to readers under `/v1/tiles`, so the tile server can stay on a private
network and an embedding page's Content-Security-Policy needs nothing new.
Styles `light`, `dark` and `auto`, or any other the server publishes. A PDF
now prints such a map over its tiles, with regions shaded as on screen and the
credit line under it; every other basemap still prints without one.
`packaging/maps` is a Docker Compose setup that builds tiles for a country or
the planet with Planetiler and serves them with TileServer GL, in light and
dark styles made for cronos; "Your own map server" in
[docs/deploying.md](docs/deploying.md) has the steps and the hardware each
size of map needs. Offered in the builder as "Your own map server". Without
`CRONOS_TILES_URL`, a self-hosted map is drawn without its basemap and says so.

**Radial bar charts.** `chart: radial` draws each category of `x` as a ring,
the largest outermost, swept from twelve o'clock as far as its value against
the largest's three quarters of a turn, over a pale track, with each ring's
name and figure in the quarter the arcs leave clear. Up to eight rings, and a
note saying how many more there were. The rings sweep round as the chart
comes into view; the PDF draws the same rings. Offered in the builder under
Compare, and added to the demo's sales performance report.

**Butterfly charts.** `chart: butterfly` reads two `metrics` and draws each
category of `x` as two bars back to back from a middle column of names, the
first to the left and the second to the right on one scale, each with its
figure: a population pyramid, leavers against hires, one region against
another. The bars reach out from the middle as the chart comes into view; the
PDF draws the same. Offered in the builder under Compare, and the demo's
people report now shows who left and who was hired in each department.

**Slope charts.** `chart: slope` takes an `x` (usually a date at a grain), a
`series` and a `y`, and draws each series from its value in the first bucket
to its value in the last: a line rising in blue or falling in red, with the
figure and the name at both ends, the labels on a side pushed apart where two
values are close. Who grew and who shrank between two periods, which a line
through every month between buries. The lines draw themselves across as the
chart comes into view; the PDF draws the same. Offered in the builder under
Over time, and added to the demo's sales performance report.

**Lollipop charts.** `chart: lollipop` draws a bar chart as a thin stem from
nothing and a dot at each value, largest first, with the figure past the dot:
a long ranking that reads as a list rather than a wall of bars. Split by `series`, each
category gets a stem a series. The stems reach out and the dots land as the
chart comes into view; the PDF draws the same stems and dots. Offered in the
builder under Compare, and added to the demo's sales performance report.

**Charts arrive as they come into view.** Columns rise from their baseline, bars
reach out from theirs, lines draw themselves with their shading wiped in
behind, and points, slices and cells settle into place one after another, in
the portal and in `<cronos-report>`. Each chart plays once, when the reader
scrolls to it; a resize, a print and a live screen's refresh draw it in place,
and a reader whose system asks for reduced motion sees no movement at all. The
entrance existed before but was thrown away by the redraw at the chart's real
width, so almost nothing moved. PDFs are unchanged. The embed bundle grows by
0.5 KB gzip.

**Charts tidied where they were cut off or cluttered.** A reference line's name
is placed where it covers no column or point, on an opaque tag, instead of
paling the tops of the columns under it. A bullet chart shows as much of
"value of target · share" as fits, the same on every row, rather than cutting
it mid-number. A sankey whose names and figures do not fit on a line puts the
figure under the name. A calendar runs from the first month with data to the
last and sizes its days to the panel, instead of a whole empty year before
the data. A gauge or a pie sits in the middle of a panel taller than it, and a
waffle's key under the waffle. The embed bundle grows by a further 0.6 KB gzip.

**The platform console looks like the rest of cronos.** It now opens in the
same header and sidebar as every other page, with its own Platform section in
the sidebar: Organizations, People, Administrators, Workers and Updates, each a
page of its own. Platform administrators reach it as **Global**, at the top of
the header's project menu (no longer from the account menu); nobody else sees
it, and choosing a project there goes back to its reports. Organizations are laid out like
Reports, one heading per organization and a card per project, and "Add a
customer" is now **New organization**. People can be searched by name, email or
organization, with each person's actions behind the row's ⋯ menu. Nothing a
platform administrator could do before has been removed, and the server's
routes are unchanged.

**Portal on React 19.3, Mantine 9.9, Tailwind CSS 4.3.5 and TypeScript 7.0.2.**
No configuration changes.

**Platform › Updates in the portal.** A third entry in the platform console:
the running release, Check for updates, the newest proven release with Install
(your password again), an update in progress server by server, the servers
that reported in, what installs by itself and when, and the history. A release
an update stopped on is offered as "Try again" rather than Install.

**Automatic updates, and workers that follow.** The update policy now acts:
inside its window the servers install what it allows (bug-fix releases by
default) by themselves, never retrying a release that failed. Workers move to
the platform's release on their own, fetching it through the platform and
checking its signature themselves; set `CRONOS_UPDATE_KEY` on workers too if
the platform uses a mirror key. A deployment that wants nothing installed by
itself sets the policy to Manual.

**Install an update from Platform › Updates.** Install, with your password,
moves every server to the checked release one at a time: back up, download,
verify, restart in place (same PID; nobody is signed out), two minutes on
probation, then the next. A release that cannot start goes back to the previous
one by itself and stops the update. Servers in containers are listed as
waiting for a deploy. Staged releases live under `/var/lib/cronos/releases`;
a package upgrade past them wins. `CRONOS_UPDATE_PROBATION` shortens or
lengthens the probation. One migration adds one table.

**A backup before every schema change, and `cronosd backup` / `cronosd
restore`.** A build about to migrate the store copies it first into
`/var/lib/cronos/backups` (`CRONOS_BACKUP_DIR`), kept 30 days. Postgres stores
need `pg_dump` on the server — install `postgresql-client`; without it the
server warns and starts unbacked. `cronosd restore -confirm FILE`, with every
server stopped, puts a backup back.

**Platform › Updates: check for a newer cronos.** Platform administrators see
which release the server runs and whether a newer one is out, checked once a
day and on demand. A release is offered only after its signature is proven
against the release workflow's identity, exactly as Verifying a download
describes; one that fails is named and not offered. The Owner sets what will
install by itself (bug-fix releases in a nightly window by default). Nothing
installs yet: that arrives in the following changes. `CRONOS_UPDATE_FEED`
points at a mirror or turns checking `off`; `CRONOS_UPDATE_KEY` trusts a
mirror's own signing key instead. One migration adds three tables.

**A row-level security sample.** `make rls-sample` starts a company of 81
people with seven sign-ins, each reading a different part of the same
dashboard: one location, organization and department; a whole organization; a
whole location; a position and everyone under it; or nothing. The rules are a
table in the source database, so the sample installs into SQLite, Postgres,
MySQL, SQL Server, ClickHouse and DuckDB, and the same report reads the same
rows embedded in a web page or an app. See `demo/row-level-security/README.md`.

**Row scope on SQL Server no longer fails the report.** A reader whose scope
lacked a value a dataset's `rowLevelSecurity` reads, such as an embed token
without the claim, got an error from SQL Server instead of an empty report:
the predicate cronos substitutes was the literal `FALSE`, which SQL Server does
not parse. It is now `1 = 0`. No rows were ever returned; nothing to do.

**Dates and DuckDB decimals read correctly in tables.** A `DATE` column from
Postgres or DuckDB showed in tables as `2026-10-07 00:00:00 +0000 UTC`; it now
reads `2026-10-07`, and a timestamp keeps its time without the zone name. A
`DECIMAL` read through DuckDB rendered as an em dash on a stat tile and as zero
in a chart; it is now a number.

**Cronos times every query its reports run.** Each query is recorded once,
when its rows are closed: which datasource answered, the statement with every
literal and parameter removed, which report and block it was for, what asked
for it (portal, embed, schedule or editor), how long it took and how many rows
came back. Results are rolled up by the hour, flushed every minute, and kept
for 32 days in two new tables, `cronos_query_rollups` and
`cronos_query_statements` (migration 17). Organization owners and admins read
every project's queries at `GET /v1/org/performance/queries?days=7`, and a
project admin reads their own project's. Everyone else gets a 404, including
a platform administrator who isn't a member. Recording needs a database store.
A deployment reading definitions from a directory records nothing.

**Move a project's reports to a database of another vendor, in place.** From
a source's ⋯ menu on the Data page, a project administrator can move every
dataset reading that source to read another, for example from Postgres to
ClickHouse, without making new reports. Reports keep their names, links,
schedules, shares and embeds. The page:

- translates each dataset's SQL and row-level security into the new dialect,
  and shows it beside the original with what changed and what to check
- copies the tables the datasets read, with a key, indexes and partitions
  chosen from what the reports filter, join, group and range on. A ClickHouse
  table whose rows change becomes a `ReplacingMergeTree` read with `FINAL`; the
  row stores get composite, BRIN, covering or columnstore indexes by size.
  Copying again updates rows rather than duplicating them
- compares every report on both sources, block by block
- moves the datasets all or nothing, with an undo

The same steps are `POST /v1/moves/{plan,copy,compare,apply,undo}`. Copying
writes into the target with the source's own credentials, so editors cannot
plan or run a move. Nothing changes for a deployment that does not use it. See
[docs/moving-sources.md](docs/moving-sources.md).

**The portal has a Performance page.** Organization owners and administrators
find it in the menu at `/org/performance`; a project administrator sees the
same page narrowed to their project. Recommendations are grouped by the
physical database each change is made on, named by driver, host and database
and never by its credentials. Projects whose sources read one database share
one recommendation, whose saving is all of theirs, so an index two projects
need is one decision rather than two. A project administrator sees only their
own project's part of such a fix and a count of the other projects it helps,
never their names, reports or statements. Each fix opens to its evidence (the
plan, with the full scan marked, and every check behind it), the SQL to run
with a copy button, and the queries it speeds up. `GET
/v1/org/performance/recommendations` gains `database`, `projects` and
`otherProjects`. A source whose DSN is a `${secret}` reference is not located
and stands as a database of its own. Members, editors, viewers and platform
administrators who are not organization administrators are not offered the
page, and the server refuses them as before.

**A report shows how long it takes to open, and why.** For a project's
administrators and the organization's, a report has a Speed panel: each
block's p95 over the last week, from the opens people waited for and not the
schedule's, laid end to end because blocks run one after another, with the
block a recommendation would help marked with it. A report that takes three
seconds or more shows a hint above it: what its fixes would bring it to, or,
where none would help much, the block the time goes to. Where a model is
configured for Ask AI, a recommendation's Evidence tab offers "Explain in
plain words", written from its checks; the model is never sent the fix's SQL,
the queries or a project's name. **Upgrading:** nothing to do.

**The Performance page recommends a summary for reports read often.** When
readers open a report often, wait on it (a p95 of 250 ms or more), and each
run sums one large table down to a few rows, Cronos offers a summary of that
table grouped by what the report filters and groups by: a materialized view on
Postgres, a rebuilt table on MySQL, an indexed view on SQL Server, and a
summing table fed by a materialized view on ClickHouse. It is a script to
review, never run by Cronos, with how each measure reads the summary after.
Where the database refreshes the summary only on request, it is offered only
for a table written rarely: Postgres's count of rows changed since the last
analyze, or MySQL's last write time, has to say so. Once the report reads the
summary, "I applied it" measures the report's new queries as the after. Each
offer also says when a longer `live` interval on the report would do instead.
**Upgrading:** nothing to do; plan reading now also reads
`pg_stat_all_tables.n_mod_since_analyze` and `information_schema.TABLES.UPDATE_TIME`.

**The Performance page finds schedules that start together on one
database.** When three or more schedules, or two that run a while, start in
the same minute on the same physical database, across any of the
organization's projects, Cronos recommends new times: the first keeps its own,
and each next one starts once the one before is expected to be done, from how
long its reports' queries took when it last ran. A project administrator sees
only their own project's schedules, and the rest as a count. Schedules that
never ran are not counted. **Upgrading:** nothing to do.

**A recommended fix can be made from the Performance page, and measured
after.** An organization owner or administrator can have Cronos run a fix's SQL
on the database, from the fix's drawer, once the data source says
`schemaChanges: true`; without it, and for every project administrator, the
drawer offers "I applied it" for a fix run by hand. Each attempt is in the audit
log as `performance.fix.apply`, with its SQL and the database, refused ones too.
A fix just made is not recommended again; the next run of each query it was for
has its plan read again, and "Fixes made" shows each one's p95 before and after,
from the runs since. The `default` source and federated sources never take
schema changes. **Upgrading:** nothing to do; no source allows Cronos to change
it until its definition says so.

**Cronos recommends what to change to make reports faster.**
`GET /v1/org/performance/recommendations?days=7&project=` audits every
statement in the window against its latest plan and returns what to change,
costliest first. Each recommendation lists the checks behind it, including
the ones that ruled other causes out, gives the statement to run in the
database's own dialect, and estimates the time it saves each week. The rules
cover:
- an index for a full scan of a large table on a selective filter, built
  online: `CONCURRENTLY` on Postgres, `ALGORITHM=INPLACE, LOCK=NONE` on MySQL,
  `ONLINE = ON` with SQL Server's own included columns
- a ClickHouse skip index for a filter outside the sort key, then a
  projection when the skip index turns out to skip nothing
- a column wrapped in a function, and SQL Server's implicit conversions
- old or wrong statistics
- partitioning a large table read by date range, and partitioned tables that
  queries never prune
- too many ClickHouse parts
- queries that time out or hit the row cap
Partition changes come as a reviewed migration script and are never applied in
one go. Only the people who read the query list can read recommendations.

**Cronos reads how the database ran a slow report query.** When a query
takes longer than `CRONOS_EXPLAIN_SLOW` (half a second unless set), Cronos asks
its database for the plan of the same compiled statement, without running it:
`EXPLAIN (FORMAT JSON)` on Postgres, `EXPLAIN FORMAT=JSON` on MySQL,
`SHOWPLAN_XML` on SQL Server, `EXPLAIN json = 1, indexes = 1` on ClickHouse and
`EXPLAIN QUERY PLAN` on SQLite. It also reads the table's size, keys,
partitions, indexes and column types. Each statement is read at most once in
six hours per source, on one connection at a time. The plan is kept with every
value taken out, in a new table `cronos_query_plans` (migration 18), for 32
days. The same people who read the query list read it at
`GET /v1/org/performance/plans/{fingerprint}?project=&source=`. Set
`CRONOS_EXPLAIN_SLOW=off` to stop Cronos sending these statements. Federated
(DuckDB) datasets are not inspected.

**React: let the component fetch and renew the token.** `@cronos/react`'s
`CronosReport` takes `tokenProvider`, a function that asks your backend for
`{ token, expiresAt }`. The component opens the report with the token and
asks again a minute before it expires, so you no longer write a renewal hook.
`token` still works as before. `useEmbedToken` is exported for anything else
that needs the same.

**Cronos reports in Flutter apps.** `packages/flutter` is a Dart package,
`cronos_flutter`, with one widget, `CronosReport`. It shows a report through
`/v1/embed/frame` in a WebView. The app's backend signs embed tokens as it
does for a web page, and the widget renews them before they expire. It also
supports filters, drill-down events, and loading and error states. See
`packages/flutter/README.md`.

**A page for a native app's WebView.** cronosd serves `/v1/embed/frame`, a
page holding one `<cronos-report>`, for apps with no web page to put the
element on — the coming Flutter package uses it, and an iOS or Android app can
too. The app passes the token through the WebView's JavaScript bridge
(`cronosFrame.open({report, token, filters})`) and hears load, error, filter
and content-height events on a channel named `CronosHost`. The page is served
from cronos, so the app needs no `CRONOS_ORIGINS` entry, and it refuses to be
framed by any web page. Mounted only where the element is built in, like
`/v1/embed/cronos-embed.js`.

**Preview a report before saving it.** The report editor has a Build / Preview
switch. Preview shows the unsaved draft as a reader would open it — title,
filter bar and every block, filterable — or as the PDF its blocks typeset to,
in the browser's own viewer with a download. Both are read as the signed-in
author through the dataset's row scope, and nothing is published by looking.
Behind the PDF is a new endpoint, `POST /v1/preview/document`, with the same
bar as `POST /v1/preview`: an editor or administrator of the project. Nothing
to configure; a deployment without Typst gets the on-screen preview and a
sentence saying PDFs are not typeset here.

### How to embed a report, in the portal

Share › **Embed in an app** shows how to put the report you are looking at
inside your own product, in three steps for each of Flutter, React, a plain web
page and your backend. The report name, this server's address and your
organisation and project are already filled in, and each block has a Copy
button. For Flutter you pick Auto, Native or Web and the snippet follows.
Nothing to configure; set `CRONOS_EMBED_KEY` and `CRONOS_ORIGINS` as before.

### Reports can be explained

A reader can ask what a report means and get a plain-language answer from a
language model. Off unless `CRONOS_AI_API_KEY` is set; nothing changes for a
deployment that does not set it. `POST /v1/reports/{name}/explain` renders the
report as the person asking and sends the model only what they were shown,
bounded to 50 points a series and 20 table rows. `/v1/catalog` gains
`explain`, true where the route is mounted. Recorded as `report.explain`. See
[docs/explaining.md](docs/explaining.md).

### Conversations about a report

The explain panel is now a chat: a reader can ask follow-up questions about a
chart and ask for advice on what to do about a figure. The endpoint takes an
optional `history` of earlier questions and answers, at most twelve, and keeps
none itself. Explanations are organised by 5W1H and advice is a MECE list of
options, each tied to a figure and labelled as ideas to test. Changing the
filters starts a new conversation.

**Show the rows behind a chart's mark.** The same click menu offers "Show
rows". It replaces the chart with the first 100 rows behind that bar, slice or
cell, sorted by the chart's measure from largest down, with "Back to chart" to
return. The rows are the dataset's fields that aren't hidden, read under the
filters the chart was drawn with, the mark's own labels, and the reader's
row-level security. This works on any chart grouped by a text field or by a
date at month, quarter or year grain, or a calendar's day, with no filter
needed. The new routes are `POST /v1/reports/{name}/rows` and `POST
/v1/embed/reports/{name}/rows`. Both are checked, limited and audited like a
render (`view: rows`). The embed bundle is now 38.1 KB gzip.

**Variance charts.** `chart: variance` with two `metrics`, a plan and an
actual, draws each category's gap from its plan as a bar from nothing: right
over plan, left under it, blue where that is good news and red where it is not,
with the signed gap and its share of the plan past the bar. `better: lower`
turns the colours for a cost. In the portal, the embed, the PDF and the
builder, where it sits under Compare. The demo's management P&L gains each
line against budget and department spend against budget.

**Diverging bar charts.** `chart: diverging` with an `x`, a `series` and a `y`
draws each category as one bar of its series' shares, the negative half of the
levels left of a middle line and the positive half right of it: survey
answers, ratings, NPS. `levels:` gives their order, most negative first. In the
portal, the embed, the PDF and the builder. The demo's tickets dataset gains a
`rating` field, and the customer service report how customers rated each team.

**The embed bundle's budget is 45 KB gzip**, up from 40, to carry the new
chart types; it is 41.5 KB today. A host that budgeted its page around 40 KB
should allow for the rest.

**Bump charts.** `chart: bump` with an `x`, a `series` and a `y` ranks the
series against each other in each bucket and draws each one's place over time,
first at the top: a league table that shows who overtook whom. In the portal,
the embed, the PDF and the builder, under Over time. The demo's sales
performance report ranks its account managers month by month.

**Quadrants on scatter and bubble charts.** `quadrants:` splits a plot into a
two-by-two by a dashed line across each scale, at a figure the report gives or
the dots' average, with the four boxes named in their corners. In the portal,
the embed, the PDF and the builder ("Split into quadrants"). The demo's sales
performance report plots its account managers' units against revenue.

**Control charts.** `chart: control` draws a measure over time as a line with
its average and limits either side — three standard deviations, or `sigma:`
from 1 to 6 — over a shaded band, and marks the points beyond the limits in
red: noise or a signal. In the portal, the embed, the PDF and the builder,
under Over time ("Limits at"). The demo's customer service report watches its
hours to resolve month by month.

**Step lines.** `step: true` on a line or an area chart draws it as steps:
each value held until the next point, then straight up or down to it. In the
portal, the embed, the PDF and the builder ("Draw as steps"). The demo's
customer service report steps the SLA it promised.

**Candlestick charts.** `chart: candlestick` takes an `x` and four `metrics`,
open, high, low and close. Each period is drawn as a wick from its low to its
high and a body from its open to its close, blue where it closed higher and
red where it closed lower. In the portal, the embed, the PDF and the builder,
under Over time. The demo's management P&L charts what merino wool cost a
kilo each month.

**Tree charts.** `chart: tree` takes an `x`, a `series` that names each
row's parent, and a `y`. It draws an org chart or any other hierarchy left to
right, each box with its branch's total. In the portal, the embed, the PDF and
the builder ("Reports to"). The demo gains an organisation dataset, and the
people report shows how the company is organised.

**Waffle charts.** `chart: waffle` takes an `x` and a `y` and draws a
hundred squares, each category filling its share of them, largest first. The
counts always add up to a hundred. In the portal, the embed, the PDF and the
builder, under Part of a whole. The demo's sales performance report shows
revenue by category.

**Marimekko charts.** `chart: marimekko` takes an `x`, a `series` and a `y`.
Each category is drawn as a column whose width is its share of the whole, and
each column is split by its series' shares of it: a market map. In the portal,
the embed, the PDF and the builder, under Part of a whole. The demo's sales
performance report maps revenue by region and channel.

**Forecasts on line charts.** `forecast: 3` on a line bucketed by month,
quarter or year draws its straight-line trend dashed along the data and on for
three periods past the last. A shaded band shows where each period ahead is
likely to land, and it widens further out. In the portal, the embed, the PDF
and the builder ("Forecast ahead"). The demo's management P&L runs its revenue
on a quarter.

**Cohort charts.** `chart: cohort` takes an `x`, a `series` and a `y`. It draws
a retention triangle with a row for each cohort (the month a customer joined),
a column for each period since (months in), each cohort's size first, and then
the share of it still there. In the portal, the embed, the PDF and the builder,
under Over time. The demo gains a Trailhead Club dataset, and the sales
performance report shows which club members kept buying, by the month they
joined.

**Click a chart to filter the report.** In a browser, a click (or Enter) on
a bar, slice, point, cell or band opens a small menu: "Filter to Mar 2026",
"Filter to Europe". Picking one sets the report filter bound to that field, so
every block it reaches narrows, and the chart stays whole with that mark
highlighted and the rest dimmed. Clicking it again offers "Clear filter". A
text field sets a `string` or `enum` filter. A date at month, quarter or year
grain, or a calendar's day, sets the `date` filter to that bucket's first and
last day. Nothing has to be declared, because the filters' `bind` already says
it. A chart with no filter bound to what it groups by looks and behaves as
before. Embedding hosts hear about it as the same `cronos:filter` event a map
click sends. The embed bundle is now minified whole rather than only renamed, which more than pays for this: 37.4 KB gzip, against 39.8 before it.

**Maps in their number format.** A map's figures, which were always plain, now
take the format of its measure's field: tooltips, labels and the key, on screen
and in print, and an overlay its own dataset's. A map whose measure has
`format: currency` or `percent` reads differently after upgrading. The demo's
on-time share is a percentage, and is printed in the parcel network PDF.

**Dumbbell charts.** `chart: dumbbell` with two `metrics` draws each category as
an open dot where it ran from and a filled one where it ran to, joined by a
line, with where it ended and the signed change beside it, in the portal, the
embed, the PDF and the builder. The demo's customer service report gains
resolution against SLA by priority.

**Timelines: today and milestones.** `today: true` on a timeline draws a dashed
line at the present day, and a row that starts and ends on one day is drawn as a
diamond milestone, in the portal, the embed, the PDF and the builder. Any other
chart with `today:` is refused. The demo's change programme gains both.

**Small multiples.** `facet: true` on a line, area or column chart split by
`series` draws a small chart a series on one shared scale, in the portal, the
embed, the PDF and the builder. The demo's sales report gains revenue by
channel, month by month.

**Stats against a target.** A stat's `target:` (a fixed `value` or a `field`)
draws a bar to the target under the figure and says how far along it is, in
the portal and the embed, and the builder offers it. The portal's stat tiles
now also draw the trend line a stat's `trend:` asks for. The demo's revenue,
satisfaction and hiring tiles have targets.

**Shaded pivots.** `shade: true` under a pivot's `pivot:` colours each cell on
the heatmap's ramp by where its figure falls among the others, leaving the
totals plain, in the portal, the embed, the PDF and the builder. The demo's
headcount by department and level, and billing by status and month, are
shaded.

**Data bars and sparklines.** A table's `bars:` draws a bar behind each figure
in the columns it names, as long as its share of the column's largest, and a
pivot across dates with `sparkline: true` draws each row's line in a "Trend"
column beside its name. Both appear in the portal, the embed and the PDF, and
the builder offers them. The demo's sales orders, depots and customers gain
bars, and the management P&L gains a trend for every line.

**Timelines.** `chart: timeline` draws each category of `x` as a bar between
its `start` and `end` dates along a calendar, coloured by `series`, in the
browser and the PDF: a roadmap or a project plan, where several rows of a
category (its phases) are one bar from the first start to the last end. The
demo's management P&L gains the year's change programme from a new
`initiatives` dataset.

**Pareto charts.** `chart: pareto` ranks the categories of `x` largest first
as columns, with a line of their running share of the whole on a 0–100%
scale, in the browser, the PDF and the builder's palette. The demo's service
desk report gains one of why customers write, from a new `reason` on its
tickets.

**Reference lines.** A chart's `references:` draws up to three dashed lines
across its value scale, each a fixed `value` ("Target") or a `stat` of what
is drawn (`avg`, `median`, `min`, `max`), named with its figure in the
measure's format, in the browser and the PDF. The scale widens to reach a
line above or below the marks. On line, area, column, combo, waterfall, box
plot, scatter and bubble charts. See "Reference lines" in
[docs/report-format.md](docs/report-format.md).

**A field's format is applied.** `format: currency` was accepted, documented
and in the example dataset, and nothing applied it: a revenue field read
"982,158.38" on every tile, bar, axis and table. A field's `format` now
decides how its figures are written on stats and their trends, every chart
type except maps, their scales, tables, pivots and the PDF. `currency` takes a
new `currency:` ISO 4217 code ("€6.2M", "€982,158" on a chart, "€982,158.38"
in a table); `percent` writes a fraction ("87.3%") and its trend moves in
points; a new `decimals:` fixes the places kept. A field with no format reads
exactly as before. **Upgrading:** a dataset whose field has a `format` other
than `number`, `currency`, `percent` or `preformatted`, a `currency` that is
not three capitals, or a `currency` on a field that is not `format: currency`
is now refused when stored — before, each was ignored. A `percent` field
holding 0–100 rather than a fraction will read a hundred times too large;
divide it in the query.

**Four business reports in the demo.** `demo/seed.sql` adds a year of an
invented outdoor-gear company — orders, a wholesale pipeline, a management
ledger against budget, support tickets and a staff roster — and
`demo/definitions` reads it as the reports those teams would open:
`sales-performance` (revenue against target, channels, account managers
against quota, the pipeline as a funnel), `management-pnl` (a revenue to
operating profit waterfall, revenue against budget, department spend against
budget), `service-desk` (tickets by day, resolution time against SLA by team
and priority, satisfaction) and `people-overview` (headcount against plan,
levels, pay, engagement). Each has a paginated output, and the sales and P&L
reports a spreadsheet one. Nothing a deployment runs changes; the demo boots a
second or so slower for the extra rows.

---

## v2.0.0 — 2026-10-11

A major, because some definitions, configurations and host tokens that v1.2.4
accepted are now refused, and from 1.0 that takes a major. Each refusal closes
a gap rather than removing a feature, and each is spelled out where it is
described below. Before upgrading, check a deployment against this list:

- **A host that signs embed tokens** without `iat`, or valid for more than a
  day, is refused. See the first entry.
- **A report naming a chart type cronos does not draw** is refused when stored.
  Before, it rendered a message in the reader's browser. See "Seven more chart
  types, and maps".
- **An object store whose `uri:` names a single file** is refused at startup.
  It is a prefix. **A dataset joining a datasource with a dash in its name**
  needs `as:`. See "Upgrading" at the end of this release.
- **A deployment with `CRONOS_PROJECTS`** must say which secrets each project
  may read. A datasource naming one it may not read is not opened. See the
  same section.

A single-project deployment whose reports use the chart types it could already
draw, and whose hosts mint short-lived tokens, upgrades with nothing to do.

Besides that, this release adds maps over three basemaps, gathered in the
database at any number of places and played through time; twenty-one chart types,
drawn at their real size and printed with their words; a builder that draws
every block as the server will; a report laid out as a dashboard; secrets kept
sealed in the portal, per project; and a report element served by cronosd
itself, with a key of its own for hosts.

**The README's first token opens the report.** `cronos-token` minted for
`acme/finance` unless told otherwise, and `cronosd` serves `default/default`
unless told otherwise, so the quickstart's embed request answered "No such
report." It now reads `CRONOS_ORG` and `CRONOS_PROJECT` the way the server
does, so a token minted beside a server names the project that server holds.
A script that relied on the old default without setting either variable
passes `-org acme -project finance`.

**Every delivered document is recorded with its SHA-256.** `GET
/v1/runs/{id}` gives each delivery a `sha256`. Typst stamped the time of the
compile into every PDF, and a workbook's parts were written in random order,
so two renders of the same statement were different files. Both are fixed: the
same document rendered by the same release is the same bytes, so a file a
customer forwards can be checked against the run that sent it. See "The same
document, the same bytes" in docs/rendering.md. A PDF no longer carries a
creation date; when it was sent is the run's record.

*Upgrading:* a table is added on first start. Deliveries recorded before have
no digest.

**A statement can carry a letterhead.** A paginated output's `header:` and
`footer:` were in the format and drew nothing: every PDF had the built-in lines
whatever the report said. A `footer: {text: …}` line now replaces the built-in
footer, with `{{ .page }}` and `{{ .pages }}` counted within each recipient's
statement. And a new kind, `Template`, holds a Typst file defining `header(ctx)`
or `footer(ctx)`, which a report names as `header: {template: letterhead}`. It
is published, versioned and stored as every other definition is, a report naming
one that does not exist or lacks the function is refused when stored, and a
template in use cannot be deleted. See "Template" in docs/report-format.md and
`examples/templates/letterhead.yaml`. The demo's statement now has one.

A template is the author's Typst, typeset on the server, so it is held: it reads
only its render's own directory, it may not import a package (refused when
stored), and the typesetter now runs with every proxy pointed at a closed local
port, so nothing it does can reach the network.

*Upgrading:* `header.template` and `footer.template` name a `Template` now, not a
file. A report that named a `.typ` path — which drew nothing — is refused when it
loads, naming the output. Publish the file as a Template and name that, or
remove the line.

**Two more channels: `sftp` and `webhook`.** `via: sftp` drops each document
into a folder on the deployment's SFTP server, written under a hidden name and
renamed so a polling system never collects half a file; the server's key must
be in a known_hosts file, and a mismatch is refused rather than retried.
`via: webhook` POSTs the document to an https URL on a host listed in
`CRONOS_WEBHOOK_HOSTS`, signed with `CRONOS_WEBHOOK_SECRET` and carrying an
idempotency key, and never follows a redirect. See "Delivering by SFTP" and
"Delivering by webhook" in docs/deploying.md.

*Upgrading:* nothing changes without the new variables. An SFTP address without
a user, a credential or a known_hosts file, and a webhook secret without hosts
or hosts without a secret, are refused at startup, naming what is missing.

**A host application no longer holds the key to the portal.** Embed tokens are
signed by a host's backend, and the key it was given for that was
`CRONOS_SIGNING_KEY` — the key that signs portal sessions. Whoever holds a key
writes every claim it signs, so a host's backend could sign `aud: portal` with a
platform role, and cronos accepted it as a deployment administrator. There is
now `CRONOS_EMBED_KEY`: it signs embed tokens and is refused for anything else,
and with it set the signing key no longer opens an embedded report. First-run
setup generates one. Separately, a token that lives longer than twenty-four
hours, or does not say when it was issued, is refused whoever signed it — that
limit was held only where cronos minted, so a host could sign one for years.

*Upgrading:* nothing breaks if you do nothing — embed tokens are still accepted
under the signing key, and startup warns on every boot. To close it, follow
"Moving hosts off the signing key" in docs/deploying.md: set `CRONOS_EMBED_KEY`
with `CRONOS_EMBED_KEY_PREVIOUS` as the old key, change the hosts over, then
rotate `CRONOS_SIGNING_KEY`. A host that signs tokens without `iat`, or for
more than a day, must stop: those are refused from this build.

**Pivots.** `kind: pivot` crosses two dimensions — `pivot: {rows, columns}` —
with the block's `value` folded where they meet and a total on the right of each
row and along the bottom. Totals are folded by the measure's aggregate rather
than added, so a pivot of averages totals to the average of the rows behind it;
a cell nothing matched is blank rather than zero; past 24 columns or 500 rows
the rest is folded into a last "12 more" line, so nothing read is dropped. It is
crossed on the server and sent as a table, so the embed, the portal, a PDF and a
workbook draw it with no change — the embed is the size it was. A spreadsheet
tab can be a pivot, with its cells left as numbers. The builder offers one, the
demo's billing summary shows one, and the JasperReports importer brings a
crosstab with one row group and one column group across as a pivot where it
used to report it as not imported; see "Pivots" in
[docs/report-format.md](docs/report-format.md).

**Two example host applications, run in CI.** `integrations/` is a report
embedded in a plain JavaScript page and in a React application, with the
backend that signs their tokens, under a strict Content-Security-Policy.
`scripts/live-integrations.sh` drives both in a browser against a real server.

**A host page loads the report element from cronos itself.** `cronosd` serves
it at `/v1/embed/cronos-embed.js`, so plain HTML or any framework embeds a
report with one script tag and nothing installed, and the element always
matches the server's API. `@cronos/react` loads it from its `endpoint` instead
of bundling it, and is now 0.9 KB. The script needs no token, goes through the
`CRONOS_ORIGINS` allow-list, is revalidated on every load and gzipped when
asked; startup logs `embed-script=true`. See "The embed element" in
docs/deploying.md.

*Upgrading:* this `@cronos/react` needs a cronosd from this build or later,
the host's origin in `CRONOS_ORIGINS` (it was already needed for the API), and
the cronos origin in the host's CSP `script-src`. A mismatch reaches `onError`.
A `go build` of your own serves the element only after
`scripts/embed-bundle.sh`; `make build`, the image and the release archives
run it.

**The builder draws every block as the report will.** The canvas asked the
server for a map and sketched everything else from sample numbers; now each
chart and stat is the published one, drawn from the project's data as it is
edited, and a block the server would refuse says why where it would have been.
Tables stay a sample. Three faults this showed, all of them in builds before
this one:

- **Saving a report from the builder removed `grain:` from every chart**, so a
  chart of months became a chart of dates. Reports edited in the builder since
  grains were added should be checked: open one, set "Bucketed by" on each chart
  grouped by a date, and save. Reports only ever edited as files are unaffected.
- **A funnel with a stage per value of a field** (`x` and `y`, no `metrics`)
  was saved without its `y`, which the server refused — the save failed rather
  than changing the report.
- The list of blocks to add ran off the bottom of the editor.

In the viewer, a stat's figure is sized to its tile rather than cut off by it,
a waterfall and a bullet chart's scale leave out the figures that do not fit
rather than printing them through one another, and a sunburst names a segment
only where the name is inside it. The embed is 36.7 KB.

**Calendars, and stats with a trend.** `chart: calendar` draws a measure per
day, a year a block of weeks with each day shaded; a `stat` with `trend:` draws
its number over the periods of a date under the figure and reports its last
period against the one before — `better: lower` for a measure whose rise is bad
news. The stat's change was a pill the viewer could draw and the server never
sent. Both draw in the viewer and the portal, the calendar in a PDF too, the
builder offers them, and the demo's billing report shows each; see "Charts" in
[docs/report-format.md](docs/report-format.md). The embed is 36.4 KB.

**Sankeys and sunbursts.** `chart: sankey` draws a band from each category of
`x` to each of `series`, as thick as what it carries, laid out by the server so
the page and the screen agree and folding each side past twelve nodes into
"Other"; `chart: sunburst` draws `series` as an inner ring and each one's parts
of `x` around it, with the whole in the middle. They draw in the viewer, the
portal and a PDF, the builder offers them, and the demo's billing report shows
each; see "Charts" in [docs/report-format.md](docs/report-format.md). The
embed is 35.5 KB.

**Histograms and box plots.** `chart: histogram` cuts a number's range into
about twelve bins on round numbers (`bins:` for more or fewer) and counts the
rows in each; `chart: boxplot` draws each category's quartiles, median and
whiskers. Both read every row in the database — a histogram sends a bin at a
time and a box plot eight numbers a category — with SQL every supported
database runs, so they need no percentile function. They draw in the viewer,
the portal and a PDF, the builder offers them, and the demo's billing report
shows each; see "Charts" in [docs/report-format.md](docs/report-format.md).
The embed is 34.3 KB.

**Three more chart types, and stacks to 100%.** `chart: column` is the bar
chart stood up, against a scale; `chart: radar` draws a spoke per category and
a shape per series; `chart: bullet` reads each category's value against a
`target:` along one scale, across a track shaded at the target's fractions
(`bands:`). `stacked: percent` stacks a bar or column chart's parts as shares
of each bucket's whole. All four draw in the viewer, the portal and a PDF, the
builder offers them, and the demo's billing report shows each; see "Charts" in
[docs/report-format.md](docs/report-format.md). A Jasper bar chart now imports
as a `column` unless its plot is horizontal, which is how Jasper draws it. A
gauge added in the builder no longer takes a grouping the server refuses. The
embed is 33.6 KB.

**Every chart, redrawn.** Charts are drawn at their panel's real width and drawn
again when it changes, where they were drawn once and stretched: a scatter's
dots filled a strip down the middle of a wide panel, a line chart's last label
ran off its edge, and the stretched plot drew grey bars down its sides. Now
labels are measured and cut to fit, bars carry their values and grow left of a
zero line when negative, lines mark their points and a crosshair reads every
series at once, areas fade, a combo's second measure has an axis of its own on
the right, a waterfall writes each change over its column and threads the
running total between them, a heatmap writes each cell's value and keys its
shades, a gauge labels its dial and says how far along it the value is, a
donut carries its total in its middle, a funnel narrows from stage to stage,
and a treemap names its groups. Legend keys hide and show their series. A
count's axis no longer ticks at halves. Charts follow a theme named with
`data-theme` — the portal's switch, or one set on the embedded element — as
well as the reader's system setting. The embed is smaller than before, at
31.4 KB.

**Printed charts say what they show.** A chart in a PDF carries the words the
screen does: bars their names and values, lines and columns their categories
underneath, a combo its second scale down the right, a waterfall each change,
a heatmap its figures, a donut its whole and a gauge its reading set large, a
treemap its groups, and a pie's slices an edge between them. Four were wrong
on paper and are fixed: a gauge printed on its side, a line split by a series
printed as bars, a combo's line ran past its columns, and a map of somewhere
tall printed its places as specks. A chart of rows is as tall as its rows
rather than a fixed box, a map is printed 90mm tall, and scatter and bubble
dots are the screen's size rather than three times it. A PDF with maps runs
longer: each takes about twice the height of the page it did.

**Maps send less.** A place's position is sent to the precision its region's
outline already was, about forty centimetres on the ground, and its size to
four decimals; a large map's cells go on the same grid. None of the dropped
digits moved a pixel. The demo's parcel network sends 21% fewer bytes over the
wire, and its maps of places 22% fewer before compression.

**The builder draws a map as it will look.** A map block on the builder's
canvas is drawn by the server from the report's own data, as it would be
published, a moment after each change — and where the server would refuse it,
the canvas says why in the server's words. A new map block starts from the
coordinates and geometry the dataset's field names give it. A Mapbox basemap
takes a style made in Studio: paste the URL from Studio's Share menu, or type
`owner/style`. `POST /v1/preview` is what draws it; see "Drawing a draft" in
[docs/deploying.md](docs/deploying.md).

**A map plays through time.** `time: {field, grain}` plays a map through the
days, weeks, months, quarters or years of a date. It opens on every period
together, as paper prints it, with a slider under it: play, drag or step
through the periods, and "All periods" goes back. A period's places are sized,
and its regions shaded, against every period at once, so a colour or a bubble
means the same number in the first and the last. The demo's parcel network
plays August's deliveries a day at a time. See "Maps that play through time"
in [docs/report-format.md](docs/report-format.md).

**A map draws H3 cells.** An `h3` layer shades the cells of Uber's H3 grid: a
column of cell ids a warehouse has indexed its rows by — rolled up into
coarser parents with `h3Resolution` — or the places at `lat` and `lon` binned
into them. H3 is ported to Go from its own C library, cell for cell and corner
for corner, so builds stay free of cgo. The demo's parcel network draws its
deliveries in resolution-6 cells. See "Maps" in
[docs/report-format.md](docs/report-format.md).

**A map names its places, circles the ground they serve, and says which way a
flow goes.** `labels: true` names regions and places on the map, as many as fit
without covering each other, the largest first. A `radius` layer draws a circle
of `radiusKm` around each place, measured on the ground. Every flow now ends in
a head where it lands, and `animate: true` moves them — still for a reader who
asks their system for less motion. A basemap with `style: auto` draws the
provider's light map on a light page and its dark one on a dark page; Google
Maps gains a `dark` style, its road map in night colours. The demo's parcel
network names its zones and moves its transfers, and the fleet circles forty
kilometres around each depot.

**A map shades its values the way they fall.** `classify` splits the shaded
layers' values among the six shades by `quantile` — as before, and still the
default — `equal` intervals, `jenks` natural breaks, found exactly, or
`custom` breaks an author gives. `ramp: diverging` shades in two hues either
side of a `midpoint`, for changes, margins and targets, each side classed
apart. Places coloured by category are drawn in a shape per category as well,
on screen and on paper, and a bubble map keys what its sizes mean. The demo's
parcel network shades its zones against a 95% on-time target. See "Shades" in
[docs/report-format.md](docs/report-format.md).

**A map filters the report it is on.** A click on a region or a place narrows
the report to it — the `string` or `enum` filter bound to the field the map
labels by — and a click on it again lets it go; the map stays whole, with the
place picked marked. "Filter to this view" narrows the report to the part of
the world in view through a new filter type, `area`, bound to a pair of fields
(`bind: {drops: "lat,lon"}`) and compiled to a box or a distance on the sphere
with every number bound. Nothing is declared on the map: a filter bound to the
right field is enough. The embed announces each as a `cronos:filter` event,
and `@cronos/react` as `onFilter` — a host that holds `filters` in state should
take them from it, or its next change of `filters` puts back the ones the reader
replaced. See "Maps that filter" in [docs/report-format.md](docs/report-format.md).

**One map draws several datasets.** `map.overlays` lists up to four more, each
a map block with its own dataset and query — depots over the deliveries around
them — drawn in a colour of its own and named under the map. The demo's `fleet`
report draws its depots over the vans, and a map of depots that narrows the
report to one depot's vans when clicked.

**The filter bar sends what it shows.** A number filter — whose default control
is a range, From and To — sent `eq` with the lower end, so 100 to 500 asked for
exactly 100. An enum shown as checkboxes sent the first box ticked and dropped
the rest, and unticking a box did not untick it. The upper end of a date range
set alone came back in the lower box once applied. Each now sends and shows what
the reader set. The report builder keeps a filter's `control` and a map's
`overlays` when it saves, and offers "A place on a map" as a filter type, bound
to a latitude and a longitude.

**A map draws any number of places.** It read at most 5,000 and, past that,
drew the first 5,000 in whatever order the query returned them — with every
total folded from them, a hexagon's or a region's, counting only those. A map
with more is now gathered in the database: dots, heat and clusters into cells a
few pixels wide that the map asks for again, finer, as a reader zooms in —
until each cell is one place with its own name — hexagons and regions totalled
over every row, and flows into routes between cells. Painted on a canvas, so a
million places open in about a second on Postgres, with a payload the size of
the screen rather than the table. The demo has a report of 200,000 van
positions, `fleet`. See "A million places" in
[docs/report-format.md](docs/report-format.md).

**Secrets are set in the portal, and kept sealed.** A password or a tile key used
to be the deployment's alone — an environment variable or a mounted file, set by
whoever runs the server — so connecting a warehouse from the portal produced a
definition naming `${secret:warehouse_password}` and nothing anywhere to answer
it. Settings → Secrets, the datasource wizard's password field and a map's "Set
key" now store a value in the project, sealed with AES-256-GCM under
`CRONOS_SECRETS_KEY` and bound to its organisation, project and name. Nobody
reads one back: there is no request that returns a value. Settings lists every
secret the project's definitions use and says whether the project stores it, the
deployment supplies it, or nothing does — which is where a map without its
basemap and a source that will not open both show up. A change applies at once:
the datasources that read the secret are opened again, a map's next render uses
the new key, and every other replica notices within thirty seconds. A pipeline
sets them with `PUT /v1/secrets/{name}`. See "Secrets" in
[docs/deploying.md](docs/deploying.md).

**A database connected through the portal opens.** The datasource wizard asked
for a password, wrote `${secret:<name>_password}` into the connection string,
and threw the password away. Every database connected that way was listed in the
catalogue and could not be opened until somebody set an environment variable and
restarted the server. The password is now stored as that secret before the
source is published.

**A MySQL or SQL Server source connected through the portal connects.** The
wizard wrote every database as a URL. MySQL's driver cannot read one — it
takes `user:password@tcp(host:port)/db` — and SQL Server's reads a URL's path as
the instance name, so the database went where nothing reads it. Each is now
written in its own driver's form.

**Moving a database source to another host from the portal moves it.** The
edit form kept the stored connection string whatever was changed on screen, so
a source given a new host, port, database or user went on connecting to the
old one, with nothing saying so.

**`${secret:name|url}` puts a secret into a URL encoded.** A password with a
space, an `@` or a `/` in it broke any connection string that is a URL, and the
only remedy was to store it percent-encoded by hand. With `|url` the server
encodes it where it is substituted and the secret holds the password itself.
The wizard writes new Postgres and SQL Server sources this way; a definition
written by hand can do the same.

**A dataset joining a database whose password is a secret works.** The
single-database path resolved the reference and the federation did not, so
DuckDB was asked to attach the literal text `${secret:…}`: the source answered a
report over itself and failed the moment a dataset joined it to anything else.

**Requiring two-factor, and granting an organisation role, work from a portal
served on its own origin.** Both are PUT requests, and PUT was missing from the
methods the API allows across origins, so the browser refused them before they
were sent and the portal reported a network error. Every method a handler
answers is now checked against that list.

**A viewer can no longer read a datasource's definition.** It can hold a password
written inline, and names the host and account every report reads with; nothing
a viewer does needs either. `GET /v1/definitions/DataSource/{name}` answers 404
to a viewer, as it does for a report they were not granted.

**On a deployment serving several projects, a project reads only its own
secrets.** Any project could name any secret in the deployment's environment or
secrets directory — so an editor in one could publish a datasource whose
connection string points at a host of their own and names another customer's
warehouse password, and cronos would send it there. A project of several now
reads its own stored secrets, files under `CRONOS_SECRETS_DIR/<org>/<project>/`,
and the deployment names listed in `CRONOS_SHARED_SECRETS`. See Upgrading.

**Maps pan and zoom, over OpenStreetMap, Mapbox or Google Maps.** A map was a
picture fitted to its data: no way in, no way out, and a basemap only if the
author typed an XYZ template and its credit line by hand. It is a window onto
the world now — drag to move; ⌘ or Ctrl and scroll, a trackpad pinch or two
fingers to zoom about the point under them; buttons and the keyboard for the
rest — with the tiles following at the zoom the screen can show. A plain scroll
wheel still scrolls the page, and one finger still scrolls a phone past the map:
a map embedded in somebody else's application must not take their page from
them. `basemap: {provider: openstreetmap | mapbox | google, style: …}` names a
tile source cronos knows the terms of, and cronos writes what those terms ask
for — the credit line in the provider's own words and links, the logo on the
map, Google's copyright for whatever imagery is in view, and the session Google
needs minted before its first tile. Keys come from the server's secrets, never
from a definition: `CRONOS_SECRET_MAPBOX_TOKEN` and
`CRONOS_SECRET_GOOGLE_MAPS_KEY`. A deployment without one draws the map without
its basemap and says so. A URL template still works for everything else, with
`{r}` for high-density tiles and a `${secret:tiles-…}` key where the tile server
needs one. See "Maps" in [docs/report-format.md](docs/report-format.md) and
"Map basemaps" in [docs/deploying.md](docs/deploying.md).

**Routes, hexagons and clusters, and points coloured by what they are.** Three
more map layers. `line` strokes the LineStrings in the geometry field that
`polygon` reads the areas out of, shaded by value — roads, pipelines, and ferry
crossings as MultiLineStrings. `hexbin` folds points into hexagons `hexKm`
across and shades each by the total inside it, with the measure's own
aggregate, and refuses `avg` for the reason a folded choropleth does. `cluster`
draws points that would overlap as one counted circle that separates as the
reader zooms in, or when it is clicked. `series` on a map colours dots,
bubbles, clusters and flows by a category, with a legend — and is refused
beside the layers that already spend colour on the value.

**Maps print.** A paginated output drew a line saying to open the report in a
browser where a map was asked for. It draws the map now, in its own
proportions — regions, routes, hexagons, dots and flows as vector marks, holes
cut back out of the regions they are in, and the legend — without the basemap,
whose tiles are a third party's and not ours to print.

**A map drawn from part of its data says so.** A map reads at most 5,000 rows,
like every chart, and one that had more was drawn as if it were all of them —
with its regions, and now its hexagons, added up from the rows that fitted and
nothing on the page to say the rest were missing. It asks for one row past the
cap, and when it gets it the map says so, under itself and on paper, and says
what that does to its totals.

**A basemap's key is a secret named as one.** A tile key is in every tile
request, so whatever secret a basemap names is sent to every reader's browser.
Without a rule about which secrets those may be, an author could read the
warehouse password by putting `${secret:warehouse-password}` into a tile URL
and opening the network tab. A basemap may only name a secret called
`mapbox-…`, `google-…` or `tiles-…`, which is refused otherwise when the report
is saved and again when the tiles are resolved; a Mapbox secret (`sk.`) token
is refused outright. Google's key never reaches a log line: net/http quotes the
URL it failed to reach, and the key is in it.

**An OpenStreetMap basemap drew a map of refusals.** Tile requests were sent
with `referrerpolicy="no-referrer"`, to keep our customer's page path from the
tile server — and OpenStreetMap blocks a tile request that carries no Referer
at all, as does a Mapbox token restricted to a domain. They send the page's
origin now, and still nothing past it.

**Every dot on a map was placed on a forty-kilometre grid.** Map coordinates
went through the charts' number helper, which rounds to three decimals — a
sub-pixel in a bar chart's units and forty kilometres in world units, where the
planet is 1.0. London drew at 0.5 instead of 0.4996, and on a map of one city
every dot shared a handful of places while every radius, worked out as a
fraction of a viewBox a few thousandths across, rounded to nothing: the dots,
the heat field and the flows were not drawn at all. Map geometry is written to
nine decimals now, and paths to eight, which is under a pixel at the deepest
zoom a tile server serves.

**The heat layer painted a grey sheet, and flows were white.** Stroke inherits,
and the embedded report's grid sets one a unit wide — on a map, the width of
the planet. Every heat disc drew it over the map beneath; and the rule giving
regions their hairline edge was written for every path, so it outranked the
flows' own colour and drew them in the surface colour at 0.6px. The map sets no
stroke anybody did not ask for, and the hairline is the regions' alone.

**A map's legend reads in round numbers.** The breaks between bands were
interpolated between two values and printed whole: "833.33–966.67" between two
counts of parcels, and "36.00" for a break a hair over 36. They are rounded to
three significant figures where they are made — to whole numbers when every
value is one — and kept between the two values each was taken from, so a region
shaded in a band is always inside the range the legend gives it.

**The demo has a parcel network to put on a map.** `demo/seed.sql` adds
depots, nine hundred generated deliveries around them, service zones, trunk
routes and the transfers between depots. "Where the parcels go" draws them with
every layer over OpenStreetMap and Mapbox, and prints; "The network on Google
Maps" draws them over Google's road map, satellite imagery and terrain, on a
screen of their own as Google's terms require.

**A report reads as a dashboard.** Every block had a row of its own, so a chart
with three bars was drawn at the width of a three-column table and there was
nothing to compare across. Charts share a row now and a table keeps one to
itself — its columns have minimum widths, so half a row is where it would start
scrolling sideways. The order is still the author's: blocks are grouped rather
than packed, because packing fills a gap by lifting a later block above an
earlier one. Stat tiles are sized against the column the report is drawn in
rather than the window, which differ by the width of the navigation, and stop
growing at 320px, so a report with two figures no longer gives each of them half
the page.

**A table is as tall as its rows.** Its window was 420px whatever the query
returned, so a three-row answer sat on three hundred pixels of nothing — which
reads as a load that failed rather than as a short result. It sizes to the rows
now, up to the same cap, so a million-row table is still virtualised.

**A table's headings scroll with its rows.** The rows had a horizontal scroller
of their own, so on a narrow screen dragging them sideways left the headings
behind and every column was labelled with its neighbour's name. At phone width
the column off the edge was the measure — the one the report exists to show.
Headings and rows share one scroller now.

**A project can connect more than one datasource, without a restart.** It
could hold several — the registry has routed a dataset to the warehouse it
names since it existed — but only ones the process booted with. A source
published through the API was stored, listed in the catalogue, and had no
connection behind it: the Test button answered "no such datasource" and every
report reading it answered 500 until somebody restarted the server. So the
ordinary way to give a project its second warehouse was a YAML file and a
deploy, on a deployment whose portal has a four-step wizard for exactly that.
The registry adopts a published source now, replaces the connection when an
edited one is re-published, and closes it when the definition is deleted.

**The portal offers to connect one.** "Connect a source" and "New dataset"
existed only on the sample-data page. A connected deployment could edit and
delete the sources it started with and add nothing — the wizard was written,
published correctly, and nothing linked to it. Clicking it would also have
crashed the page: the live branch returned before two hooks that the panel
needed, so opening one rendered more hooks than the render before it.

**A deleted definition stops being served.** Deleting went to the store and
stopped there, so on a database-backed deployment the report somebody had just
removed kept rendering — until a restart, at which point it vanished for a
reason nobody was still near. A datasource kept its connection pool open too.

**The datasource readiness check is per project and asks each time.**
`/v1/ready` lists one `datasources:<org>/<project>` check rather than one per
source, because the per-source list was fixed at startup and could not mention
a source connected afterwards — readiness would read healthy while a report
failed. The message names each source that did not answer.

**Who may open a report has its own control.** It was a section of the share
panel, so the answer to "who can read this" was behind a button about links.
Report pages now offer **Access** to an administrator, next to Share.

**A grant to a name nobody holds is refused.** `Grant` checked that a subject
was non-empty and not that it was anybody — unlike adding somebody to a group,
which has always checked. That mattered more than it sounds: the *first* grant
on a report is what makes it restricted, so a mistyped account id did not grant
nothing, it took the report away from everybody who could read it and gave it
to no one, with a grant in the list and a padlock on the page to say it had
worked. Revoking is deliberately not checked the same way — a grant naming
somebody who has since left has to remain removable.

**An organisation's administrators get the interface their role gives them.**
An owner or an admin of the organisation holds project administrator in every
project in it, with no membership in any of them — the server has always
decided that way, and the session has always carried `orgRole`. The portal read
the project role alone and copied it upwards, so somebody who administers the
whole organisation was shown, and limited to, a viewer's interface: no way to
connect a datasource, no way to say who may open a report, while every endpoint
behind those controls would have answered yes. One rule decides it now, the one
`lib/workspace.ts` already had.

**A report can be assigned to somebody who has been invited.** A report is
restricted by its first grant, so "invite Sam and give them the receivables
summary" had to be done in that order and then remembered — and the way it was
remembered was somebody coming back days later, if at all. Granting up front
was refused, because there is no account to name yet. A grant may now name the
address an invitation was sent to; it matches nobody, because there is nobody
to match, and it is rewritten to name the account the moment the invitation is
accepted. An address nobody invited, an invitation that has expired, and one
in another project are all refused.

**The project switcher works on a connected deployment.** It drew the sample
directory: two organisations nobody belongs to, and clicking a project in them
changed nothing, because the project is inside the token and only the server
can mint one. `/v1/auth/project` has answered both halves the whole time —
where this session may go, and moving it there — and nothing called it.
Switching mints a new token, takes the role the new project gives (routinely
not the one just held), and empties the query cache on the way, because every
key in it belongs to the project being left. The list is asked for only while
the menu is open, and the project the session is in is always among them —
the account that set the deployment up has an organisation role and no
membership row, so the server answers with an empty list and a `current`.

**Entering a project says what role it gave you.** `POST /v1/auth/project`
answered with a token and a project name. A caller could not tell an editor
from a viewer without decoding the token or guessing from a list it fetched
minutes ago.

**A datasource that cannot be opened is visible to readiness.** It is not
registered, so nothing probed it and `/v1/ready` answered healthy for a project
holding a definition that fails every report reading it. It is degraded now,
naming the source, and 200 — the reports that do not read it still work.
Asking the test endpoint about one answers with the reason rather than "no such
datasource", which is the answer for a name nobody defined and sends somebody
to look at the wrong thing. Deleting it, or publishing one that opens, clears
it without a restart.

**Two live checks, for two properties a unit test kept being green about.**
`scripts/live-access.sh` assigns a person and a group to a report and proves
every other way in refuses everybody else: running it, reading its definition,
mailing it, minting a public link, and running its schedule by hand.
`scripts/live-datasources.sh` connects three datasources to a running server
and proves each dataset reaches its own database. `scripts/live-projects.sh`
serves two projects from one process and moves a session between them. All
three are in `make live`.

**The portal draws every chart type.** It drew one. `block.chart !== 'bar'` was
the whole of it, and a line, a map, a funnel or a gauge came back as "line
charts need a newer portal" — for a report the server had rendered perfectly,
in a message that blamed the reader's portal for a gap between two parts of
cronos. It was the third renderer of the same payload and the one nobody looked
at.

There are two browser renderers now rather than three implementations:
`@cronos/charts` holds the drawing, and the embed and the portal both use it.
It has no runtime dependencies, which is what lets an application deliberately
outside the package workspace share it without coupling anything. One
stylesheet too, so a report cannot be drawn one way here and another in a
customer's page. A shadow root scopes it for the embed; in the portal it is
wrapped in `@scope (.cronos-chart)` and a cascade layer, because a page has no
boundary, and a rule written for a shadow root — `.grid` — would otherwise
reach everything around the chart.

**Text blocks are drawn.** Neither browser renderer had a case for them, so a
`kind: text` block — prose the author wrote by hand, which the format has
carried since it had four block kinds — came back as "this block needs a newer
viewer" in both. Fixing it in the shared renderer fixed it in both at once,
which is the point of there being one.

**An author chooses how each filter is operated.** `control:` on a filter picks
the interface — `calendar`, `range`, `presets`, `dropdown`, `radio`,
`checkboxes`, `search` or `slider` — and every renderer honours it. A status
with four values and a status with forty want different controls, and only the
person who knows the data knows which. A control that cannot operate its type is
refused when the report is stored, so a calendar on an enum is an error where it
was written rather than a guess in three renderers. Omitting it takes the type's
default, which the server resolves once so the portal and the embed cannot
disagree.

**The portal's date filter is a calendar.** It was a raw browser `dd-mm-yyyy`
box — the one element on the page wearing the operating system's opinion rather
than this one's. `@mantine/dates` had been a declared dependency that nothing
imported for as long as it had been declared.

**A combo, a waterfall, an area and a gauge look like themselves on the
canvas.** They were drawn with the nearest component that already existed, which
was worse than drawing nothing rather than better: a waterfall came out as a
plain bar chart, a combo as the same chart without its line, an area as a line
with nothing under it, and a gauge as a stat tile adrift in a card three times
its height. Each was a confident picture of a chart the report does not draw.
They have their own shapes now, captioned as sketches, like every other type the
canvas has no component for.

**The builder canvas draws every block it offers.** The palette gained nine
chart types and the canvas had a component for four of them; the rest hit
`default: return null` and drew an empty cell where the author had just dropped
a block. Each now has a sketch — the chart type's own shape, captioned so it is
not mistaken for a preview of the data.

**Three charts were laid out wrong at full width.** A line chart's tick labels
were clipped to their last characters, so "60,000" rendered as "000" — not a
smaller label but a different number. A heatmap's cells were square, which in a
full-width panel made a four-by-three grid taller than a screen; a treemap's box
was uncapped for the same reason. Found by rendering the demo report full-page
and looking at it, which no assertion in either suite was in a position to do.

**`scripts/live-*.sh` run under bun.** Five of them executed `node` directly, so
`make ui` and every live check failed on a machine with bun and no node — which
is the documented toolchain. `scripts/dev.sh` had already been fixed for exactly
this and carries a comment about it; the others had not.

**A demo report that shows the charts.** `billing-shapes` draws the same
invoices as a gauge, a line, a combo, a donut, a funnel, a waterfall, a heatmap,
a treemap and a stacked bar, with a filter bar over them and a paginated output
of the same layout. The demo previously used `chart: bar` twice and nothing else.

**Charts are printed.** A paginated output dropped them: a report with charts
produced a PDF that simply did not have them, and this file's own description of
the format said they came out as static images. They are typeset as vector marks
now — the same palette, the same tick labels and the same numbers as the browser,
because the arrangement is worked out once on the server and both renderers place
what they are given. A layout of charts and no table is a valid paginated output.
`map` is the exception and prints a line saying to open the report in a browser:
its geometry travels as SVG paths and a typesetter wants vertices.

**The report draws its own filter bar.** `spec.filters` has always been
described as "one control on a report's filter bar" — the coverage notes on
every block, the `filters` property and the definition all assumed one existed.
Nothing drew it, so every host page built its own and reimplemented which
operator a date range sends. A date now renders a from/to pair and sends
`between`, `gte` or `lte` depending on which ends were filled; an enum renders
its values and sends `in`; free text sends `contains`. A host with its own
controls sets `controls="none"` and keeps driving the property.

**Filters can be authored in the builder.** They were stored and carried, but
neither written nor read by the report form — so a report could be given filters
in YAML and then never changed from the builder, and the form could not create
one at all. There is an editor for them, with a field picker per dataset the
report reads.

**Upgrading.** An embedded report with filters now shows a bar it did not
before. Set `controls="none"` on `<cronos-report>` to keep the previous
behaviour.

**Six more chart types: combo, funnel, waterfall, heatmap, gauge and treemap.**
`metrics:` is the mechanism under two of them — a list of measures replacing
`y`, so a combo draws bars and a line against shared buckets, and a funnel can
take its stages as separate columns, which is how most warehouses model one. A
funnel over rows of a stage dimension works too and comes back largest-first.
See "Several measures at once" in [docs/report-format.md](docs/report-format.md).

**A second axis is opt-in, per measure, and never a default.** Two scales on one
plot is the most-flagged mistake in charting: where the axes line up is a choice
nobody made, so the chart shows a correlation that is not in the data. Sharing
one scale is what a combo does unless a measure carries `axis: secondary`, and
the viewer marks that track "(right)" in the legend — otherwise a reader has no
way to know the line is not comparable to the bars beside it.

Waterfalls accumulate their running total on the server and append a closing
bar, so the last bar lands where the arithmetic says rather than where two
languages' float addition disagreed. Heatmaps come back dense, with a pair no
row matched marked `empty` rather than dropped — "no rows" and "rows totalling
nearly nothing" are different answers. A gauge's arc is capped at its target and
beating it is said in words, because an arc drawn to 180% wraps past its own
start and reads as 80%. Treemaps are squarified on the server and nest when
`series` is set.

Funnel stages and flat treemap rectangles take a new **ordinal** ramp — one hue,
stepped — rather than categorical hues, because swapping two of them changes
what the chart says. Waterfall rises and falls take a diverging pair, blue and
red rather than green and red: that is the one pair a colourblind reader cannot
separate, on the one chart whose whole point is which side of nothing a bar is
on. Both ramps were validated against this viewer's own light and dark surfaces.

The embed bundle is 12.5 KB gzipped against its 40 KB budget, still with no
charting library.

**Seven more chart types, and maps.** A report drew bars and nothing else. It
now draws `line`, `area`, `pie`, `donut`, `scatter`, `bubble` and `map`, and any
of the categorical ones can split by a second dimension with `series:` —
stacking with `stacked: true` on `bar` and `area`. A map takes a list of layers
rather than a type per combination: `polygon` shades regions from a GeoJSON
field, `heat` spreads point values into a density field, `bubble` and `scatter`
place them, and `flow` draws an arc from each origin to its destination. See
"Charts" and "Maps" in [docs/report-format.md](docs/report-format.md).

Geometry is a column of GeoJSON — what `ST_AsGeoJSON` returns in PostGIS or
DuckDB spatial — so there is no bundled atlas to keep current and no list of
countries cronos knows about. The server projects to Web Mercator, simplifies,
and sends SVG paths, which is why the viewer needs no map library: the whole
embed bundle is 9.5 KB gzipped against a 40 KB budget, and Leaflet alone is 40.

A basemap is opt-in and empty by default, because it is a request from the
reader's browser to a third party we would otherwise have chosen for them. Set
`map.basemap.url` to any XYZ template and `map.basemap.attribution` to the
credit line that source requires; https is enforced, since a browser blocks
mixed-content tiles on an embedded report silently.

**Upgrading.** `chart:` was an unchecked string and is now a closed set, so a
report with a typo — or with a chart type that was never drawn — is refused
when it is stored rather than rendering "…charts need a newer viewer" months
later in somebody's browser. `bar`, `line` and `area` are unchanged. Anything
else in an existing definition was already not being drawn.

**The builder stops offering charts the viewer cannot draw.** It listed line
charts, wrote `chart: line`, and the viewer answered "line charts need a newer
viewer" — blaming the reader's browser for a gap between two parts of cronos.
Both ends now know the same list.

**A Jasper pie imports as a pie.** It used to arrive as a bar chart, with a
finding explaining that cronos had no pie. It has one.

**The parameter editor's checkboxes are styled.** `Checkbox.layer.css` was
never imported, so "Required" and "Accepts several" rendered as unstyled
browser checkboxes beside a Mantine label. (`Switch` has the same gap and still
does; it is used on the schedule, fields and people forms.)

**Object stores and cross-database joins actually run now.** A dataset with
`driver: object-store`, or with more than one source, resolved to "rebuild with
`-tags duckdb`" — in every build, *including* one made with that tag. The
federation engine was complete and tested and nothing imported it, so the
message named a rebuild that changed nothing. It is wired into the registry,
and a `-tags duckdb` build reads a Parquet, CSV or JSON lake and joins it
against a warehouse. A pure-Go build still says `-tags duckdb`, and now that is
true.

Nothing to do for a deployment reading one SQL database per dataset: that path
is unchanged and the default build stays pure Go with no cgo.

**Object-store credentials reach the store.** `credentials:` was parsed into
the definition and never passed to anything, so a private bucket could not be
read at all — and `${secret:…}` in it was not resolved either, which would have
signed requests with the literal text of the reference. It now takes
`key_id=…;secret=…` pairs, plus `session_token` and `account_id` where the
store wants them, scoped to that source's own URI so two lakes with a key each
authenticate as themselves. `credentials: chain` takes them from the instance's
own identity instead, with no key in the definition. Bad pairs are refused when
the definition is saved rather than as a 403 months later, and a credential on
a URI that cannot use one is an error rather than silently ignored.

**A lake whose schema drifted keeps reading.** Partitions are unioned by name,
so a column added in one month and a decimal widened in another no longer fail
every query over the whole range with a cast error naming a file.

**A failed connection no longer prints the password.** The reason a datasource
would not open was assembled without the DSN, but the driver puts it back:
`Cannot open file "duckdb://user:password@host/db"` is the driver's own text,
and it went to the startup log. Resolved secret values are now removed from the
error. This was reachable for any `driver: duckdb` source in a federation
build.

**Organization roles exist, and a support engineer can reach a project.**
`principal` has had org roles since before 1.0 and nothing ever set one, so
`CanAdminOrg` was always false and the promotion it guards never fired — while
`docs/tenancy.md` described an org owner or admin entering any project in their
organization without a project membership. The capability was documented and
absent. It is granted by a platform administrator now, carried in the session,
and spent through `POST /v1/auth/project`, which mints a new session naming the
project rather than widening the one in hand.

Nothing is granted by anything the holder sends: an org role enters every
project in the organization, so a claim that could set it would be a claim that
grants administration of everything the organization owns. A deployment that
grants none is unchanged.

**A lake can live somewhere other than Amazon.** `endpoint:` on an object-store
source points reads at MinIO, Ceph or an appliance on an internal address; the
scheme decides TLS, and buckets are addressed by path. Without it every request
went to AWS, and a bucket that is not there comes back as an empty lake rather
than as a store that was never reached — so a deployment with an on-premises
lake was reading nothing and being told nothing.

**`cronos_federations_mounted` counts the query engines held open** over other
people's databases. The only gauge here not meant to be zero: what matters is
that it settles rather than climbs, because mounts are cached per set of
sources and a rising number means datasets are mounting per query. See
[docs/deploying.md](docs/deploying.md).

**`cronos-user -platform` finishes what it starts on a new account.** Creating
the first administrator of a fresh install in one command — `-email … -platform`,
the way `docs/deploying.md` documents it — created the account and then failed to
grant the permission: the grant was handed an ID the creation had not passed
back, so it answered "no such person" and the command exited 1. What was left
behind was an account that could sign in and administer its project but not the
deployment, reported as a failure, so the obvious next move was to run it again
and be told the account already existed.

Nothing to do if you worked around it — the account is real, and re-running
`cronos-user -email … -platform` grants the permission to it now. Granting to an
account that already existed was never affected, which is the path a locked-out
deployment takes.

**New: `cronos-user -if-empty` does nothing if the deployment already has an
account.** For provisioning that runs on every start rather than once by hand: a
container entrypoint, or the development script in this repository. Without it
the second run is an error a start-up script has to tell apart from a real one.

**Publishing a definition with new fields mid-rollout takes old instances
down.** Not new behaviour and not a change — a build refuses a definition naming
a field it does not know, which is the strictness that catches a typo in a
report. It had simply never been written down that the same rule applies across
a rollout, where a document written for the new version is one the old one will
not open on restart. Roll out first, publish second; see "A rolling deploy" in
[docs/deploying.md](docs/deploying.md).

### Upgrading

`uri:` on an object store is a prefix and has always been read as one — it is
now documented as one and refused at startup when it names a single file,
naming the pattern it looked for. A definition pointing at `events/2026-01.parquet`
should point at `events/`.

A dataset that joins sources must name each one with something SQL can use. A
datasource whose name holds a dash needs `as:` on the reference; the error says
so. Datasets reading a single ordinary database are unaffected.

Organization roles add a table, applied on first start after the upgrade.
Nothing else changes for a deployment that grants none, and there is nothing to
do unless you want one.

An on-premises object store that was silently reading nothing needs `endpoint:`
adding to its datasource. It will have been failing as an empty result rather
than an error, so a lake that has "no data" and should have some is the shape
to look for.

Set `CRONOS_SECRETS_KEY` — 32 bytes or more, generated rather than typed — to let
the portal store secrets. Nothing else changes without it: the portal says what
to set, and every secret still resolves from the environment and the secrets
directory as before. A deployment set up through first-run setup from this
release has one already. Back it up, and not beside the database's backups — see
"Backing up" in [docs/deploying.md](docs/deploying.md). Stored secrets add a
table, applied on first start after the upgrade.

A deployment with `CRONOS_PROJECTS` whose projects read secrets from the
environment or the secrets directory must now say which: list the names every
project may read in `CRONOS_SHARED_SECRETS`, move a project's own into
`CRONOS_SECRETS_DIR/<org>/<project>/`, or store them in that project through the
portal. A datasource still naming one is not opened, and the startup log names
the secret it could not resolve. A single-project deployment is unaffected.

---

## v1.2.4 — 2026-09-11

A security release, and the one to be on. **Upgrade.** The row-scope fix below
matters to any deployment that embeds a report, and the flaw is older than
v1.0.0.

A security review of the code that predates the recent work — the tenancy and
row-scope engine, and authentication. Four findings, all fixed. They are older
than any release in this changelog.

**Security: a row scope could confine on a value the caller supplied.** The
check that refuses a row-scope predicate which reads no `.scope` value tested
only that the predicate had *some* template hole, so one reading
`{{ .params.customer_id }}` was accepted. Parameters are merged from the request
body wherever the host did not pin them, so an end user could send
`{"params":{"customer_id":"c-2"}}` with a token confining them to `c-1` and read
another customer's rows. **This inverts the product's central claim.** It needed
a dataset written that way, which `docs/tenancy.md` pushes authors towards for
datasets a schedule also reads. Publishing now refuses such a definition, and
the compiler independently matches no rows — because publishing validates only
at publish, and a deployment that already stored one would otherwise keep
serving it.

**Security: a second factor could be bypassed three ways.**

- Ending sessions minted a replacement that dropped the enrolment fence. On a
  project requiring a second factor, an account with none gets a session
  restricted to the enrolment routes — and `/v1/auth/sessions/end` is one of
  them. The replacement it handed back was unrestricted, so a password alone
  reached the whole portal with no factor ever enrolled.
- Replacing recovery codes required no proof. Those codes are accepted as the
  second factor at sign-in, so a stolen session could mint itself ten, sign in
  with one, and remove the factor with another. It also silently invalidated
  the codes the account holder had printed. It now needs a current code, the
  same as removing the factor does.
- `DELETE /v1/auth/factor` was the one factor route taking a guessable code with
  no rate limit, while the comment above it said removal was limited. It is now.

Also reviewed and sound, checked rather than assumed: SQL injection across the
query builder and every dialect, token forgery and audience confusion, tenancy
isolation, reset and invitation tokens, TOTP drift and replay, account
enumeration, and OIDC state, nonce, issuer and audience validation.

---

## v1.2.3 — 2026-09-11

A security release. **Upgrade if you installed the `.deb`, `.rpm` or `.apk` of
v1.2.0, v1.2.1 or v1.2.2.** The tarballs and the container image are unaffected.

**Security: a local privilege escalation in the Linux packages.** The
postinstall script created `/var/lib/cronos/definitions` with `install -d`,
which follows a symlink at the target and applies the requested ownership to
whatever it points at. That directory lives inside one the `cronos` service
account owns, so that account could replace it with a link to `/etc` and wait:
the next `apt upgrade` re-ran postinstall as root and handed `/etc` over,
which is root by way of `/etc/cron.d` or `/etc/ld.so.preload`. It defeated
every hardening line in the systemd unit.

**Affects the `.deb`, `.rpm` and `.apk` in v1.2.0, v1.2.1 and v1.2.2.** It
requires an attacker to already control the `cronos` service account, so a
compromised cronos became a compromised host rather than a contained one. The
tarballs and the container image are unaffected. The script now refuses to
follow a symlink and never re-permissions a path that already exists, and the
unit uses systemd's `StateDirectory=`, which creates the directory safely
before every start.

**The release is published as a draft and made visible only after it verifies.**
goreleaser signs and uploads in one step, so the check that used to run before
publication now runs after it — and a check after the fact gates nothing. A
release whose signature or SBOM does not check out now stays a draft.

**The licence-boundary gate had two silent passes.** Swapping the two `files:`
blocks — community carrying the commercial licence and enterprise carrying the
BSL — and adding a third archive bundling `cronosd-ee` with the community
binaries both reported ok. The licence is now checked per archive rather than
per file, and archive ids are read from the config rather than assumed.

**A personal confinement is now tenant-scoped too.** `SetUserScope` read the
principal only to record who set it, so it changed — and deleted — the personal
scope of any account in the deployment. Deleting one widens what somebody sees,
because a person's own scope overrides their groups'. Nothing routes to it
today, which is why this is a follow-up rather than part of v1.2.2; the gap was
in the method, and the route is the part somebody adds later.

`docs/tenancy.md` now lists every route that consults a grant, and states
plainly what a grant does not restrict: the dataset behind a report stays
readable, so the query, the table and column names and the row-level predicates
are visible to anybody in the project. A grant names a report, not a warehouse.

---

## v1.2.2 — 2026-09-10

A security patch. Upgrade if you use per-report grants; nothing here changes
behaviour for a deployment that has created none.

**Security: per-report grants were bypassable through four other routes.** The
grant check introduced in v1.1.0 was wired to the report read and the
catalogue, and nothing else. A security review of that release found the rest:

- **`GET /v1/definitions` had no authorization beyond tenancy.** Any project
  member could list every report and read the full YAML of one they had been
  refused — and through its dataset, the query behind it, the table and column
  names, and the row-level predicates. This made the whole feature advisory:
  the catalogue hid a report and this endpoint served it. Now gated the same
  way, answering 404 for a report the caller may not open. **Datasets and
  datasources remain readable** — a grant restricts a report, not the
  warehouse.
- **`POST /v1/reports/{name}/send`, `POST /v1/shares` and
  `POST /v1/schedules/{name}/run` consulted no grant.** An editor refused a
  report could still mail it to arbitrary addresses, turn it into a share link
  that opens with no account at all, or run its schedule. All three are gated
  now.
- **The catalogue's schedule list named restricted reports.** The filter was
  applied to the report list and not to the schedules thirteen lines below,
  which carry the report's name, cadence and delivery channel.

**Security: group membership was resolved without tenancy.** `GroupsOf` and
`Confinement` joined group membership by account alone. A grant names a group
by *name*, and names are unique per project only — so a membership row
belonging to another project satisfied a grant here. `AddToGroup` also never
checked that the account it was given belonged to the caller's project, so an
administrator could bind any account in the deployment to a group whose name
they chose. Both are fixed, and moving somebody between projects now clears
their membership.

Nothing here changes behaviour for a deployment that has created no groups and
no grants.

## v1.2.1 — 2026-09-10

**Fixes a first run that could not finish.** On v1.2.0, leaving the definitions
field blank in `/setup` wrote a configuration with no `definitions:` value. The
next boot fell back to config's default of `examples` — a relative path that
suits running from a checkout and does not exist for a service started from `/`
— and the server refused to start with `lstat examples: no such file or
directory`. The only way out was hand-editing the file setup had just written,
which is precisely what the page exists to avoid.

Setup now always writes an absolute path, defaulting to a `definitions`
directory beside the configuration, and creates it. **If you set up a
deployment on v1.2.0 and it would not start, add a `definitions:` line to
`/var/lib/cronos/config.yaml` or upgrade and set up again.**

Found by installing the published `.deb` rather than by any test. There is a
test now.

## v1.2.0 — 2026-09-10

A minor: cronos gained a way to configure itself and a way to be installed, and
nothing an existing deployment depends on behaves differently. A container or a
unit that already sets `CRONOS_SIGNING_KEY` reads no configuration file, never
sees `/setup`, and boots exactly as it did on v1.1.0.

**A first run configures itself through /setup.** A deployment with no signing
key now starts and serves that one page instead of refusing to boot. Set the
administrator and where the data lives, and cronos writes
`/var/lib/cronos/config.yaml` — generating the signing key itself, because it is
the root of trust for every token the deployment issues and nobody should be
choosing a memorable one — then restarts into it.

**The environment still wins, so nothing changes for an existing deployment.**
A container or unit that already sets `CRONOS_SIGNING_KEY` never reads a
configuration file and never sees `/setup`. This is a pure addition: there is
no deployment whose behaviour is different.

**Setup needs a token from the machine.** Setting the signing key through a web
page means that for a moment the deployment's root of trust belongs to whoever
finishes the form, so cronosd writes a random secret to
`/var/lib/cronos/setup-token`, mode 0600, and logs the path — never the value.
Nothing can be configured without it. It is single use and deleted on success.
The bar to bootstrap stays what it has always been: shell access on the box.

While unconfigured, `/v1/ready` answers **503** so a load balancer does not send
anybody to a server that cannot render a report and is about to restart.

The administrator is created on the second boot, by the configured server that
has a database — what passes between the two is a bcrypt hash, never a
password. `config.yaml` is refused if it is readable by anybody but its owner.

The systemd unit is now `Restart=always` with a start limit, because setup
finishes by exiting cleanly and `Restart=on-failure` would leave the service
stopped at exactly that moment. See "First run" in
[docs/deploying.md](docs/deploying.md).

**Linux packages.** `.deb`, `.rpm` and `.apk` for amd64 and arm64, alongside the
tarballs. They install the binaries, a systemd unit that is already correct, and
`/etc/cronos/env` as a config file — so an upgrade replaces the binary and
leaves your signing key alone. The unit ships from `packaging/linux/` rather
than being copied out of the documentation, because two copies of a unit drift
and the one that drifts is the one nobody runs. `typst` is a recommendation, not
a dependency: every path except paginated output works without it.

Nothing is enabled or started on install. A server with no signing key would
only crash-loop, and an operator reading that instead of a configuration file is
worse off than one reading nothing.

**Releases are cut by goreleaser.** `.goreleaser.yaml` replaces
`scripts/dist.sh`. The archives, their names, the SBOMs and the signature are
unchanged, so nothing an existing download depends on has moved.
`scripts/check-release-parity.sh` now reads the new config and gained two
checks: that every command reaches the packages as well as the tarball and the
image, and that the enterprise archive still carries `ee/LICENSE` — the
distribution half of the licence boundary, which a build graph cannot see.

`make dist` is now `goreleaser release --snapshot --skip=sign` and needs
`goreleaser` and `syft` on PATH.

---

## v1.1.0 — 2026-09-07

A minor rather than a patch because the API gained endpoints, and not a major
because nothing an existing deployment depends on behaves differently. Upgrading
changes nothing until you create your first group.

**A report can be restricted to named people or groups, and a viewer can be
confined to their own rows.** Two things a project role could not express: a
finance department where some people read the receivables summary and others do
not, and a regional manager who signs in to read their own region.

**Nothing changes until you use it.** A report nobody has granted stays
readable by the whole project and becomes restricted by its first grant; a
viewer with no scope reads exactly what they read before. An upgrade is a
no-op.

Grants live against a report rather than inside its YAML, so changing who may
read something is an administrator's action and not a new version of the
report — and an editor cannot edit their way past one. A report somebody may
not open is hidden from the catalogue and answers 404 rather than 403, because
a list of names they cannot open is an enumeration oracle. Project
administrators are not subject to grants; they are who adds and removes them.

Confinement is set on a group or on one person, using the same
`rowLevelSecurity` fields an embed token's scope uses. Only viewers are
confined — editors and admins stay exempt so authoring and preview still work.
A person's own scope overrides their groups' rather than merging, and two
groups disagreeing about one field is refused rather than resolved. Changes
take effect within five seconds, the same delay disabling an account has.

Manage it through `/v1/groups` and `/v1/reports/{name}/grants`, both
administrator-only and neither mounted without a store — a file-backed
deployment has nowhere to record a grant, so nobody is restricted and nobody is
confined. See "Who may open which report" and "Confining a member" in
[docs/tenancy.md](docs/tenancy.md).

**"No such schedule" no longer means "this replica has no scheduler".** Firing a
schedule or resuming a run answered 404 for three different situations: a name
nobody has, another tenant's project, and an instance where `CRONOS_SCHEDULER`
was never set. The last one is a schedule the caller can see in `/v1/catalog`
being told it does not exist, and the fix it sends them looking for — a typo —
is not the fix. Those two endpoints now answer **503** with the variable to set,
and keep the 404 for the cases where refusing to confirm a name is the point.
Nothing is disclosed by the change: the caller has already resolved the project,
and `cronos_scheduler_armed` says the same thing.

---

## v1.0.0 — 2026-09-06

The roadmap's v1.0 — *Migrate* — cut as a release. Everything it named has been
in the tree for a while: the JasperReports importer, the HA scheduler with
leader election, SSO and audit in `ee/`, and the deployment documentation. What
this tag adds is the part that was still resting on trust.

**Releases now come from the tag rather than from a laptop**, with an SBOM per
archive and a signature over the checksums — see *Verifying a download* in
[docs/deploying.md](docs/deploying.md). Before this, an archive was built on a
machine nobody else could inspect.

**Three defects that were live in v0.5.0** are fixed below, one of which needs
you to check your schedules. And nine packages that had no test file have one,
including the executor every query in the product passes through.

The version means the format and the API are now under semver, not that the
product is finished. `docs/product.md` still lists what is unproven: the
importer has not met a four-hundred-file estate, and there are no design
partners yet. Those are commercial questions and this tag does not answer them.

**A slow scheduled run can be diagnosed.**
`cronos_stage_duration_seconds{stage="render"|"deliver"}` is a new histogram
covering the two halves of a burst. Nothing counted them before: a burst is
started by the scheduler, so the request histogram sees none of it, and "last
night took four hours" had one number and three candidates behind it. The two
stages are separated because their fixes are in different places — rendering is
your machine and the typesetter, delivery is somebody else's server. See "Where
a slow burst went" in [docs/deploying.md](docs/deploying.md). No new
dependency, and not distributed tracing: a burst calls no other service.

**Every API response carries `X-Content-Type-Options: nosniff`.** The bodies
here are built from a customer's own rows, and one that happens to begin like
markup should not be something a browser is free to sniff into HTML. The
proxy configuration under "Terminating TLS" now also sets the portal's headers,
including `Content-Security-Policy: frame-ancestors 'none'` — cronos has no
iframe path by design, and nothing was applying that decision to the page with
the publish button on it.

**Releases are built, catalogued and signed by CI rather than by a laptop.**
Pushing a `v*` tag now runs `.github/workflows/release.yml`: it cross-compiles
the archives, writes an SPDX SBOM for each from the binaries that actually
shipped, signs `SHA256SUMS` — which covers the archives and the SBOMs — and
publishes the lot as a GitHub Release. Signing is keyless, so there is no key
in this repository and none for you to fetch: what is attested is the release
workflow of this repository at that tag, and `cosign verify-blob
--certificate-identity` is how a download is checked. See "Verifying a
download" in [docs/deploying.md](docs/deploying.md).

Nothing about running cronos changes. `make dist` still produces the same
archives and now writes an SBOM beside each where `syft` is installed; the
release workflow sets `REQUIRE_SBOM=1` so a release without one fails rather
than ships. The container image is still `make image` and is still published by
hand — there is no registry here, which is a decision rather than an omission.

**The SSO state cookie is `Secure` behind a terminating proxy.** It was decided
from `r.TLS`, which is nil on every request that reached cronos through a proxy
that terminates TLS — the arrangement this documentation recommends. The cookie
therefore went out without `Secure` in exactly that deployment, and a browser
will send such a cookie over `http://`. It now follows `CRONOS_BEHIND_PROXY`,
which the rate limiter has always read. **If you run behind a proxy and have
not set `CRONOS_BEHIND_PROXY=1`, set it** — see "Terminating TLS" in
[docs/deploying.md](docs/deploying.md), which is new and has a working nginx
and Caddy configuration, including the `X-Forwarded-For` handling that has to
overwrite rather than append.

**A result set of exactly `maxRows` was refused as "more than `maxRows`
rows".** The row cap declined the limit's own last row instead of looking for
one beyond it, so a datasource capped at a million refused a million and the
hundred-thousand-row spreadsheet export refused the hundred thousand it exists
to allow. Only the boundary was affected; a set under the cap always worked and
one genuinely over it was always refused. Found by the first test the executor
has ever had.

**A schedule naming a channel the deployment has not got is refused at
publish.** It was accepted: `Validate()` asked only that `via` was non-empty,
and the channel was resolved for the first time in the burst, where a missing
one is fatal and the hour is 06:00. Publishing now checks the name against what
the deployment actually configured and says what it has. A deployment with no
channels at all refuses a schedule that delivers, rather than accepting all of
them.

**The portal's schedule form never sent the channel you picked.** Every
schedule it published went out as `email` whatever the picker said, and editing
an existing `via: file` or `via: s3` schedule silently rewrote it to `email` on
save. **Check any schedule that was created or edited through the portal and
was meant to deliver somewhere other than email.** The picker now offers only
the channels the deployment reports, and submits the one chosen.

**Telegram was never a channel, and three places said it was.** The v0.5.0
notes above, `docs/report-format.md`, and the schedule form all described or
offered it; nothing delivers through it. The claims are withdrawn. The portal's
Settings → Channels panel still renders a Telegram section against a fixture —
it is inert, and whether to build the channel or remove the panel is open.

**Tests where there were none.** Nine packages had no test file:
`internal/adapter/driver/sql` — the executor every query in the product passes
through, which is where the row-cap bug above was found — plus
`internal/platform/config`, `internal/app/share`, `internal/core/share`,
`internal/app/send`, `internal/core/document`, `internal/adapter/deliver/file`,
`internal/adapter/audit` and `ee/audit`. Nothing changed for a deployment
except the row cap; the rest is regression cover for behaviour that was already
correct, including the cross-tenant refusals on share links and the path
handling that keeps a customer's name out of a delivery path.

**The signing key can be rotated without an outage.**
`CRONOS_SIGNING_KEY_PREVIOUS` is a comma-separated list of keys that are
verified against and never minted with. Rotation is now: put the new key in
`CRONOS_SIGNING_KEY`, the old one in `CRONOS_SIGNING_KEY_PREVIOUS`, wait 24
hours — the ceiling on any token cronos issues — and unset it. Previously
replacing the key invalidated every session, every share link and every embed
token a host application held, at the instant it took effect, so in practice
nobody rotated. Nothing changes for a deployment that does not set the new
variable. A retired key under 32 bytes is refused at boot rather than ignored.

---

## v0.5.0 — 2026-08-17

The first tagged release. Everything through the roadmap's v0.5 is here: the
engine, paginated documents, the scheduler and bursting, the embed surface and
its tokens, and the authoring portal. Most of v1.0 is here too — leader
election, SSO, audit, and the deployment documentation — with one exception,
below.

**The engine.** YAML definitions with bound parameters and structural row-level
security, over Postgres, MySQL, SQL Server, SQLite and object stores — MySQL was
accepted by every layer and unreachable until this release, for want of one
blank import. Federation across engines behind `-tags duckdb`: one query joining
a customer list in one database to invoices in another, every source attached
read-only. Results are
bounded everywhere and streamed almost everywhere — a render never holds more
than a page, whether the table has fifty rows or two million.

**Documents.** Paginated PDF through Typst, with grouping, page breaks,
subtotals and running headers. Spreadsheet and CSV output. A hundred thousand
rows is the export ceiling and costs about 32MB while the workbook is written.

**Delivery.** A cron scheduler with per-project isolation and leader election,
so every replica can be armed and exactly one fires. Bursting renders one
document per recipient — 560–650 PDFs per second on the machine in
[docs/deploying.md](docs/deploying.md). Email and object-store
channels, retries per recipient, alerts to a person when a run fails, and run
history that says what was delivered to whom. A burst cut in half resumes
without sending anybody two.

**Embedding.** Audience-scoped tokens, a 3.0 KB embed component, and tenancy
that holds: an end customer's token reaches its own report and nothing else, row
scope cannot be widened from the request body, and one organisation cannot see
another's anything.

**Authoring.** A portal with a report builder, dataset browser, live preview and
schedule editor. Installable, offline-capable shell, virtualised tables, and row
work on a web worker.

**Identity.** Passwords, invitations by email, password reset, two-factor
authentication with recovery codes, a project security policy that can require
it of everyone, and OIDC single sign-on with single log-out in `ee/`. Ending
every session an account holds takes effect within five seconds rather than at
token expiry.

**Operations.** Liveness and readiness that ask real questions, Prometheus
metrics including scheduler health and datasource pool utilisation, an audit of
who read what and what was refused, retention for run history and deliveries,
a container image, and a restore drill that CI runs on every push.

**Migration.** `cronos-import` turns a directory of JasperReports `.jrxml`
files into cronos definitions — one Dataset and one Report each, with identical
queries shared rather than copied. It writes nothing without `-out`, prints a
per-file work list graded blocked/review/note, and exits non-zero while anything
is blocked. It ships in both release channels beside `cronosd` — the Linux
archives and the container image — because the person holding four hundred
`.jrxml` files is as likely to be on a host as in a container.
`examples/jasper/` holds a report to try it on.

**Release archives.** `make dist` cross-compiles `linux/amd64`, `linux/arm64`
and `darwin/arm64` tarballs with a `SHA256SUMS` beside them, so a deployment
that already has systemd and a backup story does not have to adopt a container
runtime to run cronos. Two archives per platform: the community binaries under
BSL, and `cronosd-ee` under its own license, because the boundary
`scripts/check-license-boundary.sh` enforces in the build graph has to hold in
distribution too.

**Installing from an archive: install `typst` too.** It is not in the tarball —
a host takes it from the typesetter's own releases the way it takes any other
system dependency — and it is the one missing piece that says nothing. Nothing
outside the renderer looks for it, so every path except paginated output works
without it and a PDF schedule fails at six on the first of the month and nowhere
earlier. Run `typst --version` on the host before anything is scheduled. The
container image already carries it, and `make image` and CI both prove it does.
The portal is not in the archive either: it is static files on their own origin,
which is why `CRONOS_PORTAL_URL` is a URL. See
[docs/deploying.md](docs/deploying.md) — A host install.

### Not in this release

- **The `.jrxml` importer stops at the common 80%, and names the rest.**
  Subreports, crosstabs, images, conditional elements and columns computed by a
  Java expression do not come across; each is reported against the file that had
  it, so the remainder is a work list rather than a surprise. Two constructs are
  refused rather than imported wrong: a `$P!{}` parameter spliced into the SQL
  as text, and a query that is not SQL.
- **An imported dataset has no row-level security.** A `.jrxml` has none to carry —
  JasperReports Server enforced access above the report — so an imported
  dataset returns every row its query selects until somebody adds a predicate.
  The importer says so once per file. Do it before publishing anything an end
  customer can reach: [docs/migrating-from-jasper.md](docs/migrating-from-jasper.md).
- **No offline viewing of results.** The service worker caches the application
  shell and no API response, deliberately: a cache keyed by URL serves one
  principal's data to the next person on that browser.
- **No changing your own email address**, and no API for querying the audit log —
  it goes to the log sink, where an operator's existing tooling reads it.
- **SAML is not implemented.** The seam it would use exists; OIDC is what is
  built.

### Upgrading

This is the first release, so there is nothing to upgrade from. What a later one
will have to tell you, and what already holds:

- **A rollout is safe and one-way.** Instances already running keep serving
  completely after a newer one migrates — reads, publishes and sign-ins —
  because migrations only ever add tables. But an old build refuses to open a
  database a newer one has migrated, so an instance that restarts mid-rollout
  does not come back. Take the backup immediately before deploying; a rollback
  is a restore.
- **The signing key is not recoverable.** Losing it ends every session, stops
  every share link and invalidates every embed token a host application holds.
- **Definitions this build will not accept are skipped, not fatal.** A stored
  definition that fails validation is logged at error and counted by
  `cronos_definitions_refused`; a schedule that will not arm by
  `cronos_schedules_unarmed`; a datasource that will not open by
  `cronos_datasources_unavailable`. The deployment starts and serves the rest,
  and the bad one can be deleted through the API. All three should be zero.
