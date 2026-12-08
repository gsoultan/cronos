import type { ReportPayload, Tiles } from '../types'

/**
 * The payload with the deployment's own map tiles at the server it came from.
 *
 * Those come as a path on that server (`/v1/tiles/…`), because the server
 * does not know the address it is reached at. The page drawing them — a host
 * page embedding a report, a portal served from a CDN — would read a path as
 * one on its own origin, so whoever fetched the payload puts the server in
 * front of it. Every other basemap is already a full URL and is left alone.
 */
export function rootTiles<P extends Pick<ReportPayload, 'blocks'>>(payload: P, server: string): P {
  const base = server.replace(/\/$/, '')
  const at = (u?: string) => (u?.startsWith('/') && !u.startsWith('//') ? base + u : u)
  const root = (t?: Tiles) => {
    if (!t) return
    t.url = at(t.url)!
    t.url2x = at(t.url2x)
    root(t.dark)
  }
  for (const b of payload.blocks ?? []) if ('map' in b) root(b.map?.tiles)
  return payload
}
