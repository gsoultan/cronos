import { Button } from '@mantine/core'
import { Tag } from '../StatusPill'
import {
  canReplace, indexLabel, keeping, versionCandidates, withUpdates,
  type Copied, type Plan, type TablePlan, type Tuning,
} from '../../lib/moves'
import { CARD, GOOD, HEAD, LOOK, QUIET, ROW } from './styles'

export type CopyState = { state: 'idle' } | { state: 'copying' } | { state: 'done'; copied: Copied } | { state: 'failed'; error: string }

/**
 * The tables the moved datasets read, and how the target will keep each.
 *
 * The one decision worth a person's attention is whether a table's rows
 * change: it decides upsert or append everywhere, and on ClickHouse the
 * engine and whether reports read with FINAL. It is guessed from a key and an
 * updated_at, and the guess is a switch here rather than a setting somewhere.
 */
export function TablesCard({ plan, copies, onTuning, onCopy, onCopyAll }: {
  plan: Plan
  copies: Record<string, CopyState>
  onTuning: (target: string, tu: Tuning) => void
  onCopy: (t: TablePlan) => void
  onCopyAll: () => void
}) {
  const waiting = plan.tables.filter((t) => !t.problem && copies[t.target]?.state !== 'done')
  return (
    <section className={CARD} data-testid="move-tables">
      <div className={HEAD}>
        <div>
          <h2 className="text-lead font-semibold text-ink">
            {plan.tables.length} table{plan.tables.length === 1 ? '' : 's'} to copy into {plan.to}
          </h2>
          <p className="text-small text-ink-secondary">
            Keyed and indexed for what the reports filter, join and group on. Copying again updates rows already there.
          </p>
        </div>
        <Button variant="default" disabled={waiting.length === 0} onClick={onCopyAll}
          data-testid="copy-all">Copy {waiting.length === plan.tables.length ? 'all' : 'the rest'}</Button>
      </div>
      <ul>
        {plan.tables.map((t) => (
          <TableRow key={t.target} plan={plan} t={t} copy={copies[t.target] ?? { state: 'idle' }}
            onTuning={(tu) => onTuning(t.target, tu)} onCopy={() => onCopy(t)} />
        ))}
      </ul>
    </section>
  )
}

function TableRow({ plan, t, copy, onTuning, onCopy }: {
  plan: Plan; t: TablePlan; copy: CopyState; onTuning: (tu: Tuning) => void; onCopy: () => void
}) {
  const version = t.tuning.version ?? versionCandidates(t).find((c) => /updated|modified|changed|version/i.test(c)) ?? ''
  return (
    <li className={ROW} data-testid="move-table">
      <span className="grid min-w-[220px] flex-1 gap-1">
        <span className="font-semibold text-ink">
          {t.source}</span>
        {t.source !== t.target && <span className="text-small text-ink-muted">copied as {t.target}</span>}
        <span className="text-small text-ink-secondary">
          {t.stats.rows.toLocaleString('en')} rows · {keeping(plan, t)}
        </span>
        <span className="flex flex-wrap gap-1">
          {(t.tuning.indexes ?? []).map((ix) => (
            <span key={indexLabel(ix)} title={ix.why}><Tag>{indexLabel(ix)}</Tag></span>
          ))}
        </span>
        {t.problem && <span className="text-small text-delta-bad">{t.problem}</span>}
      </span>
      <label className="flex cursor-pointer items-center gap-2 text-small whitespace-nowrap text-ink"
        title="Rows change after they are written: keep the latest by a version column.">
        <input type="checkbox" checked={!!t.tuning.version} data-testid="rows-change"
          disabled={!canReplace(t) || copy.state !== 'idle'}
          onChange={(e) => onTuning(withUpdates(plan, t, e.currentTarget.checked ? version : ''))} />
        Rows get updated
      </label>
      <CopyStatus t={t} copy={copy} onCopy={onCopy} />
    </li>
  )
}

function CopyStatus({ t, copy, onCopy }: { t: TablePlan; copy: CopyState; onCopy: () => void }) {
  switch (copy.state) {
    case 'copying':
      return <span className={QUIET}>Copying…</span>
    case 'done':
      return <span className={GOOD} data-testid="copied">
        {copy.copied.created ? 'Created, ' : 'Updated, '}{copy.copied.rows.toLocaleString('en')} rows
      </span>
    case 'failed':
      return (
        <span className="flex max-w-[420px] items-baseline gap-2">
          <span className={LOOK}>Failed</span>
          <span className="text-caption text-ink-secondary">{copy.error}</span>
          <button type="button" className="cursor-pointer text-small underline" onClick={onCopy}>Retry</button>
        </span>
      )
  }
  return (
    <span className="flex items-center gap-2">
      {t.exists && <span className={QUIET} title="A table of this name is already there; copying writes into it.">Already there</span>}
      <Button size="xs" variant="default" disabled={!!t.problem} onClick={onCopy}>Copy</Button>
    </span>
  )
}
