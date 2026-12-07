import { useEffect, useId, useRef, useState } from 'react'
import { useMeasure } from '../lib/useMeasure'

/** One period of a figure's trend, as the engine labelled and formatted it. */
export interface TrendPoint {
  label: string
  value: number
  formatted?: string
}

/** Which way the figure's last change reads: news to celebrate, to worry about, or neither. */
export type Tone = 'good' | 'bad' | 'flat'

const HEIGHT = 56
/** Room above the highest point for the end dot and its ring. */
const TOP = 8

/**
 * A figure's periods as a filled line along the foot of its card.
 *
 * It replaces a 96px sparkline beside the number, which had no room for a
 * shape and no colour of its own: the line said "a trend exists" and nothing
 * about it. Edge to edge, it is wide enough to read a season in, and it takes
 * the colour of the figure's last change — green when that is good news, red
 * when it is not, which a definition decides (an overdue amount rising is
 * red) — so the card says in one glance what the number did.
 *
 * Drawn in on first sight: the line runs left to right and the fill rises
 * under it, so the eye follows the periods in order. Nobody who has asked for
 * less motion gets any.
 *
 * Hovering reads a period back: its name and its value as the engine wrote it.
 */
export function StatTrend({ points, tone }: { points: TrendPoint[]; tone: Tone }) {
  const [box, width] = useMeasure<HTMLDivElement>()
  const [at, setAt] = useState<number | null>(null)
  const line = useRef<SVGPathElement | null>(null)
  const fill = useRef<SVGPathElement | null>(null)
  const id = useId()

  const n = points.length
  const values = points.map((p) => p.value)
  const min = Math.min(...values)
  const max = Math.max(...values)
  const span = max - min || 1
  const x = (i: number) => (width * i) / Math.max(n - 1, 1)
  const y = (v: number) => TOP + (1 - (v - min) / span) * (HEIGHT - TOP - 4)
  const path = smooth(points.map((p, i) => [x(i), y(p.value)] as const))
  const area = `${path}L${width} ${HEIGHT}L0 ${HEIGHT}Z`
  const colour = TONE[tone]

  useEffect(() => {
    if (width === 0 || matchMedia('(prefers-reduced-motion: reduce)').matches) return
    line.current?.animate(
      [{ strokeDashoffset: 1 }, { strokeDashoffset: 0 }],
      { duration: 900, easing: 'cubic-bezier(0.2, 0.7, 0.2, 1)' })
    fill.current?.animate(
      [{ opacity: 0, transform: 'translateY(8px)' }, { opacity: 1, transform: 'none' }],
      { duration: 700, delay: 200, easing: 'ease-out', fill: 'backwards' })
  }, [width > 0, path]) // eslint-disable-line react-hooks/exhaustive-deps

  if (n < 2) return null
  const shown = at ?? n - 1
  const point = points[shown]!
  return (
    /* Out to the card's edges: margins rather than utility classes, which
       would be written into the stylesheet every first screen loads. */
    <div ref={box} className="relative" style={{ height: HEIGHT, margin: '12px -16px -16px' }}
      data-testid="stat-trend"
      onMouseLeave={() => setAt(null)}
      onMouseMove={(e) => {
        const r = e.currentTarget.getBoundingClientRect()
        const i = Math.round(((e.clientX - r.left) / r.width) * (n - 1))
        setAt(Math.max(0, Math.min(n - 1, i)))
      }}>
      {width > 0 && (
        <svg width={width} height={HEIGHT} className="block overflow-visible" role="img"
          aria-label={`${points[0]!.label} to ${points[n - 1]!.label}: ${points.map((p) => p.formatted ?? p.value).join(', ')}`}>
          <defs>
            <linearGradient id={id} x1="0" x2="0" y1="0" y2="1">
              <stop offset="0" stopColor={colour} stopOpacity={0.22} />
              <stop offset="1" stopColor={colour} stopOpacity={0} />
            </linearGradient>
          </defs>
          <path ref={fill} d={area} fill={`url(#${id})`} />
          <path ref={line} d={path} fill="none" stroke={colour} strokeWidth={2}
            strokeLinecap="round" strokeLinejoin="round" pathLength={1} strokeDasharray="1 0" />
          {at !== null && (
            <line x1={x(shown)} x2={x(shown)} y1={0} y2={HEIGHT} stroke="var(--color-line)" />
          )}
          <circle cx={x(shown)} cy={y(point.value)} r={4} fill={colour}
            stroke="var(--color-surface)" strokeWidth={2} />
        </svg>
      )}
      {at !== null && (
        /* Above the line, kept inside the card at either end. */
        <div role="status" className="pointer-events-none absolute whitespace-nowrap rounded-md
                                      bg-ink px-2 py-0.5 text-caption text-surface shadow-pop"
          style={{ top: -28, left: Math.min(Math.max(x(shown) - 60, 8), Math.max(width - 128, 8)) }}>
          {point.label} · <span className="font-semibold tabular-nums">{point.formatted ?? point.value}</span>
        </div>
      )}
    </div>
  )
}

/** The theme's own good and bad, so a dark page gets its dark-page greens and reds. */
const TONE: Record<Tone, string> = {
  good: 'var(--color-delta-good)',
  bad: 'var(--color-delta-bad)',
  flat: 'var(--color-accent)',
}

/**
 * A line through the points that bends between them rather than at them, and
 * never overshoots one: monotone cubic interpolation (Fritsch–Carlson), so a
 * month that dipped is drawn dipping and no curve invents a peak or a trough
 * between two periods that the data does not have.
 */
export function smooth(pts: readonly (readonly [number, number])[]): string {
  const n = pts.length
  if (n === 0) return ''
  const f = (v: number) => v.toFixed(1)
  if (n < 3) return pts.map(([px, py], i) => `${i ? 'L' : 'M'}${f(px)} ${f(py)}`).join('')
  const dx: number[] = []
  const m: number[] = []
  for (let i = 0; i < n - 1; i++) {
    dx.push(pts[i + 1]![0] - pts[i]![0])
    m.push((pts[i + 1]![1] - pts[i]![1]) / (dx[i] || 1))
  }
  // Tangents: the mean of the slopes either side, flat at a turn.
  const t = pts.map((_, i) => {
    if (i === 0) return m[0]!
    if (i === n - 1) return m[n - 2]!
    const a = m[i - 1]!, b = m[i]!
    return a * b <= 0 ? 0 : (3 * (dx[i - 1]! + dx[i]!)) /
      ((2 * dx[i]! + dx[i - 1]!) / a + (dx[i]! + 2 * dx[i - 1]!) / b)
  })
  let d = `M${f(pts[0]![0])} ${f(pts[0]![1])}`
  for (let i = 0; i < n - 1; i++) {
    const [x0, y0] = pts[i]!, [x1, y1] = pts[i + 1]!
    const h = dx[i]! / 3
    d += `C${f(x0 + h)} ${f(y0 + t[i]! * h)} ${f(x1 - h)} ${f(y1 - t[i + 1]! * h)} ${f(x1)} ${f(y1)}`
  }
  return d
}
