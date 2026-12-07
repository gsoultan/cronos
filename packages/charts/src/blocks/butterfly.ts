import type { ChartBlock, Dumbbell } from '../types'
import { svg } from '../svg'
import { bar, canvas, fit, label, measure, sized, type Measure } from '../frame'
import { chartPanel, host, hue, nothing } from '../chart'
import { el } from '../dom'
import { stands } from '../drill'
import { withTips, type Tips } from '../tip'

const PX = 12
const ROW = 28
const THICK = 18

/**
 * A butterfly: each category named in a middle column, the first of two
 * measures as a bar running left from it and the second running right, both
 * on one scale from nothing — women and men by age band, this region against
 * that one. The two sides are read against each other row by row, which two
 * bar charts side by side leave the reader to line up.
 */
export function butterflyBlock(b: ChartBlock): HTMLElement {
  const panel = chartPanel(b.title)
  const rows = b.dumbbells ?? []
  if (rows.length === 0) return nothing(panel)
  const ends = b.ends ?? []
  const tips = withTips(panel)
  const at = host(panel)
  sized(at, (width) => at.replaceChildren(draw(width, rows, ends, measure(at), tips)))
  if (ends.length === 2) {
    panel.append(el('div', { class: 'legend', part: 'legend' }, ...ends.map((name, i) => {
      const swatch = el('i', { class: 'swatch' })
      swatch.style.background = hue(i)
      return el('span', { class: 'key' }, swatch, name)
    })))
  }
  return panel
}

function draw(width: number, rows: Dumbbell[], ends: string[], m: Measure, tips: Tips): SVGSVGElement {
  const widest = (xs: string[]) => Math.ceil(Math.max(0, ...xs.map((x) => m(x, PX))))
  const half = Math.min(widest(rows.map((r) => r.label)), width * 0.36) / 2 + 10
  const valueW = Math.max(widest(rows.map((r) => r.fromSaid)), widest(rows.map((r) => r.toSaid))) * 1.06 + 8
  const mid = width / 2
  const span = Math.max(1, mid - half - valueW)
  const most = Math.max(...rows.flatMap((r) => [r.from, r.to]), 1e-9)
  const root = canvas(width, rows.length * ROW + 2)
  const marks = svg('g', { class: 'marks' })
  const text = svg('g', { class: 'labels' })
  root.append(marks, text)

  rows.forEach((r, i) => {
    const top = i * ROW + (ROW - THICK) / 2
    const y = top + THICK / 2 + 4
    text.append(label(mid, y, fit(r.label, 2 * half - 12, PX, m), 'name'))
    ;([[r.from, r.fromSaid, -1], [r.to, r.toSaid, 1]] as const).forEach(([v, said, side], k) => {
      const w = Math.max(2, (span * Math.max(v, 0)) / most)
      const x = side < 0 ? mid - half - w : mid + half
      const path = svg('path', {
        class: side < 0 ? 'fill neg' : 'fill', part: 'bar', d: bar(x, top, w, THICK, side < 0 ? 'left' : 'right'),
      })
      path.style.fill = hue(k)
      tips.bind(path, `${ends[k] ?? ''} · ${r.label}`, said)
      marks.append(stands(path, r.label))
      text.append(label(side < 0 ? x - 6 : x + w + 6, y, said, 'value', side < 0 ? 'end' : 'start'))
    })
  })
  return root
}
