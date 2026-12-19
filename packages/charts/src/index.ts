import { statBlock } from './blocks/stat'
import { barBlock } from './blocks/bar'
import { columnBlock } from './blocks/column'
import { radarBlock } from './blocks/radar'
import { bulletBlock } from './blocks/bullet'
import { histogramBlock } from './blocks/histogram'
import { boxplotBlock } from './blocks/boxplot'
import { candleBlock } from './blocks/candle'
import { sankeyBlock } from './blocks/sankey'
import { sunburstBlock } from './blocks/sunburst'
import { calendarBlock } from './blocks/calendar'
import { facetsBlock } from './blocks/facets'
import { lineBlock } from './blocks/line'
import { pieBlock } from './blocks/pie'
import { scatterBlock } from './blocks/scatter'
import { mapBlock } from './blocks/map'
import { comboBlock } from './blocks/combo'
import { timelineBlock } from './blocks/timeline'
import { dumbbellBlock } from './blocks/dumbbell'
import { varianceBlock } from './blocks/variance'
import { divergingBlock } from './blocks/diverging'
import { bumpBlock } from './blocks/bump'
import { slopeBlock } from './blocks/slope'
import { butterflyBlock } from './blocks/butterfly'
import { radialBlock } from './blocks/radial'
import { densityBlock } from './blocks/density'
import { violinBlock } from './blocks/violin'
import { beeswarmBlock } from './blocks/beeswarm'
import { ecdfBlock } from './blocks/ecdf'
import { dotplotBlock } from './blocks/dotplot'
import { mekkoBlock } from './blocks/mekko'
import { waffleBlock } from './blocks/waffle'
import { treeBlock } from './blocks/hierarchy'
import { funnelBlock } from './blocks/funnel'
import { waterfallBlock } from './blocks/waterfall'
import { heatmapBlock } from './blocks/heatmap'
import { gaugeBlock } from './blocks/gauge'
import { treemapBlock } from './blocks/treemap'
import { tableBlock } from './blocks/table'
import { textBlock } from './blocks/text'
import { unsupported } from './blocks/unsupported'
import { drillable } from './drill'
import { arrive } from './motion'
import type { Block, ChartBlock, DrawOptions } from './types'

/**
 * The chart renderers, as plain DOM.
 *
 * Framework-free and dependency-free on purpose. There were three renderers of
 * the same payload — the embed, the paginated typesetter, and the portal — and
 * the third drew one chart type out of fourteen, answering "line charts need a
 * newer portal" for a report the server had rendered perfectly. Three
 * implementations is how that happens: two of them get the attention and the
 * quiet one drifts.
 *
 * The typesetter cannot share this (it places marks the server arranged; see
 * internal/core/document/mark.go), but the two that draw in a browser can, and
 * now do.
 */
export function drawBlock(b: Block, opts: DrawOptions = {}): HTMLElement {
  const node = blockOf(b, opts)
  // On the block's own element, where it outranks the palette a stylesheet
  // gives the host: a report that chose its colours is drawn in them.
  opts.colors?.forEach((c, i) => node.style.setProperty(`--cr-series-${i + 1}`, c))
  return node
}

function blockOf(b: Block, opts: DrawOptions): HTMLElement {
  switch (b.kind) {
    case 'stat':
      return statBlock(b)
    case 'chart':
      return drawChart(b, opts)
    case 'table':
      return tableBlock(b)
    case 'text':
      return textBlock(b)
    default:
      // A block kind a host's pinned copy has never heard of is a normal
      // condition, not a bug: the server and the viewers ship separately.
      return unsupported('This block needs a newer viewer')
  }
}

/**
 * The chart type is an open set the server grows, so this switch has a default
 * for the same reason the one above does.
 */
export function drawChart(b: ChartBlock, opts: DrawOptions = {}): HTMLElement {
  const panel = b.chart === 'map' ? mapBlock(b, opts) : drillable(chartOf(b, opts), b, opts)
  // The author's width, where they gave one, over the chart's own: most take
  // the row and a pie or a gauge shares it.
  if (b.width) panel.classList.toggle('wide', b.width === 'full')
  return opts.still || b.chart === 'map' ? panel : arrive(panel)
}

function chartOf(b: ChartBlock, opts: DrawOptions): HTMLElement {
  if (b.facets && (b.groups?.length ?? 0) > 1 && ['line', 'area', 'column'].includes(b.chart)) {
    return facetsBlock(b)
  }
  switch (b.chart) {
    case 'bar':
    // A lollipop is a bar chart drawn as stems and dots.
    case 'lollipop':
      return barBlock(b)
    case 'column':
      return columnBlock(b)
    case 'line':
    // A control chart is a line with its band behind it and the points
    // beyond the band in red, both drawn by the line when it has them.
    case 'control':
      return lineBlock(b, false)
    case 'area':
      return lineBlock(b, true)
    case 'pie':
      return pieBlock(b, false)
    case 'donut':
      return pieBlock(b, true)
    case 'scatter':
    case 'bubble':
      return scatterBlock(b)
    case 'map':
      return mapBlock(b, opts)
    case 'combo':
    // A Pareto chart is a combo the engine worked out: columns largest
    // first, and their running share as a line on a scale to 100%.
    case 'pareto':
      return comboBlock(b)
    case 'funnel':
      return funnelBlock(b)
    case 'waterfall':
      return waterfallBlock(b)
    // A cohort chart is a heatmap the engine worked out: a row per cohort,
    // its size first and then the share of it left in each period.
    case 'cohort':
    case 'heatmap':
      return heatmapBlock(b)
    case 'gauge':
      return gaugeBlock(b)
    case 'treemap':
      return treemapBlock(b)
    case 'radar':
      return radarBlock(b)
    case 'bullet':
      return bulletBlock(b)
    case 'histogram':
      return histogramBlock(b)
    case 'candlestick':
      return candleBlock(b)
    case 'boxplot':
      return boxplotBlock(b)
    case 'sankey':
      return sankeyBlock(b)
    case 'sunburst':
      return sunburstBlock(b)
    case 'calendar':
      return calendarBlock(b)
    case 'timeline':
      return timelineBlock(b)
    case 'dumbbell':
      return dumbbellBlock(b)
    case 'variance':
      return varianceBlock(b)
    case 'diverging':
      return divergingBlock(b)
    case 'tree':
      return treeBlock(b)
    case 'waffle':
      return waffleBlock(b)
    case 'marimekko':
      return mekkoBlock(b)
    case 'bump':
      return bumpBlock(b)
    case 'slope':
      return slopeBlock(b)
    case 'butterfly':
      return butterflyBlock(b)
    case 'radial':
      return radialBlock(b)
    // A ridgeline is the same curves, a row each.
    case 'density':
    case 'ridgeline':
      return densityBlock(b)
    case 'violin':
      return violinBlock(b)
    case 'beeswarm':
      return beeswarmBlock(b)
    case 'ecdf':
      return ecdfBlock(b)
    case 'dotplot':
      return dotplotBlock(b)
    default:
      return unsupported(`${b.chart} charts need a newer viewer`)
  }
}

export { filterBar } from './filters'
export { describeArea } from './map/sets'
export { unaffectedNote } from './coverage'
export { el, fill } from './dom'
export { css, documentCss, LAYER } from './styles'
export { rootTiles } from './map/rooted'
export type {
  Arc, Axis, Bar, Bin, Block, Bounds, Box, Bullet, Candle, Cell, Day, Sankey, SankeyLink, SankeyNode, Cells, ChartBlock, Coverage, Credit, Delta, DrawOptions, Goal,
  ChartPick, FilterDef, FilterValues, FrameMark, Frames, Gauge, GeoMap, Group, LegendStop, MapArea, MapDetail, MapKey, MapPick,
  MapViewAsk, MapViewer, Marker, MarkRows, RowsAsk, RowsReader, Drill, Point, Rect, RefLine, ReportPayload, Shape, Span, Stage, StatBlock, Variance, Divergence, DivPart, Level, Quadrants, Step, TableBlock, TableColumn,
  TextBlock, Tick, Tiles, Track,
} from './types'
