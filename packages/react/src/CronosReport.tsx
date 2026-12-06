import { useEffect, useRef, useState, type CSSProperties } from 'react'
import type { CronosReport as ReportElement, FilterValues } from '@cronos/embed'
import { load } from './load'
import type { TokenProvider } from './token'
import { useEmbedToken } from './useEmbedToken'

/**
 * Teaches JSX about the custom element.
 *
 * It lives in this file rather than a .d.ts of its own because tsc does not
 * re-emit declaration files: a standalone jsx.d.ts would typecheck here and be
 * missing from the published package, so a consumer would get the error this
 * exists to prevent.
 */
declare module 'react' {
  namespace JSX {
    interface IntrinsicElements {
      /* Inline import types, not the names imported above: inside an
         augmentation of 'react' those read as private names and declaration
         emit refuses them. */
      'cronos-report': {
        ref?: import('react').Ref<ReportElement | null>
        endpoint?: string
        token?: string
        report?: string
        className?: string
        style?: import('react').CSSProperties
      }
    }
  }
}

/**
 * Where the token comes from: a function that asks your backend, which the
 * component calls and renews for you, or a token you manage yourself.
 */
export type TokenSource =
  | {
    /** Asks your backend for `{ token, expiresAt }`; renewed before expiry. */
    tokenProvider: TokenProvider
    token?: never
  }
  | {
    /** Signed embed token, minted by your server. Opaque to the browser. You
     *  replace it before it expires. */
    token: string
    tokenProvider?: never
  }

export type CronosReportProps = TokenSource & ReportProps

interface ReportProps {
  /**
   * cronos base URL. The element is loaded from here too, so this decides what
   * code runs on your page: a constant in your code, never something a visitor
   * can set.
   */
  endpoint: string
  /** Report name. */
  report: string
  /** Narrow the report. Safe to pass an inline object — see below. */
  filters?: FilterValues
  onLoad?: (detail: { report: string }) => void
  onError?: (detail: { message: string }) => void
  /**
   * A reader set a filter from inside the report — a region clicked on a map,
   * the view it was moved to — and these are the filters now. A host holding
   * `filters` in state sets them from here, or its next change puts back the
   * ones the reader just replaced.
   */
  onFilter?: (detail: { name: string; value: FilterValues[string] | null; filters: FilterValues }) => void
  className?: string
  style?: CSSProperties
}

/**
 * A cronos report in a React application.
 *
 * The element underneath is a standard custom element, so this wrapper is
 * thin by design — it exists for the three things React does not do for one:
 *
 *   1. `filters` is a *property*, not an attribute. React 18 would stringify
 *      it to "[object Object]"; React 19 assigns properties, but only for
 *      props it can see on the instance at the time it renders.
 *   2. Custom events have no React equivalent. `cronos:load` is not
 *      `onCronosLoad` in any React version, so they are bound by hand.
 *   3. Types, so `report="montly-statement"` is a compile error rather than
 *      an empty box.
 *
 * The element is not in this package. It is loaded from `endpoint`, which
 * serves the build that matches its API — see load.ts — and nothing renders
 * until it is defined, because a property set on an element that has not
 * upgraded yet shadows the setter it was meant for.
 *
 * There is no `'use client'` directive and no hydration machinery. The host
 * is a client-side application, and adding server-component ceremony for a
 * case nobody has would only make this harder to read.
 */
export function CronosReport({
  endpoint, token: given, tokenProvider, report, filters, onLoad, onError, onFilter, className, style,
}: CronosReportProps) {
  const ref = useRef<ReportElement | null>(null)
  const provided = useEmbedToken(tokenProvider, `${endpoint} ${report}`)
  const token = given ?? provided.token
  const [ready, setReady] = useState(() =>
    typeof customElements !== 'undefined' && !!customElements.get('cronos-report'))

  /* The latest onError, read when the load settles, so a parent passing a new
     arrow function each render does not restart the load. */
  const failed = useRef(onError)
  failed.current = onError

  /* Loading is a browser-only side effect, kept out of module scope so
     importing this file is inert until something mounts. */
  useEffect(() => {
    let live = true
    load(endpoint).then(
      () => { if (live) setReady(true) },
      (err: unknown) => {
        // The cause for the developer — a CORS refusal, a wrong endpoint — and
        // a sentence for the person looking at the page.
        console.error(err)
        if (live) failed.current?.({ message: 'The report could not be loaded.' })
      },
    )
    return () => { live = false }
  }, [endpoint])

  /* A provider that failed before any token arrived is a report that cannot
     open: said once per failure, through the same callback as the rest. A
     failure behind a report already on screen is retried quietly; the token
     in hand still works until it expires. */
  useEffect(() => {
    if (provided.error && !provided.token) failed.current?.({ message: provided.error })
  }, [provided.error, provided.token])

  /* Serialised, because a caller writing `filters={{ status: … }}` creates a
     new object on every render. Keyed on identity this would refetch forever;
     keyed on value it refetches when the value changed, which is what anyone
     writing that line meant. The element checks again for the same reason. */
  const key = JSON.stringify(filters ?? {})
  useEffect(() => {
    if (ref.current) ref.current.filters = JSON.parse(key) as FilterValues
  }, [key, ready])

  useEffect(() => {
    const node = ref.current
    if (!node) return

    const loaded = (e: Event) => onLoad?.((e as CustomEvent).detail)
    const failed = (e: Event) => onError?.((e as CustomEvent).detail)
    const filtered = (e: Event) => onFilter?.((e as CustomEvent).detail)
    node.addEventListener('cronos:load', loaded)
    node.addEventListener('cronos:error', failed)
    node.addEventListener('cronos:filter', filtered)
    return () => {
      node.removeEventListener('cronos:load', loaded)
      node.removeEventListener('cronos:error', failed)
      node.removeEventListener('cronos:filter', filtered)
    }
  }, [onLoad, onError, onFilter, ready])

  if (!ready || !token) return null
  return (
    <cronos-report
      ref={ref}
      endpoint={endpoint}
      token={token}
      report={report}
      className={className}
      style={style}
    />
  )
}
