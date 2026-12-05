import { describe, expect, test } from 'bun:test'
import { LIMIT, record, redo, start, undo } from './history'

describe('undo and redo', () => {
  test('step back and forward', () => {
    let h = record(record(start(1), 2), 3)
    h = undo(h); expect(h.present).toBe(2)
    h = undo(h); expect(h.present).toBe(1)
    h = undo(h); expect(h.present).toBe(1)
    h = redo(h); expect(h.present).toBe(2)
  })

  test('a new change forgets what was undone', () => {
    const h = record(undo(record(start('a'), 'b')), 'c')
    expect(h.future).toEqual([])
    expect(redo(h).present).toBe('c')
  })

  test('typing in one field is one step', () => {
    let h = start('')
    h = record(h, 'R', 'title', 0)
    h = record(h, 'Re', 'title', 100)
    h = record(h, 'Rev', 'title', 200)
    expect(undo(h).present).toBe('')
  })

  test('a pause or another field starts a new step', () => {
    let h = start('')
    h = record(h, 'a', 'title', 0)
    h = record(h, 'ab', 'title', 5000)
    expect(undo(h).present).toBe('a')
    h = record(h, 'abc', 'width', 5100)
    expect(undo(h).present).toBe('ab')
  })

  test('is bounded', () => {
    let h = start(0)
    for (let i = 1; i <= LIMIT + 50; i++) h = record(h, i)
    expect(h.past.length).toBe(LIMIT)
  })
})
