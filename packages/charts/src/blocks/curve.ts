import type { Spread } from '../types'
import { n } from '../svg'

/**
 * A smooth path through points: a quadratic from each point's midpoint with
 * the next to the following one's, so the curve passes near every point
 * with no corner at any. A density read at 48 steps drawn as straight
 * segments shows its steps at a dashboard's width.
 */
export function smooth(points: [number, number][]): string {
  const [first] = points
  if (!first) return ''
  let d = `M${n(first[0])} ${n(first[1])}`
  for (let i = 1; i < points.length - 1; i++) {
    const [x, y] = points[i]!
    const [x2, y2] = points[i + 1]!
    d += `Q${n(x)} ${n(y)} ${n((x + x2) / 2)} ${n((y + y2) / 2)}`
  }
  const last = points[points.length - 1]!
  return `${d}L${n(last[0])} ${n(last[1])}`
}

/**
 * A spread's curve as points: `along` places step k of the curve's length
 * along the number's scale, and `out` how far from its base a thickness
 * between nothing and one stands.
 */
export function traced(s: Spread, along: (k: number, steps: number) => number,
  out: (v: number) => number): [number, number][] {
  const c = s.curve ?? []
  return c.map((v, k) => [along(k, c.length), out(v)])
}

/** What a spread says when it is pointed at: the middle first. */
export function spreadSaid(s: Spread): string {
  const [q1, median, q3] = s.said
  return `median ${median} · middle half ${q1} to ${q3} · ${s.n} rows`
}

/**
 * A line through points as a monotone cubic (Fritsch–Carlson), the smoothed
 * line a report asks for with `smooth: true`. Monotone, so between two points
 * the curve stays between their values: it never shows a peak or a dip no row
 * has, which a plain spline does wherever the data turns sharply. `start` is
 * the command the path opens with — `L` to carry on from a path already drawn,
 * as an area's floor does, traced back the other way.
 */
export function monotone(points: [number, number][], start: 'M' | 'L' = 'M'): string {
  const [first] = points
  if (!first) return ''
  let d = `${start}${n(first[0])} ${n(first[1])}`
  if (points.length < 3) return d + points.slice(1).map(([x, y]) => `L${n(x)} ${n(y)}`).join('')
  const m = tangents(points)
  for (let i = 0; i < points.length - 1; i++) {
    const [x0, y0] = points[i]!
    const [x1, y1] = points[i + 1]!
    const h = (x1 - x0) / 3
    d += `C${n(x0 + h)} ${n(y0 + m[i]! * h)} ${n(x1 - h)} ${n(y1 - m[i + 1]! * h)} ${n(x1)} ${n(y1)}`
  }
  return d
}

/** The slope at each point that keeps a cubic through them from
 *  overshooting: flat at a peak or a trough, and cut back wherever it would
 *  carry the curve past a neighbour. */
export function tangents(points: [number, number][]): number[] {
  const d = points.slice(1).map(([x, y], i) => {
    const [x0, y0] = points[i]!
    return x === x0 ? 0 : (y - y0) / (x - x0)
  })
  const m = points.map((_, i) => {
    if (i === 0) return d[0]!
    if (i === points.length - 1) return d[i - 1]!
    return d[i - 1]! * d[i]! > 0 ? (d[i - 1]! + d[i]!) / 2 : 0
  })
  d.forEach((s, i) => {
    if (s === 0) { m[i] = 0; m[i + 1] = 0; return }
    const a = m[i]! / s
    const b = m[i + 1]! / s
    const r = a * a + b * b
    if (r > 9) { const t = 3 / Math.sqrt(r); m[i] = t * a * s; m[i + 1] = t * b * s }
  })
  return m
}
