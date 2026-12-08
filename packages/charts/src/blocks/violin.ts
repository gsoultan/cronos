import type { ChartBlock } from '../types'
import { svg, n } from '../svg'
import { cartesian } from '../axes'
import { measure, sized } from '../frame'
import { chartPanel, host, hue, nothing, PLOT_HEIGHT } from '../chart'
import { stands } from '../drill'
import { withTips } from '../tip'
import { smooth, spreadSaid } from './curve'

/**
 * A violin chart: each category's density mirrored about the middle of its
 * column, standing on the scale a box plot stands on, with its middle half a
 * firm bar inside and its median a dot on it — a box plot that shows where
 * the rows are, two humps and all, which a box draws as one.
 *
 * Every violin is drawn to one width at the thickest point any of them
 * reaches, so they compare by shape; how many rows each holds is in its
 * tooltip.
 */
export function violinBlock(b: ChartBlock): HTMLElement {
  const panel = chartPanel(b.title)
  const spreads = b.spreads ?? []
  const y = b.yAxis
  if (!y || spreads.length === 0) return nothing(panel)

  const tips = withTips(panel)
  const at = host(panel)
  sized(at, (width) => {
    const c = cartesian({ width, height: PLOT_HEIGHT, m: measure(at), y,
      categories: spreads.map((s) => s.label || b.title), references: b.references })
    const { y: top, h } = c.plot
    spreads.forEach((s, i) => {
      const band = c.band(i)
      const half = Math.min(band.w * 0.42, 64)
      const mid = band.x + band.w / 2
      const curve = s.curve ?? []
      const right: [number, number][] = []
      curve.forEach((v, k) => {
        if (v > 0.002) right.push([mid + half * v, top + h * (1 - k / (curve.length - 1))])
      })
      const g = svg('g', { class: 'box violin', part: 'box' })
      if (right.length > 1) {
        const left = right.map(([x, yy]): [number, number] => [2 * mid - x, yy]).reverse()
        const body = svg('path', { class: 'violin-body', d: `${smooth(right)}L${smooth(left).slice(1)}Z` })
        body.style.fill = body.style.stroke = hue(0)
        g.append(body)
      }
      const bar = svg('line', { class: 'violin-middle', x1: n(mid), x2: n(mid), y1: n(c.y(s.q1)), y2: n(c.y(s.q3)) })
      g.append(bar, svg('circle', { class: 'violin-median', cx: n(mid), cy: n(c.y(s.median)), r: 3 }))
      tips.bind(g, s.label || 'Every row', spreadSaid(s))
      if (s.label) stands(g, s.label)
      c.marks.append(g)
    })
    c.nameReferences()
    at.replaceChildren(c.svg)
  })
  return panel
}
