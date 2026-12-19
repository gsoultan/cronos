import type { ReactNode } from 'react'
import type { Field, Tile, TileKind } from '../../lib/types'
import { forField } from '../../lib/suggest'
import { BlockPalette, KindThumb, PALETTE } from './BlockPalette'
import { AskForBlock } from './AskForBlock'

/** What a dragged field carries, so the canvas can tell it from a block. */
export const FIELD_DRAG = 'application/x-cronos-field'

interface Props {
  onAdd: (kind: TileKind, seed?: Partial<Tile>) => void
  fields: Field[]
  blocks: Tile[]
  selectedId: string | null
  onSelect: (id: string) => void
  tab: BuildTab
  onTab: (tab: BuildTab) => void
  /** The dataset a question is asked of, where the server has a model to ask.
   *  Absent, there is no box: one that can only fail is worse than none. */
  askOf?: string
}

export type BuildTab = 'add' | 'fields' | 'outline'

/**
 * The column left of the canvas, in three tabs: the kinds of block, the
 * dataset's fields, and the blocks already on the page.
 *
 * The fields are the other way in. Somebody who knows they want "revenue by
 * region" thinks of the fields before the chart, so each field is a button —
 * and a drag onto the canvas — that adds the block it makes on its own. The
 * outline is the report as a list, for when it is longer than the screen and
 * the block wanted is somewhere below.
 */
export function BuildPanel({ onAdd, fields, blocks, selectedId, onSelect, tab, onTab: setTab, askOf }: Props) {
  return (
    <div className="flex shrink-0 flex-col gap-2 lg:min-h-0 lg:w-[168px]" data-testid="build-panel">
      <div role="tablist" aria-label="Build" className="grid shrink-0 grid-cols-3 gap-0.5 rounded-md bg-sunken p-0.5">
        {(['add', 'fields', 'outline'] as const).map((t) => (
          <button key={t} type="button" role="tab" aria-selected={tab === t} data-testid={`build-${t}`}
            onClick={() => setTab(t)}
            className={`h-7 cursor-pointer rounded-sm text-caption ${tab === t
              ? 'bg-surface font-semibold text-ink shadow-card' : 'text-ink-secondary hover:text-ink'}`}>
            {t === 'add' ? 'Add' : t === 'fields' ? 'Fields' : 'Outline'}
          </button>
        ))}
      </div>
      {tab === 'add' && askOf && <AskForBlock dataset={askOf} onAdd={onAdd} />}
      {tab === 'add' && <BlockPalette onAdd={onAdd} fields={fields} />}
      {tab === 'fields' && <Fields fields={fields} onAdd={onAdd} />}
      {tab === 'outline' && <Outline blocks={blocks} selectedId={selectedId} onSelect={onSelect} />}
    </div>
  )
}

const MARK: Record<string, string> = { measure: '#', date: '◷', dimension: 'Aa' }

function Fields({ fields, onAdd }: { fields: Field[]; onAdd: Props['onAdd'] }) {
  const visible = fields.filter((f) => !f.hidden)
  return (
    <List empty="This dataset has no fields to show." items={visible.length}
      foot="Click a field, or drag it onto the canvas.">
      {visible.map((f) => {
        const s = forField(f, fields)
        const mark = f.role === 'measure' ? MARK.measure : f.type === 'date' ? MARK.date : MARK.dimension
        return (
          <li key={f.name}>
            <button type="button" draggable data-testid="build-field"
              onDragStart={(e) => e.dataTransfer.setData(FIELD_DRAG, f.name)}
              onClick={() => onAdd(s.kind, s.seed)} title={`Adds ${s.title}`}
              className="flex w-full cursor-pointer items-center gap-2 rounded-md px-1.5 py-1.5 text-left
                         hover:bg-accent-wash">
              <span aria-hidden className={`grid h-5 w-6 shrink-0 place-items-center rounded-sm text-micro
                font-semibold ${f.role === 'measure' ? 'bg-accent-wash text-accent' : 'bg-sunken text-ink-secondary'}`}>
                {mark}
              </span>
              <span className="min-w-0">
                <span className="block truncate text-small text-ink">{f.label || f.name}</span>
                <span className="block truncate text-micro text-ink-muted">{s.why}</span>
              </span>
            </button>
          </li>
        )
      })}
    </List>
  )
}

function Outline({ blocks, selectedId, onSelect }: Pick<Props, 'blocks' | 'selectedId' | 'onSelect'>) {
  return (
    <List empty="Nothing on the canvas yet." items={blocks.length}>
      {blocks.map((b) => (
        <li key={b.id}>
          <button type="button" onClick={() => onSelect(b.id)} data-testid="outline-block"
            aria-current={b.id === selectedId ? 'true' : undefined}
            className={`flex w-full cursor-pointer items-center gap-2 rounded-md px-1.5 py-1 text-left
              ${b.id === selectedId ? 'bg-accent-wash' : 'hover:bg-hover'}`}>
            <span className="grid h-6 w-9 shrink-0 place-items-center rounded-sm bg-sunken">
              <KindThumb kind={b.kind} w={32} h={20} />
            </span>
            <span className="min-w-0">
              <span className="block truncate text-small text-ink">{b.title || 'Untitled'}</span>
              <span className="block truncate text-micro text-ink-muted">
                {PALETTE.find((p) => p.kind === b.kind)?.label}
              </span>
            </span>
          </button>
        </li>
      ))}
    </List>
  )
}

function List({ items, empty, foot, children }: { items: number; empty: string; foot?: string; children: ReactNode }) {
  if (items === 0) return <p className="text-small text-ink-secondary">{empty}</p>
  return (
    <div className="flex min-h-0 flex-col gap-2">
      <ul className="grid gap-0.5 [scrollbar-width:thin] lg:min-h-0 lg:overflow-y-auto">{children}</ul>
      {foot && <p className="shrink-0 text-micro text-ink-muted">{foot}</p>}
    </div>
  )
}
