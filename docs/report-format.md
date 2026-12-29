# Report definition format

Definitions are YAML files. They are the source of truth: the builder UI reads
and writes them, the repository stores versions of them, and git can hold them.
Every file carries `apiVersion` and `kind` so the format can evolve without
breaking stored definitions.

## Five kinds

| Kind | Owns | Typically edited by |
| :--- | :--- | :--- |
| `DataSource` | Connection, credentials, resource limits | Platform / ops |
| `Dataset` | Query, typed fields, parameters, row-level security | Analytics engineer |
| `Report` | Layout and output profiles (interactive, PDF, spreadsheet) | Report author |
| `Template` | A Typst letterhead or footer a PDF draws its pages with | Designer / report author |
| `Schedule` | Cron, bursting, delivery, retry | Ops / business owner |

### There is no separate Dashboard kind

A dashboard is a `Report` whose only output is `interactive`. Every difference
anyone offers between the two turns out to be a property rather than a type: the
number of datasets is a choice, the output medium is the `outputs` list, refresh
is a setting, per-recipient parameterisation belongs to the `Schedule`, and grid
versus page layout is the renderer.

The prior art agrees. Superset has no report artifact — its "Report" is a
schedule. Metabase has none either — a report is a *subscription* on a dashboard.
Sigma collapsed the distinction outright. The counter-example is Power BI, which
ships Report, Dashboard *and* Paginated Report and has spawned an entire genre of
"when to use which" articles; when a distinction needs that much explaining, the
distinction is the problem.

Keeping one kind also makes the product's own claim literally true rather than
true-with-an-asterisk: one definition, several outputs.

## Why `Dataset` is separate from `Report`

This is the load-bearing decision in the format.

Legacy engines embed SQL inside the report (`.jrxml`, `.rdl`). One query per
report means no reuse, security rules copy-pasted per report, and no governed
surface for anything to reason about. Splitting them gives four things at once:

- **Reuse** — many reports bind to one governed dataset.
- **Security in one place** — row-level security is defined on the dataset and
  applied on every path that reads it, including exports and scheduled runs.
- **Typed parameters** — declared once, validated before any SQL is compiled.
- **A grounding surface** — an MCP server or text-to-SQL layer targets datasets,
  not raw tables, so generated queries inherit RLS and field semantics for free.

## DataSource

Credentials are always references, never literals. `${secret:name}` resolves
through the configured secret backend at connect time; a definition containing
an inline password is rejected at validation.

```yaml
apiVersion: cronos.dev/v1
kind: DataSource
metadata:
  name: warehouse
spec:
  driver: postgres
  dsn: ${secret:warehouse_dsn}
  pool:
    maxOpen: 20
    maxIdleTime: 5m
  limits:
    statementTimeout: 30s
    maxRows: 1000000
```

`schemaChanges: true` lets Cronos run a fix from the Performance page on this
database: an index built online (`CONCURRENTLY`, `ALGORITHM=INPLACE, LOCK=NONE`,
`ONLINE = ON`, or a ClickHouse skip index or projection) or statistics gathered
again. It is off unless set, a fix runs only when an organization
administrator presses Apply, never a partition script, and every one is written
to the audit log with its SQL. The DSN's login still decides what it can do, so
a read-only login stays read-only and the fix fails with the database's own
reason. Without it, the page offers the SQL to copy and an "I applied it"
button, and measures the queries after either way.

`driver` is one of `postgres`, `mysql`, `sqlserver`, `clickhouse`, `sqlite`,
`duckdb`, `bigquery`, `snowflake`, `object-store`, `google-sheets` or `synology-office`. `mssql` is accepted as another name for `sqlserver`,
and `pgx` for `postgres`.

Postgres, MySQL (and MariaDB), SQL Server and ClickHouse are read through
[caduceus](https://github.com/gsoultan/caduceus), one pure-Go driver family for
all four, and so is a Postgres or MySQL definition store. Each takes the
connection strings its usual Go driver takes, so a DSN written for pgx,
go-sql-driver/mysql (`user:pass@tcp(host:3306)/db`) or go-mssqldb
(`sqlserver://…` or the ADO.NET `server=host,1433;…` form) still opens.
ClickHouse takes clickhouse-go's `clickhouse://user:pass@host:9000/db`, over the
native protocol; `secure=true` for TLS. Its dates bucket with `toStartOf…`, and
a week starts on Monday, as on Postgres. SQLite and DuckDB keep drivers of their
own, because caduceus does not speak them; DuckDB federation reaches Postgres
and MySQL through DuckDB's own scanners, not through a Go driver.

SQL Server takes an ordinary connection string:

```yaml
spec:
  driver: sqlserver
  dsn: ${secret:erp_dsn}   # sqlserver://reader:…@sql.acme.internal:1433?database=erp
```

Two things about it differ from the others, and both are deliberate:

- **Weekly grouping is refused.** `DATEDIFF(week, …)` counts Sunday boundaries
  whatever `SET DATEFIRST` says, so the same report grouped by week would give
  one answer here and another on Postgres, where a week begins on Monday. A
  chart that is quietly a day out is not read as an error by anybody, so the
  engine says so instead. Day, month, quarter and year all work.
- **Dates are truncated with `DATEADD`/`DATEDIFF` rather than `DATETRUNC`.**
  `DATETRUNC` is SQL Server 2022 and later, and a great many of the servers a
  reporting tool meets are 2016 and 2019 — they are what sits behind an ERP.

### BigQuery and Snowflake

Both are a connection string, and both are read-only: the drivers refuse
anything but a query.

```yaml
spec:
  driver: bigquery
  dsn: bigquery://acme-prod/sales?location=EU&maximumBytesBilled=10000000000&credentials=${secret:bq_key|url}
```

The host is the project and the path the dataset, which is where an unqualified
table name is looked up. `location` is the dataset's region and
`maximumBytesBilled` a cap on what one query may scan: over it, BigQuery fails
the query instead of billing it, which is the answer you want from a dashboard
that refreshes itself. `credentials` is a service account's JSON key,
base64-encoded; keep it in a secret, referenced `|url` because base64 has
characters a query string reads differently. Only a `service_account` key is
accepted — other key types name a file or an address to fetch a token from, and
whoever may publish a datasource should not choose what the server reads. With
no `credentials`, cronos uses the credentials of the machine it runs on
(Application Default Credentials). Nothing else may go in the query string; an
unknown key is refused rather than ignored.

A date filter reaches BigQuery as a `DATE` parameter, so it compares with `DATE`
and `DATETIME` columns. BigQuery will not compare a `TIMESTAMP` with a `DATE`:
give the dataset a `DATE(created_at)` field, or a `sql` dataset that does, and
filter on that. Grouping by week starts the week on Monday (`ISOWEEK`), as
everywhere else.

```yaml
spec:
  driver: snowflake
  dsn: report:${secret:sales_password}@acme-xy123/SALES/PUBLIC?warehouse=REPORTING&role=READER
```

This is gosnowflake's own form, `user:password@account/database/schema`, with
its parameters after the `?`. Snowflake folds unquoted names to upper case and
cronos writes field names in lower case, so a column that comes back entirely
in capitals is read in lower case: `REVENUE` is the field `revenue`. Every query
wakes the warehouse it names, so a small one with auto-suspend is the right
choice for reports.

A password, or an inline `credentials` key, is moved into the project's secrets
on save, as for every other source.

The two drivers bring Google's and Snowflake's client libraries with them, which
takes cronosd from about 27 MB to about 75 MB. A deployment that reads neither
can build without them: `go build -tags nowarehouse ./cmd/cronosd`. That binary
still accepts the definitions and refuses to connect, naming the missing driver.

Object storage and files use the same kind, which is how one report reaches SQL,
big data and CSV without a second concept:

```yaml
apiVersion: cronos.dev/v1
kind: DataSource
metadata:
  name: events-lake
spec:
  driver: object-store
  uri: s3://acme-lake/events/    # a prefix, never a single file
  format: parquet                # parquet | csv | json
  region: eu-central-1
  credentials: ${secret:lake_creds}
  # endpoint: http://minio.internal:9000   # only when the store is not the cloud's own
```

**`uri` is a prefix, not a file.** Everything under it matching the format is
read as one table, recursively, so a lake partitioned by date needs one
datasource rather than one per day. Pointing it at `events/2026-01.parquet` is
refused at startup with the pattern it looked for — put the file in a directory
and name the directory.

Partitions are unioned by name, so a column added in March and a decimal
widened in June both keep reading. A column that means two different things in
two partitions is still two different things; this reconciles schemas, not
mistakes.

**`credentials` holds `key=value` pairs**, and belongs in a secret rather than
in the file:

| Field | For |
| :--- | :--- |
| `key_id`, `secret` | S3, GCS and R2. Together, always — either alone is refused. |
| `session_token` | Temporary credentials. |
| `account_id` | Cloudflare R2, which addresses a bucket by account. |
| `account_name`, `account_key` | Azure Blob. Together, and named as the Azure portal names them. |
| `provider` | `chain`, where the credential comes from the environment rather than the file. |

```
key_id=AKIAEXAMPLE;secret=wJalrXUtnFEMI/K7MDENG
account_name=acmelake;account_key=0Vn2Iq…==
```

Set `credentials: chain` instead to take them from the environment — an
instance profile, a projected service-account token, a local AWS profile.
Nothing is read from the definition then, which is the shape to prefer where
the deployment already has an identity. Azure needs the account named even
then, because a chain answers who the caller is and not which account they are
reaching: `provider=chain;account_name=acmelake`.

A credential from the wrong cloud is refused by name rather than passed
through — `account_name` on an `s3://` bucket builds a statement with a
parameter the store has never heard of, and the message for that is better
written here than quoted from a database.

**Azure Blob is `az://`, `azure://` or `abfss://`**, all three, because three
tools emit three of them. Azure takes no `region` — the account resolves to
one — and its `endpoint` goes inside the connection string cronos assembles
rather than beside it, which is what makes an emulator or a private cloud
reachable.

Omit `credentials` entirely for a public bucket. A `region` on its own is fine
and still creates the secret that carries it.

Credentials are scoped to the `uri` they were given with, so two lakes with a
key each authenticate as themselves rather than as whichever loaded last. They
reach `s3://`, `gs://`, `r2://` and Azure's three spellings; on any other
scheme a credential is refused rather than ignored, because one that does
nothing is one nobody rotates.

**`endpoint` is for a store that is not the cloud's own** — MinIO, Ceph, an
appliance on an internal address. Give it a scheme: it decides TLS, and a
plaintext store should be one somebody asked for rather than one they were
given. Buckets are then addressed by path, because bucket-as-subdomain needs a
DNS entry per bucket and an internal address does not have one.

Leave it out for AWS, GCS or R2. Setting it wrongly is worth recognising: the
request goes somewhere that is not your store, and an object listing that finds
nothing comes back as an empty lake rather than as a store that was never
reached.

`scripts/live-objectstore.sh` exercises this against a real server — that a key
authenticates, that a wrong one stops the read, that a refusal does not carry
the secret into a log, and that two lakes with a key each stay separate.

### Google Sheets

```yaml
apiVersion: cronos.dev/v1
kind: DataSource
metadata:
  name: budget
spec:
  driver: google-sheets
  uri: https://docs.google.com/spreadsheets/d/1AbC…/edit   # the address bar, or just the id
  credentials: ${secret:budget_credentials}               # a service account's JSON key
  refresh: 5m                                             # optional; at least 30s
```

**Every tab is a table**, in a schema named for the source: a dataset reads
`budget.orders` and joins it to `budget."Q1 Targets"` — quoted where the tab's
name has a space. A spreadsheet joins to a database the same way any two
sources do, under the names `as:` gives them.

**It reads as a service account**, not as a person. Create one in Google Cloud,
download its JSON key, and share the spreadsheet with the account's address
(`…@….iam.gserviceaccount.com`) as a viewer — the share is the whole of what it
can read. Paste the key as the credential; it is sealed like every other
credential and never shown again. The scope asked for is
`spreadsheets.readonly`. The Test button reads the sheet, and a sheet nobody
shared answers with the address to share it with.

**The first row with anything in it is the header.** Blank headers become
`column_2`, and two headers that differ only in case get `_2`. Each column gets
one type, the narrowest every cell fits: `BIGINT`, `DOUBLE`, `BOOLEAN`, `DATE`
(a number formatted as a date), `TIMESTAMP` (a date-time) or `VARCHAR`. A
column of numbers with one "n/a" in it is text rather than an error — `CAST` in
the dataset if you know better. Error cells (`#DIV/0!`) are empty. Blank tabs
and chart sheets are left out.

**It is a copy, read whole**, because the Sheets API answers "give me the
cells" and not a `WHERE`. The copy is read again when it is older than
`refresh` (five minutes unless set): when a report runs, and between reports
by cronosd itself, so a dashboard left open on a screen sees an edit without
the reader paying for the read. A spreadsheet no report has read for a day is
left alone until one does, so a dataset nobody is reading spends no quota. A refresh that fails — Google's 60-reads-a-minute quota, a
network blip — keeps serving the last copy, logs a warning, and asks again a
minute later. `maxRows` bounds every tab, and a spreadsheet over 64 MiB of
cells (about a million) is refused: that is a table that wants to be in a
database. Like every federated source, it needs a build made with
`-tags duckdb`.

`endpoint` is refused on a spreadsheet: the access token goes wherever it
points, and that is not a definition's to choose. An operator behind an egress
proxy sets `CRONOS_GOOGLE_SHEETS_API` instead.

### Synology Office

```yaml
apiVersion: cronos.dev/v1
kind: DataSource
metadata:
  name: stock
spec:
  driver: synology-office
  uri: https://nas.acme.lan:5001/oo/r/rLEyyVwkqWABsmKFrn1OiRXogFCTFIAO   # the link Office shows, or the id
  credentials: ${secret:stock_credentials}
  # refresh: 5m
```

Read exactly as a Google sheet is — every tab a table in a schema named for
the source, the same header and typing rules, the same refresh and limits —
one of two ways, chosen by what `credentials` holds.

**Through Synology Drive** — the default, and nothing to install. Synology
Drive Server comes with Synology Office, and its Download turns a spreadsheet
into an `.xlsx`; cronos signs in to DSM and asks for the same export, then
reads the workbook. Formulas read as what they last came to, and dates are
told from numbers by their cell's format. Needs DSM 7 with Synology Drive
Server and Synology Office.

```
username=reports;password=…;dsm=https://nas.acme.lan:5001
```

**Through Synology's Spreadsheet API**, if you already run it. It is not part
of DSM: Synology ships it as a container, `synology/spreadsheet-api`, that you
run on the NAS (or beside it) with Container Manager. Its credentials add
where it listens:

```yaml
# compose.yaml on the NAS
services:
  spreadsheet-api:
    image: synology/spreadsheet-api:3.4.1   # needs Synology Office 3.7 or later, DSM 7.2 or later
    environment:
      AUTH_SECRET: <a long random string>
    ports: ["8791:3000"]
    restart: unless-stopped
```

```
username=reports;password=…;api=http://nas.acme.lan:8791;dsm=https://nas.acme.lan:5001
```

| Field | For |
| :--- | :--- |
| `username`, `password` | A DSM account that can open the spreadsheet. **Without two-factor sign-in** — neither way has a field for a code. A dedicated read-only account is the shape to prefer. |
| `dsm` | The DiskStation: the scheme and host of the link Office shows, with the port. Through Drive, cronos signs in here and its certificate must be one cronos trusts — or use `http://` and port 5000 on a network you trust. Through the API, the container signs in here, and the API refuses a bare IP over HTTPS. |
| `api` | Only for the Spreadsheet API: where the container listens, with its scheme. Leave it out to read through Synology Drive. |

The addresses sit in the secret, beside the password, rather than in the
definition, because they are where the password is sent — and so does the
choice of way, which is the presence of `api`. An editor who may change a
definition may not be someone who may read its secret, and an address they
could edit is one they could point at themselves. `endpoint` is refused on this
driver for the same reason. The portal's card asks which way, then the link,
the account and the password (and the API address, for the API), and seals
them together.

A password with a `;` in it cannot be written in this form; choose another for
the reporting account.

The file has to be one the account can open: a spreadsheet in somebody's own My
Drive is not readable by any other account, so put it in a team folder the
account can read, or share it with that account. A spreadsheet protected with a
password cannot be exported, so cannot be read through Drive. A DSM session ends
when the NAS restarts, and the next read signs in again; each copy signs out
when it is closed, so a NAS's session list does not fill with cronos.

## Dataset

A dataset reading more than one source, or reading an object store, is compiled
against a query engine that mounts them — which needs a build made with
`-tags duckdb`. Without one the error says so and names the sources it could not
join, rather than failing to find a table.

Each source is mounted under the name the query uses for it. A datasource name
is a slug and may hold dashes; a mounted name becomes an identifier in SQL and
may not, so `as:` is required wherever the two differ. A dataset reading one
ordinary database needs none of this and is compiled straight against it.

```yaml
apiVersion: cronos.dev/v1
kind: Dataset
metadata:
  name: invoices
spec:
  sources:
    - ref: warehouse
    - ref: events-lake
      as: events        # `events-lake` is a datasource name, not a SQL one

  query: |
    SELECT i.id, i.customer_id, c.name AS customer_name, i.issued_at,
           i.currency, i.total_cents / 100.0 AS total, i.status
    FROM warehouse.invoices i
    JOIN warehouse.customers c ON c.id = i.customer_id
    WHERE i.issued_at BETWEEN {{ .params.from }} AND {{ .params.to }}

  params:
    - name: from
      type: date
      required: true
    - name: to
      type: date
      required: true
      default: today

  fields:
    - {name: customer_name, type: string,  role: dimension, label: Customer}
    - {name: issued_at,     type: date,    role: dimension, label: Issued}
    - {name: total,         type: decimal, role: measure, aggregate: sum,
       format: currency, currencyField: currency}

  rowLevelSecurity:
    - predicate: customer_id = {{ .scope.customer_id }}
```

### Number formats

A field says how its figures are written, once, and every place they appear
follows it: a stat tile, a bar's label, a scale's ticks, a heatmap's cells, a
table, a pivot, the PDF. A field that says nothing is written plainly, as it
always was.

| `format` | Writes | At a glance | In a table |
| :--- | :--- | :--- | :--- |
| *(none)* · `number` | the number | `6.2M` · `982,158.38` | `982,158.38` |
| `currency` | money, in `currency:` | `€6.2M` · `€982,158` · `€32.50` | `€982,158.38` |
| `percent` | a fraction as a percentage | `87.3%` | `87.3%` |
| `preformatted` | text the query already wrote | as it came | as it came |

```yaml
fields:
  - {name: revenue, type: decimal, role: measure, aggregate: sum,
     format: currency, currency: EUR}
  - {name: within_sla, type: decimal, role: measure, aggregate: avg,
     format: percent}                 # 1 for met and 0 for not: the average is the share
  - {name: rating, type: decimal, role: measure, aggregate: avg,
     decimals: 1}
```

`currency:` is an ISO 4217 code; the common ones are written with their sign
(`$`, `€`, `£`, `¥`, `₹` …) and the rest with the code (`CHF 1,200`). Money
read at a glance drops its cents once it is in the thousands, because
"€982,158.38" on a bar is six digits nobody reads; a table keeps them. A
`percent` field holds a fraction — `0.873`, not `87.3` — which is what an
average of ones and zeros already is, and what a target against it is
written as: `target: {value: 0.85}`. Its trend moves in points, "+1.7 pts",
because a share that rose from 82% to 85% did not rise by 3.7%. `decimals:`
fixes the places a figure keeps, from 0 to 6, where the format's own choice
is not the one wanted.

A field whose rows carry their own currency — `currencyField:` — is written
without a sign, since a total across two currencies has none; give it
`currency:` where every row is in one.

A combo writes each measure in its own field's format, and each scale in the
format of the first measure read against it. A map writes its measure's
format on every region, place, flow, route and hexagon, in each period of a
timed map, and on its key's bounds — on screen and on paper — so a map of
on-time share keys its shades "93.2%–95%". An overlay is written in its own
dataset's format. A bubble's size measure, and the counts on a map too large to
send place by place, stay plain.

### Calculated fields

A field can be worked out from two others instead of read from the query: a
margin, a rate, a price with tax. It is a column like any other from then on.
A block charts it, a filter binds to it, row scope reads it, and it folds with
its own `aggregate:`.

```yaml
fields:
  - {name: revenue, type: decimal, role: measure, aggregate: sum}
  - {name: cost,    type: decimal, role: measure, aggregate: sum}
  - {name: orders,  type: number,  role: measure, aggregate: sum}
  - name: margin
    type: decimal
    role: measure
    aggregate: sum
    formula: {left: revenue, op: subtract, right: cost}
  - name: revenue_per_order
    type: decimal
    role: measure
    aggregate: avg
    formula: {left: revenue, op: divide, right: orders}
```

`op` is `add`, `subtract`, `multiply` or `divide`. Each side is a numeric
field the query returns or a number (`1.2`, `-1`). It cannot be another
calculated field: every formula is worked out in one step over the query. A
division by zero gives no value instead of failing the report, and whole
numbers divide with their fraction kept, so 7 divided by 2 is 3.5. The
formula is worked out per row, then folded, so `aggregate: avg` on a ratio
is the average of each row's ratio. A ratio of totals, such as total revenue
over total orders, belongs in the query. Anything longer than two operands
belongs in the query's `SELECT` too. The portal's dataset editor writes these
under **Fields → Add calculated field**.

### Datasets bind per tile

`spec.dataset` is the report's default. Any block may override it, which is what
lets one report combine invoices and shipments — the thing a separate Dashboard
kind would otherwise have existed to do.

```yaml
spec:
  dataset: invoices          # default for every block

  layout:
    - kind: stat
      value: {field: total, aggregate: sum}
    - kind: bar
      dataset: shipments     # this block reads somewhere else
      x: {field: shipped_at, grain: month}
      y: {field: cost, aggregate: sum}
```

Row-level security follows the dataset, not the report: each block carries the
predicates of whatever dataset it reads. A report combining two datasets applies
both, to their own blocks. Nothing is weakened by mixing.

### Shared filters bind per dataset

A filter bar spanning blocks on different datasets has to say what it means in
each of them. `bind` is that mapping, and it is explicit because guessing is how
a filter silently applies to half a screen.

```yaml
spec:
  filters:
    - name: period
      label: Period
      type: date
      bind:
        invoices: issued_at
        shipments: shipped_at
```

A block whose dataset has no binding for a filter is **unaffected** by it, and
the interface says so on the block rather than leaving it to be discovered. A
filter that quietly applies to some blocks and not others is worse than one that
admits it.

That promise is kept by compilation, not by the interface remembering: building
a block's query returns a coverage alongside it, naming the filters that reached
this dataset and the filters that did not. Nothing downstream can reconstruct
which happened, so it is reported rather than inferred.

A declared filter that is currently blank still *covers* a block — it is simply
not narrowing anything yet. Only a missing binding makes a block unaffected, and
only that is what the interface should announce.

Values are compared through a fixed set of operators — `eq` `ne` `lt` `lte` `gt`
`gte` `in` `between` `contains` `isNull` `notNull`, and `within` and `near` for an
area — because the operator arrives with the request. A caller chooses among comparisons; a caller never supplies
one. The bound field comes from `bind:` and is the only part of a filter
predicate that reaches SQL as text rather than as an argument, so it is checked
against the dataset's published fields on save and again at compile.

### Definitions belong to a project

A definition's project is its location, not a field in the file — see
[tenancy.md](tenancy.md). Nothing here names an organization or project, so a
definition can be copied between projects unchanged, and renaming a project does
not rewrite every file in it. Names are unique within a project: two projects may
each have a `monthly-statement`, and they are unrelated.

Cross-project references are rejected at validation. A report resolves its
dataset within its own project or not at all.

### Parameters are bound, not interpolated

`{{ .params.x }}`, `{{ .scope.x }}` and `{{ .principal.x }}` compile to
driver-native bind placeholders. The value never enters the SQL string.
Templates that resolve to anything other than a value — a table name, a column,
a fragment — are rejected at validation rather than at run time.

When a parameter genuinely must change query structure (a sortable column, an
optional join), declare it as `type: enum` with an explicit `values` list; each
value maps to a fixed, author-written fragment. There is no path from free text
to SQL structure.

### Row-level security is unconditional

### The filter bar

`spec.filters` declares the controls above a report. Each says what it narrows
in every dataset the report reads, because a report's blocks may read different
ones and guessing is how a filter silently applies to half a screen:

```yaml
spec:
  filters:
    - name: period
      label: Period
      type: date
      bind: {invoices: issued_at, shipments: dispatched_at}
    - name: status
      label: Status
      type: enum
      values: [sent, overdue, paid]
      bind: {invoices: status}
```

`control:` picks the interface each filter is operated through. A status with
four values and a status with forty want different ones, and only the author
knows which:

| type | controls | default |
| :--- | :--- | :--- |
| `date` | `range`, `calendar`, `presets` | `range` |
| `number` | `range`, `slider`, `search` | `range` |
| `enum` | `dropdown`, `radio`, `checkboxes` | `dropdown` |
| `bool` | `dropdown`, `radio` | `dropdown` |
| `string` | `search` | `search` |
| `area` | `map` | `map` |

A control that cannot operate its type is refused when the report is stored — a
calendar on an enum is nonsense, and a renderer handed one would have to choose
between drawing something wrong and ignoring what the author asked for. The
default is resolved on the server, so the portal and the embed draw the same
filter rather than each applying a default of its own.

A dataset with no entry in `bind` is **unaffected**, which is a legitimate
outcome rather than a mistake — a Period filter has nothing to say to a dataset
of current stock levels — and every block reports it, so it is stated rather
than discovered.

The embed viewer draws the bar itself: a date filter renders a from/to pair and
sends `between`, `gte` or `lte` depending on which ends were filled, an enum
renders a list and sends `in`, and free text sends `contains`. A host page that
already has its own controls sets `controls="none"` on the element and keeps
driving the `filters` property. The bar used to be described here and drawn
nowhere, so every host built one and reimplemented which operator a date range
sends.

An **`area`** filter narrows by place. It binds a pair of fields in each
dataset, the latitude and the longitude, and is set from a map rather than typed
— see "Maps that filter" below:

```yaml
- name: where
  label: Area
  type: area
  bind: {drops: "lat,lon", depots: "lat,lon"}
```

It takes two operators. `within` is a box — south, west, north and east, in
degrees; a west greater than its east is a box across the antimeridian, which
is what a view over the Pacific is. `near` is a distance — a latitude, a
longitude and kilometres — measured on the sphere, exactly: the database keeps
a place 9.99 km away and leaves out one 10.01 km away, over a box that lets it
use an index on the coordinates first. Every number is bound, checked finite
and on the globe, and refused with a sentence otherwise.

`rowLevelSecurity` predicates are appended to every read of the dataset — the
builder preview, an embedded chart, a CSV export, a scheduled burst. There is no
flag to skip them and no "run as owner" mode. A report that needs to see every
row uses a dataset whose RLS says so.

`{{ .scope.* }}` reads the row constraints carried by the caller's embed token.
This is where an ISV's own customers live: one project, many row scopes. It is
a different mechanism from project isolation, which is structural — a dataset
in another project is *not found*, rather than found and filtered to nothing.
Never model end-customers as organizations.

## Report

One definition, several outputs. This is the point of the format: the same
report serves an embedded interactive view and a paginated PDF, so an
operational report and a dashboard stop being two products.

```yaml
apiVersion: cronos.dev/v1
kind: Report
metadata:
  name: monthly-invoice-statement
  folder: /finance/statements
spec:
  dataset: invoices

  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - kind: stat
          label: Total billed
          value: {field: total, aggregate: sum}
        - kind: chart
          chart: bar
          x: {field: issued_at, grain: month}
          y: {field: total, aggregate: sum}
        - kind: table
          columns: [customer_name, issued_at, status, total]

    - name: pdf
      renderer: paginated
      page: {size: A4, orientation: portrait, margins: 20mm}
      footer: {text: "Page {{ .page }} of {{ .pages }}"}
      layout:
        - kind: table
          columns: [issued_at, status, total]
          groupBy: customer_name
          pageBreak: perGroup
          subtotals: [total]
```

`renderer` selects the backend: `interactive` emits a chart spec for the embed
SDK, `paginated` compiles to PDF via Typst, `spreadsheet` produces XLSX. Header
and footer templates for `paginated` are Typst — see "Template" below — which is why page
breaks, grouping and subtotals are semantics the renderer honours rather than CSS
hints it approximates. Layout blocks are
shared vocabulary; a renderer ignores properties it cannot honour (`pageBreak`
means nothing interactively).

Charts are drawn by both. The paginated renderer typesets them as vector marks,
so a PDF carries the same chart the browser does — the same palette, the same
tick labels, and the same numbers, because the arrangement is worked out once on
the server and both renderers place what they are given. That includes the
words: a bar's name beside it and its value at its end, the categories under a
line or a column, a combo's second scale down the right in its measure's
colour, a heatmap's figures in its cells, a donut's whole and a gauge's reading
set large in the middle, a treemap's groups across the tops of their frames. A
chart laid out in rows — bars, a funnel, a heatmap — is as tall as its rows, so
two bars are two bars' height rather than stretched across a fixed box. A
layout of charts and no table is a legitimate paginated output. A `map` prints
too, in its own proportions, without its basemap unless the deployment runs its
own map server — see "Maps" below. It used
to print a line saying to open the report in a browser.

This paragraph used to say a bar chart in a PDF rendered as a static image, which
no code ever did — charts were dropped from a paginated output entirely, with
nothing saying so.

### A report's colours

A report can set its own series colours, first series first, in place of the
house palette's:

```yaml
spec:
  dataset: sales
  colors: ["#0b6e4f", "#f2a541", "#7b2d8e"]
```

They reach every chart the report draws: in the portal, in an embed, and in the
PDF, so a report in a company's colours is in them wherever it is read. Up to
eight, written `#rrggbb` and nothing else, because the same list goes to a
browser's stylesheet and to the typesetter, which agree on no other spelling.
Series past the last colour set keep the house palette's. The colours of
ramps, heatmaps and up-or-down signals are not series colours and stay as they
are. The report builder keeps them when it saves the report.

### Open reports keep themselves current

A report left open — in the portal, or embedded on a wall screen — asks again
every `live` and redraws when, and only when, the figures changed. It does
this for every kind of source. Nothing is pushed: the database is read on the
same schedule however many screens are open.

```yaml
spec:
  dataset: invoices
  live: 1m          # optional; 30s unless set, at least 10s
```

What keeps that cheap:

- **Screens that would run the same query share it.** Within one `live`, a
  query cronos has just run is answered from memory rather than sent again, and
  screens that ask at the same moment wait for one answer. "The same query" is
  the final SQL with its values, after row-level security is applied, so two
  readers share only when their rules come out the same: a hundred screens
  showing one region's dashboard cost one query, and two managers whose teams
  differ never see each other's rows.
- **"Unchanged" is a header, not a report.** A screen sends a tag of what it
  shows; when the figures are the same the answer is an empty `304`.
- **Screens spread out.** Each waits its interval give or take a tenth, so a
  room of screens does not ask on the same second.
- **A hidden screen does not ask.** A browser tab out of sight, or a closed
  report, stops until it is shown again.
- **Memory is bounded, disk is not touched.** The shared answers are kept in
  memory, at most 16 MiB and 512 of them, and a result larger than 1 MiB is
  never kept: it is read from the source each time.

A change shows within one to two intervals: up to one for a shared answer to
age out, and up to one for the screen to ask again. Sharing pays where row
scopes repeat — a thousand screens over a hundred customers cost a tenth of
the queries they would alone — and costs nothing where they do not; there,
a longer `live` is what lowers the load (`scripts/live-screens.sh` measures
both against Postgres).

A check that fails — the network, a database restarting — leaves the figures
on screen and the next check catches up. Exports, schedules and the rows behind
a mark are not shared: they always read the source.

### A chart's width

A chart shares its row with the next one, or takes the whole of it:

```yaml
- kind: chart
  chart: line
  title: Revenue by month
  width: full        # or half; unset leaves it to the viewer
  x: {field: ordered_at, grain: month}
  y: {field: revenue, aggregate: sum}
```

Unset, the portal sets charts two to a row and the embed gives most of them the
row, a pie or a gauge sharing it. `width` is the author saying which, and both
honour it. Only a chart takes one: a table, a pivot and a text block take their
row already, and figures share a strip of their own. A page is one column, so
the PDF and the workbook ignore it. The report builder sets it under **Look**.

### Text

A `text` block is words the author wrote: a heading over the blocks after it,
or a note beside them.

```yaml
- kind: text
  style: heading
  text: Pipeline
- kind: text
  text: |
    Figures exclude credit notes.
    Wholesale is booked when it ships.
```

`style` is `heading` or `note`, and a block that says nothing is a note. A
heading spans the page with no panel around it; a note keeps its line breaks.
`h1` and `h2`, which the JasperReports importer writes, read as `heading`. Text
is drawn on screen and in an embed. The builder adds it from **Add → Words →
Text**.

### Charts

`kind: chart` with a `chart:` type, rather than a block kind per visualisation —
so adding a chart type costs every renderer one case rather than a new concept.
The type is a closed set, checked when the report is stored:

| `chart` | Reads | Draws |
| :--- | :--- | :--- |
| `bar` | `x` dimension, `y` measure | Horizontal bars |
| `column` | `x` dimension, `y` measure | Vertical columns against a scale |
| `line` | `x` dimension, `y` measure | A line through every bucket |
| `area` | `x` dimension, `y` measure | A filled line |
| `pie` · `donut` | `x` dimension, `y` measure | Parts of a whole |
| `scatter` | `x` dimension, `xValue` + `y` measures | One dot per category |
| `bubble` | as scatter, plus `size` | Dots sized by a third measure |
| `map` | `y` measure, plus `map:` | Regions, points, density and flows |
| `combo` | `x` dimension, `metrics` | Bars and lines together |
| `funnel` | `metrics`, or `x` + `y` | Stages and the fall between them |
| `waterfall` | `x` dimension, `y` measure | Floating bars and a closing total |
| `heatmap` | `x` + `series` dimensions, `y` | Two dimensions against a measure |
| `gauge` | `y` measure, plus `target:` | One number against something |
| `treemap` | `x` dimension, `y` measure | Area within area |
| `radar` | `x` dimension, `y` measure | A spoke per category, a shape per series |
| `bullet` | `y` measure, plus `target:`; `x` optional | A bar per category against its target |
| `histogram` | `x` number; `y` measure optional; `bins:` | How a number's rows spread across its range |
| `dotplot` | `x` number; `bins` optional | A histogram's bins drawn as stacks of dots, a dot a row or a round number of rows |
| `boxplot` | `y` number; `x` dimension optional | Each category's quartiles, median and whiskers |
| `sankey` | `x` + `series` dimensions, `y` | A band from each category of `x` to each of `series` |
| `sunburst` | `x` + `series` dimensions, `y` | `series` as an inner ring, its parts of `x` around it |
| `calendar` | `x` date, `y` measure | A year a block of weeks, each day shaded |
| `pareto` | `x` dimension, `y` measure | Columns largest first, and their running share |
| `timeline` | `x` dimension, `start` + `end` dates | A bar per category between its dates |
| `dumbbell` | `x` dimension, two `metrics` | Two dots a category joined by a line: from and to |
| `variance` | `x` dimension, two `metrics`; `better:` | Each category's gap from its plan, as a bar from nothing |
| `diverging` | `x` + `series` dimensions, `y`; `levels:` | Each category's shares either side of a middle line |
| `bump` | `x` + `series` dimensions, `y` | Each series' rank in each bucket, first at the top |
| `control` | `x` dimension, `y`; `sigma:` | A line with its average, limits either side, and the points beyond them |
| `cohort` | `x` + `series` dimensions, `y` | A retention triangle: each cohort's measure by period, as a share of its first |
| `marimekko` | `x` + `series` dimensions, `y` | Each category a column as wide as its share, split by its series' shares |
| `waffle` | `x` dimension, `y` | A hundred squares, each category filling its share of them |
| `tree` | `x` + `series` (its parent) dimensions, `y` | A hierarchy, each box joined to its parent, with its branch's total |
| `candlestick` | `x` dimension, four `metrics` | Each period's open, high, low and close: a wick and a body |
| `lollipop` | `x` dimension, `y` measure | A thin stem a category from nothing, and a dot at its value |
| `slope` | `x` + `series` dimensions, `y` | Each series' first bucket against its last, joined by a line |
| `butterfly` | `x` dimension, two `metrics` | Two bars a category back to back from a column of names |
| `radial` | `x` dimension, `y` measure | A ring a category, the largest outermost, swept as far as its value |
| `density` | `y` number; `x` dimension optional | A smooth curve of how the rows spread, one a category, laid over each other |
| `beeswarm` | `y` number; `x` dimension optional | Each category's rows as dots up the scale, swarmed sideways where they would overlap |
| `ecdf` | `y` number; `x` dimension optional | The share of each category's rows at or below each value, a stepped line from none to all |
| `ridgeline` | `y` number; `x` dimension optional | Each category's density in a row of its own, overlapping the row behind |
| `violin` | `y` number; `x` dimension optional | Each category's density mirrored about its middle, with its middle half and median |

`series:` names a second dimension to split by, and `stacked: true` stacks the
result — on `bar`, `column` and `area` only, because a stacked line has a top
edge that reads as a total nobody measured. `stacked: percent` stacks each
bucket to its whole, every part drawn as its share of the bucket against a
scale of percentages — on `bar` and `column`; an area stacked to its whole is
refused for now. The values stay the values, and hiding a series with its
legend key redraws the rest to the whole. Splitting a `pie` is refused for the
same class of reason as stacking a line: it is already part-to-whole.

A `column` chart is the bar chart stood up: for categories read left to right,
it has a scale down its left and each column's figure over its top while its
band has room for it. A `lollipop` is the bar chart drawn with less ink: each
category a thin stem from nothing and a dot at its value, its figure past the
dot, largest first unless `sort:` says otherwise — for a ranking twenty rows
long, where solid bars read as a wall. A
`series` draws a stem and a dot a series in each category's row; it cannot
stack. A `radar` needs three categories or more — with two it
is a line — and is for a profile across a handful of measures of one kind; its
rings are at the scale's ticks, and it cannot stack.

A `bullet` chart is a gauge's reading in a row's height: each category of `x`
is a bar along one shared scale, across a track shaded by how far it is to its
`target:` — a field or a fixed `value`, as a gauge's — with the target a mark
across it and "1,500 of 1,000 · 150%" beside it. Without `x` it is one bullet
for the whole set. `bands:` are where the track's shade changes, as fractions
of each row's target, ascending, at most two: `[0.6, 0.9]`, the default,
shades below 60% darkest, then to 90%, then the rest.

A `histogram` and a `boxplot` draw how a number spreads rather than what it
sums to, so both read it row by row — in the database, which is where the rows
stay: a histogram of four million invoices sends twelve bins, a box plot eight
numbers a category. A `histogram` bins `x`, which must be a number, into about
`bins:` bins (twelve unless it says, at most sixty) on round numbers — 500 to
1,000 rather than 487.3 to 974.6 — and counts the rows in each, or folds `y`
over them where it names one. A `boxplot` draws, for each category of `x` or
once for every row, the middle half of `y` as a box, its median across it, and
whiskers to the furthest rows inside one and a half interquartile ranges of
the box; the rows beyond are counted in the tooltip. Its `y` takes no
aggregate: the spread of sums is not the spread of anything. Quartiles are
nearest-rank and the median is the mean of the middle two, the same in every
database cronos reads, because they are worked out from row ranks rather than
from a percentile function only some of them have.

A `density` chart reads its fields as a `boxplot` does — `y` the number, row
by row with no aggregate, and `x` what it is split by, or nothing — and draws
each category's spread as a smooth curve along the number's scale: where it
bunches and where it thins out, which a histogram's bins chop into steps. The
curves are laid over each other, washed beneath, with a dashed rule at each
median; the tooltip says the median, the middle half and the row count. Each
curve encloses the same area, so the heights are shapes rather than counts: a
category of nine rows reads against one of nine thousand. It is a kernel
density estimate (a Gaussian kernel, Silverman's bandwidth) over each
category's rows read in a hundred ranked groups, so what crosses the wire is a
hundred rows a category however many it has; quartiles are placed within
their group to a hundredth of the rows. At most 24 categories are drawn, and a
handful read best. `series` is refused — `x` already splits it.

```yaml
- kind: chart
  chart: density
  title: Salary by department
  x: {field: department}
  y: {field: salary}
```

A `violin` reads the same fields and the same groups, and draws each category
of `x` as its density mirrored about the middle of its column, standing on the
scale a `boxplot` stands on: wide where the rows are thick and thin where they
are few, with the middle half a firm bar inside it and the median a dot on the
bar. It is a box plot that shows two humps where a box draws one. Every violin
is drawn to one width at the thickest point any of them reaches, so they
compare by shape; the tooltip gives each one's median, middle half and rows,
and a click picks its category where the report has a filter on `x`.

A `ridgeline` draws the same curves as a `density`, each category of `x` in
a row of its own, the first at the top and named down the left, each curve
rising into the row behind it: the shapes of many categories in their order —
months, age bands, teams — which laid over each other are a tangle. The panel
grows a row's height for each category past a handful.

```yaml
- kind: chart
  chart: ridgeline
  title: Salary by department
  x: {field: department}
  y: {field: salary}
```

A `beeswarm` reads the same fields and draws each category of `x` as dots up
the scale a `boxplot` stands on, each pushed out to the side of its column's
middle where it would overlap another, so a swarm is as wide as its rows are
thick and the odd ones out stand alone; a short rule across it is the median.
A dot is a row where a category has a hundred rows or fewer. Past that it is a
hundredth of them, at their mean — the same ranked groups the other charts
here read — and the tooltip says so: the swarm keeps its shape, and the wire
carries a hundred dots, not four million.

```yaml
- kind: chart
  chart: beeswarm
  title: Salary by location
  x: {field: location}
  y: {field: salary}
```

A `dotplot` reads a `histogram`'s fields — `x` the number, `bins` about how
many ranges to cut it into, 24 unless it says — and stacks a dot in its range
for each row, so the counts are dots to tally rather than heights to read off
a scale; there is no scale up the side. Where the fullest range has more than
twenty rows a dot stands for 2, 5, 10, 20, 50… rows, the least that fits, and
a key under the chart says how many; a range's stack is its rows to the
nearest dot, and a range with any rows keeps at least one. A dot plot counts
rows, so it takes no `y`.

```yaml
- kind: chart
  chart: dotplot
  title: Engagement scores
  x: {field: engagement}
```

An `ecdf` — a cumulative share — reads the same fields and draws each
category of `x` as a line along the number's scale, flat where no row falls
and rising through each one, from none of the rows on the left to all of them
on the right; the share stands up the left in quarters. Read across from 50%
to find a category's median and from 90% for its slow tail, or up from a
value — an SLA, a price — for the share at or below it. Lines further right
run higher, and unlike a density there are no bins or smoothing to choose. A
rise is a row where a category has a hundred rows or fewer, and past that a
hundredth of them, climbing across the values they span: the same ranked
groups, so the line is exact to within a hundredth of the rows.

```yaml
- kind: chart
  chart: ecdf
  title: Share of tickets resolved within each hour
  x: {field: priority}
  y: {field: resolution_h}
```

```yaml
- kind: chart
  chart: violin
  title: Engagement by department
  x: {field: department}
  y: {field: engagement}
```

A `sankey` draws where a measure goes: each category of `x` a node down the
left, each of `series` a node down the right, and a band between every pair
that carries anything, as thick as its share of the whole. The server lays it
out — the bands meet their nodes edge to edge, and no two cross inside a node —
so a page and a screen draw the same picture. Each side draws its twelve
largest nodes and folds the rest into "Other". A `sunburst` is a treemap's
nesting as rings: `series` around the middle and each one's categories of `x`
around it, largest first, with the whole in the middle. Both need `series`.

A `calendar` draws a measure per day of `x`, which must be a date — a year a
block of weeks, Monday at the top, each day shaded by the quantile it falls in
and every day with nothing in it an outline. Its `x` takes no grain but `day`:
a month of days is one bucket of a column chart.

A `pareto` ranks the categories of `x` largest first as columns, whatever
`sort:` says, with a line of their running share of the whole against a
scale of 0–100% on the right: the few reasons, customers or products that
make most of it, and where the long tail starts. It is drawn as a combo is,
and its columns take reference lines.

```yaml
- kind: chart
  chart: pareto
  title: Why customers write
  x: {field: reason}
  y: {field: id, aggregate: count}
```

A `timeline` draws each category of `x` as a bar from its `start` date to its
`end` along a calendar: a roadmap, a project plan, a booking sheet. The rows
of a category are one bar, from the earliest start to the latest end, so an
initiative stored as its phases draws as the initiative. Bars come in the
order they start unless `sort:` says otherwise, are coloured by `series` (a
status, a team) with a key, and run to the end of their last day, so a
one-day task is a day long. A category that starts and ends on the same day
is a milestone — a board review, a go-live — and draws as a diamond on its day
rather than a bar a day wide. A timeline reads no measure and its dates take no
grain. On paper each bar is named on the left and the months are ruled.

`today: true` draws a dashed line at the present day across every row, labelled
"Today · 21 Nov", so what is late and what is still to come read against the
calendar rather than the reader's own date. The day is the server's, in UTC, at
the moment the report runs; when the calendar does not reach it no line is drawn.

```yaml
- kind: chart
  chart: timeline
  dataset: initiatives
  title: The change programme
  x: {field: initiative}
  start: {field: starts_on}
  end: {field: ends_on}
  series: {field: status}
  today: true
```

A `dumbbell` draws each category of `x` as two dots on one scale joined by a
line: an open dot at the first of its two `metrics` and a filled one at the
second — last year and this, the target and the outcome, before and after. The
line's length is the change, which two bars side by side leave the reader to
work out. Beside each row is where it ended and the change, signed and in the
second metric's format; rows come largest end first unless `sort:` says
otherwise. It takes exactly two metrics and an `x`, and no `y` or `series`.

```yaml
- kind: chart
  chart: dumbbell
  title: Resolution against SLA, by priority
  x: {field: priority}
  metrics:
    - {field: sla_h, aggregate: avg, label: SLA}
    - {field: resolution_h, aggregate: avg, label: Took}
```

A `candlestick` draws each bucket of `x`, usually a date by its grain, as a
wick from its low to its high with a body over it from where it opened to
where it closed. The body is blue where the period closed at or above its
open and red where it closed below. It takes exactly four `metrics`, in the
order a price is quoted: open, high, low, close. It takes no `y` or `series`.
The scale runs over where the prices are rather than from nothing, and a high
quoted under the body, or a low over it, is widened to reach it. Every figure
is in the first metric's format, and the tooltip gives all four.

The aggregates fold each bucket's rows. With one row a bucket, any of them
reads the row as it is. With several, `max` and `min` are the true high and
low, but no aggregate picks the first open or the last close, so give the
table one row a period for those.

```yaml
- kind: chart
  chart: candlestick
  dataset: merino
  title: What merino cost a kilo, month by month
  x: {field: month, grain: month}
  metrics:
    - {field: open}
    - {field: high}
    - {field: low}
    - {field: close}
```

A `variance` draws each category of `x` as a bar from nothing to the gap
between its two `metrics`: the plan first, then the actual measured against
it. Over plan the bar runs right and under plan left, blue where the gap is
good news and red where it is not, and past its end are the gap, signed and in
the actual's format, and the gap as a share of the plan: "+$12.4k (+4.5%)". A
plan of nothing has no share, and only the gap is written. Over plan is good
news unless `better: lower` says otherwise, for a cost, whose rise over budget
is the bad kind. The share is of the plan's size, so a ledger that keeps costs
negative reads the same as one that keeps them positive. Rows come in the
order the buckets sort, or `sort:` says — a P&L in the order it is read — and
the scale under them is shared. It takes exactly two metrics and an `x`, and no
`y` or `series`; `better:` is refused on any other chart.

```yaml
- kind: chart
  chart: variance
  title: Department spend against budget
  x: {field: department}
  better: lower
  metrics:
    - {field: spend_budget, aggregate: sum, label: Budget}
    - {field: spend, aggregate: sum, label: Actual}
```

A `diverging` chart draws each category of `x` as one bar of its `series`'
shares: the first half of the levels left of a middle line, the second half
right of it, and a middle level, where there is an odd number, astride the
line. It is for answers with a middle — disagree against agree, a rating's poor
against good, detractors against promoters — read for which way each row leans
and how far. `levels:` lists the series' values most negative first, two to
seven of them; a value the list leaves out follows it, and without the list
they come in the order they sort. The negative half is drawn in the diverging
ramp's orange and the positive in its blue, darkest furthest out, the middle in
grey. Each part is its share of the row's whole, written in it where it fits;
the scale under the rows reaches the same distance either side. `series` is
required and `stacked` is refused; `levels:` is refused on any other chart.

```yaml
- kind: chart
  chart: diverging
  title: How customers rated each team
  filter: rating IS NOT NULL
  x: {field: team}
  series: {field: rating}
  y: {field: id, aggregate: count}
  levels: [Very poor, Poor, Neutral, Good, Very good]
```

A `bump` chart ranks the `series` against each other in each bucket of `x` by
`y`, largest first, and draws each series as a line through its places, first
at the top, its place written in a dot at each bucket and its name at both
ends: who led each month, and who overtook whom, which the values tangle
together on a line chart. A tie keeps the order the series sort in, so two
equal series do not swap places. A series with nothing in a bucket is ranked
as nothing there. The value is in the tooltip; `series` is required.

```yaml
- kind: chart
  chart: bump
  title: Account managers ranked by revenue
  x: {field: ordered_at, grain: month}
  series: {field: rep}
  y: {field: revenue, aggregate: sum}
```

A `control` chart draws `y` over `x` as a line with its average and an upper
and a lower limit `sigma:` standard deviations either side — three when unset,
anything from 1 to 6 — over a shaded band, and marks each point beyond a limit
in red: whether this month is the usual noise or a signal worth asking about.
The average and the deviation are the points on show, so they move with the
filters; the deviation is the population's, and fewer than two points draw a
plain line. A lower limit below nothing is left off when nothing drawn is below
it either, as for a count or a duration. The limits are named on the chart as
reference lines, in the measure's format, and the scale runs over the points
and the band rather than from nothing. `series` and `references:` are refused;
`sigma:` is refused on any other chart.

```yaml
- kind: chart
  chart: control
  title: Hours to resolve, month by month
  x: {field: opened_at, grain: month}
  y: {field: resolution_h, aggregate: avg}
  sigma: 2
```

A `cohort` chart draws a row for each cohort of `x`, such as the month a
customer joined, and a column for each period of `series` since, such as
months in, numbered from 0. The first column holds each cohort's size in the
measure's format. Every later cell holds the cohort's measure in that period as
a share of its first period. The data carries the periods: the dataset works
out how long after joining each row falls. Shares are shaded in equal steps
from nothing to all, so a darker cell means a cohort that kept more, whichever
row it sits in. Periods a cohort has not reached yet are left blank, which is
what gives the chart its triangle. Number-like periods are put in numeric order
(0, 1, 2 … 10), and the rows follow the report's `sort:`. `series` is required.

```yaml
- kind: chart
  chart: cohort
  dataset: club
  title: Club members still buying, by the month they joined
  x: {field: joined, grain: month}
  series: {field: months_in}
  y: {field: member, aggregate: count}
  sort:
    - {field: joined, dir: desc}
```

A `marimekko` chart draws a column for each category of `x`. Each column's
width is that category's share of the whole, and it is split top to bottom by
each `series` value's share of the column. This shows how big each segment is
and who holds it in one view. Each part shows its share inside it where the
share fits. Each column's name and its share of the whole sit under it, and
the tooltip gives the value. The widest column comes first unless the block
has a `sort:`. Only values above zero take up space. `series` is required, and
`stacked` is refused.

```yaml
- kind: chart
  chart: marimekko
  title: Revenue by region and channel
  x: {field: region}
  series: {field: channel}
  y: {field: revenue, aggregate: sum}
```

A `radial` bar chart draws each category of `x` as a ring, the largest
outermost: its arc sweeps clockwise from twelve o'clock as far as its value
against the largest's three quarters of a turn, over a pale track of the
whole, and its name and figure sit in the quarter the arcs leave clear. It is
for a handful of categories on a dashboard's front page, so it draws the
largest eight and says how many there were; a bar chart is the better choice
past that. Values below nothing draw no arc. `series` is refused.

```yaml
- kind: chart
  chart: radial
  title: Revenue by region
  x: {field: region}
  y: {field: revenue, aggregate: sum}
```

A `butterfly` chart reads two `metrics`, like a dumbbell, and draws each
category of `x` as two bars back to back: its name in a middle column, the
first metric running left from it and the second running right, both on one
scale from nothing, each with its figure past its end and the two named in the
key. Women and men by age band, leavers and hires by department, this region
against that one — a population pyramid or a tornado chart. Rows come in the
order the categories sort unless `sort:` says otherwise, so age bands stay in
order. A value below nothing draws no bar. `y` and `series` are refused.

```yaml
- kind: chart
  chart: butterfly
  title: Left and hired this year, by department
  x: {field: department}
  metrics:
    - {field: leaver, aggregate: count, label: Left}
    - {field: hire, aggregate: count, label: Hired}
```

A `slope` chart compares two periods: each value of `series` is a line from
its measure in the first bucket of `x` to its measure in the last, blue where
it rose and red where it fell, with its figure and name at both ends. The
buckets between are left out — a line through all of them is a `line` chart.
`x` is usually a date at a grain (`grain: year` for this year against last),
and the first and last buckets are the first and last the filters leave.
Labels on each side keep their order and are pushed apart where two values
are close; on a narrow screen the names are written once, on the right.
`series` is required, and a series with one bucket has nothing to compare.

```yaml
- kind: chart
  chart: slope
  title: Revenue by category, November to October
  x: {field: ordered_at, grain: month}
  series: {field: category}
  y: {field: revenue, aggregate: sum}
```

A `waffle` chart draws a hundred squares, ten by ten. Each category of `x`
fills as many squares as its whole-percent share of the total, filling row by
row from the top left with the largest category first. The squares are shared
out by largest remainder, so they always add up to a hundred: shares of 33.4,
33.3 and 33.3 fill 34, 33 and 33. Values below zero take no squares. The key
names each category with its share, and a square's tooltip gives its value.
`series` is refused.

```yaml
- kind: chart
  chart: waffle
  title: Revenue by category, out of a hundred
  x: {field: category}
  y: {field: revenue, aggregate: sum}
```

A `tree` chart draws each value of `x` as a box joined to its parent, which
`series` names: who a person reports to, or which unit a department sits in.
Levels run left to right from the root. Each leaf takes its own row, and each
parent is placed midway between its first and last child. Every box shows its
branch total (its own measure plus everything under it), and the tooltip gives
both its own figure and the total. A node whose parent is blank, or isn't on
the chart (for example because a filter dropped it), becomes a root. If a loop
is found, it is broken at a node that becomes a root. Children are shown in
the order the rows come, which follows the block's `sort:`. The chart draws at
most 200 boxes.

```yaml
- kind: chart
  chart: tree
  dataset: org
  title: How the company is organised
  x: {field: unit}
  series: {field: reports_to}
  y: {field: person, aggregate: count}
```

A `scatter` or a `bubble` chart takes `quadrants:`, which splits it into four
boxes by a dashed line across each scale: value against effort, growth against
margin, the two-by-two of a portfolio review. Each line falls where `x:` or
`y:` puts it, in its measure's units, or at the average of the dots where it is
not given, so it moves with the filters; a scale widens to reach a line placed
beyond its dots. `labels:` names the boxes, four of them in reading order — top
left, top right, bottom left, bottom right — written muted in their outer
corners. `quadrants: {}` draws the lines alone. Refused on any other chart.

```yaml
- kind: chart
  chart: scatter
  title: Account managers — units against revenue
  x: {field: rep}
  xValue: {field: units, aggregate: sum}
  y: {field: revenue, aggregate: sum}
  quadrants:
    labels: [Big tickets, Stars, Catching up, Volume]
```

A `line` or an `area` chart takes `step: true` to draw as steps. Each point's
value holds level until the next point's x, then the line goes straight up or
down to it. This suits a value that holds between changes, such as a price, a
rate, a promised SLA or a headcount, where a slope would suggest it drifted.
Points, tooltips and stacking work as they do on any line or area.

```yaml
- kind: chart
  chart: line
  title: The SLA we promised, month by month (h)
  step: true
  x: {field: opened_at, grain: month}
  y: {field: sla_h, aggregate: avg}
```

A `line` or an `area` chart takes `smooth: true` to draw a curve through its
points rather than straight segments, for a trend read for its shape more than
its corners. The curve is monotone: between two points it stays between their
values, so it never shows a peak or a dip that no row has, which a plain spline
does wherever the data turns sharply. Points, tooltips, stacking and the PDF
work as they do on any line or area. A chart is smoothed or stepped, not both;
asking for both is refused.

```yaml
- kind: chart
  chart: area
  title: Visits by week
  smooth: true
  x: {field: visited_at, grain: week}
  y: {field: visits, aggregate: sum}
```

A `line` chart takes `forecast:`, a number of periods from 1 to 24. It fits
a straight line through its points by least squares and draws that trend
dashed along the data, then on for that many periods past the last one. Each
period ahead gets a hollow dot. Behind the dots, a shaded band shows the
range each forecast is likely to fall in (a 95% prediction interval from the
scatter about the trend). The band widens with distance, and the tooltip on
each dot gives the forecast and its range. If every point is at or above
zero, the forecast and its band stop at zero. `x` must be a date bucketed by
`month`, `quarter` or `year`, so the periods ahead can be named. The line
cannot be split by `series`, and needs at least three points; with fewer it
is drawn plain.

```yaml
- kind: chart
  chart: line
  title: Revenue, and the next quarter on its trend
  x: {field: period, grain: month}
  y: {field: revenue, aggregate: sum}
  forecast: 3
```

A `stat` takes a `trend:` — a date and a period — and draws its number over
those periods under the figure, with the last against the one before as the
change it reports: "▼ 12.4% vs Jun 2026". Whether a fall is good news is the
measure's to say, and `better: lower` says it, for days to pay or tickets
open. The periods are the same statement a line chart of the measure would
be, over the same rows the tile's own figure reads.

What the change is measured against is the reader's to choose, not the
author's. A render request may carry `"compare": "year"`, and then the last
period is set against the same period a year before — October 2026 against
October 2025, a day or a week against the one 52 weeks earlier so a Monday
meets a Monday — and labelled with it: "▲ 45.7% vs Oct 2025". That year is
read even where the reader's own filter on the trend's date leaves it out,
which it usually does; every other filter, and the reader's row scope, apply
as to the figure. Where it held nothing the tile says "Nothing in Oct 2025 to
compare with" rather than a change against the month before. `previous`, the
period before, is the default; any other value is refused. The portal offers
the choice above a report with a trended stat.

Where the reader has filtered the trend's date to a range, the change is that
range taken whole: its figure against the same figure over the range before it,
as long — October against September, the third quarter against the second,
ten days against the ten before — or, with `"compare": "year"`, against the
same range a year before. Its last day against the day before, which is what
the line's last two points are once a month is drawn by day, is noise. The
earlier figure is the tile's own statement run again over the earlier range, so
an average or a distinct count is that range's own.

A `stat` also takes a `target:`, as a gauge does: a fixed `value`, or a
`field` folded over the same rows as the figure, in the same statement. The
tile then draws a bar to the target under its figure and says how far along it
is, "95% of annual target $6.5M", with the target in the measure's format. Past
the target the bar is full, in the good tone, with a tick where the target
fell. A target of zero is refused, because nothing is a share of it. Stat
tiles are drawn in the portal and the embed; a PDF prints no tiles.

```yaml
- kind: stat
  label: Revenue
  value: {field: revenue, aggregate: sum}
  target: {value: 6500000, label: Annual target}
```

```yaml
- kind: stat
  label: Billed
  value: {field: total, aggregate: sum}
  trend: {field: issued_at, grain: month}

- kind: chart
  chart: calendar
  title: Billed by day
  x: {field: issued_at}
  y: {field: total, aggregate: sum}
```

```yaml
- kind: chart
  chart: sankey
  title: Where billing stands, by customer
  x: {field: customer_name}
  series: {field: status}
  y: {field: total, aggregate: sum}
```

```yaml
- kind: chart
  chart: histogram
  title: Invoice sizes
  x: {field: total}
  bins: 20

- kind: chart
  chart: boxplot
  title: Invoice sizes by status
  x: {field: status}
  y: {field: total}
```

```yaml
- kind: chart
  chart: bullet
  title: Billed against plan
  x: {field: region}
  y: {field: total, aggregate: sum}
  target: {value: 250000, label: Plan}
  bands: [0.5, 0.8]
```

Every chart is drawn at the width of the panel it is in, and drawn again when
that changes, so a circle stays round, a label is measured and cut to its room
rather than run off the edge, and category labels thin to every second or
third when they would touch. A bar carries its number at its end, and a bar
below zero grows left from a line at nothing. A chart split by `series:` has a
legend whose keys hide and show each series. A `donut` carries the total in its
middle, and both share charts list every slice with its value and its share.
Numbers on a chart are always the ones the server formatted.

A scatter's horizontal axis is a measure, so it is `xValue` and not `x`. `x`
stays the dimension that says what each dot *is* — which is also what bounds
the chart, since one dot per row is one dot per however many rows the dataset
has.

```yaml
- kind: chart
  chart: bar
  title: Billed by month and carrier
  x: {field: issued_at, grain: month}
  series: {field: carrier}
  stacked: true
  y: {field: total, aggregate: sum}
```

#### Small multiples

A line, area or column chart split by `series` takes `facet: true` to draw a
small chart for each series, side by side, instead of every series across one
plot. The panels share one scale, so a panel that reaches higher is larger,
not drawn against a different axis. Three channels' months read as three
shapes, where three lines across one plot crossed each other every month.
In the portal and the embed the panels sit three across where there is room,
and on paper three across under the chart's title. It is refused without a
`series`, and on a stacked chart, because a stack adds the series up and a
facet draws them apart.

```yaml
- kind: chart
  chart: area
  title: Revenue by channel, month by month
  facet: true
  x: {field: ordered_at, grain: month}
  series: {field: channel}
  y: {field: revenue, aggregate: sum}
```

#### Reference lines

`references:` draws up to three lines across a chart's value scale, for what
the marks are read against: a target, an SLA, the average. Each is a fixed
`value`, in the measure's own units, or a `stat` of what the chart draws —
`avg`, `median`, `min` or `max` — worked out after filters and of the stacks
where the chart stacks, so it moves with the marks. `label` names it; a stat's
line is named for the stat where it has none.

```yaml
- kind: chart
  chart: column
  title: Revenue by month
  x: {field: ordered_at, grain: month}
  y: {field: revenue, aggregate: sum}
  references:
    - {value: 1500000, label: Target}
    - {stat: avg}
```

A line is dashed and named with its figure, in the measure's format, at the
right end, in the browser and on paper, and drawn over the marks so a bar
that missed the target does not hide it. The scale widens to reach a line
outside the marks: a target nobody hit is the reason to draw one. They go on
the charts with a value scale — `line`, `area`, `column`, `combo` (read
against its left scale), `waterfall`, `boxplot` (stats of the medians),
`scatter` and `bubble` — and not on one stacked to its whole, whose scale is
shares. A line is not a series: it is not in the legend, and hiding every
series leaves it where it is.

### Charts that filter

A chart is also a control, the same way a map is (see "Maps that filter"
below). When a report filter is bound, in the chart's dataset, to the field the
chart groups by, a click on a mark in a browser opens a menu that narrows the
report to it:

- **Text.** A `string` or `enum` filter bound to `x` or `series` takes the
  label clicked, as `in`. On a stacked column, clicking one part offers both
  its month and its series.
- **Dates.** A `date` filter bound to a date `x` takes the bucket clicked, as
  the `between` of its first and last day. This works at `month`, `quarter` and
  `year` grain, and for a calendar's days. `day` and `week` buckets are
  labelled without their year, so they offer nothing.

The rest of the report narrows, and the chart stays whole with what was picked
highlighted, so another bar can still be picked. The menu over a picked mark
offers "Clear filter". A date filter only counts as picked when it holds
exactly one of the chart's buckets. A range typed into the filter bar narrows
the chart like any other block. On paper, nothing can be clicked, so the chart
is narrowed like everything else.

Every chart that buckets a category takes part. Waterfalls, funnels, gauges,
histograms and the "Other" a sankey folds the smallest flows into do not,
because their marks are not values of a field.

### The rows behind a mark

The same menu offers **Show rows**. It replaces the chart with the rows behind
the mark, with "Back to chart" to return. The rows are the dataset's fields
that aren't `hidden`, read under the filters the chart was drawn with, plus the
mark's own labels: its category, and its series on a stacked part, a heatmap
cell or a sankey band. They're sorted by the chart's measure, largest first,
and stop at 100 (`run.MarkRowsMost`), with a note saying there are more. No
filter has to exist for this. A chart grouped by a text field, or by a date
whose label says its year, opens its rows.

The rows are read under the reader's row-level security, like every other
read. A reader who names another customer's bar gets no rows, not that
customer's rows. A viewer asks for them with `POST /v1/reports/{name}/rows` (or
`/v1/embed/reports/{name}/rows`), sending `{output, block, x, series, filters,
params}`. The labels are bound as values. The fields they narrow come from the
chart's definition, never from the request.

### Several measures at once

`metrics:` replaces `y` on the types that read a list. A combo draws each
measure its own way against shared buckets; a funnel's metrics *are* its stages,
in the order they are listed, so it has no `x` at all.

```yaml
- kind: chart
  chart: combo
  title: Billed and margin
  x: {field: issued_at, grain: month}
  metrics:
    - {field: total,  aggregate: sum, label: Billed, draw: bar}
    - {field: margin, aggregate: avg, label: Margin, draw: line, axis: secondary}
```

**`axis: secondary` is opt-in, per measure, and never a default.** Two scales on
one plot is the most-flagged mistake in charting: where the two axes line up is
a choice nobody made on purpose, so the chart shows a correlation that is not in
the data. Sharing one scale is the default, and a measure that genuinely needs
its own has to say so — which is the difference between a considered decision
and an accident. The viewer marks such a track "(right)" in the legend and
reads it against a second axis on the right, its numbers in the track's own
colour, because a reader otherwise has no way to know that line is not
comparable to the bars beside it.

A funnel comes in two shapes, because data does. Stages as **columns** is how
most warehouses model one:

```yaml
- kind: chart
  chart: funnel
  title: Conversion
  metrics:
    - {field: quoted,  aggregate: count, label: Quoted}
    - {field: ordered, aggregate: count, label: Ordered}
    - {field: paid,    aggregate: count, label: Paid}
```

Stages as **rows** of a dimension works too — `x` and `y`, ordered largest first,
because a funnel that is not descending is a bar chart. Either way the server
computes each stage's share of the first and the fall from the one above it, so
every renderer shows the same percentages.

### Waterfalls, heatmaps, gauges and treemaps

A **waterfall** is `x` and `y` like a bar chart; the difference is drawn, not
queried. The server accumulates the running total and sends where each bar
floats, so the last bar lands where the arithmetic says rather than where a
chain of float additions done twice in two languages happens to put it. A
closing total is appended automatically. Rises and falls take a diverging pair —
blue and red, deliberately not green and red, which is the one pair a colourblind
reader cannot separate on the one chart whose whole point is which side of
nothing a bar is on. Each column carries its change written over it, and a
dashed thread takes the running total from one column to the next.

A **heatmap** needs both dimensions: `x` along the top and `series` down the
side. The grid comes back dense, and a pair no row matched is marked `empty`
rather than dropped — "no rows" and "rows totalling nearly nothing" are
different answers, and the ramp's lightest step cannot say both. A cell carries
its value where the value fits, and a key under the grid says what each shade
spans.

A **gauge** folds the whole set to one number and reads it against a `target:`,
which is either a measure or a fixed value:

```yaml
- kind: chart
  chart: gauge
  title: Billed against plan
  y: {field: total, aggregate: sum}
  target: {value: 100000, label: Plan}    # or {field: quota, aggregate: sum}
```

The dial runs from nothing to the target, both ends labelled, with the value and
its share of the target in the middle. The arc is capped at the target and
beating it turns it to the good colour and is said in words beside it, because
an arc drawn to 180% wraps past its own start and reads as 80%.

A **treemap** nests when `series` is set: the groups become outer rectangles and
each is laid out again inside its own box. The squarified layout runs on the
server for the same reason the map's projection does — it is an algorithm with a
right answer, and running it in every viewer means three attempts at it. Negative
values are dropped: a treemap encodes quantity as area, and an area cannot be
negative.

Funnel stages and a flat treemap's rectangles take an **ordinal** ramp — one hue,
stepped — rather than eight categorical hues, because swapping two of them
changes what the chart says. A reader should see the order in the colour instead
of discovering there was one by reading the labels.

### Pivots

A **pivot** is a crosstab: one dimension down the side, one across the top, and
a measure folded into every cell where they meet, with a total on the right of
each row and along the bottom of each column.

```yaml
- kind: pivot
  title: Billed by status and month
  value: {field: total, aggregate: sum}
  pivot:
    rows: {field: status}
    columns: {field: issued_at, grain: month}
```

The measure is the block's `value`, as a stat's is; only the two axes are the
pivot's own. Either axis takes a `grain` when it is a date. `filter` narrows it
as it narrows any block.

The database folds each pair, and the server crosses them. Rows come in
ascending order and columns in the order of what they are — dates by date,
numbers by size — rather than by how their labels sort as text, so April does
not land before January.

The totals are folded by the measure's own aggregate, not added up. A `sum` or
a `count` adds, a `min` keeps the smallest and a `max` the largest, and an
`avg` brings the sum and count each average was divided from: the total of a
row of averages is the average of the rows behind it, which is not the mean of
the cells and is the number people look in the Total column for.

A cell no row reached is blank, not zero — a pivot is mostly read for its gaps,
which customer bought nothing in March, and a zero there is a sale of nothing.
A cell whose rows had a null measure is a dash.

It is bounded on both axes, and nothing it read is dropped. Past 24 columns the
rest are folded into one last column, "12 more", and past 500 rows the same
happens down the side, so the cells across a row still add up to its total. It
reads at most 50,000 cells; one that reached that says so on its bottom row,
"Total of the first 50,000 cells", rather than offering a total of less than it
claims.

A pivot across dates can draw each row as a small line, `sparkline: true` under
`pivot:`. The line goes in a "Trend" column beside each row's name, so twelve
months of a line of the P&L read as a shape before anyone reads a figure, and on
a screen too narrow for every month it is still in view. Each row is drawn
against its own lowest and highest month, so it shows a row's shape, not its
size beside the others. A month nothing matched is drawn at nothing. The bottom
row's line is the column totals. It is refused across anything that is not a
date with a `grain`, because a line through categories only draws the order
they sort in, and it is left out of a spreadsheet tab, whose cells hold numbers.

```yaml
- kind: pivot
  title: P&L by month
  value: {field: actual, aggregate: sum}
  pivot:
    rows: {field: line}
    columns: {field: period, grain: month}
    sparkline: true
```

`shade: true` under `pivot:` colours each cell by where its figure falls among
the others, on the ramp a heatmap uses and classed the same way, by quantile,
so the ramp is spent where the figures are. The large cells of a headcount by
department and level are seen before any is read. The totals are left plain,
because they are a different size of thing and would take the darkest shade
from every cell, and so is a cell no row reached. It works on any pivot, in
the portal, the embed and the PDF.

A pivot is crossed where it is read and reaches every renderer as the table it
then is — the embed, the portal, a PDF and a workbook draw it with the table
they already draw. A paginated document prints one table: a pivot prints when
it is the first table or pivot in the layout. A spreadsheet tab can be a pivot
too, with its cells and totals left as numbers:

```yaml
- name: xlsx
  renderer: spreadsheet
  sheets:
    - name: By month
      value: {field: total}
      pivot:
        rows: {field: status}
        columns: {field: issued_at, grain: month}
```

A tab is a list of `columns` or a pivot, not both. The JasperReports importer
turns a crosstab with one row group and one column group into a pivot per
measure; see [migrating-from-jasper.md](migrating-from-jasper.md).

### Data bars

A table's `bars:` names columns whose figures each get a bar drawn behind
them, as long as the figure's share of the largest in its column, in the
browser, the embed and the PDF. The figure is still what is read. The bar is
what is compared, so the largest orders on a page sort themselves by eye. A
negative figure's bar is red and as long as its size. A cell that is not a
number has no bar. Each column must be one the table lists.

```yaml
- kind: table
  title: Largest orders
  columns: [ordered_at, region, rep, revenue, margin]
  bars: [revenue, margin]
  sort:
    - {field: revenue, dir: desc}
  pageSize: 25
```

The largest is the largest on the rows sent. A table cut at its page size
scales its bars to that page, which holds the bars they are read against.

### Coloured cells

A table's `heat:` names columns whose cells are coloured by their figure, as a
heatmap's are: on the same ramp, darkest for the highest, classed by quantile
so a column with one outlier still uses every shade. Each column is classed on
its own, because a table's columns are different measures, and a revenue and a
margin share no scale. The browser, the embed and the PDF all colour the cells.
A cell that is not a number stays plain. Each column must be one the table
lists, and a column can't take both `heat` and `bars`.

```yaml
- kind: table
  title: Reps this quarter
  columns: [rep, revenue, margin, orders]
  heat: [revenue, margin]
  bars: [orders]
```

As with bars, the classes are taken from the rows sent, so a table cut at its
page size colours that page.

### Maps

A map is a chart type, and its layers are a list rather than a type per
combination — "shade the regions and put a dot on each depot" is the question
authors ask, and a type per combination is a list nobody can hold.

```yaml
- kind: chart
  chart: map
  title: Parcels by region
  x: {field: region}
  y: {field: parcels, aggregate: sum}
  map:
    layers: [polygon, scatter]
    geometry: region_shape      # a field holding GeoJSON
    lat: depot_lat
    lon: depot_lon
    basemap: {provider: mapbox, style: light}
```

| Layer | Needs | Draws |
| :--- | :--- | :--- |
| `polygon` | `geometry` or `countries` | Regions shaded by `y` — a choropleth |
| `line` | `geometry` | Routes, roads and pipelines, coloured by `y` |
| `hexbin` | `lat`, `lon` | Points folded into hexagons, each shaded by the total inside it |
| `heat` | `lat`, `lon` | Point values spread into a density field |
| `cluster` | `lat`, `lon` | Points that would overlap drawn as one counted circle, separating as the reader zooms in |
| `bubble` | `lat`, `lon` | A circle per point, sized by `y` |
| `scatter` | `lat`, `lon` | A dot per point |
| `flow` | `lat`, `lon`, `toLat`, `toLon` | An arc from each origin to its destination, with a head where it lands |
| `radius` | `lat`, `lon`, `radiusKm` | A circle of `radiusKm` around each point, measured on the ground — a delivery area, a catchment |
| `h3` | `h3`, or `lat` and `lon` | Uber's H3 cells, each shaded by the total in it: a column of cell ids, or the places binned |

`x` names what each row is, in its tooltip — the region a polygon shades, the
depot a dot marks. `map.region` overrides it, so a block can group by a code and
label with a name.

**Countries need no geometry.** `countries:` names a field holding each row's
country — its name, `France`, or its ISO 3166 code, `FR` or `FRA` — and the
polygon layer shades it from the outlines cronos carries, Natural Earth's
1:50,000,000 countries (public domain, 242 of them, small states included):

```yaml
- kind: chart
  chart: map
  title: Revenue by country
  x: {field: country}
  y: {field: revenue, aggregate: sum}
  map: {countries: country}
```

Case, accents and punctuation do not matter, and the common other names are
known — `USA`, `UK`, `Czech Republic`, `Ivory Coast`, `Türkiye`. Rows naming one
country several ways are one outline with their values folded, drawn under the
country's name when the row was labelled by its code. A name that is no country
cronos knows is listed under the map, on screen and on paper, rather than left
off it quietly. `countries` and `geometry` are one or the other, and countries
take the polygon layer only: a country is an area.

Anything else is a **field**: a column of GeoJSON, which is what
`ST_AsGeoJSON` returns in PostGIS and in DuckDB's spatial extension — a
country's provinces, sales territories, delivery zones. One field serves both geometry layers: the polygon layer shades the Polygons
and MultiPolygons in it and the line layer strokes the LineStrings and
MultiLineStrings, so a column holding districts and the roads between them is
one block. A geometry no requested layer draws — a line under a polygon layer —
is refused with a sentence rather than drawn as nothing. Points belong in `lat`
and `lon`: `ST_Y(geom) AS lat, ST_X(geom) AS lon` in the dataset's query.

An `h3` layer draws the cells of [H3](https://h3geo.org), the hexagon grid a
warehouse can index its rows by and join to anything else indexed the same way.
Given `h3`, a field of cell ids — as text, `871969c9bffffff`, or as the integer
some warehouses store — it shades each cell by its rows, as the warehouse
grouped them; with `h3Resolution` coarser than the column it adds each cell up
into its parent, as H3 itself rolls cells up. Without `h3` it bins the places
at `lat` and `lon` into cells at `h3Resolution`, 1 to 15, or at the resolution
about two dozen cells span the data. A value in the column that is not a cell
is left out, as a place with no coordinates is.

Every other layer of a large map is gathered in the database. H3 has no form in
the SQL most warehouses speak, so an h3 layer over more rows than a map holds
reads them — once, keeping the cells and never the rows — up to 200,000, and
says so under the map past that; index the rows by cell in the warehouse to
count them all. Adding cells up — binning places, rolling cells into parents,
or a cell's rows under more than one label — refuses `avg`, as hexagons do.

`hexbin` sizes its hexagons with `hexKm`, their width flat side to flat side in
kilometres; without it about two dozen span the data. A width rather than a
count, because a count redraws the grid whenever a filter moves the edge of the
data, and a hexagon that changes size when somebody filters by carrier is a
number that cannot be compared with the one before it. The grid is regular in
Web Mercator, which stretches a kilometre further from the equator, so the width
holds to within two and a half percent: it is set by the stretch at the middle
of the data rounded to a step of five percent, and a filter leaves the grid
exactly where it was unless it moves the data far enough to change that.

`labels: true` names the regions and places on the map itself — a region in
its middle, a place beside its mark — as many as fit without one covering
another, the largest first, so a continent names its biggest few and a street
names everything. `animate: true` moves a flow layer's arcs from where each
starts to where it lands; it holds still for a reader whose system asks for
less motion. A `radius` layer's circles are measured on the ground, so one far
north is taller on the map than one at the equator, as the ground it covers
is; a large map circles its places once the reader has zoomed to them one by
one, since a circle around a crowd is an area nobody serves.

**Shades.** The polygon, line and hexbin layers shade each mark from a ramp
of six. `classify` says how the values are split among them:

| `classify` | Each shade holds | For |
| :--- | :--- | :--- |
| `quantile` (default) | the same number of places | skewed measures — most of them |
| `equal` | the same width of values | a measure whose steps mean something: a percentage, a score |
| `jenks` | a run of values between the widest gaps | clumped data; natural breaks, found exactly rather than approximated |
| `custom` | the classes `breaks` sets: up to five upper bounds, ascending | a regulator's thresholds, last year's bands |

A value on a break is in the shade below it. A custom class keeps its colour
whatever the data is, so two reports shade the same threshold alike, and a
band no value reaches is left out of the legend.

`ramp: diverging` takes two hues either side of `midpoint` — zero unless set —
for a measure whose middle means something: a change on last year, a margin,
performance against a target. The three shades below the middle and the three
above are classed apart, each side palest nearest it; classed together, one
large rise would put every fall and every small rise in the same pale band. The
hues are blue and orange, which hold apart under every common colour-vision
deficiency, as red and green do not.

```yaml
map:
  layers: [polygon]
  geometry: shape
  ramp: diverging
  midpoint: 95
  classify: jenks
```

A diverging ramp's custom breaks include its midpoint and at most two either
side of it. `classify` and `ramp` on a map with no shaded layer are refused:
there is nothing for them to colour.

**Colour by category** with `series`, on the layers whose colour is otherwise
unspent — `scatter`, `bubble`, `cluster` and `flow`:

```yaml
- kind: chart
  chart: map
  title: Every delivery, by carrier
  x: {field: city}
  y: {field: parcels, aggregate: sum}
  series: {field: carrier}
  map: {layers: [cluster], lat: lat, lon: lon}
```

It is refused beside `polygon`, `line`, `hexbin` or `heat`, which already spend
colour on the value: two meanings for one channel is how a choropleth with
coloured dots on it becomes unreadable. Categories take the first three colours
of the palette, the way a scatter's series do, and a fourth and later share the
third, named together in the legend. Each is drawn in a shape of its own as
well — a circle, a square, a triangle, each at the same area — on screen and on
paper alike, so a reader who cannot tell two of the colours apart can still
tell the categories apart, and the key shows the shape beside the colour.

A `bubble` layer keys its sizes under the map: three rings drawn to the
bubbles' own rule, at round numbers up to the largest value on it.

The server projects every geometry to **Web Mercator**, simplifies it, and sends
SVG paths — the same argument that keeps currency formatting on the server.
Shipping rings and a projection to every one of an ISV's end users would cost
more than the whole embed bundle's budget. Web Mercator specifically, because it
is the projection every XYZ tile server already publishes in, so a basemap lines
up with the data for free — and because the viewBox of that SVG is then the
window onto the world, a reader **pans and zooms** it without a map library:
drag to move, ⌘ or Ctrl and scroll (or a trackpad pinch) to zoom about the
cursor, two fingers on a touch screen, the `+`, `−` and fit buttons, or the
keyboard once the map has focus. A plain scroll wheel scrolls the page and says
how to zoom; one finger scrolls a phone's page past the map. A map embedded in
somebody else's page must not take their scroll wheel away from them.

#### Basemaps

`basemap` is **empty by default and opt-in**. A basemap is a request from the
reader's browser to a third party that cronos would have chosen for them; it
discloses roughly where the data is, and each provider has terms. Name one of
the providers cronos knows the terms of, the deployment's own map server, or
give a URL for anything else:

| `provider` | `style` | Key |
| :--- | :--- | :--- |
| `openstreetmap` | `standard` | None. The OpenStreetMap Foundation's [tile usage policy](https://operations.osmfoundation.org/policies/tiles/) forbids heavy use: right for a demo or a low-traffic internal report, wrong for an embedded product at volume. |
| `mapbox` | `streets` (default), `outdoors`, `light`, `dark`, `satellite`, `satellite-streets`, `navigation-day`, `navigation-night`, `auto`, or a Mapbox Studio style as `owner/style` | A **public** token (`pk.`) with the `styles:tiles` scope, from `${secret:mapbox-token}`. A secret `sk.` token is refused rather than sent to every reader's browser. |
| `google` | `roadmap` (default), `satellite`, `terrain`, `hybrid`, `dark` (the road map in night colours), `auto`; `language` and `region` localise the labels | A key with the Map Tiles API enabled, from `${secret:google-maps-key}`. |
| `self-hosted` | `light` (default), `dark`, `auto`, or any other style the deployment's tile server publishes, named in lower-case letters, digits, `-` and `_` | None. The deployment's own OpenStreetMap tiles, served by cronos itself and printed in PDFs too — see "Map basemaps" in [deploying.md](deploying.md). Without a tile server set up, the map is drawn without its basemap and says so. |

```yaml
basemap: {provider: openstreetmap}
basemap: {provider: self-hosted, style: auto}
basemap: {provider: mapbox, style: dark}
basemap: {provider: google, style: hybrid, language: id, region: ID}
basemap: {provider: mapbox, style: acme/ckx1y2z3, key: "${secret:mapbox-acme}"}
basemap:
  url: https://tiles.example.org/{z}/{x}/{y}{r}.png?key=${secret:tiles-example}
  attribution: © Example Maps
  maxZoom: 18
```

`style: auto` follows the page the map is drawn on: the provider's light map
on a light page and its dark one on a dark page — Mapbox's `light` and `dark`,
Google's `roadmap` and `dark`, the deployment's own `light` and `dark`. The theme is the one a `data-theme` attribute on
the page or the embedded element names, and otherwise the reader's system
setting; a reader who switches it gets the other map the next time the map
moves. OpenStreetMap's tiles have one look, so it has no `auto`.

A provider brings its own credit line and logo, in its own wording and with the
links its terms want, and cronos draws them; `attribution` is refused beside a
provider for that reason. Google's copyright names whoever supplied the imagery
in view, so the viewer asks Google for it again as the reader pans. `maxZoom`
caps how deep a reader can zoom, below the provider's own limit — a cost control,
since every level is four times the tiles.

A **URL** is any XYZ template: `https`, because an embedded report is served
over https and a browser blocks mixed-content tiles silently; `{z}`, `{x}` and
`{y}`; and `{r}` where the server has high-density tiles, filled with `@2x` on a
screen that has the pixels. `attribution` is required with one, because every
tile source worth using requires its credit line be displayed.

**Keys are secrets, never literals**, resolved the way a datasource's are — see
"Secrets" in [deploying.md](deploying.md). A basemap's key reaches every
reader's browser by construction: it is in every tile request, and anybody who
opens the network tab has it. So a basemap may only name a secret made to be a
tile key — `mapbox-…` for Mapbox, `google-…` for Google, `tiles-…` in a URL —
and anything else is refused when the report is saved. Without that rule,
`${secret:warehouse-password}` in a tile URL would send the database password to
every reader. A deployment with no key for a provider draws the map without its
basemap, says so under the map in words that name no setting, and logs which
secret to set. The builder shows whether a map's key is set and takes one on the
spot, stored in the project like any other secret; Project settings → Security lists
every key the project's maps use.

Google's terms forbid its maps **beside another provider's** on one screen
(Maps Service Terms 3.2.3(e)), so an output that draws a Google basemap and any
other basemap is refused; a map with no basemap is not somebody else's map. Give
the Google maps a report of their own, as the demo's
`parcel-network-google` does.

On **paper** a map is drawn in its own proportions, 90mm tall or as wide as
the page allows — polygons, lines, hexagons, dots and arcs as vector marks, with
the legend — and without its basemap. Its places are sized against its height,
so a map of somewhere tall prints them as large as one of somewhere wide. A
provider's tiles are a third party's, requested by a reader's browser under
that party's terms, and none of those terms is a server printing them into a
document that is then mailed to five thousand people.

A `self-hosted` basemap is the exception, because those tiles are the
deployment's own: a PDF prints the map over them, in the light style whatever
the map asks for on screen (`dark` is printed dark), cropped to exactly the box
the marks are placed in and sharp at twice a screen's density. Regions and
hexagons are shaded over the streets as the screen shades them, a lake inside a
region shows the map under it rather than paper white, and the credit line is
printed under the map. A tile server that cannot be reached prints the map
without its basemap rather than holding the statement back, and logs why. A ring inside another is a hole, on paper
and on screen alike, whichever way the data wound it; an island in a lake, and
one region's exclave in another's hole, are drawn after the hole they sit in.

#### Maps that filter

A map is also a control. Where the report has a filter a map can set, the map
sets it, and the rest of the report follows:

- **Click a place to narrow the report to it.** A map whose places are labelled
  by a text field — `x`, or `map.region` — sets the `string` or `enum` filter
  bound to that same field in its dataset. A click narrows to that place, and a
  click on it again lets it go. The map itself stays whole, with the place
  picked marked, the way a dropdown lists every value rather than only the
  chosen one: narrowed by its own pick it would show a single place, and no way
  to choose another without letting go of the first. On paper, where nothing
  can be clicked, it is narrowed like everything else.
- **Filter to this view.** A map whose `lat` and `lon` are the fields an `area`
  filter binds in its dataset offers to narrow the report to the part of the
  world in view, and outlines the area applied — a box, or a circle for `near`
  — with the way back, "Show everywhere".

Nothing is declared on the map for either: the filters and their bindings say
it already. The filter bar shows what a map set, and applying the bar for
something else keeps it — a picked region stays `in`, rather than becoming the
`contains` a text box would send. An embedding host hears of it as a
`cronos:filter` event (`onFilter` in React), so a host that keeps the filters
itself does not fall behind.

A filter a map sets is a reader's choice and never a constraint on them: a host
pins parameters, not filters, and row-level security is applied under every
query whatever its filters. A map left unnarrowed by its own pick shows no row
its reader could not already see.

#### One dataset over another

`overlays` draws other datasets over a map — depots over the deliveries around
them, stores over the catchments they serve. Each is a map block of its own,
without `kind` and `chart`, reading its own dataset (the map's when it names
none) through its own query; filters and row-level security apply to each as
they do to any block:

```yaml
map:
  layers: [heat]
  lat: lat
  lon: lon
  overlays:
    - dataset: depots
      title: Depots
      x: {field: city}
      y: {field: capacity, aggregate: sum}
      map: {layers: [scatter], lat: lat, lon: lon}
```

Up to four, drawn over the map in the order listed, and the map opens on a box
that holds all of them. Places with no category are drawn in a colour of their
own and named under the map beside it; places coloured by category, or shapes
shaded, are named over their own legend. An overlay has no basemap — it is
drawn over the map's — and no overlays of its own. A large one is gathered and
refined as the reader zooms, like any map; it never sets the report's filters,
which is the map's to do.

#### Maps that play through time

`time` plays a map through the periods of a date — each day's deliveries, a
region's revenue month by month — a period at a time:

```yaml
map:
  layers: [bubble]
  lat: lat
  lon: lon
  time: {field: dropped_on, grain: day}
```

The grain is `day`, `week`, `month`, `quarter` or `year`, and every period is
played, however many there are. The map opens on every period together, as
paper prints it, with a slider under it: play, drag, or step through the
periods with the arrow keys, and "All periods" goes back. In a period each
place is its value then, sized against the busiest place of any period, and
each region is shaded from one set of shades for all of them — so a colour or a
bubble means the same number in the first period and the last, and the legend
says what the shades mean while a period is shown. A region with nothing in a
period is drawn empty and says so; a place or a flow with nothing in it is not
drawn at all. A row with no date counts in the map as it opens, and in no
period.

The map as it opens adds each place up across its periods, and a `size`
measure with it, so `time` refuses `avg` as a map that folds regions from
points does. It is refused beside `hexbin` and `h3`, which fold every place at
once — give them a block of their own — and on an overlay, which is drawn over
the map as it is. A place in each of its periods is a row, so the 5,000 rows a
map holds are places *and* periods: a busy map by day can say it is partial
where the same map by week would not.

#### A million places

A map with more places than a browser can hold is not cut short. Up to 5,000
places a map is its places, a mark each, exactly as it always was. Past that it
is asked again, differently, and the database does the gathering — over every
row, so no total on it counts only some of them:

- **Dots, bubbles, heat and clusters** are gathered into a grid a few pixels
  wide at the depth the map opens at. Each time a reader stops moving the map
  it asks for the part in view, a finer grid each time, until every cell is one
  place with its own name and value. A cell of several says how many places it
  holds and their total — the measure's own aggregate applied again, or their
  average where the measure is an average, which its tooltip says.
- **Hexagons** are folded in the database: the same hexagons, holding the same
  places, as a small map would draw.
- **Regions** under points are totalled over their own rows, so an average of
  a region is exact rather than refused.
- **Flows** are gathered into routes between cells, the busiest 5,000 kept,
  and split into the flows they are as a reader zooms in.
- **Categories** keep their colours in every view. The most common get the
  palette's first colours once, when the map opens, and every view is coloured
  by that.

A view is a render of less of the world: the same parameters, filters and
row-level security, applied again by the server — an embedded reader's view is
asked for with the embed's own token. The map says under itself how many places
it holds. On paper it is its cells, dots sized by how many places each holds; a
page cannot zoom, so a few thousand of them.

How long a large map takes to open is how long the warehouse takes to group
every row: a million places open in about 0.9 s on Postgres and 3.4 s on SQLite,
and a view of a few streets answers in tens of milliseconds. The demo's `fleet`
report draws two hundred thousand van positions three ways.

Regions are the one thing a map still cuts: one reads at most 5,000 of them,
and says so under itself and on paper if it had more.

One block compiles to one query, so a map's layers share a grain. Asking for
the geometry field *and* points runs at the point grain and adds each region up
from the points under it, and a `hexbin` layer adds each hexagon up from the
points inside it. That is exact for `sum`, `count`, `min` and `max`, and it is
refused for `avg`: an average of averages is a number nobody measured that looks
entirely plausible. `hexbin` is refused beside `polygon` and `line` for the same
family of reason: both shade from the ramp, one from rows and one from folded
points, and one legend cannot explain two scales. Split the layers across two
blocks if you need both. Two tables become one map by joining them in the
dataset's query — the demo's `zones` dataset puts a zone's outline and its
depot's position in one row — or by drawing one over the other with
`overlays`, each at its own grain.

## Template

A paginated output's running header and footer are the built-in lines — the
organisation and the report's title across the top, page X of Y along the
bottom — unless the output says otherwise. It can say so with a line of text:

```yaml
footer: {text: "Questions? billing@acme.example · page {{ .page }} of {{ .pages }}"}
```

`{{ .page }}` and `{{ .pages }}` count within each recipient's own statement,
not the run. Everything else in the line is printed as it is written: it is
text, never Typst.

Or it can name a `Template`, which is how a letterhead gets onto a statement:

```yaml
apiVersion: cronos.dev/v1
kind: Template
metadata:
  name: letterhead
spec:
  source: |
    #let header(ctx) = grid(
      columns: (1fr, auto),
      [*Acme Logistics* \ 12 Harbour Road, Rotterdam],
      align(right)[#ctx.title \ Page #ctx.page of #ctx.pages],
    )
```

```yaml
    - name: pdf
      renderer: paginated
      page: {size: A4, margins: 25mm}
      header: {template: letterhead}
```

The source is Typst. It defines `header(ctx)`, `footer(ctx)` or both, and a
report naming it as a header needs the first, as a footer the second — checked
when the report is published, not when the schedule fires. `ctx` carries
`page` and `pages` (counted as above), `group` (whose statement the page
belongs to), `title`, `period` and `org`. The whole document is in
`data.json`, beside the template, if it needs more.

What a template can reach is its render's own directory and nothing else: the
document, the shipped template and itself. So a logo is written into it — SVG
in a string, through `image(bytes("<svg …>"), format: "svg")` — and the example
in `examples/templates/letterhead.yaml` does exactly that. A template may not
import a Typst package, which would be fetched from the network inside the
server; it is refused when stored, and the typesetter runs with no route out
for an import computed at run time. A template is at most 256 KB.

A header that grows taller than the top margin runs into the page, so a
letterhead wants `margins` large enough to hold it. One output draws one or the
other on each of its header and footer, never both. A template a report draws
with cannot be deleted until the report stops naming it.

## Schedule

Bursting is first-class: one definition fans out to many parameterised runs and
many recipients. This is what operational reporting needs and what dashboard
tools do not have.

```yaml
apiVersion: cronos.dev/v1
kind: Schedule
metadata:
  name: monthly-customer-statements
spec:
  report: monthly-invoice-statement
  output: pdf
  cron: "0 6 1 * *"
  timezone: Europe/Berlin

  burst:
    over:
      dataset: active-customers
    bind:
      customer_id: "{{ .row.id }}"
      from: "{{ .run.periodStart }}"
      to: "{{ .run.periodEnd }}"
    concurrency: 8

  deliver:
    - via: email
      to: "{{ .row.billing_email }}"
      subject: "Your {{ .run.periodLabel }} statement"
      attach: {filename: "statement-{{ .row.id }}.pdf"}

  onFailure:
    retries: 3
    backoff: exponential
    alert: ops@acme.com
```

A burst runs as the principal that owns the schedule, and each row's run still
applies the dataset's RLS. A schedule cannot be used to widen access.

### Sending only when a number crosses a line

`when` turns a schedule into an alert. It still runs on its cron, but first it
reads one stat from the report and sends nothing while that stat is inside its
lines:

```yaml
spec:
  report: sales-performance
  output: pdf
  cron: "0 7 * * *"
  timezone: Europe/Berlin
  when: {stat: Revenue, below: 500000}
  deliver:
    - via: email
      to: ops@acme.com
      subject: "Revenue is {{ .run.figure }}, {{ .run.crossed }} {{ .run.threshold }}"
```

| Key | Meaning |
| :--- | :--- |
| `stat` | The stat's label, as the report shows it above the number. It is looked for in the schedule's `output` first, then in the report's other outputs. |
| `below` | Send when the figure is less than this. |
| `above` | Send when the figure is more than this. With `below` as well, the schedule sends when the figure leaves the band; `below` must be less than `above`. |

Only that one stat's query runs before deciding, under the schedule's `params`
and its owner's row scope. The line is strict: a figure exactly on it has not
crossed. Once it has, the run sends as any other and offers three more values
to its templates: `{{ .run.figure }}` (the stat as the reader sees it),
`{{ .run.crossed }}` (`below` or `above`) and `{{ .run.threshold }}` (the line).

A run that stays inside its lines is recorded with the status `quiet`, shown as
"Nothing to send" in Activity, so an alert that checked is told apart from one
that never ran. A stat the report does not have, or one with no number, fails
the run rather than staying quiet. `when` cannot sit beside `burst`: a burst
decides per recipient, and an alert waits on one figure for the whole run.

## Sharing

Sharing is an action and a record, not a kind. A one-off send is logged; a link
is a row with an audience and an expiry. Neither is a definition, so neither
gets a YAML file.

The security model is the design. A shared report has to render as *somebody*,
and there are only two honest answers:

| | Renders as | Recipient sees |
| :--- | :--- | :--- |
| **Send** (whatever channels are configured) | You, now | A snapshot of **your** rows, frozen |
| **Link — people in the project** | Them, live | Their own rows, after signing in — possibly fewer |
| **Link — anyone with the link** | You, at creation | A snapshot of **your** rows, frozen, until it expires |

What is deliberately absent is a *live* link that runs as the sender for anyone
holding the URL. That combination looks like a convenience and behaves like an
unauthenticated export of someone else's data, and it is the one shape that
turns row-level security into decoration.

Every option states what the recipient will actually see, next to the control.
"Share" is the word under which data leaves a system.

### Channels

Five channels ship: `email`, `file`, `s3`, `sftp` and `webhook`. Which of them a
deployment has depends on what it configured — `email` needs `CRONOS_SMTP_HOST`,
`s3` an endpoint and credentials, `sftp` a server and its known host key,
`webhook` a signing secret and the hosts it may post to — and the portal offers
the ones it has rather than a list compiled into the bundle.

What `to:` means is the channel's: an address for `email`, a folder for `file`
and `sftp`, an `s3://bucket/key` for `s3`, and an https URL for `webhook`. See
"Delivering by SFTP" and "Delivering by webhook" in docs/deploying.md.

A schedule naming a channel the deployment has not got is refused at publish,
with the list of what it does have. It used to be accepted and to fail in the
burst instead, which is the same mistake arriving at 06:00 with nobody watching.

Email rejects attachments over 25 MB.

Telegram is not a channel. A settings panel for it exists in the portal against
a fixture, and earlier versions of this document and of the v0.5.0 changelog
described it as shipping; it does not, and nothing delivers through it.

## Storage and versioning

Files are canonical, but the repository is the runtime store. On publish, a
definition is validated, canonicalised and written as a content-addressed
version with an author, a timestamp and a parent. Names resolve to the current
published version; runs record the exact version hash they executed, so a
delivered PDF can always be traced to the definition that produced it.

Every edit screen in the portal has a **History** button listing the versions
a definition was saved at, newest first, with who saved each, and a **Restore**
on each earlier one. A restore saves those bytes again with `If-Match`, so it
is validated, checked against what reads it and refused if somebody saved in
between, as any save is, and the version it replaces stays in the list. Saving
bytes the history already holds moves that version to the top rather than
adding a copy, since a version is its content. The same list is
`GET /v1/definitions/{kind}/{name}/versions`, and one version's bytes are
`GET /v1/definitions/{kind}/{name}/versions/{version}`, for editors and
administrators. A definition read from a directory and never saved through the
server has no history here; its history is the directory's.

There is no git sync, because none is needed. A deployment over a directory
(`CRONOS_DEFINITIONS`) reads its definitions from files and writes every publish
back into the same directory as YAML, so that directory can be a git checkout
and a save from the portal is a change somebody commits and reviews. To publish
on merge, have the pipeline POST each changed file to the management API:

```bash
for f in $(git diff --name-only --diff-filter=AM HEAD~1 -- definitions/); do
  curl --fail-with-body -X POST "$CRONOS/v1/definitions" \
    -H "Authorization: Bearer $CRONOS_ADMIN_KEY" --data-binary @"$f"
done
```

That is the same validated publish the portal makes, and a definition that does
not compile fails the pipeline with the reason. Order matters within one merge: a
report naming a dataset that is not published yet is refused, so publish data
sources, then datasets, then everything else. Without an `If-Match` it is
unconditional, which is right for a repository that is the source of truth; see
"Editing the same thing twice" in [deploying.md](deploying.md).

## Not in v1

Deliberately excluded, to keep the first release finishable: cross-dataset
joins in a report, a drag-and-drop pixel designer, write-back, and
natural-language query. The format leaves room for each — the dataset layer is
the seam they will attach to. Thresholds arrived after v1, as a schedule's
`when` (above). Asking for a chart in words has since arrived in the builder:
it writes an ordinary block of this format (see docs/explaining.md).
