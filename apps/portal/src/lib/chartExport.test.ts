import { expect, test } from 'bun:test'
import type { ChartBlock } from '@cronos/charts'
import { csvOf, fileName } from './chartExport'

const chart = (b: Partial<ChartBlock>) => ({ kind: 'chart', chart: 'bar', title: 'Revenue', series: [], ...b }) as ChartBlock

test('one series is a category and its value', () => {
  expect(csvOf(chart({ series: [{ label: 'Europe', value: 1.5, formatted: '1.5' }, { label: 'Asia, East', value: 2, formatted: '2' }] })))
    .toBe(',Revenue\r\nEurope,1.5\r\n"Asia, East",2\r\n')
})

test('several series are a column each', () => {
  const bars = (a: number, b: number) => [{ label: 'Jan', value: a, formatted: '' }, { label: 'Feb', value: b, formatted: '' }]
  expect(csvOf(chart({ groups: [{ label: 'Online', slot: 0, bars: bars(1, 2) }, { label: 'Retail', slot: 1, bars: bars(3, 4) }] })))
    .toBe(',Online,Retail\r\nJan,1,3\r\nFeb,2,4\r\n')
})

test('a label a spreadsheet would run as a formula is defused', () => {
  expect(csvOf(chart({ series: [{ label: '=HYPERLINK("x")', value: 1, formatted: '' }] })))
    .toContain(`"'=HYPERLINK(""x"")",1`)
})

test('a chart with no table shape offers no file', () => {
  expect(csvOf(chart({ chart: 'map' }))).toBeUndefined()
})

test('a file is named for its chart', () => {
  expect(fileName('Revenue by month', 'csv')).toBe('revenue-by-month.csv')
  expect(fileName('', 'png')).toBe('chart.png')
})

test('a heatmap is a row, a column and a value', () => {
  expect(csvOf(chart({ chart: 'heatmap', cells: [{ row: 'Asia', column: 'Nov', value: 7, formatted: '7', step: 0 }] })))
    .toBe('row,column,Revenue\r\nAsia,Nov,7\r\n')
})

test('a combo chart\'s tracks are a column each', () => {
  const bars = [{ label: 'Jan', value: 1, formatted: '' }]
  expect(csvOf(chart({ chart: 'combo', tracks: [{ label: 'Revenue', slot: 0, draw: 'bar', bars },
    { label: 'Margin', slot: 1, draw: 'line', bars }] } as Partial<ChartBlock>)))
    .toBe(',Revenue,Margin\r\nJan,1,1\r\n')
})
