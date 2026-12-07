/**
 * What the menu offers, and the badges the header draws, kept apart from React
 * so they can be asserted without a browser — and apart from the switchers'
 * list logic, which only loads when a menu opens.
 */

/** The menu's sections, by what the person may do where they are. */
export type Access = 'viewer' | 'editor' | 'admin'

export interface NavEntry {
  to: string
  label: string
  icon: 'reports' | 'data' | 'schedules' | 'settings' | 'projects' | 'user' | 'performance'
    | 'shield' | 'server' | 'activity'
  /** Other paths the entry owns, so it stays lit there. */
  also?: string[]
  /** Lit on its own path only, not on the paths below it. */
  exact?: boolean
}

/**
 * The project's entries a person is offered.
 *
 * An entry they cannot use is not shown greyed out; it is not shown. A viewer
 * runs and reads the reports they were granted, so a Data page of sources they
 * cannot change and a Schedules page they cannot edit would each be a click
 * that ends in a refusal. The server decides every request regardless — this
 * is what to offer, not what to allow.
 *
 * Project settings holds the project's people, sign-in policy and delivery
 * channels; the organisation's own settings are in its section, so the two are
 * not one page that made a project secret look like it reached every project.
 */
export function projectNav(access: Access | null, orgRole = ''): NavEntry[] {
  const reports: NavEntry = { to: '/', label: 'Reports', icon: 'reports', also: ['/reports'] }
  if (access === null || access === 'viewer') return [reports]
  const out: NavEntry[] = [
    reports,
    { to: '/data', label: 'Data', icon: 'data' },
    { to: '/schedules', label: 'Schedules', icon: 'schedules', also: ['/activity'] },
  ]
  // A project's administrator reads its performance; an organisation's reads
  // every project's, from the organisation's group, so it is not offered twice.
  if (access === 'admin' && !administersOrg(orgRole)) {
    out.push({ to: '/org/performance', label: 'Performance', icon: 'performance' })
  }
  out.push({ to: '/settings', label: 'Project settings', icon: 'settings' })
  return out
}

/**
 * The organisation's entries, for its owners and admins and nobody else.
 *
 * A member has nothing in the organisation to administer, so the whole group
 * is absent rather than a heading over nothing.
 */
export function orgNav(orgRole: string): NavEntry[] {
  if (!administersOrg(orgRole)) return []
  return [
    { to: '/org/projects', label: 'Projects', icon: 'projects' },
    { to: '/org/performance', label: 'Performance', icon: 'performance' },
    { to: '/org/people', label: 'People', icon: 'user' },
    { to: '/org/settings', label: 'Settings', icon: 'settings' },
  ]
}

/**
 * The platform console's entries: the server as a whole, not one organization.
 *
 * Shown in place of the project's and organization's groups while somebody is
 * in the console, so the sidebar names one scope at a time, the same way it
 * does everywhere else.
 */
export function platformNav(): NavEntry[] {
  return [
    { to: '/platform', label: 'Organizations', icon: 'projects', exact: true },
    { to: '/platform/people', label: 'People', icon: 'user' },
    { to: '/platform/administrators', label: 'Administrators', icon: 'shield' },
    { to: '/platform/workers', label: 'Workers', icon: 'server' },
    { to: '/platform/updates', label: 'Updates', icon: 'activity' },
  ]
}

function administersOrg(orgRole: string): boolean {
  return orgRole === 'owner' || orgRole === 'admin'
}

/** Whether `path` is in the platform console, which the header calls Global. */
export const isGlobal = (path: string) => /^\/platform(\/|$)/.test(path)

/** Whether `path` is inside an entry, so the entry is lit. */
export function lit(entry: NavEntry, path: string): boolean {
  const bare = path.replace(/(.)\/+$/, '$1')
  const own = entry.to === '/' || entry.exact ? bare === entry.to
    : path === entry.to || path.startsWith(`${entry.to}/`)
  return own || (entry.also ?? []).some((p) => path === p || path.startsWith(`${p}/`))
}

/** Two letters for a badge: the initials of two words, or the first two. */
export function initialsOf(name: string): string {
  const words = name.trim().split(/[\s_-]+/).filter(Boolean)
  if (words.length >= 2) return (words[0]!.slice(0, 1) + words[1]!.slice(0, 1)).toUpperCase()
  return (words[0] ?? '?').slice(0, 2).toUpperCase()
}
