import { describe, expect, test } from 'bun:test'
import { actionsFor, dateSpan, isAmongPicked, isPicked, rowsAsk, valueOf } from '../src/picks'
import type { ChartPick } from '../src/types'

/*
 * What a click on a chart sets. The server takes a date filter as the
 * `between` of two ISO days and reads a chart as picked only when the value is
 * exactly one of its buckets — so the span a label is turned into here has to
 * be the bucket the server drew it from, to the day.
 */

describe('the dates a bucket label stands for', () => {
  test('a month runs to its last day, February included', () => {
    expect(dateSpan('Mar 2026', 'month')).toEqual(['2026-03-01', '2026-03-31'])
    expect(dateSpan('Feb 2028', 'month')).toEqual(['2028-02-01', '2028-02-29'])
    expect(dateSpan('Dec 2026', 'month')).toEqual(['2026-12-01', '2026-12-31'])
  })
  test('a quarter, a year and a day', () => {
    expect(dateSpan('Q4 2026', 'quarter')).toEqual(['2026-10-01', '2026-12-31'])
    expect(dateSpan('2026', 'year')).toEqual(['2026-01-01', '2026-12-31'])
    expect(dateSpan('2026-07-04', 'day')).toEqual(['2026-07-04', '2026-07-04'])
  })
  test('a label that does not say its year is not a span', () => {
    expect(dateSpan('4 Jul', 'day')).toBeNull()
    expect(dateSpan('Sept 2026', 'month')).toBeNull()
  })
})

const period: ChartPick = { filter: 'period', on: 'x', grain: 'month' }
const region: ChartPick = { filter: 'region', on: 'series' }

describe('what a click sets', () => {
  test('a text label is the value, a date label its bucket', () => {
    expect(valueOf(region, 'Europe')).toEqual({ op: 'in', values: ['Europe'] })
    expect(valueOf(period, 'Mar 2026')).toEqual({ op: 'between', values: ['2026-03-01', '2026-03-31'] })
  })
  test('a stacked part offers both its month and its series', () => {
    const got = actionsFor([period, region], { x: 'Mar 2026', series: 'Europe' })
    expect(got.map((a) => a.text)).toEqual(['Filter to Mar 2026', 'Filter to Europe'])
  })
  test('what is picked already offers the way back', () => {
    const picked = { ...region, values: ['Europe'] }
    const [only] = actionsFor([picked], { series: 'Europe' })
    expect(only).toEqual({ text: 'Clear filter: Europe', filter: 'region', value: null })
  })
  test('a mark with no label on a dimension offers nothing for it', () => {
    expect(actionsFor([region], { x: 'Mar 2026' })).toEqual([])
  })
})

describe('what is marked', () => {
  test('a month is picked when the filter holds exactly it', () => {
    const p = { ...period, values: ['2026-03-01', '2026-03-31'] }
    expect(isPicked(p, 'Mar 2026')).toBe(true)
    expect(isPicked(p, 'Apr 2026')).toBe(false)
  })
  test('a mark is among the picked on every dimension that picks', () => {
    const picks = [{ ...period, values: ['2026-03-01', '2026-03-31'] }, region]
    expect(isAmongPicked(picks, { x: 'Mar 2026', series: 'Asia' })).toBe(true)
    expect(isAmongPicked(picks, { x: 'Apr 2026', series: 'Asia' })).toBe(false)
  })
})

describe('the rows a mark opens', () => {
  const drill = { output: 'interactive', block: 4, on: ['x', 'series'] as ('x' | 'series')[] }
  test('carry the labels the chart reads rows back from', () => {
    expect(rowsAsk(drill, { x: 'Mar 2026', series: 'Online' }))
      .toEqual({ output: 'interactive', block: 4, x: 'Mar 2026', series: 'Online' })
  })
  test('leave out a label on a dimension that does not drill', () => {
    expect(rowsAsk({ ...drill, on: ['series'] }, { x: 'Mar 2026', series: 'Online' }))
      .toEqual({ output: 'interactive', block: 4, series: 'Online' })
  })
  test('are nothing for a mark with no label to read back, or a chart that does not drill', () => {
    expect(rowsAsk({ ...drill, on: ['series'] }, { x: 'Mar 2026' })).toBeNull()
    expect(rowsAsk(undefined, { x: 'Mar 2026' })).toBeNull()
  })
})
