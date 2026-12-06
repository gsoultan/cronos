import { describe, expect, test } from 'bun:test'
import { GROUPS, PALETTE, matching } from './BlockPalette'

/*
 * The groups are a second list of the same kinds, and a kind added to PALETTE
 * and not to a group would be a block nobody can add from the editor.
 */
describe('the palette groups', () => {
  test('offer every kind exactly once', () => {
    const grouped = GROUPS.flatMap((g) => g.kinds)
    expect(grouped.toSorted()).toEqual(PALETTE.map((p) => p.kind).toSorted())
  })
})

describe('finding a block', () => {
  test('by what it shows, not only by name', () => {
    expect(matching('share')).toContain('pie')
    expect(matching('over time')).toContain('line')
    expect(matching('target')).toContain('gauge')
  })

  test('every word has to match', () => {
    expect(matching('pie radar').size).toBe(0)
  })

  test('every kind says what it is for and what it needs', () => {
    for (const p of PALETTE) {
      expect(p.use.length).toBeGreaterThan(10)
      expect(p.needs.length).toBeGreaterThan(0)
    }
  })
})
