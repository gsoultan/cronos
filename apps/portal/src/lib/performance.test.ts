import { describe, expect, test } from 'bun:test'
import { alsoHelps, byDatabase, canReadPerformance, databaseLabel, duration, savingLabel, summarize } from './performance'
import type { Recommendation, WorkloadQuery } from './api'

function rec(over: Partial<Recommendation>): Recommendation {
  return {
    id: 'r', kind: 'index', severity: 'high', title: 'Index orders on (sku)', project: 'finance',
    source: 'pg', driver: 'postgres', statements: ['a'], reports: ['pnl'],
    database: 'postgres db.acme:5432/warehouse',
    projects: [{ project: 'finance', source: 'pg', statements: ['a'], reports: ['pnl'],
      saving: { runsPerWeek: 700, p95Ms: 1200, predictedMs: 60, msPerWeek: 798_000, estimated: true } }],
    evidence: [{ name: 'Full scan', passed: true, detail: 'Seq Scan reads every row of orders (300k).' }],
    fix: { sql: 'CREATE INDEX …' },
    saving: { runsPerWeek: 700, p95Ms: 1200, predictedMs: 60, msPerWeek: 798_000, estimated: true },
    ...over,
  }
}

describe('performance', () => {
  test('only administrators are offered the page', () => {
    const project = { id: 'p', slug: 'p', name: 'p', orgId: 'o', role: null, reportCount: 0 } as const
    expect(canReadPerformance({ id: 'o', slug: 'o', name: 'o', role: 'owner' }, project)).toBe(true)
    expect(canReadPerformance({ id: 'o', slug: 'o', name: 'o', role: 'member' }, project)).toBe(false)
    expect(canReadPerformance({ id: 'o', slug: 'o', name: 'o', role: 'member' },
      { ...project, role: 'admin' })).toBe(true)
    expect(canReadPerformance({ id: 'o', slug: 'o', name: 'o', role: 'member' },
      { ...project, role: 'editor' })).toBe(false)
  })

  test('durations read at a glance', () => {
    expect(duration(18_360_000)).toBe('5.1 h')
    expect(duration(2_520_000)).toBe('42 min')
    expect(duration(6_400)).toBe('6.4 s')
    expect(duration(120)).toBe('120 ms')
  })

  test('a database is named by its own name, and a secret address is said to be one', () => {
    expect(databaseLabel('postgres db.acme:5432/warehouse', 'pg'))
      .toEqual({ name: 'warehouse', where: 'Postgres · db.acme:5432/warehouse' })
    expect(databaseLabel('finance/pg', 'pg').name).toBe('pg')
  })

  test('fixes group under their database, the costliest database first', () => {
    const groups = byDatabase([
      rec({ id: 'a', saving: { ...rec({}).saving, msPerWeek: 1_000 } }),
      rec({ id: 'b', database: 'clickhouse ch.acme:9000/events', driver: 'clickhouse',
        saving: { ...rec({}).saving, msPerWeek: 9_000 } }),
      rec({ id: 'c', otherProjects: 2, saving: { ...rec({}).saving, msPerWeek: 500 } }),
    ])
    expect(groups.map((g) => g.name)).toEqual(['events', 'warehouse'])
    expect(groups[1]?.recommendations.map((r) => r.id)).toEqual(['a', 'c'])
    expect(groups[1]?.others).toBe(2)
  })

  test('the summary counts what is shared, including what the reader cannot see', () => {
    const queries = [{ totalMs: 14 * 3_600_000 } as WorkloadQuery]
    const s = summarize([rec({}), rec({ id: 'b', otherProjects: 1 })], queries, 14)
    expect(s.waitingPerWeekMs).toBe(7 * 3_600_000)
    expect(s.databases).toBe(1)
    expect(s.shared).toBe(1)
    expect(s.crossing).toBe(1)
    expect(alsoHelps(rec({ otherProjects: 1 }))).toBe('also helps 1 other project')
    expect(alsoHelps(rec({}))).toBe('')
  })
})

describe('savingLabel', () => {
  test('a stagger says how often its schedules collide, not a time', () => {
    const r = rec({ kind: 'stagger' })
    r.saving = { ...r.saving, runsPerWeek: 15, msPerWeek: 0 }
    expect(savingLabel(r)).toBe('15 runs a week start together')
  })
  test('anything else is the time it gives back', () => {
    const r = rec({ kind: 'index' })
    r.saving = { ...r.saving, msPerWeek: 120_000 }
    expect(savingLabel(r)).toBe(duration(120_000))
  })
})
