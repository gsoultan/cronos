import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { PageHeader } from '../../components/PageHeader'
import { LiveUpdates } from '../../components/LiveUpdates'
import { connected } from '../../lib/api'
import { platformSelf } from '../../lib/platformSelf'

/**
 * Which cronos this deployment runs, whether a newer one is out, and what
 * installs by itself.
 *
 * Asked the same way as Workers, so somebody who is not a platform
 * administrator reads one sentence rather than a card that fails.
 */
export function UpdatesPage() {
  const me = useQuery({ queryKey: ['platform-self'], queryFn: platformSelf, enabled: connected() })
  const [refused, setRefused] = useState('')
  return (
    <div data-testid="updates-page">
      <PageHeader title="Updates"
        description="The release every server runs, the newest one out, and what installs by itself." />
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
      {refused && (
        <p role="alert" data-testid="platform-error"
          className="mb-4 rounded-lg border border-line bg-serious/10 px-4 py-2 text-small text-ink">
          {refused}
        </p>
      )}
      {me.data && <LiveUpdates onRefused={setRefused} />}
    </div>
  )
}
