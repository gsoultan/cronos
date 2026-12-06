import { Link } from '@tanstack/react-router'
import { duration, speedHint } from '../../lib/performance'
import type { ReportSpeed } from '../../lib/api'

const CARD = 'overflow-hidden rounded-lg border border-line bg-surface shadow-card'

/**
 * The hint over a slow report, for those who may read its performance: how
 * long it takes most people to open, and what the fixes would bring it to,
 * or which block the time goes to. Nothing for a quick report.
 */
export function SpeedHint({ speed, onOpen }: { speed: ReportSpeed; onOpen: () => void }) {
  const h = speedHint(speed)
  if (!h) return null
  return (
    <div className="mb-6 flex flex-wrap items-center gap-3 rounded-lg border border-critical/30 bg-critical/5 px-4 py-3"
      data-testid="speed-hint" role="status">
      {h.kind === 'fixes' && (
        <span className="rounded-full bg-critical/15 px-2 py-px text-micro font-medium text-delta-bad">
          {h.fixes === 1 ? '1 fix' : `${h.fixes} fixes`}
        </span>
      )}
      <span className="flex-1 text-small text-ink">
        This report takes <b>{duration(h.p95Ms)}</b> to open for most people (p95).{' '}
        {h.kind === 'fixes'
          ? <>{h.fixes === 1 ? 'One change' : `${h.fixes} changes`} would bring it to about <b>{duration(h.predictedMs)}</b>.</>
          : <><b>{h.block}</b> takes {duration(h.blockMs)} of it, and no change found so far would make that faster.</>}
      </span>
      <button type="button" onClick={onOpen} data-testid="speed-hint-open"
        className="cursor-pointer rounded-md bg-accent px-3 py-1.5 text-small font-medium text-surface">
        {h.kind === 'fixes' ? 'See fixes' : 'See why'}
      </button>
    </div>
  )
}

/**
 * Where the time goes when the report opens: each block's p95 as a bar,
 * starting where the one before ends, because blocks run one after another.
 * A block a fix would help is marked with it, and the mark opens the fix.
 */
export function SpeedPanel({ speed, order }: { speed: ReportSpeed; order: string[] }) {
  const at = new Map(order.map((t, i) => [t, i]))
  const blocks = speed.blocks.toSorted((a, b) => (at.get(a.block) ?? 1e9) - (at.get(b.block) ?? 1e9))
  const fixNo = new Map(speed.fixes.map((f, i) => [f.id, i + 1]))
  const total = Math.max(speed.p95Ms, 1)
  let start = 0
  return (
    <section className={CARD} data-testid="speed-panel">
      <div className="flex flex-wrap items-baseline justify-between gap-2 border-b border-line px-4 py-3">
        <h2 className="font-semibold text-ink">Where the time goes when it opens</h2>
        <span className="text-small text-ink-muted">
          p95 over {speed.opens} opens in {speed.days} days · blocks run one after another
        </span>
      </div>
      {blocks.length === 0 ? (
        <p className="px-4 py-6 text-small text-ink-muted">Nobody has opened this report in the last {speed.days} days.</p>
      ) : (
        <ul>
          {blocks.map((b) => {
            const left = (start / total) * 100
            start += b.p95Ms
            const slow = (b.fixes?.length ?? 0) > 0
            return (
              <li key={b.block} data-testid="speed-block"
                className="grid grid-cols-[minmax(160px,260px)_1fr_80px] items-center gap-4 border-b border-line px-4 py-2.5 last:border-b-0">
                <span className={`flex flex-wrap items-center gap-1.5 text-small ${slow ? 'font-semibold text-ink' : 'text-ink'}`}>
                  {b.block || 'Report'}
                  {b.fixes?.map((id) => (
                    <Link key={id} to="/org/performance" search={{ fix: id, project: undefined }} data-testid="speed-fix"
                      className="rounded-full bg-critical/15 px-2 py-px text-micro font-medium text-delta-bad">
                      fix {fixNo.get(id)}
                    </Link>
                  ))}
                </span>
                <span className="relative h-2.5">
                  <span className={`absolute inset-y-0 rounded-sm ${slow ? 'bg-critical' : 'bg-accent'}`}
                    style={{ left: `${left}%`, width: `${Math.max((b.p95Ms / total) * 100, 0.8)}%` }} />
                </span>
                <span className={`text-right text-small tabular-nums ${slow ? 'font-semibold text-ink' : 'text-ink'}`}>
                  {duration(b.p95Ms)}
                </span>
              </li>
            )
          })}
        </ul>
      )}
      {speed.fixes.length > 0 && (
        <ol className="grid gap-1 border-t border-line bg-sunken px-4 py-3 text-small text-ink-secondary" data-testid="speed-fixes">
          {speed.fixes.map((f, i) => (
            <li key={f.id}>
              <Link to="/org/performance" search={{ fix: f.id, project: undefined }} className="text-ink underline-offset-2 hover:underline">
                Fix {i + 1}: {f.title}
              </Link>{' '}
              takes about {duration(f.savingMs)} off an open.
            </li>
          ))}
        </ol>
      )}
    </section>
  )
}
