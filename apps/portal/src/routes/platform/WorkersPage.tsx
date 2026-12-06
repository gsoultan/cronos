import { PageHeader } from '../../components/PageHeader'

/**
 * The deployment's workers: the processes that serve an organisation's
 * viewers from its own network.
 *
 * A slot for the workers screens, which land separately; the route and the
 * console's entry exist now so that they have somewhere agreed to go.
 */
export function WorkersPage() {
  return (
    <>
      <PageHeader title="Workers"
        description="Processes that serve an organization's reports from its own network." />
      <p className="text-small text-ink-secondary" data-testid="workers-slot">
        Workers will be listed here.
      </p>
    </>
  )
}
