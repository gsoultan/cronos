import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { platformSelf } from '../lib/platformSelf'
import { Link, useNavigate, useRouterState } from '@tanstack/react-router'
import { effectiveRole, projects } from '../lib/workspace'
import type { Organization, Project, ProjectRole } from '../lib/workspace'
import { connected, enterableProjects, enterProject } from '../lib/api'
import { byRecent, matching, searchable, used } from '../lib/switching'
import { isGlobal } from '../lib/navigation'
import { roleLabel } from './ProjectSwitcher'

interface Props {
  org: Organization
  project: Project
  onChange: (org: Organization, project: Project) => void
  onKeyDown: (e: React.KeyboardEvent<HTMLElement>) => void
  onDone: () => void
}

/**
 * The projects to offer, with the one this session is in among them.
 *
 * The server answers with a list and a `current` alongside it, and they are
 * not the same question: the list is memberships plus, for an organisation
 * administrator, every project in the organisation — so the account that set
 * the deployment up, which has an organisation role and no membership row
 * anywhere, gets an empty list and a `current` naming exactly where it is. A
 * switcher that drew the list alone told that person they belong to no
 * projects while they were looking at one.
 */
export function withCurrent(
  listed: { project: string; role: string }[],
  current: string | undefined,
  session: Project,
  orgId: string,
): Project[] {
  const out: Project[] = listed.map((p) => ({
    id: p.project, slug: p.project, name: p.project, orgId,
    // Empty means they arrive on their organisation role and hold no
    // membership, which effectiveRole reads as null and labels "via org".
    role: (p.role || null) as ProjectRole,
    reportCount: 0,
  }))

  const here = current || session.id
  if (out.some((p) => p.id === here)) return out
  return [{
    id: here, slug: here, name: here, orgId,
    role: session.role, reportCount: 0,
  }, ...out]
}

/**
 * The project switcher's open menu: the other projects of this organisation
 * this person can open, and the way to all of them.
 *
 * Loaded, and the list read from the server, when it is first opened: the
 * header is in the eager bundle and on every page, and most sessions never
 * open it.
 */
export function ProjectMenu({ org, project, onChange, onKeyDown, onDone }: Props) {
  const live = connected()
  const navigate = useNavigate()
  const path = useRouterState({ select: (s) => s.location.pathname })
  /* The platform console is about the server, not a project, so choosing a
     project there means leaving it for that project's reports — the current
     project included, which is how somebody goes back to where they were. */
  const leaving = isGlobal(path)
  const arrive = () => { if (leaving) void navigate({ to: '/' }) }
  const here = (p: Project) => !leaving && p.id === project.id
  const [query, setQuery] = useState('')
  const [failed, setFailed] = useState<string | null>(null)

  /* Global, for the people who administer the server: the platform console,
     offered here beside the projects because it is the other place to be. */
  const platform = useQuery({
    queryKey: ['platform-self'], queryFn: platformSelf,
    enabled: live, staleTime: Number.POSITIVE_INFINITY,
  })

  const enterable = useQuery({
    queryKey: ['enterable-projects'],
    queryFn: () => enterableProjects(),
    enabled: live,
  })

  const listed: Project[] = live
    ? withCurrent(enterable.data?.projects ?? [], enterable.data?.current, project, org.id)
    : projects.filter((p) => p.orgId === org.id && effectiveRole(org, p) !== null)
  const all = byRecent(listed, 'project', (p) => `${org.id}/${p.id}`)
  const shown = matching(all, query, (p) => p.name)

  async function choose(next: Project) {
    if (next.id === project.id) { arrive(); return onDone() }
    if (live) {
      try {
        setFailed(null)
        /* The token carries the project, so moving means a new one. The
           workspace re-reads itself from the session afterwards, and the
           query cache is emptied on the way. */
        await enterProject(next.id)
      } catch (err) {
        // Left open, with the server's sentence. A switcher that closes and
        // changes nothing is one somebody clicks four more times.
        setFailed(err instanceof Error ? err.message : 'Could not switch project.')
        return
      }
    } else {
      onChange(org, next)
    }
    used('project', `${org.id}/${next.id}`)
    setQuery('')
    arrive()
    onDone()
  }

  return (
    <div role="menu" aria-label={`Projects in ${org.name}`} data-testid="workspace-menu"
      onKeyDown={onKeyDown}
      className="absolute top-11 right-0 z-60 grid w-80 gap-0.5 max-md:fixed max-md:inset-x-3 max-md:top-14 max-md:w-auto
                 rounded-lg border border-line bg-surface p-2 shadow-pop">
      {platform.data && (
        <>
          <Link to="/platform/$" params={{ _splat: '' }} role="menuitem" data-testid="platform-link"
            onClick={onDone}
            className={`flex w-full items-center gap-2 rounded-md px-2 py-2 text-ink no-underline
                        hover:bg-hover ${leaving ? 'bg-accent-wash' : ''}`}>
            <span className={`min-w-0 flex-1 truncate text-small ${leaving ? 'font-semibold' : ''}`}>Global</span>
            <span className="shrink-0 text-caption text-ink-muted">Every organization</span>
            <span className="w-3 text-accent" aria-hidden>{leaving ? '✓' : ''}</span>
          </Link>
          <div className="mx-2 my-1 border-t border-line" />
        </>
      )}
      <p className="mx-2 mt-1 mb-1 text-micro font-semibold tracking-[0.06em] text-ink-muted uppercase">
        Projects in {org.name}
      </p>
      {searchable(all.length) && (
        <input autoFocus value={query} onChange={(e) => setQuery(e.currentTarget.value)}
          placeholder="Find a project" aria-label="Find a project"
          className="mx-1 mb-1 h-8 rounded-md border border-line bg-sunken px-2.5 text-small" />
      )}
      {shown.map((p) => (
        <button key={p.id} type="button" role="menuitem" data-testid="workspace-item"
          onClick={() => void choose(p)}
          className={`flex w-full cursor-pointer items-center gap-2 rounded-md px-2 py-2
                      text-left hover:bg-hover ${here(p) ? 'bg-accent-wash' : ''}`}>
          <span className={`min-w-0 flex-1 truncate text-small text-ink ${
            here(p) ? 'font-semibold' : ''}`}>{p.name}</span>
          <span className="shrink-0 text-caption text-ink-muted">{roleLabel(org, p)}</span>
          <span className="w-3 text-accent" aria-hidden>{here(p) ? '✓' : ''}</span>
        </button>
      ))}
      {live && enterable.isPending && (
        <p className="m-2 text-small text-ink-muted">Reading…</p>
      )}
      {/* The server's own sentence. "You are in no projects" and "we could
          not ask" are opposite states and both render as an empty list. */}
      {live && enterable.error && (
        <p className="m-2 text-small text-bad" data-testid="workspace-error">
          {enterable.error instanceof Error
            ? enterable.error.message
            : 'Could not read which projects you may open.'}
        </p>
      )}
      {failed && (
        <p className="m-2 text-small text-bad" data-testid="workspace-switch-error">{failed}</p>
      )}
      {query && shown.length === 0 && (
        <p className="m-2 text-small text-ink-muted">Nothing matches “{query}”.</p>
      )}
      <Link to="/org/projects" search={{ org: org.id }} onClick={onDone}
        className="mt-1 rounded-md border-t border-line px-2 pt-2 pb-1.5 text-small text-ink
                   no-underline hover:bg-hover">
        All projects in {org.name}
      </Link>
    </div>
  )
}
