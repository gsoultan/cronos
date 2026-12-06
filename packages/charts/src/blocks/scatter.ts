import type { ChartBlock, Point, Quadrants } from '../types'
import { svg, n } from '../svg'
import { cartesian } from '../axes'
import { label, measure, sized } from '../frame'
import type { Cartesian } from '../axes'
import { chartPanel, host, hue, nothing, PLOT_HEIGHT } from '../chart'
import { stands } from '../drill'
import { withTips } from '../tip'
import { PLOT_PALETTE_SIZE } from '../palette'

/**
 * A scatter, or a bubble when the dots carry a size.
 *
 * Drawn at the panel's own size, both axes measured, so a circle is a circle
 * at every width. It used to be drawn in a square and letterboxed into a wide
 * panel, which put the dots in a strip down the middle while the axis under
 * them ran the whole width.
 *
 * Area, not radius, carries a bubble's size — radius squares the difference,
 * and a value twice another drawn at twice the radius reads as four times as
 * much. The largest is sized to the plot rather than to a constant, and the
 * bubbles are drawn largest first so a small one is never hidden under a big
 * neighbour.
 */
export function scatterBlock(b: ChartBlock): HTMLElement {
  const panel = chartPanel(b.title)
  const points = b.points ?? []
  const x = b.xAxis
  const y = b.yAxis
  if (!x || !y || points.length === 0) return nothing(panel)

  const tips = withTips(panel)
  const at = host(panel)
  const sizedPoints = points.some((p) => p.weight !== undefined)
  const order = sizedPoints ? [...points].sort((p, q) => (q.weight ?? 0) - (p.weight ?? 0)) : points
  let entered = false
  sized(at, (width) => {
    const c = cartesian({ width, height: PLOT_HEIGHT, m: measure(at), y, x, references: b.references })
    if (b.quadrants) quadrants(c, b.quadrants)
    const most = Math.max(10, Math.min(28, c.plot.h / 7))
    for (const p of order) {
      const dot = svg('circle', {
        class: 'dot', part: 'dot', cx: n(c.x(p.x)), cy: n(c.y(p.y)), r: n(radius(p, most)),
      })
      dot.style.fill = hue(p.slot ?? 0, PLOT_PALETTE_SIZE)
      tips.bind(dot, p.label, detail(p))
      stands(dot, p.label)
      c.marks.append(dot)
    }
    c.nameReferences()
    if (!entered) c.svg.classList.add('enter')
    entered = true
    at.replaceChildren(c.svg)
  })
  return panel
}

/**
 * A dot's radius. A scatter's dots are one size, which is what makes it a
 * scatter; a bubble's floor keeps a near-zero value visible, because a row
 * drawn as nothing reads as a row filtered out.
 */
function radius(p: Point, most: number): number {
  if (p.weight === undefined) return 4.5
  return 3.5 + Math.sqrt(Math.max(p.weight, 0)) * (most - 3.5)
}

function detail(p: Point): string {
  return p.size ? `${p.fx} · ${p.fy} · ${p.size}` : `${p.fx} · ${p.fy}`
}

/**
 * A two-by-two: a dashed line across each scale where the block put it, or
 * at the dots' average, under the dots, and each box named in its outer
 * corner, where the dots are least likely to be.
 */
function quadrants(c: Cartesian, q: Quadrants) {
  const { x: left, y: top, w, h } = c.plot
  const at = c.x?.(q.x) ?? left
  const across = c.y(q.y)
  c.marks.append(
    svg('line', { class: 'quadrant-line', x1: n(at), x2: n(at), y1: n(top), y2: n(top + h) }),
    svg('line', { class: 'quadrant-line', x1: n(left), x2: n(left + w), y1: n(across), y2: n(across) }))
  const [tl, tr, bl, br] = q.labels ?? []
  if (!tl || !tr || !bl || !br) return
  c.marks.append(
    label(left + 6, top + 14, tl, 'quadrant-name', 'start'),
    label(left + w - 6, top + 14, tr, 'quadrant-name', 'end'),
    label(left + 6, top + h - 8, bl, 'quadrant-name', 'start'),
    label(left + w - 6, top + h - 8, br, 'quadrant-name', 'end'))
}
