import type { Axis, ChartBlock, Variance } from '../types'
import { svg, n } from '../svg'
import { bar, canvas, fit, label, measure, sized, type Measure } from '../frame'
import { thin, TICK_PX } from '../axes'
import { chartPanel, host, nothing } from '../chart'
import { el } from '../dom'
import { stands } from '../drill'
import { withTips, type Tips } from '../tip'

const LABEL_PX = 12
const ROW = 30
const BAR = 16
/** Between a bar's end and the words past it. */
const GAP = 6

/**
 * A variance: each category's gap from its plan, as a bar from nothing — to
 * the right where it came in over plan, to the left where under — blue where
 * that is good news and red where it is not, with the gap and its share of
 * the plan past the bar's end. The budget review's question, which a pair of
 * bars a row leaves the reader to subtract.
 *
 * Rows come in the order the report sorts them, which for a P&L is the order
 * it is read in; the scale is shared and drawn along the bottom.
 */
export function varianceBlock(b: ChartBlock): HTMLElement {
  const panel = chartPanel(b.title)
  const rows = b.variances ?? []
  const x = b.xAxis
  if (!x || rows.length === 0) return nothing(panel)

  const tips = withTips(panel)
  const at = host(panel)
  let entered = false
  sized(at, (width) => {
    const root = draw(width, rows, x, b.ends ?? [], measure(at), tips)
    if (!entered) root.classList.add('enter')
    entered = true
    at.replaceChildren(root)
  })
  const [plan] = b.ends ?? []
  if (plan) {
    panel.append(el('div', { class: 'legend', part: 'legend' },
      el('span', { class: 'key' }, el('i', { class: 'swatch gap-good' }), `Better than ${plan}`),
      el('span', { class: 'key' }, el('i', { class: 'swatch gap-bad' }), `Worse than ${plan}`)))
  }
  return panel
}

/** What a row says past its bar: the gap, and its share of the plan. */
function words(r: Variance): string {
  return r.share ? `${r.gapSaid} (${r.share})` : r.gapSaid
}

function draw(width: number, rows: Variance[], axis: Axis, ends: string[], m: Measure, tips: Tips): SVGSVGElement {
  const said = rows.map(words)
  const wordW = Math.min(Math.ceil(Math.max(...said.map((w) => m(w, LABEL_PX)))) + GAP + 2, width * 0.22)
  const nameW = Math.min(Math.ceil(Math.max(...rows.map((r) => m(r.label, LABEL_PX)))), width * 0.28)
  // Room for words on each side a gap runs to: a shortfall's sit left of it.
  const x0 = nameW + 12 + (rows.some((r) => r.gap < 0) ? wordW : 0)
  const span = Math.max(1, width - x0 - (rows.some((r) => r.gap > 0) ? wordW : 8))
  const x = (v: number) => x0 + span * (axis.max === axis.min ? 0.5 : (v - axis.min) / (axis.max - axis.min))
  const floor = rows.length * ROW
  const height = floor + 22

  const root = canvas(width, height)
  const grid = svg('g', { class: 'gridlines' })
  const marks = svg('g', { class: 'marks' })
  const text = svg('g', { class: 'labels' })
  root.append(grid, marks, text)

  const room = span / Math.max(axis.ticks.length - 1, 1)
  const every = thin(Math.max(0, ...axis.ticks.map((t) => m(t.label, TICK_PX))), room)
  axis.ticks.forEach((t, i) => {
    const at = x0 + span * t.at
    grid.append(svg('line', { class: 'gridline', x1: n(at), x2: n(at), y1: 0, y2: n(floor) }))
    if (i % every === 0) text.append(label(at, floor + 16, t.label, 'tick'))
  })
  const zero = x(0)
  grid.append(svg('line', { class: 'gridline zero', x1: n(zero), x2: n(zero), y1: 0, y2: n(floor) }))

  const [planName, actualName] = ends
  rows.forEach((r, i) => {
    const mid = i * ROW + ROW / 2
    text.append(label(0, mid + 4, fit(r.label, nameW, LABEL_PX, m), 'name', 'start'))
    const end = x(r.gap)
    const left = Math.min(zero, end)
    // A sliver at least: a gap of nothing is a row on plan, not a missing one.
    const w = Math.max(Math.abs(end - zero), 1.5)
    const mark = svg('path', {
      class: `gap ${r.good ? 'gap-good' : 'gap-bad'}`, part: 'bar',
      d: bar(left, mid - BAR / 2, w, BAR, r.gap < 0 ? 'left' : 'right', 3),
    })
    tips.bind(mark, r.label, `${planName ?? 'Plan'} ${r.planSaid} → ${actualName ?? 'Actual'} ${r.actualSaid}: ${words(r)}`)
    stands(mark, r.label)
    marks.append(mark)
    const say = said[i] ?? ''
    if (r.gap < 0) {
      text.append(label(left - GAP, mid + 4, fit(say, left - nameW - 14, LABEL_PX, m), 'value', 'end'))
    } else {
      const from = left + w + GAP
      text.append(label(from, mid + 4, fit(say, width - from - 2, LABEL_PX, m), 'value', 'start'))
    }
  })
  return root
}
