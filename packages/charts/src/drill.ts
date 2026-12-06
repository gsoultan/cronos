import { el } from './dom'
import { actionsFor, anyPicked, isAmongPicked, rowsAsk, type MarkOf } from './picks'
import { tableBlock } from './blocks/table'
import type { ChartBlock, DrawOptions, RowsAsk, RowsReader } from './types'

/**
 * Says what a chart's mark stands for: its category, and the series it is a
 * part of. A renderer calls it once per mark it draws; what a click on the
 * mark can do is decided here, in one place, rather than in twenty charts.
 */
export function stands(node: Element, x?: string, series?: string): Element {
  if (x !== undefined) node.setAttribute('data-x', x)
  if (series !== undefined) node.setAttribute('data-series', series)
  return node
}

const MARKS = '[data-x],[data-series]'

function markOf(node: Element): MarkOf {
  return {
    x: node.getAttribute('data-x') ?? undefined,
    series: node.getAttribute('data-series') ?? undefined,
  }
}

/**
 * A chart a reader can drill into: a click, or Enter, on a mark opens a menu
 * of what it can narrow the report to — and, on what is picked already, the
 * way back. The host owns the filters, so the menu only asks; the report is
 * redrawn with them, and the chart comes back whole with what was picked
 * marked and the rest dimmed, the way a map shows the place it was clicked on.
 *
 * Where the server can read a mark back into rows, the menu also offers the
 * rows behind it, shown in the chart's place with the way back to the chart.
 *
 * Without a host to ask, or anything to ask for, a chart is exactly as it was.
 */
export function drillable(panel: HTMLElement, b: ChartBlock, opts: DrawOptions): HTMLElement {
  const set = opts.filter
  const picks = set ? b.picks ?? [] : []
  const read = b.drill ? opts.rows : undefined
  if (picks.length === 0 && !read) return panel

  panel.classList.add('drills')
  const menu = el('div', { class: 'drill-menu', part: 'menu', role: 'menu', hidden: '' })
  panel.append(menu)
  const close = () => menu.setAttribute('hidden', '')
  const item = (text: string, then: () => void) => {
    const node = el('button', { type: 'button', role: 'menuitem' }, text)
    node.addEventListener('click', () => { close(); then() })
    return node
  }
  // The mark a menu opened over, so Escape hands focus back to it.
  let from: Element | null = null

  const open = (target: Element, cx: number, cy: number) => {
    from = target
    const items = actionsFor(picks, markOf(target)).map((a) =>
      item(a.text, () => set?.(a.filter, a.value)))
    const ask = read && rowsAsk(b.drill, markOf(target))
    if (read && ask) items.push(item('Show rows', () => showRows(panel, read, ask)))
    if (items.length === 0) return close()
    menu.replaceChildren(...items)
    menu.removeAttribute('hidden')
    const box = panel.getBoundingClientRect()
    const left = Math.min(cx - box.left, box.width - menu.offsetWidth - 4)
    menu.style.left = `${Math.max(4, left)}px`
    menu.style.top = `${cy - box.top + 8}px`
    ;(menu.firstElementChild as HTMLElement | null)?.focus()
  }

  panel.addEventListener('click', (e) => {
    const target = (e.target as Element).closest?.(MARKS)
    if (!target || menu.contains(target)) {
      if (!menu.contains(e.target as Node)) close()
      return
    }
    open(target, e.clientX, e.clientY)
  })
  panel.addEventListener('keydown', (e) => {
    if (e.key === 'Escape' && !menu.hidden) {
      close()
      return (from as HTMLElement | null)?.focus()
    }
    const target = (e.target as Element).closest?.(MARKS)
    if (!target || (e.key !== 'Enter' && e.key !== ' ')) return
    e.preventDefault()
    const r = target.getBoundingClientRect()
    open(target, r.left + r.width / 2, r.top + r.height / 2)
  })
  // Focus leaving the menu for anything outside it — a click elsewhere on the
  // page, Tab — closes it, as a menu does.
  menu.addEventListener('focusout', (e) => {
    if (!menu.contains(e.relatedTarget as Node)) close()
  })

  paint(panel, b)
  // A chart redraws itself when its panel is resized or a series is hidden,
  // and the marks it draws again are new nodes, unmarked.
  new MutationObserver((records) => {
    if (records.some((r) => !menu.contains(r.target) && !(r.target as Element).classList?.contains('tip'))) {
      paint(panel, b)
    }
  }).observe(panel, { childList: true, subtree: true })
  return panel
}

/** Marks what is picked, dims the rest, and says each mark opens a menu. */
function paint(panel: HTMLElement, b: ChartBlock) {
  const picks = b.picks ?? []
  const on = anyPicked(picks)
  panel.classList.toggle('picking', on)
  for (const mark of panel.querySelectorAll(MARKS)) {
    mark.classList.toggle('picked', on && isAmongPicked(picks, markOf(mark)))
    if (mark.getAttribute('tabindex') === '0') {
      mark.setAttribute('role', 'button')
      mark.setAttribute('aria-haspopup', 'menu')
    }
  }
}

/**
 * The rows behind a mark, in the chart's place: the chart is hidden rather than
 * thrown away, so Back is the chart as it was — where its legend was left, at
 * the size it was drawn — and not a redraw.
 *
 * The rows are the first hundred at most, said so when there are more; a
 * reader after the rest narrows the report, or opens a table on it.
 */
function showRows(panel: HTMLElement, read: RowsReader, ask: RowsAsk) {
  panel.querySelector(':scope > .drill-rows')?.remove()
  const run = new AbortController()
  const back = el('button', { type: 'button', class: 'drill-back' }, '← Back to chart')
  const said = el('p', { class: 'unaffected', role: 'status' }, 'Loading rows…')
  const box = el('div', { class: 'drill-rows', part: 'rows' }, back, said)
  back.addEventListener('click', () => {
    run.abort()
    box.remove()
    panel.classList.remove('showing-rows')
  })
  panel.classList.add('showing-rows')
  panel.append(box)
  back.focus()

  read(ask, run.signal).then((got) => {
    if (run.signal.aborted) return
    const table = tableBlock({ kind: 'table', title: `Rows behind ${got.title}`, columns: got.columns, rows: got.rows })
    said.textContent = got.rows.length === 0
      ? 'No rows behind this.'
      : got.more ? `The first ${got.rows.length} rows.` : `${got.rows.length} ${got.rows.length === 1 ? 'row' : 'rows'}.`
    box.append(...table.childNodes)
    box.querySelector('h3')?.after(said)
  }, (err: unknown) => {
    if (run.signal.aborted) return
    said.textContent = err instanceof Error ? err.message : 'The rows could not be loaded.'
  })
}
