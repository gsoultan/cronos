import { useState } from 'react'
import { useNavigate } from '@tanstack/react-router'
import { byRecent, matching, searchable } from '../lib/switching'
import { initialsOf } from '../lib/navigation'
import { BADGE, ORG_ROLE, type OrgEntry } from './OrgSwitcher'

interface Props {
  current: string
  listed: OrgEntry[]
  onKeyDown: (e: React.KeyboardEvent<HTMLElement>) => void
  onDone: () => void
}

/**
 * The organisation switcher's open menu. Loaded when it is first opened: the
 * header is in the eager bundle, and a list most sessions never open has no
 * business in it.
 */
export function OrgMenu({ current, listed, onKeyDown, onDone }: Props) {
  const navigate = useNavigate()
  const [query, setQuery] = useState('')
  const all = byRecent(listed, 'org', (o) => o.id)
  const shown = matching(all, query, (o) => o.name)

  function pick(next: OrgEntry) {
    onDone()
    if (next.id !== current) void navigate({ to: '/org/projects', search: { org: next.id } })
  }

  return (
    <div role="menu" aria-label="Your organizations" data-testid="org-menu" onKeyDown={onKeyDown}
      className="absolute top-11 right-0 z-60 grid w-80 gap-0.5 max-md:fixed max-md:inset-x-3 max-md:top-14 max-md:w-auto
                 rounded-lg border border-line bg-surface p-2 shadow-pop">
      <p className="mx-2 mt-1 mb-1 text-micro font-semibold tracking-[0.06em] text-ink-muted uppercase">
        Your organizations
      </p>
      {searchable(all.length) && (
        <input autoFocus value={query} onChange={(e) => setQuery(e.currentTarget.value)}
          placeholder="Find an organization" aria-label="Find an organization"
          className="mx-1 mb-1 h-8 rounded-md border border-line bg-sunken px-2.5 text-small" />
      )}
      {shown.map((o) => (
        <button key={o.id} type="button" role="menuitem" data-testid="org-item"
          onClick={() => pick(o)}
          className={`flex w-full cursor-pointer items-center gap-2.5 rounded-md px-2 py-1.5
                      text-left hover:bg-hover ${o.id === current ? 'bg-accent-wash' : ''}`}>
          <span className={BADGE} aria-hidden>{initialsOf(o.name)}</span>
          <span className="grid min-w-0 flex-1 leading-tight">
            <span className="truncate text-small font-semibold text-ink">{o.name}</span>
            <span className="text-caption text-ink-muted">
              {ORG_ROLE[o.role] ?? o.role} · {o.projects} {o.projects === 1 ? 'project' : 'projects'}
            </span>
          </span>
          {o.id === current && <span className="text-accent" aria-hidden>✓</span>}
        </button>
      ))}
      {shown.length === 0 && (
        <p className="m-2 text-small text-ink-muted">Nothing matches “{query}”.</p>
      )}
      <p className="mx-2 mt-1 border-t border-line pt-2 text-caption leading-snug text-ink-muted">
        Picking another organization opens its project list, where you choose the project.
      </p>
    </div>
  )
}
