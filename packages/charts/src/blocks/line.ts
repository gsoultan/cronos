import type { Bar, ChartBlock, Group } from '../types'
import { svg, n } from '../svg'
import { cartesian, type Cartesian } from '../axes'
import { measure, sized, uid } from '../frame'
import { chartPanel, host, hue, nothing, PLOT_HEIGHT } from '../chart'
import { legend } from '../legend'
import { withTips, type Tips } from '../tip'
import { stands } from '../drill'
import { monotone } from './curve'

/** Past this many points a series is a line, not a line of dots. */
const MARKED = 24

/**
 * A line or area chart.
 *
 * Each point sits in the middle of its category's band, as a column would, so
 * the first and last labels have the room the others have rather than hanging
 * off the plot's edges. A dot marks each point while there are few enough to
 * count; past that the crosshair is what answers "what was March", for every
 * series at once.
 *
 * An area fades toward its floor, so a second series behind it still shows
 * through; stacked, each band is solid and sits on the ones below it.
 */
export function lineBlock(b: ChartBlock, area: boolean, height = PLOT_HEIGHT): HTMLElement {
  const panel = chartPanel(b.title)
  const y = b.yAxis
  const groups: Group[] = b.groups ?? [{ label: b.title, slot: 0, bars: b.series ?? [] }]
  const buckets = groups[0]?.bars ?? []
  if (!y || buckets.length === 0) return nothing(panel)

  const tips = withTips(panel)
  const at = host(panel)
  const shown = groups.map(() => true)
  const draw = (width: number) => {
    // A forecast's periods follow the data's along the same axis.
    const ahead = b.forecast?.ahead ?? []
    const labels = [...buckets.map((x) => x.label), ...ahead.map((a) => a.label)]
    const c = cartesian({ width, height, m: measure(at), y, categories: labels, references: b.references })
    const all = labels.map((_, i) => c.band(i).x + c.band(i).w / 2)
    const xs = all.slice(0, buckets.length)
    const floors = buckets.map(() => 0)
    band(c, b)
    forecast(c, b, all, hue(groups[0]?.slot ?? 0), tips)
    const tops = groups.map((g, k) => {
      if (!shown[k]) return []
      const base = [...floors]
      const top = g.bars.map((bar, i) => (b.stacked ? (floors[i] = (floors[i] ?? 0) + bar.value) : bar.value))
      series(c, g, top.map((v, i) => [xs[i] ?? 0, c.y(v)]), area, b.stacked ? base : null, buckets.length,
        c.y(Math.max(y.min, 0)), !!b.groups, b.step ? 'step' : b.smooth ? 'smooth' : 'straight')
      return top
    })
    signals(c, b, xs, buckets)
    // A small multiple is one series' chart, so its crosshair stands for that
    // series as well as the category under it.
    crosshair(c, xs, groups, tops, buckets, tips, b.groups && groups.length === 1 ? groups[0]?.label : undefined)
    c.nameReferences()
    at.replaceChildren(c.svg)
  }
  const redraw = sized(at, draw)
  const key = legend(groups, (i, on) => { shown[i] = on; redraw() })
  if (key) panel.append(key)
  return panel
}

/** One series: its band or fade, its line, and its dots while they count. */
function series(c: Cartesian, g: Group, pts: [number, number][], area: boolean,
  floors: number[] | null, count: number, zero: number, split: boolean, shape: Shape = 'straight') {
  const colour = hue(g.slot)
  const path = traced(pts, shape)
  if (area) {
    // Down to the stack below, or to nothing — which is the axis' floor
    // unless the data runs below it. A stack's floor is the line below,
    // drawn the same way and traced back.
    const below = floors?.map((v, i): [number, number] => [pts[i]?.[0] ?? 0, c.y(v)])
    const floor = below
      ? traced(below, shape, true)
      : `L${n(pts[pts.length - 1]?.[0] ?? 0)} ${n(zero)}L${n(pts[0]?.[0] ?? 0)} ${n(zero)}`
    const shade = svg('path', { class: floors ? 'area stacked' : 'area', part: 'area', d: `${path}${floor}Z` })
    if (floors) shade.style.fill = colour
    else shade.style.fill = `url(#${fade(c, colour)})`
    c.marks.append(shade)
  }
  for (const [x, y] of pts) c.hold(x - 4, y - 4, 8, 8)
  const line = svg('path', { class: 'line', part: 'line', d: path, pathLength: 1 })
  line.style.stroke = colour
  c.marks.append(line)
  if (count > MARKED) return
  pts.forEach(([x, y], i) => {
    const dot = svg('circle', { class: 'point', cx: n(x), cy: n(y), r: 3.5 })
    dot.style.fill = colour
    c.marks.append(stands(dot, g.bars[i]?.label, split ? g.label : undefined))
  })
}

/**
 * A line's forecast, behind the line: the range the periods ahead are likely
 * to fall in, widening from the last point drawn; the trend dashed along the
 * data and on through them; and a hollow dot at each period ahead whose
 * tooltip says the forecast and its range.
 */
function forecast(c: Cartesian, b: ChartBlock, xs: number[], colour: string, tips: Tips) {
  const f = b.forecast
  const last = b.series?.[b.series.length - 1]
  if (!f || !last || f.ahead.length === 0) return
  const drawn = f.fit.length
  const x = (i: number) => n(xs[i] ?? 0)
  const from = `${x(drawn - 1)} ${n(c.y(last.value))}`
  const high = f.ahead.map((a, k) => `L${x(drawn + k)} ${n(c.y(a.high))}`).join('')
  const low = f.ahead.map((a, k) => `L${x(drawn + k)} ${n(c.y(a.low))}`).reverse().join('')
  const range = svg('path', { class: 'forecast-range', part: 'forecast', d: `M${from}${high}${low}Z` })
  range.style.fill = colour
  const trend = [...f.fit.map((p) => p.value), ...f.ahead.map((a) => a.value)]
    .map((v, i) => `${i ? 'L' : 'M'}${x(i)} ${n(c.y(v))}`).join('')
  const dashed = svg('path', { class: 'forecast-trend', part: 'forecast', d: trend })
  dashed.style.stroke = colour
  c.marks.append(range, dashed)
  f.ahead.forEach((a, k) => {
    const dot = svg('circle', { class: 'forecast-point', cx: x(drawn + k), cy: n(c.y(a.value)), r: 4 })
    dot.style.stroke = colour
    tips.bind(dot, `${a.label} · forecast`, `${a.formatted} (${a.lowSaid} to ${a.highSaid})`)
    c.marks.append(dot)
  })
}

/** A control chart's band, behind everything: where the process is expected
 *  to stay, from its lower limit, or the floor where it has none, to its upper. */
function band(c: Cartesian, b: ChartBlock) {
  const l = b.limits
  if (!l || !b.yAxis) return
  const top = c.y(l.upper)
  const bottom = c.y(l.lower ?? b.yAxis.min)
  c.marks.append(svg('rect', { class: 'limits', part: 'limits', x: c.plot.x, y: n(top),
    width: n(c.plot.w), height: n(Math.max(bottom - top, 0)) }))
}

/** A control chart's points beyond its limits, ringed in red over the line:
 *  the ones worth a question, drawn however many points there are. */
function signals(c: Cartesian, b: ChartBlock, xs: number[], buckets: Bar[]) {
  for (const i of b.outside ?? []) {
    const bar = buckets[i]
    if (!bar) continue
    const dot = svg('circle', { class: 'point signal', cx: n(xs[i] ?? 0), cy: n(c.y(bar.value)), r: 5 })
    c.marks.append(stands(dot, bar.label))
  }
}

/** A vertical fade in a series' colour, from the line down to nothing. */
function fade(c: Cartesian, colour: string): string {
  const id = uid('fade')
  const stop = (offset: number, opacity: number) => {
    const s = svg('stop', { offset })
    s.style.stopColor = colour
    s.style.stopOpacity = String(opacity)
    return s
  }
  c.svg.prepend(svg('defs', {}, svg('linearGradient', { id, x1: 0, y1: 0, x2: 0, y2: 1 }, stop(0, 0.28), stop(1, 0.02))))
  return id
}

/** Points held level to each next one's x before rising or falling to it. */
function stepped(pts: [number, number][]): [number, number][] {
  return pts.flatMap((p, i): [number, number][] => {
    const before = pts[i - 1]
    return before ? [[p[0], before[1]], p] : [p]
  })
}

/** How a series runs from point to point: straight, held to the next point
 *  then rising or falling, or curved without overshooting either. */
type Shape = 'straight' | 'step' | 'smooth'

/** A series' path through its points, drawn in its shape. `back` traces it
 *  from the last point to the first, carrying on from a path already drawn,
 *  as an area's floor does: the same line, so a stack's bands meet. */
function traced(points: [number, number][], shape: Shape, back = false): string {
  const start = back ? 'L' : 'M'
  if (shape === 'smooth') return monotone(back ? [...points].reverse() : points, start)
  const drawn = shape === 'step' ? stepped(points) : points
  return trace(back ? [...drawn].reverse() : drawn, start)
}

function trace(points: [number, number][], start: 'M' | 'L' = 'M'): string {
  return points.map(([x, y], i) => `${i ? 'L' : start}${n(x)} ${n(y)}`).join('')
}

/**
 * A vertical rule that follows the pointer to the nearest category, a dot on
 * every series there, and a tooltip reading all of them beside their colours.
 *
 * One target over the whole plot rather than one per point: a point on a line
 * has no area to hover, and the question a line chart is asked is "what was
 * every series then", not "what was this dot".
 */
function crosshair(c: Cartesian, xs: number[], groups: Group[], tops: number[][], buckets: Bar[], tips: Tips,
  only?: string) {
  const { x, y, w, h } = c.plot
  const rule = svg('line', { class: 'rule', x1: 0, x2: 0, y1: y, y2: n(y + h), visibility: 'hidden' })
  const focus = svg('g', { class: 'focus' })
  const hit = svg('rect', { class: 'hit', x, y, width: n(w), height: n(h) })
  c.svg.append(rule, focus, hit)

  hit.addEventListener('pointermove', (e) => {
    const box = c.svg.getBoundingClientRect()
    const px = e.clientX - box.left
    let i = 0
    xs.forEach((at, k) => { if (Math.abs(at - px) < Math.abs((xs[i] ?? 0) - px)) i = k })
    const at = n(xs[i] ?? 0)
    rule.setAttribute('x1', at)
    rule.setAttribute('x2', at)
    rule.setAttribute('visibility', 'visible')
    // What a click here means: the category under the rule.
    const under = buckets[i]
    if (under) stands(hit, under.label, only)
    focus.replaceChildren(...groups.flatMap((g, k) => {
      const v = tops[k]?.[i]
      if (v === undefined) return []
      const dot = svg('circle', { class: 'point on', cx: at, cy: n(c.y(v)), r: 5 })
      dot.style.fill = hue(g.slot)
      return [dot]
    }))
    const rows = groups.flatMap((g, k) => (tops[k]?.length
      ? [{ colour: hue(g.slot), label: g.label, value: g.bars[i]?.formatted ?? '—' }] : []))
    tips.show(e, buckets[i]?.label ?? '', rows.length === 1 ? rows[0]?.value : undefined,
      rows.length > 1 ? rows : undefined)
  })
  hit.addEventListener('pointerleave', () => {
    rule.setAttribute('visibility', 'hidden')
    focus.replaceChildren()
    tips.hide()
  })
}
