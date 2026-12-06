import { describe, expect, test as it } from 'bun:test'
import { datasetStatus, finals, keeping, withUpdates, type Plan, type TablePlan } from './moves'

const table: TablePlan = {
  source: 'public.orders', target: 'orders',
  table: { name: 'orders', key: ['id'], columns: [
    { name: 'id', kind: 'int', nullable: false }, { name: 'updated_at', kind: 'timestamp', nullable: false }] },
  stats: { rows: 10 }, tuning: { key: ['id'], version: 'updated_at' }, ddl: [], exists: false, datasets: ['orders'],
}

const plan = (to: string): Plan => ({
  from: 'shop', to: 'lake', fromDatabase: 'postgres', toDatabase: to, datasets: [], tables: [table], reports: [],
})

describe('moves', () => {
  it('reads a replacing ClickHouse table with FINAL, and nothing else', () => {
    expect(finals(plan('clickhouse'))).toEqual(['orders'])
    expect(finals(plan('mysql'))).toEqual([])
  })

  it('reorders a ClickHouse table when rows stop changing', () => {
    const off = withUpdates(plan('clickhouse'), table, '')
    expect(off).toMatchObject({ key: undefined, sort: ['id'], version: undefined })
    expect(keeping(plan('clickhouse'), { ...table, tuning: off })).toBe('MergeTree ordered by id')
    expect(keeping(plan('clickhouse'), table)).toBe('ReplacingMergeTree by updated_at, read with FINAL')
    expect(keeping(plan('postgres'), table)).toBe('Key id, copying again updates rows')
  })

  it('asks for a look where the translation left a note', () => {
    const d = { name: 'd', reports: [], original: '', tables: [], query: { from: 'a', to: 'b', sql: '' } }
    expect(datasetStatus(d)).toBe('ready')
    expect(datasetStatus({ ...d, query: { ...d.query, notes: [{ line: 1, text: 'x' }] } })).toBe('check')
    expect(datasetStatus({ ...d, problem: 'no' })).toBe('blocked')
  })
})
