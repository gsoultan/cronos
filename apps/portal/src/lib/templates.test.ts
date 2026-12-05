import { describe, expect, test } from 'bun:test'
import { TEMPLATES } from './templates'
import type { Dataset } from './types'

const sales: Dataset = {
  name: 'sales', label: 'Sales', fields: [
    { name: 'ordered', label: 'Ordered', type: 'date', role: 'dimension' },
    { name: 'region', label: 'Region', type: 'string', role: 'dimension' },
    { name: 'channel', label: 'Channel', type: 'string', role: 'dimension' },
    { name: 'revenue', label: 'Revenue', type: 'number', role: 'measure' },
    { name: 'cost', label: 'Cost', type: 'number', role: 'measure' },
  ],
}

describe('starting layouts', () => {
  test('the dashboard lays out six blocks, its trend by month', () => {
    const blocks = TEMPLATES.find((t) => t.id === 'dashboard')!.build(sales)
    expect(blocks).toHaveLength(6)
    expect(blocks.find((b) => b.kind === 'line')).toMatchObject({ groupBy: 'ordered', grain: 'month' })
  })

  test('a ranking ranks a category, never a date', () => {
    const blocks = TEMPLATES.find((t) => t.id === 'ranking')!.build(sales)
    for (const b of blocks.filter((x) => x.groupBy)) expect(b.groupBy).toBe('region')
  })

  test('every block in every layout fills the row it opens on', () => {
    for (const t of TEMPLATES) for (const b of t.build(sales)) expect([3, 4, 6, 12]).toContain(b.span)
  })
})
