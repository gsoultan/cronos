import type { Field, Tile, TileKind } from './types'
import { detectMap } from './maps'

/** A block the editor offers before the author has asked for one. */
export interface Suggestion {
  kind: TileKind
  /** What it shows, in the dataset's own words: "Revenue over time". */
  title: string
  /** Why this one: "Order date is a date, so a line by month". */
  why: string
  /** What the block is opened with, over the kind's own defaults. */
  seed: Partial<Tile>
}

/**
 * Up to three blocks this dataset is plainly made for, read from its fields.
 *
 * An empty palette asks the author to know which of twenty-eight charts their
 * question wants. Most first questions are the same three — how much in all,
 * how it moved, and which part of it is biggest — and the fields say which of
 * those can be drawn: a date can be a trend, a category can be ranked. So the
 * offer is those, already pointed at the right fields, and nothing when the
 * dataset has no measure to show.
 */
export function suggest(fields: Field[]): Suggestion[] {
  const visible = fields.filter((f) => !f.hidden)
  const measure = visible.find((f) => f.role === 'measure')
  if (!measure) return []
  const m = measure.label || measure.name
  const date = visible.find((f) => f.role === 'dimension' && f.type === 'date')
  const category = visible.find((f) => f.role === 'dimension' && (f.type === 'string' || f.type === 'enum'))
  const out: Suggestion[] = []

  if (date) {
    out.push({
      kind: 'line', title: `${m} over time`,
      why: `${date.label || date.name}, by month`,
      seed: { title: `${m} by month`, field: measure.name, groupBy: date.name, grain: 'month' },
    })
  }
  if (category) {
    const c = category.label || category.name
    out.push({
      kind: 'bar', title: `${m} by ${c.toLowerCase()}`,
      why: 'Largest first',
      seed: { title: `${m} by ${c.toLowerCase()}`, field: measure.name, groupBy: category.name },
    })
  }
  const map = detectMap(fields)
  if (map.lat || map.geometry) {
    out.push({ kind: 'map', title: 'On a map', why: 'Where each one is', seed: { title: 'Map', map } })
  }
  out.push({
    kind: 'stat', title: `Total ${m.toLowerCase()}`, why: 'One headline number',
    seed: { title: m, field: measure.name, groupBy: undefined },
  })
  return out.slice(0, 3)
}

/**
 * The block one field makes on its own, for the Fields list: a measure is a
 * headline number, a date is that number's trend by month, anything else is
 * that number by it. What a person means when they drag "Region" onto a page.
 */
export function forField(field: Field, fields: Field[]): Suggestion {
  const label = field.label || field.name
  const measure = fields.find((f) => !f.hidden && f.role === 'measure')
  const m = measure ? measure.label || measure.name : ''
  if (field.role === 'measure' || !measure) {
    return { kind: 'stat', title: label, why: 'A number', seed: { title: label, field: field.role === 'measure' ? field.name : undefined, groupBy: undefined } }
  }
  if (field.type === 'date') {
    return {
      kind: 'line', title: `${m} over time`, why: 'A line by month',
      seed: { title: `${m} by month`, field: measure.name, groupBy: field.name, grain: 'month' },
    }
  }
  return {
    kind: 'bar', title: `${m} by ${label.toLowerCase()}`, why: 'A bar each',
    seed: { title: `${m} by ${label.toLowerCase()}`, field: measure.name, groupBy: field.name },
  }
}
