import type { Axis, ChartBlock } from '../types'
import { svg, n } from '../svg'
import { el } from '../dom'
import { cartesian } from '../axes'
import { measure, sized } from '../frame'
import { chartPanel, host, hue, nothing, PLOT_HEIGHT } from '../chart'
import { withTips } from '../tip'

/** Nothing up the side: the dots are the count. */
const FLOOR: Axis = { min: 0, max: 1, ticks: [] }

/**
 * A dot plot: a number's range cut into bins on round numbers, as a
 * histogram's is, and a stack of dots in each — a dot a row, or a round
 * number of rows each where the fullest bin has too many to stack, which a
 * key under the chart says. A count to tally rather than a height to read off
 * a scale, and the same bins underneath.
 */
export function dotplotBlock(b: ChartBlock): HTMLElement {
  const panel = chartPanel(b.title)
  const bins = b.bins ?? []
  const x = b.xAxis
  if (!x || bins.length === 0) return nothing(panel)

  const each = b.perDot ?? 1
  const tallest = Math.max(1, ...bins.map((bin) => stackOf(bin.value, each)))
  const tips = withTips(panel)
  const at = host(panel)
  sized(at, (width) => {
    const c = cartesian({ width, height: PLOT_HEIGHT, m: measure(at), y: FLOOR, x })
    const floor = c.y(0)
    const d = Math.min((c.x(bins[0]!.to) - c.x(bins[0]!.from)) * 0.9, (c.plot.h * 0.95) / tallest)
    for (const bin of bins) {
      const count = stackOf(bin.value, each)
      if (!count) continue
      const mid = (c.x(bin.from) + c.x(bin.to)) / 2
      const g = svg('g', { class: 'stack' })
      for (let k = 0; k < count; k++) {
        const dot = svg('circle', { class: 'dot', cx: n(mid), cy: n(floor - (k + 0.5) * d), r: n(d * 0.42) })
        dot.style.fill = hue(0)
        g.append(dot)
      }
      tips.bind(g, bin.label, `${bin.formatted} ${bin.value === 1 ? 'row' : 'rows'}`)
      c.marks.append(g)
    }
    at.replaceChildren(c.svg)
  })
  if (each > 1) {
    panel.append(el('div', { class: 'legend', part: 'legend' },
      el('span', { class: 'key' }, el('i', { class: 'swatch circle', style: `background: ${hue(0)}` }), `A dot is ${each} rows`)))
  }
  return panel
}

/** How many dots a bin of this many rows stacks, each standing for `each`:
 *  to the nearest, and never none for a bin with a row in it. */
export function stackOf(rows: number, each: number): number {
  return rows > 0 ? Math.max(Math.round(rows / Math.max(each, 1)), 1) : 0
}
