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
  const stats = { gridTemplateColumns: width > 0 && width < TWO_TILES ? 'minmax(0, 1fr)' : TILES }
  return (
    <div ref={root} className="grid gap-4" data-testid={testId}>
      {sectionsOf(items, place).map((section, s) => (
        <div key={s} data-testid={section.stats ? 'report-stats' : 'report-row'}
          className={section.stats ? STATS : ROW} style={section.stats ? stats : undefined}>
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

/* auto-fit against the column this report is drawn in, not against the
   window. `sm:` and `xl:` are viewport widths, and the width that decides how
   many tiles fit is this column's — which changes when the navigation
   collapses, is a customer's page in the embed, and is narrower on the
   builder's canvas than on the page. At 1192px those two spellings differed
   by two tiles a row.

   The track stops growing at 320px rather than taking 1fr. A row of figures is
   read by scanning across it, and a report with two stats was giving each of
   them half of a 1560px column — a 48px figure alone in a box wide enough for
   a paragraph, which reads as something missing rather than as a headline.
   Capped, two stats and six stats are the same tile, and the tile is the width
   StatTile sizes its hero figure against.

   320 and not 380 because auto-fit counts repetitions against the track's
   maximum, not its minimum: at 380 a 728px column fitted one track and stacked
   two tiles that had room to sit side by side.

   Where two do not fit — under 448px, two 216px tracks and their gap — the
   strip is one column the full width, as every panel under it is. A capped
   tile there ended 38px short of the chart below it on a phone, and a fixed
   maximum wider than a phone pushed the whole document sideways. min-w-0 on
   the rows is the other half: they are grid items themselves, and an item's
   automatic minimum size is its content's, so the widths below would
   otherwise set a floor for the column above them. The report answers to
   its own width, measured, not the window's, for the reasons above.

   The tracks, the two-tile width and a panel's basis are styles rather than
   utility classes: a class is written into the one stylesheet every first
   screen loads, and this layout is only ever drawn behind a lazy route.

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
const TILES = 'repeat(auto-fit, minmax(216px, 320px))'
/** Two 216px tracks and the gap between them. */
const TWO_TILES = 2 * 216 + 16
const ROW = 'flex min-w-0 flex-wrap items-stretch gap-4'
/* One column that may be narrower than what it holds: an `auto` track is as
   wide as its content's minimum, and a table's columns pushed a phone's
   report 60px past its edge rather than scrolling inside their panel. */
const CELL = 'grid min-w-0 grid-cols-1'
