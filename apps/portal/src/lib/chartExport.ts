import type { ChartBlock } from '@cronos/charts'

/**
 * A chart's figures as CSV: what it plots, as the server sent it.
 *
 * Several series are one column each beside the category; one series (or a
 * funnel's stages) is a category and its value; a scatter is each dot's two
 * measures; a heatmap a row, column and value; a calendar a date and value;
 * bullets and a gauge their value and target. Anything else (a map, a flow, a tree) has no table shape worth offering, and gets none.
 * The rows behind a mark are a different question, which Show rows answers.
 */
export function csvOf(b: ChartBlock): string | undefined {
  const groups = b.groups?.length ? b.groups : b.tracks ?? []
  if (groups.length > 1) {
    const cats = (groups[0]?.bars ?? []).map((x) => x.label)
    return lines([['', ...groups.map((g) => g.label)],
      ...cats.map((c, i) => [c, ...groups.map((g) => num(g.bars[i]?.value))])])
  }
  const value = b.title || 'Value'
  const rows = b.series?.length ? b.series : b.stages
  if (rows?.length) return lines([['', value], ...rows.map((x) => [x.label, num(x.value)])])
  if (b.points?.length) return lines([['', 'x', 'y'], ...b.points.map((p) => [p.label, num(p.x), num(p.y)])])
  if (b.cells?.length) return lines([['row', 'column', value], ...b.cells.map((c) => [c.row, c.column, num(c.value)])])
  if (b.days?.length) return lines([['date', value], ...b.days.map((d) => [d.date, num(d.value)])])
  if (b.bullets?.length) {
    return lines([['', value, 'target'], ...b.bullets.map((x) => [x.label, num(x.value), num(x.target)])])
  }
  if (b.gauge) return lines([['', 'target'], [num(b.gauge.value), num(b.gauge.target)]])
  return undefined
}

function num(v: number | undefined): string {
  return v === undefined || Number.isNaN(v) ? '' : String(v)
}

/** RFC 4180: a field with a comma, a quote or a line break is quoted, and a
 *  leading = + - @ is prefixed so a spreadsheet does not run it as a formula. */
function lines(rows: string[][]): string {
  return rows.map((r) => r.map(cell).join(',')).join('\r\n') + '\r\n'
}

function cell(v: string): string {
  const safe = /^[=+\-@]/.test(v) && Number.isNaN(Number(v)) ? `'${v}` : v
  return /[",\r\n]/.test(safe) ? `"${safe.replace(/"/g, '""')}"` : safe
}

/** A file name from a chart's title: `Revenue by month` → `revenue-by-month`. */
export function fileName(title: string, ext: string): string {
  const stem = title.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '')
  return `${stem || 'chart'}.${ext}`
}

/* Presentation properties copied onto each node of a cloned chart, because the
   stylesheet that sets them does not travel with an SVG drawn into an image. */
const PAINT = ['fill', 'fill-opacity', 'stroke', 'stroke-width', 'stroke-dasharray', 'stroke-opacity',
  'opacity', 'font-family', 'font-size', 'font-weight', 'text-anchor', 'dominant-baseline', 'visibility']

/**
 * The chart's drawing as a PNG, at twice its size on screen.
 *
 * The SVG is cloned with each node's computed paint written onto it, since
 * the chart's colours are custom properties on the page; an image has no page.
 * Undefined where the chart is not an SVG — a map's tiles are images from
 * another origin, which a canvas may not read back.
 */
export async function pngOf(panel: Element): Promise<Blob | undefined> {
  const svg = panel.querySelector('svg')
  if (!svg) return undefined
  const box = svg.getBoundingClientRect()
  const clone = svg.cloneNode(true) as SVGSVGElement
  const from = [svg, ...svg.querySelectorAll('*')]
  const to = [clone, ...clone.querySelectorAll('*')]
  from.forEach((node, i) => {
    const style = getComputedStyle(node)
    const decl = PAINT.map((p) => `${p}:${style.getPropertyValue(p)}`).join(';')
    to[i]?.setAttribute('style', decl)
  })
  clone.setAttribute('width', String(box.width))
  clone.setAttribute('height', String(box.height))
  clone.setAttribute('xmlns', 'http://www.w3.org/2000/svg')
  const url = URL.createObjectURL(new Blob([new XMLSerializer().serializeToString(clone)],
    { type: 'image/svg+xml' }))
  try {
    const img = new Image()
    img.src = url
    await img.decode()
    const canvas = document.createElement('canvas')
    canvas.width = Math.round(box.width * 2)
    canvas.height = Math.round(box.height * 2)
    const ctx = canvas.getContext('2d')!
    ctx.fillStyle = paperOf(panel)
    ctx.fillRect(0, 0, canvas.width, canvas.height)
    ctx.scale(2, 2)
    ctx.drawImage(img, 0, 0, box.width, box.height)
    return await new Promise<Blob | undefined>((done) => canvas.toBlob((b) => done(b ?? undefined), 'image/png'))
  } finally {
    URL.revokeObjectURL(url)
  }
}

/** The colour the chart sits on: the nearest box behind it that has one,
 *  since a picture with no ground shows black in some viewers. */
function paperOf(node: Element | null): string {
  for (; node; node = node.parentElement) {
    const bg = getComputedStyle(node).backgroundColor
    if (bg && bg !== 'transparent' && !/rgba\(.*,\s*0\)$/.test(bg)) return bg
  }
  return '#fff'
}

/** Hands a file to the browser to save. */
export function download(blob: Blob, name: string) {
  const a = document.createElement('a')
  a.href = URL.createObjectURL(blob)
  a.download = name
  a.click()
  setTimeout(() => URL.revokeObjectURL(a.href), 1000)
}
