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
