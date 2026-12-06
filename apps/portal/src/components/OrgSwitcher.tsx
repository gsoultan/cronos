import { lazy, Suspense } from 'react'
import { useQuery } from '@tanstack/react-query'
import { connected, myOrganizations } from '../lib/api'
import { effectiveRole, organizations, projects, type Organization } from '../lib/workspace'
import { initialsOf } from '../lib/navigation'
import { useMenu } from '../lib/useMenu'

const OrgMenu = lazy(() => import('./OrgMenu').then((m) => ({ default: m.OrgMenu })))

/** One organisation as the menu draws it. */
export interface OrgEntry {
  id: string
  name: string
  role: string
  projects: number
}

/**
 * The sample directory's organisations, as the server would answer them: each
 * with the projects this person can open in it.
 */
function sampleOrgs(): OrgEntry[] {
  return organizations.map((o) => ({
    id: o.id, name: o.name, role: o.role,
    projects: projects.filter((p) => p.orgId === o.id && effectiveRole(o, p) !== null).length,
  }))
}

export const ORG_ROLE: Record<string, string> = { owner: 'Owner', admin: 'Admin', member: 'Member' }

export const BADGE = `grid size-6 shrink-0 place-items-center overflow-hidden rounded-sm
  bg-ink text-[10px] font-bold text-surface`

/**
 * Which organisation this is, top right, and every other one this account
 * belongs to.
 *
 * Picking another one does not pick a project in it. It opens that
 * organisation's project list and the person chooses — the active context is
 * never inferred (docs/tenancy.md), and a portal that dropped somebody into
 * "the last project" of a tenant is how a report gets edited in the wrong one.
 *
 * With one organisation there is nothing to switch, so it is a label and not a
 * menu. The list is read once a session rather than on every page: the query
 * cache is emptied when the session changes, which is also when the answer
 * does.
 */
export function OrgSwitcher({ org, mark }: { org: Organization; mark?: string }) {
  const live = connected()
  const menu = useMenu()

  const mine = useQuery({
    queryKey: ['my-orgs'],
    queryFn: myOrganizations,
    enabled: live,
    staleTime: Number.POSITIVE_INFINITY,
  })

  const listed: OrgEntry[] = live
    ? (mine.data?.orgs ?? []).map((o) => ({
        id: o.org, name: o.org, role: o.role, projects: o.projects,
      }))
    : sampleOrgs()
  const role = ORG_ROLE[org.role] ?? org.role

  const badge = (
    <span className={BADGE} aria-hidden>
      {mark ? <img src={mark} alt="" className="size-5 object-contain" /> : initialsOf(org.name)}
    </span>
  )

  /* One organisation: a label. Drawn as one while the list is in flight too,
     so nothing appears and then turns into something else. */
  if (listed.length <= 1) {
    return (
      <span data-testid="org-trigger" title={`${org.name} · ${role}`}
        className="flex h-9 min-w-0 items-center gap-2 px-1.5">
        {badge}
        <span className="truncate text-small font-semibold text-ink max-md:hidden">{org.name}</span>
      </span>
    )
  }

  return (
    <div className="relative" ref={menu.root}>
      <button type="button" ref={menu.trigger} data-testid="org-trigger"
        onClick={() => menu.setOpen((o) => !o)} aria-haspopup="menu" aria-expanded={menu.open}
        aria-label={`Organization: ${org.name}, ${role}. Switch organization`}
        className={`flex h-9 min-w-0 cursor-pointer items-center gap-2 rounded-md border bg-surface
                    px-1.5 text-left transition-colors duration-150 ease-out-quick hover:border-accent
                    ${menu.open ? 'border-accent' : 'border-line'}`}>
        {badge}
        <span className="grid min-w-0 leading-tight max-md:hidden">
          <span className="truncate text-small font-semibold text-ink">{org.name}</span>
          <span className="text-micro text-ink-muted">{role}</span>
        </span>
        <span className="text-ink-muted" aria-hidden>⌄</span>
      </button>
      {menu.open && (
        <Suspense fallback={null}>
          <OrgMenu current={org.id} listed={listed} onKeyDown={menu.onListKeyDown}
            onDone={menu.close} />
        </Suspense>
      )}
    </div>
  )
}
