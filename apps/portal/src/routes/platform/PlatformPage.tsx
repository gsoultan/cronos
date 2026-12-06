import { useQuery } from '@tanstack/react-query'
import { PageHeader } from '../../components/PageHeader'
import { LivePlatform } from '../../components/LivePlatform'
import { connected } from '../../lib/api'
import { platformSelf } from '../../lib/platformSelf'

/**
 * The deployment: its organisations, everybody in it, and who administers it.
 *
 * The server answers these routes only to a platform administrator, and 404
 * to anybody else; this page says the same thing in a sentence rather than
 * drawing cards that would each fail.
 */
export function PlatformPage() {
  const me = useQuery({ queryKey: ['platform-self'], queryFn: platformSelf, enabled: connected() })
  return (
    <>
      <PageHeader title="Deployment"
        description="Organizations, people and platform administrators across this server. No organization's reports or data are shown here." />
      {!connected() && (
        <p className="text-small text-ink-secondary">
          The platform console needs a running cronos server.
        </p>
      )}
      {connected() && me.isPending && <p className="text-small text-ink-muted">Reading…</p>}
      {connected() && !me.isPending && !me.data && (
        <p className="text-small text-ink-secondary" data-testid="platform-refused">
          This is for platform administrators.
        </p>
      )}
      {me.data && <LivePlatform me={me.data} />}
    </>
  )
}
