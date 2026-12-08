import type { Axis, ChartBlock, Spread } from '../types'
import { svg, n } from '../svg'
import { cartesian } from '../axes'
import { measure, sized } from '../frame'
import { chartPanel, host, hue, nothing, PLOT_HEIGHT } from '../chart'
import { legend } from '../legend'
import { withTips } from '../tip'
import { spreadSaid } from './curve'

/**
 * A cumulative share: for each category, the share of its rows at or below
 * each value along the number's scale — a line flat where no row falls,
 * rising through each one, from none on the left to all on the right. Where a
 * quarter, a half, nine in ten of the rows are is read straight off the
 * scale up the left, and categories compare without bins or smoothing: the
 * line further right is the one whose rows run higher.
 *
 * A rise is a row where a category has a hundred or fewer, and a hundredth of
 * them, climbing across the values they span, where it has more.
 */
export function ecdfBlock(b: ChartBlock): HTMLElement {
  const panel = chartPanel(b.title)
  const spreads = b.spreads ?? []
  const x = b.xAxis
  const y = b.yAxis
  if (!x || !y || spreads.length === 0) return nothing(panel)

  const tips = withTips(panel)
  const at = host(panel)
  sized(at, (width) => {
    const c = cartesian({ width, height: PLOT_HEIGHT, m: measure(at), y, x })
    // Back to front, the first category drawn over the others.
    for (let i = spreads.length - 1; i >= 0; i--) {
      const s = spreads[i]!
      const d = risePath(s, x, c.x, c.y, c.plot.x, c.plot.x + c.plot.w)
      if (!d) continue
      const g = svg('g', { class: 'ecdf' })
      const line = svg('path', { class: 'line', part: 'line', d, pathLength: 1 })
      line.style.stroke = hue(i)
      g.append(line, svg('path', { class: 'ecdf-hit', d }))
      tips.bind(g, s.label || b.title, spreadSaid(s))
      c.marks.append(g)
    }
    at.replaceChildren(c.svg)
  })
  if (spreads.length < 2) return panel
  const key = legend(spreads.map((s, slot) => ({ label: s.label, slot })))
  if (key) panel.append(key)
  return panel
}

/** A category's line: along the floor from the left edge, across and up each
 *  rise, then along the top to the right edge. */
export function risePath(s: Spread, a: Axis, x: (v: number) => number, y: (v: number) => number, left: number, right: number): string {
  const rises = s.rises ?? []
  if (rises.length === 0 || a.max <= a.min) return ''
  let below = 0
  let d = `M${n(left)} ${n(y(0))}`
  for (const r of rises) {
    d += `L${n(x(r.from))} ${n(y(below))}L${n(x(r.to))} ${n(y(r.share))}`
    below = r.share
  }
  return `${d}L${n(right)} ${n(y(below))}`
}
