import { lazy, Suspense } from 'react'
import { useRouterState } from '@tanstack/react-router'
import { effectiveRole } from '../lib/workspace'
import type { Organization, Project } from '../lib/workspace'
import { initialsOf, isGlobal } from '../lib/navigation'
import { useMenu } from '../lib/useMenu'

const ProjectMenu = lazy(() => import('./ProjectMenu').then((m) => ({ default: m.ProjectMenu })))

interface Props {
  org: Organization
  project: Project
  onChange: (org: Organization, project: Project) => void
}

const ROLE: Record<string, string> = { admin: 'Admin', editor: 'Editor', viewer: 'Viewer' }

/** What somebody is in a project, as a short label. */
export function roleLabel(org: Organization, p: Project): string {
  const role = effectiveRole(org, p)
  if (!role) return 'No access'
  return p.role === null ? `${ROLE[role]}, via organization` : ROLE[role]!
}

/**
 * The project this session is in, beside its organisation in the header, and
 * the other projects of that organisation this person can open.
 *
 * Only projects they can actually enter. A project they have no grant on is
 * not shown greyed out — it is not shown, because listing it leaks that it
 * exists and offers a click that can only fail. It stays a menu with one
 * project too, because it is also the way to the organisation's project list.
 *
 * Connected, the list is the server's and is read when the menu opens; this
 * sits in the app shell, so an unconditional query would be a request on every
 * page load for a control most people never touch.
 */
export function ProjectSwitcher({ org, project, onChange }: Props) {
  const menu = useMenu()
  /* In the platform console the header says Global: the page is about every
     organization, not the project the session happens to be in. */
  const global = useRouterState({ select: (s) => isGlobal(s.location.pathname) })
  const name = global ? 'Global' : project.name
  const role = global ? 'Platform' : roleLabel(org, project)

  const face = (
    <>
      {/* No badge on a phone: the organisation's is beside it, and the
          project's name is what the width is for. */}
      <span className="grid size-6 shrink-0 place-items-center rounded-sm bg-accent-wash
                       text-[10px] font-bold text-accent max-md:hidden" aria-hidden>
        {initialsOf(name)}
      </span>
      <span className="grid min-w-0 leading-tight">
        <span className="truncate text-small font-semibold text-ink">{name}</span>
        <span className="text-micro text-ink-muted max-md:hidden">{role}</span>
      </span>
    </>
  )

  return (
    <div className="relative" ref={menu.root}>
      <button type="button" ref={menu.trigger} data-testid="workspace-trigger"
        onClick={() => menu.setOpen((o) => !o)} aria-haspopup="menu" aria-expanded={menu.open}
        aria-label={`${global ? 'Global' : `Project: ${name}`}, ${role}. Switch`}
        className={`flex h-9 min-w-0 max-w-56 cursor-pointer items-center gap-2 rounded-md border
                    bg-surface px-1.5 text-left transition-colors duration-150 ease-out-quick
                    hover:border-accent ${menu.open ? 'border-accent' : 'border-line'}`}>
        {face}
        <span className="text-ink-muted" aria-hidden>⌄</span>
      </button>

      {menu.open && (
        <Suspense fallback={null}>
          <ProjectMenu org={org} project={project} onChange={onChange}
            onKeyDown={menu.onListKeyDown} onDone={menu.close} />
        </Suspense>
      )}
    </div>
  )
}
