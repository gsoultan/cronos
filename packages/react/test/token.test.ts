import { describe, expect, test } from 'bun:test'
import { expiryMs, renewIn, RENEW_AT_LEAST, RENEW_BEFORE } from '../src/token'

describe('expiresAt, in each shape a backend sends it', () => {
  const at = Date.UTC(2026, 11, 6, 8)
  test('seconds, as integrations/server.ts sends it', () => expect(expiryMs(at / 1000)).toBe(at))
  test('milliseconds', () => expect(expiryMs(at)).toBe(at))
  test('ISO 8601', () => expect(expiryMs('2026-12-06T08:00:00Z')).toBe(at))
  test('anything else is an error, not a token that never expires', () => {
    expect(() => expiryMs('soon')).toThrow('not a time')
    expect(() => expiryMs(Number.NaN)).toThrow('not a time')
  })
})

describe('renewal', () => {
  const now = 1_000_000
  test('a minute before expiry', () => {
    expect(renewIn(now + 15 * 60_000, now)).toBe(15 * 60_000 - RENEW_BEFORE)
  })
  test('never sooner than a few seconds, whatever the backend sends', () => {
    expect(renewIn(now, now)).toBe(RENEW_AT_LEAST)
    expect(renewIn(now - 60_000, now)).toBe(RENEW_AT_LEAST)
  })
})
