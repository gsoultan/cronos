import { Tag } from '../StatusPill'
import { databaseLabel, duration } from '../../lib/performance'
import { relativeTime } from '../../lib/format'
import type { AppliedFix } from '../../lib/api'

const CARD = 'mb-6 overflow-hidden rounded-lg border border-line bg-surface shadow-card'
const ROW = 'flex flex-wrap items-center gap-4 border-b border-line px-4 py-3 last:border-b-0'

const STATUS: Record<AppliedFix['status'], { word: string; tone: string }> = {
  running: { word: 'Running', tone: 'bg-sunken text-ink-secondary' },
  applied: { word: 'Applied', tone: 'bg-good/15 text-delta-good' },
  failed: { word: 'Failed', tone: 'bg-critical/15 text-delta-bad' },
}

/**
 * The fixes made lately, and whether they worked: each one's p95 before and
 * since, from the runs after it was made. Until the queries run again there
 * is nothing to compare, and it says so rather than showing a zero.
 */
export function AppliedList({ applied }: { applied: AppliedFix[] }) {
  if (applied.length === 0) return null
  return (
    <section className={CARD} data-testid="applied">
      <h2 className="border-b border-line bg-sunken px-4 py-2.5 font-semibold text-ink">Fixes made</h2>
      <ul>
        {applied.map((a) => (
          <li key={a.id} className={ROW} data-testid="applied-fix">
            <span className="grid min-w-[220px] flex-1 gap-0.5">
              <span className="font-semibold text-ink">{a.title}</span>
              <span className="text-small text-ink-secondary">
                {databaseLabel(a.database, a.projects[0]?.source ?? '').name}
                {' · '}{a.how === 'cronos' ? 'run by Cronos' : 'applied by hand'}{' · '}{relativeTime(a.at)}
              </span>
              {a.error && <span className="text-caption text-delta-bad">{a.error}</span>}
            </span>
            <span className={`rounded-full px-2 py-px text-micro font-medium ${STATUS[a.status].tone}`}
              data-testid="applied-status">
              {STATUS[a.status].word}
            </span>
            <span className="w-60 text-small tabular-nums text-ink" data-testid="applied-measure">
              {a.after
                ? `p95 ${duration(a.before.p95Ms)} → ${duration(a.after.p95Ms)} over ${a.after.runs} runs`
                : a.status === 'failed' ? '' : 'Waiting for these queries to run again'}
            </span>
            <span className="flex flex-wrap gap-1">
              {a.projects.map((s) => <Tag key={`${s.project}/${s.source}`} accent>{s.project}</Tag>)}
              {(a.otherProjects ?? 0) > 0 && <Tag>+{a.otherProjects} more</Tag>}
            </span>
          </li>
        ))}
      </ul>
    </section>
  )
}
