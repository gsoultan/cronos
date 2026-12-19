import { expect, test } from 'bun:test'
import { formulaField, formulaReady, nameFor, operandable } from './FormulaComposer'
import type { Field } from '../lib/types'

const fields: Field[] = [
  { name: 'region', label: 'Region', type: 'string', role: 'dimension' },
  { name: 'revenue', label: 'Revenue', type: 'decimal', role: 'measure' },
  { name: 'orders', label: 'Orders', type: 'number', role: 'measure' },
  { name: 'margin', label: 'Margin', type: 'decimal', role: 'measure',
    formula: { left: 'revenue', op: 'subtract', right: 'orders' } },
]

test('only a number the query returns can be a side', () => {
  expect(fields.filter(operandable).map((f) => f.name)).toEqual(['revenue', 'orders'])
})

test('a name is made from the label and kept clear of the ones taken', () => {
  expect(nameFor('Revenue per order', fields)).toBe('revenue_per_order')
  expect(nameFor('Margin', fields)).toBe('margin_2')
  expect(nameFor('2nd margin', fields)).toBe('f_2nd_margin')
  expect(nameFor('  ', fields)).toBe('')
})

test('a formula is ready with two sides, not two numbers, and no junk', () => {
  expect(formulaReady('revenue', 'orders')).toBe(true)
  expect(formulaReady('revenue', '1.2')).toBe(true)
  expect(formulaReady('', 'orders')).toBe(false)
  expect(formulaReady('2', '3')).toBe(false)
  expect(formulaReady('revenue', '1,2')).toBe(false)
})

test('a ratio averages and everything else adds up', () => {
  expect(formulaField('per', 'Per', { left: 'revenue', op: 'divide', right: 'orders' }).aggregate).toBe('avg')
  expect(formulaField('net', 'Net', { left: 'revenue', op: 'subtract', right: 'orders' }).aggregate).toBe('sum')
})
