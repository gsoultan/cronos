import { useQuery } from '@tanstack/react-query'
import { rootTiles } from '@cronos/charts'
import { apiBase, connected, send, type ReportView, type RunFilters } from './api'

/**
 * A report's data, from the server when there is one.
 *
 * `enabled` is what keeps the sample-data mode working: with no server the
 * query never runs, so a page falls back to its fixture rather than rendering
 * an error nobody can act on. The shell says which mode this is — see
 * SampleBanner — so the fallback is announced rather than disguised.
 */
/** An interval, moved by up to a tenth either way. */
export function spread(ms: number): number {
  return Math.round(ms * (0.9 + Math.random() * 0.2))
}

/**
 * What a trended stat's change is measured against: the period before, or
 * the same period a year earlier. The reader's choice, sent with the request.
 */
export type Comparison = 'previous' | 'year'

export function useReport(name: string, filters: RunFilters = {}, compare: Comparison = 'previous') {
  const live = connected()

  const query = useQuery<ReportView>({
    queryKey: ['report', name, filters, compare],
    // The default is not sent, so a server older than the choice still answers.
    queryFn: () => runReport(name, compare === 'previous' ? { filters } : { filters, compare }),
    enabled: live && name !== '',
    // A report is a query against somebody's warehouse. Re-running it because
    // a window regained focus is a cost their DBA notices and the reader did
    // not ask for.
    refetchOnWindowFocus: false,
    staleTime: 30_000,
    retry: 1,
    /* Live: a dashboard left open — on a wall, on a phone on a desk — asks
       again on the report's own interval, and redraws only if the figures
       changed: the server answers "unchanged" in a header otherwise, and the
       same object comes back. Spread by a tenth either way, so a room of
       screens opened together does not ask on the same second; and not at
       all while the tab is hidden or the screen asleep. */
    refetchInterval: (q) => spread((q.state.data?.live ?? 30) * 1000),
    refetchIntervalInBackground: false,
  })

  return { ...query, live }
}

/**
 * The last view of each report this page was given, with its tag, so asking
 * again can be answered "unchanged" in a header. A handful: they are the
 * reports on screen, and the oldest goes first.
 */
const lastViews = new Map<string, { tag: string; view: ReportView }>()

async function runReport(name: string,
  body: { filters?: RunFilters; params?: Record<string, unknown>; compare?: Comparison }) {
  const path = `/v1/reports/${encodeURIComponent(name)}`
  const sent = JSON.stringify(body)
  const key = path + sent
  const seen = lastViews.get(key)
  const res = await send(path, {
    method: 'POST',
    body: sent,
    headers: seen ? { 'if-none-match': seen.tag } : undefined,
  })
  /* Unchanged: the very object the screen already draws, so nothing on it
     redraws. */
  if (res.status === 304 && seen) return seen.view
  // The deployment's own map tiles are a path on the API, which is not
  // always this page's origin.
  const view = rootTiles((await res.json()) as ReportView, apiBase() ?? '')
  const tag = res.headers.get('etag')
  lastViews.delete(key)
  if (tag) {
    lastViews.set(key, { tag, view })
    if (lastViews.size > 16) lastViews.delete(lastViews.keys().next().value as string)
  }
  return view
}
