import type { ChartBlock, Segment } from '../types'
import { svg, n } from '../svg'
import { canvas, fit, label, measure, sized, type Measure } from '../frame'
import { chartPanel, host, hue, nothing, PLOT_HEIGHT } from '../chart'
import { el } from '../dom'
import { stands } from '../drill'
import { withTips, type Tips } from '../tip'

const LABEL_PX = 11
const GAP = 2

/**
 * A marimekko: each category a column as wide as its share of the whole, its
 * series stacked down it by their shares of the column. How big each segment
 * is and who holds how much of it, read at once, which a stacked bar of
 * equal widths leaves the reader to weigh against the totals.
 *
 * Each part carries its share where the share fits, and each column its name
 * and its share of the whole under it, thinned where columns are too narrow.
 */
export function mekkoBlock(b: ChartBlock): HTMLElement {
  const panel = chartPanel(b.title)
  const cols = b.segments ?? []
  if (cols.length === 0) return nothing(panel)

  const tips = withTips(panel)
  const at = host(panel)
  let entered = false
  sized(at, (width) => {
    const root = draw(width, cols, measure(at), tips)
    if (!entered) root.classList.add('enter')
    entered = true
    at.replaceChildren(root)
  })
  panel.append(el('div', { class: 'legend', part: 'legend' }, ...(cols[0]?.parts ?? []).map((p) => {
    const swatch = el('i', { class: 'swatch' })
    swatch.style.background = hue(p.slot)
    return el('span', { class: 'key' }, swatch, p.label)
  })))
  return panel
}

function draw(width: number, cols: Segment[], m: Measure, tips: Tips): SVGSVGElement {
  const h = PLOT_HEIGHT
  const root = canvas(width, h + 36)
  const marks = svg('g', { class: 'marks' })
  const text = svg('g', { class: 'labels' })
  root.append(marks, text)
  for (const c of cols) {
    const x = c.from * width
    const w = (c.to - c.from) * width - GAP
    if (w <= 0) continue
    for (const p of c.parts) {
      const y = p.from * h
      const ph = (p.to - p.from) * h - GAP
      if (ph <= 0) continue
      const part = svg('rect', { class: 'part', part: 'bar', x: n(x), y: n(y), width: n(w), height: n(ph), rx: 2 })
      part.style.fill = hue(p.slot)
      tips.bind(part, `${c.label} · ${p.label}`, `${p.formatted} (${p.said} of ${c.label})`)
      stands(part, c.label, p.label)
      marks.append(part)
      if (m(p.said, LABEL_PX) + 6 <= w && ph >= 16) {
        text.append(label(x + w / 2, y + ph / 2 + 4, p.said, `part-label on-series-${p.slot % 8 + 1}`))
      }
    }
    // The column's name, and its share of the whole under it, where they fit.
    if (m(c.label, LABEL_PX) <= w || w >= 28) {
      text.append(label(x + w / 2, h + 15, fit(c.label, w, LABEL_PX, m), 'tick'))
      if (m(c.said, LABEL_PX) <= w) text.append(label(x + w / 2, h + 30, c.said, 'tick muted'))
    }
  }
  return root
}
