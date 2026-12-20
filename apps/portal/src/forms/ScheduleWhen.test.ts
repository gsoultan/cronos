import { expect, test } from 'bun:test'
import { whenReady } from './ScheduleWhen'

// The form holds back a when the server would refuse: no stat, no line, or a
// band drawn inside out, which every figure is outside of.
test('a when is ready with a stat and a line the right way round', () => {
  expect(whenReady({ on: false, stat: '' })).toBe(true)
  expect(whenReady({ on: true, stat: 'Revenue', below: 5 })).toBe(true)
  expect(whenReady({ on: true, stat: 'Revenue', below: 5, above: 9 })).toBe(true)
  expect(whenReady({ on: true, stat: ' ', below: 5 })).toBe(false)
  expect(whenReady({ on: true, stat: 'Revenue' })).toBe(false)
  expect(whenReady({ on: true, stat: 'Revenue', below: 9, above: 5 })).toBe(false)
})
