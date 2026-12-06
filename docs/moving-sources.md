# Moving reports to another source

A project's reports can move from one database to another of a different
vendor in place: from Postgres to ClickHouse, from SQL Server to Postgres, from
MySQL to SQL Server, and so on. No new report is made. Every dataset that reads
the old source is rewritten to read the new one, and the reports keep their
names, links, schedules, shares and embeds, because they name datasets and not
sources.

In the portal it is **Data › a source's ⋯ › Move its reports to another
source…**, for project administrators. The same steps are `POST
/v1/moves/{step}` for a script.

## The steps

Nothing a reader sees changes until the last step, and that one can be undone.

| Step | What happens | Changes |
|---|---|---|
| **Plan** | Translates each dataset's SQL, and its row-level security, into the new database's dialect. Lists the tables those queries read, measures them in the old database, and proposes how the new one should keep them. | Nothing |
| **Copy** | Creates one table as planned and streams its rows across. Copying again writes into the table that is there, updating rows by their key, so a second copy catches up rather than duplicating. | The new database |
| **Compare** | Renders each report on both sources and compares it block by block, numbers to nine significant digits. | Nothing |
| **Move** | Renders every affected report on the new source first, and stops if any fails. Then it publishes each dataset, checked against the version that was planned. If one fails, the ones already done are put back. | The datasets |
| **Undo** | Publishes the versions the move replaced, byte for byte. A dataset somebody has edited since is left alone. Copied tables stay where they are; dropping data is for a person to decide. | The datasets |

The dataset files keep their comments and layout. A move changes only the
source reference, the query and the row-level security predicates.

## What the translation does for you

Each dataset's review shows its SQL now and after, side by side, with what was
changed and anything it could not do. Things it changes for you:

- Functions and casts: `date_trunc('month', x)` becomes `toStartOfMonth(x)` on
  ClickHouse, `DATEFROMPARTS(...)` on SQL Server, and so on. `x::date` becomes
  `CAST(x AS ...)`.
- Quoting, `LIMIT` and `TOP`, `ILIKE` where the target has no such operator,
  string concatenation, and booleans.
- The default schema: `public.orders`, `dbo.orders` or `main.orders` becomes
  `orders`. Any other schema is kept and created in the target.
- `FINAL` after every ClickHouse table whose rows change (see below), so a
  report never counts an old copy of a row.

A line the translator cannot carry is a note against that line, and the dataset
shows **Check notes** rather than **Translated**. A dataset that cannot move at
all, for example one that reads two sources, shows **Stays here** with the
reason, and the move goes ahead without it.

## How each database keeps a copied table

The plan proposes a key, indexes and, for large tables, partitions. It bases
them on what the reports' queries do with each column: what they filter on,
join on, group by and read by date range. It also uses what the data says:
row counts, distinct values, and the first and last date. Every index carries
its reason, shown on hover in the portal.

The one decision worth your attention is whether a table's **rows get
updated** after they are written. The plan guesses it from a primary key plus a
column named like `updated_at`, `modified_at` or `version`, and the portal shows
it as a checkbox. On ClickHouse it decides the engine:

| Rows get updated | Only appended |
|---|---|
| `ReplacingMergeTree(updated_at)` ordered by the key, and every dataset reads the table with `FINAL` | `MergeTree` ordered by the filter columns with fewest distinct values first, then the date, then the key |

On the row stores a table with a key is always copied with an upsert
(`ON CONFLICT` in Postgres and SQLite, `ON DUPLICATE KEY` in MySQL, `MERGE` in
SQL Server), so copying again replaces each row with its current version in the
source. A table with no key is appended to.

Then for each target:

- **Postgres:** one composite index on the filter columns, equality columns
  first and the date last, so one index serves both; an index for each join
  column the key does not already lead with. From a million rows, a BRIN index
  on the date. From ten million, monthly range partitions on the date.
- **MySQL:** the same composite and join indexes, in InnoDB with `utf8mb4`.
  Long text columns are indexed by their first 191 characters.
- **SQL Server:** a clustered primary key, and the composite index with the
  measures the reports sum in `INCLUDE`, so it covers the query. From a million
  rows, a nonclustered columnstore index over the columns reports group and
  sum.
- **ClickHouse:** `LowCardinality` for text columns with few distinct values;
  a bloom-filter skipping index for each filter column outside the sort key;
  a minmax index on the date. From a million rows, monthly partitions.
- **SQLite:** the composite and join indexes. A table in a schema other than
  `main` cannot be copied, because SQLite's schemas are attached files.

DuckDB is the federation engine, not a database a source points at, so nothing
is copied into it, and a federated source is neither moved from nor moved to.

## Comparing

Compare draws every block of every report on both sources and says which match.
Two things it is deliberately strict or honest about:

- A table whose rows come back in a different order but are otherwise the same
  counts as matching, with a note.
- A table sorted on a column with ties can show different rows on its first
  page on each side, because neither database promises which tied rows come
  first. Compare says so rather than calling it a difference in the data. Sort
  such a table by one more column, its key for example, and it will match.

## Who can do it

Project administrators. Copying writes into a database with the source's own
credentials, so an editor can neither plan nor run a move; the API answers 403.

## Trying it

`scripts/live-move.sh` does the whole of it on a built `cronosd`, with a
Postgres 16 and a ClickHouse in containers: it plans, copies, changes a row in
Postgres and copies again, compares, moves, checks that ClickHouse served the
report, and undoes. Read it to see the request and answer of each step.

## The API

Every step is `POST /v1/moves/{step}` with a JSON body, and needs a project
administrator's token.

| Step | Body |
|---|---|
| `plan` | `{"from": "shop", "to": "lake"}` |
| `copy` | `{"from", "to", "table": "public.orders", "target": "orders", "tuning": {…from the plan, edited if you like…}}` |
| `compare` | `{"from", "to", "report": "sales", "final": ["orders"]}` |
| `apply` | `{"from", "to", "final": [...], "datasets": [{"dataset": "orders", "version": "sha256:…"}]}` |
| `undo` | `{"moved": [...the answer apply gave...]}` |

`final` lists the copied ClickHouse tables whose rows get updated: the tables
whose plan has a `tuning.version`. A refusal is 422, a version that has moved
since the plan is 409, and an error from either database is 502 with the
driver's own message.
