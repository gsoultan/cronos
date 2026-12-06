import { useMemo, useState } from 'react'
import { useNavigate, useSearch } from '@tanstack/react-router'
import { PageHeader } from '../components/PageHeader'
import { EmptyState } from '../components/EmptyState'
import { StatTile } from '../components/StatTile'
import { Tag } from '../components/StatusPill'
import { Severity } from '../components/performance/Severity'
import { FixDrawer } from '../components/performance/FixDrawer'
import { AppliedList } from '../components/performance/AppliedList'
import { useWorkspace } from '../lib/WorkspaceContext'
import { useApplied, useRecommendations, useWorkload } from '../lib/usePerformance'
import {
  alsoHelps, because, byDatabase, canReadPerformance, duration, readsWholeOrg, savingLabel, summarize,
  type DatabaseGroup,
} from '../lib/performance'
import type { Recommendation, WorkloadQuery } from '../lib/api'

const DAYS = 7
const CARD = 'mb-6 overflow-hidden rounded-lg border border-line bg-surface shadow-card'

/**
 * What the organization's report queries cost, and what would make them
 * cheaper, grouped by the database each change is made on.
 *
 * A database several projects read is one group, and a fix to it one row
 * whose saving is all of theirs: an index on the warehouse's orders is one
 * decision, whichever project found it. A project administrator sees the same
 * page narrowed to their own project, with the rest as a count.
 *
 * Server only, like the run history: advice drawn from sample data would be a
 * page that looks like an audit and is not one.
 */
export function PerformancePage() {
  const { org, project } = useWorkspace()
  const search = useSearch({ from: '/org/performance' })
  const navigate = useNavigate()
  const recs = useRecommendations(DAYS)
  const work = useWorkload(DAYS)

  const description = readsWholeOrg(org)
    ? "Every project's queries, grouped by the database they run on. A fix to a database counts the time it saves across all projects using it."
    : `${project.name}'s queries, grouped by the database they run on. A fix shared with other projects says how many, not which.`

  if (!recs.live) {
    return (
      <>
        <PageHeader title="Performance" description={description} />
        <EmptyState title="Nothing has been measured here"
          description="Query timings and plans come from a server. This portal is showing sample data — connect it to a cronos deployment and every slow query appears here with what would fix it." />
      </>
    )
  }
  if (!canReadPerformance(org, project)) {
    return (
      <>
        <PageHeader title="Performance" />
        <EmptyState title="Only administrators see this page"
          description="Ask an administrator of the organization or of this project for the performance of its queries." />
      </>
    )
  }
  if (recs.isPending || work.isPending) {
    return <p data-testid="performance-loading" className="p-8 text-center text-ink-muted">Loading…</p>
  }
  if (recs.error || work.error) {
    const e = recs.error ?? work.error
    return (
      <EmptyState title="Could not read the audit"
        description={e instanceof Error ? e.message : 'Unknown error.'} />
    )
  }

  return (
    <Audit description={description}
      recommendations={recs.data?.recommendations ?? []}
      queries={work.data?.queries ?? []}
      only={search.project}
      openId={search.fix}
      onOpen={(fix) => void navigate({ to: '/org/performance', search: (s) => ({ project: s.project, fix }) })}
      onOnly={(p) => void navigate({ to: '/org/performance', search: (s) => ({ project: p, fix: s.fix }) })} />
  )
}

function Audit({ description, recommendations, queries, only, openId, onOpen, onOnly }: {
  description: string
  recommendations: Recommendation[]
  queries: WorkloadQuery[]
  only?: string
  openId?: string
  onOpen: (id: string | undefined) => void
  onOnly: (project: string | undefined) => void
}) {
  const [kind, setKind] = useState<string>('')
  const projects = useMemo(() => [...new Set(recommendations.flatMap((r) => r.projects.map((s) => s.project)))].toSorted(),
    [recommendations])
  const shown = recommendations.filter((r) =>
    (!only || r.projects.some((s) => s.project === only)) && (!kind || r.kind === kind))
  const sum = summarize(shown, only ? queries.filter((q) => q.project === only) : queries, DAYS)
  const groups = byDatabase(shown)
  // The open one is kept once a fix for it is made and the list no longer
  // has it, so the drawer can say what happened instead of vanishing.
  const found = recommendations.find((r) => r.id === openId)
  const [kept, setKept] = useState<Recommendation>()
  if (found && found !== kept) setKept(found)
  const open = found ?? (kept?.id === openId ? kept : undefined)
  const rank = new Map(shown.map((r, i) => [r.id, i + 1]))

  return (
    <>
      <PageHeader title="Performance" description={description} />

      <div className="mb-6 grid gap-3 [grid-template-columns:repeat(auto-fit,minmax(min(200px,100%),1fr))]"
        data-testid="performance-summary">
        <StatTile label="Time spent waiting on queries, a week" value={duration(sum.waitingPerWeekMs)} />
        <StatTile label="Could be saved by the fixes below" value={`≈ ${duration(sum.savedPerWeekMs)} / week`} />
        <StatTile label="Databases shared by projects" value={`${sum.shared} of ${sum.databases}`} />
        <StatTile label="Fixes that help more than one project" value={String(sum.crossing)} />
      </div>

      <div className="mb-3 flex flex-wrap items-center justify-end gap-3 text-small text-ink-secondary">
        {projects.length > 1 && (
          <label className="flex items-center gap-2">Project
            <select data-testid="filter-project" value={only ?? ''}
              onChange={(e) => onOnly(e.currentTarget.value || undefined)}
              className="cursor-pointer rounded-md border border-line bg-surface px-2 py-1 text-small text-ink">
              <option value="">All</option>
              {projects.map((p) => <option key={p} value={p}>{p}</option>)}
            </select>
          </label>
        )}
        <label className="flex items-center gap-2">Kind
          <select data-testid="filter-kind" value={kind} onChange={(e) => setKind(e.currentTarget.value)}
            className="cursor-pointer rounded-md border border-line bg-surface px-2 py-1 text-small text-ink">
            <option value="">All</option>
            {[...new Set(recommendations.map((r) => r.kind))].map((k) => <option key={k} value={k}>{k}</option>)}
          </select>
        </label>
      </div>

      {groups.length === 0 ? (
        <EmptyState title="Nothing to change"
          description={`No query in the last ${DAYS} days was slow in a way a change would fix. Plans are read for queries slower than half a second; this fills in as reports are opened and scheduled.`} />
      ) : (
        <section className={CARD} data-testid="performance-groups">
          {groups.map((g) => <Group key={g.database} group={g} rank={rank} top={sum.savedPerWeekMs} onOpen={onOpen} />)}
        </section>
      )}

      <Made only={only} />

      {open && <FixDrawer key={open.id} recommendation={open} queries={queries} onClose={() => onOpen(undefined)} />}
    </>
  )
}

function Group({ group, rank, top, onOpen }: {
  group: DatabaseGroup
  rank: Map<string, number>
  top: number
  onOpen: (id: string) => void
}) {
  return (
    <div data-testid="performance-group">
      <div className="flex flex-wrap items-center gap-2 border-b border-line bg-sunken px-4 py-2.5">
        <span className="font-semibold text-ink">{group.name}</span>
        <span className="text-small text-ink-muted">{group.where}</span>
        <span className="ml-auto flex flex-wrap items-center gap-1.5 text-small text-ink-muted">
          used by {group.projects.map((p) => <Tag key={p} accent>{p}</Tag>)}
          {group.others > 0 && <Tag>+{group.others} more</Tag>}
        </span>
      </div>
      <ul>
        {group.recommendations.map((r) => (
          <Row key={r.id} r={r} n={rank.get(r.id) ?? 0} share={top > 0 ? r.saving.msPerWeek / top : 0}
            onOpen={() => onOpen(r.id)} />
        ))}
      </ul>
    </div>
  )
}

function Row({ r, n, share, onOpen }: { r: Recommendation; n: number; share: number; onOpen: () => void }) {
  return (
    <li data-testid="recommendation"
      className="flex flex-wrap items-center gap-4 border-b border-line px-4 py-3 last:border-b-0">
      <span className="grid size-7 shrink-0 place-items-center rounded-md bg-sunken text-small font-semibold text-ink-secondary">
        {n}
      </span>
      <span className="grid min-w-[220px] flex-1 gap-0.5">
        <span className="font-semibold text-ink">{r.title}</span>
        <span className="text-small text-ink-secondary">{because(r)}</span>
        {alsoHelps(r) && <span className="text-caption text-ink-muted">This fix {alsoHelps(r)}.</span>}
      </span>
      <span className="grid w-40 gap-1">
        <span className="flex items-center gap-2">
          <span className="text-small font-semibold tabular-nums text-ink" data-testid="saving">
            {savingLabel(r)}
          </span>
          <Severity value={r.severity} />
        </span>
        <span className="h-1.5 overflow-hidden rounded-full bg-sunken" aria-hidden>
          <span className="block h-full rounded-full bg-accent" style={{ width: `${Math.max(4, share * 100)}%` }} />
        </span>
      </span>
      <span className="flex w-60 flex-wrap gap-1">
        {r.projects.map((s) => (
          <Tag key={`${s.project}/${s.source}`} accent>
            {r.projects.length > 1 ? `${s.project} ${duration(s.saving.msPerWeek)}` : s.project}
          </Tag>
        ))}
      </span>
      <button type="button" data-testid="show-fix" onClick={onOpen}
        className="ml-auto shrink-0 cursor-pointer rounded-md border border-line bg-surface px-3 py-1.5 text-small
                   font-medium text-ink hover:bg-hover">
        Show fix
      </button>
    </li>
  )
}

/** The fixes made, under the list: whether the last ones worked. */
function Made({ only }: { only?: string }) {
  const applied = useApplied()
  const list = (applied.data?.applied ?? []).filter((a) => !only || a.projects.some((s) => s.project === only))
  return <AppliedList applied={list} />
}
