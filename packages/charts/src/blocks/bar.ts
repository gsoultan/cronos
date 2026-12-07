import type { Bar, ChartBlock, Group } from '../types'
import { svg, n } from '../svg'
import { bar, canvas, fit, label, measure, sized, type Measure } from '../frame'
import { chartPanel, host, hue, nothing } from '../chart'
import { legend } from '../legend'
import { withTips, type Tips } from '../tip'
import { stands } from '../drill'

const LABEL_PX = 12

/**
 * A horizontal bar chart: a category down the left, its bar, and its value
 * at the bar's end.
 *
 * No value axis. The number beside each bar is the one the engine formatted,
 * so a scale under the bars would only restate it less exactly; the bars rank
 * and the labels state. Where the data goes below nothing, a line marks zero
 * and those bars grow left from it — a bar drawn against the largest value
 * only, as these were, drew a loss as a two-pixel sliver.
 *
 * Stacked, a bucket's parts sit end to end with the surface showing between
 * them, positive parts to the right of zero and negative ones to the left;
 * grouped, each series gets a thinner bar of its own under the bucket.
 * Stacked to a whole, each part is its share of the parts on show, and the
 * total beside the stack is said only while every series is showing.
 *
 * A lollipop is the same chart with less ink: each bar a thin stem from
 * nothing and a dot at its value, for a long ranked list where twenty solid
 * bars read as a wall. It never stacks.
 */
export function barBlock(b: ChartBlock): HTMLElement {
  const panel = chartPanel(b.title)
  const groups: Group[] = b.groups ?? [{ label: b.title, slot: 0, bars: b.series ?? [] }]
  const buckets = groups[0]?.bars ?? []
  if (buckets.length === 0) return nothing(panel)

  const tips = withTips(panel)
  const at = host(panel)
  const shown = groups.map(() => true)
  const redraw = sized(at, (width) => {
    const svgEl = draw(width, b, groups, shown, measure(at), tips)
    at.replaceChildren(svgEl)
  })
  const key = legend(groups, (i, on) => { shown[i] = on; redraw() })
  if (key) panel.append(key)
  return panel
}

function draw(width: number, b: ChartBlock, groups: Group[], shown: boolean[], m: Measure,
  tips: Tips): SVGSVGElement {
  const live = groups.filter((_, i) => shown[i])
  const buckets = groups[0]?.bars ?? []
  const lolly = b.chart === 'lollipop'
  const stacked = !lolly && !!b.stacked && groups.length > 1
  const size = (i: number): Size => {
    if (!b.percent) return (v) => v.value
    const whole = live.reduce((sum, g) => sum + Math.abs(g.bars[i]?.value ?? 0), 0)
    return (v) => (whole > 0 ? v.value / whole : 0)
  }
  const lanes = stacked ? 1 : Math.max(live.length, 1)
  const thick = lanes > 1 ? 12 : 20
  const row = lanes * thick + (lanes - 1) * 3 + 12
  const height = buckets.length * row + 4

  // Where nothing is, and how far a unit reaches, across the room left once
  // the names and the numbers have theirs.
  const ends = buckets.flatMap((_, i) => stacked ? stackEnds(live, i, size(i)) : live.map((g) => g.bars[i]?.value ?? 0))
  const lo = Math.min(0, ...ends)
  const hi = Math.max(0, ...ends, lo === 0 ? 1e-9 : 0)
  const values = stacked ? (b.totals ?? []).map((t) => t.formatted) : live.flatMap((g) => g.bars.map((x) => x.formatted))
  const valueW = Math.ceil(Math.max(0, ...values.map((v) => m(v, LABEL_PX)))) + 8
  const nameW = Math.min(Math.ceil(Math.max(0, ...buckets.map((x) => m(x.label, LABEL_PX)))), width * 0.36)
  const x0 = nameW + 12 + (lo < 0 ? valueW : 0)
  // A lollipop's dot reaches its radius past its value.
  const head = lolly ? thick / 2 - 2 : 0
  const span = Math.max(1, width - x0 - valueW - head)
  const x = (v: number) => x0 + ((v - lo) / (hi - lo)) * span

  const root = canvas(width, height)
  const marks = svg('g', { class: 'marks' })
  const text = svg('g', { class: 'labels' })
  root.append(marks, text)
  if (lo < 0) root.prepend(svg('line', { class: 'gridline zero', x1: n(x(0)), x2: n(x(0)), y1: 0, y2: height }))

  buckets.forEach((bucket, i) => {
    const top = i * row + 6
    text.append(label(0, top + (row - 12) / 2 + 4, fit(bucket.label, nameW, LABEL_PX, m), 'name', 'start'))
    if (stacked) {
      stack(marks, live, i, top, thick, x, tips, bucket.label, size(i), !!b.percent)
      // Past whichever end the stack reaches on the total's side: parts
      // either side of nothing can net to a value inside the stack.
      const total = b.totals?.[i]
      const [up, down] = stackEnds(live, i, size(i))
      if (total && live.length === groups.length) {
        value(text, x, total.value < 0 && !b.percent ? (down ?? 0) : (up ?? 0), total.formatted, top + thick / 2)
      }
      return
    }
    live.forEach((g, k) => {
      const v = g.bars[i]
      if (!v) return
      const y = top + k * (thick + 3)
      const name = live.length > 1 ? `${g.label} · ${bucket.label}` : bucket.label
      const series = b.groups ? g.label : undefined
      if (lolly) {
        const mid = y + thick / 2
        mark(marks, x(Math.min(0, v.value)), mid - 1, Math.abs(x(v.value) - x(0)), 2, v.value, g.slot, tips, name, v, 0)
        const dot = svg('circle', { class: 'dot lolly', part: 'dot', cx: n(x(v.value)), cy: n(mid), r: head })
        dot.style.fill = hue(g.slot)
        tips.bind(dot, name, v.formatted)
        marks.append(stands(dot, bucket.label, series))
      } else {
        stands(mark(marks, x(Math.min(0, v.value)), y, Math.abs(x(v.value) - x(0)), thick, v.value, g.slot, tips,
          name, v), bucket.label, series)
      }
      value(text, x, v.value, v.formatted, y + thick / 2, head)
    })
  })
  return root
}

/** How long a part is drawn: its value, or its share of its bucket. */
type Size = (v: Bar) => number

/** The ends a bucket's stack reaches, either side of nothing. */
function stackEnds(groups: Group[], i: number, size: Size): number[] {
  let up = 0
  let down = 0
  for (const g of groups) {
    const v = g.bars[i]
    const s = v ? size(v) : 0
    if (s >= 0) up += s
    else down += s
  }
  return [up, down]
}

/** One bucket's parts, end to end outward from nothing. */
function stack(into: SVGGElement, groups: Group[], i: number, top: number, thick: number,
  x: (v: number) => number, tips: Tips, bucket: string, size: Size, percent: boolean) {
  let up = 0
  let down = 0
  for (const g of groups) {
    const v = g.bars[i]
    if (!v || v.value === 0) continue
    const s = size(v)
    const from = s >= 0 ? up : down + s
    if (s >= 0) up += s
    else down += s
    // Square between parts, with a pixel of surface either side: two fills
    // that touch read as one fill.
    const left = x(from) + 1
    const w = Math.abs(x(from + Math.abs(s)) - x(from)) - 2
    const said = percent ? { ...v, formatted: `${v.formatted} · ${Math.round(s * 1000) / 10}%` } : v
    stands(mark(into, left, top, w, thick, s, g.slot, tips, `${g.label} · ${bucket}`, said, 1), bucket, g.label)
  }
}

function mark(into: SVGGElement, x: number, y: number, w: number, h: number, v: number, slot: number,
  tips: Tips, name: string, datum: Bar, radius = 4): SVGPathElement {
  // A value of nothing still shows, as a sliver: a bar that is not there
  // reads as a row that was filtered out.
  const path = svg('path', { class: v < 0 ? 'fill neg' : 'fill', part: 'bar', d: bar(x, y, Math.max(w, 2), h, v < 0 ? 'left' : 'right', radius) })
  path.style.fill = hue(slot)
  tips.bind(path, name, datum.formatted)
  into.append(path)
  return path
}

/** A bar's number, just past its end: right of a gain, left of a loss. */
function value(into: SVGGElement, x: (v: number) => number, v: number, text: string, mid: number, pad = 0) {
  into.append(v < 0
    ? label(x(v) - 6 - pad, mid + 4, text, 'value', 'end')
    : label(x(v) + 6 + pad, mid + 4, text, 'value', 'start'))
}
