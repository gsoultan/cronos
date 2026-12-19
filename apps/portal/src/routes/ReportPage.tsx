import { useState } from 'react'
import { Link, useParams } from '@tanstack/react-router'
import { Button, Menu, SegmentedControl } from '@mantine/core'
import { PageHeader } from '../components/PageHeader'
import { StatTile } from '../components/StatTile'
import { ColumnChart } from '../components/ColumnChart'
import { LineChart } from '../components/LineChart'
import { DataTable } from '../components/DataTable'
import { Panel } from '../components/Panel'
import { FilterPanel } from '../components/FilterPanel'
import { EmptyState } from '../components/EmptyState'
import { SharePanel } from '../components/share/SharePanel'
import { AccessPanel } from '../components/share/AccessPanel'
import { useWorkspace } from '../lib/WorkspaceContext'
import {
  canReadPerformance, effectiveRole, type Organization, type Project,
} from '../lib/workspace'
import type { Group } from '../lib/types'
import { datasets, reports } from '../lib/mock'
import {
  billedByMonth, collectionsTrend, invoiceRows, outstandingTrend, overdueCountTrend, STATUSES,
} from '../lib/sampleResult'
import { currency, monthLabel } from '../lib/format'
import { useRowWorker } from '../lib/useRowWorker'
import { useReport, type Comparison } from '../lib/useReport'
import { mapView, markRows, type RunFilters } from '../lib/api'
import { useCatalog } from '../lib/useCatalog'
import { LiveReport } from '../components/LiveReport'
import { ReportFilters } from '../components/ReportFilters'
import { ExplainPanel } from '../components/ExplainPanel'
import { SpeedHint, SpeedPanel } from '../components/performance/SpeedPanel'
import { useReportSpeed } from '../lib/usePerformance'

const EMPTY: Group = { id: 'root', kind: 'group', join: 'and', children: [] }

/**
 * A report, from wherever the numbers actually come from.
 *
 * A dispatcher and nothing else. The two branches have entirely different
 * hooks — one runs a filter worker over four thousand fixture rows, the other
 * runs a query — and putting both in one component would mount the worker for
 * a page that never shows it. React would also have to keep the hook order
 * stable across a branch that changes what a report *is*.
 */
export function ReportPage() {
  const { name } = useParams({ from: '/reports/$name' })
  /* The applied filters live here rather than in ServerReport, because the
     query is keyed on them and the hook has to run before the branch. */
  const [filters, setFilters] = useState<RunFilters>({})
  /* What the stats' changes are measured against, held here for the same
     reason: it is part of the request. */
  const [compare, setCompare] = useState<Comparison>('previous')
  const live = useReport(name, filters, compare)

  if (live.live) {
    return <ServerReport name={name} filters={filters} onFilter={setFilters} query={live}
      compare={compare} onCompare={setCompare} />
  }
  return <SampleReport name={name} />
}

function SampleReport({ name }: { name: string }) {
  const report = reports.find((r) => r.name === name)
  const dataset = datasets.find((d) => d.name === report?.dataset)
  const [filter, setFilter] = useState<Group>(EMPTY)
  const [sharing, setSharing] = useState(false)

  /* Filtering four thousand rows on every keystroke belongs off the main
     thread. The worker keeps the rows and returns totals plus a page. */
  const result = useRowWorker({
    rows: invoiceRows as unknown as Record<string, unknown>[],
    fields: dataset?.fields ?? [],
    filter,
    sum: ['total'],
    count: [{ field: 'status', equals: 'Overdue' }],
  })

  if (!report || !dataset) {
    return (
      <EmptyState title="That report does not exist"
        description="It may have been renamed or deleted."
        action={<Button component={Link} to="/">Back to reports</Button>} />
    )
  }

  /* Aggregates come from the whole filtered set, not the page on screen. */
  const billed = result.sums.total ?? 0
  const overdueCount = result.counts['status=Overdue'] ?? 0
  const outstanding = billed * 0.11

  return (
    <>
      <PageHeader
        eyebrow={report.folder}
        title={report.label}
        description={report.description}
        actions={
          <>
            <Menu shadow="md" position="bottom-end">
              <Menu.Target><Button variant="default">Export</Button></Menu.Target>
              <Menu.Dropdown>
                <Menu.Item>PDF — print-ready statement</Menu.Item>
                <Menu.Item>Excel — one row per invoice</Menu.Item>
                <Menu.Item>CSV — raw data</Menu.Item>
              </Menu.Dropdown>
            </Menu>
            <Button variant="default" onClick={() => setSharing((v) => !v)}
              data-testid="share-button">Share</Button>
            <Button>Schedule</Button>
          </>
        }
      />

      {sharing && (
        <div className="mb-6">
          <SharePanel reportName={report.name} reportLabel={report.label} projectName={report.folder}
            outputs={report.outputs} onClose={() => setSharing(false)} />
        </div>
      )}

      <FilterPanel fields={dataset.fields} value={filter} onChange={setFilter} onApply={() => {}} />

      {result.total === 0 ? (
        <EmptyState
          title="No rows match these filters"
          description="Try removing a condition — the filter summary above shows what is being applied."
          action={<Button variant="default" onClick={() => setFilter(EMPTY)}>Clear all filters</Button>}
        />
      ) : (
        <>
          {/* The hero carries no sparkline: a 12-point line beside a 48px
              figure reads as debris, and the number is the headline. */}
          <div className="mb-6 grid gap-3 [grid-template-columns:repeat(auto-fit,minmax(min(200px,100%),1fr))]">
            <StatTile hero label="Total billed" value={currency(billed)}
              delta={6.4} deltaPeriod="last month" />
            <StatTile label="Outstanding" value={currency(outstanding)}
              delta={12.1} deltaPeriod="last month" upIsGood={false}
              trend={outstandingTrend} />
            <StatTile label="Overdue invoices" value={overdueCount.toLocaleString('en')}
              delta={-3.2} deltaPeriod="last month" upIsGood={false}
              trend={overdueCountTrend} />
            <StatTile label="Collection rate" value="95.6%"
              delta={2.5} deltaPeriod="last month"
              trend={collectionsTrend.map((c) => c.value)} />
          </div>

          <div className="mb-6 grid gap-3 [grid-template-columns:repeat(auto-fit,minmax(min(400px,100%),1fr))]">
            <ColumnChart title="Billed by month" subtitle="Split by invoice status"
              data={billedByMonth} series={STATUSES} labelText={monthLabel} />
            <LineChart title="Collection rate" subtitle="Share of invoices paid within terms"
              data={collectionsTrend} target={{ value: 93, label: 'Target' }} />
          </div>

          <Panel title="Invoices" flush
            meta={<span data-testid="row-meta">
              {result.total.toLocaleString('en')} rows
              {result.offloaded && (
                <span className="ml-2 text-ink-muted">
                  filtered in {result.ms < 1 ? '<1' : result.ms}ms, off the main thread
                </span>
              )}
            </span>}>
            <DataTable fields={dataset.fields} rows={result.rows}
              totalLabel={`${result.total.toLocaleString('en')} rows · ${currency(billed)} total`} />
          </Panel>
        </>
      )}
    </>
  )
}

/** A report as the server computed it, with the states a request can be in. */
function ServerReport({ name, filters, onFilter, query, compare, onCompare }: {
  compare: Comparison
  onCompare: (next: Comparison) => void
  name: string
  filters: RunFilters
  onFilter: (next: RunFilters) => void
  query: ReturnType<typeof useReport>
}) {
  const { org, project } = useWorkspace()
  /* One Share button for both questions — who outside this project gets a
     copy, and who inside it may open the original. They were two buttons, and
     "Access" beside "Share" left somebody guessing which one answered "who can
     see this". The access tab is labelled for what it holds, so an
     administrator looking for it reads its name on the first click. */
  const [sharing, setSharing] = useState(false)
  /* A phone's filter bar, unfolded or not. Here because the bar itself is
     replaced by the loading state each time a pick re-runs the report. */
  const unfolded = useState(false)
  /* One panel under the header at a time: both push the report down, and
     two open at once put the figures being asked about off the screen. */
  const [explaining, setExplaining] = useState(false)
  /* How long it takes to open, for those who may read the project's
     performance; one more panel under the header, one at a time. */
  const readsSpeed = canReadPerformance(org, project)
  const speed = useReportSpeed(name, readsSpeed)
  const [speeding, setSpeeding] = useState(false)
  const only = (panel: 'share' | 'explain' | 'speed') => {
    setSharing((v) => panel === 'share' && !v)
    setExplaining((v) => panel === 'explain' && !v)
    setSpeeding((v) => panel === 'speed' && !v)
  }

  /* The report's own outputs, not the three the format supports. Offering PDF
     for a report that has only an interactive profile produces a refusal from
     the server after somebody has typed the recipients — which is where this
     was found. */
  const catalog = useCatalog()
  const outputs = catalog.data?.reports.find((r) => r.name === name)?.outputs ?? []
  /* Offered only where the server has a model to ask. Without one the route
     does not exist, and a button that can only fail is worse than none. */
  const canExplain = catalog.data?.explain === true

  if (query.isPending) {
    return <p data-testid="report-loading" className="p-8 text-center text-ink-muted">Loading…</p>
  }
  /* Only when there is nothing to show. A screen that has drawn the report and
     fails to update it — the network blinked, a source restarted — keeps what
     it has and tries again on the next interval, rather than replacing a wall
     dashboard with an error page. */
  if (query.error && !query.data) {
    /* The server's own sentence. It is the only party that knows whether this
       was an expired token or a report that does not exist. */
    return (
      <EmptyState title="This report could not be run"
        description={query.error instanceof Error ? query.error.message : 'Unknown error.'}
        action={<Button component={Link} to="/">Back to reports</Button>} />
    )
  }
  if (!query.data) return null

  return (
    <>
      {/* No identifier over the title. It is in the address bar and the
          editor, and above the heading it was the first thing read on a page
          that is about the report, not its file name. */}
      <PageHeader title={query.data.title}
        description={query.data.description}
        /* Here and not in the sample branch: editing loads the stored
           definition, and a sample report has none — an Edit button there
           would open a form claiming to change something that exists only in
           this browser tab.

           renderRoot rather than `component={Link}`: the polymorphic prop
           erases the router's path types, and `params` stops being checked
           against the route it belongs to. */
        actions={
          <>
            {canExplain && (
              <Button variant="default" data-testid="explain-button"
                onClick={() => only('explain')}>Ask AI</Button>
            )}
            {readsSpeed && speed.data && (
              <Button variant="default" data-testid="speed-button" onClick={() => only('speed')}>Speed</Button>
            )}
            <Button variant="default" onClick={() => only('share')}
              data-testid="share-button">Share</Button>
            <Button variant="default" renderRoot={(props) => (
              <Link to="/reports/$name/edit" params={{ name }} {...props} />
            )}>Edit</Button>
          </>
        } />

      {sharing && (
        <div className="mb-6">
          {/* The report's own name, not its title: a share is recorded against
              the definition, and the title is what somebody renamed it to this
              morning. */}
          <SharePanel reportName={name} reportLabel={query.data.title}
            projectName={name} outputs={outputs}
            onClose={() => setSharing(false)}
            /* Only for somebody who can change it. The endpoints behind it
               refuse everybody else on their own, so this is about not
               offering a control that can only say no. */
            access={administers(org, project)
              ? <AccessPanel report={name} canAdmin bare /> : undefined} />
        </div>
      )}
      {speed.data && !speeding && <SpeedHint speed={speed.data} onOpen={() => only('speed')} />}
      {speeding && speed.data && (
        <div className="mb-6">
          <SpeedPanel speed={speed.data} order={query.data.blocks.map((b) => b.title ?? '')} />
        </div>
      )}
      {explaining && (
        <div className="mb-6">
          <ExplainPanel reportName={name} reportLabel={query.data.title}
            blocks={query.data.blocks} filters={filters}
            onClose={() => setExplaining(false)} />
        </div>
      )}
      {/* The filters the report declares. Present here for the first time:
          the server has always returned them and always accepted values, and
          the connected portal never drew a control. */}
      <ReportFilters filters={query.data.filters ?? []} value={filters} onApply={onFilter}
        unfolded={unfolded} />
      {query.data.blocks.some((b) => 'trend' in b && !!b.trend?.length) && (
        <CompareWith value={compare} onChange={onCompare} />
      )}

      <LiveReport view={query.data} applied={Object.keys(filters)}
        mapView={(ask, signal) => mapView(name, ask, filters, signal)}
        rows={(ask, signal) => markRows(name, ask, filters, signal)}
        filter={(key, v) => {
          // A region clicked, or a map's view: applied as the filter bar
          // would apply it, which re-runs the report.
          const next = { ...filters }
          if (v) next[key] = v as RunFilters[string]
          else delete next[key]
          onFilter(next)
        }} />
    </>
  )
}

/**
 * Whether the signed-in person may change who sees a report.
 *
 * The workspace's own rule rather than a second reading of the session, and
 * that is the fix as much as the control is: this compared the project role
 * to 'admin' or 'owner' — two spellings, one of which is an organisation role
 * that never appears in that field — so an owner of the organisation, who
 * holds project administrator in every project in it, was shown nothing.
 * effectiveRole is where that rule lives and is what the server's
 * principal.effective() does.
 *
 * Read from the session rather than asked of the server, because the panel it
 * gates is a convenience: the endpoints behind it refuse a non-administrator
 * on their own, so the worst a stale role here can do is show somebody a
 * control that then says no.
 */
function administers(org: Organization, project: Project): boolean {
  return effectiveRole(org, project) === 'admin'
}

/**
 * What the stat tiles' changes are measured against. Offered only where a
 * tile has a trend, because nothing else on a report reports a change.
 *
 * Last year is the question a monthly figure is most often asked — "better
 * than last October?" — and the one the period before cannot answer: October
 * against September is the season as much as the business.
 */
function CompareWith({ value, onChange }: { value: Comparison; onChange: (c: Comparison) => void }) {
  return (
    <div className="mb-4 flex flex-wrap items-center gap-2" data-testid="compare-with">
      <span className="text-caption font-medium text-ink-secondary" id="compare-with">
        Changes compared with
      </span>
      <SegmentedControl size="xs" aria-labelledby="compare-with" value={value}
        onChange={(v) => onChange(v as Comparison)}
        data={[
          { value: 'previous', label: 'Period before' },
          { value: 'year', label: 'Same period last year' },
        ]} />
    </div>
  )
}
