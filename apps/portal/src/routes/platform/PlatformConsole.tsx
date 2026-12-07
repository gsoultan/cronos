import { useQuery } from '@tanstack/react-query'
import { useRouterState } from '@tanstack/react-router'
import { PageHeader } from '../../components/PageHeader'
import { EmptyState } from '../../components/EmptyState'
import { Organizations } from '../../components/platform/Organizations'
import { People } from '../../components/platform/People'
import { Administrators } from '../../components/platform/Administrators'
import { Workers } from '../../components/platform/Workers'
import { Updates } from '../../components/platform/Updates'
import { connected } from '../../lib/api'
import { platformSelf } from '../../lib/platformSelf'

const PAGES = {
  '': Organizations,
  people: People,
  administrators: Administrators,
  workers: Workers,
  updates: Updates,
} as const

/**
 * The platform console: the server as a whole rather than one organization.
 *
 * Drawn in the same shell as every other page, with its own group in the
 * sidebar (components/NavRail) in place of the project's and organization's,
 * so it reads as another part of the same product rather than another site.
 * Nothing here opens an organization's reports or data (docs/tenancy.md).
 *
 * One route and one chunk, loaded only on /platform, so nobody else's first
 * screen carries any of it. The page is chosen from the path here rather than
 * by a route each, since every route costs the first screen a few hundred
 * bytes and these are visited by a handful of people.
 *
 * The server answers these routes only to a platform administrator, and 404
 * to anybody else; this says the same in a sentence rather than drawing pages
 * that would each fail.
 */
export function PlatformConsole() {
  const path = useRouterState({ select: (s) => s.location.pathname })
  const me = useQuery({ queryKey: ['platform-self'], queryFn: platformSelf, enabled: connected() })
  const slug = path.replace(/^\/platform\/?/, '').split('/')[0] ?? ''
  const Page = PAGES[slug as keyof typeof PAGES] ?? Organizations

  if (!connected()) {
    return <Refused title="Not connected" text="The platform console needs a running cronos server." />
  }
  if (me.isPending) {
    return <p className="text-small text-ink-muted">Loading…</p>
  }
  if (!me.data) {
    return <Refused title="For platform administrators"
      text="This area manages every organization on this server. Ask a platform administrator if you need access." />
  }
  return <Page me={me.data} />
}

function Refused({ title, text }: { title: string; text: string }) {
  return (
    <>
      <PageHeader title="Platform" />
      <div data-testid="platform-refused"><EmptyState title={title} description={text} /></div>
    </>
  )
}
