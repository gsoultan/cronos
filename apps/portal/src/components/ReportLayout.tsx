import type { ReactNode } from 'react'
import { useMeasure } from '../lib/useMeasure'

/**
 * Where a block sits in a report: in a strip of figures, in a row of its own,
 * or beside the blocks around it.
 */
export type Place = 'stat' | 'alone' | 'shared'

/** A run of blocks drawn together: a strip of figures, or a row of panels. */
export interface Section<T> {
  stats: boolean
  items: T[]
}

/**
 * A report's blocks, grouped into the sections they are drawn in, in the
 * order the author put them.
 *
 * One function for the report page, the preview and the builder's canvas.
 * The canvas used to lay blocks on twelve columns of its own, at widths the
 * report never read — a width was never saved, and the page grouped blocks by
 * this rule instead — so two stats and a bar chart sat three across while
 * building and two and one in the report. What the author arranges is now
 * what the reader is shown, because both are this.
 *
 * Figures next to each other share a strip. They used to be lifted out of
 * order to the top of the page, which held while every report opened with its
 * figures and moved a stat placed under a chart back above it; a run of them
 * keeps its place now.
 *
 * A table takes its own row rather than half of one. Its columns have minimum
 * widths that do not shrink — that is what stops a measure column collapsing
 * to nothing — so half a row is where it starts scrolling sideways instead.
 * Small multiples are a row of charts already, and halved they stack one
 * above another.
 *
 * Grouped rather than left to grid auto-placement with a span, because
 * auto-placement would leave a hole beside every table and the only way to
 * backfill it is `grid-auto-flow: dense`, which moves a later block above an
 * earlier one. The author chose this order; a layout is not entitled to
 * rewrite it to save a gap.
 */
export function sectionsOf<T>(items: T[], place: (item: T) => Place): Section<T>[] {
  const out: Section<T>[] = []
  // The section still taking blocks, or none — a table closes it and opens nothing.
  let open: Section<T> | null = null
  for (const item of items) {
    const p = place(item)
    if (p === 'alone') {
      out.push({ stats: false, items: [item] })
      open = null
    } else if (open && open.stats === (p === 'stat')) {
      open.items.push(item)
    } else {
      open = { stats: p === 'stat', items: [item] }
      out.push(open)
    }
  }
  return out
}

/**
 * The report's grid. Drawn by the report page and by the builder's canvas,
 * which wraps each block in its selection handles and nothing else.
 */
export function ReportLayout<T>({ items, place, keyOf, render, testId }: {
  items: T[]
  place: (item: T) => Place
  keyOf: (item: T, index: number) => string
  /** A block, given its index among all of them. */
  render: (item: T, index: number) => ReactNode
  testId?: string
}) {
  const index = new Map(items.map((item, i) => [item, i]))
  const [root, width] = useMeasure<HTMLDivElement>()
  return (
    <div ref={root} className="grid gap-4" data-testid={testId}>
      {sectionsOf(items, place).map((section, s) => (
        <div key={s} data-testid={section.stats ? 'report-stats' : 'report-row'}
          className={section.stats ? STATS : ROW}
          style={section.stats
            ? { gridTemplateColumns: `repeat(${tilesAcross(section.items.length, width)}, minmax(0, 1fr))` }
            : undefined}>
          {section.items.map((item) => {
            const i = index.get(item)!
            // A grid of one, so what it holds stretches to the row's height.
            return (
              <div key={keyOf(item, i)} className={CELL}
                style={section.stats ? undefined : { flex: '1 1 400px' }}>
                {render(item, i)}
              </div>
            )
          })}
        </div>
      ))}
    </div>
  )
}

/* Against the width this report is drawn in, measured, not the window's.
   `sm:` and `xl:` are viewport widths, and the width that decides how many
   tiles fit is this column's — which changes when the navigation collapses,
   is a customer's page in the embed, and is narrower on the builder's canvas
   than on the page.

   min-w-0 on the rows: they are grid items themselves, and an item's
   automatic minimum size is its content's, so what they hold would otherwise
   set a floor for the column above them.

   The tracks and a panel's basis are styles rather than utility classes: a
   class is written into the one stylesheet every first screen loads, and this
   layout is only ever drawn behind a lazy route.

   Items stretch, so tiles in one strip and panels in one row are one height:
   the hero figure is taller than the figures beside it, and a row of cards
   with ragged bottoms reads as unfinished.

   Panels wrap rather than sit on grid tracks. On tracks, three charts in a
   column with room for two left the third alone on a line of its own at half
   width, beside a hole — the gap every dashboard template opened with on a
   laptop. Wrapped, a panel that starts a line takes the line, and panels
   sharing one share it equally. 400px is where an axis and its labels still
   read; a phone, narrower than that, shrinks the one panel a line holds. */
const STATS = 'grid min-w-0 items-stretch gap-4'

/** The narrowest a figure's tile is drawn, and the gap between tiles. */
const TILE_MIN = 216
const GAP = 16

/**
 * How many tiles a strip draws across: every tile in one line where they fit,
 * at most four, and lines that come out even where they do not.
 *
 * A strip's tiles share its width, as a row's panels do. They were capped at
 * 320px and left-aligned, so two figures above a full-width chart filled half
 * their line and left the other half empty, the one ragged edge on a page of
 * straight ones. Four is where a figure stops reading as a headline; past it,
 * seven tiles are drawn four and three rather than four and a lone one.
 * Unmeasured, as on the first paint, every tile shares one line.
 */
export function tilesAcross(count: number, width: number): number {
  const fit = width > 0 ? Math.max(1, Math.floor((width + GAP) / (TILE_MIN + GAP))) : count
  const most = Math.max(1, Math.min(count, fit, 4))
  return Math.ceil(count / Math.ceil(count / most))
}
const ROW = 'flex min-w-0 flex-wrap items-stretch gap-4'
/* One column that may be narrower than what it holds: an `auto` track is as
   wide as its content's minimum, and a table's columns pushed a phone's
   report 60px past its edge rather than scrolling inside their panel. */
const CELL = 'grid min-w-0 grid-cols-1'
