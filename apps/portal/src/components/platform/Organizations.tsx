import { useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Button } from '@mantine/core'
import { PageHeader } from '../PageHeader'
import { EmptyState } from '../EmptyState'
import { Icon } from '../Icon'
import { Tag } from '../StatusPill'
import { tenants, type Tenant } from '../../lib/platform'
import { NewAccount } from './NewAccount'
import { Alert, problem } from './shared'

/**
 * Every organization on this server, each with its projects, laid out the way
 * Reports lays out folders: a heading per organization and a card per project.
 *
 * Read from where accounts actually are rather than from what this process
 * was configured to serve, so a project with people and no server behind it
 * still shows.
 */
export function Organizations() {
  const client = useQueryClient()
  const [adding, setAdding] = useState(false)
  const [error, setError] = useState('')
  const list = useQuery({ queryKey: ['platform', 'tenants'], queryFn: tenants })
  const rows = list.data?.tenants ?? []
  const orgs = byOrg(rows)
  const people = rows.reduce((n, t) => n + t.people, 0)

  return (
    <>
      <PageHeader title="Organizations"
        description="Every organization on this server, and the projects inside each one."
        actions={!adding && (
          <Button onClick={() => setAdding(true)} data-testid="onboard-toggle">New organization</Button>
        )} />

      <Alert message={error || (list.error ? problem(list.error, 'Could not read the organizations.') : '')} />

      {adding && (
        <NewAccount title="New organization" save="Create organization"
          subtitle="Creates the organization and project with its first account."
          onCancel={() => setAdding(false)} onError={setError}
          onDone={() => {
            setAdding(false)
            void client.invalidateQueries({ queryKey: ['platform'] })
          }} />
      )}

      {list.isPending ? (
        <p className="text-small text-ink-muted">Loading…</p>
      ) : rows.length === 0 ? (
        <EmptyState title="No organizations yet"
          description="Create the first one, with the account that will run it." />
      ) : (
        <div data-testid="platform-tenants">
          <p className="mb-6 text-small text-ink-muted">
            {count(orgs.length, 'organization')} · {count(rows.length, 'project')} · {count(people, 'person', 'people')}
          </p>
          {orgs.map(([org, projects]) => (
            <section key={org} className="mb-8" data-testid="platform-org">
              <h2 className="mb-3 text-caption font-semibold tracking-[0.06em] text-ink-muted uppercase">
                {org}
              </h2>
              <ul className="grid gap-3 [grid-template-columns:repeat(auto-fill,minmax(280px,1fr))]">
                {projects.map((t) => (
                  <li key={t.project}
                    className="flex h-full flex-col gap-2 rounded-lg border border-line bg-surface p-4 shadow-card">
                    <span className="flex items-center gap-2 font-semibold text-ink">
                      <Icon name="projects" className="size-4 text-ink-muted" />{t.project}
                    </span>
                    <span className="flex-1 text-small text-ink-secondary">
                      {count(t.people, 'person', 'people')}
                    </span>
                    {t.disabled > 0 && (
                      <span className="flex"><Tag>{t.disabled} turned off</Tag></span>
                    )}
                  </li>
                ))}
              </ul>
            </section>
          ))}
        </div>
      )}
    </>
  )
}

function byOrg(rows: Tenant[]): [string, Tenant[]][] {
  const out = new Map<string, Tenant[]>()
  for (const t of rows) out.set(t.org, [...(out.get(t.org) ?? []), t])
  return [...out.entries()]
    .toSorted(([a], [b]) => a.localeCompare(b))
    .map(([org, ps]) => [org, ps.toSorted((a, b) => a.project.localeCompare(b.project))])
}

export function count(n: number, one: string, many = `${one}s`): string {
  return `${n.toLocaleString('en')} ${n === 1 ? one : many}`
}
