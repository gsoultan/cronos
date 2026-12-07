import { afterEach, beforeEach, describe, expect, test } from 'bun:test'
import { byRecent, matching, searchable, used } from './switching'
import { initialsOf, lit, orgNav, projectNav } from './navigation'

/*
 * The menu shows what somebody can use and nothing else, and the switchers stay
 * plain until a list is long enough to need help.
 */
const labels = (xs: { label: string }[]) => xs.map((x) => x.label)

const realStorage = Object.getOwnPropertyDescriptor(globalThis, 'localStorage')
const store = new Map<string, string>()
beforeEach(() => {
  store.clear()
  Object.defineProperty(globalThis, 'localStorage', {
    configurable: true, writable: true,
    value: {
      getItem: (k: string) => store.get(k) ?? null,
      setItem: (k: string, v: string) => void store.set(k, v),
      removeItem: (k: string) => void store.delete(k),
    },
  })
})
afterEach(() => {
  if (realStorage) Object.defineProperty(globalThis, 'localStorage', realStorage)
  else Reflect.deleteProperty(globalThis, 'localStorage')
})

describe('what the menu offers', () => {
  test('a viewer is offered the reports and nothing that would refuse them', () => {
    expect(labels(projectNav('viewer'))).toEqual(['Reports'])
    // No access at all is the same: nothing to build, nothing to schedule.
    expect(labels(projectNav(null))).toEqual(['Reports'])
  })

  test('an editor and an admin get the project pages', () => {
    expect(labels(projectNav('editor'))).toEqual(['Reports', 'Data', 'Schedules', 'Project settings'])
    expect(labels(projectNav('admin', 'owner'))).toEqual(['Reports', 'Data', 'Schedules', 'Project settings'])
  })

  test("a project's admin reads its performance; an organisation's reads it from the organisation group", () => {
    expect(labels(projectNav('admin', 'member'))).toEqual(['Reports', 'Data', 'Schedules', 'Performance', 'Project settings'])
    expect(labels(projectNav('editor', 'member'))).not.toContain('Performance')
  })

  test('the organisation group is for its owners and admins only', () => {
    expect(orgNav('member')).toEqual([])
    expect(orgNav('')).toEqual([])
    expect(labels(orgNav('admin'))).toEqual(['Projects', 'Performance', 'People', 'Settings'])
    expect(labels(orgNav('owner'))).toEqual(['Projects', 'Performance', 'People', 'Settings'])
  })

  test('an entry stays lit on the pages it owns, and only those', () => {
    const [reports, , schedules] = projectNav('editor')
    expect(lit(reports!, '/')).toBe(true)
    expect(lit(reports!, '/reports/billing')).toBe(true)
    expect(lit(reports!, '/data')).toBe(false)
    expect(lit(schedules!, '/activity')).toBe(true)
    // A prefix of a word is not a section: /settingsx is not /settings.
    const settings = projectNav('editor')[3]!
    expect(lit(settings, '/settingsx')).toBe(false)
  })
})

describe('switchers', () => {
  test('a search box appears only once a list is long', () => {
    expect(searchable(1)).toBe(false)
    expect(searchable(7)).toBe(false)
    expect(searchable(8)).toBe(true)
  })

  test('typing narrows by name, ignoring case', () => {
    expect(matching(['Finance', 'Sales Ops', 'Service desk'], ' se', (x) => x))
      .toEqual(['Service desk'])
    expect(matching(['a', 'b'], '', (x) => x)).toEqual(['a', 'b'])
  })

  test('recently used come first, and only reorder the list', () => {
    const all = ['acme', 'globex', 'initech']
    used('org', 'initech')
    used('org', 'globex')
    const sorted = byRecent(all, 'org', (x) => x)
    expect(sorted).toEqual(['globex', 'initech', 'acme'])
    expect(sorted.length).toBe(all.length)
    // A project's recency is its own: an organisation called globex is not it.
    expect(byRecent(['acme/globex', 'acme/finance'], 'project', (x) => x))
      .toEqual(['acme/globex', 'acme/finance'])
  })

  test('a badge is two letters', () => {
    expect(initialsOf('Acme Logistics')).toBe('AL')
    expect(initialsOf('finance')).toBe('FI')
    expect(initialsOf('sales-ops')).toBe('SO')
  })
})
