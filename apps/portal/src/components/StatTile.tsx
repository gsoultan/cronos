import { StatTrend, type Tone, type TrendPoint } from './StatTrend'
import { percent } from '../lib/format'
import type { Delta, Goal } from '@cronos/charts'

interface Props {
  label: string
  value: string
  /** Signed change against a named period, for a figure worked out here. */
  delta?: number
  deltaPeriod?: string
  /** False when a rise is bad — overdue amounts, error rates, days late. */
  upIsGood?: boolean
  /** The change the engine worked out: its last period against the one before. */
  change?: Delta
  /** The figure per period, oldest first. Numbers alone, or labelled. */
  trend?: number[] | TrendPoint[]
  /** Exactly one tile per view may be the hero. */
  hero?: boolean
  /**
   * The longest figure among the tiles drawn beside this one. Sized by it
   * rather than by its own value, so every figure in a report is one size:
   * sized each by its own, "3" and "154,652" were two sizes side by side.
   */
  fit?: string
  /** The figure against its target, as the engine worked it out. */
  goal?: Goal
}

/**
 * A figure, what it did, and how it got there.
 *
 * Label and the period it is for across the top; the figure; a chip with its
 * last change, green when that is good news and red when it is not, with an
 * arrow so it never relies on colour alone; the target, when it has one; and
 * its periods as a filled line along the foot of the card, in the chip's
 * colour. Each part is drawn only when the definition gives it something to
 * say, so a bare count is still a clean card with a number on it.
 *
 * The engine's change was computed, sent and never shown: the tile drew a
 * grey sparkline beside the number and nothing said whether the month was a
 * good one.
 */
export function StatTile({
  label, value, delta, deltaPeriod, upIsGood = true, change, trend, hero, goal, fit,
}: Props) {
  // A change with no direction is a sentence: nothing to compare with.
  const none = change?.dir === 'none' ? change.label : undefined
  const chip = none !== undefined ? null
    : change ? chipOf(change) : delta !== undefined ? chipOfNumber(delta, upIsGood, deltaPeriod) : null
  const points: TrendPoint[] = (trend ?? []).map((t, i) =>
    (typeof t === 'number' ? { label: `Period ${i + 1}`, value: t } : t))
  // The periods the figure adds up — the report's whole range, or what a
  // reader filtered it to — rather than the last of them: the figure is
  // their total, and "Oct 2026" over a year's revenue said it was October's.
  const period = points.length > 1 && typeof trend?.[0] !== 'number'
    ? `${points[0]!.label} – ${points.at(-1)!.label}` : undefined

  return (
    /* flex-1 so tiles in one strip are one height, in the report's strip
       and on the canvas, whatever each holds below its figure. overflow-hidden
       so the trend runs to the card's rounded edges. */
    <div className="flex flex-1 flex-col overflow-hidden rounded-lg border border-line bg-surface p-4 shadow-card">
      <div className="mb-2 flex items-baseline justify-between gap-3">
        <p className="min-w-0 truncate text-small text-ink-secondary">{label}</p>
        {period && <p className="shrink-0 text-caption text-ink-muted" data-testid="stat-period">{period}</p>}
      </div>
      {/* min-w-0 so the number cannot push its own tile open. */}
      <span className={`min-w-0 font-semibold leading-[1.1] tracking-tight text-ink tabular-nums
                        ${size(fit ?? value, hero)}`}>
        {value}
      </span>
      {chip && (
        <p style={{ marginTop: 10 }} className="flex flex-wrap items-center gap-1.5 text-caption" data-testid="stat-change">
          <span className="inline-flex items-center gap-1 rounded-full px-2 py-0.5 font-semibold tabular-nums"
            style={{ color: TEXT[chip.tone], background: `color-mix(in srgb, ${TEXT[chip.tone]} 12%, transparent)` }}>
            <span aria-hidden>{chip.arrow}</span>{chip.value}
          </span>
          {chip.label && <span className="text-ink-muted">{chip.label}</span>}
        </p>
      )}
      {none && (
        <p style={{ marginTop: 10 }} className="text-caption text-ink-muted" data-testid="stat-change">
          {none}
        </p>
      )}
      {goal && <GoalBar goal={goal} />}
      {/* Pushed to the foot, so trends in one strip share a baseline. */}
      {points.length > 1 && (
        <div className="mt-auto">
          <StatTrend points={points} tone={chip?.tone ?? 'flat'} />
        </div>
      )}
    </div>
  )
}

interface Chip { tone: Tone; arrow: string; value: string; label?: string }

function chipOf(d: Delta): Chip {
  // "+0.0%" moved nowhere, whichever way the sign fell.
  const flat = /^[+-]?0(\.0+)?%?$/.test(d.value.replace(/[^0-9.%+-]/g, ''))
  return {
    tone: flat ? 'flat' : d.good ? 'good' : 'bad',
    arrow: flat ? '→' : d.dir === 'up' ? '▲' : '▼',
    value: d.value.replace(/^[+-]/, ''),
    label: d.label,
  }
}

function chipOfNumber(delta: number, upIsGood: boolean, period?: string): Chip {
  return {
    tone: delta === 0 ? 'flat' : delta > 0 === upIsGood ? 'good' : 'bad',
    arrow: delta > 0 ? '▲' : delta < 0 ? '▼' : '→',
    value: percent(Math.abs(delta)),
    label: period ? `vs ${period}` : undefined,
  }
}

const TEXT: Record<Tone, string> = {
  good: 'var(--color-delta-good)',
  bad: 'var(--color-delta-bad)',
  flat: 'var(--color-ink-secondary)',
}

/**
 * How far along the figure is: a bar to its target, full and in the good
 * tone once it is reached, with a tick where the target fell when the figure
 * is past it — so 120% is not drawn as the same bar as 100%.
 */
export function GoalBar({ goal }: { goal: Goal }) {
  const done = goal.share >= 1
  const width = Math.max(0, Math.min(goal.share, 1)) * 100
  return (
    <div className="mt-3" data-testid="stat-goal">
      <div className="relative h-1.5 rounded-full bg-line" role="img"
        aria-label={`${goal.said} of ${goal.label.toLowerCase()} ${goal.value}`}>
        <div className={`absolute inset-y-0 left-0 rounded-full ${done ? 'bg-delta-good' : 'bg-accent'}`}
          style={{ width: `${width}%` }} />
        {goal.share > 1 && (
          <div className="absolute -inset-y-1 w-0.5 -translate-x-1/2 bg-ink"
            style={{ left: `${100 / goal.share}%` }} />
        )}
      </div>
      <p className="mt-1.5 text-caption text-ink-muted tabular-nums">
        <span className="font-semibold text-ink">{goal.said}</span>
        {' '}of {goal.label.toLowerCase()} {goal.value}
      </p>
    </div>
  )
}

/**
 * How big a figure can be without leaving its tile.
 *
 * The hero size is 48px, and the tile it sits in is a quarter of the report
 * width. "154,651.50" at 48px is wider than that — so the primary number of the
 * demo's primary report rendered *through* the tile beside it, half of it
 * behind the neighbouring card. It looked like a rendering fault rather than a
 * number, which on the one figure a reader looks at first is as bad as being
 * wrong.
 *
 * It went unseen because the fixture's hero value is a short one; a real
 * warehouse produced a longer one on the first report anybody built.
 *
 * Steps rather than a fluid clamp: a currency figure is read by comparing it
 * with the one beside it, and two tiles whose type size drifts continuously
 * with their contents are harder to compare than two at the same size. Thirteen
 * characters is roughly where 48px stops fitting a quarter-width tile — a
 * billion with decimals, or a long non-currency string.
 */
export function size(value: string, hero?: boolean): string {
  if (!hero) return 'text-display'
  if (value.length <= 9) return 'text-hero'
  if (value.length <= 13) return 'text-[36px]'
  // Past this, the tile is the constraint rather than the type scale, and a
  // figure nobody can read is worse than a small one.
  return 'text-display'
}
