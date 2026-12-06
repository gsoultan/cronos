import type { ChartBlock, Group } from '../types'
import { svg, n } from '../svg'
import { canvas, fit, label, measure, sized, type Measure } from '../frame'
import { thin, TICK_PX } from '../axes'
import { chartPanel, host, hue, nothing } from '../chart'
import { stands } from '../drill'
import { withTips, type Tips } from '../tip'

const LABEL_PX = 12
const ROW = 30
const DOT = 9

/**
 * A bump chart: each series' place in each bucket, first at the top, as a
 * line from bucket to bucket, the place written in its dot and the series
 * named at both ends. Who led when and who overtook whom, which the values
 * bury under their scale.
 */
export function bumpBlock(b: ChartBlock): HTMLElement {
  const panel = chartPanel(b.title)
  const groups = b.groups ?? []
  if (groups.length === 0 || (groups[0]?.bars.length ?? 0) === 0) return nothing(panel)
  const tips = withTips(panel)
  const at = host(panel)
  let entered = false
  sized(at, (width) => {
    const root = draw(width, groups, measure(at), tips)
    if (!entered) root.classList.add('enter')
    entered = true
    at.replaceChildren(root)
  })
  return panel
}

function draw(width: number, groups: Group[], m: Measure, tips: Tips): SVGSVGElement {
  const buckets = groups[0]?.bars.map((bar) => bar.label) ?? []
  const side = Math.min(Math.ceil(Math.max(...groups.map((g) => m(g.label, LABEL_PX)))) + 10, width * 0.2)
  const span = Math.max(1, width - 2 * side)
  const x = (i: number) => side + span * (i + 0.5) / buckets.length
  const y = (r: number) => (r - 0.5) * ROW
  const floor = groups.length * ROW
  const root = canvas(width, floor + 22)
  const lines = svg('g', { class: 'marks' })
  const dots = svg('g', { class: 'marks' })
  const text = svg('g', { class: 'labels' })
  root.append(lines, dots, text)

  const every = thin(Math.max(0, ...buckets.map((l) => m(l, TICK_PX))), span / buckets.length)
  buckets.forEach((l, i) => {
    if (i % every === 0) text.append(label(x(i), floor + 16, l, 'tick'))
  })

  for (const g of groups) {
    const ranks = g.ranks ?? []
    const colour = hue(g.slot)
    if (ranks.length > 1) {
      const line = svg('polyline', {
        class: 'bump-line', points: ranks.map((r, i) => `${n(x(i))},${n(y(r))}`).join(' '),
      })
      line.style.stroke = colour
      tips.bind(line, g.label, `#${ranks[0]} → #${ranks[ranks.length - 1]}`)
      lines.append(line)
    }
    ranks.forEach((r, i) => {
      const bar = g.bars[i]
      const dot = svg('circle', { class: 'bump-dot', part: 'dot', cx: n(x(i)), cy: n(y(r)), r: DOT })
      dot.style.fill = colour
      tips.bind(dot, g.label, `#${r} in ${bar?.label ?? ''} · ${bar?.formatted ?? ''}`)
      stands(dot, bar?.label, g.label)
      dots.append(dot, label(x(i), y(r) + 4, String(r), 'bump-rank'))
    })
    const first = ranks[0] ?? 1
    const last = ranks[ranks.length - 1] ?? 1
    text.append(label(side - DOT - 4, y(first) + 4, fit(g.label, side - DOT - 6, LABEL_PX, m), 'name', 'end'),
      label(width - side + DOT + 4, y(last) + 4, fit(g.label, side - DOT - 6, LABEL_PX, m), 'name', 'start'))
  }
  return root
}
