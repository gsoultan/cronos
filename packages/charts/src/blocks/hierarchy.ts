import type { ChartBlock, Tree, TreeNode } from '../types'
import { svg, n } from '../svg'
import { canvas, fit, label, measure, sized, type Measure } from '../frame'
import { chartPanel, host, nothing } from '../chart'
import { stands } from '../drill'
import { withTips, type Tips } from '../tip'

const ROW = 34
const BOX = 26
const PX = 12
/** The room between one level's boxes and the next, for the links. */
const LINK = 28

/**
 * A tree: a column a level from the left, a box a node on its row, each
 * named on its left with its branch's figure — itself and everything under
 * it — on its right, and an elbow from each parent to each of its children.
 * A root is solid and the rest washed, so where each tree starts reads first.
 *
 * The engine places every box, so the screen and the page lay a tree out the
 * same way.
 */
export function treeBlock(b: ChartBlock): HTMLElement {
  const panel = chartPanel(b.title)
  const tree = b.tree
  if (!tree || tree.nodes.length === 0) return nothing(panel)

  const tips = withTips(panel)
  const at = host(panel)
  let entered = false
  sized(at, (width) => {
    const root = draw(width, tree, measure(at), tips)
    if (!entered) root.classList.add('enter')
    entered = true
    at.replaceChildren(root)
  })
  return panel
}

function draw(width: number, tree: Tree, m: Measure, tips: Tips): SVGSVGElement {
  // The links need only a gap between columns; the boxes take the rest.
  const levels = Math.max(tree.levels, 1)
  const w = (width - LINK * (levels - 1)) / levels
  const col = w + LINK
  const root = canvas(width, tree.rows * ROW)
  const links = svg('g', { class: 'links' })
  const boxes = svg('g', { class: 'marks' })
  root.append(links, boxes)
  const place = (t: TreeNode) => ({ x: t.level * col, y: t.row * ROW + ROW / 2 })
  const byLabel = new Map(tree.nodes.map((t) => [t.label, t]))
  for (const t of tree.nodes) {
    const parent = t.parent ? byLabel.get(t.parent) : undefined
    if (!parent) continue
    const p = place(parent)
    const c = place(t)
    const mid = p.x + w + (c.x - p.x - w) / 2
    links.append(svg('path', { class: 'tree-link',
      d: `M${n(p.x + w)} ${n(p.y)}H${n(mid)}V${n(c.y)}H${n(c.x)}` }))
  }
  for (const t of tree.nodes) {
    const { x, y } = place(t)
    const top = !t.parent
    const box = svg('rect', { class: top ? 'tree-box root' : 'tree-box', part: 'bar',
      x: n(x), y: n(y - BOX / 2), width: n(w), height: BOX, rx: 4 })
    const own = t.leaf ? t.formatted : `${t.formatted} own, ${t.totalSaid} in all`
    tips.bind(box, t.label, own)
    stands(box, t.label)
    boxes.append(box)
    const figure = m(t.totalSaid, PX)
    boxes.append(
      label(x + 8, y + 4, fit(t.label, Math.max(w - figure - 22, 12), PX, m), top ? 'tree-name root' : 'tree-name', 'start'),
      label(x + w - 8, y + 4, t.totalSaid, top ? 'tree-figure root' : 'tree-figure', 'end'))
  }
  return root
}
