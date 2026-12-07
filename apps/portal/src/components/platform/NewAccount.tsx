import { useState } from 'react'
import { Button, PasswordInput, Select, TextInput } from '@mantine/core'
import { Panel } from '../Panel'
import { Field } from '../form/Field'
import { addAnywhere } from '../../lib/platform'
import { problem, ROLES } from './shared'

/**
 * An account in any organization and project, with a password chosen here.
 *
 * The one way to start an organization: there is nobody in it yet to invite
 * anybody, so its first account is made here and the password handed over,
 * the same trade the command line makes for the very first account. The same
 * form adds a person to an organization that already exists.
 */
export function NewAccount({ title, subtitle, save, org: startOrg = '', onDone, onCancel, onError }: {
  title: string
  subtitle: string
  save: string
  org?: string
  onDone: () => void
  onCancel: () => void
  onError: (m: string) => void
}) {
  const [email, setEmail] = useState('')
  const [name, setName] = useState('')
  const [org, setOrg] = useState(startOrg)
  const [project, setProject] = useState('')
  const [role, setRole] = useState('admin')
  const [password, setPassword] = useState('')
  const [busy, setBusy] = useState(false)

  const ready = email.includes('@') && org.trim() !== '' && project.trim() !== ''
    && password.trim().length >= 12

  return (
    <div className="mb-8" data-testid="platform-onboard">
      <Panel title={title} subtitle={subtitle}>
        <div className="grid gap-4 md:grid-cols-2">
          <Field label="Organization">
            <TextInput value={org} data-testid="onboard-org" placeholder="globex"
              onChange={(e) => setOrg(e.currentTarget.value)} />
          </Field>
          <Field label="Project">
            <TextInput value={project} data-testid="onboard-project" placeholder="operations"
              onChange={(e) => setProject(e.currentTarget.value)} />
          </Field>
          <Field label="Name" required={false}>
            <TextInput value={name} placeholder="Ana Silva" onChange={(e) => setName(e.currentTarget.value)} />
          </Field>
          <Field label="Email">
            <TextInput type="email" value={email} data-testid="onboard-email" placeholder="ana@globex.com"
              onChange={(e) => setEmail(e.currentTarget.value)} />
          </Field>
          <Field label="Role">
            <Select data={ROLES} value={role} allowDeselect={false}
              onChange={(v) => setRole(v ?? 'admin')} />
          </Field>
          <Field label="Password">
            <PasswordInput value={password} data-testid="onboard-password" placeholder="At least 12 characters"
              onChange={(e) => setPassword(e.currentTarget.value)} />
          </Field>
        </div>
        <div className="mt-4 flex flex-wrap items-center justify-end gap-2 border-t border-line pt-4">
          {/* Below the fields rather than above one, so the two columns line up. */}
          <p className="mr-auto text-small text-ink-muted">
            Send the password to them yourself. They can change it later.
          </p>
          <Button variant="default" onClick={onCancel}>Cancel</Button>
          <Button disabled={!ready} loading={busy} data-testid="onboard-save"
            onClick={() => {
              setBusy(true)
              onError('')
              addAnywhere({ email: email.trim(), name: name.trim(), org: org.trim(), project: project.trim(), role, password })
                .then(onDone)
                .catch((err: unknown) => onError(problem(err, 'Could not create the account.')))
                .finally(() => setBusy(false))
            }}>
            {save}
          </Button>
        </div>
      </Panel>
    </div>
  )
}
