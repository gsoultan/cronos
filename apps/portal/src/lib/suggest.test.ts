import { describe, expect, test } from 'bun:test'
import { forField, suggest } from './suggest'
import type { Field } from './types'

const f = (name: string, role: Field['role'], type: Field['type'] = 'string'): Field =>
  ({ name, label: name[0]!.toUpperCase() + name.slice(1), role, type })

describe('suggest', () => {
  test('offers nothing for a dataset with no measure', () => {
    expect(suggest([f('region', 'dimension')])).toEqual([])
  })

  test('a date and a category become a trend, a ranking and a total', () => {
    const got = suggest([f('ordered', 'dimension', 'date'), f('channel', 'dimension'), f('revenue', 'measure', 'number')])
    expect(got.map((s) => s.kind)).toEqual(['line', 'bar', 'stat'])
    expect(got[0]!.seed).toMatchObject({ field: 'revenue', groupBy: 'ordered', grain: 'month' })
    expect(got[1]!.seed).toMatchObject({ field: 'revenue', groupBy: 'channel' })
  })

  test('a trend is never offered on a field that is not a date', () => {
    const got = suggest([f('channel', 'dimension'), f('revenue', 'measure', 'number')])
    expect(got.map((s) => s.kind)).toEqual(['bar', 'stat'])
  })

  test('coordinates put a map ahead of the total', () => {
    const got = suggest([f('ordered', 'dimension', 'date'), f('lat', 'dimension', 'number'),
      f('lon', 'dimension', 'number'), f('revenue', 'measure', 'number')])
    expect(got.map((s) => s.kind)).toContain('map')
    expect(got).toHaveLength(3)
  })

  test('hidden fields are not suggested', () => {
    const hidden = { ...f('ordered', 'dimension', 'date'), hidden: true }
    expect(suggest([hidden, f('revenue', 'measure', 'number')]).map((s) => s.kind)).toEqual(['stat'])
  })
})

describe('a block from one field', () => {
  const fields = [f('ordered', 'dimension', 'date'), f('channel', 'dimension'), f('revenue', 'measure', 'number')]
  test('a measure is a number, a date a trend, a category a ranking', () => {
    expect(forField(fields[2]!, fields)).toMatchObject({ kind: 'stat', seed: { field: 'revenue' } })
    expect(forField(fields[0]!, fields)).toMatchObject({ kind: 'line', seed: { groupBy: 'ordered', grain: 'month', field: 'revenue' } })
    expect(forField(fields[1]!, fields)).toMatchObject({ kind: 'bar', seed: { groupBy: 'channel', field: 'revenue' } })
  })
})
