import { ApiError, apiConfig, signOut } from './api'

/**
 * A draft typeset as the PDF its paginated output would be — the document a
 * schedule would attach, before anything is published. Read as the signed-in
 * author, so it holds the rows the published one would hold for them.
 *
 * Here rather than in api.ts, which is in the first screen's bundle: only the
 * editor asks for a PDF, and the editor is loaded when it is opened. Refused
 * as every call is — the session ended on a 401, the server's own sentence
 * otherwise.
 */
export async function previewDocument(yaml: string, signal?: AbortSignal): Promise<Blob> {
  const cfg = apiConfig()
  if (!cfg) throw new ApiError(0, 'Not connected to a cronos server.')
  const res = await fetch(cfg.base + '/v1/preview/document', {
    method: 'POST',
    signal,
    headers: { authorization: `Bearer ${cfg.token}`, 'content-type': 'application/json' },
    body: JSON.stringify({ report: yaml }),
  })
  if (res.status === 401) signOut()
  if (!res.ok) {
    const body = (await res.json().catch(() => ({}))) as { error?: string }
    throw new ApiError(res.status, body.error ?? `The server returned ${res.status}.`)
  }
  return res.blob()
}
