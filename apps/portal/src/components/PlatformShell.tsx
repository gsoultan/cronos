import { Link, useRouterState } from '@tanstack/react-router'
import { useWorkspace } from '../lib/WorkspaceContext'
import { PlatformPage } from '../routes/platform/PlatformPage'
import { WorkersPage } from '../routes/platform/WorkersPage'
import { UpdatesPage } from '../routes/platform/UpdatesPage'

const ENTRIES = [
  { splat: '', label: 'Organizations' },
  { splat: 'workers', label: 'Workers' },
  { splat: 'updates', label: 'Updates' },
] as const

/**
 * The platform console's frame: the deployment, not a tenant.
 *
 * Drawn apart from the tenant's shell on purpose. No organisation switcher, no
 * project menu, and a dark bar that says "Platform" — somebody administering
 * the deployment should never be able to mistake it for a page of the
 * organisation they happen to be signed into, and nothing here opens a
 * tenant's reports or data (docs/tenancy.md). The way back is one link, to the
 * project the session is in.
 *
 * One route and one chunk, loaded only on /platform, so the tenant's first
 * screen carries none of it. The page is chosen from the path here rather than
 * by a route each, since every route costs the first screen a few hundred
 * bytes and these are visited by a handful of people.
 */
export function PlatformShell() {
  const path = useRouterState({ select: (s) => s.location.pathname })
  const { org, project } = useWorkspace()
  return (
    <div className="min-h-full bg-canvas" data-testid="platform-shell">
      <a href="#main" className="skip-link z-100 bg-surface px-4 py-2">Skip to content</a>
      <header className="sticky top-0 z-50 flex h-14 items-center gap-4 bg-ink px-4 text-surface md:px-8">
        <span className="text-small font-semibold">Cronos</span>
        <span className="rounded-sm bg-accent px-1.5 py-0.5 text-micro font-semibold uppercase">Platform</span>
        <nav aria-label="Platform" className="flex min-w-0 gap-1 overflow-x-auto">
          {ENTRIES.map((e) => {
            const here = path.replace(/^\/platform\/?/, '').split('/')[0] === e.splat
            return (
              <Link key={e.splat} to="/platform/$" params={{ _splat: e.splat }} data-testid="platform-nav"
                aria-current={here ? 'page' : undefined}
                className={`shrink-0 rounded-md px-2.5 py-1.5 text-small no-underline ${
                  here ? 'bg-surface font-semibold text-ink'
                    : 'text-surface opacity-80 hover:opacity-100'}`}>
                {e.label}
              </Link>
            )
          })}
        </nav>
        <Link to="/" data-testid="platform-back"
          className="ml-auto shrink-0 truncate text-small text-surface no-underline opacity-80 hover:opacity-100">
          ← Back to {org.name} / {project.name}
        </Link>
      </header>
      <main id="main" className="mx-auto w-full min-w-0 max-w-[1600px] p-4 md:px-8 md:py-8">
        {path.startsWith('/platform/workers') ? <WorkersPage />
          : path.startsWith('/platform/updates') ? <UpdatesPage /> : <PlatformPage />}
      </main>
    </div>
  )
}
