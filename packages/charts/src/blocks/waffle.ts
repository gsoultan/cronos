import type { ChartBlock, Square } from '../types'
import { svg, n } from '../svg'
import { canvas, sized } from '../frame'
import { chartPanel, host, hue, nothing, PLOT_HEIGHT } from '../chart'
import { el } from '../dom'
import { stands } from '../drill'
import { withTips, type Tips } from '../tip'

const SQUARES = 100
const GAP = 3

/**
 * A waffle: a hundred squares, ten by ten, each category filling as many as
 * its share in whole percent, the largest first from the top left. A part of
 * a whole a reader can count, where a pie's angles leave them to estimate.
 * The engine shares the squares out so they always add up to a hundred.
 *
 * The key names each category with its share; a square's tooltip, its value.
 */
export function waffleBlock(b: ChartBlock): HTMLElement {
  const panel = chartPanel(b.title)
  const squares = (b.squares ?? []).filter((s) => s.count > 0)
  if (squares.length === 0) return nothing(panel)

  const tips = withTips(panel)
  const at = host(panel)
  let entered = false
  sized(at, (width) => {
    const root = draw(width, squares, tips)
    if (!entered) root.classList.add('enter')
    entered = true
    at.replaceChildren(root)
  })
  panel.append(el('div', { class: 'legend', part: 'legend' }, ...squares.map((s) => {
    const swatch = el('i', { class: 'swatch' })
    swatch.style.background = hue(s.slot)
    return el('span', { class: 'key' }, swatch, `${s.label} ${s.said}`)
  })))
  return panel
}

function draw(width: number, squares: Square[], tips: Tips): SVGSVGElement {
  const side = Math.min(PLOT_HEIGHT, width)
  const cell = side / 10
  const root = canvas(width, side)
  const marks = svg('g', { class: 'marks' })
  root.append(marks)
  const left = (width - side) / 2
  let k = 0
  for (const s of squares) {
    for (let i = 0; i < s.count && k < SQUARES; i++, k++) {
      const box = svg('rect', { class: 'square', part: 'bar',
        x: n(left + (k % 10) * cell + GAP / 2), y: n(Math.floor(k / 10) * cell + GAP / 2),
        width: n(cell - GAP), height: n(cell - GAP), rx: 2 })
      box.style.fill = hue(s.slot)
      tips.bind(box, s.label, `${s.formatted} (${s.said})`)
      stands(box, s.label)
      marks.append(box)
    }
  }
  for (; k < SQUARES; k++) {
    marks.append(svg('rect', { class: 'square none',
      x: n(left + (k % 10) * cell + GAP / 2), y: n(Math.floor(k / 10) * cell + GAP / 2),
      width: n(cell - GAP), height: n(cell - GAP), rx: 2 }))
  }
  return root
}
