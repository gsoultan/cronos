import { describe, expect, test } from 'bun:test'
import { bands, longestFigure, marksOf, placeOf, rowsOf } from './LiveReport'
import { size } from './StatTile'
import { sectionsOf, tilesAcross } from './ReportLayout'
import { placeOfTile } from '../lib/blocks'
import type { Tile } from '../lib/types'
import { monthLabel } from '../lib/format'

/*
 * A chart axis says what the server said.
 *
 * The bug this pins was silent, which is the only kind worth this much comment.
 * The datum a bar chart takes had a key called `month`, so the axis formatted
 * every label as a date. That is right for the one report the fixture holds and
 * wrong for every report grouped by anything else — and JavaScript does not
 * complain, because `new Date("c-1")` is not an error. It is the 1st of January
 * 2001.
 *
 * So a report built in the browser, grouping shipment weight by customer,
 * rendered three real totals over three invented months. Nothing threw, nothing
 * logged, and the numbers were correct — which is what makes it worse than a
 * crash: the chart was wrong in the one place a reader trusts without checking.
 *
 * Found by building that report through the portal and looking at it.
 */
describe('a chart band keeps the label the engine wrote', () => {
  test('a customer id is not a month', () => {
    const out = bands([
      { label: 'c-1', value: 2760.5, formatted: '2,760.50' },
      { label: 'c-2', value: 5550, formatted: '5,550' },
      { label: 'c-3', value: 1820, formatted: '1,820' },
    ])
    expect(out.map((b) => b.label)).toEqual(['c-1', 'c-2', 'c-3'])
  })

  test('an already-formatted period is passed through, not re-formatted', () => {
    // The engine writes "May 2026" because it is the thing that knew the grain.
    // Re-formatting would be a second opinion from the side with less
    // information, and in the worst case a different month.
    const out = bands([
      { label: 'May 2026', value: 1, formatted: '1' },
      { label: 'Jun 2026', value: 2, formatted: '2' },
    ])
    expect(out.map((b) => b.label)).toEqual(['May 2026', 'Jun 2026'])
  })

  test('values are untouched', () => {
    expect(bands([{ label: 'North', value: 0, formatted: '0' }]))
      .toEqual([{ label: 'North', value: 0 }])
  })
})

/*
 * And the reason the default has to be identity rather than "format if it
 * parses".
 *
 * These are the labels a real report produces, run through the formatter that
 * used to be unconditional. Two of the four are quietly wrong, and neither
 * looks wrong on the page.
 */
describe('why the axis cannot guess', () => {
  test('a date formatter mangles ordinary labels', () => {
    expect(monthLabel('c-1')).not.toBe('c-1')   // → Jan ’01
    expect(monthLabel('12')).not.toBe('12')     // → Dec ’01
  })

  test('and leaves others alone, which is how it went unnoticed', () => {
    // A region or a status is unparseable, so those charts were always right.
    // Only the labels that happened to look like dates were corrupted, which
    // is the worst possible distribution for noticing.
    expect(monthLabel('North')).toBe('North')
    expect(monthLabel('Paid')).toBe('Paid')
  })
})

/*
 * A report is laid out in rows, and the rows keep the author's order.
 *
 * Every block used to get a row of its own, so a chart with three bars was
 * drawn at the width of a table with three columns and there was nothing to
 * compare across. Two charts side by side is the reading this format is for.
 *
 * A table takes a row to itself because its columns have minimum widths that
 * do not shrink — that is what stops a measure column collapsing — so half a
 * row is where it starts scrolling sideways instead.
 *
 * Grouped rather than left to auto-placement with a span, because
 * auto-placement leaves a hole beside every table and the only way to backfill
 * one is `grid-auto-flow: dense`, which lifts a later block above an earlier
 * one. An author who put the summary chart above the detail table meant it.
 */
const chart = (title: string) => ({ kind: 'chart', chart: 'bar', title, series: [] }) as never
const table = (title: string) => ({ kind: 'table', title, columns: [], rows: [] }) as never

describe('blocks are grouped into the rows they can share', () => {
  test('charts beside each other', () => {
    const out = rowsOf([chart('a'), chart('b')])
    expect(out).toHaveLength(1)
    expect(out[0]).toHaveLength(2)
  })

  test('a table takes its own row', () => {
    const out = rowsOf([chart('a'), table('t'), chart('b')])
    expect(out.map((r) => r.map((b) => b.title))).toEqual([['a'], ['t'], ['b']])
  })

  test('and the one after it opens a new row rather than joining the table', () => {
    const out = rowsOf([table('t'), chart('a'), chart('b')])
    expect(out.map((r) => r.map((b) => b.title))).toEqual([['t'], ['a', 'b']])
  })

  test('two tables do not share', () => {
    expect(rowsOf([table('x'), table('y')])).toHaveLength(2)
  })

  test('order is never rearranged', () => {
    const blocks = [chart('a'), table('t'), chart('b'), chart('c'), table('u')]
    expect(rowsOf(blocks).flat().map((b) => b.title)).toEqual(['a', 't', 'b', 'c', 'u'])
  })

  test('nothing in, nothing out', () => {
    expect(rowsOf([])).toEqual([])
  })
})

test('a table\'s bars and sparklines reach the columns that carry them', () => {
  const marks = marksOf({
    kind: 'table', title: 'P&L',
    columns: [
      { label: 'Line' },
      { label: 'Total', align: 'right', bars: [1, -0.5] },
      { label: 'Trend', spark: [[0, 1], [1, 0]] },
    ],
    rows: [['Revenue', '$10', ''], ['Costs', '-$5', '']],
  })
  expect(marks).toEqual({
    c1: { bars: [1, -0.5], spark: undefined, shades: undefined },
    c2: { bars: undefined, spark: [[0, 1], [1, 0]], shades: undefined },
  })
})

describe('the canvas and the report lay out one report one way', () => {
  const stat = (title: string) => ({ kind: 'stat', title, value: '1' }) as never
  const titles = (items: { title: string }[][]) => items.map((r) => r.map((b) => b.title))

  /* The customers report the builder drew three across: two stats and a bar
     chart on one twelve-column row, where the report put the chart on a row
     of its own under the stats. */
  test('figures share a strip and the chart after them opens a row', () => {
    const report = sectionsOf([stat('Billed'), stat('Customers'), chart('By customer'), table('Customers')], placeOf)
    expect(report.map((s) => s.stats)).toEqual([true, false, false])
    expect(titles(report.map((s) => s.items))).toEqual([['Billed', 'Customers'], ['By customer'], ['Customers']])

    const tiles: Tile[] = [
      { id: '1', kind: 'stat', title: 'Billed' }, { id: '2', kind: 'stat', title: 'Customers' },
      { id: '3', kind: 'bar', title: 'By customer' }, { id: '4', kind: 'table', title: 'Customers' },
    ]
    const canvas = sectionsOf(tiles, placeOfTile)
    expect(canvas.map((s) => s.stats)).toEqual(report.map((s) => s.stats))
    expect(titles(canvas.map((s) => s.items))).toEqual(titles(report.map((s) => s.items)))
  })

  test('a figure placed under a chart stays under it', () => {
    const out = sectionsOf([stat('a'), chart('c'), stat('b')], placeOf)
    expect(titles(out.map((s) => s.items))).toEqual([['a'], ['c'], ['b']])
  })

  test('small multiples take a row on both, and only where the draft writes them', () => {
    const faceted: Tile = { id: 'f', kind: 'line', title: 'f', series: 'region', facet: true }
    expect(placeOfTile(faceted)).toBe('alone')
    expect(placeOf({ ...(chart('f') as object), facets: [] } as never)).toBe('alone')
    // Stacked, the file drops the split: the block shares its row.
    expect(placeOfTile({ ...faceted, stacked: true })).toBe('shared')
    expect(placeOfTile({ ...faceted, kind: 'bar' })).toBe('shared')
  })
})

describe('a strip of figures runs the width of the report', () => {
  /* Two tiles above a full-width chart were capped at 320px and filled half
     their line, the other half empty. */
  test('two share the line, half each', () => expect(tilesAcross(2, 1236)).toBe(2))
  test('four across at most', () => expect(tilesAcross(6, 1536)).toBe(3))
  test('lines come out even, not four and a lone one', () => expect(tilesAcross(5, 1536)).toBe(3))
  test('as many as fit, and one on a phone', () => {
    // Three fit, and four are drawn two and two rather than three and one.
    expect(tilesAcross(4, 700)).toBe(2)
    expect(tilesAcross(2, 358)).toBe(1)
  })
})

/* "154,652" was drawn at 48px as the report's first figure and "3" beside it
   at 30: every figure is sized by the longest now, so they are one size. */
test('every figure in a report is sized by the longest of them', () => {
  expect(longestFigure(['154,652', undefined, '3'])).toBe('154,652')
  expect(size(longestFigure(['154,652', '3'])!, true)).toBe(size('154,652', true))
  expect(longestFigure([undefined])).toBeUndefined()
})

test('a chart its author gave the whole row takes it in the report', () => {
  const wide = { kind: 'chart', chart: 'bar', title: 'Wide', series: [], width: 'full' } as never
  expect(rowsOf([chart('A'), wide, chart('B'), chart('C')]).map((r) => r.length)).toEqual([1, 1, 2])
})
