import { expect, test } from 'bun:test'
import { monotone, tangents } from '../src/blocks/curve'

const pts: [number, number][] = [[0, 90], [10, 10], [20, 10], [30, 80], [40, 75], [50, 20]]

/* Flat where the data turns or holds, so the curve shows no peak or dip that
   no row has. */
test('a smoothed line is flat at every turn and on every level stretch', () => {
  const m = tangents(pts)
  expect(m[1]).toBe(0)
  expect(m[2]).toBe(0)
  expect(m[3]).toBe(0)
  expect(m[4]).toBeLessThan(0)
})

/* Every control point lies between its segment's two values, which is what
   keeps a cubic from overshooting them. */
test('a smoothed line stays between each pair of points', () => {
  const d = monotone(pts)
  const segments = d.split('C').slice(1).map((s) => s.split(/[ ]/).map(Number))
  expect(segments).toHaveLength(pts.length - 1)
  segments.forEach(([, y1, , y2], i) => {
    const lo = Math.min(pts[i]![1], pts[i + 1]![1])
    const hi = Math.max(pts[i]![1], pts[i + 1]![1])
    for (const y of [y1!, y2!]) {
      expect(y).toBeGreaterThanOrEqual(lo)
      expect(y).toBeLessThanOrEqual(hi)
    }
  })
  expect(monotone([[0, 1], [5, 2]])).toBe('M0 1L5 2')
  expect(monotone(pts, 'L').startsWith('L0 90')).toBe(true)
})
