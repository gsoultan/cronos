import { expect, test } from 'bun:test'
import {
  blockInput, connectionFor, dataset, dataSource, passwordSecret, readDataset, readDataSource,
  askedTile, readReport, readSchedule, report, schedule, tileOf, withCarry, type SourceInput,
} from './definitions'
import { paperOf } from './paper'
import type { Field, Param } from './types'
import { relayer } from './maps'
import { fromYaml } from './yaml'

const fields: Field[] = [
  { name: 'id', type: 'string', role: 'dimension', hidden: true },
  { name: 'customer_id', type: 'string', role: 'dimension', hidden: true },
  { name: 'issued_at', type: 'date', role: 'dimension', label: 'Issued' },
  { name: 'total', type: 'decimal', role: 'measure', label: 'Amount' },
] as Field[]

test('a dataset carries its query as a block scalar', () => {
  const yaml = dataset({
    name: 'Invoices', slug: 'invoices', description: 'Issued invoices.',
    source: 'warehouse', fields,
    query: 'SELECT id, customer_id, issued_at, total\nFROM invoices',
  })

  expect(yaml).toContain('kind: Dataset')
  expect(yaml).toContain('name: invoices')
  expect(yaml).toContain('sources:\n    - ref: warehouse')
  expect(yaml).toContain('query: |\n    SELECT id, customer_id, issued_at, total\n    FROM invoices')
})

// A measure with no aggregate is refused on save, and every report using it
// would otherwise have to invent one.
test('a measure is given an aggregate', () => {
  const yaml = dataset({ name: 'x', slug: 'x', source: 'warehouse', fields, query: 'SELECT 1' })
  expect(yaml).toContain('aggregate: sum')
  // And a dimension is not.
  expect(yaml.match(/aggregate: sum/g)).toHaveLength(1)
})

// The difference between a dataset an end customer may read and one only the
// project may. It is a checkbox in the form and a predicate in the file.
test('row scope becomes a predicate', () => {
  const yaml = dataset({
    name: 'x', slug: 'x', source: 'warehouse', fields, query: 'SELECT 1',
    predicate: 'customer_id = {{ .scope.customer_id }}',
  })
  expect(yaml).toContain('rowLevelSecurity:')
  // Unquoted, the way every shipped example writes it: `{` is only special at
  // the start of a scalar, and this one begins with a column name.
  expect(yaml).toContain('predicate: customer_id = {{ .scope.customer_id }}')
})

test('a dataset with no scope has no predicate', () => {
  const yaml = dataset({ name: 'x', slug: 'x', source: 'warehouse', fields, query: 'SELECT 1' })
  expect(yaml).not.toContain('rowLevelSecurity')
})

// A definition is a file somebody commits. A secret in one is a secret in
// their git history for ever.
test('a datasource never carries the password', () => {
  const yaml = dataSource({
    name: 'Warehouse', slug: 'warehouse', kind: 'postgres',
    host: 'db.acme.example', port: 5432, database: 'analytics', user: 'reader',
  })
  expect(yaml).toContain('driver: postgres')
  expect(yaml).toContain('${secret:warehouse_password|url}')
  expect(yaml).not.toContain('password: ')
  expect(yaml).toContain('maxRows: 1000000')
})

/*
 * The name the file reads and the name the wizard stores the password under
 * are one function now. They were one line apart and never connected: the file
 * named `<slug>_password`, the form threw the password away, and every
 * database connected through the portal named a secret nothing held.
 */
test('a new source stores its password under the name its connection string reads', () => {
  const input = { name: 'Scratch', slug: 'scratch', kind: 'postgres', host: 'db', user: 'reader' }
  expect(passwordSecret(input)).toBe('scratch_password')
  expect(dataSource(input)).toContain('reader:${secret:scratch_password|url}@db')
})

/*
 * The password is stored as typed, and a connection string that reads it inside
 * a URL says so: `|url`, which the server encodes as it substitutes.
 *
 * It was stored percent-encoded by this form instead, which worked for a
 * password typed here and broke for the same secret replaced from Settings,
 * where the form could not know a URL would read it. A space came back from
 * the probe as "unexpected spaces found in password"; an @ would have ended the
 * userinfo early and connected somewhere else.
 */
test('a new source reads its password encoded for the URL it sits in', () => {
  const yaml = dataSource({ name: 'Scratch', slug: 'scratch', kind: 'postgres', host: 'db', port: 5432,
    database: 'x', user: 'reader' })
  expect(yaml).toContain('postgres://reader:${secret:scratch_password|url}@db:5432/x')
})

/*
 * Each driver's own grammar. This wrote one URL for all of them, and MySQL's
 * driver cannot parse a URL at all — it reads `user:password@tcp(host:port)/db`
 * — while SQL Server's takes a URL's path for the instance name, so the
 * database went where no database is read. A source of either kind connected
 * through the wizard never connected.
 */
test('a connection string is written in the form its driver reads', () => {
  const my = dataSource({ name: 'ERP', slug: 'erp', kind: 'mysql', host: 'db', port: 3306,
    database: 'erp', user: 'root' })
  // As written: this driver takes the password raw, so there is nothing to encode.
  expect(my).toContain('root:${secret:erp_password}@tcp(db:3306)/erp?parseTime=true')
  const ms = dataSource({ name: 'ERP', slug: 'erp', kind: 'sqlserver', host: 'db', port: 1433,
    database: 'erp', user: 'sa' })
  expect(ms).toContain('sqlserver://sa:${secret:erp_password|url}@db:1433?database=erp')
  // ClickHouse was written as driver: postgres with a clickhouse:// URL, which
  // no Postgres driver connects with.
  const ch = dataSource({ name: 'Events', slug: 'events', kind: 'clickhouse', host: 'ch', port: 9000,
    database: 'events', user: 'reader' })
  expect(ch).toContain('driver: clickhouse')
  expect(ch).toContain('clickhouse://reader:${secret:events_password|url}@ch:9000/events')
})

/* BigQuery was written as driver: postgres with a host and a port, which no
   BigQuery has; the server refused it. Both warehouses are a connection string,
   written as typed under their own driver, and reopen on their own card. */
test('a warehouse is written under its own driver and reopens as itself', () => {
  for (const [kind, dsn] of [
    ['bigquery', 'bigquery://acme-prod/sales?location=EU&credentials=${secret:bq_key|url}'],
    ['snowflake', 'report:${secret:sf_password}@acme-xy123/SALES/PUBLIC?warehouse=BI'],
  ] as const) {
    const yaml = dataSource({ name: 'Sales', slug: 'sales', kind, dsn })
    expect(yaml).toContain(`driver: ${kind}`)
    expect(yaml).toContain(dsn)
    expect(readDataSource(yaml).input.kind).toBe(kind)
    expect(readDataSource(yaml).input.dsn).toBe(dsn)
  }
})

test('each form reads back into its parts and writes back the same', () => {
  for (const [driver, dsn] of [
    ['mysql', 'root:${secret:erp_password}@tcp(db:3306)/erp?parseTime=true'],
    ['sqlserver', 'sqlserver://sa:${secret:erp_password|url}@db:1433?database=erp&encrypt=disable'],
    ['postgres', 'postgres://reader:${secret:wh|url}@db:5432/analytics?sslmode=require'],
    ['clickhouse', 'clickhouse://reader:${secret:wh|url}@db:9000/events'],
  ] as const) {
    const read = readDataSource([
      'apiVersion: cronos.dev/v1', 'kind: DataSource', 'metadata:', '  name: erp', 'spec:',
      `  driver: ${driver}`, `  dsn: "${dsn}"`,
    ].join('\n')).input
    expect(read.host).toBe('db')
    expect(read.passwordSecret).toBeDefined()
    expect(dataSource({ ...read, dsn: undefined })).toContain(dsn)
  }
})

/* A file somebody wrote by hand names its own secret. Rebuilding the string
   from its parts — a new host, say — must keep naming that one, or the edit
   quietly points the source at a secret nothing has stored. */
test('an edited source keeps reading the secret its file names', () => {
  const stored = readDataSource([
    'apiVersion: cronos.dev/v1', 'kind: DataSource', 'metadata:', '  name: warehouse', 'spec:',
    '  driver: postgres',
    '  dsn: "postgres://reader:${secret:warehouse-password}@db.internal:5432/analytics?sslmode=require"',
  ].join('\n'))
  expect(stored.input.passwordSecret).toBe('warehouse-password')
  expect(passwordSecret(stored.input)).toBe('warehouse-password')

  const moved = dataSource({ ...stored.input, dsn: undefined, host: 'db.new' })
  expect(moved).toContain('reader:${secret:warehouse-password}@db.new:5432/analytics')
})

/* No secret in the password's place — a literal, or nothing — is not a name to
   store under. The form then stores it under the source's own name and
   rebuilds the string to read that. */
test('a connection string with no reference names no password secret', () => {
  expect(passwordNamedBy('postgres://reader:hunter2@db/x')).toBeUndefined()
  expect(passwordNamedBy('postgres://reader@db/x')).toBeUndefined()
  expect(passwordNamedBy('file:cronos-demo?mode=memory&cache=shared')).toBeUndefined()
  expect(passwordNamedBy('postgres://reader:pre${secret:x}@db/x')).toBeUndefined()
})

/*
 * An edited host is written.
 *
 * The form seeds its connection-string field with the stored string for every
 * kind of source — the SQLite screen shows it — and chose `value.dsn || …`, so
 * for a database the stored string always won: a source moved to a new host
 * went on connecting to the old one, with nothing on screen to say so.
 */
const handWritten = () => readDataSource([
  'apiVersion: cronos.dev/v1', 'kind: DataSource', 'metadata:', '  name: warehouse', 'spec:',
  '  driver: postgres',
  '  dsn: "postgres://reader:${secret:warehouse-password}@db.internal:5432/analytics?sslmode=require"',
].join('\n')).input

const asLoaded = (input: SourceInput) => ({
  dsn: input.dsn ?? '', host: input.host ?? '', port: input.port ?? 5432,
  database: input.database ?? '', user: input.user ?? '', password: '',
})

test('an edited host is written, and the stored string’s options survive it', () => {
  const stored = handWritten()
  const form = { ...asLoaded(stored), host: 'db.new' }
  const chosen = connectionFor('sql', form, stored)
  expect(chosen).toBeUndefined()

  const yaml = dataSource({ ...stored, host: form.host, dsn: chosen })
  expect(yaml).toContain('reader:${secret:warehouse-password}@db.new:5432/analytics?sslmode=require')
})

test('an untouched connection keeps its string exactly as written', () => {
  const stored = handWritten()
  expect(connectionFor('sql', asLoaded(stored), stored)).toBe(stored.dsn)
  // A new password where the string already names a secret is stored under
  // that name, and changes nothing about the string.
  expect(connectionFor('sql', { ...asLoaded(stored), password: 'x' }, stored)).toBe(stored.dsn)
})

/* Where the string names no secret, a typed password has to be read from
   somewhere, so the string is rebuilt to name one. */
test('a literal password is replaced by a reference when a new one is typed', () => {
  const stored = readDataSource([
    'apiVersion: cronos.dev/v1', 'kind: DataSource', 'metadata:', '  name: warehouse', 'spec:',
    '  driver: postgres', '  dsn: "postgres://reader:hunter2@db.internal:5432/analytics"',
  ].join('\n')).input
  expect(connectionFor('sql', asLoaded(stored), stored)).toBe(stored.dsn)
  expect(connectionFor('sql', { ...asLoaded(stored), password: 'x' }, stored)).toBeUndefined()
})

test('a connection string typed whole is written as typed, and a new source keeps nothing', () => {
  const typed = { ...asLoaded(handWritten()), dsn: 'file:/var/lib/cronos/warehouse.db' }
  expect(connectionFor('dsn', typed, handWritten())).toBe('file:/var/lib/cronos/warehouse.db')
  expect(connectionFor('sql', { ...typed, dsn: '' }, undefined)).toBeUndefined()
})

/** The password secret a stored source with this connection string reads. */
function passwordNamedBy(dsn: string): string | undefined {
  return readDataSource([
    'apiVersion: cronos.dev/v1', 'kind: DataSource', 'metadata:', '  name: w', 'spec:',
    '  driver: postgres', `  dsn: "${dsn}"`,
  ].join('\n')).input.passwordSecret
}

test('an object store is addressed rather than connected to', () => {
  const yaml = dataSource({ name: 'Lake', slug: 'lake', kind: 'objectstore', uri: 's3://acme/events' })
  expect(yaml).toContain('driver: object-store')
  expect(yaml).toContain('uri: s3://acme/events')
  expect(yaml).toContain('format: parquet')
  expect(yaml).not.toContain('dsn:')
})

/* A private bucket needs a key, and the form had nowhere to put one — so the
   only way to define a readable lake was to write the YAML by hand, which is
   where somebody pastes the key instead of a reference to it. */
test('a lake carries how it is reached', () => {
  const yaml = dataSource({
    name: 'Lake', slug: 'lake', kind: 'objectstore', uri: 's3://acme/events',
    region: 'eu-central-1', storeEndpoint: 'http://minio.internal:9000',
    credentials: '${secret:lake_creds}',
  })
  expect(yaml).toContain('region: eu-central-1')
  expect(yaml).toContain('endpoint: http://minio.internal:9000')
  expect(yaml).toContain('credentials: ${secret:lake_creds}')
})

/* Blank is not the same as absent. A region written out empty is a key in the
   file that means nothing and reads as though it did. */
test('a public bucket writes no key it does not have', () => {
  const yaml = dataSource({ name: 'Open', slug: 'open', kind: 'objectstore', uri: 's3://open/data' })
  expect(yaml).not.toContain('region:')
  expect(yaml).not.toContain('endpoint:')
  expect(yaml).not.toContain('credentials:')
})

/* Unlike a password, which the server never returns. What the file holds is
   the reference, so reopening shows it and saving keeps it — blanking it on an
   edit would quietly drop the credential from a working source. */
test('a lake round trips how it is reached', () => {
  const input = {
    name: 'Lake', slug: 'lake', kind: 'objectstore', uri: 's3://acme/events',
    region: 'eu-central-1', storeEndpoint: 'http://minio.internal:9000',
    credentials: '${secret:lake_creds}',
  }
  const back = readDataSource(dataSource(input))
  expect(back.input).toMatchObject(input)
  expect(back.drops).toEqual([])
})

test('a report lays its blocks out under one interactive output', () => {
  const yaml = report({
    name: 'Billing', slug: 'billing', dataset: 'invoices', folder: 'Finance',
    blocks: [
      { kind: 'stat', title: 'Total billed', field: 'total', aggregate: 'sum' },
      { kind: 'chart', title: 'By month', field: 'total', groupBy: 'issued_at', grain: 'month' },
      { kind: 'table', title: 'Invoices', columns: ['issued_at', 'total'], pageSize: 50 },
    ],
  })

  expect(yaml).toContain('renderer: interactive')
  expect(yaml).toContain('label: Total billed')
  expect(yaml).toContain('value:\n            field: total\n            aggregate: sum')
  expect(yaml).toContain('chart: bar')
  expect(yaml).toContain('grain: month')
  expect(yaml).toContain('columns:\n            - issued_at\n            - total')
})

test('a schedule binds each row to a parameter', () => {
  const yaml = schedule({
    name: 'Monthly', slug: 'monthly-statements', report: 'statement', output: 'pdf',
    cron: '0 6 1 * *', timezone: 'Europe/Berlin',
    burstDataset: 'active-customers', recipientField: 'id',
    to: '{{ .row.email }}', subject: 'Your statement', retries: 3, alert: 'ops@acme.example',
  })

  expect(yaml).toContain('cron: "0 6 1 * *"')
  expect(yaml).toContain('over:\n      dataset: active-customers')
  expect(yaml).toContain('customer_id: "{{ .row.id }}"')
  expect(yaml).toContain('via: email')
  expect(yaml).toContain('retries: 3')
  expect(yaml).toContain('alert: ops@acme.example')
})

// A schedule that sends one document to one address is not a burst, and
// emitting an empty burst block would make it one over nothing.
test('a schedule with no burst has no burst block', () => {
  const yaml = schedule({
    name: 'Weekly', slug: 'weekly', report: 'summary', output: 'pdf',
    cron: '0 6 * * 1', timezone: 'UTC', to: 'ops@acme.example',
  })
  expect(yaml).not.toContain('burst:')
  expect(yaml).not.toContain('onFailure')
})

// The builder's palette lists things you can drop on a canvas; the format
// splits kind from chart type so a line chart is a new value rather than a new
// block kind. The same mismatch bit the embed component independently.
test("the builder's bar and line become charts", () => {
  const yaml = report({
    name: 'x', slug: 'x', dataset: 'invoices',
    blocks: [
      { kind: 'bar', title: 'Billed', field: 'total', groupBy: 'issued_at' },
      { kind: 'line', title: 'Trend', field: 'total', groupBy: 'issued_at' },
    ],
  })
  expect(yaml).toContain('kind: chart\n          title: Billed\n          chart: bar')
  expect(yaml).toContain('kind: chart\n          title: Trend\n          chart: line')
  expect(yaml).not.toContain('kind: bar')
  expect(yaml).not.toContain('kind: line')
})

/* Reading back. Each of these publishes what a form holds, reads the document
   the way the edit path does, and asserts nothing changed on the way through.
   That is the whole claim an edit path makes: opening a definition and saving
   it without touching anything leaves the definition alone. */

test('a datasource round trips', () => {
  const input = {
    name: 'Production warehouse', slug: 'warehouse', kind: 'postgres',
    host: 'db.internal', port: 5432, database: 'analytics', user: 'cronos',
  }
  const back = readDataSource(dataSource(input))
  expect(back.input).toMatchObject(input)
  expect(back.drops).toEqual([])
})

test('a dataset round trips, row scope included', () => {
  const input = {
    name: 'Invoices', slug: 'invoices', description: 'One row per invoice.',
    source: 'warehouse', query: 'SELECT id, total\nFROM invoices\n',
    fields: [
      { name: 'id', type: 'string', role: 'dimension', label: 'ID', hidden: false, format: 'preformatted' },
      { name: 'total', type: 'number', role: 'measure', label: '', hidden: false, format: 'currency', aggregate: 'sum' },
    ] as Field[],
    predicate: 'customer_id = {{ .scope.customer_id }}',
  }
  const back = readDataset(dataset(input))
  expect(back.input).toEqual(input)
  expect(back.drops).toEqual([])
})

/* Opening a dataset and saving it made every measure a sum and dropped its
   currency and places, because the reader skipped them and the writer put
   `sum` on every measure. An average rating came back a total. */
test('a dataset keeps how each measure folds and is written', () => {
  const text = `apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: tickets}
spec:
  sources: [{ref: warehouse}]
  query: SELECT rating, revenue FROM tickets
  fields:
    - {name: rating, type: decimal, role: measure, aggregate: avg, decimals: 1}
    - {name: revenue, type: decimal, role: measure, aggregate: sum, format: currency, currency: EUR}
`
  const back = readDataset(text)
  expect(back.drops).toEqual([])
  expect(back.input.fields[0]).toMatchObject({ aggregate: 'avg', decimals: 1 })
  expect(back.input.fields[1]).toMatchObject({ currency: 'EUR' })
})

test('a calculated field round trips, a number side as a number', () => {
  const input = {
    name: 'Takings', slug: 'takings', source: 'warehouse', query: 'SELECT revenue, orders FROM takings\n',
    fields: [
      { name: 'revenue', type: 'decimal', role: 'measure', label: '', hidden: false, format: 'preformatted', aggregate: 'sum' },
      { name: 'orders', type: 'number', role: 'measure', label: '', hidden: false, format: 'preformatted', aggregate: 'sum' },
      { name: 'per_order', type: 'decimal', role: 'measure', label: 'Per order', hidden: false, format: 'preformatted',
        aggregate: 'avg', formula: { left: 'revenue', op: 'divide', right: 'orders' } },
      { name: 'with_tax', type: 'decimal', role: 'measure', label: '', hidden: false, format: 'preformatted',
        aggregate: 'sum', formula: { left: 'revenue', op: 'multiply', right: '1.2' } },
    ] as Field[],
  }
  const text = dataset(input)
  expect(text).toContain('right: 1.2')
  expect(readDataset(text).input).toEqual(input)
})

test('a report round trips, and blocks come back as palette entries', () => {
  const input = {
    name: 'Monthly statement', slug: 'monthly-statement', folder: 'Finance',
    dataset: 'invoices',
    blocks: [
      { kind: 'stat', title: 'Billed', field: 'total', aggregate: 'sum' },
      { kind: 'line', title: 'Over time', field: 'total', aggregate: 'sum', groupBy: 'issued_at', grain: 'month', chart: 'line' },
      { kind: 'table', title: 'Detail', columns: ['id', 'total'], pageSize: 25 },
    ],
  }
  const back = readReport(report(input))
  expect(back.input.blocks.map((b) => b.kind)).toEqual(['stat', 'line', 'table'])
  expect(back.drops).toEqual([])
})

test('a pivot round trips, its axes where a heatmap keeps them', () => {
  const pivot = {
    kind: 'pivot', title: 'Billed by status and month', field: 'total', aggregate: 'avg',
    series: 'status', groupBy: 'issued_at', grain: 'month', filter: "currency = 'EUR'",
  }
  const text = report({ name: 'Crossed', slug: 'crossed', dataset: 'invoices', blocks: [pivot] })
  // The file the server reads: the measure is the block's value, the axes its pivot.
  expect(text).toContain('kind: pivot')
  expect(text).toContain('rows:\n')
  const back = readReport(text)
  expect(back.input.blocks[0]).toMatchObject(pivot)
  expect(back.drops).toEqual([])
})

test('a schedule round trips, burst binding included', () => {
  const input = {
    name: 'Monthly invoices', slug: 'monthly-invoices', report: 'statement',
    output: 'pdf', cron: '0 6 1 * *', timezone: 'Europe/London',
    burstDataset: 'customers', recipientField: 'customer_id', concurrency: 4,
    to: '{{ .row.email }}', subject: 'Your statement', channel: 'email',
    retries: 3, alert: 'ops@example.com',
  }
  const back = readSchedule(schedule(input))
  expect(back.input).toMatchObject(input)
  expect(back.drops).toEqual([])
})

// What /v1/ask answers with is a block in the report format's keys, and it
// lands on the canvas as the tile a stored block of the same shape would.
test('an asked-for block becomes a tile', () => {
  const chart = askedTile({
    kind: 'chart', title: 'Revenue by month', chart: 'line',
    x: { field: 'ordered_at', grain: 'month' }, y: { field: 'revenue' }, series: { field: 'region' },
  })
  expect(chart).toMatchObject({ kind: 'line', title: 'Revenue by month', field: 'revenue',
    groupBy: 'ordered_at', grain: 'month', series: 'region' })
  expect(askedTile({ kind: 'stat', label: 'Revenue', value: { field: 'revenue' } }))
    .toMatchObject({ kind: 'stat', title: 'Revenue', field: 'revenue' })
  expect(askedTile({ kind: 'table', title: 'Orders', columns: ['region', 'revenue'],
    sort: [{ field: 'revenue', dir: 'desc' }] }))
    .toMatchObject({ kind: 'table', columns: ['region', 'revenue'], sort: [{ field: 'revenue', dir: 'desc' }] })
})

// An alert keeps its stat and both lines of a band, and a schedule without
// one writes no `when` at all.
test('a schedule round trips its when', () => {
  const input = {
    name: 'Revenue alert', slug: 'revenue-alert', report: 'sales-performance',
    output: 'pdf', cron: '0 7 * * *', timezone: 'UTC', to: 'ops@example.com',
    whenStat: 'Revenue', whenBelow: 500000, whenAbove: 9000000,
  }
  const text = schedule(input)
  expect(text).toContain('when:\n')
  const back = readSchedule(text)
  expect(back.input).toMatchObject(input)
  expect(back.drops).toEqual([])
  expect(schedule({ ...input, whenStat: undefined })).not.toContain('when:')
})

/* The shared filter survives: it is a spec key the form never writes, so a
   save folds it back untouched. The second output profile survives too: it is
   matched by name, so the PDF pack is written back whole beside the screen the
   builder drew. It used to be named as a drop, and saving deleted it. */
test('a save keeps the profiles the builder does not draw', () => {
  const stored = [
    'apiVersion: cronos.dev/v1',
    'kind: Report',
    'metadata:',
    '  name: statement',
    'spec:',
    '  dataset: invoices',
    '  filters:',
    '    - name: region',
    '      type: enum',
    '  outputs:',
    '    - name: interactive',
    '      renderer: interactive',
    '      layout:',
    '        - kind: table',
    '          columns: [id]',
    '    - name: pdf',
    '      renderer: paginated',
    '      layout: []',
    '',
  ].join('\n')

  const back = readReport(stored)
  expect(back.input.dataset).toBe('invoices')
  expect(back.drops).toEqual([])
  expect(back.input.outputs).toEqual(['interactive', 'pdf'])
  const saved = withCarry(report(back.input), back)
  expect(saved).toContain('name: region')
  expect(saved).toContain('renderer: paginated')
})

const PACKED = [
  'apiVersion: cronos.dev/v1',
  'kind: Report',
  'metadata:',
  '  name: pack',
  'spec:',
  '  dataset: invoices',
  '  outputs:',
  '    - name: pdf',
  '      renderer: paginated',
  '      page: {size: a4, orientation: landscape}',
  '      layout:',
  '        - kind: stat',
  '          value: {field: total, aggregate: sum}',
  '    - name: interactive',
  '      renderer: interactive',
  '      layout:',
  '        - kind: chart',
  '          chart: bullet',
  '          x: {field: rep}',
  '          y: {field: sold, aggregate: sum}',
  '          target: {field: quota, aggregate: sum}',
  '          bands: [0.8, 1.0]',
  '    - name: xlsx',
  '      renderer: spreadsheet',
  '      sheets:',
  '        - name: Orders',
  '          columns: [id, total]',
  '',
].join('\n')

/* The demo's sales report opened in the editor warned that saving would drop
   its PDF pack, its workbook and a bullet chart's top band. Root cause: the
   writer emitted only the drawn profile, and `1.0` read back as `1` compared
   as a change. */
test('every profile comes back in its place, and the band is the same band', () => {
  const back = readReport(PACKED)
  expect(back.drops).toEqual([])
  const saved = fromYaml(withCarry(report(back.input), back)) as Record<string, any>
  expect(saved.spec.outputs.map((o: any) => o.name)).toEqual(['pdf', 'interactive', 'xlsx'])
  expect(saved.spec.outputs[0].page).toEqual({ size: 'a4', orientation: 'landscape' })
  expect(saved.spec.outputs[2].sheets[0].columns).toEqual(['id', 'total'])
  // A number, not the text "1.0", which the server refuses as a band.
  expect(saved.spec.outputs[1].layout[0].bands).toEqual([0.8, 1])
})

test('unticking a medium removes its profile, never the drawn one', () => {
  const back = readReport(PACKED)
  const saved = fromYaml(report({ ...back.input, outputs: ['pdf'] })) as Record<string, any>
  expect(saved.spec.outputs.map((o: any) => o.name)).toEqual(['pdf', 'interactive'])
})

test('ticking PDF and Excel on a new report writes both', () => {
  const input = {
    name: 'Billing', slug: 'billing', dataset: 'invoices',
    blocks: [{ kind: 'stat', title: 'Billed', field: 'total', aggregate: 'sum' }],
    outputs: ['interactive', 'pdf', 'xlsx'], sheetColumns: ['id', 'total'],
  }
  const saved = fromYaml(report(input)) as Record<string, any>
  const [screen, paper, book] = saved.spec.outputs
  expect([screen.renderer, paper.renderer, book.renderer]).toEqual(['interactive', 'paginated', 'spreadsheet'])
  expect(paper.layout).toEqual(screen.layout)
  expect(book.sheets[0].columns).toEqual(['id', 'total'])
  expect(readReport(report(input)).input.outputs).toEqual(['interactive', 'pdf', 'xlsx'])
})

test('a workbook with nothing to list is not written', () => {
  const saved = fromYaml(report({
    name: 'B', slug: 'b', dataset: 'invoices', blocks: [], outputs: ['interactive', 'xlsx'],
  })) as Record<string, any>
  expect(saved.spec.outputs.map((o: any) => o.renderer)).toEqual(['interactive'])
})

/* The last two things a stored report could hold that the builder could not
   show. Both live inside outputs[].layout[], which the builder rewrites
   wholesale — so carry-over cannot reach them and they had to be read back. */

test('a block filter and a sort survive the round trip', () => {
  const input = {
    name: 'Billing', slug: 'billing', dataset: 'invoices',
    blocks: [
      { kind: 'stat', title: 'Outstanding', field: 'total', aggregate: 'sum',
        filter: "status = 'overdue'" },
      { kind: 'table', title: 'Detail', columns: ['id', 'total'],
        sort: [{ field: 'issued_at', dir: 'desc' }, { field: 'total' }] },
    ],
  }
  const back = readReport(report(input))

  expect(back.input.blocks[0]?.filter).toBe("status = 'overdue'")
  expect(back.input.blocks[1]?.sort).toEqual([
    { field: 'issued_at', dir: 'desc' },
    // Ascending is the absence of a direction, in the file and back.
    { field: 'total', dir: undefined },
  ])
  expect(back.drops).toEqual([])
})

test('a block with neither writes neither', () => {
  const emitted = report({
    name: 'Plain', slug: 'plain', dataset: 'invoices',
    blocks: [{ kind: 'stat', title: 'Billed', field: 'total' }],
  })
  expect(emitted).not.toContain('filter')
  expect(emitted).not.toContain('sort')
})

/* Parameters were carried through an edit before they were modelled, so a
   parameterised dataset survived being opened and saved — and could only be
   created by editing the file, which made the portal a second-class way to
   author exactly the datasets that need the most care. */

test('parameters round trip, including what only an enum may have', () => {
  const input = {
    name: 'Invoices', slug: 'invoices', source: 'warehouse',
    query: 'SELECT id FROM invoices WHERE status = {{ .params.status }}\n',
    fields: [{ name: 'id', type: 'string', role: 'dimension', label: '', hidden: false, format: 'preformatted' }] as Field[],
    params: [
      { name: 'from', type: 'date', label: 'From', required: true, multiple: false, values: [], default: '2020-01-01' },
      { name: 'status', type: 'enum', label: 'Status', required: false, multiple: true,
        values: ['paid', 'overdue'], default: undefined },
    ] as Param[],
  }

  const back = readDataset(dataset(input))
  expect(back.input.params).toEqual(input.params)
  expect(back.drops).toEqual([])
})

// Values on anything but an enum is a constraint the engine does not apply,
// which reads as one that does.
test('permitted values are written only for an enum', () => {
  const emitted = dataset({
    name: 'X', slug: 'x', source: 'warehouse', query: 'SELECT 1\n', fields: [],
    params: [{ name: 'note', type: 'string', values: ['a', 'b'] }],
  })
  expect(emitted).not.toContain('values')
})

// A dataset with no parameters writes none, rather than an empty list that
// reads as a decision somebody made.
test('a dataset with no parameters says nothing about them', () => {
  const emitted = dataset({
    name: 'X', slug: 'x', source: 'warehouse', query: 'SELECT 1\n', fields: [], params: [],
  })
  expect(emitted).not.toContain('params')
})

/*
 * The chart types past bar and line.
 *
 * The round trip is the part that breaks silently: a block written correctly
 * and read back as something else looks like the author changed it, and the
 * builder is where they will next hit save.
 */
test('a stacked chart carries its series and its stacking', () => {
  const yaml = report({
    name: 'R', slug: 'r', dataset: 'invoices',
    blocks: [{
      kind: 'bar', title: 'By month', field: 'total', aggregate: 'sum',
      groupBy: 'issued_at', grain: 'month', series: 'status', stacked: true,
    }],
  })
  expect(yaml).toContain('series:\n            field: status')
  expect(yaml).toContain('stacked: true')

  const loaded = readReport(yaml)
  // Nothing written was left unread: a drop here is a field the builder would
  // silently delete the next time somebody saved.
  expect(loaded.drops).toEqual([])
  const back = loaded.input.blocks[0]
  expect(back?.kind).toBe('bar')
  expect(back?.series).toBe('status')
  expect(back?.stacked).toBe(true)
})

test('a plot writes its horizontal measure as xValue, not as x', () => {
  // x is a dimension everywhere else in the format — what each dot *is*. One
  // field cannot be both that and a number, and letting it try is how a date
  // grain ends up on a measure.
  const yaml = report({
    name: 'R', slug: 'r', dataset: 'invoices',
    blocks: [{
      kind: 'bubble', title: 'Paid against billed', groupBy: 'customer_name',
      xField: 'paid', field: 'total', sizeField: 'count', aggregate: 'sum',
      // A grain the builder left behind from another kind must not survive.
      grain: 'month',
    }],
  })
  expect(yaml).toContain('chart: bubble')
  expect(yaml).toContain('xValue:\n            field: paid')
  expect(yaml).not.toContain('grain: month')

  const loaded = readReport(yaml)
  expect(loaded.drops).toEqual([])
  const back = loaded.input.blocks[0]
  expect(back?.kind).toBe('bubble')
  expect(back?.xField).toBe('paid')
  expect(back?.sizeField).toBe('count')
})

test('a map carries its layers and geography', () => {
  const yaml = report({
    name: 'R', slug: 'r', dataset: 'depots',
    blocks: [{
      kind: 'map', title: 'Depots', groupBy: 'region', field: 'parcels', aggregate: 'sum',
      map: { layers: ['polygon', 'scatter'], geometry: 'shape', lat: 'lat', lon: 'lon' },
    }],
  })
  expect(yaml).toContain('chart: map')
  expect(yaml).toContain('geometry: shape')

  const loaded = readReport(yaml)
  expect(loaded.drops).toEqual([])
  const back = loaded.input.blocks[0]
  expect(back?.kind).toBe('map')
  expect(back?.map?.layers).toEqual(['polygon', 'scatter'])
  expect(back?.map?.lat).toBe('lat')
})

test('a basemap is written only with the credit line that has to go with it', () => {
  // The server refuses a tile template with no attribution, because every tile
  // source requires one be displayed. Emitting half of it here would turn that
  // into a save that fails with nothing on screen having asked for it.
  const withCredit = report({
    name: 'R', slug: 'r', dataset: 'depots',
    blocks: [{
      kind: 'map', title: 'Depots', groupBy: 'region', field: 'parcels',
      map: {
        layers: ['scatter'], lat: 'lat', lon: 'lon',
        basemap: 'https://tile.example.org/{z}/{x}/{y}.png',
        attribution: '© OpenStreetMap contributors',
      },
    }],
  })
  expect(withCredit).toContain('url: https://tile.example.org/{z}/{x}/{y}.png')
  expect(withCredit).toContain('attribution: © OpenStreetMap contributors')

  const none = report({
    name: 'R', slug: 'r', dataset: 'depots',
    blocks: [{
      kind: 'map', title: 'Depots', groupBy: 'region', field: 'parcels',
      map: { layers: ['scatter'], lat: 'lat', lon: 'lon' },
    }],
  })
  expect(none).not.toContain('basemap')
})

test('a map block is the only kind that writes a map', () => {
  const yaml = report({
    name: 'R', slug: 'r', dataset: 'invoices',
    blocks: [{
      kind: 'bar', title: 'Billed', field: 'total', groupBy: 'status',
      // Left over from a block that was a map a moment ago. The union is flat,
      // so only the kind decides which fields are written.
      map: { layers: ['scatter'], lat: 'lat', lon: 'lon' },
    }],
  })
  expect(yaml).not.toContain('lat')
})

/*
 * What a map holds that the builder has no control for.
 *
 * A map sits inside outputs[].layout[], which the builder rewrites wholesale,
 * so carry-over cannot reach it: a key the reader skips is a key the next save
 * deletes. `region` and `simplify` went that way for as long as the builder
 * could open a map, and a basemap's key would have moved the report onto the
 * deployment's account without anybody choosing to.
 */

/** A stored report holding one map, whose `map:` is the lines given. */
function storedMap(...lines: string[]): string {
  return [
    'apiVersion: cronos.dev/v1',
    'kind: Report',
    'metadata: {name: r, title: R}',
    'spec:',
    '  dataset: drops',
    '  outputs:',
    '    - name: interactive',
    '      renderer: interactive',
    '      layout:',
    '        - kind: chart',
    '          chart: map',
    '          title: Drops',
    '          x: {field: drop_id}',
    '          y: {field: parcels, aggregate: sum}',
    '          map:',
    ...lines.map((l) => `            ${l}`),
    '',
  ].join('\n')
}

test('a provider basemap keeps what the builder never shows', () => {
  const back = readReport(storedMap(
    'layers: [scatter]',
    'lat: lat',
    'lon: lon',
    'basemap:',
    '  provider: google',
    '  style: satellite',
    '  key: ${secret:google-maps-acme}',
    '  language: id',
    '  region: ID',
    '  maxZoom: 16',
  ))
  // Measured against what a save writes, so empty means every key survives.
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]?.map).toMatchObject({
    provider: 'google', style: 'satellite', key: '${secret:google-maps-acme}',
    language: 'id', basemapRegion: 'ID', maxZoom: 16,
  })

  const resaved = report(back.input)
  expect(resaved).toContain('key: ${secret:google-maps-acme}')
  expect(resaved).toContain('region: ID')
  expect(resaved).toContain('maxZoom: 16')
  // The provider's credit line is its terms' wording, and the server writes it.
  expect(resaved).not.toContain('url:')
  expect(resaved).not.toContain('attribution')
  expect(readReport(resaved).input.blocks).toEqual(back.input.blocks)
})

test('a Mapbox Studio style survives the round trip', () => {
  const back = readReport(storedMap(
    'lat: lat',
    'lon: lon',
    'basemap:',
    '  provider: mapbox',
    '  style: acme/cjx1abc2de3',
    '  key: ${secret:mapbox-acme}',
  ))
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]?.map?.style).toBe('acme/cjx1abc2de3')
  expect(report(back.input)).toContain('style: acme/cjx1abc2de3')
})

test('a label field, a simplification and a hexagon width survive the round trip', () => {
  const shapes = readReport(storedMap(
    'layers: [polygon]',
    'geometry: zone_shape',
    'region: zone_name',
    'simplify: 0.00001',
  ))
  expect(shapes.drops).toEqual([])
  expect(shapes.input.blocks[0]?.map).toMatchObject({ region: 'zone_name', simplify: 0.00001 })

  const countries = readReport(storedMap('countries: country'))
  expect(countries.drops).toEqual([])
  expect(countries.input.blocks[0]?.map?.countries).toBe('country')
  expect(report(countries.input)).toContain('countries: country')

  const hexes = readReport(storedMap('layers: [hexbin]', 'lat: lat', 'lon: lon', 'hexKm: 5'))
  expect(hexes.drops).toEqual([])
  expect(hexes.input.blocks[0]?.map?.hexKm).toBe(5)
  expect(report(hexes.input)).toContain('hexKm: 5')
})

// Negative keeps every vertex. It is not zero, and a writer that treated it as
// "not set" would put the default simplification back on somebody's coastline.
test('a simplification that keeps every vertex is written', () => {
  const yaml = report({
    name: 'R', slug: 'r', dataset: 'zones',
    blocks: [{
      kind: 'map', title: 'Zones', groupBy: 'zone', field: 'parcels',
      map: { layers: ['polygon'], geometry: 'shape', simplify: -1 },
    }],
  })
  expect(yaml).toContain('simplify: -1')
})

test('a custom tile basemap round trips as before', () => {
  const back = readReport(storedMap(
    'layers: [scatter]',
    'lat: lat',
    'lon: lon',
    'basemap:',
    '  url: https://tile.example.org/{z}/{x}/{y}.png',
    '  attribution: © Example contributors',
    '  maxZoom: 18',
  ))
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]?.map).toMatchObject({
    basemap: 'https://tile.example.org/{z}/{x}/{y}.png',
    attribution: '© Example contributors', maxZoom: 18,
  })
  expect(back.input.blocks[0]?.map?.provider).toBeUndefined()
  expect(report(back.input)).not.toContain('provider')
})

/* The server refuses a basemap that names a provider and a url, and a
   provider with somebody else's credit line. The inspector clears one form
   when the other is picked; this is what holds if something skips it. */
test('a basemap is written in one form, never both', () => {
  const yaml = report({
    name: 'R', slug: 'r', dataset: 'depots',
    blocks: [{
      kind: 'map', title: 'Depots', groupBy: 'region', field: 'parcels',
      map: {
        layers: ['scatter'], lat: 'lat', lon: 'lon', provider: 'mapbox', style: 'dark',
        basemap: 'https://tile.example.org/{z}/{x}/{y}.png', attribution: '© Example',
      },
    }],
  })
  expect(yaml).toContain('provider: mapbox')
  expect(yaml).not.toContain('url:')
  expect(yaml).not.toContain('attribution')

  // A url still being typed is no basemap yet.
  const typing = report({
    name: 'R', slug: 'r', dataset: 'depots',
    blocks: [{
      kind: 'map', title: 'Depots', groupBy: 'region', field: 'parcels',
      map: { layers: ['scatter'], lat: 'lat', lon: 'lon', basemap: '', attribution: '© Ex' },
    }],
  })
  expect(typing).not.toContain('basemap')
})

test('a map colours its points by the series it is given', () => {
  const yaml = report({
    name: 'R', slug: 'r', dataset: 'drops',
    blocks: [{
      kind: 'map', title: 'Drops by carrier', groupBy: 'drop_id', field: 'parcels',
      series: 'carrier',
      map: { layers: ['cluster', 'scatter'], lat: 'lat', lon: 'lon' },
    }],
  })
  expect(yaml).toContain('series:\n            field: carrier')

  const loaded = readReport(yaml)
  expect(loaded.drops).toEqual([])
  expect(loaded.input.blocks[0]?.series).toBe('carrier')
  expect(loaded.input.blocks[0]?.map?.layers).toEqual(['cluster', 'scatter'])
})

test('a combo writes its measures and how each is drawn', () => {
  const yaml = report({
    name: 'R', slug: 'r', dataset: 'invoices',
    blocks: [{
      kind: 'combo', title: 'Billed and margin', groupBy: 'issued_at', grain: 'month',
      metrics: [
        { field: 'total', aggregate: 'sum', label: 'Billed', draw: 'bar' },
        { field: 'margin', aggregate: 'avg', label: 'Margin', draw: 'line', secondary: true },
      ],
    }],
  })
  expect(yaml).toContain('chart: combo')
  expect(yaml).toContain('draw: line')
  // Per measure and never a flag on the chart — two scales on one plot is the
  // most-flagged mistake in charting, so it is reachable and never accidental.
  expect(yaml).toContain('axis: secondary')
  // Metrics replace y rather than joining it.
  expect(yaml).not.toContain('\n          y:')

  const loaded = readReport(yaml)
  expect(loaded.drops).toEqual([])
  const back = loaded.input.blocks[0]
  expect(back?.kind).toBe('combo')
  expect(back?.metrics?.[1]?.secondary).toBe(true)
  expect(back?.metrics?.[1]?.draw).toBe('line')
})

test('a funnel of columns has no x to bucket by', () => {
  // Its stages are the measures, in the order they are listed. The server
  // refuses an x here, so writing one would be a save that fails.
  const yaml = report({
    name: 'R', slug: 'r', dataset: 'invoices',
    blocks: [{
      kind: 'funnel', title: 'Conversion',
      // Left over from another kind the block used to be.
      groupBy: 'status',
      metrics: [
        { field: 'quoted', label: 'Quoted' },
        { field: 'total', label: 'Paid' },
      ],
    }],
  })
  expect(yaml).toContain('chart: funnel')
  expect(yaml).not.toContain('x:')

  const back = readReport(yaml).input.blocks[0]
  expect(back?.metrics?.map((m) => m.label)).toEqual(['Quoted', 'Paid'])
})

test('a block comes back off the canvas as it went on', () => {
  // A block is read from the file, becomes a tile while it is on the canvas,
  // and is written from the tile. The tile had nowhere to keep a grain, so
  // opening a report and saving it turned every chart of months into a chart
  // of dates — and `drops` could not say so, since it compares the file with
  // what was read from it, which still had the grain.
  const yaml = report({
    name: 'R', slug: 'r', dataset: 'invoices',
    blocks: [{ kind: 'line', title: 'Over time', groupBy: 'issued_at', grain: 'month', field: 'total', aggregate: 'sum' }],
  })
  expect(yaml).toContain('grain: month')

  const read = readReport(yaml).input
  const saved = report({ ...read, blocks: read.blocks.map((b) => blockInput({ ...tileOf(b), id: 't' })) })
  expect(saved).toBe(report(read))
  expect(saved).toContain('grain: month')
})

test('a funnel of rows keeps the measure its stages are sized by', () => {
  // The other shape a funnel comes in: a stage per value of a field. The
  // writer dropped y from every funnel, so this one was saved as a chart the
  // server refuses — and its preview was refused the same way.
  const yaml = report({
    name: 'R', slug: 'r', dataset: 'invoices',
    blocks: [{ kind: 'funnel', title: 'By status', groupBy: 'status', field: 'total', aggregate: 'sum' }],
  })
  expect(yaml).toContain('x:\n            field: status')
  expect(yaml).toContain('y:\n            field: total')
  expect(yaml).not.toContain('metrics:')

  const loaded = readReport(yaml)
  expect(loaded.drops).toEqual([])
  expect(loaded.input.blocks[0]?.groupBy).toBe('status')
  expect(loaded.input.blocks[0]?.field).toBe('total')
})

test('a gauge writes one kind of target, never both', () => {
  const fixed = report({
    name: 'R', slug: 'r', dataset: 'invoices',
    blocks: [{
      kind: 'gauge', title: 'Against plan', field: 'total', aggregate: 'sum',
      target: { value: 100000, label: 'Plan' },
    }],
  })
  expect(fixed).toContain('value: 100000')
  expect(fixed).not.toContain('target:\n            field')

  const measured = report({
    name: 'R', slug: 'r', dataset: 'invoices',
    blocks: [{
      kind: 'gauge', title: 'Against quota', field: 'total',
      target: { field: 'quota', aggregate: 'sum' },
    }],
  })
  expect(measured).toContain('field: quota')

  const back = readReport(fixed).input.blocks[0]
  expect(back?.target?.value).toBe(100000)
  expect(back?.target?.field).toBeUndefined()
})

test('metrics are written only by the kinds that read them', () => {
  const yaml = report({
    name: 'R', slug: 'r', dataset: 'invoices',
    blocks: [{
      kind: 'bar', title: 'Billed', field: 'total', groupBy: 'status',
      // Left behind by a block that was a combo a moment ago. The union is
      // flat, so only the kind decides what is written.
      metrics: [{ field: 'margin', draw: 'line' }],
      target: { value: 10 },
    }],
  })
  expect(yaml).not.toContain('metrics')
  expect(yaml).not.toContain('target')
})

/*
 * Report filters.
 *
 * These were neither written nor read for as long as the builder existed, and
 * `drops` did not cover them — so opening a report that had filters and saving
 * it deleted every one of them, silently, and they are the whole interactive
 * surface of the report.
 */
test('a report keeps its filters when it is opened and saved again', () => {
  const stored = `apiVersion: cronos.dev/v1
kind: Report
metadata: {name: r, title: R}
spec:
  dataset: invoices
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
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - kind: stat
          label: Billed
          value: {field: total, aggregate: sum}
`
  const back = readReport(stored)
  expect(back.drops).toEqual([])
  expect(back.input.filters?.map((f) => f.name)).toEqual(['period', 'status'])

  const resaved = report(back.input)
  expect(resaved).toContain('name: period')
  // The bind map is a field per dataset, because a report's blocks may read
  // different ones and guessing is how a filter applies to half a screen.
  expect(resaved).toContain('invoices: issued_at')
  expect(resaved).toContain('shipments: dispatched_at')
  expect(resaved).toContain('values:')
})

test('values are written only on the type that takes them', () => {
  // The server refuses a non-enum filter that lists values, so writing them
  // would be a save that fails for a reason the form never showed.
  const yaml = report({
    name: 'R', slug: 'r', dataset: 'invoices',
    filters: [{ name: 'period', type: 'date', values: ['left', 'over'], bind: { invoices: 'issued_at' } }],
    blocks: [{ kind: 'stat', title: 'Billed', field: 'total' }],
  })
  expect(yaml).toContain('name: period')
  expect(yaml).not.toContain('left')
})

test('a half-finished filter is written out, not quietly dropped', () => {
  // The server refuses a filter bound to nothing — it is a control that does
  // nothing, shown to somebody who will reasonably expect it to work — and it
  // says so in a sentence naming what is missing. Deleting the author's
  // half-finished filter on save and saying nothing is the alternative.
  const yaml = report({
    name: 'R', slug: 'r', dataset: 'invoices',
    filters: [{ name: 'half', type: 'string', bind: {} }],
    blocks: [{ kind: 'stat', title: 'Billed', field: 'total' }],
  })
  expect(yaml).toContain('name: half')
})

/*
 * What a map, a filter and the filter bar carry that the builder only keeps.
 *
 * A map's overlays sit inside outputs[].layout[], which the builder rewrites
 * wholesale, and a filter's control inside spec.filters[], which it rewrites
 * too: neither reaches carry-over, so a key not read here is deleted by the
 * next save.
 */
test('a map keeps the datasets drawn over it', () => {
  const back = readReport(storedMap(
    'layers: [heat]',
    'lat: lat',
    'lon: lon',
    'overlays:',
    '  - dataset: depots',
    '    title: Depots',
    '    x: {field: name}',
    '    y: {field: capacity, aggregate: sum}',
    '    map:',
    '      layers: [scatter]',
    '      lat: lat',
    '      lon: lon',
  ))
  expect(back.drops).toEqual([])
  const resaved = report(back.input)
  expect(resaved).toContain('overlays:')
  expect(resaved).toContain('dataset: depots')
  expect(readReport(resaved).input.blocks).toEqual(back.input.blocks)
})

test('a filter keeps the control its author chose', () => {
  const stored = `apiVersion: cronos.dev/v1
kind: Report
metadata: {name: r, title: R}
spec:
  dataset: drops
  filters:
    - name: depot
      type: enum
      values: [North, South]
      control: checkboxes
      bind: {drops: depot}
    - name: where
      type: area
      bind: {drops: "lat,lon"}
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - kind: stat
          label: Parcels
          value: {field: parcels, aggregate: sum}
`
  const back = readReport(stored)
  expect(back.drops).toEqual([])
  expect(back.input.filters?.[0]?.control).toBe('checkboxes')
  // An area narrows by a pair of fields, and the pair is what goes back.
  expect(back.input.filters?.[1]?.bind).toEqual({ drops: 'lat,lon' })
  const resaved = report(back.input)
  expect(resaved).toContain('control: checkboxes')
  expect(resaved).toContain('drops: lat,lon')
})

// How a map shades is read and written whole: a builder save that dropped a
// diverging ramp would repaint a map of changes in one hue, and nothing on
// screen would say the colours had stopped meaning what they did.
test('a map keeps how its shades are classed and coloured', () => {
  const back = readReport(storedMap(
    'layers: [polygon]',
    'geometry: shape',
    'classify: custom',
    'breaks: [90, 95, 98]',
    'ramp: diverging',
    'midpoint: 95',
  ))
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]?.map).toMatchObject({
    classify: 'custom', breaks: [90, 95, 98], ramp: 'diverging', midpoint: 95,
  })
  const resaved = report(back.input)
  expect(resaved).toContain('classify: custom')
  expect(resaved).toContain('ramp: diverging')
  expect(resaved).toContain('midpoint: 95')
  expect(readReport(resaved).input.blocks).toEqual(back.input.blocks)
})

// Moved off the layers that are shaded, how the shades were classed goes with
// them: the server refuses it on a map with nothing to shade.
test('a map with nothing shaded keeps no classes', () => {
  const moved = relayer({
    map: { layers: ['polygon'], geometry: 'shape', classify: 'jenks', ramp: 'diverging', midpoint: 5 },
  }, ['scatter'])
  expect(moved.map?.classify).toBeUndefined()
  expect(moved.map?.ramp).toBeUndefined()
  expect(moved.map?.midpoint).toBeUndefined()
})

// What a map adds to its marks is read and written whole, for the same reason
// its shades are: a save that dropped a radius would refuse to store, and one
// that dropped labels would quietly unname a map.
test('a map keeps its radius, its names and its moving flows', () => {
  const back = readReport(storedMap(
    'layers: [radius, scatter, flow]',
    'lat: lat',
    'lon: lon',
    'toLat: to_lat',
    'toLon: to_lon',
    'radiusKm: 25',
    'labels: true',
    'animate: true',
  ))
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]?.map).toMatchObject({ radiusKm: 25, labels: true, animate: true })
  expect(readReport(report(back.input)).input.blocks).toEqual(back.input.blocks)
})

// An h3 layer's cells round-trip whole: which column, and how fine.
test('a map keeps its H3 cells', () => {
  const back = readReport(storedMap('layers: [h3]', 'h3: cell', 'h3Resolution: 6'))
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]?.map).toMatchObject({ h3: 'cell', h3Resolution: 6 })
  expect(readReport(report(back.input)).input.blocks).toEqual(back.input.blocks)
})

// A map that plays through time keeps its date and its period, and one given
// a date and no period is written with the period the server needs.
test('a map keeps the periods it plays through', () => {
  const back = readReport(storedMap('layers: [bubble]', 'lat: lat', 'lon: lon', 'time: {field: issued_at, grain: week}'))
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]?.map).toMatchObject({ time: 'issued_at', timeGrain: 'week' })
  expect(readReport(report(back.input)).input.blocks).toEqual(back.input.blocks)

  const block = back.input.blocks[0]!
  const unset = { ...back.input, blocks: [{ ...block, map: { ...block.map, timeGrain: undefined } }] }
  expect(report(unset)).toContain('grain: month')
})

// A gauge is one number, and the canvas used to seed every block it added with
// a grouping — the gauge's hidden, and written: the server refused the report.
test('a gauge writes no grouping, even one left on it', () => {
  const yaml = report({
    name: 'R', slug: 'r', dataset: 'invoices',
    blocks: [{
      kind: 'gauge', title: 'Against plan', field: 'total', groupBy: 'customer_name',
      target: { value: 100000 },
    }],
  })
  expect(yaml).not.toContain('x:')
})

test('a column chart stacked to its whole round trips', () => {
  const yaml = report({
    name: 'R', slug: 'r', dataset: 'invoices',
    blocks: [
      { kind: 'column', title: 'Shares', field: 'total', groupBy: 'issued_at', series: 'status', stacked: 'percent' },
      { kind: 'column', title: 'Parts', field: 'total', groupBy: 'issued_at', series: 'status', stacked: true },
    ],
  })
  expect(yaml).toContain('chart: column')
  expect(yaml).toContain('stacked: percent')
  expect(yaml).toContain('stacked: true')
  const back = readReport(yaml).input.blocks
  expect(back.map((b) => [b.kind, b.stacked])).toEqual([['column', 'percent'], ['column', true]])
})

test('a bullet chart keeps its target and its bands', () => {
  const yaml = report({
    name: 'R', slug: 'r', dataset: 'invoices',
    blocks: [
      { kind: 'bullet', title: 'Against plan', field: 'total', groupBy: 'status',
        target: { value: 5000, label: 'Plan' }, bands: [0.5, 0.8] },
      { kind: 'bullet', title: 'Overall', field: 'total', target: { field: 'quota', aggregate: 'sum' } },
    ],
  })
  expect(yaml).toContain('chart: bullet')
  expect(yaml).toContain('value: 5000')
  const back = readReport(yaml).input.blocks
  expect(back[0]?.target?.value).toBe(5000)
  expect(back[0]?.bands).toEqual([0.5, 0.8])
  expect(back[0]?.groupBy).toBe('status')
  expect(back[1]?.target?.field).toBe('quota')
  // Opened and saved untouched, the file is the file.
  expect(report({ ...readReport(yaml).input, name: 'R', slug: 'r', dataset: 'invoices' })).toBe(yaml)
})

test('a radar round trips as a radar', () => {
  const yaml = report({
    name: 'R', slug: 'r', dataset: 'invoices',
    blocks: [{ kind: 'radar', title: 'Profile', field: 'total', groupBy: 'status', series: 'region' }],
  })
  const back = readReport(yaml).input.blocks[0]
  expect(back?.kind).toBe('radar')
  expect(back?.series).toBe('region')
})

test('a histogram bins its number and counts, and round trips', () => {
  const yaml = report({
    name: 'R', slug: 'r', dataset: 'invoices',
    blocks: [{ kind: 'histogram', title: 'Sizes', xField: 'total', bins: 20 }],
  })
  expect(yaml).toContain('chart: histogram')
  expect(yaml).toContain('x:\n            field: total')
  expect(yaml).not.toContain('y:')
  expect(yaml).toContain('bins: 20')
  const back = readReport(yaml).input.blocks[0]
  expect([back?.kind, back?.xField, back?.bins, back?.groupBy]).toEqual(['histogram', 'total', 20, undefined])
  expect(report({ ...readReport(yaml).input, name: 'R', slug: 'r', dataset: 'invoices' })).toBe(yaml)
})

// A box plot reads every row's value, so its y is written with no aggregate —
// the server refuses one — whatever the canvas left in the form.
test('a box plot writes its measure unfolded, and round trips', () => {
  const yaml = report({
    name: 'R', slug: 'r', dataset: 'invoices',
    blocks: [{ kind: 'boxplot', title: 'Spread', field: 'total', aggregate: 'sum', groupBy: 'status' }],
  })
  expect(yaml).toContain('chart: boxplot')
  expect(yaml).not.toContain('aggregate')
  const back = readReport(yaml).input.blocks[0]
  expect([back?.kind, back?.field, back?.groupBy]).toEqual(['boxplot', 'total', 'status'])
})

test('a sankey and a sunburst keep both their dimensions', () => {
  const yaml = report({
    name: 'R', slug: 'r', dataset: 'invoices',
    blocks: [
      { kind: 'sankey', title: 'Flows', field: 'total', groupBy: 'status', series: 'region' },
      { kind: 'sunburst', title: 'Rings', field: 'total', groupBy: 'customer_name', series: 'status' },
    ],
  })
  const back = readReport(yaml).input.blocks
  expect(back.map((b) => [b.kind, b.groupBy, b.series])).toEqual([
    ['sankey', 'status', 'region'], ['sunburst', 'customer_name', 'status']])
})

test('a stat keeps its trend, and a calendar writes no grain', () => {
  const yaml = report({
    name: 'R', slug: 'r', dataset: 'invoices',
    blocks: [
      { kind: 'stat', title: 'Billed', field: 'total', trend: { field: 'issued_at', grain: 'week', better: 'lower' } },
      { kind: 'calendar', title: 'By day', field: 'total', groupBy: 'issued_at', grain: 'month' },
    ],
  })
  expect(yaml).toContain('trend:')
  expect(yaml).toContain('better: lower')
  expect(yaml).not.toContain('grain: month')
  const back = readReport(yaml).input.blocks
  expect(back[0]?.trend).toEqual({ field: 'issued_at', grain: 'week', better: 'lower' })
  expect([back[1]?.kind, back[1]?.groupBy]).toEqual(['calendar', 'issued_at'])
  expect(report({ ...readReport(yaml).input, name: 'R', slug: 'r', dataset: 'invoices' })).toBe(yaml)
})

test("a paginated output's letterhead and footer survive the round trip", () => {
  const stored = [
    'apiVersion: cronos.dev/v1',
    'kind: Report',
    'metadata:',
    '  name: statement',
    'spec:',
    '  dataset: invoices',
    '  outputs:',
    '    - name: pdf',
    '      renderer: paginated',
    '      header:',
    '        template: letterhead',
    '      footer:',
    '        text: "Page {{ .page }} of {{ .pages }}"',
    '      layout:',
    '        - kind: table',
    '          columns: [id]',
    '',
  ].join('\n')

  const back = readReport(stored)
  expect(back.drops).toEqual([])
  const saved = report(back.input)
  expect(saved).toContain('template: letterhead')
  expect(saved).toContain('Page {{ .page }} of {{ .pages }}')
})

/* The PDF preview prints the canvas's own blocks. A report that already
   prints keeps its own output — its name, page and letterhead — so the
   preview is that document and not a stand-in for it. */
test('a report on paper is its blocks in a paginated output', () => {
  const base = {
    name: 'Invoices', slug: 'invoices', dataset: 'invoices',
    blocks: [{ kind: 'table', title: 'Lines', columns: ['id', 'total'] }],
  }
  const fresh = readReport(paperOf(base)).input
  expect(fresh.output?.renderer).toBe('paginated')
  expect(fresh.blocks.map((b) => b.kind)).toEqual(['table'])

  const statement = readReport(paperOf({
    ...base,
    output: { name: 'statement', renderer: 'paginated', page: { size: 'letter' }, header: { text: 'Acme' } },
  })).input
  expect(statement.output).toMatchObject({
    name: 'statement', renderer: 'paginated', page: { size: 'letter' }, header: { text: 'Acme' },
  })
})

/* The server seals a username as it seals a password, so a stored source reads
   both by name. The form must show neither reference as a username, and a
   source moved to a new host must keep reading the sealed one. */
test('a sealed username is kept, not shown', () => {
  const cases: [string, string, string][] = [
    ['postgres', 'postgres://${secret:wh_user|url}:${secret:wh_password|url}@db:5432/wh?sslmode=require',
      'postgres://${secret:wh_user|url}:${secret:wh_password|url}@db.new:5432/wh?sslmode=require'],
    ['mysql', '${secret:wh_user}:${secret:wh_password}@tcp(db:3306)/wh?parseTime=true',
      '${secret:wh_user}:${secret:wh_password}@tcp(db.new:3306)/wh?parseTime=true'],
  ]
  for (const [driver, dsn, rebuilt] of cases) {
    const stored = readDataSource([
      'apiVersion: cronos.dev/v1', 'kind: DataSource', 'metadata:', '  name: wh', 'spec:',
      `  driver: ${driver}`, `  dsn: "${dsn}"`,
    ].join('\n')).input
    expect(stored.userSecret).toBe('wh_user')
    expect(stored.user).toBeUndefined()
    expect(stored.passwordSecret).toBe('wh_password')
    expect(stored.host).toBe('db')
    expect(stored.database).toBe('wh')

    expect(dataSource({ ...stored, dsn: undefined, host: 'db.new' })).toContain(rebuilt)
    // A username typed over it goes in as typed; the server seals it on save.
    expect(dataSource({ ...stored, dsn: undefined, user: 'analyst' })).toContain('analyst:')
  }
})

test('a chart\'s reference lines survive the round trip', () => {
  const input = {
    name: 'Revenue', slug: 'revenue', dataset: 'invoices',
    blocks: [{
      kind: 'column', title: 'By month', field: 'total', groupBy: 'issued_at', grain: 'month',
      references: [{ value: 500000, label: 'Target' }, { stat: 'avg' as const }],
    }],
  }
  const emitted = report(input)
  expect(emitted).toContain('label: Target')
  const back = readReport(emitted)
  expect(back.input.blocks[0]?.references).toEqual([
    { value: 500000, stat: undefined, label: 'Target' },
    { value: undefined, stat: 'avg', label: undefined },
  ])
  expect(back.drops).toEqual([])
})

test('a timeline writes its dates and no measure, and reads them back', () => {
  const input = {
    name: 'Plan', slug: 'plan', dataset: 'initiatives',
    blocks: [{
      kind: 'timeline', title: 'Programme', groupBy: 'initiative', grain: 'month',
      startField: 'starts_on', endField: 'ends_on', series: 'status', field: 'cost',
    }],
  }
  const emitted = report(input)
  expect(emitted).toContain('chart: timeline')
  expect(emitted).toContain('field: starts_on')
  expect(emitted).not.toContain('cost')
  expect(emitted).not.toContain('grain')
  const back = readReport(emitted)
  expect(back.input.blocks[0]).toMatchObject({
    kind: 'timeline', groupBy: 'initiative', startField: 'starts_on', endField: 'ends_on', series: 'status',
  })
  expect(back.drops).toEqual([])
})

test('a table\'s data bars and a pivot\'s sparkline survive the round trip', () => {
  const input = {
    name: 'Book', slug: 'book', dataset: 'invoices',
    blocks: [
      { kind: 'table', title: 'Invoices', columns: ['customer_name', 'total'], bars: ['total', 'status'] },
      { kind: 'pivot', title: 'By month', field: 'total', series: 'customer_name',
        groupBy: 'issued_at', grain: 'month', sparkline: true },
      { kind: 'pivot', title: 'By status', field: 'total', series: 'customer_name',
        groupBy: 'status', sparkline: true, shade: true },
    ],
  }
  const emitted = report(input)
  // A bar of a column the table no longer shows is left out, and a line
  // across categories is not written: the server refuses both.
  expect(emitted).toContain('bars:\n            - total\n')
  expect(emitted.match(/sparkline: true/g)?.length).toBe(1)
  const back = readReport(emitted)
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]?.bars).toEqual(['total'])
  expect(back.input.blocks[1]?.sparkline).toBe(true)
  expect(back.input.blocks[2]?.sparkline).toBeUndefined()
  expect(back.input.blocks[2]?.shade).toBe(true)
})

test('a table\'s coloured columns survive the round trip, but not on a barred column', () => {
  const input = {
    name: 'Book', slug: 'book', dataset: 'invoices',
    blocks: [{ kind: 'table', title: 'Reps', columns: ['rep', 'revenue', 'margin', 'orders'],
      bars: ['orders'], heat: ['revenue', 'margin', 'orders', 'status'] }],
  }
  const emitted = report(input)
  expect(emitted).toContain('heat:\n            - revenue\n            - margin\n')
  const back = readReport(emitted)
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]?.heat).toEqual(['revenue', 'margin'])
  expect(back.input.blocks[0]?.bars).toEqual(['orders'])
})

test('a stat\'s target survives the round trip', () => {
  const input = {
    name: 'Sales', slug: 'sales', dataset: 'orders',
    blocks: [
      { kind: 'stat', title: 'Revenue', field: 'revenue', target: { value: 6000000, label: 'Annual target' } },
      { kind: 'stat', title: 'Orders', field: 'orders' },
    ],
  }
  const emitted = report(input)
  expect(emitted).toContain('value: 6000000')
  const back = readReport(emitted)
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]?.target).toMatchObject({ value: 6000000, label: 'Annual target' })
  expect(back.input.blocks[1]?.target).toBeUndefined()
})

test('small multiples survive the round trip, and give way to a stack', () => {
  const input = {
    name: 'Sales', slug: 'sales', dataset: 'orders',
    blocks: [
      { kind: 'line', title: 'By region', field: 'revenue', groupBy: 'ordered_at', grain: 'month',
        series: 'region', facet: true },
      { kind: 'column', title: 'Stacked', field: 'revenue', groupBy: 'ordered_at', grain: 'month',
        series: 'region', stacked: true, facet: true },
    ],
  }
  const emitted = report(input)
  expect(emitted.match(/facet: true/g)?.length).toBe(1)
  const back = readReport(emitted)
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]?.facet).toBe(true)
  expect(back.input.blocks[1]?.facet).toBeUndefined()
})

test('a timeline keeps its line at today through the round trip', () => {
  const input = {
    name: 'Plan', slug: 'plan', dataset: 'initiatives',
    blocks: [
      { kind: 'timeline', title: 'Programme', groupBy: 'initiative',
        startField: 'starts_on', endField: 'ends_on', today: true },
      { kind: 'line', title: 'Not a plan', field: 'revenue', groupBy: 'ordered_at', grain: 'month', today: true },
    ],
  }
  const emitted = report(input)
  expect(emitted.match(/today: true/g)?.length).toBe(1)
  const back = readReport(emitted)
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]?.today).toBe(true)
  expect(back.input.blocks[1]?.today).toBeUndefined()
})

test('a dumbbell writes its two measures and reads them back', () => {
  const input = {
    name: 'Desk', slug: 'desk', dataset: 'tickets',
    blocks: [
      { kind: 'dumbbell', title: 'Resolution against SLA', groupBy: 'team', field: 'csat',
        metrics: [{ field: 'sla_h', aggregate: 'avg' }, { field: 'resolution_h', aggregate: 'avg', label: 'Took' }] },
    ],
  }
  const emitted = report(input)
  expect(emitted).toContain('chart: dumbbell')
  expect(emitted).not.toMatch(/\n\s+y:/)
  const back = readReport(emitted)
  expect(back.drops).toEqual([])
  const b = back.input.blocks[0]
  expect(b?.kind).toBe('dumbbell')
  expect(b?.groupBy).toBe('team')
  expect(b?.metrics?.map((m) => m.field)).toEqual(['sla_h', 'resolution_h'])
  expect(b?.metrics?.[1]?.label).toBe('Took')
})

/* A spreadsheet is a link and a sealed key, and reopens as the card it was
   made with rather than as a driver the picker has no screen for. */
test('a Google Sheets source is a link and a key reference, and reads back as one', () => {
  const yaml = dataSource({
    name: 'Budget', slug: 'budget', kind: 'googlesheets',
    uri: 'https://docs.google.com/spreadsheets/d/1AbCdEfGhIjKlMnOpQrStUvWx/edit',
    credentials: '${secret:budget_credentials}',
  })
  expect(yaml).toContain('driver: google-sheets')
  expect(yaml).toContain('credentials: ${secret:budget_credentials}')
  expect(yaml).not.toContain('format:')
  expect(yaml).not.toContain('dsn:')
  const back = readDataSource(yaml).input
  expect(back.kind).toBe('googlesheets')
  expect(back.uri).toContain('/spreadsheets/d/')
})

/* Where the password goes is sealed with it, so the definition holds only the
   link and the reference. */
test('a Synology Office source holds the link and a reference, and reads back as one', () => {
  const yaml = dataSource({
    name: 'Stock', slug: 'stock', kind: 'synology',
    uri: 'https://nas.acme.lan:5001/oo/r/rLEyyVwkqWABsmKFrn1OiRXogFCTFIAO',
    credentials: '${secret:stock_credentials}',
  })
  expect(yaml).toContain('driver: synology-office')
  expect(yaml).not.toContain('endpoint:')
  expect(yaml).not.toContain('password')
  expect(readDataSource(yaml).input.kind).toBe('synology')
})

test('a variance writes its plan, its actual and which way is better, and reads them back', () => {
  const input = {
    name: 'P&L', slug: 'pnl', dataset: 'ledger',
    blocks: [
      { kind: 'variance', title: 'Spend against budget', groupBy: 'department', better: 'lower',
        metrics: [{ field: 'spend_budget', aggregate: 'sum', label: 'Budget' }, { field: 'spend', aggregate: 'sum' }] },
    ],
  }
  const emitted = report(input)
  expect(emitted).toContain('chart: variance')
  expect(emitted).toContain('better: lower')
  expect(emitted).not.toMatch(/\n\s+y:/)
  const back = readReport(emitted)
  expect(back.drops).toEqual([])
  const b = back.input.blocks[0]
  expect(b?.kind).toBe('variance')
  expect(b?.better).toBe('lower')
  expect(b?.metrics?.map((m) => m.field)).toEqual(['spend_budget', 'spend'])
})

test('a candlestick writes its four measures in quote order, and reads them back', () => {
  const input = {
    name: 'Prices', slug: 'prices', dataset: 'quotes',
    blocks: [
      { kind: 'candlestick', title: 'Copper, month by month', groupBy: 'day', grain: 'month',
        metrics: [
          { field: 'open', aggregate: 'avg', label: 'Open' }, { field: 'high', aggregate: 'max' },
          { field: 'low', aggregate: 'min' }, { field: 'close', aggregate: 'avg' },
        ] },
    ],
  }
  const emitted = report(input)
  expect(emitted).toContain('chart: candlestick')
  expect(emitted).not.toMatch(/\n\s+y:/)
  const back = readReport(emitted)
  expect(back.drops).toEqual([])
  const b = back.input.blocks[0]
  expect(b?.kind).toBe('candlestick')
  expect(b?.metrics?.map((m) => `${m.aggregate} ${m.field}`)).toEqual(['avg open', 'max high', 'min low', 'avg close'])
})

test('a diverging chart writes its levels in order and reads them back', () => {
  const input = {
    name: 'Survey', slug: 'survey', dataset: 'answers',
    blocks: [
      { kind: 'diverging', title: 'How we did', groupBy: 'question', series: 'answer', field: 'id', aggregate: 'count',
        levels: ['Disagree', 'Neutral', 'Agree'] },
    ],
  }
  const emitted = report(input)
  expect(emitted).toContain('chart: diverging')
  const back = readReport(emitted)
  expect(back.drops).toEqual([])
  const b = back.input.blocks[0]
  expect(b?.kind).toBe('diverging')
  expect(b?.series).toBe('answer')
  expect(b?.levels).toEqual(['Disagree', 'Neutral', 'Agree'])
})

test('a bump chart writes its ranking series and reads it back', () => {
  const input = {
    name: 'League', slug: 'league', dataset: 'sales',
    blocks: [{ kind: 'bump', title: 'Who led', groupBy: 'closed', grain: 'month', series: 'rep', field: 'amount', aggregate: 'sum' }],
  }
  const emitted = report(input)
  expect(emitted).toContain('chart: bump')
  const back = readReport(emitted)
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]).toMatchObject({ kind: 'bump', series: 'rep', grain: 'month' })
})

test('a scatter keeps its quadrants, fixed lines and names, through a save', () => {
  const input = {
    name: 'Portfolio', slug: 'portfolio', dataset: 'sales',
    blocks: [{ kind: 'scatter', title: 'Growth against margin', groupBy: 'category', xField: 'units', field: 'margin',
      aggregate: 'sum', quadrants: { x: 500, labels: ['Niche', 'Stars', 'Problems', 'Volume'] } }],
  }
  const emitted = report(input)
  expect(emitted).toContain('quadrants:')
  const back = readReport(emitted)
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]?.quadrants).toEqual({ x: 500, y: undefined, labels: ['Niche', 'Stars', 'Problems', 'Volume'] })
})

test('a control chart writes how far out its limits sit and reads it back', () => {
  const input = {
    name: 'Waits', slug: 'waits', dataset: 'tickets',
    blocks: [{ kind: 'control', title: 'Hours to resolve', groupBy: 'opened', grain: 'week', field: 'hours', aggregate: 'avg', sigma: 2 }],
  }
  const emitted = report(input)
  expect(emitted).toContain('chart: control')
  expect(emitted).toContain('sigma: 2')
  const back = readReport(emitted)
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]).toMatchObject({ kind: 'control', sigma: 2, grain: 'week' })
})

test('a cohort chart writes its periods and reads them back', () => {
  const input = {
    name: 'Retention', slug: 'retention', dataset: 'members',
    blocks: [{ kind: 'cohort', title: 'Who stayed', groupBy: 'joined', grain: 'month', series: 'months_in', field: 'member', aggregate: 'count' }],
  }
  const emitted = report(input)
  expect(emitted).toContain('chart: cohort')
  const back = readReport(emitted)
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]).toMatchObject({ kind: 'cohort', series: 'months_in', grain: 'month' })
})

test('a line writes how far ahead it forecasts and reads it back', () => {
  const input = {
    name: 'Ahead', slug: 'ahead', dataset: 'sales',
    blocks: [{ kind: 'line', title: 'Revenue ahead', groupBy: 'ordered_at', grain: 'month', field: 'revenue', aggregate: 'sum', forecast: 3 }],
  }
  const emitted = report(input)
  expect(emitted).toContain('forecast: 3')
  const back = readReport(emitted)
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]).toMatchObject({ kind: 'line', forecast: 3 })
})

test('a marimekko writes its split and reads it back', () => {
  const input = {
    name: 'Market', slug: 'market', dataset: 'sales',
    blocks: [{ kind: 'marimekko', title: 'Who sells where', groupBy: 'region', series: 'channel', field: 'revenue', aggregate: 'sum' }],
  }
  const emitted = report(input)
  expect(emitted).toContain('chart: marimekko')
  const back = readReport(emitted)
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]).toMatchObject({ kind: 'marimekko', series: 'channel', groupBy: 'region' })
})

test('a waffle writes its category and reads it back', () => {
  const input = {
    name: 'Split', slug: 'split', dataset: 'sales',
    blocks: [{ kind: 'waffle', title: 'Where sales come from', groupBy: 'channel', field: 'revenue', aggregate: 'sum' }],
  }
  const emitted = report(input)
  expect(emitted).toContain('chart: waffle')
  const back = readReport(emitted)
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]).toMatchObject({ kind: 'waffle', groupBy: 'channel' })
})

test('a lollipop writes its category and reads it back', () => {
  const input = {
    name: 'Lines', slug: 'lines', dataset: 'sales',
    blocks: [{ kind: 'lollipop', title: 'Revenue by product', groupBy: 'product', field: 'revenue', aggregate: 'sum' }],
  }
  const emitted = report(input)
  expect(emitted).toContain('chart: lollipop')
  const back = readReport(emitted)
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]).toMatchObject({ kind: 'lollipop', groupBy: 'product' })
})

test('a slope chart writes its two dimensions and reads them back', () => {
  const input = {
    name: 'Growth', slug: 'growth', dataset: 'sales',
    blocks: [{ kind: 'slope', title: 'Revenue by region, first year to last', groupBy: 'ordered_at', grain: 'year', series: 'region', field: 'revenue', aggregate: 'sum' }],
  }
  const emitted = report(input)
  expect(emitted).toContain('chart: slope')
  const back = readReport(emitted)
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]).toMatchObject({ kind: 'slope', series: 'region', groupBy: 'ordered_at' })
})

test('a butterfly writes its two sides and reads them back', () => {
  const input = {
    name: 'Pyramid', slug: 'pyramid', dataset: 'sales',
    blocks: [{ kind: 'butterfly', title: 'Online against stores', groupBy: 'category',
      metrics: [{ field: 'revenue', aggregate: 'sum' }, { field: 'cost', aggregate: 'sum' }] }],
  }
  const emitted = report(input)
  expect(emitted).toContain('chart: butterfly')
  expect(emitted).not.toContain('y:')
  const back = readReport(emitted)
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]).toMatchObject({ kind: 'butterfly', groupBy: 'category', metrics: [{ field: 'revenue' }, { field: 'cost' }] })
})

test('a radial chart writes its category and reads it back', () => {
  const input = {
    name: 'Rings', slug: 'rings', dataset: 'sales',
    blocks: [{ kind: 'radial', title: 'Revenue by channel', groupBy: 'channel', field: 'revenue', aggregate: 'sum' }],
  }
  const emitted = report(input)
  expect(emitted).toContain('chart: radial')
  const back = readReport(emitted)
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]).toMatchObject({ kind: 'radial', groupBy: 'channel' })
})

test('a tree writes its parent and reads it back', () => {
  const input = {
    name: 'Org', slug: 'org', dataset: 'teams',
    blocks: [{ kind: 'tree', title: 'How we are organised', groupBy: 'team', series: 'reports_to', field: 'people', aggregate: 'sum' }],
  }
  const emitted = report(input)
  expect(emitted).toContain('chart: tree')
  const back = readReport(emitted)
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]).toMatchObject({ kind: 'tree', series: 'reports_to', groupBy: 'team' })
})

test('a stepped line writes its steps and reads them back', () => {
  const input = {
    name: 'Price', slug: 'price', dataset: 'sales',
    blocks: [{ kind: 'line', title: 'List price', groupBy: 'ordered_at', grain: 'month', field: 'revenue', aggregate: 'avg', step: true }],
  }
  const emitted = report(input)
  expect(emitted).toContain('step: true')
  const back = readReport(emitted)
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]).toMatchObject({ kind: 'line', step: true })
})

test('a smoothed line writes its curve and reads it back, and steps win over it', () => {
  const input = {
    name: 'Visits', slug: 'visits', dataset: 'sales',
    blocks: [{ kind: 'area', title: 'Visits', groupBy: 'ordered_at', grain: 'month', field: 'revenue', aggregate: 'sum', smooth: true }],
  }
  const emitted = report(input)
  expect(emitted).toContain('smooth: true')
  const back = readReport(emitted)
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]).toMatchObject({ kind: 'area', smooth: true })
  const both = report({ ...input, blocks: [{ ...input.blocks[0]!, step: true }] })
  expect(both).toContain('step: true')
  expect(both).not.toContain('smooth: true')
})

/* A database on a network only one worker reaches. The worker is named in the
   file, read back on an edit, and left out entirely where the platform can
   connect itself. */
test('a database reached through a worker names it, and keeps it on an edit', () => {
  const input = { name: 'Office', slug: 'office', kind: 'postgres', host: 'db.office.lan',
    port: 5432, database: 'erp', user: 'reader', worker: 'mulford-office' }
  const yaml = dataSource(input)
  expect(yaml).toContain('worker: mulford-office')
  expect(readDataSource(yaml).input.worker).toBe('mulford-office')
  expect(dataSource({ ...input, worker: undefined })).not.toContain('worker:')
})

test('a density writes its measure unfolded and its grouping, and reads them back', () => {
  const input = {
    name: 'Shapes', slug: 'shapes', dataset: 'billing',
    blocks: [{ kind: 'density', title: 'Invoice sizes', field: 'total', aggregate: 'sum', groupBy: 'status' }],
  }
  const emitted = report(input)
  expect(emitted).toContain('chart: density')
  expect(emitted).not.toContain('aggregate')
  const back = readReport(emitted)
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]).toMatchObject({ kind: 'density', field: 'total', groupBy: 'status' })
})

test('a violin writes its measure unfolded and reads back', () => {
  const emitted = report({
    name: 'Shapes', slug: 'shapes', dataset: 'people',
    blocks: [{ kind: 'violin', title: 'Engagement', field: 'engagement', aggregate: 'avg', groupBy: 'department' }],
  })
  expect(emitted).toContain('chart: violin')
  expect(emitted).not.toContain('aggregate')
  const back = readReport(emitted)
  expect(back.drops).toEqual([])
  expect(back.input.blocks[0]).toMatchObject({ kind: 'violin', field: 'engagement', groupBy: 'department' })
})

test('a ridgeline writes its measure unfolded and reads back', () => {
  const emitted = report({
    name: 'Shapes', slug: 'shapes', dataset: 'people',
    blocks: [{ kind: 'ridgeline', title: 'Pay', field: 'salary', aggregate: 'sum', groupBy: 'department' }],
  })
  expect(emitted).toContain('chart: ridgeline')
  expect(emitted).not.toContain('aggregate')
  expect(readReport(emitted).input.blocks[0]).toMatchObject({ kind: 'ridgeline', field: 'salary', groupBy: 'department' })
})

test('a beeswarm writes its measure unfolded and reads back', () => {
  const emitted = report({
    name: 'Shapes', slug: 'shapes', dataset: 'people',
    blocks: [{ kind: 'beeswarm', title: 'Pay', field: 'salary', aggregate: 'sum', groupBy: 'location' }],
  })
  expect(emitted).toContain('chart: beeswarm')
  expect(emitted).not.toContain('aggregate')
  expect(readReport(emitted).input.blocks[0]).toMatchObject({ kind: 'beeswarm', field: 'salary', groupBy: 'location' })
})

test('a cumulative share writes its measure unfolded and reads back', () => {
  const emitted = report({
    name: 'Shapes', slug: 'shapes', dataset: 'tickets',
    blocks: [{ kind: 'ecdf', title: 'Resolution', field: 'hours', aggregate: 'sum', groupBy: 'priority' }],
  })
  expect(emitted).toContain('chart: ecdf')
  expect(emitted).not.toContain('aggregate')
  expect(readReport(emitted).input.blocks[0]).toMatchObject({ kind: 'ecdf', field: 'hours', groupBy: 'priority' })
})

test('a dot plot bins its number, counts with no measure, and round trips', () => {
  const yaml = report({
    name: 'R', slug: 'r', dataset: 'people',
    blocks: [{ kind: 'dotplot', title: 'Tenure', xField: 'tenure', field: 'salary', aggregate: 'sum', bins: 30 }],
  })
  expect(yaml).toContain('chart: dotplot')
  expect(yaml).toContain('x:\n            field: tenure')
  expect(yaml).not.toContain('y:')
  expect(yaml).toContain('bins: 30')
  const back = readReport(yaml).input.blocks[0]
  expect([back?.kind, back?.xField, back?.bins, back?.groupBy]).toEqual(['dotplot', 'tenure', 30, undefined])
})

test('a chart keeps the width its author gave it through the round trip', () => {
  const input = {
    name: 'Sales', slug: 'sales', dataset: 'orders',
    blocks: [
      { kind: 'bar', title: 'By region', field: 'revenue', groupBy: 'region', width: 'full' as const },
      { kind: 'pie', title: 'By channel', field: 'revenue', groupBy: 'channel', width: 'half' as const },
      { kind: 'line', title: 'By month', field: 'revenue', groupBy: 'ordered_at', grain: 'month' },
    ],
  }
  const emitted = report(input)
  expect(emitted).toContain('width: full')
  expect(emitted).toContain('width: half')
  const back = readReport(emitted)
  expect(back.drops).toEqual([])
  expect(back.input.blocks.map((b) => b.width)).toEqual(['full', 'half', undefined])
})

/* The builder had no text block, so a heading written in the file came back
   as a block the canvas could not show, and the editor offered no way to add
   one. The importer's h1 reads as the heading it meant. */
test('a text block round trips through the builder', () => {
  const text = `apiVersion: cronos.dev/v1
kind: Report
metadata: {name: notes}
spec:
  dataset: invoices
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - {kind: text, style: h1, text: Billing}
        - {kind: text, text: "Excludes credit notes.\\nFigures in EUR."}
`
  const back = readReport(text)
  expect(back.drops).toEqual([])
  const tiles = back.input.blocks.map(tileOf)
  expect(tiles.map((t) => [t.kind, t.style, t.text])).toEqual([
    ['text', 'heading', 'Billing'], ['text', 'note', 'Excludes credit notes.\nFigures in EUR.'],
  ])
  const again = report({ ...back.input, blocks: tiles.map((t) => blockInput({ id: 'x', ...t })) })
  expect(again).toContain('style: heading')
  expect(readReport(again).input.blocks.map((b) => b.text)).toEqual(['Billing', 'Excludes credit notes.\nFigures in EUR.'])
})
