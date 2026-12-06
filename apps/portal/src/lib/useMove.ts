import { useState } from 'react'
import { ApiError } from './api'
import {
  applyMove, compareReport, copyTable, planMove, undoMove,
  type Moved, type Plan, type ReportCheck, type TablePlan, type Tuning,
} from './moves'
import type { CopyState } from '../components/move/TablesCard'

const said = (err: unknown) => (err instanceof ApiError ? err.message : 'Could not reach the server.')

/**
 * The move page's state: the plan, each table's copy, the comparison and
 * what Move published, with the steps that change them. Every step is the
 * server's; this only keeps their answers.
 */
export function useMove(from: string) {
  const [plan, setPlan] = useState<Plan | null>(null)
  const [busy, setBusy] = useState<'' | 'plan' | 'compare' | 'apply' | 'undo'>('')
  const [error, setError] = useState('')
  const [copies, setCopies] = useState<Record<string, CopyState>>({})
  const [checks, setChecks] = useState<ReportCheck[] | null>(null)
  const [moved, setMoved] = useState<Moved[] | null>(null)

  const step = async <T,>(name: typeof busy, run: () => Promise<T>): Promise<T | undefined> => {
    setBusy(name)
    setError('')
    try {
      return await run()
    } catch (err) {
      setError(said(err))
      return undefined
    } finally {
      setBusy('')
    }
  }

  const makePlan = async (to: string) => {
    setPlan(null); setCopies({}); setChecks(null); setMoved(null)
    const p = await step('plan', () => planMove(from, to))
    if (p) setPlan(p)
  }

  const copy = async (p: Plan, t: TablePlan) => {
    setCopies((c) => ({ ...c, [t.target]: { state: 'copying' } }))
    try {
      const copied = await copyTable(p, t)
      setCopies((c) => ({ ...c, [t.target]: { state: 'done', copied } }))
    } catch (err) {
      setCopies((c) => ({ ...c, [t.target]: { state: 'failed', error: said(err) } }))
    }
  }

  const copyAll = async (p: Plan) => {
    for (const t of p.tables) {
      // One at a time: each copy is a full read of a source table, and two
      // at once would only compete for the same database.
      // oxlint-disable-next-line no-await-in-loop
      if (!t.problem && copies[t.target]?.state !== 'done') await copy(p, t)
    }
  }

  const tune = (target: string, tu: Tuning) => setPlan((p) => p && {
    ...p, tables: p.tables.map((t) => (t.target === target ? { ...t, tuning: tu } : t)),
  })

  const compare = async (p: Plan) => {
    const out = await step('compare', () => Promise.all(p.reports.map((r) => compareReport(p, r))))
    if (out) setChecks(out)
  }

  const apply = async (p: Plan) => {
    const out = await step('apply', () => applyMove(p))
    if (out) setMoved(out)
  }

  const undo = async () => {
    if (!moved) return
    const out = await step('undo', () => undoMove(moved))
    if (out) { setMoved(null); setPlan(null); setChecks(null); setCopies({}) }
  }

  return { plan, busy, error, copies, checks, moved, makePlan, copy, copyAll, tune, compare, apply, undo }
}
