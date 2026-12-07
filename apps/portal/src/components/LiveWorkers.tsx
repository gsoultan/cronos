import { useEffect, useState } from 'react'
import { Button, TextInput } from '@mantine/core'
import { Field } from './form/Field'
import { StatusPill } from './StatusPill'
import { apiBase, ApiError } from '../lib/api'
import {
  addWorker, reissueWorker, removeWorker, serveFrom, type Worker, type WorkerServe, workers,
} from '../lib/platform'

const CARD = 'mb-6 overflow-hidden rounded-lg border border-line bg-surface shadow-card'
const HEAD = 'flex flex-wrap items-center justify-between gap-4 border-b border-line p-4'

/**
 * The machines that serve projects at their own addresses.
 *
 * Reports are still built, shared and managed here. A worker holds a copy of
 * the projects it serves, answers viewers at each project's address, and runs
 * the queries for databases only it can reach. Several organisations may share
 * one; each is served by its own process there and sees nothing of the others.
 */
export function LiveWorkers({ onRefused }: { onRefused: (m: string) => void }) {
  const [rows, setRows] = useState<Worker[] | null>(null)
  const [reloads, setReloads] = useState(0)
  const [adding, setAdding] = useState(false)
  const [token, setToken] = useState<{ name: string; token: string } | null>(null)

  useEffect(() => {
    let live = true
    workers()
      .then((out) => { if (live) setRows(out.workers) })
      .catch((err: unknown) => {
        if (live) onRefused(err instanceof ApiError ? err.message : 'Could not read the workers.')
      })
    return () => { live = false }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [reloads])

  const changed = () => setReloads((n) => n + 1)

  return (
    <section className={CARD} data-testid="platform-workers">
      <div className={HEAD}>
        <div>
          <h2 className="text-lead font-semibold text-ink">Workers</h2>
          <p className="mt-1 max-w-[68ch] text-small text-ink-secondary">
            Machines that serve projects to their viewers at their own address, and
            reach the databases this platform cannot. Each dials out to here; none
            needs a port opened.
          </p>
        </div>
        <Button onClick={() => setAdding((v) => !v)} data-testid="worker-add-toggle">
          {adding ? 'Cancel' : 'Add a worker'}
        </Button>
      </div>

      {token && <Enrollment name={token.name} token={token.token} onClose={() => setToken(null)} />}

      {adding && (
        <AddWorker onRefused={onRefused} onAdded={(name, t) => {
          setAdding(false)
          setToken({ name, token: t })
          changed()
        }} />
      )}

      {rows === null ? (
        <p className="p-8 text-center text-ink-muted">Loading…</p>
      ) : rows.length === 0 ? (
        <p className="p-8 text-center text-small text-ink-muted">
          No workers. Every project is served from this platform.
        </p>
      ) : (
        <ul>
          {rows.map((w) => (
            <WorkerRow key={w.id} worker={w} onChanged={changed} onRefused={onRefused}
              onToken={(t) => setToken({ name: w.name, token: t })} />
          ))}
        </ul>
      )}
    </section>
  )
}

/** The one time a token is shown, with how to start the machine with it. */
function Enrollment({ name, token, onClose }: { name: string; token: string; onClose: () => void }) {
  const [copied, setCopied] = useState(false)
  return (
    <div className="border-b border-line bg-sunken p-4" data-testid="worker-token">
      <p className="text-small text-ink">
        Start <span className="font-medium">{name}</span> with this token within the hour. It is
        shown once and works once.
      </p>
      <code className="mt-2 block break-all rounded-md bg-surface px-3 py-2 text-small text-ink">
        CRONOS_PLATFORM={apiBase() ?? window.location.origin} CRONOS_ENROLL={token}
      </code>
      <div className="mt-3 flex gap-2">
        <Button size="xs" onClick={() => {
          void navigator.clipboard?.writeText(token)
          setCopied(true)
        }}>
          {copied ? 'Copied' : 'Copy the token'}
        </Button>
        <Button size="xs" variant="subtle" color="gray" onClick={onClose}>Done</Button>
      </div>
    </div>
  )
}

function AddWorker({ onAdded, onRefused }: {
  onAdded: (name: string, token: string) => void
  onRefused: (m: string) => void
}) {
  const [name, setName] = useState('')
  const [serves, setServes] = useState<WorkerServe[]>([{ org: '', project: '', host: '' }])
  const [busy, setBusy] = useState(false)

  return (
    <div className="grid gap-4 border-b border-line p-4">
      <Field label="Name" help="Letters, digits and hyphens: where it runs, say aws-jakarta.">
        <TextInput value={name} data-testid="worker-name" placeholder="aws-jakarta"
          onChange={(e) => setName(e.currentTarget.value)} />
      </Field>
      <Serves value={serves} onChange={setServes} />
      <div>
        <Button disabled={name.trim() === '' || !complete(serves)} loading={busy}
          data-testid="worker-save"
          onClick={() => {
            setBusy(true)
            onRefused('')
            addWorker(name.trim(), tidy(serves))
              .then((out) => onAdded(out.worker.name, out.enrollToken))
              .catch((err: unknown) =>
                onRefused(err instanceof ApiError ? err.message : 'Could not add it.'))
              .finally(() => setBusy(false))
          }}>
          Add the worker
        </Button>
      </div>
    </div>
  )
}

function WorkerRow({ worker, onChanged, onRefused, onToken }: {
  worker: Worker
  onChanged: () => void
  onRefused: (m: string) => void
  onToken: (token: string) => void
}) {
  const [editing, setEditing] = useState(false)
  const [confirming, setConfirming] = useState(false)
  const [serves, setServes] = useState<WorkerServe[]>(worker.serves)
  const [busy, setBusy] = useState(false)

  function act<T>(call: () => Promise<T>, after: (out: T) => void, failed: string) {
    setBusy(true)
    onRefused('')
    call()
      .then(after)
      .catch((err: unknown) => onRefused(err instanceof ApiError ? err.message : failed))
      .finally(() => setBusy(false))
  }

  return (
    <li className="border-b border-line px-4 py-3 last:border-b-0" data-testid={`worker-${worker.name}`}>
      <div className="flex flex-wrap items-center gap-4">
        <span className="min-w-[200px] flex-1">
          <span className="font-medium text-ink">{worker.name}</span>
          <span className="ml-2 text-caption text-ink-muted">{seen(worker)}</span>
        </span>
        <StatusPill value={worker.online ? 'Online' : worker.enrolled ? 'Offline' : 'Waiting to start'} />
        <Button variant="subtle" color="gray" size="xs" onClick={() => setEditing((v) => !v)}>
          {editing ? 'Cancel' : 'Edit'}
        </Button>
        <Button variant="subtle" color="gray" size="xs" loading={busy}
          onClick={() => act(() => reissueWorker(worker.id), (out) => onToken(out.enrollToken),
            'Could not make a new token.')}>
          New token
        </Button>
        {confirming ? (
          <>
            <Button size="xs" color="red" loading={busy} data-testid={`worker-remove-${worker.name}`}
              onClick={() => act(() => removeWorker(worker.id), onChanged, 'Could not remove it.')}>
              Remove it
            </Button>
            <Button variant="subtle" color="gray" size="xs" onClick={() => setConfirming(false)}>
              Keep it
            </Button>
          </>
        ) : (
          <Button variant="subtle" color="gray" size="xs" onClick={() => setConfirming(true)}>
            Remove
          </Button>
        )}
      </div>
      <ul className="mt-2 grid gap-1">
        {worker.serves.map((s) => (
          <li key={`${s.org}/${s.project}`} className="text-small text-ink-secondary">
            {s.org}<span className="text-ink-muted"> / </span>{s.project}
            {s.host && <span className="ml-2 text-ink">{s.host}</span>}
          </li>
        ))}
      </ul>
      {editing && (
        <div className="mt-3 grid gap-3 rounded-lg bg-sunken p-3">
          <Serves value={serves} onChange={setServes} />
          <div>
            <Button size="xs" loading={busy} disabled={!complete(serves)}
              onClick={() => act(() => serveFrom(worker.id, tidy(serves)),
                () => { setEditing(false); onChanged() }, 'Could not change it.')}>
              Save
            </Button>
          </div>
        </div>
      )}
    </li>
  )
}

/** The projects a worker serves, and the address each answers at. */
function Serves({ value, onChange }: { value: WorkerServe[]; onChange: (v: WorkerServe[]) => void }) {
  const set = (i: number, change: Partial<WorkerServe>) =>
    onChange(value.map((s, at) => (at === i ? { ...s, ...change } : s)))

  return (
    <div className="grid gap-3">
      {value.map((s, i) => (
        <div key={i} className="grid gap-3 sm:grid-cols-[1fr_1fr_2fr_auto]">
          <Field label="Organisation">
            <TextInput size="xs" value={s.org} placeholder="mulford"
              onChange={(e) => set(i, { org: e.currentTarget.value })} />
          </Field>
          <Field label="Project">
            <TextInput size="xs" value={s.project} placeholder="main"
              onChange={(e) => set(i, { project: e.currentTarget.value })} />
          </Field>
          <Field label="Address" required={false}
            help="Where its viewers open it. One address answers for one project.">
            <TextInput size="xs" value={s.host ?? ''} placeholder="dashboard.mulford.id"
              onChange={(e) => set(i, { host: e.currentTarget.value })} />
          </Field>
          <div className="flex items-end">
            <Button variant="subtle" color="gray" size="xs" disabled={value.length === 1}
              onClick={() => onChange(value.filter((_, at) => at !== i))}>
              Remove
            </Button>
          </div>
        </div>
      ))}
      <div>
        <Button variant="subtle" size="xs"
          onClick={() => onChange([...value, { org: '', project: '', host: '' }])}>
          Add a project
        </Button>
      </div>
    </div>
  )
}

function complete(serves: WorkerServe[]): boolean {
  return serves.length > 0 && serves.every((s) => s.org.trim() !== '' && s.project.trim() !== '')
}

function tidy(serves: WorkerServe[]): WorkerServe[] {
  return serves.map((s) => ({ org: s.org.trim(), project: s.project.trim(), host: (s.host ?? '').trim() }))
}

function seen(w: Worker): string {
  if (!w.enrolled) return 'not started yet'
  const at = w.lastSeen ? new Date(w.lastSeen).toLocaleString() : 'never'
  return `last checked in ${at}${w.version ? ` · ${w.version}` : ''}`
}
