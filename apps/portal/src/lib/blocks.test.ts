import { describe as group, expect, test } from 'bun:test'
import { alternatives, build, convert, kin, placeOfTile } from './blocks'
import { describe, kindName } from './describe'
import type { Field } from './types'

const fields: Field[] = [
  { name: 'ordered', label: 'Ordered', type: 'date', role: 'dimension' },
  { name: 'shipped', label: 'Shipped', type: 'date', role: 'dimension' },
  { name: 'channel', label: 'Channel', type: 'string', role: 'dimension' },
  { name: 'revenue', label: 'Revenue', type: 'number', role: 'measure' },
  { name: 'cost', label: 'Cost', type: 'number', role: 'measure' },
]
const tile = (kind: Parameters<typeof build>[0]) => ({ id: 'b1', ...build(kind, 'T', fields) })

group('switching a block to another kind', () => {
  test('within a family it keeps every choice', () => {
    const bar = { ...tile('column'), groupBy: 'channel', series: 'ordered', stacked: true, filter: "x = 'y'" }
    const line = convert(bar, 'line', 'Line chart', fields)
    expect(line).toMatchObject({ id: 'b1', kind: 'line', field: 'revenue', groupBy: 'channel', series: 'ordered', filter: "x = 'y'" })
    expect(line.stacked).toBeUndefined()
  })

  test('across families it keeps the measure and drops what the new kind refuses', () => {
    const bar = { ...tile('bar'), field: 'cost', groupBy: 'channel' }
    const stat = convert(bar, 'stat', 'Number', fields)
    expect(stat).toMatchObject({ kind: 'stat', field: 'cost', title: 'T' })
    expect(stat.groupBy).toBeUndefined()
  })

  test('a scatter from a bar gets its second measure', () => {
    const plot = convert(tile('bar'), 'scatter', 'Scatter', fields)
    expect(plot.xField).toBe('revenue')
  })

  test('alternatives over a date lead with trends', () => {
    const b = { ...tile('column'), groupBy: 'ordered', grain: 'month' }
    expect(alternatives(b, fields)).toEqual(['line', 'area', 'bar', 'waterfall'])
  })

  test('alternatives never include the kind itself, and stat has gauge', () => {
    expect(kin('stat')).toEqual(['gauge'])
    expect(alternatives({ ...tile('bar'), groupBy: 'channel' }, fields)).not.toContain('bar')
  })

  test('a dumbbell opens with the two measures it runs between', () => {
    expect(tile('dumbbell').metrics?.map((m) => m.field)).toEqual(['revenue', 'cost'])
  })

  test('a variance opens with a plan and an actual', () => {
    expect(tile('variance').metrics?.map((m) => m.field)).toEqual(['revenue', 'cost'])
  })

  test('a timeline opens between two dates', () => {
    expect(tile('timeline')).toMatchObject({ startField: 'ordered', endField: 'shipped' })
  })
})

group('the sentence a block is described by', () => {
  test('a stacked chart over months', () => {
    const b = { ...tile('column'), groupBy: 'ordered', grain: 'month', series: 'channel', stacked: true as const }
    expect(describe(b, fields)).toBe('The total Revenue for each month of Ordered, stacked by Channel.')
    expect(kindName(b, 'Column chart')).toBe('Stacked column chart')
  })

  test('a number against its target, narrowed', () => {
    const b = { ...tile('gauge'), target: { field: 'cost' }, filter: "status = 'paid'" }
    expect(describe(b, fields)).toBe("The total Revenue across every row against Cost, where status = 'paid'.")
  })

  test('averages and counts read as such', () => {
    expect(describe({ ...tile('bar'), groupBy: 'channel', aggregate: 'avg' }, fields)).toBe('The average Revenue for each Channel.')
    expect(describe({ ...tile('bar'), groupBy: 'channel', aggregate: 'count' }, fields)).toBe('The number of rows for each Channel.')
  })

  test('a table names its columns and order', () => {
    const b = { ...tile('table'), sort: [{ field: 'revenue', dir: 'desc' as const }] }
    expect(describe(b, fields)).toBe('Every row, with 5 columns, largest Revenue first.')
  })
})

group('a combo read from a file', () => {
  /* tileOf gives a combo `field: ""`, and `??` kept it: the line it became
     had no measure and the server refused the report. */
  test('becomes a single-measure kind with its first measure', () => {
    const combo = { ...tile('combo'), field: '', groupBy: 'ordered', grain: 'month' }
    expect(convert(combo, 'line', 'Line chart', fields)).toMatchObject({ field: 'revenue', groupBy: 'ordered', grain: 'month' })
    const own = { ...combo, metrics: [{ field: 'cost', aggregate: 'sum' as const }] }
    expect(convert(own, 'treemap', 'Treemap', fields).field).toBe('cost')
  })
})

test('a chart given the whole row takes it, on the canvas as in the report', () => {
  expect(placeOfTile({ kind: 'bar' })).toBe('shared')
  expect(placeOfTile({ kind: 'bar', width: 'full' })).toBe('alone')
  expect(placeOfTile({ kind: 'bar', width: 'half' })).toBe('shared')
})
