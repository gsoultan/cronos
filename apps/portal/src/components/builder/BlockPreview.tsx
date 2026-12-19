import { useMemo } from 'react'
import { StatTile } from '../StatTile'
import { ColumnChart } from '../ColumnChart'
import { LineChart } from '../LineChart'
import { DataTable } from '../DataTable'
import { BlockSketch } from './BlockSketch'
import { TextView } from '../LiveReport'
import { ServerPreview } from './ServerPreview'
import { sampleRows } from '../../lib/sampleRows'
import { currency, monthLabel } from '../../lib/format'
import type { Field, Tile } from '../../lib/types'

/**
 * The block as it will be published, where there is a server to ask, and as
 * a sample of its kind where there is not.
 *
 * A table included. It used to stay a sample with a server to ask, on the
 * reasoning that its columns are what an author chooses and real rows show
 * nothing more — and the canvas showed a customers table of invented company
 * names in its City column, eight rows of them, under a tile counting three
 * customers. A sample that contradicts the figure beside it is not a picture
 * of the report. Real rows are one query once typing settles, and a table
 * pages at the query.
 */
export function BlockPreview({ block, fields, dataset, fit, onFigure }: {
  block: Tile; fields: Field[]; dataset: string
  fit?: string; onFigure?: (value: string | undefined) => void
}) {
  // Words are what the author typed: nothing to ask the server.
  if (block.kind === 'text') return <TextView block={{ value: block.text, style: block.style }} />
  const sample = <SamplePreview block={block} fields={fields} />
  return <ServerPreview block={block} dataset={dataset} fallback={sample} fit={fit} onFigure={onFigure} />
}

/**
 * The block, drawn with the components that will actually render it.
 *
 * Earlier this was a sketch — coloured rectangles standing in for charts. That
 * is fine beside a config form, and useless as the main view: the whole point
 * of a canvas is that the thing on screen is the thing you are shipping. These
 * are the same `StatTile`, `ColumnChart`, `LineChart` and `DataTable` the
 * report renders, fed sample rows.
 */
function SamplePreview({ block, fields }: { block: Tile; fields: Field[] }) {
  const field = fields.find((f) => f.name === block.field)
  const group = fields.find((f) => f.name === block.groupBy)

  /* Vary the sample by block, or two tiles side by side show the same number
     and read as a rendering bug rather than as placeholder data. */
  const jitter = useMemo(() => seedOf(block.id), [block.id])
  const series = useMemo(
    () => months().map((m, i) => ({
      month: m,
      value: Math.round((240_000 + jitter * 90_000) + i * (18_000 + jitter * 9_000) + (i % 2) * 14_000),
    })),
    [jitter],
  )
  const columns = useMemo(
    () => (block.columns ?? []).map((c) => fields.find((f) => f.name === c)).filter(Boolean) as Field[],
    [block.columns, fields],
  )
  const rows = useMemo(() => sampleRows(columns, 40), [columns])

  switch (block.kind) {
    case 'stat':
      return (
        <StatTile label={field?.label ?? block.title} hero
          value={currency(Math.round(12_000 + jitter * 86_000))}
          delta={Math.round((jitter * 18 - 6) * 10) / 10} deltaPeriod="last month" />
      )

    // A column chart, and only a column chart: a bar chart's bars lie down,
    // and this drew them standing up — a picture of a chart the report did
    // not draw. The bar chart is sketched lying down, below.
    case 'column':
      return (
        <ColumnChart title={block.title}
          subtitle={group ? `By ${group.label.toLowerCase()}` : undefined}
          data={series.map((s) => ({ label: s.month, Value: s.value }))}
          labelText={monthLabel}
          series={['Value']} />
      )

    case 'line':
      return (
        <LineChart title={block.title}
          subtitle={group ? `By ${group.label.toLowerCase()}` : undefined}
          data={series.map((s) => ({ month: s.month, value: Math.round(s.value / 4000) }))}
          format={(n) => n.toLocaleString('en')} />
      )

    case 'table':
      return (
        <div className="overflow-hidden rounded-lg border border-line bg-surface shadow-card">
          <div className="border-b border-line px-4 py-3">
            <h3 className="text-lead font-semibold text-ink">{block.title}</h3>
          </div>
          {columns.length === 0 ? (
            <p className="px-4 py-10 text-center text-small text-ink-muted">
              No columns chosen yet.
            </p>
          ) : (
            <DataTable fields={columns} rows={rows} height={420} />
          )}
        </div>
      )

    default:
      /* Not `null`, which is what this was: every chart type the palette gained
         — pies, maps, funnels, treemaps — drew an empty cell on the canvas.

         A combo, a waterfall, an area and a gauge are here too, and they used
         to be drawn with the nearest component that existed. That was worse
         than an empty cell rather than better: a waterfall came out as a plain
         bar chart, a combo as the same plain bar chart without its line, an
         area as a line with nothing under it, and a gauge as a stat tile
         adrift in a card three times its height. Each was a confident picture
         of a chart the report does not draw. */
      return <BlockSketch kind={block.kind} title={block.title} />
  }
}

/** Stable per block id, so a preview does not reshuffle as you edit. */
function seedOf(id: string): number {
  let h = 0
  for (const ch of id) h = (h * 31 + ch.charCodeAt(0)) % 1000
  return h / 1000
}

function months(): string[] {
  return ['2026-02-01', '2026-03-01', '2026-04-01', '2026-05-01', '2026-06-01', '2026-07-01']
}
