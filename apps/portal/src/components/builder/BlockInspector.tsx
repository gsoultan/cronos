import { useState, type ReactNode } from 'react'
import { Checkbox, MultiSelect, NumberInput, Select, TagsInput, Textarea, TextInput } from '@mantine/core'
import { Field } from '../form/Field'
import { BasemapKeys } from './BasemapKeys'
import {
  basemapChoice, colours, DEFAULT_KEY, defaultStyle, drawnLayers, excludedBy, MAX_HEX_KM,
  MAX_RADIUS_KM, names, plays, readsPoints, readsShapes, relayer, shades, studioStyle, styleOptions, switchBasemap, takesSeries,
  DEFAULT_TIME_GRAIN, TIME_GRAINS, type BasemapChoice,
} from '../../lib/maps'
import { BINNED, BOXED, CATEGORICAL, GRIDDED, METERED, MULTI_SERIES, PAIRED, PLOTS, STACKABLE, TARGETED } from '../../lib/types'
import type {
  Dataset, Field as FieldDef, Tile, TileMap, TileMetric, TileTarget,
} from '../../lib/types'

interface Props {
  block: Tile
  /** Fields of whichever dataset this block reads. */
  fields: FieldDef[]
  /** Every dataset in the project, so a block can read somewhere else. */
  datasets: Dataset[]
  /** The report's default, shown as the fallback option. */
  defaultDataset: string
  onChange: (patch: Partial<Tile>) => void
  /** Which half of the settings to show: what the block reads, or how it looks. */
  part?: 'data' | 'look'
}

const AGGREGATES = [
  { value: 'sum', label: 'Total' },
  { value: 'avg', label: 'Average' },
  { value: 'count', label: 'Count' },
  { value: 'min', label: 'Lowest' },
  { value: 'max', label: 'Highest' },
]

const opts = (fs: FieldDef[]) => fs.map((f) => ({ value: f.name, label: f.label }))

/* Layers rather than a map type per combination. "Shade the regions and put a
   dot on each depot" is the question authors actually ask, and a type per
   combination is a list nobody can hold. */
const LAYERS = [
  { value: 'polygon', label: 'Shaded regions' },
  { value: 'line', label: 'Routes' },
  { value: 'hexbin', label: 'Hexagons' },
  { value: 'heat', label: 'Density' },
  { value: 'cluster', label: 'Clusters' },
  { value: 'bubble', label: 'Bubbles' },
  { value: 'scatter', label: 'Dots' },
  { value: 'flow', label: 'Flows' },
  { value: 'radius', label: 'Distance around each place' },
  { value: 'h3', label: 'H3 cells' },
]

/* Shown whenever the rule has disabled a layer, so a greyed-out option comes
   with its reason rather than looking broken. */
const HEXAGONS_ALONE = 'Hexagons and H3 cells cannot share a map with shaded regions, routes '
  + 'or each other: each shades from its own scale, and one legend cannot explain two.'

/** A layer as the picker names it, for the middle of a sentence. */
const layerName = (value: string) =>
  (LAYERS.find((l) => l.value === value)?.label ?? value).toLowerCase()

/** "a", "a and b", "a, b and c". */
function listed(items: string[]): string {
  return items.length < 2 ? items.join('') : `${items.slice(0, -1).join(', ')} and ${items.at(-1)}`
}

/* The tile sources the server knows the terms of, between the default and the
   way out. None comes first because it is the default and stays so; custom
   tiles come last because they are for whatever is not named. */
const BASEMAPS: { value: BasemapChoice; label: string }[] = [
  { value: 'none', label: 'None' },
  { value: 'openstreetmap', label: 'OpenStreetMap' },
  { value: 'mapbox', label: 'Mapbox' },
  { value: 'google', label: 'Google Maps' },
  { value: 'self-hosted', label: 'Your own map server' },
  { value: 'url', label: 'Custom tiles' },
]

const is = (kinds: Tile['kind'][], kind: Tile['kind']) => kinds.includes(kind)

/**
 * Moving a block to another dataset re-seeds its fields from the new one rather
 * than clearing them. The old choices are genuinely invalid — they named columns
 * that no longer exist — but blanking them leaves a block that looks broken, and
 * a sensible default is one click away from whatever the author actually wants.
 */
function rebind(
  block: Tile, next: string | null, defaultDataset: string, datasets: Dataset[],
): Partial<Tile> {
  const name = !next || next === defaultDataset ? undefined : next
  const target = datasets.find((d) => d.name === (name ?? defaultDataset))
  const usable = target?.fields.filter((f) => !f.hidden) ?? []
  return {
    dataset: name,
    field: usable.find((f) => f.role === 'measure')?.name,
    groupBy: block.kind === 'stat' ? undefined : usable.find((f) => f.role === 'dimension')?.name,
    columns: block.kind === 'table' ? usable.slice(0, 5).map((f) => f.name) : undefined,
  }
}

/** The blocks that take no width: figures share a strip, and the rest take
 *  their row. */
const UNSIZED = ['stat', 'table', 'pivot', 'text']
const WIDTHS = [{ value: 'half', label: 'Half the row' }, { value: 'full', label: 'The whole row' }]

export function BlockInspector({
  block, fields, datasets, defaultDataset, onChange, part = 'data',
}: Props) {
  const visible = fields.filter((f) => !f.hidden)
  const measures = visible.filter((f) => f.role === 'measure')
  const dimensions = visible.filter((f) => f.role === 'dimension')
  const dates = visible.filter((f) => f.type === 'date')

  if (block.kind === 'text') return <TextInspector block={block} onChange={onChange} />
  if (part === 'look') return <BlockLook block={block} measures={measures} onChange={onChange} />

  return (
    <div className="grid gap-4">
      {/* Per-block, so one report can combine invoices and shipments. Changing
          it clears the field choices, which belonged to the old dataset — a
          silently invalid reference is worse than an obvious reset. */}
      <Field label="Reads from"
        help={block.dataset && block.dataset !== defaultDataset
          ? 'This block reads a different dataset from the rest of the report.'
          : 'Uses the report’s dataset unless you change it.'}>
        <Select allowDeselect={false} value={block.dataset ?? defaultDataset}
          data={datasets.map((d) => ({
            value: d.name,
            label: d.name === defaultDataset ? `${d.label} (report default)` : d.label,
          }))}
          onChange={(v) => onChange(rebind(block, v, defaultDataset, datasets))} />
      </Field>

      {/* A histogram counts its rows: what it bins is chosen below. */}
      {block.kind !== 'table' && (!is(METERED, block.kind) || byRows(block)) && !is(BINNED, block.kind) && block.kind !== 'timeline' && (
        <>
          <Field label="Measure" help={is(BOXED, block.kind)
            ? `The number whose spread each ${block.kind === 'boxplot' ? 'box' : 'shape'} draws, read row by row.`
            : 'The number this block is about.'}>
            <Select data={opts(measures)} value={block.field ?? null} allowDeselect={false}
              placeholder={measures.length ? 'Choose a measure' : 'This dataset has no measures'}
              disabled={measures.length === 0}
              onChange={(v) => onChange({ field: v ?? undefined })} />
          </Field>
          {/* A box plot reads every row's value; a quartile of sums is not
              the spread anybody asked about. */}
          {!is(BOXED, block.kind) && (
            <Field label="Summarised as">
              <Select data={AGGREGATES} value={block.aggregate ?? 'sum'} allowDeselect={false}
                onChange={(v) => onChange({ aggregate: (v ?? 'sum') as Tile['aggregate'] })} />
            </Field>
          )}
        </>
      )}

      {block.kind === 'stat' && (
        <TrendField trend={block.trend} dates={dimensions.filter((d) => d.type === 'date')}
          onChange={(trend) => onChange({ trend })} />
      )}

      {is(BINNED, block.kind) && (
        <>
          <Field label="Binned field" help="The number cut into bins along the bottom.">
            <Select data={opts(measures)} value={block.xField ?? null} allowDeselect={false}
              placeholder={measures.length ? 'Choose a measure' : 'This dataset has no measures'}
              disabled={measures.length === 0}
              onChange={(v) => onChange({ xField: v ?? undefined })} />
          </Field>
          <Field label="Bins" required={false}
            help="About how many. They fall on round numbers, so the count is near this.">
            <NumberInput value={block.bins ?? ''} min={2} max={60} placeholder={block.kind === 'dotplot' ? '24' : '12'}
              data-testid="histogram-bins"
              onChange={(v) => onChange({ bins: typeof v === 'number' && v >= 2 ? Math.min(v, 60) : undefined })} />
          </Field>
        </>
      )}

      {is(METERED, block.kind) && (
        <Metrics kind={block.kind} metrics={block.metrics ?? []} measures={measures}
          onChange={(metrics) => onChange({ metrics })} />
      )}

      {/* Revenue over plan is good news and a cost over budget is not: the
          colours say which, so the author says which this is. */}
      {block.kind === 'variance' && (
        <Field label="Coming in over plan is" help="Bad news for a cost, whose rise over budget is the wrong way.">
          <Select data={BETTER} value={block.better ?? 'higher'} allowDeselect={false} data-testid="variance-better"
            onChange={(v) => onChange({ better: v === 'lower' ? 'lower' : undefined })} />
        </Field>
      )}

      {/* A trend run on needs periods it can name: a date by month, quarter
          or year, and one line rather than a split. */}
      {block.kind === 'line' && !block.series && ['month', 'quarter', 'year'].includes(block.grain ?? '') && (
        <Field label="Forecast ahead" help="Runs the straight-line trend on this many periods, with the range each is likely to fall in. Empty draws none.">
          <NumberInput min={0} max={24} value={block.forecast ?? ''} placeholder="None" data-testid="line-forecast"
            onChange={(v) => onChange({ forecast: typeof v === 'number' && v >= 1 ? Math.min(v, 24) : undefined })} />
        </Field>
      )}

      {/* Three deviations is the textbook band; two flags more, and sooner. */}
      {block.kind === 'control' && (
        <Field label="Limits at" help="How far either side of the average a point has to land to be marked.">
          <Select data={SIGMAS} value={String(block.sigma ?? 3)} allowDeselect={false} data-testid="control-sigma"
            onChange={(v) => onChange({ sigma: v && v !== '3' ? Number(v) : undefined })} />
        </Field>
      )}

      {/* A stat's target is optional, so it is switched on first: a stat
          without one is still a stat, where a gauge without one is not. */}
      {block.kind === 'stat' && (
        <Checkbox label="Measure against a target" data-testid="stat-target"
          checked={block.target !== undefined}
          onChange={(e) => onChange({
            target: e.currentTarget.checked ? { field: measures[0]?.name } : undefined,
          })} />
      )}
      {block.kind === 'stat' && block.target && (
        <TargetField target={block.target} measures={measures}
          onChange={(patch) => onChange({ target: { ...block.target, ...patch } })} />
      )}

      {is(TARGETED, block.kind) && (
        <TargetField target={block.target ?? {}} measures={measures}
          onChange={(patch) => onChange({ target: { ...block.target, ...patch } })} />
      )}

      {/* A map's rows are named by this unless its file names a label field
          of its own, `map.region`, which the builder keeps and does not offer.
          Then this only groups them, and saying "Labelled by" would name the
          wrong control. */}
      {(is(CATEGORICAL, block.kind) || is(PLOTS, block.kind) || block.kind === 'map'
        || block.kind === 'combo' || block.kind === 'dumbbell' || block.kind === 'variance' || block.kind === 'butterfly' || block.kind === 'candlestick' || block.kind === 'bullet' || is(BOXED, block.kind)
        || block.kind === 'timeline' || byRows(block)) && (
        <Field label={block.kind === 'map' && !block.map?.region ? 'Labelled by'
          : block.kind === 'pivot' ? 'Across the top' : 'Grouped by'}
          help={groupHelp(block, fields)}>
          {/* Optional on a bullet chart and a box plot: without it, one for
              the whole set. */}
          <Select data={opts(dimensions)} value={block.groupBy ?? null}
            allowDeselect={optionalGroup(block.kind)} clearable={optionalGroup(block.kind)}
            placeholder={optionalGroup(block.kind) ? 'The whole set' : 'Choose a field'}
            // A grain belongs to the date it buckets: left on a grouping
            // that is not one, it is a month of statuses, which the server
            // refuses.
            onChange={(v) => onChange({
              groupBy: v ?? undefined,
              grain: fields.find((f) => f.name === v)?.type === 'date' ? block.grain : undefined,
            })} />
        </Field>
      )}

      {/* A date is grouped by the period it falls in, or the chart is a bar
          a day. Offered where the grouping is a date and the file takes a
          grain: a plot's x is what each dot is, and a calendar's cells are
          days whatever is said. */}
      {grained(block, fields) && (
        <Field label="Bucketed by" required={false} help="The period each date is counted in.">
          <Select data={TIME_GRAINS} value={block.grain ?? null} clearable
            placeholder="Each date as it is" data-testid="block-grain"
            onChange={(v) => onChange({ grain: v ?? undefined })} />
        </Field>
      )}

      {/* A scatter's horizontal axis is a number, not a bucket — which is the
          one place the shared "Grouped by" above means something different:
          there it names what each dot *is*, and this names where it sits. */}
      {is(PLOTS, block.kind) && (
        <Field label="Horizontal measure" help="The number on the bottom axis.">
          <Select data={opts(measures)} value={block.xField ?? null} allowDeselect={false}
            placeholder={measures.length ? 'Choose a measure' : 'This dataset has no measures'}
            disabled={measures.length === 0}
            onChange={(v) => onChange({ xField: v ?? undefined })} />
        </Field>
      )}

      {/* A timeline's bar runs between two dates of each row. */}
      {block.kind === 'timeline' && (
        <>
          <Field label="Starts" help="Each bar runs from the earliest of these.">
            <Select data={opts(dates)} value={block.startField ?? null} allowDeselect={false}
              placeholder={dates.length ? 'Choose a date' : 'This dataset has no dates'}
              disabled={dates.length === 0} data-testid="timeline-start"
              onChange={(v) => onChange({ startField: v ?? undefined })} />
          </Field>
          <Field label="Ends" help="To the latest of these.">
            <Select data={opts(dates)} value={block.endField ?? null} allowDeselect={false}
              placeholder={dates.length ? 'Choose a date' : 'This dataset has no dates'}
              disabled={dates.length === 0} data-testid="timeline-end"
              onChange={(v) => onChange({ endField: v ?? undefined })} />
          </Field>
          <Checkbox label="A line at today" data-testid="timeline-today"
            checked={block.today ?? false}
            onChange={(e) => onChange({ today: e.currentTarget.checked || undefined })} />
        </>
      )}

      {block.kind === 'bubble' && (
        <Field label="Sized by" help="Each bubble's area. Use a scatter if every dot is alike.">
          <Select data={opts(measures)} value={block.sizeField ?? null} allowDeselect={false}
            placeholder="Choose a measure"
            onChange={(v) => onChange({ sizeField: v ?? undefined })} />
        </Field>
      )}

      {is(MULTI_SERIES, block.kind) && (
        <Field label={pairedLabel(block.kind) ?? 'Split by'}
          required={is(PAIRED, block.kind)}
          help={seriesHelp(block.kind)}>
          <Select data={opts(dimensions)} value={block.series ?? null}
            clearable={!is(PAIRED, block.kind)}
            placeholder={is(PAIRED, block.kind) ? 'Choose a field' : 'One series'}
            onChange={(v) => onChange({
              series: v ?? undefined,
              // A stack of one series is the same drawing, so dropping the
              // split drops the stacking with it rather than leaving a
              // setting that quietly does nothing.
              stacked: v ? block.stacked : undefined,
            })} />
        </Field>
      )}

      {/* A two-by-two: the lines fall at the dots' average unless the file
          fixed them, which is kept as read. */}
      {is(PLOTS, block.kind) && (
        <>
          <Checkbox label="Split into quadrants" data-testid="quadrants"
            checked={block.quadrants !== undefined}
            onChange={(e) => onChange({ quadrants: e.currentTarget.checked ? {} : undefined })} />
          {block.quadrants && (
            <Field label="Quadrant names" required={false}
              help="Four, top left, top right, bottom left, bottom right. The lines fall at the dots' average.">
              <TagsInput value={block.quadrants.labels ?? []} maxTags={4} data-testid="quadrant-names"
                placeholder="Niche, Stars, Problems, Volume" splitChars={[',']}
                onChange={(v) => onChange({ quadrants: { ...block.quadrants, labels: v.length ? v : undefined } })} />
            </Field>
          )}
        </>
      )}

      {/* The order is the chart: which levels fall left of the middle and
          which right. Left empty, they come in the order they sort. */}
      {block.kind === 'diverging' && (
        <Field label="Levels, most negative first" required={false}
          help="Type each answer in order. Left empty, they come in the order they sort.">
          <TagsInput value={block.levels ?? []} data-testid="diverging-levels" maxTags={7}
            placeholder="Strongly disagree, Disagree, …" splitChars={[',']}
            onChange={(v) => onChange({ levels: v.length ? v : undefined })} />
        </Field>
      )}

      {block.kind === 'map' && (
        <MapFields block={block} dimensions={dimensions} onChange={onChange} />
      )}

      {block.kind === 'table' && (
        <Field label="Columns" help="Shown left to right in the order you pick them.">
          <MultiSelect data={opts(visible)} value={block.columns ?? []} searchable clearable
            placeholder="Choose columns"
            onChange={(v) => onChange({ columns: v })} />
        </Field>
      )}

      {block.kind === 'table' && (
        <Field label="Sorted by" required={false}
          help="The first key decides the order; the rest break ties.">
          <div className="grid gap-2">
            {(block.sort ?? []).map((key, i) => (
              <div key={`${key.field}-${i}`} className="flex items-center gap-2">
                <Select data={opts(visible)} value={key.field} allowDeselect={false}
                  className="min-w-0 flex-1" aria-label={`Sort key ${i + 1}`}
                  onChange={(v) => onChange({ sort: replace(block.sort, i, { ...key, field: v ?? key.field }) })} />
                <Select data={DIRECTIONS} value={key.dir ?? 'asc'} allowDeselect={false} w={130}
                  aria-label={`Sort direction ${i + 1}`}
                  onChange={(v) => onChange({ sort: replace(block.sort, i, { ...key, dir: (v ?? 'asc') as 'asc' | 'desc' }) })} />
                <button type="button" aria-label={`Remove sort key ${i + 1}`}
                  onClick={() => onChange({ sort: without(block.sort, i) })}
                  className="shrink-0 cursor-pointer text-small text-ink-muted underline">Remove</button>
              </div>
            ))}
            <button type="button" data-testid="add-sort"
              disabled={visible.length === 0}
              onClick={() => onChange({
                sort: [...(block.sort ?? []), { field: visible[0]?.name ?? '', dir: 'desc' as const }],
              })}
              className="cursor-pointer justify-self-start text-small text-ink-muted underline
                         hover:text-ink disabled:cursor-default disabled:opacity-50">
              Add a sort key
            </button>
          </div>
        </Field>
      )}

      {/* SQL, because the format takes SQL and the server compiles it against
          the dataset — which is what returns a sentence naming the field when
          it is wrong. A field-operator-value row here would refuse every
          predicate that is not one comparison, which is most of the ones worth
          writing. */}
      <Field label="Only rows where" required={false}
        help="Narrows this block alone. Checked against the dataset when you save.">
        <TextInput value={block.filter ?? ''} placeholder="status = 'overdue'"
          classNames={{ input: 'font-mono text-caption' }} data-testid="block-filter"
          onChange={(e) => onChange({ filter: e.currentTarget.value || undefined })} />
      </Field>

      <p className="rounded-r-md border-l-2 border-line bg-sunken px-3 py-2 text-caption
                    text-ink-muted">
        Drag to reorder, or <kbd className="font-mono">⌥↑</kbd> /{' '}
        <kbd className="font-mono">⌥↓</kbd>. <kbd className="font-mono">Delete</kbd> removes
        this block.
      </p>
    </div>
  )
}

/**
 * How a block looks rather than what it reads: its title, its width, and the
 * drawing choices — stacked, split into small charts, bars behind figures.
 * Kept apart so the Data side answers one question, "what does this show",
 * without a dozen settings about something else between its fields.
 */
function BlockLook({ block, measures, onChange }: {
  block: Tile; measures: FieldDef[]; onChange: (patch: Partial<Tile>) => void
}) {
    return (
      <div className="grid gap-4">
        <Field label="Title">
          <TextInput value={block.title} onChange={(e) => onChange({ title: e.currentTarget.value })} />
        </Field>

        {/* A chart shares its row with the next one unless it is given the row. */}
        {!(UNSIZED as string[]).includes(block.kind) && (
          <Field label="Width" help="Half sits beside the next chart; full takes the row.">
            <Select data={WIDTHS} value={block.width ?? 'half'} allowDeselect={false} data-testid="chart-width"
              onChange={(v) => onChange({ width: v === 'full' ? 'full' : 'half' })} />
          </Field>
        )}

        {is(STACKABLE, block.kind) && block.series && (
          <Field label="Series drawn">
            {/* Stacked to its whole is a bar's and a column's: the server
                refuses it on an area, which stacks its values. */}
            <Select data={block.kind === 'area' ? STACKS.slice(0, 2) : STACKS} allowDeselect={false}
              value={block.stacked === 'percent' ? 'percent' : block.stacked ? 'stacked' : 'beside'}
              onChange={(v) => onChange({ stacked: v === 'percent' ? 'percent' : v === 'stacked' ? true : undefined })} />
          </Field>
        )}

        {(block.kind === 'line' || block.kind === 'area' || block.kind === 'column') && block.series
          && !block.stacked && (
          <Checkbox label="A small chart for each series" data-testid="chart-facet"
            checked={block.facet ?? false}
            onChange={(e) => onChange({ facet: e.currentTarget.checked || undefined })} />
        )}

        {/* A price or a rate holds between changes; steps say so. */}
        {(block.kind === 'line' || block.kind === 'area') && (
          <Checkbox label="Draw as steps" data-testid="chart-step"
            description="Level until the next point, then straight up or down: for prices, rates and counts that hold."
            checked={block.step ?? false}
            onChange={(e) => onChange({ step: e.currentTarget.checked || undefined,
              smooth: e.currentTarget.checked ? undefined : block.smooth })} />
        )}

        {/* A trend read for its shape, not its corners. One or the other:
            a curve has no steps. */}
        {(block.kind === 'line' || block.kind === 'area') && (
          <Checkbox label="Smooth the line" data-testid="chart-smooth"
            description="A curve through every point that never rises or dips past them."
            checked={block.smooth ?? false}
            onChange={(e) => onChange({ smooth: e.currentTarget.checked || undefined,
              step: e.currentTarget.checked ? undefined : block.step })} />
        )}

        {block.kind === 'table' && (block.columns ?? []).some((c) => measures.some((m) => m.name === c)) && (
          <Field label="Data bars" required={false}
            help="Draws each figure as a bar behind it, as long as its share of the column's largest.">
            <MultiSelect data-testid="table-bars" clearable placeholder="No bars"
              data={opts(measures.filter((m) => block.columns?.includes(m.name)))}
              value={(block.bars ?? []).filter((f) => block.columns?.includes(f))}
              onChange={(v) => onChange({ bars: v.length ? v : undefined,
                heat: block.heat?.filter((f) => !v.includes(f)).length ? block.heat.filter((f) => !v.includes(f)) : undefined })} />
          </Field>
        )}

        {/* Looker's table heatmap: a column's cells coloured by their figure,
            darkest for the highest of the column. Not on a barred column. */}
        {block.kind === 'table' && (block.columns ?? []).some((c) => measures.some((m) => m.name === c)) && (
          <Field label="Colour by value" required={false}
            help="Colours each cell by where its figure falls in its column, darkest for the highest.">
            <MultiSelect data-testid="table-heat" clearable placeholder="No colour"
              data={opts(measures.filter((m) => block.columns?.includes(m.name) && !block.bars?.includes(m.name)))}
              value={(block.heat ?? []).filter((f) => block.columns?.includes(f) && !block.bars?.includes(f))}
              onChange={(v) => onChange({ heat: v.length ? v : undefined })} />
          </Field>
        )}

        {block.kind === 'pivot' && (
          <Checkbox label="Shade the cells by their figures" data-testid="pivot-shade"
            checked={block.shade ?? false}
            onChange={(e) => onChange({ shade: e.currentTarget.checked || undefined })} />
        )}

        {block.kind === 'pivot' && block.grain && (
          <Checkbox label="Draw each row's trend beside its name" data-testid="pivot-sparkline"
            checked={block.sparkline ?? false}
            onChange={(e) => onChange({ sparkline: e.currentTarget.checked || undefined })} />
        )}
      </div>
    )
}

function seriesHelp(kind: Tile['kind']): string {
  if (kind === 'pivot') return 'One row per value, with its total on the right.'
  if (is(GRIDDED, kind)) return 'The other axis of the grid. A heatmap needs both.'
  if (kind === 'sankey') return 'Where each flow goes: one node down the right per value.'
  if (kind === 'sunburst') return 'The inner ring: one segment per value, its parts around it.'
  if (kind === 'treemap') return 'Groups the rectangles, drawing one box per value.'
  if (kind === 'bump') return 'The series ranked against each other in each period: one line each.'
  if (kind === 'tree') return 'The parent each item is joined to: a manager, a parent unit. Blank, or not on the chart, makes it a root.'
  if (kind === 'marimekko') return 'Splits each column top to bottom: one part per value, sized by its share of the column.'
  if (kind === 'cohort') return 'How long since each cohort started, as a number: months in, 0 first. One column each.'
  if (kind === 'diverging') return 'The levels each row is split into: the first half left of the middle, the rest right.'
  if (kind === 'timeline') return 'Colours each bar by its value: a status, a team.'
  return 'Draws one series per value of this field.'
}

/**
 * The measures a combo or a funnel reads.
 *
 * A list rather than one field, because that is what these charts are: a combo
 * is bars and a line against the same buckets, and a funnel's stages are very
 * often separate columns rather than rows of a stage dimension.
 */
function Metrics({ kind, metrics, measures, onChange }: {
  kind: Tile['kind']
  metrics: TileMetric[]
  measures: FieldDef[]
  onChange: (metrics: TileMetric[]) => void
}) {
  const combo = kind === 'combo'
  // A dumbbell is two measures exactly: where each row ran from, and to. A
  // variance is too: the plan, and the actual measured against it; and a
  // butterfly, its left side and its right.
  const pair = kind === 'dumbbell' || kind === 'variance' || kind === 'butterfly'
  const at = (i: number, patch: Partial<TileMetric>) =>
    onChange(metrics.map((m, j) => (j === i ? { ...m, ...patch } : m)))

  return (
    <Field label={combo ? 'Measures' : kind === 'variance' ? 'Plan and actual' : kind === 'butterfly' ? 'Left and right' : pair ? 'From and to' : kind === 'candlestick' ? 'Open, high, low, close' : 'Stages'}
      data-testid="metrics"
      help={combo
        ? 'Drawn together against the same buckets.'
        : kind === 'variance'
          ? 'Two measures: the plan first, then the actual measured against it.'
        : kind === 'butterfly'
          ? 'Two measures: the first drawn left of the names, the second right, on one scale.'
        : kind === 'candlestick'
          ? 'Four measures, in this order: where each period opened, its high, its low, and where it closed.'
        : pair
          ? 'Two measures: an open dot where each row ran from, a filled one where it ran to.'
          : metrics.length
          ? 'One stage per measure, in this order.'
          : 'Add one to make each stage a measure of its own, rather than a value of the field below.'}>
      <div className="grid gap-2">
        {metrics.map((m, i) => (
          <div key={`${m.field}-${i}`} className="grid gap-1.5 rounded-md border border-line p-2">
            <div className="flex items-center gap-2">
              <Select data={opts(measures)} value={m.field || null} allowDeselect={false}
                className="min-w-0 flex-1" aria-label={`Measure ${i + 1}`}
                placeholder="Choose a measure"
                onChange={(v) => at(i, { field: v ?? '' })} />
              <Select data={AGGREGATES} value={m.aggregate ?? 'sum'} allowDeselect={false} w={120}
                aria-label={`Measure ${i + 1} summarised as`}
                onChange={(v) => at(i, { aggregate: (v ?? 'sum') as TileMetric['aggregate'] })} />
              <button type="button" aria-label={`Remove measure ${i + 1}`}
                onClick={() => onChange(metrics.filter((_, j) => j !== i))}
                className="shrink-0 cursor-pointer text-small text-ink-muted underline">Remove</button>
            </div>
            <TextInput size="xs" value={m.label ?? ''} placeholder="Label (optional)"
              aria-label={`Measure ${i + 1} label`}
              onChange={(e) => at(i, { label: e.currentTarget.value || undefined })} />
            {combo && (
              <div className="flex items-center gap-3">
                <Select data={DRAWS} value={m.draw ?? 'bar'} allowDeselect={false} w={110}
                  aria-label={`Measure ${i + 1} drawn as`}
                  onChange={(v) => at(i, { draw: (v ?? 'bar') as TileMetric['draw'] })} />
                {/* Reachable, and never a default. Two scales on one plot is
                    the most-flagged mistake in charting: where they line up is
                    a choice nobody made, so the chart shows a correlation that
                    is not in the data. */}
                <Checkbox size="xs" label="Own scale" checked={m.secondary ?? false}
                  onChange={(e) => at(i, { secondary: e.currentTarget.checked || undefined })} />
              </div>
            )}
          </div>
        ))}
        <button type="button" data-testid="add-metric"
          disabled={measures.length === 0 || (pair && metrics.length >= 2) || (kind === 'candlestick' && metrics.length >= 4)}
          onClick={() => onChange([...metrics, {
            field: measures[0]?.name ?? '', aggregate: 'sum',
            draw: combo ? (metrics.length === 0 ? 'bar' : 'line') : undefined,
          }])}
          className="cursor-pointer justify-self-start text-small text-ink-muted underline
                     hover:text-ink disabled:cursor-default disabled:opacity-50">
          Add a measure
        </button>
      </div>
    </Field>
  )
}

/** What a gauge or a bullet chart reads its values against: a column, or a
 *  fixed number. */
function TargetField({ target, measures, onChange }: {
  target: TileTarget
  measures: FieldDef[]
  onChange: (patch: Partial<TileTarget>) => void
}) {
  const fixed = target.value !== undefined
  return (
    <>
      <Field label="Compared against">
        {/* Both are ordinary: "this month's quota" is a column, and "95%" is a
            number somebody agreed once and does not want a table for. */}
        <Select data={TARGETS} value={fixed ? 'value' : 'field'} allowDeselect={false}
          onChange={(v) => onChange(v === 'value'
            ? { value: 0, field: undefined }
            : { value: undefined, field: measures[0]?.name })} />
      </Field>
      {fixed ? (
        <Field label="Target">
          <NumberInput value={target.value ?? 0} data-testid="target-value"
            onChange={(v) => onChange({ value: typeof v === 'number' ? v : Number(v) || 0 })} />
        </Field>
      ) : (
        <Field label="Target measure">
          <Select data={opts(measures)} value={target.field ?? null} allowDeselect={false}
            placeholder="Choose a measure"
            onChange={(v) => onChange({ field: v ?? undefined })} />
        </Field>
      )}
      <Field label="Target label" required={false}>
        <TextInput value={target.label ?? ''} placeholder="Target"
          onChange={(e) => onChange({ label: e.currentTarget.value || undefined })} />
      </Field>
    </>
  )
}

const DRAWS = [
  { value: 'bar', label: 'Bars' },
  { value: 'line', label: 'Line' },
]

const TARGETS = [
  { value: 'field', label: 'A measure' },
  { value: 'value', label: 'A fixed number' },
]

/** What a paired chart calls its second dimension. */
function pairedLabel(kind: Tile['kind']): string | undefined {
  if (is(GRIDDED, kind)) return 'Down the side'
  if (kind === 'sankey') return 'Flows to'
  if (kind === 'sunburst') return 'Inner ring'
  if (kind === 'diverging') return 'Answers'
  if (kind === 'bump') return 'Ranked'
  if (kind === 'cohort') return 'Periods since'
  if (kind === 'marimekko') return 'Split by'
  if (kind === 'tree') return 'Reports to'
  return undefined
}

/** The kinds whose grouping may be left empty, drawing one for every row. */
/** A funnel with a stage per value of a field rather than per measure: the
 *  shape that has one measure and a grouping, as a bar chart does. */
const byRows = (block: Tile) => block.kind === 'funnel' && !block.metrics?.length

/** Whether a block's grouping is a date the file lets it bucket. */
function grained(block: Tile, fields: FieldDef[]): boolean {
  if (!block.groupBy || is(PLOTS, block.kind) || block.kind === 'calendar' || block.kind === 'map'
    || block.kind === 'timeline') return false
  if (block.kind === 'gauge' || is(BINNED, block.kind) || (block.kind === 'funnel' && !byRows(block))) return false
  return fields.find((f) => f.name === block.groupBy)?.type === 'date'
}

const optionalGroup = (kind: Tile['kind']) => kind === 'bullet' || is(BOXED, kind)

const STACKS = [
  { value: 'beside', label: 'Beside each other' },
  { value: 'stacked', label: 'Stacked' },
  { value: 'percent', label: 'Stacked to 100%' },
]

function groupHelp({ kind, map }: Tile, fields: FieldDef[]): string {
  if (kind === 'map' && map?.region) {
    const label = fields.find((f) => f.name === map.region)?.label ?? map.region
    return `One region or point per value of this field. The file labels each one by ${label}.`
  }
  if (kind === 'map') return 'Names each region or point, in its tooltip and its legend.'
  if (is(PLOTS, kind)) return 'One dot per value of this field.'
  if (kind === 'pivot') return 'One column per value, with their totals along the bottom.'
  if (is(GRIDDED, kind)) return 'Along the top of the grid.'
  if (kind === 'sankey') return 'Where each flow comes from: one node down the left per value.'
  if (kind === 'sunburst') return 'The outer ring: the parts of each inner segment.'
  if (kind === 'timeline') return 'One bar per value of this field.'
  if (kind === 'waterfall') return 'One step per value, in this order.'
  if (kind === 'variance') return 'One row per value, each against its plan.'
  if (kind === 'funnel') return 'One stage per value of this field, largest first.'
  if (kind === 'radar') return 'One spoke per value of this field. Three or more.'
  if (kind === 'bullet') return 'One bullet per value, each against its target. Leave empty for one.'
  if (kind === 'boxplot') return 'One box per value of this field. Leave empty for one over every row.'
  if (kind === 'ecdf') return 'One line per value of this field, laid over each other. Leave empty for one.'
  if (kind === 'beeswarm') return 'One swarm of dots per value of this field. Leave empty for one.'
  if (kind === 'ridgeline') return 'One row per value of this field, the first at the top. Leave empty for one.'
  if (kind === 'violin') return 'One violin per value of this field. Leave empty for one over every row.'
  if (kind === 'density') return 'One curve per value of this field, laid over each other. Leave empty for one.'
  return 'One bar, point or slice per value of this field.'
}

/**
 * The geography a map reads.
 *
 * Its own component because it is a dozen controls that only one kind shows,
 * and inlining them put the inspector's single `return` past the point anybody
 * could see which branch they were in.
 *
 * What shows is decided by what the server will draw rather than by the
 * picker's value. The two differ only when no layers are named and the fields
 * imply one, and then the fields are what the map is drawn from.
 */
function MapFields({ block, dimensions, onChange }: {
  block: Tile
  dimensions: FieldDef[]
  onChange: (patch: Partial<Tile>) => void
}) {
  const map = block.map ?? {}
  const set = (patch: Partial<TileMap>) => onChange({ map: { ...map, ...patch } })
  const layers = map.layers ?? []
  const drawn = drawnLayers(map)
  const excluded = excludedBy(layers)
  const implied = layers.length === 0 ? LAYERS.find((l) => l.value === drawn[0]) : undefined

  return (
    <>
      {/* Disabled rather than dropped on pick, so the author sees the rule
          before meeting it instead of watching a layer they chose vanish. */}
      <Field label="Layers" help={excluded.length > 0
        ? `Drawn bottom to top, in the order you pick them. ${HEXAGONS_ALONE}`
        : 'Drawn bottom to top, in the order you pick them.'}>
        <MultiSelect value={layers} clearable
          data={LAYERS.map(({ value, label }) => ({ value, label, disabled: excluded.includes(value) }))}
          placeholder={implied ? `${implied.label}, as the fields imply` : 'Choose what to draw'}
          onChange={(v) => onChange(relayer(block, v))} />
      </Field>

      {readsShapes(drawn) && <ShapeFields map={map} drawn={drawn} dimensions={dimensions} onChange={set} />}

      {drawn.includes('h3') && <H3Fields map={map} dimensions={dimensions} onChange={set} />}

      {plays(drawn) && <TimeFields map={map} dates={dimensions.filter((d) => d.type === 'date')} onChange={set} />}

      {readsPoints(drawn, map.h3) && (
        <div className="grid grid-cols-2 gap-3">
          <Field label="Latitude">
            <Select data={opts(dimensions)} value={map.lat ?? null} allowDeselect={false}
              placeholder="Choose a field" onChange={(v) => set({ lat: v ?? undefined })} />
          </Field>
          <Field label="Longitude">
            <Select data={opts(dimensions)} value={map.lon ?? null} allowDeselect={false}
              placeholder="Choose a field" onChange={(v) => set({ lon: v ?? undefined })} />
          </Field>
        </div>
      )}

      {drawn.includes('flow') && (
        <div className="grid grid-cols-2 gap-3">
          <Field label="Ends at latitude">
            <Select data={opts(dimensions)} value={map.toLat ?? null} allowDeselect={false}
              placeholder="Choose a field" onChange={(v) => set({ toLat: v ?? undefined })} />
          </Field>
          <Field label="Ends at longitude">
            <Select data={opts(dimensions)} value={map.toLon ?? null} allowDeselect={false}
              placeholder="Choose a field" onChange={(v) => set({ toLon: v ?? undefined })} />
          </Field>
        </div>
      )}

      {/* A width, not a count across. A count redraws the grid whenever a
          filter moves the edge of the data, and a hexagon that changes size
          when somebody filters by carrier holds a number nobody can compare
          with the one before it. */}
      {drawn.includes('hexbin') && (
        <Field label="Hexagon width (km)" required={false}
          help="Flat side to flat side. Empty sizes them to the data, so a filter resizes them too.">
          <NumberInput value={map.hexKm ?? ''} min={0} max={MAX_HEX_KM} allowNegative={false}
            placeholder="Automatic" data-testid="hex-km"
            onChange={(v) => set({
              // Kept as typed, zero included: "0." is a number on its way to
              // 0.5, and clearing it would empty the field under the cursor.
              // The file writes zero as absent, which the server reads alike.
              hexKm: v === '' ? undefined : Number(v),
            })} />
        </Field>
      )}

      {drawn.includes('radius') && (
        <Field label="Distance (km)" help="How far around each place, on the ground — a delivery area, a catchment.">
          <NumberInput value={map.radiusKm ?? ''} min={0} max={MAX_RADIUS_KM} allowNegative={false}
            placeholder="25" data-testid="radius-km"
            onChange={(v) => set({ radiusKm: v === '' ? undefined : Number(v) })} />
        </Field>
      )}

      {shades(drawn) && <ShadeFields map={map} onChange={set} />}

      {names(drawn) && (
        <Checkbox label="Name the places on the map" data-testid="map-labels"
          description="As many as fit without covering each other, the largest first."
          checked={!!map.labels} onChange={(e) => set({ labels: e.currentTarget.checked || undefined })} />
      )}

      {drawn.includes('flow') && (
        <Checkbox label="Move the flows" data-testid="map-animate"
          description="From where each starts to where it lands. Still for a reader who asked for less motion."
          checked={!!map.animate} onChange={(e) => set({ animate: e.currentTarget.checked || undefined })} />
      )}

      {takesSeries(drawn) && (
        <Field label="Coloured by" required={false}
          help="One colour per value, on every dot, bubble, cluster and flow.">
          <Select data={opts(dimensions)} value={block.series ?? null} clearable
            placeholder="One colour" data-testid="map-series"
            onChange={(v) => onChange({ series: v ?? undefined })} />
        </Field>
      )}

      {/* Said rather than left missing. Somebody who drew dots over shaded
          regions reasonably expects to colour the dots, and a control that is
          simply absent reads as a bug. Naming the layers says which one to
          move if the category matters more. */}
      {!takesSeries(drawn) && !drawn.every(colours) && (
        <p className="text-caption text-ink-muted">
          Colour already shows the value in {listed(drawn.filter(colours).map(layerName))}, so
          points here cannot also be coloured by a category. Give them a block of their own.
        </p>
      )}

      <BasemapFields map={map} onChange={set} />
    </>
  )
}

/**
 * An h3 layer's cells: a warehouse's own, from a column of cell ids, or the
 * places binned into them — and how fine. Two controls rather than a mode
 * switch, because the column being empty is the mode.
 */
function H3Fields({ map, dimensions, onChange }: {
  map: TileMap
  dimensions: FieldDef[]
  onChange: (patch: Partial<TileMap>) => void
}) {
  return (
    <>
      <Field label="Cells" required={false}
        help="A column of H3 cell ids, if the rows are indexed. Empty bins the places at their latitude and longitude.">
        <Select data={opts(dimensions)} value={map.h3 ?? null} clearable data-testid="map-h3"
          placeholder="Bin the places" onChange={(v) => onChange({ h3: v ?? undefined })} />
      </Field>
      <Field label="Resolution" required={false}
        help={map.h3 ? 'Coarser than the column adds its cells up into their parents.' : '1 is continents, 15 is a doorstep.'}>
        <NumberInput value={map.h3Resolution ?? ''} min={1} max={15} allowNegative={false} allowDecimal={false}
          placeholder={map.h3 ? 'As indexed' : 'Sized to the data'} data-testid="map-h3-resolution"
          onChange={(v) => onChange({ h3Resolution: v === '' ? undefined : Number(v) })} />
      </Field>
    </>
  )
}

const CLASSES = [
  { value: 'quantile', label: 'The same number of places in each' },
  { value: 'equal', label: 'Equal steps of value' },
  { value: 'jenks', label: 'Where the values gap' },
  { value: 'custom', label: 'Breaks of my own' },
]

/**
 * A map that plays through time: the date it plays through, and by what
 * period. The period shows only once there is a date, since it says nothing
 * without one.
 */
function TimeFields({ map, dates, onChange }: {
  map: TileMap
  dates: FieldDef[]
  onChange: (patch: Partial<TileMap>) => void
}) {
  return (
    <>
      <Field label="Play through" required={false}
        help="A date. The map opens on every period together, and plays them one at a time.">
        <Select data={opts(dates)} value={map.time ?? null} clearable data-testid="map-time"
          placeholder={dates.length > 0 ? 'Every row at once' : 'The dataset has no date field'}
          disabled={dates.length === 0 && !map.time}
          onChange={(v) => onChange({ time: v ?? undefined, timeGrain: v ? map.timeGrain : undefined })} />
      </Field>
      {map.time && (
        <Field label="A period is a">
          <Select data={TIME_GRAINS} value={map.timeGrain ?? DEFAULT_TIME_GRAIN} allowDeselect={false}
            data-testid="map-time-grain"
            onChange={(v) => onChange({ timeGrain: v ?? undefined })} />
        </Field>
      )}
    </>
  )
}

/**
 * A stat's number over time: the date its periods come from, how long each
 * is, and whether a rise is good news — outstanding invoices rising is not.
 */
function TrendField({ trend, dates, onChange }: {
  trend: Tile['trend']
  dates: FieldDef[]
  onChange: (trend: Tile['trend']) => void
}) {
  return (
    <>
      <Field label="Trend over" required={false}
        help="A date. The number's periods run under it as a line, the latest against the one before.">
        <Select data={opts(dates)} value={trend?.field ?? null} clearable data-testid="stat-trend"
          placeholder={dates.length > 0 ? 'No trend' : 'The dataset has no date field'}
          disabled={dates.length === 0 && !trend}
          onChange={(v) => onChange(v ? { ...trend, field: v } : undefined)} />
      </Field>
      {trend && (
        <>
          <Field label="A period is a">
            <Select data={TIME_GRAINS} value={trend.grain ?? 'month'} allowDeselect={false}
              onChange={(v) => onChange({ ...trend, grain: v ?? 'month' })} />
          </Field>
          <Field label="A rise is">
            <Select data={BETTER} value={trend.better ?? 'higher'} allowDeselect={false}
              onChange={(v) => onChange({ ...trend, better: v === 'lower' ? 'lower' : undefined })} />
          </Field>
        </>
      )}
    </>
  )
}

const SIGMAS = [
  { value: '3', label: 'Three deviations, the usual' },
  { value: '2', label: 'Two deviations, flags more' },
  { value: '1', label: 'One deviation, flags most' },
]

const BETTER = [
  { value: 'higher', label: 'Good news' },
  { value: 'lower', label: 'Bad news' },
]

const RAMPS = [
  { value: 'sequential', label: 'One colour, darker for more' },
  { value: 'diverging', label: 'Two colours, either side of a middle' },
]

/**
 * How a shaded map's values become its six shades, and what the colours say.
 *
 * Quantile until changed, which suits the skewed measures maps mostly shade.
 * Custom breaks are somebody else's numbers — a regulator's thresholds, last
 * year's bands — so they are typed rather than dragged. Each control clears
 * what only it reads when it moves off, because the server refuses breaks
 * without custom classes, and a middle without two colours, rather than
 * ignoring them.
 */
function ShadeFields({ map, onChange }: {
  map: TileMap
  onChange: (patch: Partial<TileMap>) => void
}) {
  return (
    <>
      <Field label="Shades split" required={false} help="How the values are divided among the six shades.">
        <Select data={CLASSES} value={map.classify ?? 'quantile'} allowDeselect={false}
          data-testid="map-classify"
          onChange={(v) => onChange({
            classify: v && v !== 'quantile' ? v : undefined,
            breaks: v === 'custom' ? map.breaks : undefined,
          })} />
      </Field>
      {map.classify === 'custom' && (
        <Field label="Breaks" help="The top of each shade but the last. Up to five.">
          <TagsInput value={(map.breaks ?? []).map(String)} placeholder="Add a number"
            data-testid="map-breaks" onChange={(v) => onChange({ breaks: ascending(v) })} />
        </Field>
      )}
      <Field label="Colours" required={false}>
        <Select data={RAMPS} value={map.ramp ?? 'sequential'} allowDeselect={false}
          data-testid="map-ramp"
          onChange={(v) => onChange({
            ramp: v === 'diverging' ? v : undefined,
            midpoint: v === 'diverging' ? map.midpoint : undefined,
          })} />
      </Field>
      {map.ramp === 'diverging' && (
        <Field label="Middle" required={false} help="Where the two colours meet: a target, last year, zero.">
          <NumberInput value={map.midpoint ?? ''} placeholder="0" data-testid="map-midpoint"
            onChange={(v) => onChange({ midpoint: v === '' ? undefined : Number(v) })} />
        </Field>
      )}
    </>
  )
}

/** Typed breaks as the numbers the format takes: ascending, distinct, and no
 *  more than there are shades to put between. */
function ascending(typed: string[]): number[] {
  const n = typed.map((t) => Number(t.replace(/,/g, ''))).filter(Number.isFinite)
  return [...new Set(n)].sort((a, b) => a - b).slice(0, 5)
}

/**
 * What a map is drawn over.
 *
 * None by default, and it stays that way unless somebody picks one. A basemap
 * is a request from each reader's browser to a third party we would have
 * chosen for them, and it tells that party roughly where the data is.
 *
 * The key is asked for, and never written into the file. What the file holds
 * is a reference — the provider's default secret, or a `${secret:…}` a report
 * that bills a different account names, which this keeps without showing an
 * input for it — and BasemapKeys stores the value behind that reference on the
 * server. A key typed into the file itself would be in its history for ever.
 */
function BasemapFields({ map, onChange }: {
  map: TileMap
  onChange: (patch: Partial<TileMap>) => void
}) {
  const choice = basemapChoice(map)
  const styles = map.provider ? styleOptions(map.provider, map.style) : []

  return (
    <>
      <Field label="Basemap" required={false} help={basemapHelp(map)}>
        <Select data={BASEMAPS} value={choice} allowDeselect={false}
          data-testid="basemap-provider"
          onChange={(v) => onChange(switchBasemap((v ?? 'none') as BasemapChoice))} />
      </Field>

      {/* One option is not a choice, so OpenStreetMap shows none. */}
      {map.provider && styles.length > 1 && (
        <Field label="Style">
          <Select data={styles} value={map.style ?? defaultStyle(map.provider) ?? null}
            allowDeselect={false} data-testid="basemap-style"
            onChange={(v) => onChange({ style: v ?? undefined })} />
        </Field>
      )}

      {map.provider === 'mapbox' && <StudioStyle map={map} onChange={onChange} />}

      {choice === 'url' && (
        <>
          <Field label="Tile URL" help="An https XYZ template, with {z}, {x} and {y} in it.">
            <TextInput value={map.basemap ?? ''} data-testid="basemap-url"
              placeholder="https://tile.example.org/{z}/{x}/{y}.png"
              classNames={{ input: 'font-mono text-caption' }}
              onChange={(e) => onChange({
                // Empty stays empty rather than becoming absent, which would
                // switch the basemap off under the cursor. See switchBasemap.
                basemap: e.currentTarget.value,
              })} />
          </Field>
          <Field label="Attribution" help="Every tile source requires its credit line be shown.">
            <TextInput value={map.attribution ?? ''} placeholder="© OpenStreetMap contributors"
              onChange={(e) => onChange({ attribution: e.currentTarget.value || undefined })} />
          </Field>
        </>
      )}

      <BasemapKeys map={map} />
    </>
  )
}

/**
 * A style somebody made in Mapbox Studio, pasted as Studio gives it or typed
 * as `owner/style`. What is typed is held until it reads as a style, so a
 * half-pasted one is never drawn and the style before it stays until then;
 * cleared, the map goes back to a named style.
 */
function StudioStyle({ map, onChange }: {
  map: TileMap
  onChange: (patch: Partial<TileMap>) => void
}) {
  const own = map.style && studioStyle(map.style) ? map.style : ''
  const [typing, setTyping] = useState<string | null>(null)
  const shown = typing ?? own
  return (
    <Field label="Studio style" required={false}
      help="Paste the style URL from Studio’s Share menu, or type owner/style. A token in the URL is not kept.">
      <TextInput value={shown} data-testid="basemap-studio" placeholder="mapbox://styles/owner/style"
        classNames={{ input: 'font-mono text-caption' }}
        error={typing ? 'Not a Studio style yet: mapbox://styles/owner/style, or owner/style.' : undefined}
        onChange={(e) => {
          const text = e.currentTarget.value
          const id = studioStyle(text)
          setTyping(id || text.trim() === '' ? null : text)
          if (id) onChange({ style: id })
          else if (text.trim() === '' && own) onChange({ style: undefined })
        }} />
    </Field>
  )
}

/**
 * What the chosen basemap costs and whom it asks, said before it is chosen:
 * otherwise each of these is found out from a bill, a letter or a blocked key.
 */
function basemapHelp(map: TileMap): ReactNode {
  // A key in the file is a report billing another account, and it is the one
  // worth naming. The default is the secret every map naming none reads — in
  // this project's secrets, or the server's environment behind them.
  const from = (secret: string) => (map.key
    ? <><code className="font-mono text-caption">{map.key}</code>, named in the file</>
    : <>the secret <code className="font-mono text-caption">{secret}</code></>)

  switch (map.provider) {
    case 'self-hosted':
      return 'This server’s own map tiles, from the tile server its operator set up: no key, '
        + 'no third party in a reader’s browser, and printed under the map in PDFs too.'
    case 'openstreetmap':
      return 'Needs no key. Its tile policy forbids heavy use: right for a demo or a quiet '
        + 'internal report, wrong for an embedded one at volume.'
    case 'mapbox':
      return (
        <>
          Reads its token from {from(DEFAULT_KEY.mapbox ?? '')}. Every reader’s browser
          receives it, so it has to be a public{' '}
          <code className="font-mono text-caption">pk.</code> token.
        </>
      )
    case 'google':
      return (
        <>
          Reads its key from {from(DEFAULT_KEY.google ?? '')}, which every reader’s
          browser receives — restrict it to the Map Tiles API. Google’s terms forbid its map
          beside another provider’s, so every map in this report has to use Google Maps or
          none; saving refuses a mix.
        </>
      )
  }
  if (map.basemap !== undefined) {
    return (
      <>
        Any XYZ tile server — your own, or one not named here. A key goes in the url as{' '}
        <code className="font-mono text-caption">{'${secret:tiles-…}'}</code>, never as itself.
      </>
    )
  }
  return 'None draws the data on its own. Anything else has each reader’s browser ask a '
    + 'third party for tiles, which tells it roughly where the data is.'
}

const DIRECTIONS = [
  { value: 'asc', label: 'Ascending' },
  { value: 'desc', label: 'Descending' },
]

/** One key changed, the rest untouched. */
function replace(keys: Tile['sort'], at: number, key: NonNullable<Tile['sort']>[number]) {
  return (keys ?? []).map((k, i) => (i === at ? key : k))
}

function without(keys: Tile['sort'], at: number) {
  return (keys ?? []).filter((_, i) => i !== at)
}

/*
 * Where a map's outlines come from: the countries cronos carries, named by a
 * field of names or codes, or a field of GeoJSON for anything else. Countries
 * first, because a column of them is what most datasets have and GeoJSON is
 * what most do not. Lines need GeoJSON: a country is an area.
 */
function ShapeFields({ map, drawn, dimensions, onChange }: {
  map: TileMap
  drawn: string[]
  dimensions: FieldDef[]
  onChange: (patch: Partial<TileMap>) => void
}) {
  const [from, setFrom] = useState<'countries' | 'geometry'>(
    map.geometry || drawn.includes('line') ? 'geometry' : 'countries')
  const field = from === 'countries' ? map.countries : map.geometry
  return (
    <>
      <Field label="Outlines">
        <Select value={from} allowDeselect={false} data-testid="map-outlines"
          data={[
            { value: 'countries', label: 'Countries, by name or code', disabled: drawn.includes('line') },
            { value: 'geometry', label: 'A field of GeoJSON' },
          ]}
          onChange={(v) => {
            const next = v === 'geometry' ? 'geometry' : 'countries'
            setFrom(next)
            onChange(next === 'geometry'
              ? { geometry: map.countries, countries: undefined }
              : { countries: map.geometry, geometry: undefined })
          }} />
      </Field>
      <Field label={from === 'countries' ? 'Country' : 'Shapes'}
        help={from === 'countries'
          ? 'A field naming each row\'s country: France, FR or FRA. Names it cannot place are listed under the map.'
          : 'A field holding GeoJSON — ST_AsGeoJSON in PostGIS or DuckDB spatial. Regions and routes both read it.'}>
        <Select data={opts(dimensions)} value={field ?? null} allowDeselect={false}
          placeholder="Choose a field" data-testid="map-shapes-field"
          onChange={(v) => onChange(from === 'countries'
            ? { countries: v ?? undefined, geometry: undefined }
            : { geometry: v ?? undefined, countries: undefined })} />
      </Field>
    </>
  )
}

/** A text block: its words, and whether they head a section or note something. */
function TextInspector({ block, onChange }: { block: Tile; onChange: (patch: Partial<Tile>) => void }) {
  return (
    <div className="grid gap-4">
      <Field label="Set as">
        <Select allowDeselect={false} value={block.style ?? 'note'} data-testid="text-style"
          data={[{ value: 'heading', label: 'A heading over a section' }, { value: 'note', label: 'A note' }]}
          onChange={(v) => onChange({ style: v === 'heading' ? 'heading' : 'note' })} />
      </Field>
      <Field label="Text" help={block.style === 'heading' ? undefined : 'Line breaks are kept.'}>
        <Textarea autosize minRows={block.style === 'heading' ? 1 : 4} value={block.text ?? ''}
          data-testid="text-words" onChange={(e) => onChange({ text: e.currentTarget.value })} />
      </Field>
    </div>
  )
}
