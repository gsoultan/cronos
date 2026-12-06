import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { useNavigate, useSearch } from '@tanstack/react-router'
import { Button } from '@mantine/core'
import { PageHeader } from '../components/PageHeader'
import { ProjectForm } from '../forms/ProjectForm'
import { EmptyState } from '../components/EmptyState'
import { roleLabel } from '../components/ProjectSwitcher'
import { connected, enterableProjects, enterProject } from '../lib/api'
import { useWorkspace } from '../lib/WorkspaceContext'
import { effectiveRole, organizations, projects } from '../lib/workspace'
import type { Organization, OrgRole, Project, ProjectRole } from '../lib/workspace'
import { used } from '../lib/switching'

/**
 * One organisation's projects, and the way into one of them.
 *
 * Where the organisation switcher lands. Switching organisation means a new
 * session, and a session names a project, so somebody has to choose one — and
 * it is them, here, rather than the portal choosing "the last one" for them
 * (docs/tenancy.md: the active context is never inferred).
 *
 * The organisation is in the URL and the list is the server's answer for it:
 * the projects this account could enter there, which for an organisation it
 * holds nothing in is none, the same as one that does not exist.
 */
export function OrgProjectsPage() {
  const { org: here, project: current, setContext } = useWorkspace()
  const search = useSearch({ strict: false }) as { org?: string }
  const orgId = search.org || here.id
  const live = connected()
  const navigate = useNavigate()
  const [failed, setFailed] = useState<string | null>(null)
  const [busy, setBusy] = useState<string | null>(null)
  const [creating, setCreating] = useState(false)

  const answer = useQuery({
    queryKey: ['enterable-projects', orgId],
    queryFn: () => enterableProjects(orgId),
    enabled: live,
  })

  const org: Organization = live
    ? { id: orgId, slug: orgId, name: orgId, role: toOrgRole(orgId === here.id ? here.role : answer.data?.orgRole) }
    : organizations.find((o) => o.id === orgId) ?? here
  const list: Project[] = live
    ? (answer.data?.projects ?? []).map((p) => ({
        id: p.project, slug: p.project, name: p.project, orgId,
        role: (p.role || null) as ProjectRole, reportCount: 0,
      }))
    : projects.filter((p) => p.orgId === org.id && effectiveRole(org, p) !== null)

  async function open(p: Project) {
    setFailed(null)
    if (live) {
      try {
        setBusy(p.id)
        await enterProject(p.id, org.id === here.id ? undefined : org.id)
      } catch (err) {
        setFailed(err instanceof Error ? err.message : 'Could not open that project.')
        return
      } finally {
        setBusy(null)
      }
    } else {
      setContext(org, p)
    }
    used('org', org.id)
    used('project', `${org.id}/${p.id}`)
    void navigate({ to: '/' })
  }

  /* Creating a project is the sample directory's form. The server has no
     route that makes one (a project starts when `cronos-user -project` adds
     somebody to it), so a connected portal does not offer a button whose
     submit would do nothing. */
  const canCreate = !live && (org.role === 'owner' || org.role === 'admin')
  if (creating) {
    const close = () => setCreating(false)
    return (
      <>
        <PageHeader eyebrow={org.name} title="New project" />
        <ProjectForm onDone={close} onCancel={close} />
      </>
    )
  }

  return (
    <>
      <PageHeader eyebrow={org.name} title="Projects"
        description={org.id === here.id
          ? `Every project in ${org.name} you can open.`
          : `Choose a project to open in ${org.name}.`}
        actions={canCreate
          ? <Button data-testid="new-project" onClick={() => setCreating(true)}>New project</Button>
          : undefined} />

      {failed && <p className="mb-4 text-small text-bad" data-testid="org-projects-error">{failed}</p>}
      {live && answer.isPending && <p className="text-small text-ink-muted">Reading…</p>}
      {live && answer.error && (
        <p className="text-small text-bad">
          {answer.error instanceof Error ? answer.error.message : 'Could not read the projects.'}
        </p>
      )}

      {list.length === 0 && !(live && answer.isPending) ? (
        <EmptyState title="No projects to open"
          description={`You have not been added to any project in ${org.name}. An organization admin can add you.`} />
      ) : (
        <ul data-testid="org-projects" className="overflow-hidden rounded-lg border border-line bg-surface">
          {list.map((p) => {
            const isHere = org.id === here.id && p.id === current.id
            return (
              <li key={p.id} className="border-b border-line last:border-b-0">
                <button type="button" data-testid="org-project" disabled={busy !== null}
                  onClick={() => void open(p)}
                  className="flex w-full cursor-pointer items-center gap-4 px-4 py-3.5 text-left
                             hover:bg-hover disabled:cursor-wait">
                  <span className="min-w-0 flex-1 truncate font-semibold text-ink">{p.name}</span>
                  <span className="text-small text-ink-muted">{roleLabel(org, p)}</span>
                  <span className="w-28 text-right text-small text-accent">
                    {busy === p.id ? 'Opening…' : isHere ? 'You are here' : 'Open'}
                  </span>
                </button>
              </li>
            )
          })}
        </ul>
      )}
    </>
  )
}

function toOrgRole(role: string | undefined): OrgRole {
  return role === 'owner' || role === 'admin' ? role : 'member'
}
