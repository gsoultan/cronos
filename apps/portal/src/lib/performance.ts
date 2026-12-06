import type { ReportSpeed, Recommendation, WorkloadQuery } from './api'
import type { Organization } from './workspace'

export { canReadPerformance } from './workspace'

/** Whether the reader sees the whole organization rather than one project. */
export function readsWholeOrg(org: Organization): boolean {
  return org.role === 'owner' || org.role === 'admin'
}

/** A duration a person reads at a glance: "5.1 h", "42 min", "8 s", "120 ms". */
export function duration(ms: number): string {
  if (ms >= 3_600_000) return `${(ms / 3_600_000).toFixed(1)} h`
  if (ms >= 60_000) return `${Math.round(ms / 60_000)} min`
  if (ms >= 1_000) return `${(ms / 1_000).toFixed(1)} s`
  return `${Math.round(ms)} ms`
}

const DRIVERS: Record<string, string> = {
  postgres: 'Postgres', mysql: 'MySQL', sqlserver: 'SQL Server',
  clickhouse: 'ClickHouse', sqlite: 'SQLite',
}

/** The database's name and where it is, split for a group header. */
export function databaseLabel(database: string, source: string): { name: string; where: string } {
  const space = database.indexOf(' ')
  if (space < 0) return { name: source, where: 'address not shown: it is kept as a secret' }
  const driver = database.slice(0, space)
  const address = database.slice(space + 1)
  const slash = address.lastIndexOf('/')
  const name = slash >= 0 && slash < address.length - 1 ? address.slice(slash + 1) : source
  return { name, where: `${DRIVERS[driver] ?? driver} · ${address}` }
}

export interface DatabaseGroup {
  database: string
  name: string
  where: string
  projects: string[]
  /** Projects the reader cannot see that also read this database. */
  others: number
  recommendations: Recommendation[]
  msPerWeek: number
}

/**
 * Recommendations under the database each changes, the database whose fixes
 * give back the most time first. Within one, the server's order stands: it
 * already ranks by saving and severity.
 */
export function byDatabase(recs: Recommendation[]): DatabaseGroup[] {
  const groups = new Map<string, DatabaseGroup>()
  for (const r of recs) {
    let g = groups.get(r.database)
    if (!g) {
      const { name, where } = databaseLabel(r.database, r.source)
      g = { database: r.database, name, where, projects: [], others: 0, recommendations: [], msPerWeek: 0 }
      groups.set(r.database, g)
    }
    g.recommendations.push(r)
    g.msPerWeek += r.saving.msPerWeek
    g.others = Math.max(g.others, r.otherProjects ?? 0)
    for (const s of r.projects) if (!g.projects.includes(s.project)) g.projects.push(s.project)
  }
  return [...groups.values()].toSorted((a, b) => b.msPerWeek - a.msPerWeek)
}

export interface Summary {
  waitingPerWeekMs: number
  savedPerWeekMs: number
  databases: number
  shared: number
  crossing: number
}

/** The four figures over the list: what waiting costs, and what fixing gives back. */
export function summarize(recs: Recommendation[], queries: WorkloadQuery[], days: number): Summary {
  const groups = byDatabase(recs)
  const total = queries.reduce((n, q) => n + q.totalMs, 0)
  return {
    waitingPerWeekMs: days > 0 ? (total * 7) / days : 0,
    savedPerWeekMs: recs.reduce((n, r) => n + r.saving.msPerWeek, 0),
    databases: groups.length,
    shared: groups.filter((g) => g.projects.length + g.others > 1).length,
    crossing: recs.filter((r) => r.projects.length + (r.otherProjects ?? 0) > 1).length,
  }
}

/** The one sentence under a title: the evidence that made the case. */
export function because(r: Recommendation): string {
  return r.evidence.find((c) => c.passed)?.detail ?? ''
}

/** "also helps 2 other projects", or nothing. */
export function alsoHelps(r: Recommendation): string {
  const n = r.otherProjects ?? 0
  if (n === 0) return ''
  return `also helps ${n} other project${n === 1 ? '' : 's'}`
}

/**
 * What a recommendation gives back, as its list row and drawer say it. A
 * stagger has no time to measure in advance, only how often the schedules
 * collide, so it says that rather than "0 ms".
 */
export function savingLabel(r: Recommendation): string {
  if (r.kind === 'stagger') return `${r.saving.runsPerWeek} runs a week start together`
  return duration(r.saving.msPerWeek)
}

/** What the hint over a slow report says, or nothing for a quick one. */
export type SpeedHintText =
  | { kind: 'fixes'; p95Ms: number; predictedMs: number; fixes: number }
  | { kind: 'slowest'; p95Ms: number; block: string; blockMs: number }

/**
 * The hint over a report that takes three seconds or more to open. Where the
 * fixes would take off at least half a second and a fifth of the time, it
 * says what they would bring it to; otherwise it names the block the time
 * goes to, so nobody is sent to a fix that saves twenty milliseconds of
 * three seconds.
 */
export function speedHint(s: ReportSpeed): SpeedHintText | null {
  if (s.p95Ms < 3_000 || s.blocks.length === 0) return null
  const saves = s.p95Ms - s.predictedMs
  if (s.fixes.length > 0 && saves >= 500 && saves >= s.p95Ms / 5) {
    return { kind: 'fixes', p95Ms: s.p95Ms, predictedMs: s.predictedMs, fixes: s.fixes.length }
  }
  const slowest = s.blocks.reduce((a, b) => (b.p95Ms > a.p95Ms ? b : a))
  return { kind: 'slowest', p95Ms: s.p95Ms, block: slowest.block || 'Report', blockMs: slowest.p95Ms }
}
