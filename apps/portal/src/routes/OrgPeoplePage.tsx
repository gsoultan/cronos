import { useMemo, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { TextInput } from '@mantine/core'
import { PageHeader } from '../components/PageHeader'
import { EmptyState } from '../components/EmptyState'
import { connected, orgPeople, type OrgMember } from '../lib/api'
import { useWorkspace } from '../lib/WorkspaceContext'
import { people as samplePeople, peopleIn } from '../lib/people'
import { projects } from '../lib/workspace'
import { relativeTime } from '../lib/format'

const ORG_ROLE: Record<string, string> = { owner: 'Owner', admin: 'Admin' }
const ROLE: Record<string, string> = { admin: 'Admin', editor: 'Editor', viewer: 'Viewer' }

/**
 * Everybody in the organisation, and what each of them can reach in it.
 *
 * The question a project's own People list cannot answer without opening every
 * project in turn: "what can Dewi see here?". One row per person, with each of
 * this organisation's projects they can enter and the role they hold there.
 *
 * Read-only. Adding somebody to a project, or changing their role there, is
 * done in that project's settings, where the role means something; this page
 * says where to go. Somebody whose account lives in another organisation is
 * marked a guest and shown with what they hold here and nothing else.
 */
export function OrgPeoplePage() {
  const { org } = useWorkspace()
  const live = connected()
  const [query, setQuery] = useState('')

  const answer = useQuery({ queryKey: ['org-people', org.id], queryFn: orgPeople, enabled: live })

  const all: OrgMember[] = useMemo(() => live
    ? answer.data?.people ?? []
    : peopleIn(org, samplePeople).map((p) => ({
        id: p.id, email: p.email, name: p.name,
        orgRole: p.orgRole === 'member' ? undefined : p.orgRole,
        projects: Object.entries(p.projectRoles).map(([id, role]) => ({
          project: projects.find((x) => x.id === id)?.name ?? id, role,
        })),
        lastSeen: p.lastActive,
      })), [live, answer.data, org])

  const q = query.trim().toLowerCase()
  const shown = q
    ? all.filter((p) => p.email.toLowerCase().includes(q) || (p.name ?? '').toLowerCase().includes(q))
    : all

  return (
    <>
      <PageHeader eyebrow={org.name} title="People"
        description={`Everybody who can reach a project in ${org.name}, and as what. Add people, or change a role, in that project's settings.`} />

      {live && answer.isPending && <p className="text-small text-ink-muted">Reading…</p>}
      {live && answer.error && (
        <p className="text-small text-bad" data-testid="org-people-error">
          {answer.error instanceof Error ? answer.error.message : 'Could not read the people.'}
        </p>
      )}

      {all.length > 0 && (
        <TextInput className="mb-4 max-w-sm" placeholder="Search by name or email"
          aria-label="Search people" value={query} data-testid="org-people-search"
          onChange={(e) => setQuery(e.currentTarget.value)} />
      )}

      {!(live && answer.isPending) && !answer.error && shown.length === 0 ? (
        <EmptyState title={q ? 'Nobody matches' : 'Nobody here yet'}
          description={q ? 'Try part of a name or an address.' : `Nobody can reach a project in ${org.name}.`} />
      ) : (
        <ul data-testid="org-people" className="overflow-hidden rounded-lg border border-line bg-surface">
          {shown.map((p) => (
            <li key={p.id} data-testid="org-person"
              className="flex flex-wrap items-center gap-x-4 gap-y-2 border-b border-line px-4 py-3 last:border-b-0">
              <span className="grid min-w-[200px] flex-1">
                <span className="truncate font-medium text-ink">
                  {p.name || p.email}
                  {p.orgRole && <span className="ml-2 text-caption text-accent">{ORG_ROLE[p.orgRole] ?? p.orgRole}</span>}
                  {p.guest && <span className="ml-2 text-caption text-ink-muted" title="Their account lives in another organization">Guest</span>}
                  {p.disabled && <span className="ml-2 text-caption text-bad">Turned off</span>}
                </span>
                {p.name && <span className="truncate text-small text-ink-muted">{p.email}</span>}
              </span>
              <span className="flex flex-wrap gap-1.5" data-testid="org-person-projects">
                {p.projects.length === 0 && p.orgRole
                  ? <span className="text-small text-ink-muted">Every project, as administrator</span>
                  : p.projects.map((g) => (
                      <span key={g.project} className="rounded-sm bg-sunken px-1.5 py-0.5 text-caption text-ink-secondary">
                        {g.project} · {ROLE[g.role] ?? g.role}
                      </span>
                    ))}
              </span>
              <span className="w-32 text-right text-small text-ink-muted">
                {p.lastSeen ? relativeTime(p.lastSeen) : 'Never signed in'}
              </span>
            </li>
          ))}
        </ul>
      )}
    </>
  )
}
