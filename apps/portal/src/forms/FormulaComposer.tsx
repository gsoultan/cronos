import { Button, Select, TextInput } from '@mantine/core'
import { useState } from 'react'
import type { Field, FormulaOp } from '../lib/types'

interface Props {
  fields: Field[]
  onAdd: (field: Field) => void
}

const OPS: { value: FormulaOp; label: string }[] = [
  { value: 'subtract', label: 'minus' },
  { value: 'divide', label: 'divided by' },
  { value: 'add', label: 'plus' },
  { value: 'multiply', label: 'times' },
]

/** The picker's entry for typing a number instead of picking a field. */
const NUMBER = '#number'
const NUMERIC = /^-?[0-9]+(\.[0-9]+)?$/

/**
 * Adds a field worked out from two others: revenue minus cost, revenue
 * divided by orders, a price times 1.2.
 *
 * Two sides and one operator, as the format allows, so what an author can
 * build here is exactly what the engine can work out. Anything longer belongs
 * in the query.
 */
export function FormulaComposer({ fields, onAdd }: Props) {
  const [open, setOpen] = useState(false)
  const [label, setLabel] = useState('')
  const [left, setLeft] = useState<string | null>(null)
  const [op, setOp] = useState<FormulaOp>('subtract')
  const [right, setRight] = useState<string | null>(null)
  const [number, setNumber] = useState('')

  const sides = [
    ...fields.filter(operandable).map((f) => ({ value: f.name, label: f.label || f.name })),
    { value: NUMBER, label: 'A number…' },
  ]
  const name = nameFor(label, fields)
  const side = (v: string | null) => (v === NUMBER ? number.trim() : v ?? '')
  const ready = name !== '' && formulaReady(side(left), side(right))

  function add() {
    onAdd(formulaField(name, label.trim(), { left: side(left), op, right: side(right) }))
    setLabel(''); setLeft(null); setRight(null); setNumber(''); setOpen(false)
  }

  if (!open) {
    return (
      <button type="button" data-testid="add-formula" onClick={() => setOpen(true)}
        className="cursor-pointer self-start text-small text-ink-muted underline hover:text-ink">
        Add calculated field
      </button>
    )
  }
  return (
    <div className="grid gap-3 rounded-lg border border-line p-4" data-testid="formula-composer">
      <TextInput size="xs" label="Name" placeholder="Revenue per order" value={label}
        data-testid="formula-label" onChange={(e) => setLabel(e.currentTarget.value)} />
      <div className="flex flex-wrap items-end gap-2">
        <Select size="xs" label="First value" data={sides} value={left} onChange={setLeft}
          miw={160} />
        <Select size="xs" label="Operation" data={OPS} value={op} allowDeselect={false}
          onChange={(v) => setOp((v ?? 'subtract') as FormulaOp)} />
        <Select size="xs" label="Second value" data={sides} value={right} onChange={setRight}
          miw={160} />
        {(left === NUMBER || right === NUMBER) && (
          <TextInput size="xs" label="Number" value={number} w={100} data-testid="formula-number"
            error={number && !NUMERIC.test(number.trim()) ? 'Digits only' : undefined}
            onChange={(e) => setNumber(e.currentTarget.value)} />
        )}
      </div>
      <p className="text-caption text-ink-secondary">
        Worked out row by row. Dividing by zero gives no value instead of an error.
      </p>
      <div className="flex gap-2">
        <Button size="xs" disabled={!ready} onClick={add} data-testid="formula-add">Add field</Button>
        <Button size="xs" variant="subtle" onClick={() => setOpen(false)}>Cancel</Button>
      </div>
    </div>
  )
}

/** A field a formula may read: a number the query returns, not another formula. */
export function operandable(f: Field): boolean {
  return !f.formula && (f.type === 'number' || f.type === 'decimal')
}

/** Both sides are filled, a number is a number, and they are not both numbers. */
export function formulaReady(left: string, right: string): boolean {
  return !(NUMERIC.test(left) && NUMERIC.test(right)) &&
    [left, right].every((s) => NUMERIC.test(s) || /^[a-z][a-z0-9_]*$/.test(s))
}

/** `Revenue per order` → `revenue_per_order`, kept clear of names already taken. */
export function nameFor(label: string, fields: Field[]): string {
  const base = label.trim().toLowerCase().replace(/[^a-z0-9]+/g, '_').replace(/^_+|_+$/g, '')
  if (base === '') return ''
  const stem = /^[a-z]/.test(base) ? base : `f_${base}`
  const taken = new Set(fields.map((f) => f.name))
  let name = stem
  for (let i = 2; taken.has(name); i++) name = `${stem}_${i}`
  return name
}

/**
 * The field a formula makes. A ratio is averaged, because the sum of each
 * row's revenue per order is no figure anybody wants; everything else adds up.
 */
export function formulaField(name: string, label: string, formula: Field['formula'] & object): Field {
  return {
    name, label, type: 'decimal', role: 'measure', hidden: false,
    aggregate: formula.op === 'divide' ? 'avg' : 'sum', formula,
  }
}
