import { useState } from 'react'
import { HoverCard } from '@mantine/core'
import type { Field, Tile, TileKind } from '../../lib/types'
import { suggest } from '../../lib/suggest'
import { shape } from './KindShape'

export interface PaletteEntry {
  kind: TileKind
  label: string
  /** A few words, for the button's tooltip and the block's own caption. */
  hint: string
  /** What somebody reaches for it to show, in a sentence. */
  use: string
  /** What it reads from the dataset before it draws. */
  needs: string[]
  /** Other words people search for it by. */
  also?: string
}

export const PALETTE: PaletteEntry[] = [
  { kind: 'stat', label: 'Number', hint: 'One headline figure', use: 'One headline figure, with its change and trend.', needs: ['1 measure'], also: 'kpi total figure big number' },
  { kind: 'gauge', label: 'Gauge', hint: 'Against a target', use: 'How close one figure is to its target.', needs: ['1 measure', 'a target'], also: 'goal progress dial meter' },
  { kind: 'bullet', label: 'Bullet', hint: 'Each against a target', use: 'Several figures, each against its own target.', needs: ['1 measure', 'a target'], also: 'goal progress quota' },
  { kind: 'bar', label: 'Bar chart', hint: 'Compare categories', use: 'Rank categories against each other. Long names fit.', needs: ['1 measure', '1 category'], also: 'ranking top compare horizontal' },
  { kind: 'lollipop', label: 'Lollipop', hint: 'A long ranking, lightly', use: 'Rank many categories with a stem and a dot each: lighter than a wall of bars.', needs: ['1 measure', '1 category'], also: 'ranking top compare dot plot stem' },
  { kind: 'column', label: 'Column chart', hint: 'Categories left to right', use: 'A handful of categories, or periods, side by side.', needs: ['1 measure', '1 category'], also: 'compare vertical' },
  { kind: 'combo', label: 'Bars + line', hint: 'Two measures together', use: 'Two measures on one chart: an amount and a rate.', needs: ['2 measures', '1 category'], also: 'combination dual axis' },
  { kind: 'dumbbell', label: 'Dumbbell', hint: 'Before against after', use: 'Before against after for each row: last year and this, plan and actual.', needs: ['2 measures', '1 category'], also: 'change gap compare' },
  { kind: 'butterfly', label: 'Butterfly', hint: 'Two sides, back to back', use: 'Two measures back to back for each row: women and men by age, this year against last.', needs: ['2 measures', '1 category'], also: 'population pyramid tornado back to back mirror compare two sides' },
  { kind: 'variance', label: 'Variance', hint: 'Over and under plan', use: 'How far each row came in over or under plan, and whether that is good.', needs: ['2 measures', '1 category'], also: 'budget actual plan deviation over under ibcs' },
  { kind: 'diverging', label: 'Diverging bar', hint: 'Which way each row leans', use: 'Survey answers or scores split at a middle: disagree against agree, detractors against promoters.', needs: ['1 measure', '2 categories'], also: 'likert survey nps sentiment agree disagree' },
  { kind: 'pareto', label: 'Pareto', hint: 'The few that make most of it', use: 'The few items that make most of the total, and the long tail.', needs: ['1 measure', '1 category'], also: '80/20 cumulative share ranking' },
  { kind: 'radar', label: 'Radar', hint: 'A profile across measures', use: 'One profile across several measures, to compare shapes.', needs: ['1 measure', '1 category'], also: 'spider web profile' },
  { kind: 'line', label: 'Line chart', hint: 'Change over time', use: 'How something changes over time.', needs: ['1 measure', '1 date'], also: 'trend time series over time forecast projection prediction' },
  { kind: 'area', label: 'Area chart', hint: 'A total, over time', use: 'A total growing over time, and what it is made of.', needs: ['1 measure', '1 date'], also: 'trend over time stacked' },
  { kind: 'control', label: 'Control chart', hint: 'Noise or a signal', use: 'Whether a week stands out: a line with its average, limits either side, and the points beyond them in red.', needs: ['1 measure', '1 date'], also: 'spc process control limits sigma shewhart outlier anomaly' },
  { kind: 'cohort', label: 'Cohort chart', hint: 'Who is still here', use: 'How many of each intake stay: a row per month customers joined, a column per month since.', needs: ['1 measure', '1 date', '1 period'], also: 'retention churn triangle cohort analysis customers kept' },
  { kind: 'tree', label: 'Tree', hint: 'Who reports to whom', use: 'An org chart or any hierarchy: each item joined to its parent, with its branch total.', needs: ['1 measure', '1 category', 'its parent'], also: 'org chart organisation hierarchy reports to tree parent child cost centre' },
  { kind: 'waffle', label: 'Waffle', hint: 'A hundred squares to count', use: 'Parts of a whole as squares out of a hundred: easier to count than a pie.', needs: ['1 measure', '1 category'], also: 'share percent grid squares part of whole pictogram' },
  { kind: 'marimekko', label: 'Marimekko', hint: 'Who holds how much of what', use: 'A market map: each segment as wide as its size, split by who holds it.', needs: ['1 measure', '2 categories'], also: 'mekko market map mosaic variable width stacked share' },
  { kind: 'bump', label: 'Bump chart', hint: 'Who led when', use: 'How a ranking changes over time: who led each month, and who overtook whom.', needs: ['1 measure', '1 date', '1 category'], also: 'rank ranking league leaderboard position over time' },
  { kind: 'slope', label: 'Slope chart', hint: 'Who grew, who shrank', use: 'Each item from the first period to the last: who grew, who shrank, and by how much.', needs: ['1 measure', '1 date', '1 category'], also: 'before after change growth decline two periods year over year compare' },
  { kind: 'waterfall', label: 'Waterfall', hint: 'What moved a total', use: 'What moved a total up and down, step by step.', needs: ['1 measure', '1 category'], also: 'bridge variance change' },
  { kind: 'calendar', label: 'Calendar', hint: 'Day by day, a year at a time', use: 'Day-by-day patterns across a year: busy days, quiet weeks.', needs: ['1 measure', '1 date'], also: 'daily heatmap year' },
  { kind: 'candlestick', label: 'Candlestick', hint: 'How far a price travelled each period', use: 'A price each period: where it opened and closed, and its high and low between.', needs: ['4 measures', '1 date'], also: 'ohlc stock price open high low close finance trading' },
  { kind: 'timeline', label: 'Timeline', hint: 'What runs when: a plan or a roadmap', use: 'Plans and projects: what runs when, and what overlaps.', needs: ['a start date', 'an end date'], also: 'gantt roadmap schedule plan' },
  { kind: 'radial', label: 'Radial bars', hint: 'A handful, as rings', use: 'A handful of categories as rings, the largest outermost: a front-page view of a few figures.', needs: ['1 measure', '1 category'], also: 'radial bar ring circular progress round compare' },
  { kind: 'pie', label: 'Pie chart', hint: 'Parts of a whole', use: 'Shares of one total, best with two to five slices.', needs: ['1 measure', '1 category'], also: 'share percent proportion part of whole' },
  { kind: 'donut', label: 'Donut chart', hint: 'Parts of a whole', use: 'Shares of one total, with room for the total in the middle.', needs: ['1 measure', '1 category'], also: 'share percent proportion ring' },
  { kind: 'treemap', label: 'Treemap', hint: 'Parts within parts', use: 'Many shares at once, nested by group.', needs: ['1 measure', '1 category'], also: 'share hierarchy nested' },
  { kind: 'sunburst', label: 'Sunburst', hint: 'Parts within parts, as rings', use: 'Shares within shares, as rings from the middle out.', needs: ['1 measure', '2 categories'], also: 'hierarchy nested share' },
  { kind: 'funnel', label: 'Funnel', hint: 'Where people drop out', use: 'Where people drop out between the steps of a process.', needs: ['2+ measures'], also: 'conversion pipeline stages' },
  { kind: 'scatter', label: 'Scatter', hint: 'One measure against another', use: 'Whether one measure goes up with another.', needs: ['2 measures'], also: 'correlation relationship xy' },
  { kind: 'bubble', label: 'Bubble', hint: 'Three measures at once', use: 'Three measures in one picture: across, up, and size.', needs: ['3 measures'], also: 'scatter size relationship' },
  { kind: 'histogram', label: 'Histogram', hint: 'How a number spreads', use: 'How values are spread out: where most of them sit.', needs: ['1 measure'], also: 'distribution spread frequency bins' },
  { kind: 'dotplot', label: 'Dot plot', hint: 'A dot for every row', use: 'How values are spread out, a dot for each row stacked in its range: a histogram you can count.', needs: ['1 measure'], also: 'dot plot wilkinson distribution spread count stack beads histogram' },
  { kind: 'boxplot', label: 'Box plot', hint: 'Its spread, by category', use: 'Compare the spread of a number across groups.', needs: ['1 measure', '1 category'], also: 'distribution spread median quartile' },
  { kind: 'density', label: 'Density', hint: 'Its shape, as a curve', use: 'Where a number bunches and thins out, as a smooth curve: one per group, laid over each other.', needs: ['1 measure'], also: 'distribution spread kde curve shape smooth histogram bell' },
  { kind: 'ridgeline', label: 'Ridgeline', hint: 'Many shapes, a row each', use: 'The spread of a number for many groups in order, a curve per row: months, age bands, teams.', needs: ['1 measure', '1 category'], also: 'joyplot distribution spread kde curve rows over time' },
  { kind: 'beeswarm', label: 'Beeswarm', hint: 'Every row, as a dot', use: 'Each row of a group as a dot, swarmed so you can see where they cluster and the odd ones out.', needs: ['1 measure', '1 category'], also: 'swarm strip dot plot jitter distribution spread outliers points' },
  { kind: 'ecdf', label: 'Cumulative share', hint: 'How many fall below each value', use: 'The share of rows at or below each value, one line per group: read off where half or nine in ten of them are.', needs: ['1 measure'], also: 'ecdf cumulative distribution percentile share below threshold sla curve' },
  { kind: 'violin', label: 'Violin', hint: 'Its shape, by category', use: 'A box plot that shows where the rows are: each group\'s spread as a mirrored curve.', needs: ['1 measure', '1 category'], also: 'distribution spread median quartile shape kde box' },
  { kind: 'heatmap', label: 'Heatmap', hint: 'Two dimensions at once', use: 'Hot spots across two dimensions at once.', needs: ['1 measure', '2 categories'], also: 'matrix grid intensity' },
  { kind: 'map', label: 'Map', hint: 'Regions, points and flows', use: 'Where things are: regions, points and routes.', needs: ['places or coordinates'], also: 'geo geography location region country' },
  { kind: 'sankey', label: 'Sankey', hint: 'Where it flows', use: 'How amounts flow from one stage or place to another.', needs: ['1 measure', '2 categories'], also: 'flow from to journey' },
  { kind: 'table', label: 'Table', hint: 'Every row', use: 'Every row, with the columns you choose.', needs: ['any fields'], also: 'list rows detail grid records' },
  { kind: 'text', label: 'Text', hint: 'A heading or a note', use: 'A heading over a section, or a note beside the numbers: what they exclude, where they come from.', needs: ['nothing from the data'], also: 'heading title words note caption caveat label section paragraph' },
  { kind: 'pivot', label: 'Pivot', hint: 'One field against another, with totals', use: 'Rows by columns, with totals, sparklines and shading.', needs: ['1 measure', '2 categories'], also: 'crosstab matrix totals summary' },
]

/*
 * The same kinds, grouped by the question somebody arrives with — "how much",
 * "how it moved", "what it is made of" — rather than by what the chart is
 * built from. The group name is the first thing read, so it is a question's
 * answer, and every kind sits in exactly one (BlockPalette.test.ts).
 */
export const GROUPS: { name: string; kinds: TileKind[] }[] = [
  { name: 'Numbers', kinds: ['stat', 'gauge', 'bullet'] },
  { name: 'Compare', kinds: ['bar', 'lollipop', 'column', 'combo', 'dumbbell', 'butterfly', 'variance', 'diverging', 'pareto', 'radar', 'radial'] },
  { name: 'Over time', kinds: ['line', 'area', 'control', 'cohort', 'bump', 'slope', 'waterfall', 'calendar', 'timeline', 'candlestick'] },
  { name: 'Part of a whole', kinds: ['pie', 'donut', 'waffle', 'treemap', 'sunburst', 'marimekko', 'funnel'] },
  { name: 'Spread and relation', kinds: ['scatter', 'bubble', 'histogram', 'dotplot', 'boxplot', 'violin', 'density', 'ridgeline', 'beeswarm', 'ecdf', 'heatmap'] },
  { name: 'Maps and flows', kinds: ['map', 'sankey', 'tree'] },
  { name: 'Tables', kinds: ['table', 'pivot'] },
  { name: 'Words', kinds: ['text'] },
]

/** The entries whose name, purpose or other names hold every word typed. */
export function matching(query: string): Set<TileKind> {
  const words = query.toLowerCase().split(/\s+/).filter(Boolean)
  return new Set(PALETTE.filter((p) => {
    const text = `${p.label} ${p.hint} ${p.use} ${p.also ?? ''}`.toLowerCase()
    return words.every((w) => text.includes(w))
  }).map((p) => p.kind))
}

const short = (label: string) => label.replace(/ chart$/, '')

/** A kind's own drawing, at whatever size the box gives it. */
export function KindThumb({ kind, w, h }: { kind: TileKind; w: number; h: number }) {
  /* Sized inline: each size would otherwise be a utility in the one
     stylesheet every route loads, which has no room to spare. */
  return (
    <svg viewBox="0 0 120 70" width={w} height={h} aria-hidden>
      {shape(kind)}
    </svg>
  )
}

interface Props {
  onAdd: (kind: TileKind, seed?: Partial<Tile>) => void
  /** The report dataset's fields, which the suggestions are read from. */
  fields?: Field[]
}

/**
 * A column beside the canvas: every block kind, drawn.
 *
 * Each kind is shown as a small picture of itself rather than a glyph and a
 * name. An author choosing between a sankey and a sunburst should not have to
 * know either word; they recognise the shape. Pausing on one says what it is
 * for and what it reads, so the choice is made before the block exists rather
 * than by adding it to find out. A search takes the question as well as the
 * name — "share", "over time", "target" — and the top of the column offers the
 * blocks the dataset's own fields suggest, already pointed at them.
 */
export function BlockPalette({ onAdd, fields = [] }: Props) {
  const [query, setQuery] = useState('')
  const found = query.trim() ? matching(query) : null
  const suggestions = found ? [] : suggest(fields)
  const groups = GROUPS
    .map((g) => ({ ...g, kinds: g.kinds.filter((k) => !found || found.has(k)) }))
    .filter((g) => g.kinds.length > 0)

  return (
    <div data-testid="block-palette"
      className="flex min-h-0 flex-1 flex-col gap-3 max-lg:overflow-x-auto">
      <input type="search" value={query} onChange={(e) => setQuery(e.currentTarget.value)}
        placeholder="Find: trend, share…" aria-label="Find a block"
        className="h-9 w-full shrink-0 rounded-md border border-line bg-surface px-3 text-small
                   text-ink placeholder:text-ink-muted focus:border-accent focus:outline-none" />

      <div className="flex gap-4 [scrollbar-width:thin] max-lg:flex-row lg:min-h-0 lg:flex-col
                      lg:overflow-y-auto">
        {suggestions.length > 0 && (
          <section className="shrink-0" data-testid="palette-suggestions">
            <Heading>Suggested for this data</Heading>
            <div className="grid gap-1.5">
              {suggestions.map((s) => (
                <button key={s.kind} type="button" onClick={() => onAdd(s.kind, s.seed)}
                  className="flex cursor-pointer items-center gap-1.5 rounded-md border
                             border-accent-wash bg-surface p-1.5 text-left
                             hover:border-accent">
                  <span className="grid h-7 w-9 shrink-0 place-items-center rounded bg-surface">
                    <KindThumb kind={s.kind} w={32} h={24} />
                  </span>
                  <span className="min-w-0">
                    <span className="block truncate text-micro font-semibold text-ink">{s.title}</span>
                    <span className="block truncate text-micro text-ink-secondary">{s.why}</span>
                  </span>
                </button>
              ))}
            </div>
          </section>
        )}

        {groups.map((g) => (
          <section key={g.name} className="shrink-0">
            <Heading>{g.name}</Heading>
            <div className="grid grid-cols-2 gap-1.5 max-lg:flex">
              {g.kinds.map((kind) => (
                <Tile key={kind} entry={PALETTE.find((x) => x.kind === kind)!} onAdd={onAdd} />
              ))}
            </div>
          </section>
        ))}

        {found && groups.length === 0 && (
          <p className="text-small text-ink-secondary">
            Nothing is called that. Try what it should show: “trend”, “share”, “target”.
          </p>
        )}
      </div>
    </div>
  )
}

function Heading({ children }: { children: string }) {
  return (
    <h3 className="mb-1 text-micro font-semibold tracking-[0.06em] whitespace-nowrap
                   text-ink-muted uppercase">
      {children}
    </h3>
  )
}

function Tile({ entry: p, onAdd }: { entry: PaletteEntry; onAdd: Props['onAdd'] }) {
  return (
    <HoverCard openDelay={350} closeDelay={60} position="right-start" offset={10} shadow="md" width={256}
      withinPortal>
      <HoverCard.Target>
        <button type="button" onClick={() => onAdd(p.kind)} aria-label={`Add ${p.label}`}
          aria-description={p.use} data-kind={p.kind}
          className="flex min-w-0 cursor-pointer flex-col items-center gap-1 rounded-md border
                     border-line bg-surface px-1 pt-1 pb-1.5 text-ink hover:border-accent
                     hover:bg-accent-wash focus-visible:border-accent max-lg:shrink-0">
          <span className="grid h-10 w-full place-items-center rounded bg-sunken">
            <KindThumb kind={p.kind} w={56} h={32} />
          </span>
          <span className="max-w-full truncate text-caption font-medium">{short(p.label)}</span>
        </button>
      </HoverCard.Target>
      <HoverCard.Dropdown className="p-3" data-testid="palette-card">
        <div className="mb-2 grid h-28 place-items-center rounded-md bg-sunken">
          <KindThumb kind={p.kind} w={176} h={96} />
        </div>
        <p className="text-body font-semibold text-ink">{p.label}</p>
        <p className="mt-1 text-small text-ink-secondary">{p.use}</p>
        <p className="mt-2 flex flex-wrap gap-1">
          {p.needs.map((n) => (
            <span key={n} className="rounded-full bg-accent-wash px-2 py-0.5 text-caption text-accent">
              {n}
            </span>
          ))}
        </p>
      </HoverCard.Dropdown>
    </HoverCard>
  )
}
