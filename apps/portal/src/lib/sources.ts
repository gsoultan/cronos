/**
 * The source kinds, and how much of a filter each can absorb.
 *
 * Pushdown is surfaced in the UI rather than hidden, because it is the
 * difference between a 200ms tile and a 40-second one — and the person
 * choosing the source is the only one who can still change the answer.
 * See AGENTS.md § Two planes.
 */

export type SourceKind =
  | 'postgres' | 'mysql' | 'sqlserver' | 'sqlite' | 'clickhouse' | 'bigquery' | 'snowflake'
  | 'objectstore' | 'api' | 'excel' | 'googlesheets' | 'synology'

/*
 * How a source is connected to, which decides what the form asks for.
 *
 * `dsn` is one field: the connection string, as written. It exists because
 * `sql` asks for a host, a port, a database and a user, and there are sources
 * that have none of those — SQLite is a path, and a driver this build has no
 * screen for is whatever its own documentation says. Asking for a port to
 * connect to a file is not a smaller mistake than asking for nothing.
 */
export type Shape = 'sql' | 'dsn' | 'object' | 'api' | 'file' | 'sheet' | 'synology'
export type Pushdown = 'full' | 'partial' | 'none' | 'declared'

export interface SourceSpec {
  id: SourceKind
  label: string
  hint: string
  icon: string
  shape: Shape
  connectHint: string
  /** What the connection string looks like, for a `dsn` source. */
  dsnPlaceholder?: string
  pushdown: Pushdown
  pushdownLabel: string
  pushdownHint: string
}

const FULL = {
  pushdown: 'full' as const,
  pushdownLabel: 'Filters run in the database',
  pushdownHint: 'Filters compile to SQL, so only matching rows ever leave the source.',
}

export const SOURCE_KINDS: SourceSpec[] = [
  {
    id: 'postgres', label: 'PostgreSQL', hint: 'Most common', icon: '🐘', shape: 'sql',
    connectHint: 'A read-only user is enough — cronos never writes to your database.',
    ...FULL,
  },
  {
    id: 'mysql', label: 'MySQL', hint: 'Or MariaDB', icon: '🐬', shape: 'sql',
    connectHint: 'A read-only user is enough — cronos never writes to your database.',
    ...FULL,
  },
  {
    id: 'sqlserver', label: 'SQL Server', hint: 'Or Azure SQL', icon: '🗃', shape: 'sql',
    connectHint: 'A read-only login is enough — cronos never writes to your database. '
      + 'Port 1433 unless somebody changed it.',
    ...FULL,
  },
  {
    id: 'sqlite', label: 'SQLite', hint: 'A file on disk', icon: '🪶', shape: 'dsn',
    connectHint: 'A path, or file:… — cronos opens it read-only. '
      + 'Fine for a small deployment and for the demo; a file cannot be read by '
      + 'two servers at once.',
    ...FULL,
  },
  {
    id: 'clickhouse', label: 'ClickHouse', hint: 'Large event tables', icon: '⚡', shape: 'sql',
    connectHint: 'The native protocol, port 9000 (9440 with secure=true). '
      + 'A read-only user is enough — cronos never writes to your database.',
    ...FULL,
  },
  {
    // A connection string rather than host and port: BigQuery has neither,
    // only a project, a dataset and a key.
    id: 'bigquery', label: 'BigQuery', hint: 'Warehouse', icon: '◈', shape: 'dsn',
    connectHint: 'bigquery://project/dataset, read as a service account: put its JSON key, '
      + 'base64-encoded, in a secret and add credentials=${secret:name|url}. Without one, cronos '
      + 'uses the credentials of the machine it runs on. Set maximumBytesBilled — BigQuery bills '
      + 'per byte read, and a query over the cap fails rather than costs.',
    dsnPlaceholder: 'bigquery://acme-prod/sales?location=EU&maximumBytesBilled=10000000000',
    pushdown: 'full',
    pushdownLabel: 'Filters run in the warehouse',
    pushdownHint: 'Set a cost cap on this source: an auto-refreshing dashboard on a large table can be expensive.',
  },
  {
    id: 'snowflake', label: 'Snowflake', hint: 'Warehouse', icon: '❄', shape: 'dsn',
    connectHint: 'user:password@account/database/schema?warehouse=…, as Snowflake’s Go driver '
      + 'reads it. A role that can only read is enough — cronos never writes. Pick a small '
      + 'warehouse with auto-suspend: every query wakes it.',
    dsnPlaceholder: 'report:${secret:sf_password}@acme-xy123/SALES/PUBLIC?warehouse=REPORTING',
    pushdown: 'full',
    pushdownLabel: 'Filters run in the warehouse',
    pushdownHint: 'Snowflake bills for the time a warehouse runs: a dashboard refreshing every '
      + 'minute keeps it awake.',
  },
  {
    // Not "Files on S3" any more. The driver reads Azure Blob, GCS and R2 as
    // well, and a name that says only S3 sends somebody with an Azure lake
    // looking for a kind that is not there.
    id: 'objectstore', label: 'Files in a bucket', hint: 'S3, Azure, GCS or R2',
    icon: '🗄', shape: 'object',
    connectHint: 'Every file under the prefix is read as one table. Parquet is much faster than CSV.',
    pushdown: 'partial',
    pushdownLabel: 'Some filters run at the source',
    pushdownHint: 'Parquet skips whole files and columns that cannot match. CSV has to be read in full.',
  },
  {
    id: 'googlesheets', label: 'Google Sheets', hint: 'A shared spreadsheet', icon: '▤', shape: 'sheet',
    connectHint: 'Every tab becomes a table — budget.orders, budget."Q1 Targets". cronos reads as a '
      + 'Google service account: share the spreadsheet with its address, as a viewer.',
    pushdown: 'none',
    pushdownLabel: 'Filters run on a copy',
    pushdownHint: 'The sheet is read whole and kept for five minutes, then read again when a '
      + 'report needs it. Fine for the thousands of rows a person maintains, not for millions.',
  },
  {
    id: 'synology', label: 'Synology Office', hint: 'A spreadsheet on your NAS', icon: '▥', shape: 'synology',
    connectHint: 'Every tab becomes a table, as with Google Sheets. cronos signs in to DSM as an '
      + 'account that can open the spreadsheet, and reads it through Synology Drive, or through '
      + 'Synology’s Spreadsheet API if you run it.',
    pushdown: 'none',
    pushdownLabel: 'Filters run on a copy',
    pushdownHint: 'The sheet is read whole and kept for five minutes, then read again when a '
      + 'report needs it. Fine for the thousands of rows a person maintains, not for millions.',
  },
  {
    id: 'api', label: 'REST API', hint: 'JSON endpoint', icon: '⇄', shape: 'api',
    connectHint: 'cronos calls the endpoint and turns its JSON into a table you can query with SQL.',
    pushdown: 'declared',
    pushdownLabel: 'Only declared filters reach the API',
    pushdownHint: 'An API cannot take a WHERE clause. Map filters to query parameters where you can; the rest are applied after fetching, under a row cap. Results are cached — per project and per customer.',
  },
  {
    id: 'excel', label: 'Excel', hint: 'Spreadsheet', icon: '▦', shape: 'file',
    connectHint: 'The first sheet is used unless you choose another. Header row is detected.',
    pushdown: 'none',
    pushdownLabel: 'Filters run after loading',
    pushdownHint: 'The whole sheet is read, then filtered. Fine for thousands of rows, not millions.',
  },
]

/**
 * What a source kind is called in a definition's `driver` field.
 *
 * Mostly the same word, and deliberately not always: the wire name for SQL
 * Server is `sqlserver`, which is what the driver registers as, while the label
 * people read is "SQL Server". `mssql` is accepted by the engine too, because
 * it is what half the world types.
 */
export function driverFor(kind: SourceKind): string {
  if (kind === 'googlesheets') return 'google-sheets'
  if (kind === 'synology') return 'synology-office'
  return kind
}

/** Which grains a kind can bucket a date by. */
export function grainsFor(kind: SourceKind): string[] {
  // SQL Server counts week boundaries from Sunday whatever the session says,
  // so the same report bucketed weekly would disagree with every other source.
  // The engine refuses it; saying so here means somebody finds out while
  // building the report rather than when it runs.
  if (kind === 'sqlserver') return ['day', 'month', 'quarter', 'year']
  return ['day', 'week', 'month', 'quarter', 'year']
}
