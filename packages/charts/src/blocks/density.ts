import type { Axis, ChartBlock } from '../types'
import { svg, n } from '../svg'
import { cartesian } from '../axes'
import { measure, sized } from '../frame'
import { chartPanel, host, hue, nothing, PLOT_HEIGHT } from '../chart'
import { legend } from '../legend'
import { withTips } from '../tip'
import { stands } from '../drill'
import { smooth, spreadSaid, traced } from './curve'

/** A scale with nothing on it: a curve's height is a shape, not a figure. */
const SHAPE: Axis = { min: 0, max: 1, ticks: [] }

/**
 * A density chart: how a number's rows spread, as a smooth curve along its
 * scale — where it bunches and where it thins, which a histogram chops into
 * steps — a curve for each category laid over the others, washed beneath, the
 * first in front, and a tick at each one's median.
 *
 * A ridgeline is the same curves a row each, first at the top, each rising
 * into the row behind it and named down the left: easier to read than laid
 * over each other past three or four, and in order where the categories are.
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

  // A ridgeline gives each category a row of its own, first at the top,
  // its curve rising to nearly two rows so each overlaps the one behind it.
  const ridges = b.chart === 'ridgeline'
  const count = spreads.length
  const step = ridges ? 1 / (count + 0.8) : 0
  const floor = (i: number) => (count - 1 - i) * step
  const tall = ridges ? 1.8 * step : 1
  const y: Axis = ridges ? { min: 0, max: 1, ticks: spreads.map((s, i) => ({ at: floor(i), label: s.label })) } : SHAPE
  const tips = withTips(panel)
  const at = host(panel)
  sized(at, (width) => {
    const c = cartesian({ width, height: ridges ? Math.max(PLOT_HEIGHT, 40 + count * 30) : PLOT_HEIGHT, m: measure(at), y, x })
    const { x: left, w } = c.plot
    for (let j = 0; j < count; j++) {
      // Back to front: a density's first category in front, a ridgeline's
      // lowest row.
      const i = ridges ? j : count - 1 - j
      const s = spreads[i]!
      const base = c.y(floor(i))
      const up = (v: number) => c.y(floor(i) + tall * v)
      const pts = traced(s, (k, steps) => left + (w * k) / (steps - 1), up)
      if (pts.length < 2) continue
      const top = smooth(pts)
      const g = svg('g', { class: ridges ? 'density ridge' : 'density' })
      const shade = svg('path', { class: 'area', part: 'area', d: `${top}L${n(left + w)} ${n(base)}L${n(left)} ${n(base)}Z` })
      // The line where there is a curve: drawn along the floor too, the
      // front category's ruled over every other one's tails.
      const line = svg('path', { class: 'line', part: 'line', d: smooth(rising(pts, s.curve ?? [])), pathLength: 1 })
      const mid = c.x(s.median)
      const median = svg('line', { class: 'median', x1: n(mid), x2: n(mid), y1: n(base), y2: n(up(height(s.curve ?? [], (s.median - x.min) / (x.max - x.min)))) })
      shade.style.fill = line.style.stroke = median.style.stroke = hue(i)
      g.append(shade, line, median)
      tips.bind(g, s.label || b.title, spreadSaid(s))
      if (ridges && s.label) stands(g, s.label)
      c.marks.append(g)
    }
    at.replaceChildren(c.svg)
  })
  if (ridges) return panel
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
