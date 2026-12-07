import { expect, test } from 'bun:test'
import { shareOf } from '../src/blocks/pie'

/* The customers donut: 15,530 of 154,652 is a tenth to the decimal, and the
   legend printed it "10%" in a column of "38.9%" and "51.1%". */
test('every slice of a pie says its share to the same decimal', () => {
  const total = 60_171.25 + 78_950.25 + 15_530
  expect([60_171.25, 78_950.25, 15_530].map((v) => shareOf(v, total))).toEqual(['38.9%', '51.1%', '10.0%'])
})
