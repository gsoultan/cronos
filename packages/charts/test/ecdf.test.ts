import { expect, test } from 'bun:test'
import { risePath } from '../src/blocks/ecdf'
import type { Spread } from '../src/types'

/* Two rows at 300 and 1200 on a 0–1500 scale 150 wide and 100 tall: along
   the floor to 300, up to a half, across to 1200, up to all, on to the edge. */
test('a cumulative share steps up a row at a time, edge to edge', () => {
  const s = { label: 'England', n: 2, q1: 300, median: 750, q3: 1200, said: ['', '', ''],
    rises: [{ from: 300, to: 300, share: 0.5 }, { from: 1200, to: 1200, share: 1 }] } as Spread
  const d = risePath(s, { min: 0, max: 1500, ticks: [] }, (v) => v / 10, (v) => 100 - 100 * v, 0, 150)
  expect(d).toBe('M0 100L30 100L30 50L120 50L120 0L150 0')
})
