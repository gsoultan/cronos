import { expect, test } from 'bun:test'
import { swarm } from '../src/blocks/beeswarm'

/* Five dots at one height: the first on the middle, the next either side,
   and no two touching. */
test('a swarm pushes dots at one value apart, either side in turn', () => {
  const ys = [10, 10, 10, 10, 10.5]
  const xs = swarm(ys, 1, 20)
  expect(xs[0]).toBe(0)
  expect(Math.sign(xs[1]!)).toBe(-Math.sign(xs[2]!))
  for (let i = 0; i < ys.length; i++) {
    for (let j = 0; j < i; j++) expect(Math.hypot(xs[i]! - xs[j]!, ys[i]! - ys[j]!)).toBeGreaterThanOrEqual(2)
  }
})
