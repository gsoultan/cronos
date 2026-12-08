import type { ChartBlock } from '../types'
import { svg, n } from '../svg'
import { cartesian } from '../axes'
import { measure, sized } from '../frame'
import { chartPanel, host, hue, nothing, PLOT_HEIGHT } from '../chart'
import { stands } from '../drill'
import { withTips } from '../tip'
import { spreadSaid } from './curve'

/**
 * A beeswarm: each category's rows as dots up the scale a box plot stands on,
 * pushed out either side of its column's middle where they would overlap, so
 * the swarm is as wide as the rows are thick — and its median a short rule
 * across them. A dot is a row where a category has a hundred or fewer, and a
 * hundredth of its rows where it has more, which the tooltip says.
 */
export function beeswarmBlock(b: ChartBlock): HTMLElement {
  const panel = chartPanel(b.title)
  const spreads = b.spreads ?? []
  const y = b.yAxis
  if (!y || spreads.length === 0) return nothing(panel)

  const tips = withTips(panel)
  const at = host(panel)
  sized(at, (width) => {
    const c = cartesian({ width, height: PLOT_HEIGHT, m: measure(at), y,
      categories: spreads.map((s) => s.label || b.title), references: b.references })
    spreads.forEach((s, i) => {
      const band = c.band(i)
      const mid = band.x + band.w / 2
      const half = band.w * 0.45
      const dots = s.dots ?? []
      const ys = dots.map((d) => c.y(d.at))
      // Smaller dots where a crowd has no room for these.
      let r = Math.max(2, Math.min(3.5, half / 9))
      let xs = swarm(ys, r, half)
      for (let t = 0; t < 4 && xs.some(Number.isNaN); t++) xs = swarm(ys, (r *= 0.8), half)
      const g = svg('g', { class: 'swarm' })
      xs.forEach((dx, k) => {
        const dot = svg('circle', { class: 'dot', cx: n(mid + (dx || 0)), cy: n(ys[k]!), r })
        dot.style.fill = hue(0)
        g.append(dot)
      })
      const w = Math.min(half, 28)
      const m = c.y(s.median)
      g.append(svg('line', { class: 'swarm-median', x1: n(mid - w), x2: n(mid + w), y1: n(m), y2: n(m) }))
      const each = dots.length < s.n ? ` · a dot a hundredth of them` : ''
      tips.bind(g, s.label || 'Every row', spreadSaid(s) + each)
      if (s.label) stands(g, s.label)
      c.marks.append(g)
    })
    c.nameReferences()
    at.replaceChildren(c.svg)
  })
  return panel
}

/**
 * Each dot as near its column's middle as it can sit without touching one
 * already placed, either side in turn, never further out than `half`: the
 * offsets from the middle, in the order given, and NaN for a dot that found
 * no room.
 */
export function swarm(ys: number[], r: number, half: number): number[] {
  const xs: number[] = []
  const gap = 2.1 * r
  ys.forEach((y, k) => {
    let dx = 0
    for (let step = 0; ; step++) {
      dx = Math.ceil(step / 2) * r * 0.9 * (step % 2 ? -1 : 1)
      if (Math.abs(dx) > half) { dx = NaN; break }
      if (xs.every((x, j) => Number.isNaN(x) || Math.hypot(x - dx, ys[j]! - y) >= gap)) break
    }
    xs[k] = dx
  })
  return xs
}
