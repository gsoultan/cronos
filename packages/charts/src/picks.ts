import type { ChartPick, Drill, RowsAsk } from './types'

/**
 * What a click on a chart can set, worked out without a document: which
 * filter value a mark stands for, whether it is the one picked, and what the
 * menu over it offers. Pure, so it is tested without a browser.
 */

/** A filter value as the report sends it. */
export interface PickValue {
  op: string
  values: unknown[]
}

/** One line of the menu a click opens. */
export interface PickAction {
  /** What the line says. */
  text: string
  filter: string
  /** What the filter is set to; null lets it go. */
  value: PickValue | null
}

/** What a mark stands for, on each dimension a click can mean. */
export interface MarkOf {
  x?: string
  series?: string
}

const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']

/**
 * The first and last day a date bucket's label stands for, as ISO dates —
 * the `between` a click on it sends. The labels are the server's (see
 * run.bucketLabel): "Mar 2026", "Q1 2026", "2026", and an ISO day where there
 * is no grain. Null for a label that does not say its year.
 */
export function dateSpan(label: string, grain: string): [string, string] | null {
  const iso = (y: number, m: number, d: number) => new Date(Date.UTC(y, m, d)).toISOString().slice(0, 10)
  switch (grain) {
    case 'day': {
      const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(label)
      return m ? [`${m[1]}-${m[2]}-${m[3]}`, `${m[1]}-${m[2]}-${m[3]}`] : null
    }
    case 'month': {
      const m = /^([A-Z][a-z]{2}) (\d{4})$/.exec(label)
      const at = m ? MONTHS.indexOf(m[1]!) : -1
      if (!m || at < 0) return null
      const y = Number(m[2])
      return [iso(y, at, 1), iso(y, at + 1, 0)]
    }
    case 'quarter': {
      const m = /^Q([1-4]) (\d{4})$/.exec(label)
      if (!m) return null
      const y = Number(m[2])
      const first = (Number(m[1]) - 1) * 3
      return [iso(y, first, 1), iso(y, first + 3, 0)]
    }
    case 'year': {
      const m = /^(\d{4})$/.exec(label)
      return m ? [iso(Number(m[1]), 0, 1), iso(Number(m[1]), 11, 31)] : null
    }
  }
  return null
}

/** The filter value a click on label sets, or null where it stands for none. */
export function valueOf(p: ChartPick, label: string): PickValue | null {
  if (!p.grain) return { op: 'in', values: [label] }
  const span = dateSpan(label, p.grain)
  return span ? { op: 'between', values: span } : null
}

/** Whether the filter holds what label stands for now. */
export function isPicked(p: ChartPick, label: string): boolean {
  const now = p.values ?? []
  if (!p.grain) return now.includes(label)
  const span = dateSpan(label, p.grain)
  return !!span && now.length === 2 && now[0] === span[0] && now[1] === span[1]
}

/** The label a mark carries on the dimension a pick is bound to. */
function labelOn(p: ChartPick, mark: MarkOf): string | undefined {
  return p.on === 'series' ? mark.series : mark.x
}

/**
 * Whether a mark is among what is picked: on every dimension that has a pick
 * holding something, the mark's label is one of it. A mark with no label on a
 * picking dimension — a line's dot with no series — is not dimmed by it.
 */
export function isAmongPicked(picks: ChartPick[], mark: MarkOf): boolean {
  return picks.every((p) => {
    if (!p.values?.length) return true
    const label = labelOn(p, mark)
    return label === undefined || isPicked(p, label)
  })
}

/** Whether anything on this chart is picked now. */
export function anyPicked(picks: ChartPick[]): boolean {
  return picks.some((p) => !!p.values?.length)
}

/**
 * The menu over a mark: for each dimension a filter can be set from, narrow
 * the report to the mark's label — or, where it is what is picked already,
 * let it go. Categories first, then series.
 */
export function actionsFor(picks: ChartPick[], mark: MarkOf): PickAction[] {
  const out: PickAction[] = []
  for (const on of ['x', 'series'] as const) {
    for (const p of picks.filter((q) => q.on === on)) {
      const label = labelOn(p, mark)
      if (label === undefined || label === '') continue
      if (isPicked(p, label)) {
        out.push({ text: `Clear filter: ${label}`, filter: p.filter, value: null })
        continue
      }
      const value = valueOf(p, label)
      if (value) out.push({ text: `Filter to ${label}`, filter: p.filter, value })
    }
  }
  return out
}

/**
 * The rows a mark opens: its labels on the dimensions the chart can read rows
 * back from. Null where it carries none — a line's crosshair over a chart
 * that only drills by series, say.
 */
export function rowsAsk(drill: Drill | undefined, mark: MarkOf): RowsAsk | null {
  if (!drill) return null
  const ask: RowsAsk = { output: drill.output, block: drill.block }
  for (const on of drill.on) {
    const label = mark[on]
    if (label !== undefined && label !== '') ask[on] = label
  }
  return ask.x === undefined && ask.series === undefined ? null : ask
}
