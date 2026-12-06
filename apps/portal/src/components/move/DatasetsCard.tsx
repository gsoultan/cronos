import { useState } from 'react'
import { datasetStatus, type DatasetPlan, type Plan } from '../../lib/moves'
import { CARD, GOOD, HEAD, LINK, LOOK, QUIET, ROW } from './styles'

const STATUS = {
  ready: { label: 'Translated', cls: GOOD },
  check: { label: 'Check notes', cls: LOOK },
  blocked: { label: 'Stays here', cls: QUIET },
}

/**
 * Each dataset the move changes, with its SQL now and after, and what the
 * translation could not do for the author. Nothing here is saved: Move does
 * that, all at once.
 */
export function DatasetsCard({ plan }: { plan: Plan }) {
  const [open, setOpen] = useState<string | null>(null)
  const counts: Record<string, number> = {}
  for (const d of plan.datasets) counts[datasetStatus(d)] = (counts[datasetStatus(d)] ?? 0) + 1
  return (
    <section className={CARD} data-testid="move-datasets">
      <div className={HEAD}>
        <h2 className="text-lead font-semibold text-ink">
          {plan.datasets.length} dataset{plan.datasets.length === 1 ? '' : 's'}, read by {plan.reports.length} report{plan.reports.length === 1 ? '' : 's'}
        </h2>
        <span className="text-small text-ink-muted">
          {[counts.ready && `${counts.ready} ready`, counts.check && `${counts.check} to check`,
            counts.blocked && `${counts.blocked} staying`].filter(Boolean).join(' · ')}
        </span>
      </div>
      <ul>
        {plan.datasets.map((d) => (
          <DatasetRow key={d.name} plan={plan} d={d} open={open === d.name}
            onToggle={() => setOpen(open === d.name ? null : d.name)} />
        ))}
      </ul>
    </section>
  )
}

function DatasetRow({ plan, d, open, onToggle }: { plan: Plan; d: DatasetPlan; open: boolean; onToggle: () => void }) {
  const status = STATUS[datasetStatus(d)]
  return (
    <li className="border-b border-line last:border-b-0" data-testid="move-dataset">
      <div className={`${ROW} border-b-0`}>
        <span className="grid min-w-[220px] flex-1 gap-0.5">
          <span className="font-semibold text-ink">{d.title || d.name}</span>
          <span className="text-small text-ink-secondary">{d.reports.join(', ') || 'No reports read it'}</span>
        </span>
        <span className={status.cls}>{status.label}</span>
        {!d.problem && (
          <button type="button" className={LINK} onClick={onToggle} aria-expanded={open}>
            {open ? 'Hide' : 'Review'}
          </button>
        )}
      </div>
      {d.problem && <p className="px-4 pb-3 text-small text-ink-secondary">{d.problem}</p>}
      {open && <SideBySide plan={plan} d={d} />}
    </li>
  )
}

function SideBySide({ plan, d }: { plan: Plan; d: DatasetPlan }) {
  const changes = d.query.changes ?? []
  return (
    <div className="border-t border-line">
      <div className="grid md:grid-cols-2">
        <Code label={`Now · ${plan.fromDatabase}`} sql={d.original} first />
        <Code label={`After · ${plan.toDatabase}`} sql={d.query.sql} />
      </div>
      <div className="grid gap-1 border-t border-line px-4 py-3 text-small">
        {changes.length > 0 && (
          <p className="text-ink-secondary">
            {changes.length} change{changes.length === 1 ? '' : 's'} made for you: {changes.join('; ').toLowerCase()}.
          </p>
        )}
        {(d.query.notes ?? []).map((n) => (
          <p key={`${n.line}${n.text}`} className="text-delta-bad">⚠ Line {n.line}: {n.text}</p>
        ))}
      </div>
    </div>
  )
}

function Code({ label, sql, first = false }: { label: string; sql: string; first?: boolean }) {
  return (
    <div className={`min-w-0 border-line px-4 py-3 ${first ? 'md:border-r' : ''}`}>
      <p className="mb-2 text-caption font-medium tracking-[0.06em] text-ink-muted uppercase">{label}</p>
      <pre className="overflow-x-auto font-mono text-small leading-relaxed text-ink">{sql.trimEnd()}</pre>
    </div>
  )
}
