import { useState } from 'react'
import { Link, useParams } from '@tanstack/react-router'
import { Button, Select } from '@mantine/core'
import { PageHeader } from '../components/PageHeader'
import { CompareCard } from '../components/move/CompareCard'
import { DatasetsCard } from '../components/move/DatasetsCard'
import { TablesCard } from '../components/move/TablesCard'
import { movable, type Plan } from '../lib/moves'
import { useCatalog } from '../lib/useCatalog'
import { useMove } from '../lib/useMove'

/**
 * Moving the reports on one source to another, in place.
 *
 * Plan, copy, compare, move: each a button, each the server's step, and the
 * page only ever shows what the server answered. Move is the one step that
 * changes what readers see, and it waits until every table is copied and the
 * comparison has been run; Undo puts back the versions it replaced.
 */
export function MoveSourcePage() {
  const { name = '' } = useParams({ strict: false })
  const catalog = useCatalog()
  const sources = catalog.data?.sources ?? []
  const here = sources.find((s) => s.name === name)
  const targets = sources.filter((s) => s.name !== name && !s.federated)
  const [to, setTo] = useState<string | null>(null)
  const m = useMove(name)

  return (
    <div className="mx-auto max-w-[1400px] p-6">
      <PageHeader eyebrow={here?.title || name} title="Move to another source"
        description="Point this source's datasets at another database, copying the tables they read. The reports keep their names, links and schedules." />
      <section className="mb-6 flex flex-wrap items-end gap-4 rounded-lg border border-line bg-surface p-4 shadow-card">
        <Select label="From" data={[{ value: name, label: here ? `${here.title || name} · ${here.driver}` : name }]}
          value={name} disabled className="min-w-[220px]" />
        <Select label="To" placeholder="Choose a source" data-testid="move-to" className="min-w-[220px]"
          data={targets.map((s) => ({ value: s.name, label: `${s.title || s.name} · ${s.driver}` }))}
          value={to} onChange={setTo} />
        <Button disabled={!to} loading={m.busy === 'plan'} onClick={() => to && m.makePlan(to)}
          data-testid="move-plan">Plan the move</Button>
        <Link to="/data" className="ml-auto text-small text-ink-secondary">Back to data</Link>
      </section>
      {m.error && (
        <p role="alert" data-testid="move-error"
          className="mb-6 rounded-md border border-warning/30 bg-warning/10 px-3 py-2 text-small text-ink">{m.error}</p>
      )}
      {m.moved && <MovedBanner m={m} to={m.plan?.to ?? ''} />}
      {m.plan && !m.moved && <Review plan={m.plan} m={m} />}
    </div>
  )
}

type Move = ReturnType<typeof useMove>

function Review({ plan, m }: { plan: Plan; m: Move }) {
  const copied = plan.tables.every((t) => t.problem || m.copies[t.target]?.state === 'done')
  const n = movable(plan).length
  if (plan.datasets.length === 0) {
    return <p className="p-8 text-center text-ink-muted">No dataset reads {plan.from}; there is nothing to move.</p>
  }
  return (
    <>
      {plan.tables.length > 0 && (
        <TablesCard plan={plan} copies={m.copies} onTuning={m.tune}
          onCopy={(t) => void m.copy(plan, t)} onCopyAll={() => void m.copyAll(plan)} />
      )}
      <DatasetsCard plan={plan} />
      {m.checks && <CompareCard checks={m.checks} />}
      <footer className="flex flex-wrap items-center justify-end gap-3 border-t border-line py-4">
        <span className="flex-1 text-small text-ink-secondary">
          {copied ? 'Every table is copied.' : 'Copy the tables first: the reports are compared on them.'}
        </span>
        <Button variant="default" disabled={!copied || plan.reports.length === 0}
          loading={m.busy === 'compare'} onClick={() => void m.compare(plan)}
          data-testid="move-compare-button">Compare results</Button>
        <Button disabled={!copied || !m.checks || n === 0} loading={m.busy === 'apply'}
          onClick={() => void m.apply(plan)} data-testid="move-apply">
          Move {n} dataset{n === 1 ? '' : 's'}
        </Button>
      </footer>
    </>
  )
}

function MovedBanner({ m, to }: { m: Move; to: string }) {
  const n = m.moved?.length ?? 0
  return (
    <div role="status" data-testid="move-done"
      className="mb-6 rounded-lg border border-good/30 bg-good/10 p-4 text-ink">
      <p className="font-semibold">Moved {n} dataset{n === 1 ? '' : 's'} to {to}</p>
      <p className="mt-1 mb-3 text-small text-ink-secondary">Their reports read {to} from now on. Undo puts back the versions this replaced, as long as nobody has edited them since.</p>
      <Button size="xs" variant="default" loading={m.busy === 'undo'} onClick={() => void m.undo()}
        data-testid="move-undo">Undo</Button>
    </div>
  )
}
