import type { ScheduleMove } from '../../lib/api'

/**
 * A stagger's new times: each of the reader's schedules, its cron now and
 * the one to change it to, in the schedule's own timezone. A cron that is
 * not a plain minute and hour cannot be rewritten for it, so the row says how
 * far to move it instead. Other projects' schedules are only a count.
 */
export function ScheduleMoves({ moves, others }: { moves: ScheduleMove[]; others: number }) {
  return (
    <div className="mt-2 grid gap-2">
      <ul className="overflow-hidden rounded-md border border-line" data-testid="fix-moves">
        {moves.map((m) => (
          <li key={m.schedule} data-testid="fix-move"
            className="flex flex-wrap items-baseline gap-x-4 gap-y-1 border-b border-line px-3 py-2 last:border-b-0">
            <span className="min-w-[160px] flex-1 text-small font-medium text-ink">{m.title || m.schedule}</span>
            <code className="font-mono text-caption text-ink-secondary">{m.cron}</code>
            <span className="text-caption text-ink-muted" aria-hidden>→</span>
            <span data-testid="fix-move-to"
              className={m.byMinutes > 0 && m.to ? 'font-mono text-caption text-ink' : 'text-caption text-ink-secondary'}>
              {m.byMinutes === 0 ? 'keeps its time' : m.to ?? `${m.byMinutes} minutes later, by hand`}
            </span>
            <span className="text-caption text-ink-muted">{m.timezone}</span>
          </li>
        ))}
      </ul>
      {others > 0 && (
        <p className="text-caption text-ink-muted">
          {others === 1 ? 'Another project' : `${others} other projects`} also move{others === 1 ? 's' : ''} a schedule.
        </p>
      )}
    </div>
  )
}
