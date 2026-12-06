import type { Candle, ChartBlock } from '../types'
import { svg, n } from '../svg'
import { cartesian, type Cartesian } from '../axes'
import { measure, sized } from '../frame'
import { chartPanel, host, nothing, PLOT_HEIGHT } from '../chart'
import { el } from '../dom'
import { stands } from '../drill'
import { withTips, type Tips } from '../tip'

/**
 * A candlestick: each period's wick from its low to its high, and over it a
 * body from where it opened to where it closed — the rising tone where it
 * closed at or above its open, the falling one where it closed below. A
 * line through the closes says where a price ended; this says how far it
 * travelled getting there.
 *
 * The scale is over where the prices are rather than from nothing, as the
 * engine read it.
 */
export function candleBlock(b: ChartBlock): HTMLElement {
  const panel = chartPanel(b.title)
  const candles = b.candles ?? []
  const y = b.yAxis
  if (!y || candles.length === 0) return nothing(panel)

  const tips = withTips(panel)
  const at = host(panel)
  let entered = false
  sized(at, (width) => {
    const c = cartesian({ width, height: PLOT_HEIGHT, m: measure(at), y,
      categories: candles.map((k) => k.label), references: b.references })
    candles.forEach((k, i) => drawCandle(c, k, i, tips))
    c.nameReferences()
    if (!entered) c.svg.classList.add('enter')
    entered = true
    at.replaceChildren(c.svg)
  })
  panel.append(el('div', { class: 'legend', part: 'legend' },
    el('span', { class: 'key' }, el('i', { class: 'swatch gap-good' }), 'Closed higher'),
    el('span', { class: 'key' }, el('i', { class: 'swatch gap-bad' }), 'Closed lower')))
  return panel
}

function drawCandle(c: Cartesian, k: Candle, i: number, tips: Tips) {
  const band = c.band(i)
  const w = Math.max(Math.min(band.w * 0.6, 28), 2)
  const mid = band.x + band.w / 2
  const top = c.y(Math.max(k.open, k.close))
  const bottom = c.y(Math.min(k.open, k.close))
  const tone = k.up ? 'gap-good' : 'gap-bad'
  const g = svg('g', { class: `candle ${tone}`, part: 'candle' })
  g.append(
    svg('line', { class: 'wick', x1: n(mid), y1: n(c.y(k.high)), x2: n(mid), y2: n(c.y(k.low)) }),
    svg('rect', { class: 'candle-body', x: n(mid - w / 2), y: n(top), width: n(w),
      height: n(Math.max(bottom - top, 1)), rx: 1.5 }))
  const [open, high, low, close] = k.said
  tips.bind(g, k.label, `open ${open} · high ${high} · low ${low} · close ${close}`)
  stands(g, k.label)
  c.marks.append(g)
}
