import { useCallback, useEffect, useState } from 'react'
import type { Dataset, Tile } from '../../lib/types'
import { BlockPreview } from './BlockPreview'
import { ReportLayout } from '../ReportLayout'
import { longestFigure } from '../LiveReport'
import { placeOfTile } from '../../lib/blocks'
import { KindThumb, PALETTE } from './BlockPalette'
import { FIELD_DRAG } from './BuildPanel'

interface Props {
  blocks: Tile[]
  /** The report's default dataset. Blocks may override it individually. */
  dataset: Dataset
  /** Resolves a block's dataset, falling back to the report default. */
  datasetFor: (block: Tile) => Dataset
  selectedId: string | null
  onSelect: (id: string | null) => void
  onChange: (blocks: Tile[]) => void
  /** The end-of-canvas button: open the way to add a block. */
  onAddHere?: () => void
  /** A field dragged from the Fields list and let go over the canvas. */
  onDropField?: (field: string) => void
  /** The report's title and description, headed as the report page heads them. */
  title?: string
  description?: string
  /** The report's filter bar, between its heading and its blocks. */
  filters?: React.ReactNode
}

/**
 * The canvas: the report, as it will look, with handles on it.
 *
 * Laid out by the report's own `ReportLayout` and drawn by its own block view,
 * on the report page's background and under its heading. It had a twelve-column
 * grid of its own, and widths an author could set that were never saved: the
 * report grouped its blocks by another rule, so a canvas of two stats and a
 * chart three across opened as a report with the chart on a row of its own.
 * Whatever is on the canvas now is what Preview shows, at every width.
 *
 * Config lives in the inspector, not on the block. A card carrying its own form
 * is twice the height of the thing it is previewing, and the layout cannot be
 * judged under four dropdowns a block.
 *
 * Blocks are selected by clicking, moved by dragging or by the keyboard, and
 * removed with Delete. The canvas background deselects, so there is always a way
 * back to the report-level settings.
 */
export function LayoutCanvas({
  blocks, dataset, datasetFor, selectedId, onSelect, onChange, onAddHere, onDropField,
  title, description, filters,
}: Props) {
  /* Every figure is sized by the longest, as the report sizes them; each
     block's figure arrives with its own preview. */
  const [figures, setFigures] = useState<Record<string, string | undefined>>({})
  const figure = useCallback((id: string, value: string | undefined) =>
    setFigures((now) => (now[id] === value ? now : { ...now, [id]: value })), [])
  const fit = longestFigure(blocks.filter((b) => b.kind === 'stat').map((b) => figures[b.id]))
  const [dragging, setDragging] = useState<string | null>(null)
  const [over, setOver] = useState<string | null>(null)

  function move(id: string, delta: number) {
    const i = blocks.findIndex((b) => b.id === id)
    const j = i + delta
    if (i < 0 || j < 0 || j >= blocks.length) return
    const next = [...blocks]
    const [item] = next.splice(i, 1)
    next.splice(j, 0, item!)
    onChange(next)
  }

  function drop(targetId: string) {
    if (!dragging || dragging === targetId) return
    const from = blocks.findIndex((b) => b.id === dragging)
    const to = blocks.findIndex((b) => b.id === targetId)
    if (from < 0 || to < 0) return
    const next = [...blocks]
    const [item] = next.splice(from, 1)
    next.splice(to, 0, item!)
    onChange(next)
  }

  /* A block chosen somewhere else — the outline, a new block from the
     palette — is brought into view, or it is selected off-screen and the
     inspector describes something the author cannot see. */
  useEffect(() => {
    if (!selectedId) return
    document.querySelector(`[data-block-id="${CSS.escape(selectedId)}"]`)
      ?.scrollIntoView({ block: 'nearest', behavior: 'smooth' })
  }, [selectedId])

  /* Delete removes the selection; ⌥↑/⌥↓ reorder it. Ignored while typing, so
     the inspector's own inputs keep working. */
  useEffect(() => {
    if (!selectedId) return
    function onKey(e: KeyboardEvent) {
      const el = document.activeElement
      if (el instanceof HTMLElement &&
        (el.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(el.tagName))) return

      if (e.key === 'Delete' || e.key === 'Backspace') {
        e.preventDefault()
        onChange(blocks.filter((b) => b.id !== selectedId))
        onSelect(null)
      } else if (e.altKey && (e.key === 'ArrowUp' || e.key === 'ArrowDown')) {
        e.preventDefault()
        move(selectedId!, e.key === 'ArrowUp' ? -1 : 1)
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  })

  return (
    <div data-testid="layout-canvas"
      onClick={(e) => { if (e.target === e.currentTarget) onSelect(null) }}
      onDragOver={(e) => e.preventDefault()}
      onDrop={(e) => {
        const field = e.dataTransfer.getData(FIELD_DRAG)
        if (field && onDropField) { e.preventDefault(); onDropField(field) }
      }}
      // The report page's 1600px, less its padding.
      style={{ maxWidth: 1536 }}
      className="mx-auto grid w-full content-start gap-4">
      {/* The report's heading, as the report page draws it: a canvas without
          it starts higher up the page than the report it is building. */}
      {(title || description) && (
        <header onClick={() => onSelect(null)} data-testid="canvas-heading" className="mb-2">
          <h1 className="text-display font-semibold tracking-tight text-ink">{title}</h1>
          {description && <p className="mt-2 max-w-[60ch] text-ink-secondary">{description}</p>}
        </header>
      )}
      {filters}
      <ReportLayout items={blocks} place={placeOfTile} keyOf={(b) => b.id}
        render={(b, i) => {
        const selected = b.id === selectedId
        return (
          <div data-testid="canvas-block" data-block-id={b.id}
            draggable
            onDragStart={() => setDragging(b.id)}
            onDragEnd={() => { setDragging(null); setOver(null) }}
            onDragEnter={() => setOver(b.id)}
            onDrop={(e) => {
              // A field let go over a block is for the canvas, not a reorder.
              if (e.dataTransfer.types.includes(FIELD_DRAG)) return
              drop(b.id); setDragging(null); setOver(null)
            }}
            onClick={() => onSelect(b.id)}
            className={`group relative grid min-w-0 grid-cols-1 rounded-lg
              ${dragging === b.id ? 'opacity-40' : ''}
              ${over === b.id && dragging !== b.id ? 'ring-2 ring-accent' : ''}
              ${selected ? 'ring-2 ring-accent' : 'hover:ring-1 hover:ring-baseline'}`}>

            {/* The preview is inert: clicks select the block rather than
                landing on a chart tooltip or a table scroller. */}
            <div className="pointer-events-none grid min-w-0 grid-cols-1">
              <BlockPreview block={b} fields={datasetFor(b).fields} dataset={datasetFor(b).name}
                fit={fit} onFigure={b.kind === 'stat' ? (v) => figure(b.id, v) : undefined} />
            </div>
            {/* A block reading somewhere other than the report default says so
                on its face — otherwise a mixed report looks like one dataset
                and reads wrong. */}
            {b.dataset && b.dataset !== dataset.name && (
              <span className="pointer-events-none absolute bottom-2 left-2 rounded-full
                               bg-accent-wash px-2 py-px text-micro font-medium text-ink">
                {datasetFor(b).label}
              </span>
            )}

            <div className={`absolute -top-3 right-2 flex items-center gap-0.5 rounded-md border
                             border-line bg-surface px-1 py-0.5 shadow-pop transition-opacity
                             ${selected ? 'opacity-100' : 'opacity-0 group-hover:opacity-100'}`}>
              {/* What the block is, on the block: a canvas of sixteen charts
                  is easier to read when each says its kind on hover. */}
              <span className="flex items-center gap-1 border-r border-line px-1 text-caption
                               whitespace-nowrap text-ink-secondary" data-testid="block-kind-chip">
                <KindThumb kind={b.kind} w={24} h={14} />
                {PALETTE.find((p) => p.kind === b.kind)?.label}
              </span>
              <span className="cursor-grab px-1 text-ink-muted select-none"
                title="Drag to reorder" aria-hidden>⠿</span>
              <ToolButton label="Move earlier" disabled={i === 0}
                onClick={() => move(b.id, -1)}>↑</ToolButton>
              <ToolButton label="Move later" disabled={i === blocks.length - 1}
                onClick={() => move(b.id, 1)}>↓</ToolButton>
              <ToolButton label="Duplicate"
                onClick={() => {
                  const copy = { ...b, id: `${b.id}-c${blocks.length}` }
                  const next = [...blocks]
                  next.splice(i + 1, 0, copy)
                  onChange(next)
                  onSelect(copy.id)
                }}>⧉</ToolButton>
              <ToolButton label="Remove"
                onClick={() => {
                  onChange(blocks.filter((x) => x.id !== b.id))
                  if (selected) onSelect(null)
                }}>✕</ToolButton>
            </div>
          </div>
        )
      }} />
      {onAddHere && (
        <button type="button" onClick={onAddHere} data-testid="add-here"
          className="flex h-14 cursor-pointer items-center justify-center gap-2 rounded-lg
                     border border-dashed border-baseline text-small text-ink-secondary
                     hover:border-accent hover:text-ink">
          <span aria-hidden className="text-lead">+</span> Add a block
          <span className="text-ink-muted">or drop a field here</span>
        </button>
      )}
    </div>
  )
}

function ToolButton({
  label, disabled, onClick, children,
}: { label: string; disabled?: boolean; onClick: () => void; children: React.ReactNode }) {
  return (
    <button type="button" title={label} aria-label={label} disabled={disabled}
      onClick={(e) => { e.stopPropagation(); onClick() }}
      className={`grid h-6 cursor-pointer place-items-center rounded-sm px-1 text-small
                 text-ink-secondary hover:bg-hover hover:text-ink
                 disabled:cursor-default disabled:opacity-30 disabled:hover:bg-transparent`}>
      {children}
    </button>
  )
}
