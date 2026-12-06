import type { ReportCheck } from '../../lib/moves'
import { CARD, GOOD, HEAD, LOOK, ROW } from './styles'

/**
 * Each report drawn on both sources, block by block: the claim the move
 * makes, checked the way a reader would check it.
 */
export function CompareCard({ checks }: { checks: ReportCheck[] }) {
  const same = checks.filter((c) => !c.problem && c.blocks.every((b) => b.same)).length
  return (
    <section className={CARD} data-testid="move-compare">
      <div className={HEAD}>
        <h2 className="text-lead font-semibold text-ink">Results on both sources</h2>
        <span className="text-small text-ink-muted">{same} of {checks.length} reports match</span>
      </div>
      <ul>
        {checks.map((c) => (
          <li key={c.report} className={`${ROW} items-start`}>
            <span className="grid min-w-[220px] flex-1 gap-1">
              <span className="font-semibold text-ink">{c.title || c.report}</span>
              {c.problem && <span className="text-small text-delta-bad">{c.problem}</span>}
              {c.blocks.map((b, i) => (
                <span key={`${b.title}${i}`} className="grid gap-0.5 text-small">
                  <span className={b.same ? 'text-ink-secondary' : 'text-ink'}>
                    {b.same ? '✓' : '✗'} {b.title || 'Untitled block'}
                  </span>
                  {b.note && <span className="pl-4 text-caption text-ink-muted">{b.note}</span>}
                </span>
              ))}
            </span>
            <span className={!c.problem && c.blocks.every((b) => b.same) ? GOOD : LOOK}>
              {c.problem ? 'Does not render' : c.blocks.every((b) => b.same) ? 'Matches' : 'Differs'}
            </span>
          </li>
        ))}
      </ul>
    </section>
  )
}
