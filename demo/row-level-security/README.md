# Row-level security sample

One dashboard, seven people, and each of them reads a different part of the same
company — by location, by organization, by department, or by their place in the
org chart and everyone under it. The rules live in an ordinary table in your
own database, so the same sample runs on SQLite, Postgres, MySQL, SQL Server,
ClickHouse and DuckDB, and the same report shows the same answer in the portal,
in a web page, and in an Android or iOS app.

```bash
make rls-sample        # or scripts/rls-sample.sh
```

That starts cronosd over the sample on SQLite, adds the people below, and opens
the portal on http://localhost:5173. Sign in as anybody in the table with the
password `rls-sample-password`, open **Who sees what** in the **Row-level
security** folder, then sign out and in as somebody else and open it again.

| Sign in as | Their rules | People | Claims |
| :--- | :--- | ---: | ---: |
| `admin@rls.example` | Administrator, exempt from row scope | 81 | 570 |
| `ana@rls.example` | Jakarta · Retail · Sales: one location, one organization, one department | 6 | 45 |
| `budi@rls.example` | All of Retail, in every location | 40 | 280 |
| `citra@rls.example` | Everything in Surabaya, whichever organization | 26 | 185 |
| `dewi@rls.example` | Her position (Retail manager, Jakarta) and everyone under it | 13 | 93 |
| `eko@rls.example` | Fleet everywhere, *and* his own warehouse team in Singapore | 24 | 177 |
| `fajar@rls.example` | No rules at all | 0 | 0 |
| `gita@rls.example` | The chief executive's position, so everyone | 81 | 570 |

`scripts/rls-sample.sh --check` asks the server what each of them reads — in the
portal and through an embed token — and fails if any figure is off.
`scripts/live-rls.sh` does that on every database the sample supports.

## How it works

Three pieces, and only the first is cronos.

**1. Each person carries one scope value: who they are.** In the portal that is
a group's scope, `{"viewer": "dewi"}`, set by an administrator (Settings →
People → Groups, or `POST /v1/groups`). In an embedded report it is a claim in
the token the host application's backend signs: `scope: {viewer: "dewi"}`.
Either way the browser cannot change it.

**2. What that person may read is rows in `rls_access_rules`.**

| viewer | rule_type | location_id | org_id | department_id | position_id |
| :--- | :--- | :--- | :--- | :--- | :--- |
| ana | unit | JKT | RET | SALES | |
| budi | unit | * | RET | * | |
| citra | unit | SBY | * | * | |
| dewi | team | | | | P-RET-JKT |
| eko | unit | * | * | FLEET | |
| eko | team | | | | P-LOG-SGP-WH |
| gita | team | | | | P-CEO |

A `unit` rule names a location, an organization and a department, where `*`
means any — so "per location, per organization, per department" and "the whole
organization" are the same kind of row. A `team` rule names a position: the
person reads that seat and every seat under it. A person's rules add up. A
person with none — Fajar — reads nothing.

**3. The datasets' `rowLevelSecurity` joins the two.**

```yaml
rowLevelSecurity:
  - predicate: |
      cronos_rows.employee_id IN (
        SELECT e.id
        FROM rls_employees e, rls_access_rules r
        WHERE r.viewer = {{ .scope.viewer }}
          AND r.rule_type = 'unit'
          AND (r.location_id   = '*' OR r.location_id   = e.location_id)
          AND (r.org_id        = '*' OR r.org_id        = e.org_id)
          AND (r.department_id = '*' OR r.department_id = e.department_id)
      )
      OR cronos_rows.employee_id IN (
        SELECT e.id
        FROM rls_employees e, rls_position_tree t, rls_access_rules r
        WHERE r.viewer = {{ .scope.viewer }}
          AND r.rule_type = 'team'
          AND t.ancestor_id = r.position_id
          AND e.position_id = t.descendant_id
      )
```

`{{ .scope.viewer }}` is bound as a parameter, never pasted into the SQL. cronos
wraps every query the report runs — every tile, chart, table, export and PDF —
in this predicate, and a filter the reader picks can only narrow it: Ana asking
for Surabaya gets nothing. If the scope has no `viewer` at all, cronos replaces
the predicate with a condition that is always false before it runs, so a token
somebody forgot to fill in reads nothing rather than everything.

The hierarchy is `rls_position_tree`, a closure table: every position paired
with each position above it, and with itself. "Everyone under P" is then one
join, with no recursive query — which ClickHouse does not have and older MySQL
did not either. If your HR system already knows the org chart, it can export
that table nightly; the generator in `gen/` shows how to build it from a
parent column.

**Changing who sees what is an UPDATE, not a deploy.** Promote somebody, move
them to another department or give them a second region by changing rows in
`rls_access_rules`. The report and the datasets do not change, and the next
request reads the new rules.

## The same report on the web and on Android

Nothing here is specific to the portal. A host application's backend signs an
embed token naming the person and the report, with the embed key — see
[`integrations/token.ts`](../../integrations/token.ts) — and the screen shows it:

```bash
./bin/cronos-token -org sample -project rls -subject dewi -scope viewer=dewi -report rls-who-sees-what
```

- **A web page** puts `<cronos-report endpoint=… token=… report="rls-who-sees-what">`
  on the page (see the main README's *Embedding a report*).
- **An Android or iOS app** opens `/v1/embed/frame` in a WebView and hands it
  the token through the bridge — see [`packages/flutter`](../../packages/flutter/README.md).

The screen can be anything; the rows are decided on the server, from the token,
by the same predicate. A phone and a laptop signed in as Dewi read the same 13
people.

## Installing it into your own database

The seed is generated once per database, because they spell column types
differently:

| Database | File | Load it with |
| :--- | :--- | :--- |
| SQLite | `seed/sqlite.sql` | `sqlite3 rls.db < seed/sqlite.sql` |
| Postgres | `seed/postgres.sql` | `psql "$DSN" -v ON_ERROR_STOP=1 -f seed/postgres.sql` |
| MySQL 8, MariaDB | `seed/mysql.sql` | `mysql -h HOST -u USER -p DATABASE < seed/mysql.sql` |
| SQL Server 2016+ | `seed/sqlserver.sql` | `sqlcmd -S HOST -U USER -d DATABASE -b -i seed/sqlserver.sql` |
| ClickHouse | `seed/clickhouse.sql` | `clickhouse-client -d DATABASE --multiquery < seed/clickhouse.sql` |
| DuckDB | `seed/duckdb.sql` | `duckdb rls.duckdb < seed/duckdb.sql` |

Each drops and recreates its eight `rls_*` tables, so it can be run again. Then
point the sample at it:

```bash
RLS_DRIVER=postgres RLS_DSN='postgres://user:pass@host:5432/db?sslmode=disable' scripts/rls-sample.sh
RLS_DRIVER=mysql    RLS_DSN='user:pass@tcp(host:3306)/db?parseTime=true'        scripts/rls-sample.sh
RLS_DRIVER=sqlserver RLS_DSN='sqlserver://user:pass@host:1433?database=db'      scripts/rls-sample.sh
RLS_DRIVER=clickhouse RLS_DSN='clickhouse://user:pass@host:9000/db'             scripts/rls-sample.sh
RLS_DRIVER=duckdb scripts/rls-sample.sh     # seeds a file of its own, built with -tags duckdb
```

Everything the rules do — joins, `IN`, `OR`, comparing strings — works the same
in all six, which is the point: no stored procedure, no recursive query, and no
vendor's own row-security feature to configure per database.

To change the data, edit `gen/` and run `go run ./demo/row-level-security/gen`;
the six files are written from one definition.

## What is in here

| File | What it is |
| :--- | :--- |
| `definitions/rls.yaml` | The datasource: in-memory SQLite by default |
| `definitions/rls-employees.yaml` | Everyone at the company, row-scoped |
| `definitions/rls-expense-claims.yaml` | Their expense claims, row-scoped by who filed them |
| `definitions/rls-my-access.yaml` | The reader's own rules, so the dashboard can say why |
| `definitions/rls-who-sees-what.yaml` | The dashboard, on screen and as a PDF |
| `definitions/rls-claim-list.yaml` | Every claim, line by line, to export or print |
| `seed/*.sql` | The data, once per database |
| `gen/` | What writes the seed |
