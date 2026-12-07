import { useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Button, Select, TextInput } from '@mantine/core'
import { PageHeader } from '../PageHeader'
import { EmptyState } from '../EmptyState'
import { Field } from '../form/Field'
import { RowMenu } from '../RowMenu'
import type { Person } from '../../lib/api'
import { amendAnywhere, everyPerson, grantPlatform } from '../../lib/platform'
import { NewAccount } from './NewAccount'
import { Alert, Avatar, LIST, Place, problem, ROLE_LABEL, ROLES } from './shared'

/**
 * Every account on the server, whichever organization it is in.
 *
 * Moving somebody to another organization is the one change no organization's
 * own administrators can make, which is why it lives here.
 */
export function People({ me }: { me: string }) {
  const client = useQueryClient()
  const [adding, setAdding] = useState(false)
  const [query, setQuery] = useState('')
  const [error, setError] = useState('')
  const list = useQuery({ queryKey: ['platform', 'people'], queryFn: everyPerson })
  const changed = () => void client.invalidateQueries({ queryKey: ['platform'] })

  const rows = list.data?.people ?? []
  const needle = query.trim().toLowerCase()
  const shown = needle
    ? rows.filter((p) => `${p.email} ${p.name ?? ''} ${p.org} ${p.project}`.toLowerCase().includes(needle))
    : rows

  return (
    <>
      <PageHeader title="People"
        description="Every account on this server. Move someone to another organization, turn an account off, or make them an administrator."
        actions={!adding && <Button onClick={() => setAdding(true)}>Add person</Button>} />

      <Alert message={error || (list.error ? problem(list.error, 'Could not read the accounts.') : '')} />

      {adding && (
        <NewAccount title="Add person" save="Add person"
          subtitle="Creates an account in any organization and project."
          onCancel={() => setAdding(false)} onError={setError}
          onDone={() => { setAdding(false); changed() }} />
      )}

      {rows.length > 0 && (
        <TextInput placeholder="Search by name, email or organization…" value={query}
          aria-label="Search people" data-testid="platform-search"
          onChange={(e) => setQuery(e.currentTarget.value)} className="mb-6 max-w-[360px]" />
      )}

      {list.isPending ? (
        <p className="text-small text-ink-muted">Loading…</p>
      ) : shown.length === 0 ? (
        <EmptyState title={needle ? 'Nobody matches that search' : 'No accounts yet'}
          description={needle ? 'Try part of a name, an address or an organization.'
            : 'Create an organization to add its first account.'} />
      ) : (
        <ul className={LIST} data-testid="platform-people">
          {shown.map((p) => (
            <PersonRow key={p.id} person={p} isMe={p.id === me} onChanged={changed} onError={setError} />
          ))}
        </ul>
      )}
    </>
  )
}

function PersonRow({ person, isMe, onChanged, onError }: {
  person: Person
  isMe: boolean
  onChanged: () => void
  onError: (m: string) => void
}) {
  const [moving, setMoving] = useState(false)
  const [org, setOrg] = useState(person.org)
  const [project, setProject] = useState(person.project)
  const [role, setRole] = useState<string>(person.role)
  const [busy, setBusy] = useState(false)

  function run(call: () => Promise<unknown>, failed: string, after?: () => void) {
    setBusy(true)
    onError('')
    call()
      .then(() => { after?.(); onChanged() })
      .catch((err: unknown) => onError(problem(err, failed)))
      .finally(() => setBusy(false))
  }

  const actions = [
    { label: 'Move to another organization', testid: `move-${person.id}`, onSelect: () => setMoving(true) },
    ...(isMe ? [] : [
      { label: person.disabled ? 'Turn account on' : 'Turn account off', testid: `toggle-${person.id}`,
        onSelect: () => run(() => amendAnywhere(person.id, { disabled: !person.disabled }), 'Could not change that.') },
      { label: 'Make administrator', testid: `grant-${person.id}`,
        onSelect: () => run(() => grantPlatform(person.id), 'Could not make them an administrator.') },
    ]),
  ]

  return (
    <li className="border-b border-line last:border-b-0" data-testid="platform-person">
      <div className="flex items-center gap-4 px-4 py-3">
        <Avatar name={person.name || person.email} />
        <span className="grid min-w-0 flex-1 gap-0.5">
          <span className="truncate font-medium text-ink">
            {person.name || person.email}
            {isMe && <span className="ml-2 text-caption text-accent">You</span>}
            {person.disabled && <span className="ml-2 text-caption text-bad">Turned off</span>}
          </span>
          {person.name && person.name !== person.email && <span className="truncate text-small text-ink-muted">{person.email}</span>}
          {/* On a phone the place and role sit under the name, not beside it. */}
          <span className="mt-1 flex items-center gap-2 md:hidden">
            <Place org={person.org} project={person.project} />
            <span className="text-small text-ink-secondary">{ROLE_LABEL[person.role] ?? person.role}</span>
          </span>
        </span>
        <span className="flex items-center gap-2 max-md:hidden">
          <Place org={person.org} project={person.project} />
          <span className="w-14 text-small text-ink-secondary">{ROLE_LABEL[person.role] ?? person.role}</span>
        </span>
        <RowMenu kind="" name="" label={person.email} actions={actions} deletable={false} />
      </div>

      {moving && (
        <div className="px-4 pb-4">
        <div className="grid gap-3 rounded-lg bg-sunken p-4 sm:grid-cols-[1fr_1fr_2fr_auto]">
          <Field label="Organization">
            <TextInput value={org} onChange={(e) => setOrg(e.currentTarget.value)} />
          </Field>
          <Field label="Project">
            <TextInput value={project} onChange={(e) => setProject(e.currentTarget.value)} />
          </Field>
          <Field label="Role">
            <Select data={ROLES} value={role} allowDeselect={false} onChange={(v) => setRole(v ?? 'viewer')} />
          </Field>
          <div className="flex items-end gap-2">
            <Button variant="default" onClick={() => setMoving(false)}>Cancel</Button>
            <Button loading={busy} disabled={org.trim() === '' || project.trim() === ''}
              onClick={() => run(() => amendAnywhere(person.id, { org: org.trim(), project: project.trim(), role }),
                'Could not move them.', () => setMoving(false))}>
              Move
            </Button>
          </div>
        </div>
        </div>
      )}
    </li>
  )
}
