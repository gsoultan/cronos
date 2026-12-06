/**
 * Undo and redo over one value, as plain data so it can be tested without a
 * component around it.
 *
 * Bounded, because an editor left open all afternoon would otherwise keep
 * every keystroke of every title. And coalescing: a change carrying the same
 * `tag` as the one before it, within `window` ms, replaces it rather than
 * stacking on it — so typing a title is one step back, not twenty.
 */
export interface History<T> {
  past: T[]
  present: T
  future: T[]
  /** What the last change was, and when, for coalescing. */
  last?: { tag: string; at: number }
}

export const LIMIT = 100
const WINDOW = 800

export const start = <T,>(present: T): History<T> => ({ past: [], present, future: [] })

export function record<T>(h: History<T>, next: T, tag = '', now = Date.now()): History<T> {
  if (next === h.present) return h
  const joins = tag !== '' && h.last?.tag === tag && now - h.last.at < WINDOW && h.past.length > 0
  const past = joins ? h.past : [...h.past, h.present].slice(-LIMIT)
  return { past, present: next, future: [], last: { tag, at: now } }
}

export function undo<T>(h: History<T>): History<T> {
  const prev = h.past.at(-1)
  if (prev === undefined) return h
  return { past: h.past.slice(0, -1), present: prev, future: [h.present, ...h.future] }
}

export function redo<T>(h: History<T>): History<T> {
  const [next, ...rest] = h.future
  if (next === undefined) return h
  return { past: [...h.past, h.present], present: next, future: rest }
}
