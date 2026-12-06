import { PageHeader } from '../components/PageHeader'
import { OrganizationPanel } from '../components/settings/OrganizationPanel'
import { useWorkspace } from '../lib/WorkspaceContext'

/**
 * The organisation's own settings: its name and its logo.
 *
 * Apart from the project's settings, because they are a different scope. A
 * logo set here appears on every project's documents; a secret set on the
 * project's page reaches that project and nothing else, and a page that held
 * both side by side made the second look like the first.
 *
 * Reached from the organisation's section of the menu, which only its owners
 * and admins are shown; a member who follows a link here reads it and cannot
 * change it, as before.
 */
export function OrgSettingsPage() {
  const { org } = useWorkspace()
  const canAdmin = org.role === 'owner' || org.role === 'admin'
  return (
    <>
      <PageHeader eyebrow={org.name} title="Organization settings"
        description="What this organization is called and how its documents look, across every project." />
      {/* Keyed by organisation: the panel holds draft edits to the name and
          API name, and a draft belongs to the organisation it was typed into.
          Without this the fields keep the previous org's values after a switch. */}
      <OrganizationPanel key={org.id} canAdmin={canAdmin} />
    </>
  )
}
