import type { Axis, ChartBlock } from '../types'
import { svg, n } from '../svg'
import { cartesian } from '../axes'
import { measure, sized } from '../frame'
import { chartPanel, host, hue, nothing, PLOT_HEIGHT } from '../chart'
import { legend } from '../legend'
import { withTips } from '../tip'
import { smooth, spreadSaid, traced } from './curve'

/** A scale with nothing on it: a curve's height is a shape, not a figure. */
const SHAPE: Axis = { min: 0, max: 1, ticks: [] }

/**
 * A density chart: how a number's rows spread, as a smooth curve along its
 * scale — where it bunches and where it thins, which a histogram chops into
 * steps — a curve for each category laid over the others, washed beneath, the
 * first in front, and a tick at each one's median.
 *
 * The heights are shapes, not counts: each curve encloses the same area, so a
 * category of nine rows reads against one of nine thousand. How many rows
 * each has is in its tooltip.
 */
export function densityBlock(b: ChartBlock): HTMLElement {
  const panel = chartPanel(b.title)
  const spreads = b.spreads ?? []
  const x = b.xAxis
  if (!x || spreads.length === 0) return nothing(panel)

  const tips = withTips(panel)
  const at = host(panel)
  sized(at, (width) => {
    const c = cartesian({ width, height: PLOT_HEIGHT, m: measure(at), y: SHAPE, x })
    const { x: left, w } = c.plot
    const base = c.y(0)
    for (let i = spreads.length - 1; i >= 0; i--) {
      const s = spreads[i]!
      const pts = traced(s, (k, steps) => left + (w * k) / (steps - 1), (v) => c.y(v))
      if (pts.length < 2) continue
      const top = smooth(pts)
      const g = svg('g', { class: 'density' })
      const shade = svg('path', { class: 'area', part: 'area', d: `${top}L${n(left + w)} ${n(base)}L${n(left)} ${n(base)}Z` })
      // The line where there is a curve: drawn along the floor too, the
      // front category's ruled over every other one's tails.
      const line = svg('path', { class: 'line', part: 'line', d: smooth(rising(pts, s.curve ?? [])), pathLength: 1 })
      const mid = c.x(s.median)
      const median = svg('line', { class: 'median', x1: n(mid), x2: n(mid), y1: n(base), y2: n(c.y(height(s.curve ?? [], (s.median - x.min) / (x.max - x.min)))) })
      shade.style.fill = line.style.stroke = median.style.stroke = hue(i)
      g.append(shade, line, median)
      tips.bind(g, s.label || b.title, spreadSaid(s))
      c.marks.append(g)
    }
    at.replaceChildren(c.svg)
  })
  const key = legend(spreads.map((s, slot) => ({ label: s.label, slot })))
  if (key) panel.append(key)
  return panel
}

/** A curve's height a share of the way along it, between its two steps. */
function height(curve: number[], share: number): number {
  const at = Math.min(Math.max(share, 0), 1) * (curve.length - 1)
  const k = Math.floor(at)
  return (curve[k] ?? 0) + ((curve[k + 1] ?? curve[k] ?? 0) - (curve[k] ?? 0)) * (at - k)
}

/** The points from just before a curve leaves the floor to just after it
 *  returns to it. */
function rising<T>(pts: T[], curve: number[]): T[] {
  const off = (v: number) => v > 0.002
  const first = curve.findIndex(off)
  let last = curve.length - 1
  while (last > first && !off(curve[last]!)) last--
  return first < 0 ? pts : pts.slice(Math.max(first - 1, 0), last + 2)
}
