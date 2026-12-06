/**
 * The rules the two header switchers draw by, kept apart from React so they
 * can be asserted without a browser.
 */

/** Past this many entries a menu grows a search box. Below it, a search box is
    one more thing to look past on the way to a list you can already read. */
export const SEARCH_FROM = 8

/** Whether a menu of this many entries gets a search box. */
export function searchable(count: number): boolean {
  return count >= SEARCH_FROM
}

/**
 * Entries matching what somebody typed, by name, case and spacing ignored.
 * Order is kept, so the ones used most recently stay first.
 */
export function matching<T>(all: T[], query: string, name: (t: T) => string): T[] {
  const q = query.trim().toLowerCase()
  if (!q) return all
  return all.filter((t) => name(t).toLowerCase().includes(q))
}

const RECENT = 'cronos.recent'

/**
 * Most recently used first.
 *
 * Recency only orders a list. It never picks a project for anybody: the
 * active context is never inferred (docs/tenancy.md), so a remembered project
 * is a row nearer the top and not a place the portal takes you.
 *
 * Kept per browser in localStorage, holding names and nothing else; a key
 * per kind, so an organisation called "finance" and a project called "finance"
 * do not share a slot.
 */
export function byRecent<T>(all: T[], kind: 'org' | 'project', id: (t: T) => string): T[] {
  const order = recent(kind)
  const rank = (t: T) => {
    const i = order.indexOf(id(t))
    return i === -1 ? Number.MAX_SAFE_INTEGER : i
  }
  return all.toSorted((a, b) => rank(a) - rank(b))
}

/** Notes that something was just used. At most twenty are remembered. */
export function used(kind: 'org' | 'project', id: string): void {
  const next = [id, ...recent(kind).filter((x) => x !== id)].slice(0, 20)
  try {
    globalThis.localStorage?.setItem(`${RECENT}.${kind}`, JSON.stringify(next))
  } catch {
    // A full or refused store only loses the ordering.
  }
}

function recent(kind: string): string[] {
  try {
    const raw = globalThis.localStorage?.getItem(`${RECENT}.${kind}`)
    const parsed: unknown = raw ? JSON.parse(raw) : []
    return Array.isArray(parsed) ? parsed.filter((x): x is string => typeof x === 'string') : []
  } catch {
    return []
  }
}
