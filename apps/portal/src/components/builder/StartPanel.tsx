import type { Dataset } from '../../lib/types'
import { placeOfTile } from '../../lib/blocks'
import { sectionsOf } from '../ReportLayout'
import { TEMPLATES, type Template } from '../../lib/templates'
import { KindThumb } from './BlockPalette'

interface Props {
  /** The report's name so far: the first step is done when it has one. */
  named: boolean
  datasets: Dataset[]
  /** The dataset chosen, once one is. */
  dataset?: Dataset
  onDataset: (name: string) => void
  onTemplate: (template: Template) => void
  /** Start with nothing: the palette's search, focused. */
  onBlank: () => void
}

/** "a date, 3 categories and 4 measures": what a dataset can be drawn from. */
export function inventory(d: Dataset): string {
  const fs = d.fields.filter((f) => !f.hidden)
  const dates = fs.filter((f) => f.type === 'date').length
  const cats = fs.filter((f) => f.role === 'dimension' && f.type !== 'date').length
  const ms = fs.filter((f) => f.role === 'measure').length
  const n = (k: number, one: string, many: string) => (k === 0 ? '' : k === 1 ? `a ${one}` : `${k} ${many}`)
  const parts = [n(dates, 'date', 'dates'), n(cats, 'category', 'categories'), n(ms, 'measure', 'measures')].filter(Boolean)
  return parts.length < 2 ? parts.join('') : `${parts.slice(0, -1).join(', ')} and ${parts.at(-1)}`
}

/**
 * What a new report shows before it has anything: where the author is in
 * making one, and the next choice, drawn.
 *
 * It used to be a sentence pointing at a dropdown in the toolbar, and then
 * three cards whose only picture was a glyph. Now the datasets are cards
 * that say what each holds, and each starting layout is a miniature of the
 * blocks it will add, built from the chosen dataset's own fields.
 */
export function StartPanel({ named, datasets, dataset, onDataset, onTemplate, onBlank }: Props) {
  return (
    <div className="grid h-full place-items-start justify-center overflow-auto px-6 py-8" data-testid="start-panel">
      <div className="grid w-full max-w-[880px] gap-5">
        <ol className="flex flex-wrap gap-4" aria-label="Steps">
          <Step n={1} label="Name" done={named} />
          <Step n={2} label="Data" done={!!dataset} now={!dataset} />
          <Step n={3} label="Start from" now={!!dataset} />
          <Step n={4} label="Blocks" />
        </ol>

        {!dataset ? (
          <section className="grid gap-3">
            <div>
              <h2 className="text-title font-semibold text-ink">What is the report about?</h2>
              <p className="mt-1 text-small text-ink-secondary">
                Pick the data it reads. Each block can read another one later.
              </p>
            </div>
            <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
              {datasets.map((d) => (
                <button key={d.name} type="button" onClick={() => onDataset(d.name)} data-testid="start-dataset"
                  className="grid cursor-pointer content-start gap-1 rounded-lg border border-line bg-surface p-4
                             text-left hover:border-accent hover:bg-accent-wash">
                  <span className="font-semibold text-ink">{d.label}</span>
                  {d.description && <span className="text-small text-ink-secondary">{d.description}</span>}
                  <span className="text-caption text-ink-muted">{inventory(d)}</span>
                </button>
              ))}
            </div>
          </section>
        ) : (
          <section className="grid gap-3">
            <div>
              <h2 className="text-title font-semibold text-ink">How do you want to start?</h2>
              <p className="mt-1 text-small text-ink-secondary">
                From <span className="font-semibold">{dataset.label}</span>: {inventory(dataset)}.
                Each layout is drawn from its fields; change anything after.
              </p>
            </div>
            <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
              {TEMPLATES.map((t) => (
                <button key={t.id} type="button" onClick={() => onTemplate(t)} data-testid={`template-${t.id}`}
                  className="grid cursor-pointer content-start gap-1 rounded-lg border border-line bg-surface p-3
                             text-left text-ink hover:border-accent hover:bg-accent-wash">
                  <Miniature template={t} dataset={dataset} />
                  <span className="mt-1 font-semibold">{t.label}</span>
                  <span className="text-small text-ink-secondary">{t.hint}</span>
                  <span className="mt-1 text-micro tracking-[0.04em] text-ink-muted uppercase">
                    {t.outputs.join(' · ')}
                  </span>
                </button>
              ))}
            </div>
            <button type="button" onClick={onBlank} data-testid="start-blank"
              className="h-12 cursor-pointer rounded-lg border border-dashed border-baseline text-small
                         text-ink-secondary hover:border-accent hover:text-ink">
              Or start blank, and add blocks from the left
            </button>
          </section>
        )}
      </div>
    </div>
  )
}

/**
 * The template's blocks as a tiny report: grouped as the report groups them,
 * each drawn as its kind — figures in a strip, a table on a line of its own,
 * charts sharing one.
 */
function Miniature({ template, dataset }: { template: Template; dataset: Dataset }) {
  const sections = sectionsOf(template.build(dataset), placeOfTile)
  return (
    <span className="grid gap-1 rounded-md bg-sunken p-1.5" aria-hidden>
      {sections.map((s, i) => (
        <span key={i} className={s.stats ? 'grid grid-cols-4 gap-1' : 'flex gap-1'}>
          {s.items.map((b, j) => (
            <span key={j} className="grid flex-1 place-items-center rounded-sm bg-surface py-1">
              <KindThumb kind={b.kind} w={s.stats ? 32 : 56} h={s.stats ? 20 : 32} />
            </span>
          ))}
        </span>
      ))}
    </span>
  )
}

function Step({ n, label, done, now }: { n: number; label: string; done?: boolean; now?: boolean }) {
  return (
    <li className={`flex items-center gap-2 text-small ${done || now ? 'text-ink' : 'text-ink-muted'}
                    ${now ? 'font-semibold' : ''}`} aria-current={now ? 'step' : undefined}>
      <span className={`grid size-6 place-items-center rounded-full text-caption font-semibold ${
        done ? 'bg-good text-surface' : now ? 'bg-accent text-surface' : 'bg-sunken text-ink-secondary'}`}>
        {done ? '✓' : n}
      </span>
      {label}
    </li>
  )
}
