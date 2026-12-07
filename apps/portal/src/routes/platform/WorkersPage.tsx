import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { PageHeader } from '../../components/PageHeader'
import { LiveWorkers } from '../../components/LiveWorkers'
import { connected } from '../../lib/api'
import { platformSelf } from '../../lib/platformSelf'

/**
 * The deployment's workers: the processes that serve an organisation's
 * viewers from its own network.
 *
 * Asked the same way as the Organizations page, so somebody who is not a
 * platform administrator reads one sentence rather than a card that fails.
 */
export function WorkersPage() {
  const me = useQuery({ queryKey: ['platform-self'], queryFn: platformSelf, enabled: connected() })
  const [refused, setRefused] = useState('')
  return (
    <div data-testid="workers-page">
      <PageHeader title="Workers"
        description="Processes that serve an organization's reports from its own network." />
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
      {me.data && <LiveWorkers onRefused={setRefused} />}
    </div>
  )
}
