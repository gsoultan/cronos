import { useEffect, useRef, useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Button } from '@mantine/core'
import { call, publishDefinition, send } from '../lib/api'
import { relativeTime } from '../lib/format'

/* Here rather than beside the other calls, so they load with the edit screens
   and not with every page. */

/** One version of a definition: when it was last saved, and by whom. */
interface Revision {
  version: string
  at: string
  by: string
}

/** A definition's versions, last saved first. Empty where it was never saved here. */
function definitionVersions(kind: string, name: string) {
  return call<{ versions: Revision[] }>(
    `/v1/definitions/${kind}/${encodeURIComponent(name)}/versions`).then((r) => r.versions)
}

/** The exact bytes a definition held at a version. */
async function definitionAt(kind: string, name: string, version: string): Promise<string> {
  const res = await send(
    `/v1/definitions/${kind}/${encodeURIComponent(name)}/versions/${encodeURIComponent(version)}`)
  return res.text()
}

/**
 * Every version a definition has been saved at, and a way back to any of them.
 *
 * A restore is a save of the earlier bytes, conditional on the version the
 * editor opened, so it is validated, checked against what reads it and
 * refused if somebody saved in between, exactly as a save from the form is.
 * Nothing is lost by one: the version it replaces stays in the list.
 */
export function VersionHistory({ kind, name, current }: {
  kind: string
  name: string
  /** The version the editor holds, so the list can mark it and a restore can say what it replaces. */
  current: string
}) {
  const [open, setOpen] = useState(false)
  return (
    <>
      <Button size="xs" variant="default" data-testid="history" onClick={() => setOpen(true)}>
        History
      </Button>
      {open && (
        <HistoryPanel kind={kind} name={name} current={current}
          onClose={() => setOpen(false)} />
      )}
    </>
  )
}

function HistoryPanel({ kind, name, current, onClose }: {
  kind: string; name: string; current: string; onClose: () => void
}) {
  const close = useRef<HTMLButtonElement>(null)
  const client = useQueryClient()
  const [busy, setBusy] = useState('')
  const [error, setError] = useState('')
  const [shown, setShown] = useState('')
  const versions = useQuery({
    queryKey: ['versions', kind, name],
    queryFn: () => definitionVersions(kind, name),
  })

  useEffect(() => { close.current?.focus() }, [])
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => { if (e.key === 'Escape') onClose() }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [onClose])

  async function restore(r: Revision) {
    setBusy(r.version); setError('')
    try {
      await publishDefinition(await definitionAt(kind, name, r.version), current)
      await client.invalidateQueries({ queryKey: ['definition', kind, name] })
      await client.invalidateQueries({ queryKey: ['versions', kind, name] })
      // The editor remounts on what is now stored, and this panel with it.
      onClose()
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy('')
    }
  }

  return (
    <div className="fixed inset-0 z-100 flex justify-end bg-ink/25"
      onMouseDown={(e) => { if (e.target === e.currentTarget) onClose() }}>
      <div role="dialog" aria-modal="true" aria-labelledby="history-title" data-testid="history-panel"
        style={{ maxWidth: 560 }} className="h-full w-full overflow-y-auto bg-surface p-6 shadow-pop">
        <div className="flex items-start justify-between gap-4">
          <h2 id="history-title" className="text-title font-semibold text-ink">History</h2>
          <button ref={close} type="button" onClick={onClose} aria-label="Close"
            className="cursor-pointer rounded-md px-2 py-1 text-small text-ink-muted hover:bg-hover hover:text-ink">
            Close
          </button>
        </div>
        <p className="mt-2 text-small text-ink-secondary">
          Every version this was saved at, newest first. Restoring one saves it again,
          so the version it replaces stays here too.
        </p>
        {error && <p role="alert" className="mt-4 text-small text-danger">{error}</p>}
        {versions.isPending && <p className="mt-5 text-small text-ink-muted">Loading…</p>}
        {versions.data?.length === 0 && (
          <p className="mt-5 text-small text-ink-muted">
            Nothing saved here yet. This was read from the server's files, so its history is theirs.
          </p>
        )}
        <ol className="mt-5 grid gap-2">
          {versions.data?.map((r) => (
            <li key={r.version} data-testid="revision" className="rounded-lg border border-line p-3">
              <div className="flex items-center gap-3">
                <div className="min-w-0 flex-1">
                  <p className="text-small text-ink" title={new Date(r.at).toLocaleString()}>
                    {relativeTime(r.at)}{r.by ? ` · ${r.by}` : ''}
                  </p>
                  <p className="font-mono text-caption text-ink-muted">{r.version}</p>
                </div>
                <button type="button" onClick={() => setShown(shown === r.version ? '' : r.version)}
                  className="cursor-pointer text-small text-ink-muted underline hover:text-ink">
                  {shown === r.version ? 'Hide' : 'Show'}
                </button>
                {r.version === current
                  ? <span className="text-small font-semibold text-ink-secondary" data-testid="current">Current</span>
                  : <Button size="xs" variant="default" loading={busy === r.version} disabled={!!busy && busy !== r.version}
                      data-testid="restore" onClick={() => restore(r)}>Restore</Button>}
              </div>
              {shown === r.version && <Source kind={kind} name={name} version={r.version} />}
            </li>
          ))}
        </ol>
      </div>
    </div>
  )
}

/** The bytes of one version, as they were saved. */
function Source({ kind, name, version }: { kind: string; name: string; version: string }) {
  const text = useQuery({
    queryKey: ['version', kind, name, version],
    queryFn: () => definitionAt(kind, name, version),
    staleTime: Infinity,
  })
  return (
    <pre data-testid="revision-source"
      style={{ maxHeight: 360 }} className="mt-3 overflow-auto rounded-md bg-sunken p-3 font-mono text-caption text-ink-secondary">
      {text.data ?? 'Loading…'}
    </pre>
  )
}
