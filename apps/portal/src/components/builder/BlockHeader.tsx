import { useState } from 'react'
import { Popover } from '@mantine/core'
import type { Field, TileKind, Tile } from '../../lib/types'
import { alternatives, kin } from '../../lib/blocks'
import { describe, kindName } from '../../lib/describe'
import { GROUPS, KindThumb, PALETTE } from './BlockPalette'

interface Props {
  block: Tile
  fields: Field[]
  /** Turns the block into another kind, keeping what both read. */
  onConvert: (kind: TileKind) => void
}

const entry = (kind: TileKind) => PALETTE.find((p) => p.kind === kind)!

/**
 * The top of the inspector when a block is selected: what kind of block it
 * is, what it shows in a sentence, and how to make it another kind.
 *
 * The inspector used to open on "Block" and a title field, so a selected
 * chart never said what chart it was, and the only way to try it as a line
 * instead was to delete it, add a line and set every field again. Now the
 * kind is named and drawn, the fields are read back as the sentence they
 * add up to, and the kinds that read the same fields are a click away.
 */
export function BlockHeader({ block, fields, onConvert }: Props) {
  const label = entry(block.kind).label
  const sentence = describe(block, fields)
  const others = alternatives(block, fields)

  return (
    <div className="grid grid-cols-1 gap-3" data-testid="block-header">
      <div className="flex items-center gap-3">
        <span className="grid h-10 w-14 shrink-0 place-items-center rounded-md bg-accent-wash">
          <KindThumb kind={block.kind} className="h-8 w-12" />
        </span>
        <div className="min-w-0 flex-1">
          <p className="text-caption text-ink-muted" data-testid="block-kind">{kindName(block, label)}</p>
          <h2 className="text-lead leading-snug font-semibold text-ink">{block.title || label}</h2>
        </div>
        <ChangeKind block={block} onConvert={onConvert} />
      </div>

      {sentence && (
        <p className="rounded-md bg-sunken px-3 py-2 text-small text-ink-secondary"
          data-testid="block-summary">
          {sentence}
        </p>
      )}

      {others.length > 0 && (
        <div className="min-w-0">
          <p className="mb-1.5 text-caption font-medium text-ink-secondary">Same data, other ways</p>
          <div className="grid grid-cols-4 gap-1.5">
            {others.map((k) => (
              <button key={k} type="button" onClick={() => onConvert(k)}
                aria-label={`Show as ${entry(k).label}`} data-testid="block-alternative"
                className="grid min-w-0 cursor-pointer justify-items-center gap-1 rounded-md border border-line
                           bg-surface p-1 text-micro text-ink-secondary hover:border-accent hover:text-ink">
                <span className="grid h-8 w-full place-items-center rounded bg-sunken">
                  <KindThumb kind={k} className="h-6 w-10" />
                </span>
                <span className="max-w-full truncate">{entry(k).label.replace(/ chart$/, '')}</span>
              </button>
            ))}
          </div>
        </div>
      )}
    </div>
  )
}

/** Every kind, as a picker: the ones that keep this block's fields first. */
function ChangeKind({ block, onConvert }: { block: Tile; onConvert: Props['onConvert'] }) {
  const [open, setOpen] = useState(false)
  const keeps = new Set(kin(block.kind))
  const pick = (k: TileKind) => { setOpen(false); onConvert(k) }

  return (
    <Popover opened={open} onChange={setOpen} position="left-start" width={340} shadow="md" withinPortal>
      <Popover.Target>
        <button type="button" onClick={() => setOpen((o) => !o)} data-testid="change-kind"
          className="h-8 shrink-0 cursor-pointer rounded-md border border-line bg-surface px-2.5
                     text-small text-ink hover:border-accent">
          Change
        </button>
      </Popover.Target>
      <Popover.Dropdown className="max-h-[70vh] overflow-y-auto p-3" data-testid="change-kind-menu">
        <p className="mb-2 text-small text-ink-secondary">
          Kinds marked <span className="font-semibold text-accent">●</span> keep this block’s fields.
        </p>
        {GROUPS.map((g) => (
          <section key={g.name} className="mb-2.5">
            <h3 className="mb-1 text-micro font-semibold tracking-[0.06em] text-ink-muted uppercase">{g.name}</h3>
            <div className="grid grid-cols-4 gap-1">
              {g.kinds.map((k) => (
                <button key={k} type="button" disabled={k === block.kind} onClick={() => pick(k)}
                  aria-label={`Change to ${entry(k).label}`}
                  className="relative grid cursor-pointer justify-items-center gap-0.5 rounded-md border
                             border-line p-1 text-micro text-ink-secondary hover:border-accent
                             disabled:cursor-default disabled:border-accent disabled:bg-accent-wash">
                  {keeps.has(k) && <span aria-hidden className="absolute top-0.5 right-1 text-accent">●</span>}
                  <KindThumb kind={k} className="h-6 w-10" />
                  <span className="max-w-full truncate">{entry(k).label.replace(/ chart$/, '')}</span>
                </button>
              ))}
            </div>
          </section>
        ))}
      </Popover.Dropdown>
    </Popover>
  )
}
