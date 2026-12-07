import { useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { Button } from '@mantine/core'
import { PageHeader } from '../PageHeader'
import { platformAdmins, revokePlatform } from '../../lib/platform'
import { Alert, Avatar, LIST, Place, problem, ROW } from './shared'

/**
 * Who administers the server.
 *
 * They manage organizations and accounts, and cannot open an organization's
 * reports without being a member of it: that is what keeps one of these
 * accounts from being every organization's data at once (docs/tenancy.md).
 */
export function Administrators({ me }: { me: string }) {
  const client = useQueryClient()
  const [error, setError] = useState('')
  const [busy, setBusy] = useState('')
  const list = useQuery({ queryKey: ['platform', 'admins'], queryFn: platformAdmins })
  const admins = list.data?.admins ?? []

  return (
    <>
      <PageHeader title="Administrators"
        description="They manage organizations and accounts on this server. They can't open an organization's reports unless they're a member of it." />

      <Alert message={error || (list.error ? problem(list.error, 'Could not read the administrators.') : '')} />

      {list.isPending ? (
        <p className="text-small text-ink-muted">Loading…</p>
      ) : (
        <ul className={LIST} data-testid="platform-admins">
          {admins.map((a) => (
            <li key={a.id} className={`${ROW} flex-nowrap`}>
              <Avatar name={a.name || a.email} />
              <span className="grid min-w-0 flex-1 gap-0.5">
                <span className="truncate font-medium text-ink">
                  {a.name || a.email}
                  {a.id === me && <span className="ml-2 text-caption text-accent">You</span>}
                </span>
                {a.name && a.name !== a.email && <span className="truncate text-small text-ink-muted">{a.email}</span>}
                <span className="mt-1 sm:hidden"><Place org={a.org} project={a.project} /></span>
              </span>
              <span className="max-sm:hidden"><Place org={a.org} project={a.project} /></span>
              {/* Their own is not hidden: stepping down is a real thing to want,
                  and the server refuses only the last one. */}
              <Button variant="default" size="xs" loading={busy === a.id}
                data-testid={`revoke-${a.id}`}
                onClick={() => {
                  setBusy(a.id)
                  setError('')
                  revokePlatform(a.id)
                    .then(() => client.invalidateQueries({ queryKey: ['platform'] }))
                    .catch((err: unknown) => setError(problem(err, 'Could not remove it.')))
                    .finally(() => setBusy(''))
                }}>
                {a.id === me ? 'Step down' : 'Remove'}
              </Button>
            </li>
          ))}
          {admins.length === 1 && (
            <li className="bg-sunken px-4 py-3 text-small text-ink-secondary">
              This is the only administrator. To hand the role over, make someone else
              an administrator from{' '}
              <Link to="/platform/$" params={{ _splat: 'people' }}>People</Link> first.
            </li>
          )}
        </ul>
      )}
    </>
  )
}
