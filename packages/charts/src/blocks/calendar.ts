import type { ChartBlock, Day } from '../types'
import { svg, n } from '../svg'
import { canvas, label, measure, sized, type Measure } from '../frame'
import { chartPanel, host, nothing } from '../chart'
import { rampLegend } from '../legend'
import { stands } from '../drill'
import { withTips, type Tips } from '../tip'
import { RAMP_STEPS } from '../palette'
import { stops } from './heatmap'

const DAY = 86_400_000
const WEEK_MS = 7 * DAY
const LEFT = 34
/** A day's square: as large as the panel's width allows, between these, in
 *  whole pixels. Its height follows, so it changes only when the width moves
 *  a whole cell's worth — a height that followed every pixel of width changed
 *  inside its own resize, a loop WebKit reports. Narrower than the smallest,
 *  the panel scrolls. */
const SMALLEST = 8
const LARGEST = 15
/** The most weeks a row holds: a year's worth. */
const ROW_WEEKS = 53
/** A row of weeks: the months' names over seven rows of days, and a gap. */
const rowOf = (cell: number) => cell * 7 + 30
const TOP = 18
const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']
const WEEK = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat']
/** Every other weekday named down the left, Monday first. */
const SIDE = ['Mon', '', 'Wed', '', 'Fri', '', '']

/**
 * A calendar: a measure per day, in rows of weeks with Monday at the top, each
 * day shaded by the quantile it falls in. What it shows is the shape of a
 * working week and of a season, which a line through the same days smooths
 * away. A day with nothing in it is an outline — "none" and "nearly none" must
 * not look alike — and the shades are keyed underneath.
 *
 * It runs from the first month with data to the last, not from January to
 * December: twelve months from November were drawn as two calendar years, the
 * first of them ten months of empty outlines, which read as a year with
 * nothing in it rather than a year not asked about. The year is named on the
 * first month of each row and on every January.
 */
export function calendarBlock(b: ChartBlock): HTMLElement {
  const panel = chartPanel(b.title)
  const days = b.days ?? []
  const firstDay = days[0]
  const lastDay = days[days.length - 1]
  if (!firstDay || !lastDay) return nothing(panel)

  const tips = withTips(panel)
  const at = host(panel)
  at.classList.add('scrolls')
  const byDate = new Map(days.map((d) => [d.date, d]))
  const from = monthOf(firstDay.date)
  const to = endOfMonth(lastDay.date)
  // The Monday on or before the first day drawn: where the first column starts.
  const monday = from - ((new Date(from).getUTCDay() + 6) % 7) * DAY
  const weeks = Math.floor((to - monday) / WEEK_MS) + 1
  const rows = Math.ceil(weeks / ROW_WEEKS)
  const across = Math.min(weeks, ROW_WEEKS)
  sized(at, (width) => {
    const cell = Math.max(SMALLEST, Math.min(LARGEST, Math.floor((width - LEFT - 4) / across)))
    const root = canvas(Math.max(width, LEFT + across * cell + 4), rows * rowOf(cell))
    for (let r = 0; r < rows; r++) {
      const start = monday + r * ROW_WEEKS * WEEK_MS
      row(root, cell, Math.max(start, from), Math.min(start + ROW_WEEKS * WEEK_MS - DAY, to), start,
        r * rowOf(cell) + TOP, byDate, tips, measure(at))
    }
    at.replaceChildren(root)
  })
  const key = rampLegend(stops(days))
  if (key) panel.append(key)
  return panel
}

/** Midnight UTC on the first of a date's month. */
function monthOf(date: string): number {
  return Date.UTC(Number(date.slice(0, 4)), Number(date.slice(5, 7)) - 1, 1)
}

/** Midnight UTC on the last day of a date's month. */
function endOfMonth(date: string): number {
  return Date.UTC(Number(date.slice(0, 4)), Number(date.slice(5, 7)), 1) - DAY
}

/** One row's days, from `first` to `last`, its columns counted from `monday`. */
function row(into: SVGSVGElement, cell: number, first: number, last: number, monday: number, top: number,
  byDate: Map<string, Day>, tips: Tips, m: Measure) {
  SIDE.forEach((w, i) => { if (w) into.append(label(LEFT - 6, top + i * cell + cell * 0.72, w, 'tick', 'end')) })
  let yearSaid = false
  // Where the last month's name ended: a name that would run into it is
  // left out, as an axis leaves out a tick it has no room for.
  let free = 0
  for (let t = first; t <= last; t += DAY) {
    const d = new Date(t)
    const x = LEFT + Math.floor(Math.round((t - monday) / DAY) / 7) * cell
    const day = byDate.get(d.toISOString().slice(0, 10))
    const step = Math.min(day?.step ?? 0, RAMP_STEPS - 1) + 1
    const box = svg('rect', { class: day ? `cell s${step}` : 'cell none', part: 'day',
      x: n(x + 0.5), y: n(top + ((d.getUTCDay() + 6) % 7) * cell + 0.5), width: n(cell - 2), height: n(cell - 2), rx: 2 })
    if (day) {
      box.style.fill = `var(--cr-ramp-${step})`
      tips.bind(box, `${WEEK[d.getUTCDay()]} ${d.getUTCDate()} ${MONTHS[d.getUTCMonth()]} ${d.getUTCFullYear()}`, day.formatted)
      stands(box, day.date)
    }
    into.append(box)
    if (d.getUTCDate() === 1) {
      const month = MONTHS[d.getUTCMonth()] ?? ''
      const named: boolean = !yearSaid || d.getUTCMonth() === 0
      const text = named ? `${month} ${d.getUTCFullYear()}` : month
      const w = m(text, 11) + (named ? 6 : 0)
      if (x >= free && x + w <= into.viewBox.baseVal.width) {
        into.append(label(x, top - 6, text, named ? 'tick year' : 'tick', 'start'))
        free = x + w + 6
        yearSaid ||= named
      }
    }
  }
}
