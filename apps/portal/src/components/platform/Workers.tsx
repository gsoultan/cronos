import { useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Button, TextInput } from '@mantine/core'
import { PageHeader } from '../PageHeader'
import { EmptyState } from '../EmptyState'
import { Panel } from '../Panel'
import { Field } from '../form/Field'
import { StatusPill } from '../StatusPill'
import { Icon } from '../Icon'
import { RowMenu } from '../RowMenu'
import { apiBase } from '../../lib/api'
import {
  addWorker, reissueWorker, removeWorker, serveFrom, type Worker, type WorkerServe, workers,
} from '../../lib/platform'
import { Alert, LIST, Place, problem } from './shared'

/**
 * The machines that serve projects at their own addresses.
 *
 * Reports are still built, shared and managed here. A worker holds a copy of
 * the projects it serves, answers viewers at each project's address, and runs
 * the queries for databases only it can reach. Several organizations may share
 * one; each is served by its own process there and sees nothing of the others.
 */
export function Workers() {
  const client = useQueryClient()
  const [adding, setAdding] = useState(false)
  const [error, setError] = useState('')
  const [token, setToken] = useState<{ name: string; token: string } | null>(null)
  const list = useQuery({ queryKey: ['platform', 'workers'], queryFn: workers })
  const rows = list.data?.workers ?? []
  const changed = () => void client.invalidateQueries({ queryKey: ['platform', 'workers'] })

  return (
    <div data-testid="workers-page">
      <PageHeader title="Workers"
        description="Machines that serve an organization's reports from its own network. Each one connects out to this server, so no inbound port is needed."
        actions={!adding && (
          <Button onClick={() => setAdding(true)} data-testid="worker-add-toggle">Add worker</Button>
        )} />

      <Alert message={error || (list.error ? problem(list.error, 'Could not read the workers.') : '')} />

      {token && <Enrollment name={token.name} token={token.token} onClose={() => setToken(null)} />}

      {adding && (
        <AddWorker onRefused={setError} onCancel={() => setAdding(false)} onAdded={(name, t) => {
          setAdding(false)
          setToken({ name, token: t })
          changed()
        }} />
      )}

      {list.isPending ? (
        <p className="text-small text-ink-muted">Loading…</p>
      ) : rows.length === 0 ? (
        <div data-testid="platform-workers">
          <EmptyState title="No workers yet"
            description="Every organization is served from this server. Add a worker to serve one from its own network." />
        </div>
      ) : (
        <ul className={LIST} data-testid="platform-workers">
          {rows.map((w) => (
            <WorkerRow key={w.id} worker={w} onChanged={changed} onRefused={setError}
              onToken={(t) => setToken({ name: w.name, token: t })} />
          ))}
        </ul>
      )}
    </div>
  )
}

/** The one time a token is shown, with how to start the machine with it. */
function Enrollment({ name, token, onClose }: { name: string; token: string; onClose: () => void }) {
  const [copied, setCopied] = useState(false)
  return (
    <div className="mb-8 rounded-lg border border-accent bg-accent-wash p-4" data-testid="worker-token">
      <p className="text-small text-ink">
        Start <span className="font-medium">{name}</span> with this token within the hour. It is
        shown only once and works only once.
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

function AddWorker({ onAdded, onRefused, onCancel }: {
  onAdded: (name: string, token: string) => void
  onRefused: (m: string) => void
  onCancel: () => void
}) {
  const [name, setName] = useState('')
  const [serves, setServes] = useState<WorkerServe[]>([{ org: '', project: '', host: '' }])
  const [busy, setBusy] = useState(false)

  return (
    <div className="mb-8">
      <Panel title="Add worker" subtitle="Name the machine and choose the projects it serves.">
        <div className="grid gap-4">
          <Field label="Name" help="Letters, digits and hyphens, for example where it runs: aws-jakarta.">
            <TextInput value={name} data-testid="worker-name" placeholder="aws-jakarta"
              onChange={(e) => setName(e.currentTarget.value)} />
          </Field>
          <Serves value={serves} onChange={setServes} />
        </div>
      <div className="mt-6 flex flex-wrap justify-end gap-2 border-t border-line pt-4">
        <Button variant="default" onClick={onCancel}>Cancel</Button>
        <Button disabled={name.trim() === '' || !complete(serves)} loading={busy}
          data-testid="worker-save"
          onClick={() => {
            setBusy(true)
            onRefused('')
            addWorker(name.trim(), tidy(serves))
              .then((out) => onAdded(out.worker.name, out.enrollToken))
              .catch((err: unknown) =>
                onRefused(problem(err, 'Could not add the worker.')))
              .finally(() => setBusy(false))
          }}>
          Add worker
        </Button>
      </div>
      </Panel>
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
      .catch((err: unknown) => onRefused(problem(err, failed)))
      .finally(() => setBusy(false))
  }

  return (
    <li className="border-b border-line px-4 py-3 last:border-b-0" data-testid={`worker-${worker.name}`}>
      <div className="flex items-center gap-4">
        <span aria-hidden className="grid size-9 shrink-0 place-items-center rounded-md border border-line bg-sunken text-ink-muted">
          <Icon name="server" className="size-4" />
        </span>
        <span className="grid min-w-0 flex-1 gap-0.5">
          <span className="flex flex-wrap items-center gap-2 font-medium text-ink">
            {worker.name}
            <StatusPill value={worker.online ? 'Online' : worker.enrolled ? 'Offline' : 'Waiting to start'} />
          </span>
          <span className="truncate text-small text-ink-muted">{seen(worker)}</span>
        </span>
        {confirming ? (
          <span className="flex gap-2">
            <Button variant="default" size="xs" onClick={() => setConfirming(false)}>Keep</Button>
            <Button size="xs" color="red" loading={busy} data-testid={`worker-remove-${worker.name}`}
              onClick={() => act(() => removeWorker(worker.id), onChanged, 'Could not remove the worker.')}>
              Remove
            </Button>
          </span>
        ) : (
          <RowMenu kind="" name="" label={worker.name} deletable={false} actions={[
            { label: 'Change projects', testid: `worker-edit-${worker.name}`, onSelect: () => setEditing(true) },
            { label: 'New token', testid: `worker-token-${worker.name}`,
              onSelect: () => act(() => reissueWorker(worker.id), (out) => onToken(out.enrollToken),
                'Could not make a new token.') },
            { label: 'Remove worker…', testid: `worker-ask-remove-${worker.name}`, onSelect: () => setConfirming(true) },
          ]} />
        )}
      </div>
      <ul className="mt-3 flex flex-wrap gap-2 sm:pl-[52px]">
        {worker.serves.map((s) => (
          <li key={`${s.org}/${s.project}`} className="flex items-center gap-1.5 text-small">
            <Place org={s.org} project={s.project} />
            {s.host && <span className="text-ink-secondary">{s.host}</span>}
          </li>
        ))}
      </ul>
      {editing && (
        <div className="mt-3 grid gap-3 rounded-lg bg-sunken p-4">
          <Serves value={serves} onChange={setServes} />
          <div className="flex justify-end gap-2">
            <Button variant="default" size="xs" onClick={() => { setServes(worker.serves); setEditing(false) }}>Cancel</Button>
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
          <Field label="Organization">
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
          Add another project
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
