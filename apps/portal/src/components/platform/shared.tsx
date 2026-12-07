import { ApiError } from '../../lib/api'
import { initialsOf } from '../../lib/navigation'

/** The roles an account can hold in a project. */
export const ROLES = [
  { value: 'admin', label: 'Admin' },
  { value: 'editor', label: 'Editor' },
  { value: 'viewer', label: 'Viewer' },
]

export const ROLE_LABEL: Record<string, string> = { admin: 'Admin', editor: 'Editor', viewer: 'Viewer' }

/** The server's own words where it gave some, and ours where it did not. */
export function problem(err: unknown, fallback: string): string {
  return err instanceof ApiError ? err.message : fallback
}

/** One list on a page: rows edge to edge on a card, as Organization › People draws them. */
export const LIST = 'overflow-hidden rounded-lg border border-line bg-surface shadow-card'
export const ROW = 'flex flex-wrap items-center gap-x-4 gap-y-2 border-b border-line px-4 py-3 last:border-b-0'

/** What went wrong, above the page it went wrong on. */
export function Alert({ message }: { message: string }) {
  if (!message) return null
  return (
    <p role="alert" data-testid="platform-error"
      className="mb-6 rounded-lg border border-line bg-serious/10 px-4 py-2 text-small text-ink">
      {message}
    </p>
  )
}

/** A person's two letters, the same badge the header draws for whoever is signed in. */
export function Avatar({ name }: { name: string }) {
  return (
    <span aria-hidden
      className="grid size-9 shrink-0 place-items-center rounded-full border border-line bg-sunken
                 text-small font-semibold text-ink-secondary">
      {initialsOf(name)}
    </span>
  )
}

/** Organization / project, read as one place. */
export function Place({ org, project }: { org: string; project: string }) {
  return (
    <span className="rounded-sm bg-sunken px-1.5 py-0.5 text-caption text-ink-secondary">
      {org}<span className="text-ink-muted"> / </span>{project}
    </span>
  )
}
