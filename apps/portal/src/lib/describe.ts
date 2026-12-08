import { BOXED, CATEGORICAL, MULTI_SERIES, PLOTS, type Field, type Tile } from './types'

const cap = (s: string) => s.charAt(0).toUpperCase() + s.slice(1)

const FOLDS: Record<string, string> = {
  sum: 'total', avg: 'average', count: 'number of', min: 'lowest', max: 'highest',
}

/**
 * What a block shows, as one sentence an author can check against what they
 * meant: "The total Revenue for each month of Ordered, stacked by Channel."
 *
 * The inspector is a column of fields, each correct on its own; whether they
 * add up to the chart somebody wanted is only visible by reading them all
 * together. This reads them together. Fields are named by their labels, and a
 * kind that has no sentence of its own says nothing rather than something
 * half-true.
 */
export function describe(block: Tile, fields: Field[]): string {
  const name = (n?: string) => (n ? fields.find((f) => f.name === n)?.label ?? n : '')
  const measure = () => {
    if (block.aggregate === 'count' || (!block.field && block.kind !== 'table')) return 'the number of rows'
    const fold = FOLDS[block.aggregate ?? 'sum'] ?? 'total'
    return `the ${fold} ${name(block.field)}`
  }
  const where = block.filter ? `, where ${block.filter}` : ''

  if (block.kind === 'table') {
    const n = block.columns?.length ?? 0
    const sorted = block.sort?.[0] ? `, ${block.sort[0].dir === 'desc' ? 'largest' : 'smallest'} ${name(block.sort[0].field)} first` : ''
    return `Every row, with ${n} column${n === 1 ? '' : 's'}${sorted}${where}.`
  }
  if (block.kind === 'stat' || block.kind === 'gauge') {
    const against = block.target?.field ? ` against ${name(block.target.field)}`
      : block.target?.value !== undefined ? ` against ${block.target.value}` : ''
    return `${cap(measure())} across every row${against}${where}.`
  }
  if (PLOTS.includes(block.kind)) {
    const size = block.kind === 'bubble' && block.sizeField ? `, sized by ${name(block.sizeField)}` : ''
    const each = block.groupBy ? `each ${name(block.groupBy)}` : 'each row'
    return `${cap(each)} placed by ${name(block.xField)} across and ${name(block.field)} up${size}${where}.`
  }
  if (block.kind === 'histogram') {
    return `How ${name(block.xField)} is spread: how many rows fall in each range${where}.`
  }
  if (block.kind === 'dotplot') {
    return `How ${name(block.xField)} is spread: a dot for each row, stacked in its range${where}.`
  }
  if (block.kind === 'timeline') {
    return `A bar from ${name(block.startField)} to ${name(block.endField)}${block.groupBy ? ` for each ${name(block.groupBy)}` : ''}${where}.`
  }
  if (CATEGORICAL.includes(block.kind) || BOXED.includes(block.kind)) {
    const by = block.grain && fields.find((f) => f.name === block.groupBy)?.type === 'date'
      ? `each ${block.grain} of ${name(block.groupBy)}` : `each ${name(block.groupBy)}`
    const verb = block.stacked === 'percent' ? 'as shares stacked by'
      : block.stacked ? 'stacked by' : block.facet ? 'a small chart for each' : 'split by'
    const series = block.series && MULTI_SERIES.includes(block.kind) ? `, ${verb} ${name(block.series)}` : ''
    return `${cap(measure())} for ${by}${series}${where}.`
  }
  return ''
}

/** The kind's name as the block wears it: a stacked column is not a column. */
export function kindName(block: Tile, label: string): string {
  if (block.series && block.stacked === 'percent') return `100% stacked ${label.toLowerCase()}`
  if (block.series && block.stacked) return `Stacked ${label.toLowerCase()}`
  if (block.facet) return `${label}, small multiples`
  return label
}
