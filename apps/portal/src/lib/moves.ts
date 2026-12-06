import { moveStep } from './api'

/**
 * Moving a project's reports from one source to another, as the server's
 * /v1/moves steps answer it. The shapes mirror package move; the helpers are
 * the decisions the review page makes from them.
 */

export interface Note { line: number; text: string }

export interface Translation {
  from: string
  to: string
  sql: string
  changes?: string[]
  notes?: Note[]
}

export interface DatasetPlan {
  name: string
  title?: string
  version?: string
  reports: string[]
  original: string
  query: Translation
  rowScopes?: Translation[]
  tables: string[]
  problem?: string
}

export interface Column {
  name: string
  kind: string
  nullable: boolean
  source?: string
}

export interface Index {
  columns: string[]
  include?: string[]
  method?: string
  why: string
}

export interface Tuning {
  key?: string[]
  sort?: string[]
  partition?: string
  version?: string
  compact?: string[]
  indexes?: Index[]
  order?: string[]
}

export interface TablePlan {
  source: string
  target: string
  table: { name: string; columns: Column[]; key?: string[] }
  stats: { rows: number }
  tuning: Tuning
  ddl: string[]
  exists: boolean
  datasets: string[]
  problem?: string
}

export interface Plan {
  from: string
  to: string
  fromDatabase: string
  toDatabase: string
  datasets: DatasetPlan[]
  tables: TablePlan[]
  reports: string[]
}

export interface Copied { table: string; created: boolean; rows: number }

export interface BlockCheck { title: string; same: boolean; source?: string; target?: string; note?: string }

export interface ReportCheck { report: string; title: string; blocks: BlockCheck[]; problem?: string }

export interface Moved { dataset: string; before: string; after: string }

export const planMove = (from: string, to: string) => moveStep<Plan>('plan', { from, to })

export const copyTable = (plan: Plan, t: TablePlan) =>
  moveStep<Copied>('copy', { from: plan.from, to: plan.to, table: t.source, target: t.target, tuning: t.tuning })

export const compareReport = (plan: Plan, report: string) =>
  moveStep<ReportCheck>('compare', { from: plan.from, to: plan.to, report, final: finals(plan) })

export const applyMove = (plan: Plan) =>
  moveStep<Moved[]>('apply', {
    from: plan.from, to: plan.to, final: finals(plan),
    datasets: movable(plan).map((d) => ({ dataset: d.name, version: d.version })),
  })

export const undoMove = (moved: Moved[]) => moveStep<Moved[]>('undo', { moved })

/** The copied tables reports read with FINAL: ClickHouse's, where rows change. */
export function finals(plan: Plan): string[] {
  if (plan.toDatabase !== 'clickhouse') return []
  return plan.tables.filter((t) => t.tuning.version).map((t) => t.target)
}

/** The datasets the move can carry; one with a problem stays where it is. */
export function movable(plan: Plan): DatasetPlan[] {
  return plan.datasets.filter((d) => !d.problem)
}

export type DatasetStatus = 'ready' | 'check' | 'blocked'

/** Ready to move, moved but worth a look, or not movable at all. */
export function datasetStatus(d: DatasetPlan): DatasetStatus {
  if (d.problem) return 'blocked'
  const notes = (d.query.notes?.length ?? 0) + (d.rowScopes ?? []).reduce((n, r) => n + (r.notes?.length ?? 0), 0)
  return notes > 0 ? 'check' : 'ready'
}

/** Whether a table's version column can be switched on: it needs a key. */
export function canReplace(t: TablePlan): boolean {
  return (t.table.key?.length ?? 0) > 0 && versionCandidates(t).length > 0
}

/** The columns that could mark a changed row's latest copy. */
export function versionCandidates(t: TablePlan): string[] {
  return t.table.columns
    .filter((c) => !c.nullable && ['timestamp', 'date', 'int', 'bigint'].includes(c.kind))
    .map((c) => c.name)
}

/**
 * The tuning with rows-change switched on or off. On ClickHouse that is the
 * engine and its order too: a replacing table is ordered by its key, an
 * appended one by what reports filter on.
 */
export function withUpdates(plan: Plan, t: TablePlan, version: string): Tuning {
  const tu = { ...t.tuning, version: version || undefined }
  if (plan.toDatabase !== 'clickhouse') return tu
  if (version) return { ...tu, key: t.table.key, sort: undefined }
  return { ...tu, key: undefined, sort: t.tuning.sort ?? t.tuning.key }
}

/** How the target keeps a table, in a line. */
export function keeping(plan: Plan, t: TablePlan): string {
  const tu = t.tuning
  if (plan.toDatabase === 'clickhouse') {
    const engine = tu.version
      ? `ReplacingMergeTree by ${tu.version}, read with FINAL`
      : `MergeTree ordered by ${(tu.sort ?? []).join(', ') || 'insertion'}`
    return tu.partition ? `${engine} · monthly partitions on ${tu.partition}` : engine
  }
  // A row store upserts on the key whether or not rows change: copying again
  // replaces each row with the source's current one.
  const parts = [tu.key?.length ? `Key ${tu.key.join(', ')}, copying again updates rows` : 'No key, copying again appends']
  if (tu.partition) parts.push(`monthly partitions on ${tu.partition}`)
  return parts.join(' · ')
}

/** An index as a short label: its columns and, where it is not a plain one, how. */
export function indexLabel(ix: Index): string {
  const how = ix.method ? ` (${ix.method.replace('_', ' ')})` : ''
  const inc = ix.include?.length ? ` + ${ix.include.join(', ')}` : ''
  return `${ix.columns.join(', ')}${inc}${how}`
}
