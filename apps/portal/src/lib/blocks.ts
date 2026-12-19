import { detectMap } from './maps'
import type { Place } from '../components/ReportLayout'
import { BINNED, BOXED, CATEGORICAL, METERED, MULTI_SERIES, PAIRED, PLOTS, type Field, type Tile, type TileKind } from './types'

/** The measures a metered kind opens with. */
function seed(kind: TileKind, visible: Field[]): Tile['metrics'] {
  const measures = visible.filter((f) => f.role === 'measure')
  const first = measures[0]?.name
  if (!first) return []
  // A dumbbell runs from one measure to another, and the server refuses one
  // with a single metric: opened with one, it could never be saved as it was.
  if (kind === 'dumbbell' || kind === 'variance' || kind === 'butterfly') {
    return [{ field: first, aggregate: 'sum' }, { field: measures[1]?.name ?? first, aggregate: 'sum' }]
  }
  // A candlestick is four: where each period opened, its high, its low, and
  // where it closed. Opened with the first measure four ways, so the server
  // takes it as it stands, and each one a reader would change is labelled.
  if (kind === 'candlestick') {
    const at = (i: number) => measures[i]?.name ?? first
    return [
      { field: at(0), aggregate: 'avg', label: 'Open' }, { field: at(1), aggregate: 'max', label: 'High' },
      { field: at(2), aggregate: 'min', label: 'Low' }, { field: at(3), aggregate: 'avg', label: 'Close' },
    ]
  }
  if (kind !== 'combo') return [{ field: first, aggregate: 'sum' }]
  return [
    { field: first, aggregate: 'sum', draw: 'bar' },
    { field: measures[1]?.name ?? first, aggregate: 'sum', draw: 'line' },
  ]
}

/**
 * A pivot opens as the one most are: a date across the top by month, and
 * something that is not a date down the side. Seeded like any other block it
 * crossed the first two dimensions, and a date down the side is a column a day.
 */
function pivotAxes(visible: Field[]): Partial<Tile> {
  const dims = visible.filter((f) => f.role === 'dimension')
  const across = dims.find((f) => f.type === 'date') ?? dims[0]
  const side = dims.find((f) => f !== across && f.type !== 'date') ?? dims.find((f) => f !== across)
  return {
    groupBy: across?.name, grain: across?.type === 'date' ? 'month' : undefined,
    series: side?.name,
  }
}

/**
 * Where a block sits in the report it is part of: what the report page does
 * with the server's block (`placeOf` in LiveReport), read from the block as
 * the canvas holds it, so the canvas lays it out before the server answers.
 *
 * Small multiples only where the draft writes them: a split by series on a
 * line, an area or a column, unstacked — `facet` on anything else is dropped
 * on the way to the server, and the block shares its row.
 */
export function placeOfTile(block: Pick<Tile, 'kind' | 'facet' | 'series' | 'stacked' | 'width'>): Place {
  if (block.kind === 'stat') return 'stat'
  if (block.kind === 'table' || block.kind === 'text' || block.width === 'full') return 'alone'
  if (block.facet && block.series && !block.stacked && ['line', 'area', 'column'].includes(block.kind)) return 'alone'
  return 'shared'
}

/**
 * A new block of a kind, seeded from a dataset's fields so it draws something
 * the moment it lands rather than an empty panel the author has to decode.
 */
export function build(kind: TileKind, title: string, fields: Field[]): Omit<Tile, 'id'> {
  // Words, not data: it reads no field, so it is seeded with none.
  if (kind === 'text') return { kind, title: '', style: 'heading', text: 'Section heading' }
  const visible = fields.filter((f) => !f.hidden)
  const measure = visible.find((f) => f.role === 'measure')?.name
  const dimensions = visible.filter((f) => f.role === 'dimension')
  const dates = visible.filter((f) => f.type === 'date')
  return {
    kind,
    title,
    // A histogram counts rows unless told otherwise, and bins the number
    // it keeps where a plot keeps its horizontal measure, below.
    field: BINNED.includes(kind) ? undefined : measure,
    // A number and a gauge are one figure for the whole set, so they are
    // grouped by nothing — nor is a histogram, which bins rather than
    // groups. A gauge used to be seeded with a grouping it hid, and the
    // server refused the report the canvas wrote from it.
    groupBy: kind === 'stat' || kind === 'gauge' || BINNED.includes(kind) || kind === 'timeline'
      ? undefined
      : dimensions[0]?.name,
    // A box plot reads every row's value, so it folds with nothing.
    aggregate: BOXED.includes(kind) ? undefined : 'sum',
    // A plot needs two measures before it draws anything, so the second one
    // is seeded too — with the same field when the dataset has only one,
    // which is a chart the author can see and fix rather than a blank panel.
    xField: PLOTS.includes(kind) || BINNED.includes(kind) ? measure : undefined,
    sizeField: kind === 'bubble' ? measure : undefined,
    // A timeline runs between two dates, and opened with neither it drew
    // nothing at all. The first two the dataset has, or one for both.
    startField: kind === 'timeline' ? dates[0]?.name : undefined,
    endField: kind === 'timeline' ? (dates[1] ?? dates[0])?.name : undefined,
    // A map reads what the dataset's names say it can — coordinates, a
    // geometry — so the author starts from their data on a map, and from
    // dots where nothing is recognisable. Every field: coordinates are
    // usually hidden, being no use in a table.
    map: kind === 'map' ? detectMap(fields) : undefined,
    // A combo needs two measures before it is a combo at all, and a funnel
    // needs at least one stage.
    metrics: METERED.includes(kind) ? seed(kind, visible) : undefined,
    // A bullet reads its measure against a second where the dataset has
    // one, so it opens as a comparison rather than as 100% of itself.
    target: kind === 'gauge'
      ? { field: measure }
      : kind === 'bullet'
        ? { field: (visible.filter((f) => f.role === 'measure')[1]?.name ?? measure) }
        : undefined,
    // A heatmap's second dimension is the other axis of the grid, not an
    // optional split, so it is seeded rather than left for the inspector.
    series: PAIRED.includes(kind) ? (dimensions[1] ?? dimensions[0])?.name : undefined,
    columns: kind === 'table' ? visible.slice(0, 5).map((f) => f.name) : undefined,
    ...(kind === 'pivot' ? pivotAxes(visible) : {}),
  }
}

/*
 * Kinds that read the same fields the same way: one measure, folded, for each
 * value of one field. A block moves between them keeping everything, so
 * "show this as a line instead" is one click and nothing to set again.
 */
const FAMILIES: TileKind[][] = [
  ['bar', 'column', 'line', 'area', 'pie', 'donut', 'treemap', 'pareto', 'waterfall', 'radar', 'calendar', 'control', 'waffle', 'lollipop', 'radial'],
  ['stat', 'gauge'],
  ['scatter', 'bubble'],
  ['histogram', 'dotplot', 'boxplot', 'density', 'violin', 'ridgeline', 'beeswarm', 'ecdf'],
  ['heatmap', 'pivot', 'sankey', 'sunburst', 'diverging', 'bump', 'cohort', 'marimekko', 'tree', 'slope'],
  ['combo', 'funnel', 'dumbbell', 'variance', 'butterfly', 'candlestick'],
]

/** The kinds a block can become without losing what it reads. */
export function kin(kind: TileKind): TileKind[] {
  return FAMILIES.find((f) => f.includes(kind))?.filter((k) => k !== kind) ?? []
}

/**
 * Up to four kinds worth offering in place of this block's, best first.
 *
 * Over dates the trend shapes come first; over a handful of categories the
 * ranking ones. A calendar is offered only over dates, and never by default
 * over months, which it would draw as twelve squares.
 */
export function alternatives(block: Tile, fields: Field[]): TileKind[] {
  const over = fields.find((f) => f.name === block.groupBy)
  const dated = over?.type === 'date'
  const order: TileKind[] = dated
    ? ['line', 'area', 'column', 'bar', 'waterfall', 'calendar']
    : ['bar', 'column', 'pie', 'donut', 'treemap', 'pareto', 'line']
  const family = kin(block.kind)
  const ranked = [...order.filter((k) => family.includes(k)), ...family.filter((k) => !order.includes(k))]
  return ranked.filter((k) => k !== 'calendar' || (dated && !block.grain)).slice(0, 4)
}

/**
 * The same block as another kind.
 *
 * Within a family everything carries over. Across families the block is built
 * again for the new kind, keeping only what means the same thing to both —
 * its title, dataset and narrowing, and its measure or grouping where
 * the new kind reads one — so a switch never leaves fields the new kind would
 * refuse.
 */
export function convert(block: Tile, kind: TileKind, title: string, fields: Field[]): Tile {
  const fresh = build(kind, title, fields)
  const kept: Partial<Tile> = {
    id: block.id, title: block.title, dataset: block.dataset, filter: block.filter,
  }
  if (kin(block.kind).includes(kind)) {
    // Kind-specific settings that mean nothing to the new kind are dropped
    // with the old kind; the rest is the block as it was.
    const stacked = ['bar', 'column', 'area'].includes(kind) ? block.stacked : undefined
    return { ...fresh, ...block, ...kept, kind, stacked, facet: undefined, target: kind === 'gauge' ? block.target ?? fresh.target : block.target } as Tile
  }
  // An empty string is no field: a combo read from a file carries `field: ""`.
  const measure = block.field || block.metrics?.[0]?.field
  return {
    ...fresh, ...kept, kind,
    field: fresh.field === undefined ? undefined : measure || fresh.field,
    groupBy: fresh.groupBy === undefined ? undefined : block.groupBy || fresh.groupBy,
    grain: fresh.groupBy === undefined ? undefined : block.groupBy ? block.grain : fresh.grain,
    series: MULTI_SERIES.includes(kind) || PAIRED.includes(kind) ? block.series ?? fresh.series : undefined,
  } as Tile
}

/** Whether a kind folds a measure by a grouping, as the summary describes. */
export const grouped = (kind: TileKind) => CATEGORICAL.includes(kind)
