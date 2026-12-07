import { describe, expect, test } from 'bun:test'
import { smooth } from './StatTrend'

describe('smooth', () => {
  test('passes through every point', () => {
    const d = smooth([[0, 10], [50, 40], [100, 20]])
    expect(d.startsWith('M0.0 10.0')).toBe(true)
    expect(d).toContain(' 50.0 40.0C')
    expect(d.endsWith(' 100.0 20.0')).toBe(true)
  })

  test('is flat at a peak, so no curve rises past it', () => {
    // The control points either side of the peak sit at its height.
    const d = smooth([[0, 10], [50, 40], [100, 10]])
    expect(d).toContain('33.3 40.0 50.0 40.0C66.7 40.0')
  })

  test('draws two points as a straight line', () => {
    expect(smooth([[0, 0], [10, 5]])).toBe('M0.0 0.0L10.0 5.0')
  })
})
