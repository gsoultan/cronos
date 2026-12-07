import { Link, useRouterState } from '@tanstack/react-router'
import { Icon } from './Icon'
import { useWorkspace } from '../lib/WorkspaceContext'
import { effectiveRole } from '../lib/workspace'
import { lit, orgNav, platformNav, projectNav, type NavEntry } from '../lib/navigation'

/**
 * The menu: the project's pages, then the organisation's.
 *
 * Two groups, each headed by the name of what it belongs to, because the two
 * are different scopes and the difference matters — a project's Data is that
 * project's sources, and nothing on it reaches the next project. Which project
 * and which organisation are chosen in the header; this lists what is in them.
 *
 * Each group holds only what this person can use there. An entry they cannot
 * use is absent rather than greyed: it would be a click that ends in a
 * refusal. A member of an organisation has nothing in it to administer, so the
 * organisation's group is not drawn for them at all.
 *
 * None of them Dashboards: there is no Dashboard artifact. A dashboard is a
 * report whose only output is interactive — see docs/report-format.md.
 *
 * `collapsed` narrows the rail at md and up only. Below that the rail is a
 * drawer, and a drawer that opens to unlabelled icons is a worse memory test
 * than the one collapsing was meant to avoid — so the collapse styling is all
 * `md:`-prefixed and the labels survive on a phone either way.
 */
export function NavRail({ collapsed }: { collapsed: boolean }) {
  const { org, project } = useWorkspace()
  const path = useRouterState({ select: (s) => s.location.pathname })
  // The platform console is the server, not this organization: one group of
  // its own, and a way back to the project the session is in.
  const console = path === '/platform' || path.startsWith('/platform/')
  // A worker's address is for reading reports: it says so as it serves the
  // page (workerd/portal.go), and refuses everything else anyway.
  const viewing = (globalThis as { __CRONOS__?: { viewer?: boolean } }).__CRONOS__?.viewer
  const groups: { label: string; aria: string; items: NavEntry[] }[] = console ? [
    { label: 'Platform', aria: 'Platform', items: platformNav() },
  ] : [
    { label: project.name, aria: 'Project',
      items: projectNav(viewing ? 'viewer' : effectiveRole(org, project), org.role) },
    { label: org.name, aria: 'Organization', items: orgNav(viewing ? '' : org.role) },
  ].filter((g) => g.items.length > 0)

  return (
    <div className="grid min-w-0 gap-5">
      {groups.map((g) => (
        <nav key={g.aria} aria-label={g.aria} data-testid={`nav-${g.aria.toLowerCase()}`}
          className="min-w-0">
          <p className={`mb-1 truncate px-3 text-micro font-semibold tracking-[0.06em]
                         text-ink-muted uppercase ${collapsed ? 'md:hidden' : ''}`}>
            {g.label}
          </p>
          <ul className="grid gap-1">
            {g.items.map((item) => <Entry key={item.to} item={item} collapsed={collapsed} />)}
          </ul>
        </nav>
      ))}
      {console && (
        <ul className="grid gap-1 border-t border-line pt-4">
          <Entry collapsed={collapsed} testid="platform-back"
            item={{ to: '/', label: `Back to ${project.name}`, icon: 'back', exact: true }} />
        </ul>
      )}
    </div>
  )
}

function Entry({ item, collapsed, testid }: { item: NavEntry; collapsed: boolean; testid?: string }) {
  const path = useRouterState({ select: (s) => s.location.pathname })
  const active = lit(item, path)
  return (
    <li>
      {/* Native `title`, not a Mantine Tooltip: this is the app shell, so
          anything imported here lands in the eager bundle — the library
          tooltip alone costs ~30 KB there, and a nav rail hint is precisely
          what the attribute is for. */}
      <Link to={item.to} aria-current={active ? 'page' : undefined} data-testid={testid}
        title={collapsed ? item.label : undefined}
        className={`flex shrink-0 items-center gap-3 rounded-md px-3 py-2 no-underline
          transition-colors duration-150 ease-out-quick hover:bg-hover
          ${collapsed ? 'md:size-10 md:justify-center md:p-0' : ''}
          ${active ? 'bg-accent-wash text-ink' : 'text-ink'}`}>
        <Icon name={item.icon} className={`size-[18px] shrink-0 ${
          active ? 'text-accent' : 'text-ink-muted'}`} />
        <span className={`min-w-0 text-body font-medium ${collapsed ? 'md:hidden' : ''}`}>
          {item.label}
        </span>
      </Link>
    </li>
  )
}
