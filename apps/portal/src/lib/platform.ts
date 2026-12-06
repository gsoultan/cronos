import { call, type Person } from './api'

/*
 * Kept out of api.ts because only the settings page's platform section calls
 * these: api.ts is in the first load, and this is a screen a handful of
 * people ever open.
 */

/* -- Administering the deployment ------------------------------------------
 *
 * Every call below reaches across tenants and needs the platform permission.
 * A caller without it is answered 404 rather than 403, so a portal that shows
 * these to the wrong person shows them empty rather than an error that admits
 * the tier exists.
 *
 * None of them reads a project's data. Opening a report still needs membership
 * in that project — see docs/tenancy.md.
 */

/** Which organisations and projects have people in them. */
export function tenants() {
  return call<{ tenants: Tenant[] }>('/v1/platform/tenants')
}

export interface Tenant {
  org: string
  project: string
  people: number
  disabled: number
}

/** Every account, in every project. */
export function everyPerson() {
  return call<{ people: Person[] }>('/v1/platform/people')
}

/**
 * Creates an account in any organisation and project.
 *
 * Onboarding a customer, which is the one change no project administrator can
 * make — `/v1/people` always creates into the caller's own project, and this
 * names where. The password is chosen rather than emailed: the person has no
 * account, no project and nobody to invite them yet.
 */
export function addAnywhere(person: {
  email: string; name: string; org: string; project: string
  role: string; password: string
}) {
  return call<Person>('/v1/platform/people', {
    method: 'POST',
    body: JSON.stringify(person),
  })
}

/** Moves somebody to another project, or turns their access off. */
export function amendAnywhere(id: string, change: {
  org?: string; project?: string; role?: string; disabled?: boolean
}) {
  return call<void>(`/v1/platform/people/${encodeURIComponent(id)}`, {
    method: 'PATCH',
    body: JSON.stringify(change),
  })
}

/** Who administers the deployment. */
export function platformAdmins() {
  return call<{ admins: Person[] }>('/v1/platform/admins')
}

export function grantPlatform(id: string) {
  return call<void>(`/v1/platform/admins/${encodeURIComponent(id)}`, { method: 'POST' })
}

/**
 * Takes it away, and signs that account out.
 *
 * The permission is carried in their token, so it would otherwise outlive the
 * revocation by up to eight hours. The server ends their sessions in the same
 * transaction; refusing the last administrator is its own answer, because a
 * deployment with none cannot make another except from the command line.
 */
export function revokePlatform(id: string) {
  return call<void>(`/v1/platform/admins/${encodeURIComponent(id)}`, { method: 'DELETE' })
}
