import type { TileKind } from '../../lib/types'
import { shape } from './KindShape'

/**
 * A representative drawing of a chart the canvas has no full component for.
 *
 * The canvas draws blocks with the components that will actually render them,
 * and for a bar, a line, a table and a number it still does. The rest — pies,
 * maps, funnels, treemaps — have no portal component, and the alternative was
 * what this replaces: `default: return null`, which drew nothing at all. An
 * author dropped a funnel on the canvas and got an empty cell.
 *
 * A sketch is not a preview and does not pretend to be: the shape is the chart
 * type's own, the proportions are invented, and the caption says so. What it
 * gives back is the thing the canvas is for — seeing where a block sits and
 * what it is, at the size it will occupy.
 */
export function BlockSketch({ kind, title }: { kind: TileKind; title: string }) {
  return (
    <div className="flex h-full flex-col overflow-hidden rounded-lg border border-line
                    bg-surface shadow-card">
      <div className="border-b border-line px-4 py-3">
        <h3 className="text-lead font-semibold text-ink">{title}</h3>
      </div>
      <div className="grid flex-1 place-items-center p-4">
        <svg viewBox="0 0 120 70" className="h-full max-h-[180px] w-full" aria-hidden>
          {shape(kind)}
        </svg>
      </div>
      <p className="px-4 pb-3 text-micro text-ink-muted">
        Sketch — drawn from your data when the report runs.
      </p>
    </div>
  )
}
