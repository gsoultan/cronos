import { useRef, type ReactNode } from 'react'
import { StatTile } from './StatTile'
import { ChartMenu } from './ChartMenu'
import { ServerChart } from './ServerChart'
import { DataTable, type ColumnMarks } from './DataTable'
import { Panel } from './Panel'
import { EmptyState } from './EmptyState'
import { ReportLayout, sectionsOf, type Place } from './ReportLayout'
import type { ReportBlock, ReportView } from '../lib/api'
import type { Bar, ChartBlock, DrawOptions, MapViewer, TableBlock } from '@cronos/charts'
import type { Field } from '../lib/types'

/**
 * A report as the server computed it.
 *
 * The blocks arrive already aggregated and already formatted — the engine that
 * knew the currency did the formatting, so the same figure reads identically
 * here, in an embedded widget and in the PDF of the same report. Nothing on
 * this page recomputes anything; if a number looks wrong it is wrong in one
 * place.
 *
 * Deliberately built from the same components the sample view uses. Two
 * renderings of a stat tile would drift, and the one nobody looks at would be
 * the one a customer sees.
 */
export function LiveReport({ view, applied = [], mapView, filter, rows }: {
  view: ReportView
  /* How a chart asks for the rows behind a mark a reader clicked, by this
     page's own route and credentials. */
  rows?: DrawOptions['rows']
  /* How a map sets one of the report's filters — a region clicked, a view —
     or, with null, lets it go. */
  filter?: DrawOptions['filter']
  /* How a large map asks for the part a reader has in view: this page's own
     route and credentials, which the renderer never holds. */
  mapView?: MapViewer
  /*
     Which filters the reader has actually set.

     The coverage hint below is a property of the report — this block does not
     read that filter — and it is only *information* once somebody has filtered
     and a number has not moved. Shown unconditionally it was four identical
     captions on an unfiltered screen, naming a filter the page did not even
     offer a control for.
  */
  applied?: string[]
}) {
  const fit = longestFigure(view.blocks.map((b) => (b.kind === 'stat' ? b.value : undefined)))
  return (
    <ReportLayout testId="live-report" items={view.blocks} place={placeOf}
      keyOf={(b, i) => b.title + i}
      render={(b) => (
        <ReportBlockView block={b} fit={fit} view={view} applied={applied}
          mapView={mapView} filter={filter} rows={rows} />
      )} />
  )
}

/**
 * The longest of a report's figures, which sizes all of them.
 *
 * The first figure used to be the hero, at 48px, and every other at 30: a
 * headline by position, which beside the next tile read as two type sizes for
 * one kind of thing. Every figure is a headline now, at the size the longest
 * of them fits.
 */
export function longestFigure(values: (string | undefined)[]): string | undefined {
  return values.reduce<string | undefined>(
    (most, v) => (v !== undefined && v.length > (most?.length ?? -1) ? v : most), undefined)
}

/** Where a block from the server sits in the report. See sectionsOf. */
export function placeOf(b: ReportBlock): Place {
  if (b.kind === 'stat') return 'stat'
  if (b.kind === 'table' || b.kind === 'text' || (b.kind === 'chart' && (b.facets || b.width === 'full'))) return 'alone'
  return 'shared'
}

/** The non-stat blocks, grouped into the rows they can share. */
export function rowsOf(blocks: ReportBlock[]): ReportBlock[][] {
  return sectionsOf(blocks, placeOf).map((s) => s.items)
}

/**
 * One block from the server, as the report draws it.
 *
 * Exported for the builder's canvas, which draws each block it holds with
 * this and nothing of its own: a stat tile drawn twice is two stat tiles, and
 * the one an author edits against would not be the one a reader is shown.
 */
export function ReportBlockView({ block, fit, view, applied = [], mapView, filter, rows }: {
  block: ReportBlock
  /** The longest figure in the report, which every figure is sized by. */
  fit?: string
  /** For the filters a block does not read; none on the canvas. */
  view?: ReportView
  applied?: string[]
  rows?: DrawOptions['rows']
  mapView?: MapViewer
  filter?: DrawOptions['filter']
}) {
  if (block.kind === 'stat') {
    return (
      <div className="flex flex-col">
        <StatTile label={block.title} value={block.value ?? '—'} hero fit={fit}
          goal={block.goal} change={block.delta}
          trend={(block.trend?.length ?? 0) > 1 ? block.trend : undefined} />
        {view && <Unaffected block={block} view={view} applied={applied} />}
      </div>
    )
  }
  return <Block block={block} view={view} applied={applied} mapView={mapView} filter={filter} rows={rows} />
}

function Block({ block, view, applied, mapView, filter, rows }: {
  rows?: DrawOptions['rows']
  block: ReportBlock
  view?: ReportView
  applied: string[]
  mapView?: MapViewer
  filter?: DrawOptions['filter']
}) {
  if (block.kind === 'chart') {
    /*
     * Drawn by @cronos/charts — the same renderers the embed uses.
     *
     * This was `block.chart !== 'bar'`, and everything else came back as
     * "line charts need a newer portal" for a report the server had rendered
     * perfectly. There were three renderers of this payload and the quiet one
     * drew one chart type out of fourteen; the message even blamed the portal
     * for it, which was at least honest.
     */
    return (
      <div className="flex flex-col">
        <ChartFrame block={block}>
          <ServerChart block={block} mapView={mapView} filter={filter} rows={rows} colors={view?.colors} />
        </ChartFrame>
        {view && <Unaffected block={block} view={view} applied={applied} />}
      </div>
    )
  }

  if (block.kind === 'table') {
    if (!block.rows?.length) {
      return (
        <Panel title={block.title}>
          <EmptyState title="No rows" description="Nothing matched the filters on this report." />
        </Panel>
      )
    }
    return (
      <div>
        <Panel title={block.title} flush
          meta={<span>{(block.total ?? block.rows.length).toLocaleString('en')} rows</span>}>
          <DataTable fields={fieldsOf(block)} rows={rowObjects(block)} height={420}
            marks={marksOf(block)} />
        </Panel>
        {view && <Unaffected block={block} view={view} applied={applied} />}
      </div>
    )
  }

  return <TextView block={block} />
}

/**
 * A text block: a heading set over the blocks after it, or a note. The heading
 * has no panel, because a box around a section's name reads as an empty block.
 * Exported for the builder's canvas, which draws text without asking the server.
 */
export function TextView({ block }: { block: { title?: string; value?: string; style?: string } }) {
  if (block.style === 'heading') {
    return <h2 className="pt-2 text-title font-semibold text-ink" data-testid="text-heading">{block.value}</h2>
  }
  return (
    <Panel title={block.title ?? ''}>
      <p className="p-4 whitespace-pre-line text-ink-secondary" data-testid="text-note">{block.value}</p>
    </Panel>
  )
}

/**
 * A chart's bands, keeping the server's label exactly as written.
 *
 * Exported because this one line is the whole guarantee and it is worth a test.
 * The engine wrote the label — it knew whether the axis was a month or a
 * customer, and what to call it in either case. The portal's job is to draw it.
 *
 * It did not, for as long as the datum's key was called `month`: the axis ran
 * every label through a date formatter, so a report grouped by customer came
 * back as "c-1", "c-2", "c-3" and was drawn as January, February and March
 * 2001. JavaScript parses "c-1" as a date rather than refusing it, so there was
 * no error anywhere — just three customers wearing three months.
 */
export function bands(series: Bar[]): { label: string; value: number }[] {
  return series.map((s) => ({ label: s.label, value: s.value }))
}

/**
 * "Not affected by Region", on the block it does not affect.
 *
 * The server computes this — it is the only thing that can — and the report
 * format promises the interface will show it. A filter that quietly applies to
 * some blocks and not others is worse than one that admits it: someone reading
 * a filtered screen cannot tell which numbers moved, and will trust the ones
 * that did not.
 */
function Unaffected({ block, view, applied }: {
  block: ReportBlock
  view: ReportView
  applied: string[]
}) {
  // Only the ones somebody set. "Not affected by Region" above a screen nobody
  // has filtered is a fact about the report, and the reader has no question it
  // answers; the same words after they filter by Region are the difference
  // between trusting a number and misreading it.
  const ignored = (block.coverage?.ignored ?? []).filter((n) => applied.includes(n))
  if (ignored.length === 0) return null

  const labels = ignored.map((n) => view.filters?.find((f) => f.name === n)?.label ?? n)
  return (
    <p data-testid="unaffected" className="mt-2 text-caption text-ink-muted">
      Not affected by {labels.join(', ')}
    </p>
  )
}

/**
 * Table columns, from the labels the server sent.
 *
 * The portal's DataTable is driven by fields rather than by the row type, so
 * the server's column list becomes the field list directly. Alignment comes
 * over the wire because only the dataset knows which columns are measures.
 */
function fieldsOf(block: TableBlock): Field[] {
  return (block.columns ?? []).map((c, i) => ({
    name: `c${i}`,
    label: c.label,
    type: 'string',
    // The role carries alignment only: numbers that do not share a right edge
    // cannot be compared down a column. `preformatted` is what stops the table
    // formatting a value the engine already formatted.
    role: c.align === 'right' ? 'measure' : 'dimension',
    format: 'preformatted',
  })) as Field[]
}

/** The data bars and sparklines the engine sent, keyed to the fields. */
export function marksOf(block: TableBlock): Record<string, ColumnMarks> {
  const out: Record<string, ColumnMarks> = {}
  ;(block.columns ?? []).forEach((c, i) => {
    if (c.bars || c.spark || c.shades) out[`c${i}`] = { bars: c.bars, spark: c.spark, shades: c.shades }
  })
  return out
}

/** Rows arrive as arrays; the table wants objects keyed to the fields. */
function rowObjects(block: TableBlock): Record<string, string>[] {
  return (block.rows ?? []).map((row) => {
    const out: Record<string, string> = {}
    row.forEach((cell, i) => {
      out[`c${i}`] = cell
    })
    return out
  })
}

/** A chart with its menu in the corner. The frame is what goes full screen,
 *  so the chart is drawn at the screen's size with nothing else around it. */
function ChartFrame({ block, children }: { block: ChartBlock; children: ReactNode }) {
  const frame = useRef<HTMLDivElement>(null)
  return (
    <div ref={frame} className="relative min-h-0 flex-1">
      {children}
      <ChartMenu block={block} panel={frame} />
    </div>
  )
}
