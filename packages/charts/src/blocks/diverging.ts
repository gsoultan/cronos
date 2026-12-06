import type { Axis, ChartBlock, Divergence, Level } from '../types'
import { svg, n } from '../svg'
import { canvas, fit, label, measure, sized, type Measure } from '../frame'
import { thin, TICK_PX } from '../axes'
import { chartPanel, host, nothing } from '../chart'
import { el } from '../dom'
import { stands } from '../drill'
import { withTips, type Tips } from '../tip'

const LABEL_PX = 12
const ROW = 30
const BAR = 18

/** A level's colour, from the tone the engine gave it. */
const toneOf = (l?: Level) => `var(--cr-${l?.tone ?? 'neutral'})`

/**
 * A diverging bar: each category's answers as one bar of shares, the
 * negative levels left of a middle line and the positive ones right of it, a
 * middle level astride the line. Read for which way each row leans and how
 * far, which a stack from one end leaves the reader to find.
 */
export function divergingBlock(b: ChartBlock): HTMLElement {
  const panel = chartPanel(b.title)
  const rows = b.divergences ?? []
  const levels = b.levels ?? []
  const x = b.xAxis
  if (!x || rows.length === 0) return nothing(panel)

  const tips = withTips(panel)
  const at = host(panel)
  let entered = false
  sized(at, (width) => {
    const root = draw(width, rows, levels, x, measure(at), tips)
    if (!entered) root.classList.add('enter')
    entered = true
    at.replaceChildren(root)
  })
  panel.append(el('div', { class: 'legend', part: 'legend' }, ...levels.map((l) => {
    const swatch = el('i', { class: 'swatch' })
    swatch.style.background = toneOf(l)
    return el('span', { class: 'key' }, swatch, l.label)
  })))
  return panel
}

function draw(width: number, rows: Divergence[], levels: Level[], axis: Axis, m: Measure, tips: Tips): SVGSVGElement {
  const nameW = Math.min(Math.ceil(Math.max(...rows.map((r) => m(r.label, LABEL_PX)))), width * 0.3)
  const x0 = nameW + 12
  const span = Math.max(1, width - x0 - 4)
  const x = (v: number) => x0 + span * (v - axis.min) / (axis.max - axis.min || 1)
  const floor = rows.length * ROW
  const root = canvas(width, floor + 22)
  const grid = svg('g', { class: 'gridlines' })
  const marks = svg('g', { class: 'marks' })
  const text = svg('g', { class: 'labels' })
  root.append(grid, marks, text)

  const room = span / Math.max(axis.ticks.length - 1, 1)
  const every = thin(Math.max(0, ...axis.ticks.map((t) => m(t.label, TICK_PX))), room)
  axis.ticks.forEach((t, i) => {
    const at = x0 + span * t.at
    grid.append(svg('line', { class: 'gridline', x1: n(at), x2: n(at), y1: 0, y2: n(floor) }))
    if (i % every === 0) text.append(label(at, floor + 16, t.label, 'tick'))
  })

  rows.forEach((r, i) => {
    const mid = i * ROW + ROW / 2
    text.append(label(0, mid + 4, fit(r.label, nameW, LABEL_PX, m), 'name', 'start'))
    r.parts.forEach((p, j) => {
      const level = levels[j]
      if (p.share <= 0 || !level) return
      const left = x(p.from)
      const w = x(p.to) - left
      const part = svg('rect', { class: 'part', part: 'bar', x: n(left), y: n(mid - BAR / 2), width: n(w), height: BAR })
      part.style.fill = toneOf(level)
      tips.bind(part, `${r.label} · ${level.label}`, `${p.said} (${p.formatted})`)
      stands(part, r.label, level.label)
      marks.append(part)
      if (m(p.said, 11) + 6 <= w) {
        const words = label(left + w / 2, mid + 4, p.said, `part-label on-${level.tone}`)
        text.append(words)
      }
    })
  })
  const zero = x(0)
  text.append(svg('line', { class: 'middle-line', x1: n(zero), x2: n(zero), y1: 0, y2: n(floor) }))
  return root
}
