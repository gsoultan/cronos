import { useEffect, useState } from 'react'
import { Button, PasswordInput, Select, TextInput } from '@mantine/core'
import { PageHeader } from '../PageHeader'
import { Field } from '../form/Field'
import { StatusPill } from '../StatusPill'
import { ApiError } from '../../lib/api'
import { Alert } from './shared'
import {
  checkForUpdates, installUpdate, setUpdatePolicy, updates,
  type CronosServer, type Rollout, type RolloutStep, type UpdateEvent, type UpdatePolicy,
  type UpdateStatus,
} from '../../lib/platform'

const CARD = 'mb-6 overflow-hidden rounded-lg border border-line bg-surface shadow-card'
const HEAD = 'flex flex-wrap items-center justify-between gap-4 border-b border-line p-4'
const ROW = 'border-b border-line px-4 py-3 last:border-b-0'

/** How often the page reads again while an update is moving servers. */
const WATCHING_MS = 3000

/**
 * Platform › Updates: the release, the newest one out, an update in progress,
 * the servers, what installs by itself, and what happened before.
 *
 * While an update runs the page reads every few seconds, and a read that fails
 * is not an error: the server answering it may be the one restarting.
 */
export function Updates() {
  const [refused, setRefused] = useState('')
  return (
    <div data-testid="updates-page">
      <PageHeader title="Updates"
        description="The release each server runs, the newest one out, and what installs by itself." />
      <Alert message={refused} />
      <LiveUpdates onRefused={setRefused} />
    </div>
  )
}

function LiveUpdates({ onRefused }: { onRefused: (m: string) => void }) {
  const [status, setStatus] = useState<UpdateStatus | null>(null)
  const [reloads, setReloads] = useState(0)
  const moving = status?.rollout?.phase === 'running'

  useEffect(() => {
    let live = true
    updates()
      .then((out) => { if (live) setStatus(out) })
      .catch((err: unknown) => {
        if (live && !moving) onRefused(err instanceof ApiError ? err.message : 'Could not read the updates.')
      })
    return () => { live = false }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [reloads])

  useEffect(() => {
    if (!moving) return
    const t = window.setInterval(() => setReloads((n) => n + 1), WATCHING_MS)
    return () => window.clearInterval(t)
  }, [moving])

  const changed = () => setReloads((n) => n + 1)

  if (status === null) {
    return <p className="p-8 text-center text-ink-muted">Loading…</p>
  }
  return (
    <>
      <ReleaseCard status={status} onChanged={changed} onRefused={onRefused} />
      {status.rollout && <RolloutCard rollout={status.rollout} />}
      <ServersCard servers={status.servers ?? []} />
      <PolicyCard policy={status.policy} onSaved={setStatus} onRefused={onRefused} />
      <HistoryCard history={status.history} />
    </>
  )
}

/** The running release, the newest one out, and Install. */
function ReleaseCard({ status, onChanged, onRefused }: {
  status: UpdateStatus
  onChanged: () => void
  onRefused: (m: string) => void
}) {
  const [checking, setChecking] = useState(false)
  const { check } = status
  const offer = check.offer && check.verified ? check.offer : undefined
  const busy = status.rollout?.phase === 'running'

  return (
    <section className={CARD} data-testid="updates-release">
      <div className={HEAD}>
        <div>
          <h2 className="text-lead font-semibold text-ink">
            Running <span data-testid="updates-running">{tag(status.running)}</span>
          </h2>
          <p className="mt-1 text-small text-ink-secondary">
            {check.at && !check.at.startsWith('0001') ? `Last checked ${when(check.at)}.` : 'Not checked yet.'} Every server checks once a day.
          </p>
        </div>
        <Button loading={checking} data-testid="updates-check"
          onClick={() => {
            setChecking(true)
            onRefused('')
            checkForUpdates()
              .then(onChanged)
              .catch((err: unknown) =>
                onRefused(err instanceof ApiError ? err.message : 'Could not check for updates.'))
              .finally(() => setChecking(false))
          }}>
          Check for updates
        </Button>
      </div>
      <div className="grid gap-3 p-4" data-testid="updates-offer">
        {check.failed && <p className="text-small text-ink-secondary">{check.failed}</p>}
        {check.offer && !check.verified && (
          <p className="text-small text-ink">
            {check.offer.version} is out, but its signature did not check out, so it is not
            offered: {check.refused}
          </p>
        )}
        {!check.failed && !check.offer && check.at && (
          <div className="flex items-center gap-3">
            <StatusPill value="Up to date" like="Online" />
            <span className="text-small text-ink-secondary">No newer release.</span>
          </div>
        )}
        {offer && (
          <>
            <div className="flex flex-wrap items-center gap-3">
              <StatusPill value="Update available" like="Sent" />
              <span className="font-medium text-ink">{offer.version}</span>
              <span className="text-small text-ink-secondary">
                {STEPS[check.step ?? ''] ?? 'A newer release'}, published {day(offer.published)}.
                Its signature is proven.
              </span>
              {offer.page && (
                <a href={offer.page} target="_blank" rel="noreferrer" className="text-small">
                  Release notes
                </a>
              )}
            </div>
            {status.canInstall && !busy && (
              <Install version={offer.version} onStarted={onChanged} onRefused={onRefused}
                again={status.rollout?.phase === 'halted' && status.rollout.target === offer.version} />
            )}
          </>
        )}
      </div>
    </section>
  )
}

const STEPS: Record<string, string> = {
  patch: 'A bug-fix release',
  minor: 'A feature release',
  major: 'A major release, which may need you to change something',
}

/** Install, then the password, then the rollout. */
function Install({ version, again, onStarted, onRefused }: {
  version: string
  /** The last update stopped on this release: pressing it is trying again. */
  again: boolean
  onStarted: () => void
  onRefused: (m: string) => void
}) {
  const [confirming, setConfirming] = useState(false)
  const [password, setPassword] = useState('')
  const [busy, setBusy] = useState(false)

  if (!confirming) {
    return (
      <div>
        <Button data-testid="updates-install" onClick={() => setConfirming(true)}>
          {again ? `Try ${version} again` : `Install ${version}`}
        </Button>
      </div>
    )
  }
  return (
    <form className="grid max-w-[440px] gap-3 rounded-lg bg-sunken p-3" data-testid="updates-confirm"
      onSubmit={(e) => {
        e.preventDefault()
        setBusy(true)
        onRefused('')
        installUpdate(version, password)
          .then(() => { setConfirming(false); onStarted() })
          .catch((err: unknown) =>
            onRefused(err instanceof ApiError ? err.message : 'Could not start the update.'))
          .finally(() => { setBusy(false); setPassword('') })
      }}>
      <p className="text-small text-ink">
        Every server backs up the store first, then restarts into {version} one at a time.
        People stay signed in. A server that cannot start goes back by itself.
      </p>
      <Field label="Your password">
        <PasswordInput value={password} autoComplete="current-password" data-testid="updates-password"
          onChange={(e) => setPassword(e.currentTarget.value)} />
      </Field>
      <div className="flex gap-2">
        <Button type="submit" loading={busy} disabled={password === ''} data-testid="updates-install-confirm">
          Install {version}
        </Button>
        <Button variant="subtle" color="gray" onClick={() => setConfirming(false)}>Cancel</Button>
      </div>
    </form>
  )
}

/** The update in progress, or the last one, server by server. */
function RolloutCard({ rollout }: { rollout: Rollout }) {
  const title = {
    running: `Updating to ${rollout.target}`,
    finished: `Updated to ${rollout.target}`,
    halted: `The update to ${rollout.target} stopped`,
  }[rollout.phase]
  return (
    <section className={CARD} data-testid="updates-rollout">
      <div className={HEAD}>
        <div>
          <h2 className="text-lead font-semibold text-ink">{title}</h2>
          <p className="mt-1 max-w-[68ch] text-small text-ink-secondary">
            Started {when(rollout.started)} by {rollout.by === 'automatic' ? 'the policy' : rollout.by},
            from {tag(rollout.from)}.
            {rollout.backup && <> The store was backed up first to <code>{rollout.backup}</code>.</>}
          </p>
        </div>
      </div>
      {rollout.phase === 'halted' && rollout.detail && (
        <p className="border-b border-line bg-serious/10 px-4 py-2 text-small text-ink" data-testid="updates-halted">
          {rollout.detail}. No other server was touched.
        </p>
      )}
      <ul>
        {rollout.steps.map((s) => (
          <li key={s.instance} className={`${ROW} flex flex-wrap items-center gap-4`}>
            <span className="min-w-[200px] flex-1">
              <span className="font-medium text-ink">{s.host}</span>
              <span className="ml-2 text-caption text-ink-muted">{s.instance.slice(0, 8)}</span>
              {s.detail && <span className="mt-1 block text-small text-ink-secondary">{s.detail}</span>}
            </span>
            {rollout.phase === 'halted' && s.state === 'waiting'
              ? <StatusPill value="Not touched" />
              : <StatusPill value={STEP[s.state][0]} like={STEP[s.state][1]} />}
          </li>
        ))}
      </ul>
    </section>
  )
}

/*
 * Each label with the status whose colour it takes: Online is good, Offline
 * bad, Sent under way, Delayed needs somebody; no second is neutral.
 */
type Pill = [label: string, like?: string]

const STEP: Record<RolloutStep['state'], Pill> = {
  waiting: ['Waiting'],
  updating: ['Updating', 'Sent'],
  healthy: ['Updated', 'Online'],
  deploy: ['Waiting to deploy', 'Delayed'],
  skipped: ['Skipped'],
  failed: ['Failed', 'Offline'],
}

/** Every server that reported in during the last minute. */
function ServersCard({ servers }: { servers: CronosServer[] }) {
  return (
    <section className={CARD} data-testid="updates-servers">
      <div className={HEAD}>
        <div>
          <h2 className="text-lead font-semibold text-ink">Servers</h2>
          <p className="mt-1 max-w-[68ch] text-small text-ink-secondary">
            Servers run from an image are updated by whatever deploys them; the others update themselves.
          </p>
        </div>
      </div>
      {servers.length === 0 ? (
        <p className="p-8 text-center text-small text-ink-muted">No server has reported in.</p>
      ) : (
        <ul>
          {servers.map((s) => (
            <li key={s.id} className={`${ROW} flex flex-wrap items-center gap-4`} data-testid="updates-server">
              <span className="min-w-[200px] flex-1">
                <span className="font-medium text-ink">{s.host}</span>
                <span className="ml-2 text-caption text-ink-muted">
                  {tag(s.version)} · {HOW[s.how] ?? 'redeployed to update'} · up since {when(s.started)}
                </span>
                {s.detail && <span className="mt-1 block text-small text-ink-secondary">{s.detail}</span>}
              </span>
              <StatusPill value={SERVER[s.state][0]} like={SERVER[s.state][1]} />
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}

/* Anything else runs from an image, and is updated by redeploying it. */
const HOW: Record<string, string> = {
  'in-place': 'updates itself',
  'by-hand': 'updated by hand',
}

const SERVER: Record<CronosServer['state'], Pill> = {
  serving: ['Online'],
  probation: ['On probation', 'Sent'],
  returned: ['Went back', 'Delayed'],
  restarting: ['Updating', 'Sent'],
}

const MODES = [
  { value: 'manual', label: 'Nothing: I press Install' },
  { value: 'patches', label: 'Bug-fix releases' },
  { value: 'every', label: 'Every release' },
]

const HOURS = Array.from({ length: 24 }, (_, h) => ({ value: String(h), label: `${String(h).padStart(2, '0')}:00` }))
const LENGTHS = [1, 2, 3, 4, 6, 8, 12, 24].map((h) => ({ value: String(h), label: h === 1 ? '1 hour' : `${h} hours` }))

/** What installs by itself, and when. */
function PolicyCard({ policy, onSaved, onRefused }: {
  policy: UpdatePolicy
  onSaved: (s: UpdateStatus) => void
  onRefused: (m: string) => void
}) {
  const [draft, setDraft] = useState(policy)
  const [busy, setBusy] = useState(false)
  useEffect(() => setDraft(policy), [policy])
  const unchanged = JSON.stringify(draft) === JSON.stringify(policy)
  const set = (change: Partial<UpdatePolicy>) => setDraft((d) => ({ ...d, ...change }))

  return (
    <section className={CARD} data-testid="updates-policy">
      <div className={HEAD}>
        <div>
          <h2 className="text-lead font-semibold text-ink">Installing by itself</h2>
          <p className="mt-1 max-w-[68ch] text-small text-ink-secondary">
            Inside the window, the servers install what you allow here the same way Install does.
            A release that failed once is never tried again by itself. The time zone is a tz
            database name, such as Asia/Jakarta or UTC.
          </p>
        </div>
      </div>
      <div className="grid gap-4 p-4 sm:grid-cols-2">
        <Field label="Install by itself">
          <Select data={MODES} value={draft.mode} allowDeselect={false} data-testid="updates-mode"
            onChange={(v) => v && set({ mode: v as UpdatePolicy['mode'] })} />
        </Field>
        <Field label="Time zone">
          <TextInput placeholder="Asia/Jakarta" value={draft.zone} onChange={(e) => set({ zone: e.currentTarget.value })} />
        </Field>
        <Field label="Window opens at">
          <Select data={HOURS} value={String(draft.from)} allowDeselect={false}
            disabled={draft.mode === 'manual'} onChange={(v) => v && set({ from: Number(v) })} />
        </Field>
        <Field label="For">
          <Select data={LENGTHS} value={String(draft.hours)} allowDeselect={false}
            disabled={draft.mode === 'manual'} onChange={(v) => v && set({ hours: Number(v) })} />
        </Field>
        <div>
          <Button disabled={unchanged} loading={busy} data-testid="updates-policy-save"
            onClick={() => {
              setBusy(true)
              onRefused('')
              setUpdatePolicy({ ...draft, zone: draft.zone.trim() })
                .then(onSaved)
                .catch((err: unknown) =>
                  onRefused(err instanceof ApiError ? err.message : 'Could not save the policy.'))
                .finally(() => setBusy(false))
            }}>
            Save
          </Button>
        </div>
      </div>
    </section>
  )
}

/** Updates started, finished and stopped, newest first. */
function HistoryCard({ history }: { history: UpdateEvent[] }) {
  return (
    <section className={CARD} data-testid="updates-history">
      <div className={HEAD}>
        <h2 className="text-lead font-semibold text-ink">History</h2>
      </div>
      {history.length === 0 ? (
        <p className="p-8 text-center text-small text-ink-muted">Nothing installed from here yet.</p>
      ) : (
        <ul>
          {settled(history).map((e) => (
            <li key={e.id} className={`${ROW} flex flex-wrap items-center gap-4`}>
              <span className="min-w-[200px] flex-1">
                <span className="text-ink">{e.outcome === 'policy' ? 'Policy changed' : `${tag(e.from)} → ${tag(e.to)}`}</span>
                <span className="ml-2 text-caption text-ink-muted">
                  {when(e.at)} · {e.by === 'automatic' ? 'by the policy' : e.by}
                </span>
                {e.detail && <span className="mt-1 block text-small text-ink-secondary">{e.detail}</span>}
              </span>
              <StatusPill value={OUTCOME[e.outcome][0]} like={OUTCOME[e.outcome][1]} />
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}

const OUTCOME: Record<UpdateEvent['outcome'], Pill> = {
  started: ['Started', 'Sent'],
  done: ['Updated', 'Online'],
  'rolled-back': ['Went back', 'Delayed'],
  failed: ['Failed', 'Offline'],
  policy: ['Saved'],
}

/*
 * An update that ended is one line, not two: its "started" is dropped once the
 * same move has a later "done" or "failed".
 */
function settled(history: UpdateEvent[]): UpdateEvent[] {
  return history.filter((e, i) => e.outcome !== 'started'
    || !history.slice(0, i).some((later) => later.from === e.from && later.to === e.to
      && (later.outcome === 'done' || later.outcome === 'failed')))
}

/** A release as its tag reads: a build stamps 2.0.91, the feed says v2.0.91. */
function tag(version: string): string {
  return /^\d/.test(version) ? `v${version}` : version
}

function when(at: string): string {
  return new Date(at).toLocaleString()
}

function day(at: string): string {
  return new Date(at).toLocaleDateString()
}
