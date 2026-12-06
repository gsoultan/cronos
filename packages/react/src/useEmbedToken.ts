import { useEffect, useRef, useState } from 'react'
import { expiryMs, renewIn, RETRY_AFTER, type TokenProvider } from './token'

export interface EmbedToken {
  /** The token in force, or null until the first one arrives. */
  token: string | null
  /** Why the last request for one failed, if it did. */
  error: string | null
}

/**
 * A token from your backend, renewed before it runs out.
 *
 * `provider` may be a new arrow function on every render: the latest one is
 * used, and only a change to `key` starts over — a new report, a new user.
 */
export function useEmbedToken(provider: TokenProvider | undefined, key: string): EmbedToken {
  const [state, setState] = useState<EmbedToken>({ token: null, error: null })
  const latest = useRef(provider)
  latest.current = provider
  const enabled = provider !== undefined

  useEffect(() => {
    if (!enabled) return
    let live = true
    let timer: ReturnType<typeof setTimeout> | undefined
    setState({ token: null, error: null })

    const ask = async () => {
      try {
        const issued = await latest.current!()
        if (!live) return
        if (!issued || typeof issued.token !== 'string') throw new Error('the token route answered no token')
        const expires = expiryMs(issued.expiresAt)
        setState({ token: issued.token, error: null })
        timer = setTimeout(ask, renewIn(expires))
      } catch (err) {
        if (!live) return
        const reason = err instanceof Error ? err.message : String(err)
        setState((s) => ({ token: s.token, error: `Could not get a token to open the report: ${reason}` }))
        timer = setTimeout(ask, RETRY_AFTER)
      }
    }
    void ask()
    return () => {
      live = false
      clearTimeout(timer)
    }
  }, [enabled, key])

  return state
}
