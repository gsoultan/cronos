import type { GeoMap, MapViewAsk } from '@cronos/charts'
import { apiBase, ApiError, serverMessage, type ReportView } from './api'

/*
 * Kept out of api.ts because only the shared-link page calls these: api.ts is
 * in the first load of every page, and this is one page.
 */

/**
 * Opens a share, and reads the report behind it.
 *
 * The only pair of calls in this file that send no session: whoever follows a
 * share link is not signed in and has no identity here. The link is exchanged
 * for a short-lived token pinned to one report, and that token — not the
 * session — is what reads it.
 */
export async function openShare(id: string): Promise<{ token: string; report: string }> {
  const base = apiBase()
  if (!base) throw new ApiError(0, 'This portal is not connected to a server.')

  const r = await fetch(`${base}/v1/shares/${encodeURIComponent(id)}/open`, { method: 'POST' })
  if (!r.ok) throw new ApiError(r.status, await serverMessage(r))
  return r.json() as Promise<{ token: string; report: string }>
}

/** Renders a shared report with the token that opening it returned. */
export async function readShared(token: string, report: string): Promise<ReportView> {
  const base = apiBase()
  if (!base) throw new ApiError(0, 'This portal is not connected to a server.')

  const r = await fetch(`${base}/v1/embed/reports/${encodeURIComponent(report)}`, {
    method: 'POST',
    headers: { authorization: `Bearer ${token}`, 'content-type': 'application/json' },
    body: '{}',
  })
  if (!r.ok) throw new ApiError(r.status, await serverMessage(r))
  return r.json() as Promise<ReportView>
}

/** The part of a shared report's large map in view, with the same token. */
export async function readSharedMap(token: string, report: string, ask: MapViewAsk,
  signal: AbortSignal): Promise<GeoMap> {
  const base = apiBase()
  if (!base) throw new ApiError(0, 'This portal is not connected to a server.')

  const r = await fetch(`${base}/v1/embed/reports/${encodeURIComponent(report)}/map`, {
    method: 'POST',
    signal,
    headers: { authorization: `Bearer ${token}`, 'content-type': 'application/json' },
    body: JSON.stringify(ask),
  })
  if (!r.ok) throw new ApiError(r.status, await serverMessage(r))
  return r.json() as Promise<GeoMap>
}
