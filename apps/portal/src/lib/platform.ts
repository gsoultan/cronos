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

/**
 * The machines outside the platform that serve projects to their viewers.
 *
 * A worker is added here with the projects it serves and the address each
 * answers at, and given a one-time token. The machine trades the token for a
 * key of its own the first time it starts; the token is shown once, here, and
 * never again — reissuing makes a new one.
 */
export interface WorkerServe {
  org: string
  project: string
  host?: string
}

export interface Worker {
  id: string
  name: string
  serves: WorkerServe[]
  createdAt: string
  enrolled: boolean
  lastSeen?: string
  version?: string
  online: boolean
}

export function workers() {
  return call<{ workers: Worker[] }>('/v1/platform/workers')
}

export function addWorker(name: string, serves: WorkerServe[]) {
  return call<{ worker: Worker; enrollToken: string }>('/v1/platform/workers', {
    method: 'POST',
    body: JSON.stringify({ name, serves }),
  })
}

export function serveFrom(id: string, serves: WorkerServe[]) {
  return call<Worker>(`/v1/platform/workers/${encodeURIComponent(id)}`, {
    method: 'PUT',
    body: JSON.stringify({ serves }),
  })
}

export function reissueWorker(id: string) {
  return call<{ enrollToken: string }>(
    `/v1/platform/workers/${encodeURIComponent(id)}/enrollment`, { method: 'POST' })
}

/** Removes it. The machine's key stops working on its next check-in. */
export function removeWorker(id: string) {
  return call<void>(`/v1/platform/workers/${encodeURIComponent(id)}`, { method: 'DELETE' })
}

/* -- Updates ---------------------------------------------------------------
 *
 * Which release this deployment runs, what is newer, and what installs by
 * itself. Install restarts every server, so it carries the person's password.
 */

export type UpdateMode = 'manual' | 'patches' | 'every'

export interface UpdatePolicy {
  mode: UpdateMode
  /** The hour the window opens, 0–23, in zone. */
  from: number
  hours: number
  zone: string
}

export interface Release {
  version: string
  published: string
  notes: string
  page: string
}

export interface UpdateCheck {
  at: string
  running: string
  offer?: Release
  step?: 'patch' | 'minor' | 'major'
  verified: boolean
  refused?: string
  failed?: string
}

export interface UpdateEvent {
  id: string
  at: string
  from: string
  to: string
  outcome: 'started' | 'done' | 'rolled-back' | 'failed' | 'policy'
  by: string
  detail?: string
}

export interface RolloutStep {
  instance: string
  host: string
  how: string
  state: 'waiting' | 'updating' | 'healthy' | 'deploy' | 'skipped' | 'failed'
  since: string
  detail?: string
}

export interface Rollout {
  target: string
  from: string
  by: string
  started: string
  phase: 'running' | 'finished' | 'halted'
  steps: RolloutStep[]
  backup?: string
  detail?: string
}

export interface CronosServer {
  id: string
  host: string
  version: string
  how: string
  started: string
  seen: string
  state: 'serving' | 'probation' | 'returned' | 'restarting'
  detail?: string
}

export interface UpdateStatus {
  running: string
  check: UpdateCheck
  policy: UpdatePolicy
  history: UpdateEvent[]
  canInstall: boolean
  rollout?: Rollout
  servers: CronosServer[] | null
}

export function updates() {
  return call<UpdateStatus>('/v1/platform/updates')
}

export function checkForUpdates() {
  return call<UpdateCheck>('/v1/platform/updates/check', { method: 'POST' })
}

export function setUpdatePolicy(p: UpdatePolicy) {
  return call<UpdateStatus>('/v1/platform/updates/policy', { method: 'PUT', body: JSON.stringify(p) })
}

export function installUpdate(version: string, password: string) {
  return call<Rollout>('/v1/platform/updates/apply', {
    method: 'POST',
    body: JSON.stringify({ version, password }),
  })
}
