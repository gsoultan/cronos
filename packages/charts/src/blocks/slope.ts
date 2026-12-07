import type { ChartBlock, Group } from '../types'
import { svg, n } from '../svg'
import { canvas, fit, label, measure, sized, type Measure } from '../frame'
import { chartPanel, host, nothing, PLOT_HEIGHT } from '../chart'
import { stands } from '../drill'
import { withTips, type Tips } from '../tip'

const PX = 12
/** The least room between two labels on one side, so neither covers the other. */
const LANE = 17
const DOT = 4.5
const TOP = 30

/**
 * A slope chart: each series' value in the first period and the last, joined
 * by a line — rising in blue, falling in red — with its name and figure at
 * both ends. Who grew and who shrank, and by how much against the others,
 * which a line through every period in between buries.
 *
 * The labels on each side keep their order and are pushed apart where two
 * values are close, so none covers another. On a narrow panel the names are
 * said once, on the right.
 */
export function slopeBlock(b: ChartBlock): HTMLElement {
  const panel = chartPanel(b.title)
  const groups = (b.groups ?? []).filter((g) => g.bars.length > 1)
  if (groups.length === 0) return nothing(panel)
  const tips = withTips(panel)
  const at = host(panel)
  sized(at, (width) => at.replaceChildren(draw(width, groups, measure(at), tips)))
  return panel
}

function draw(width: number, groups: Group[], m: Measure, tips: Tips): SVGSVGElement {
  const ends = (g: Group) => [g.bars[0]!, g.bars[g.bars.length - 1]!] as const
  const values = groups.flatMap((g) => ends(g).map((v) => v.value))
  const lo = Math.min(...values)
  const hi = Math.max(...values, lo + 1e-9)
  const both = width >= 520
  const widest = (xs: string[]) => Math.ceil(Math.max(0, ...xs.map((x) => m(x, PX))))
  const nameW = Math.min(widest(groups.map((g) => g.label)), width * (both ? 0.18 : 0.3))
  const sideW = (k: 0 | 1) => widest(groups.map((g) => ends(g)[k].formatted)) * 1.06 + 12 + DOT
  const left = sideW(0) + (both ? nameW + 6 : 0)
  const right = width - sideW(1) - nameW - 6
  const plotH = Math.max(PLOT_HEIGHT - TOP, groups.length * LANE)
  const y = (v: number) => TOP + plotH * (1 - (v - lo) / (hi - lo))

  const root = canvas(width, TOP + plotH + 8)
  const grid = svg('g', { class: 'gridlines' })
  const marks = svg('g', { class: 'marks' })
  const text = svg('g', { class: 'labels' })
  root.append(grid, marks, text)
  const [first, last] = ends(groups[0]!)
  for (const [x, said] of [[left, first.label], [right, last.label]] as const) {
    grid.append(svg('line', { class: 'gridline', x1: n(x), x2: n(x), y1: TOP - 8, y2: n(TOP + plotH + 4) }))
    text.append(label(x, 14, fit(said, width / 2 - 8, 11, m), 'tick year'))
  }

  const at = [0, 1].map((k) => spread(groups.map((g) => y(ends(g)[k as 0 | 1].value)), TOP + plotH))
  groups.forEach((g, i) => {
    const [a, b] = ends(g)
    const tone = b.value > a.value ? 'var(--cr-up)' : b.value < a.value ? 'var(--cr-down)' : 'var(--cr-ink-muted)'
    const change = a.value === 0 ? '' : ` (${b.value >= a.value ? '+' : ''}${Math.round(((b.value - a.value) / Math.abs(a.value)) * 1000) / 10}%)`
    const said = `${a.label} ${a.formatted} → ${b.label} ${b.formatted}${change}`
    const line = svg('line', { class: 'line', pathLength: 1, x1: n(left), y1: n(y(a.value)), x2: n(right), y2: n(y(b.value)) })
    line.style.stroke = tone
    tips.bind(line, g.label, said)
    marks.append(line)
    for (const [x, v] of [[left, a], [right, b]] as const) {
      const dot = svg('circle', { class: 'dot', part: 'dot', cx: n(x), cy: n(y(v.value)), r: DOT })
      dot.style.fill = tone
      tips.bind(dot, g.label, said)
      marks.append(stands(dot, v.label, g.label))
    }
    const ly = (k: number) => (at[k]?.[i] ?? 0) + 4
    text.append(label(left - DOT - 8, ly(0), a.formatted, 'value', 'end'),
      label(right + DOT + 8, ly(1), b.formatted, 'value', 'start'),
      label(right + sideW(1) + 6, ly(1), fit(g.label, nameW, PX, m), 'name', 'start'))
    if (both) text.append(label(left - sideW(0) - 6, ly(0), fit(g.label, nameW, PX, m), 'name', 'end'))
  })
  return root
}

/** Places wanted along one side, kept in order and at least a lane apart:
 *  pushed down past their neighbours, then back up from the bottom. */
function spread(want: number[], bottom: number): number[] {
  const order = want.map((_, i) => i).sort((p, q) => want[p]! - want[q]!)
  const out = [...want]
  let prev = -Infinity
  for (const i of order) prev = out[i] = Math.max(out[i]!, prev + LANE)
  let next = bottom + LANE
  for (const i of order.reverse()) next = out[i] = Math.min(out[i]!, next - LANE)
  return out
}
