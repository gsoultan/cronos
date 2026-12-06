/**
 * A token as a host's backend answers it: `{ token, expiresAt }`, which is
 * what integrations/server.ts returns. `expiresAt` in seconds or milliseconds
 * since 1970, or an ISO 8601 string.
 */
export interface IssuedToken {
  token: string
  expiresAt: number | string
}

/**
 * Asks your backend for a token. Called once to open the report and again
 * before each one runs out.
 *
 * ```ts
 * () => fetch('/api/report-token', { method: 'POST' }).then((r) => r.json())
 * ```
 */
export type TokenProvider = () => Promise<IssuedToken>

/** When a token stops working, in milliseconds since 1970. */
export function expiryMs(at: number | string): number {
  if (typeof at === 'string') {
    const parsed = Date.parse(at)
    if (Number.isNaN(parsed)) throw new Error(`expiresAt is not a time: ${at}`)
    return parsed
  }
  if (!Number.isFinite(at)) throw new Error(`expiresAt is not a time: ${at}`)
  // Seconds until the year 5138; milliseconds after 1973.
  return at < 1e11 ? at * 1000 : at
}

/** Renewed this long before expiry: a refused request is a reader looking at
 *  an error, and renewing early costs one request. */
export const RENEW_BEFORE = 60_000

/** Never sooner than this, so a backend handing out tokens that are already
 *  nearly spent cannot turn renewal into a loop against it. */
export const RENEW_AT_LEAST = 5_000

/** How long to wait before asking for the next token. */
export function renewIn(expiresAtMs: number, now = Date.now()): number {
  return Math.max(RENEW_AT_LEAST, expiresAtMs - now - RENEW_BEFORE)
}

/** After a provider failed: the token in hand still works until it expires. */
export const RETRY_AFTER = 30_000
