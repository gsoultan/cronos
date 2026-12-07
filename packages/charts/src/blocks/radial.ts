import type { Bar, ChartBlock } from '../types'
import { svg, n } from '../svg'
import { canvas, fit, label, measure, sized, type Measure } from '../frame'
import { chartPanel, host, hue, nothing } from '../chart'
import { el } from '../dom'
import { stands } from '../drill'
import { withTips, type Tips } from '../tip'

const PX = 12
/** As many rings as keep a name's line clear of the next. */
const MOST = 8
/** Three quarters of a turn: the largest ring's sweep, leaving the top left
 *  quarter clear for the names. */
const SWEEP = Math.PI * 1.5

/**
 * A radial bar chart: each category a ring, the largest outermost, its arc
 * swept clockwise from twelve o'clock as far as its value against the
 * largest's three quarters of a turn, over a faint track of the whole. Each
 * ring is named, with its figure, in the quarter the arcs leave clear. A
 * handful of categories at a glance, where a bar chart would be a list.
 */
export function radialBlock(b: ChartBlock): HTMLElement {
  const panel = chartPanel(b.title)
  const all = b.series ?? []
  const rows = all.slice(0, MOST)
  if (rows.length === 0) return nothing(panel)
  const tips = withTips(panel)
  const at = host(panel)
  sized(at, (width) => at.replaceChildren(draw(width, rows, measure(at), tips)))
  if (all.length > MOST) panel.append(el('p', { class: 'unaffected' }, `The largest ${MOST} of ${all.length}.`))
  return panel
}

function draw(width: number, rows: Bar[], m: Measure, tips: Tips): SVGSVGElement {
  // The figures in one column ending at twelve o'clock, the names in one
  // ending before the widest figure. Where the left half is too narrow for
  // them the rings move right and shrink, rather than cut the names.
  const valueW = Math.max(...rows.map((row) => m(row.formatted, PX))) * 1.06
  const need = valueW + Math.max(...rows.map((row) => m(row.label, PX))) + 40
  const cx = Math.min(Math.max(width / 2, need), width * 0.6)
  const r = Math.min(cx - 2, width - cx - 2, 150)
  const cy = r + 2
  const lane = (r * 0.72) / rows.length
  const thick = Math.min(lane * 0.7, 18)
  const most = Math.max(...rows.map((x) => x.value), 1e-9)
  const root = canvas(width, 2 * r + 4)
  const tracks = svg('g', { class: 'gridlines' })
  const marks = svg('g', { class: 'marks' })
  const text = svg('g', { class: 'labels' })
  root.append(tracks, marks, text)
  const ring = (radius: number, sweep: number) => {
    const a = Math.max(sweep, 0.001)
    return `M${n(cx)} ${n(cy - radius)}A${n(radius)} ${n(radius)} 0 ${a > Math.PI ? 1 : 0} 1 ${n(cx + radius * Math.sin(a))} ${n(cy - radius * Math.cos(a))}`
  }
  rows.forEach((row, i) => {
    const radius = r - thick / 2 - i * lane
    const track = svg('path', { class: 'radial-track', d: ring(radius, SWEEP) })
    track.style.strokeWidth = `${n(thick)}px`
    tracks.append(track)
    const arc = svg('path', { class: 'line radial', part: 'bar', pathLength: 1, d: ring(radius, (SWEEP * Math.max(row.value, 0)) / most) })
    arc.style.stroke = hue(i)
    arc.style.strokeWidth = `${n(thick)}px`
    tips.bind(arc, row.label, row.formatted)
    marks.append(stands(arc, row.label))
    const y = cy - radius + 4
    // Clear of the arcs' round ends, which reach half their width back.
    const end = cx - thick / 2 - 6
    text.append(label(end, y, row.formatted, 'value', 'end'),
      label(end - valueW - 8, y, fit(row.label, Math.max(0, end - valueW - 8), PX, m), 'name', 'end'))
  })
  return root
}
