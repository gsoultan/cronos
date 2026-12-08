import { expect, test } from 'bun:test'
import { stackOf } from '../src/blocks/dotplot'

/* A dot five rows: twenty-six rows are five dots, a lone row is still one,
   and an empty bin none. */
test('a dot plot stacks to the nearest dot and keeps a lone row', () => {
  expect(stackOf(26, 5)).toBe(5)
  expect(stackOf(1, 5)).toBe(1)
  expect(stackOf(0, 5)).toBe(0)
  expect(stackOf(7, 1)).toBe(7)
})
