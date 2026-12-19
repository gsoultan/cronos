import { Select, Switch, TextInput } from '@mantine/core'
import type { Aggregate, Field, FieldType, Formula } from '../lib/types'

interface Props {
  fields: Field[]
  onChange: (fields: Field[]) => void
  /** Takes a calculated field away. The query's own columns stay. */
  onRemove?: (name: string) => void
}

/* Role and aggregate in one choice: a measure is only ever summarised one way
   by default, and "Summarise" alone left that way unsaid. A sum is right for
   money and wrong for a rate, which is why it is asked. */
const USES: { value: 'dimension' | Aggregate; label: string }[] = [
  { value: 'dimension', label: 'Group or filter by' },
  { value: 'sum', label: 'Summarise as total' },
  { value: 'avg', label: 'Summarise as average' },
  { value: 'min', label: 'Summarise as lowest' },
  { value: 'max', label: 'Summarise as highest' },
  { value: 'count', label: 'Summarise as count' },
]

function useOf(f: Field): 'dimension' | Aggregate {
  return f.role === 'dimension' ? 'dimension' : f.aggregate ?? 'sum'
}

function fromUse(v: string | null): Partial<Field> {
  return !v || v === 'dimension'
    ? { role: 'dimension' }
    : { role: 'measure', aggregate: v as Aggregate }
}

/* Inline rather than a class: an arbitrary grid template is a rule in the
   stylesheet every page loads, for one table on one form. */
const COLUMNS = { gridTemplateColumns: 'minmax(110px,1fr) minmax(140px,1fr) 130px 190px 130px 60px' }

const SIGN: Record<Formula['op'], string> = { add: '+', subtract: '−', multiply: '×', divide: '÷' }

const TYPES: { value: FieldType; label: string }[] = [
  { value: 'string', label: 'Text' },
  { value: 'number', label: 'Whole number' },
  { value: 'decimal', label: 'Decimal' },
  { value: 'date', label: 'Date' },
  { value: 'bool', label: 'Yes / no' },
  { value: 'enum', label: 'One of a set' },
]

const FORMATS = [
  { value: '', label: 'Plain' },
  { value: 'currency', label: 'Money' },
  { value: 'percent', label: 'Percentage' },
  { value: 'number', label: 'Number with separators' },
]

/**
 * The dataset's contract with everything downstream.
 *
 * This is what separates a governed dataset from a saved query. The label is
 * what a report author picks from a list; the role decides whether a field can
 * be summarised or grouped by; the type decides which filter operators are
 * even offered. Get these right once here and nobody has to think about them
 * again.
 */
export function FieldsEditor({ fields, onChange, onRemove }: Props) {
  const set = (i: number, patch: Partial<Field>) =>
    onChange(fields.map((f, j) => (j === i ? { ...f, ...patch } : f)))

  if (fields.length === 0) {
    return (
      <p className="rounded-lg border border-dashed border-line bg-sunken px-6 py-10
                    text-center text-small text-ink-secondary">
        Fields appear here once the query returns columns.
      </p>
    )
  }

  return (
    <div className="overflow-x-auto rounded-lg border border-line">
      <div style={{ minWidth: 840 }}>
      <div style={COLUMNS} className="grid gap-3 border-b border-line
                      bg-sunken px-4 py-2 text-micro font-semibold tracking-[0.04em]
                      text-ink-secondary uppercase">
        <span>Column</span><span>Label</span><span>Type</span>
        <span>Use as</span><span>Format</span><span>Hidden</span>
      </div>
      {fields.map((f, i) => (
        <div key={f.name} style={COLUMNS}
          className="grid items-center gap-3
                     border-b border-line px-4 py-2 last:border-b-0 hover:bg-hover">
          <span className="truncate font-mono text-caption text-ink-secondary">{f.name}</span>

          <TextInput size="xs" value={f.label} aria-label={`Label for ${f.name}`}
            onChange={(e) => set(i, { label: e.currentTarget.value })} />

          <Select size="xs" data={TYPES} value={f.type} allowDeselect={false}
            aria-label={`Type of ${f.name}`}
            onChange={(v) => set(i, { type: (v ?? 'string') as FieldType })} />

          <Select size="xs" allowDeselect={false} aria-label={`Role of ${f.name}`}
            data={USES} value={useOf(f)} onChange={(v) => set(i, fromUse(v))} />

          <Select size="xs" data={FORMATS} value={f.format ?? ''} allowDeselect={false}
            aria-label={`Format of ${f.name}`}
            disabled={f.role !== 'measure'}
            onChange={(v) => set(i, { format: (v || undefined) as Field['format'] })} />

          {/* Hidden fields stay usable by row-level security and joins, but are
              never offered to a report author — the place to put an id. */}
          <Switch size="xs" checked={!!f.hidden} aria-label={`Hide ${f.name}`}
            onChange={(e) => set(i, { hidden: e.currentTarget.checked })} />

          {f.formula && (
            <span style={{ gridColumn: '1 / -1' }} className="flex items-center gap-3 text-caption text-ink-muted"
              data-testid="formula">
              <span>Calculated: {sideOf(f.formula.left, fields)} {SIGN[f.formula.op]} {sideOf(f.formula.right, fields)}</span>
              {onRemove && (
                <button type="button" onClick={() => onRemove(f.name)} aria-label={`Remove ${f.name}`}
                  className="cursor-pointer underline hover:text-ink">Remove</button>
              )}
            </span>
          )}
        </div>
      ))}
      </div>
    </div>
  )
}

/** A formula's side as an author reads it: the field's label, or the number. */
function sideOf(side: string, fields: Field[]): string {
  const f = fields.find((x) => x.name === side)
  return f ? f.label || f.name : side
}
