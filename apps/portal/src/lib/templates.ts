import type { Dataset, Tile, TileKind } from './types'
import { build } from './blocks'

export interface Template {
  id: string
  label: string
  hint: string
  icon: string
  outputs: string[]
  build: (dataset: Dataset) => Omit<Tile, 'id'>[]
}

const visible = (d: Dataset) => d.fields.filter((f) => !f.hidden)
const measure = (d: Dataset) => visible(d).find((f) => f.role === 'measure')?.name
const dimension = (d: Dataset) => visible(d).find((f) => f.role === 'dimension')?.name
const dateField = (d: Dataset) => visible(d).find((f) => f.type === 'date')?.name ?? dimension(d)
const isDate = (d: Dataset) => visible(d).some((f) => f.type === 'date')
const measures = (d: Dataset) => visible(d).filter((f) => f.role === 'measure')
/** A category: a dimension that is not a date, which is what a ranking ranks. */
const category = (d: Dataset) =>
  visible(d).find((f) => f.role === 'dimension' && f.type !== 'date')?.name ?? dimension(d)

/** A block of a kind, seeded as the palette would, with what the template says on top. */
const block = (d: Dataset, kind: TileKind, title: string, over: Partial<Tile> = {}): Omit<Tile, 'id'> =>
  ({ ...build(kind, title, d.fields), ...over })
const label = (d: Dataset, name?: string) => d.fields.find((f) => f.name === name)?.label ?? name ?? ''

/**
 * Starting points, not types.
 *
 * There is one artifact — a report — and a dashboard is a report whose only
 * output is interactive. But "dashboard" is the word people search for, so it
 * has to exist somewhere in the product. Templates are where: they preset the
 * outputs and a plausible layout, and leave nothing behind in the model.
 *
 * See docs/report-format.md § There is no separate Dashboard kind.
 */
export const TEMPLATES: Template[] = [
  {
    id: 'dashboard',
    label: 'Dashboard',
    hint: 'Headline numbers, the trend by month, and the breakdown by category',
    icon: '▦',
    outputs: ['interactive'],
    build: (d) => {
      const ms = measures(d)
      const stats = [0, 1, 2, 3].map((i) => {
        const m = ms[i] ?? ms[0]
        const fold = ms[i] ? 'sum' : (['avg', 'count', 'max'] as const)[i - ms.length] ?? 'sum'
        return block(d, 'stat', ms[i] ? m?.label ?? 'Total' : `${{ avg: 'Average', count: 'Count', max: 'Highest', sum: 'Total' }[fold]}`,
          { field: m?.name, aggregate: fold })
      })
      return [
        ...stats,
        block(d, 'line', 'Trend', { groupBy: dateField(d), grain: isDate(d) ? 'month' : undefined }),
        block(d, 'column', `By ${label(d, category(d)).toLowerCase()}`, { groupBy: category(d) }),
      ]
    },
  },
  {
    id: 'ranking',
    label: 'Ranking',
    hint: 'Who or what leads: the top items, their share, and the long tail',
    icon: '☰',
    outputs: ['interactive'],
    build: (d) => [
      block(d, 'stat', 'Total', { span: 6 }),
      block(d, 'stat', 'Count', { span: 6, aggregate: 'count' }),
      block(d, 'pareto', 'The few that make most of it', { groupBy: category(d), span: 12 }),
      block(d, 'bar', 'Ranked', { groupBy: category(d) }),
      block(d, 'donut', 'Share', { groupBy: category(d), span: 6 }),
    ],
  },
  {
    id: 'target',
    label: 'Against target',
    hint: 'Each figure against its goal, and where the gap is',
    icon: '◔',
    outputs: ['interactive'],
    build: (d) => [
      block(d, 'gauge', 'Against target', { span: 6 }),
      block(d, 'stat', 'Total', { span: 6 }),
      block(d, 'bullet', 'Each against its target', { groupBy: category(d) }),
      block(d, 'dumbbell', 'From one to the other', { groupBy: category(d) }),
    ],
  },
  {
    id: 'breakdown',
    label: 'Breakdown',
    hint: 'Rows by columns with totals, and where the most is',
    icon: '▧',
    outputs: ['interactive', 'xlsx'],
    build: (d) => [
      block(d, 'treemap', 'What it is made of', { groupBy: category(d), span: 6 }),
      block(d, 'heatmap', 'Where it is concentrated', { span: 6 }),
      block(d, 'pivot', 'In detail'),
    ],
  },
  {
    id: 'statement',
    label: 'Statement',
    hint: 'A document to send out, page by page',
    icon: '▤',
    outputs: ['interactive', 'pdf'],
    build: (d) => [
      { kind: 'stat', title: 'Total due', span: 4, field: measure(d), aggregate: 'sum' },
      { kind: 'table', title: 'Detail', span: 12, columns: visible(d).slice(0, 6).map((f) => f.name) },
    ],
  },
  {
    id: 'export',
    label: 'Data export',
    hint: 'Every row, for someone to work with',
    icon: '⤓',
    outputs: ['interactive', 'xlsx'],
    build: (d) => [
      { kind: 'table', title: 'All rows', span: 12, columns: visible(d).map((f) => f.name) },
    ],
  },
]
