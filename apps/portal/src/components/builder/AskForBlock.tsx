import { useState } from 'react'
import { askForBlock } from '../../lib/api'
import { askedTile } from '../../lib/definitions'
import type { Tile, TileKind } from '../../lib/types'
import type { Yaml } from '../../lib/yaml'

interface Props {
  /** The report's dataset, which the question is asked of. */
  dataset: string
  onAdd: (kind: TileKind, seed?: Partial<Tile>) => void
}

/**
 * A question in words that becomes a block on the canvas.
 *
 * The block arrives like any other: selected, with its settings open, so the
 * author can see what was chosen and change it. What goes to the model is the
 * dataset's fields and the question, which the line under the box says,
 * because a box that sends text somewhere should say where.
 */
export function AskForBlock({ dataset, onAdd }: Props) {
  const [question, setQuestion] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function ask() {
    const q = question.trim()
    if (!q || busy) return
    setBusy(true)
    setError(null)
    try {
      const { block } = await askForBlock(dataset, q)
      const tile = askedTile(block as Yaml)
      // Only what the answer set: an unset key would blank the kind's defaults.
      const seed = Object.fromEntries(Object.entries(tile).filter(([, v]) => v !== undefined)) as Partial<Tile>
      onAdd(tile.kind, seed)
      setQuestion('')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Asking is not available right now.')
    } finally {
      setBusy(false)
    }
  }

  return (
    // Not a form: the builder is one already, and a form inside it is dropped
    // by the parser, so its button would submit the report.
    <div data-testid="ask-block" className="grid shrink-0 gap-1">
      <textarea value={question} rows={2} maxLength={500} aria-label="Ask for a chart"
        placeholder="Ask: revenue by month per region"
        onChange={(e) => setQuestion(e.currentTarget.value)}
        onKeyDown={(e) => { if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); void ask() } }}
        className="w-full resize-none rounded-md border border-line bg-surface px-2 py-1.5 text-small
                   text-ink placeholder:text-ink-muted focus:border-accent focus:outline-none" />
      <button type="button" onClick={() => void ask()} disabled={busy || question.trim() === ''} data-testid="ask-block-go"
        className="h-7 cursor-pointer rounded-md bg-accent text-caption font-semibold text-surface
                   disabled:cursor-default disabled:opacity-50">
        {busy ? 'Asking…' : 'Add as a chart'}
      </button>
      {error
        ? <p role="alert" className="text-micro text-ink">{error}</p>
        : <p className="text-micro text-ink-muted">Sends the question and the field names to the AI model, not the data. Generated; check it.</p>}
    </div>
  )
}
