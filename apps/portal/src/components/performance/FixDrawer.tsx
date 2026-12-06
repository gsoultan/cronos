import { useEffect, useRef, useState } from 'react'
import { Severity } from './Severity'
import { ScheduleMoves } from './ScheduleMoves'
import { Tag } from '../StatusPill'
import { useAdvise, useApply, usePlans } from '../../lib/usePerformance'
import { useCatalog } from '../../lib/useCatalog'
import { alsoHelps, databaseLabel, duration, savingLabel } from '../../lib/performance'
import { compact } from '../../lib/format'
import type { PlanNode, Recommendation, WorkloadQuery } from '../../lib/api'

type Tab = 'evidence' | 'fix' | 'queries'

/**
 * One recommendation, with the case for it and the change itself.
 *
 * A panel over the right of the page rather than a page of its own, so the
 * ranked list stays where it was and the next fix is one click away. Its
 * address is the list's with `fix` set, so a link to it opens it.
 */
export function FixDrawer({ recommendation: r, queries, onClose }: {
  recommendation: Recommendation
  queries: WorkloadQuery[]
  onClose: () => void
}) {
  const [tab, setTab] = useState<Tab>('evidence')
  const close = useRef<HTMLButtonElement>(null)
  const mine = queries.filter((q) => r.projects.some((s) =>
    s.project === q.project && s.source === q.source && s.statements.includes(q.fingerprint)))

  useEffect(() => { close.current?.focus() }, [r.id])
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => { if (e.key === 'Escape') onClose() }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [onClose])

  return (
    <div className="fixed inset-0 z-100 flex justify-end bg-ink/25"
      onMouseDown={(e) => { if (e.target === e.currentTarget) onClose() }}>
      <div role="dialog" aria-modal="true" aria-labelledby="fix-title" data-testid="fix-drawer"
        className="h-full w-full max-w-[840px] overflow-y-auto bg-surface p-6 shadow-pop">
        <div className="flex items-start justify-between gap-4">
          <Severity value={r.severity}>
            <span>· {r.kind === 'stagger' ? savingLabel(r) : `saves ≈ ${duration(r.saving.msPerWeek)} / week`}</span>
          </Severity>
          <button ref={close} type="button" onClick={onClose} aria-label="Close" data-testid="fix-close"
            className="cursor-pointer rounded-md px-2 py-1 text-small text-ink-muted hover:bg-hover hover:text-ink">
            Close
          </button>
        </div>
        <h2 id="fix-title" className="mt-3 text-title font-semibold text-ink">{r.title}</h2>
        <p className="mt-2 text-ink-secondary">
          On {databaseLabel(r.database, r.source).name}, for {r.projects.map((s) => s.project).join(', ')}
          {alsoHelps(r) && `; it ${alsoHelps(r)}`}.
          {r.saving.estimated && r.kind !== 'stagger' && ' The saving is an estimate from the plan, until the change is made and measured.'}
        </p>

        <div className="mt-5 flex gap-1 border-b border-line" role="tablist">
          {([['evidence', 'Evidence'], ['fix', 'Fix'], ['queries', `Queries (${mine.length})`]] as const).map(([id, label]) => (
            <button key={id} type="button" role="tab" aria-selected={tab === id} data-testid={`fix-tab-${id}`}
              onClick={() => setTab(id)}
              className={`shrink-0 cursor-pointer border-b-2 px-3 py-2.5 text-small font-medium ${
                tab === id ? 'border-accent text-ink' : 'border-transparent text-ink-secondary hover:text-ink'}`}>
              {label}
            </button>
          ))}
        </div>

        <div className="mt-5 grid gap-5">
          {tab === 'evidence' && <Evidence r={r} />}
          {tab === 'fix' && <Fix r={r} />}
          {tab === 'queries' && <Queries queries={mine} />}
        </div>
      </div>
    </div>
  )
}

function Evidence({ r }: { r: Recommendation }) {
  const first = r.projects[0]
  const plans = usePlans(first?.statements[0], first?.project ?? '', first?.source ?? '')
  const plan = plans.data?.plans[0]
  return (
    <>
      <InPlainWords r={r} />
      <div className="grid gap-4 sm:grid-cols-2">
        <Figure label="p95 time for these queries" value={duration(r.saving.p95Ms)}
          note={`${compact(r.saving.runsPerWeek)} runs a week`} />
        <Figure label="Expected after the change" value={duration(r.saving.predictedMs)}
          note={r.saving.estimated ? 'estimated from the plan' : 'measured'} />
      </div>

      <section>
        <h3 className="text-body font-semibold text-ink">What the database did</h3>
        {plan && (
          <p className="mt-1 text-small text-ink-muted">
            Its plan, read {new Date(plan.readAt).toLocaleString()}. No rows are kept.
          </p>
        )}
        <div className="mt-2 overflow-x-auto rounded-md border border-line bg-surface py-2" data-testid="fix-plan">
          {plans.isPending && <p className="px-3 text-small text-ink-muted">Loading the plan…</p>}
          {!plans.isPending && !plan && <p className="px-3 text-small text-ink-muted">No plan has been read for this query yet.</p>}
          {plan?.nodes.map((n, i) => <PlanLine key={i} node={n} />)}
        </div>
      </section>

      <section>
        <h3 className="text-body font-semibold text-ink">Checked</h3>
        <ul className="mt-2 grid gap-1.5 rounded-md bg-sunken p-3" data-testid="fix-checks">
          {r.evidence.map((c) => (
            <li key={c.name} className="flex gap-2 text-small">
              <span aria-hidden className={c.passed ? 'text-delta-good' : 'text-ink-muted'}>{c.passed ? '✓' : '–'}</span>
              <span><span className="font-medium text-ink">{c.name}.</span>{' '}
                <span className="text-ink-secondary">{c.detail}</span></span>
            </li>
          ))}
        </ul>
      </section>
    </>
  )
}

function Figure({ label, value, note }: { label: string; value: string; note: string }) {
  return (
    <div className="rounded-lg border border-line bg-surface p-4 shadow-card">
      <p className="text-small text-ink-secondary">{label}</p>
      <p className="mt-1 text-title font-semibold tabular-nums text-ink">{value}</p>
      <p className="mt-1 text-caption text-ink-muted">{note}</p>
    </div>
  )
}

/** One step of the plan, a full read marked so it is the line the eye finds. */
function PlanLine({ node: n }: { node: PlanNode }) {
  const what = [n.op, n.table && `on ${n.table}`, n.index && `using ${n.index}`].filter(Boolean).join(' ')
  const size = n.granulesTotal ? `granules ${compact(n.granulesRead ?? 0)} of ${compact(n.granulesTotal)}`
    : n.rows ? `rows ≈ ${compact(n.rows)}` : ''
  return (
    <p data-testid={n.full ? 'plan-full' : 'plan-node'}
      className={`whitespace-nowrap px-3 py-0.5 font-mono text-caption ${
        n.full ? 'bg-critical/15 font-medium text-ink' : 'text-ink-secondary'}`}>
      {'\u00a0\u00a0'.repeat(n.depth)}{n.depth > 0 ? '→ ' : ''}{what}{size && `  (${size})`}{n.condition && `  filter: ${n.condition}`}
    </p>
  )
}

function Fix({ r }: { r: Recommendation }) {
  const [copied, setCopied] = useState(false)
  const where = databaseLabel(r.database, r.source)
  return (
    <>
      <section>
        <h3 className="text-body font-semibold text-ink">
          {r.moves?.length ? 'New times for the schedules on' : r.fix.script ? 'Script to run on' : 'Change to run on'} {where.name}
        </h3>
        <p className="mt-1 text-small text-ink-muted">{where.where}</p>
        {r.moves?.length ? (
          <ScheduleMoves moves={r.moves} others={r.otherProjects ?? 0} />
        ) : r.fix.sql ? (
          <pre className="mt-2 overflow-x-auto rounded-md border border-line bg-sunken px-3 py-2.5 font-mono text-caption
                          leading-relaxed text-ink" data-testid="fix-sql"><code>{r.fix.sql}</code></pre>
        ) : (
          <p className="mt-2 text-small text-ink-secondary">This one is a change to the query, not the database.</p>
        )}
      </section>
      {r.fix.sql && (
        <div className="flex flex-wrap items-center gap-2">
          <button type="button" data-testid="fix-copy"
            onClick={() => { void navigator.clipboard?.writeText(r.fix.sql ?? ''); setCopied(true) }}
            className="cursor-pointer rounded-md bg-accent px-3 py-1.5 text-small font-medium text-surface
                       hover:ring-1 hover:ring-baseline">
            {copied ? 'Copied' : 'Copy SQL'}
          </button>
          {r.fix.online && <Tag>does not block writes</Tag>}
        </div>
      )}
      {(r.fix.notes ?? []).length > 0 && (
        <ul className="grid gap-1 text-small text-ink-secondary" data-testid="fix-notes">
          {r.fix.notes?.map((n) => <li key={n}>{n}</li>)}
        </ul>
      )}
      {((r.fix.sql && (!r.fix.script || r.kind === 'summary')) || (r.moves?.length ?? 0) > 0) && <Make r={r} where={where.name} />}
    </>
  )
}

/**
 * The finding in plain words, written by the deployment's model from the
 * checks below, on request: each one is a paid call. Offered only where a
 * model is configured; the checks themselves always say what was found.
 */
function InPlainWords({ r }: { r: Recommendation }) {
  const catalog = useCatalog()
  const advise = useAdvise()
  if (catalog.data?.explain !== true) return null
  if (advise.data) {
    return (
      <p className="rounded-md bg-sunken p-3 text-body text-ink" data-testid="fix-plain">{advise.data.text}</p>
    )
  }
  return (
    <div className="flex flex-wrap items-center gap-2">
      <button type="button" data-testid="fix-explain" disabled={advise.isPending}
        onClick={() => advise.mutate(r.id)} className={SECONDARY}>
        {advise.isPending ? 'Writing…' : 'Explain in plain words'}
      </button>
      {advise.error && (
        <span className="text-small text-delta-bad" role="alert">
          {advise.error instanceof Error ? advise.error.message : 'Could not explain it.'}
        </span>
      )}
    </div>
  )
}

const SECONDARY = `cursor-pointer rounded-md border border-line bg-surface px-3 py-1.5 text-small
                   font-medium text-ink hover:bg-hover`

/**
 * Having the fix made: by Cronos, where a source on this database allows it
 * and the reader administers the organization, or by hand, said here so the
 * queries are measured from now. Running it asks once more, naming the
 * database, because it is somebody's warehouse.
 */
function Make({ r, where }: { r: Recommendation; where: string }) {
  const apply = useApply()
  const [sure, setSure] = useState(false)
  if (apply.isSuccess) {
    return (
      <p className="rounded-md bg-sunken p-3 text-small text-ink" data-testid="fix-made" role="status">
        {apply.data.how === 'cronos'
          ? `Cronos is running it on ${where}. It is under Fixes made, and the queries are measured from now.`
          : 'Recorded. It is under Fixes made, and the queries are measured from now.'}
      </p>
    )
  }
  return (
    <section className="grid gap-2">
      {sure ? (
        <div className="flex flex-wrap items-center gap-2 rounded-md bg-sunken p-3" data-testid="fix-confirm">
          <span className="text-small text-ink">Run this on {where} now? It is written to the audit log.</span>
          <button type="button" data-testid="fix-run" disabled={apply.isPending}
            onClick={() => apply.mutate({ id: r.id, how: 'cronos' })} className={SECONDARY}>
            {apply.isPending ? 'Starting…' : 'Run it'}
          </button>
          <button type="button" onClick={() => setSure(false)} className={SECONDARY}>Cancel</button>
        </div>
      ) : (
        <div className="flex flex-wrap items-center gap-2">
          {r.runnable && (
            <button type="button" data-testid="fix-apply" onClick={() => setSure(true)} className={SECONDARY}>
              Apply on {where}…
            </button>
          )}
          <button type="button" data-testid="fix-by-hand" disabled={apply.isPending}
            onClick={() => apply.mutate({ id: r.id, how: 'hand' })} className={SECONDARY}>
            I applied it
          </button>
        </div>
      )}
      {apply.error && (
        <p className="text-small text-delta-bad" role="alert">
          {apply.error instanceof Error ? apply.error.message : 'Could not make the fix.'}
        </p>
      )}
      <p className="text-caption text-ink-muted">
        {r.kind === 'stagger'
          ? "Change the schedules' crons, then say so here; the new times count from their next runs."
          : r.kind === 'summary'
          ? "Make the summary and point the report at it, then say so here; the report's reads of the summary are measured from then on."
          : r.runnable
          ? 'Cronos re-measures these queries after the change and shows the before and after under Fixes made.'
          : 'Cronos does not run this here: no source on this database allows schema changes. Run it at a quiet time, then say so, and Cronos shows the before and after under Fixes made.'}
      </p>
    </section>
  )
}

function Queries({ queries }: { queries: WorkloadQuery[] }) {
  if (queries.length === 0) {
    return <p className="text-small text-ink-muted">These queries have not run in the window shown.</p>
  }
  return (
    <ul className="grid gap-3" data-testid="fix-queries">
      {queries.map((q) => (
        <li key={`${q.project}/${q.source}/${q.fingerprint}`} className="rounded-md border border-line p-3">
          <div className="flex flex-wrap items-center gap-2 text-small text-ink-secondary">
            <Tag accent>{q.project}</Tag>
            <span>{compact(q.runs)} runs · p95 {duration(q.p95Ms)}</span>
            {q.reports.length > 0 && <span>· {q.reports.join(', ')}</span>}
          </div>
          <pre className="mt-2 overflow-x-auto whitespace-pre-line font-mono text-caption text-ink">{q.sql}</pre>
        </li>
      ))}
    </ul>
  )
}
