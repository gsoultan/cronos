import { useQuery } from '@tanstack/react-query'
import { PageHeader } from '../components/PageHeader'
import { call, connected } from '../lib/api'

const CARD = 'mb-4 overflow-hidden rounded-lg border border-line bg-surface shadow-card'
const HEAD = 'border-b border-line p-4'

/** Who holds the copyright, exactly as it is written in every source file. */
export const COPYRIGHT = 'Copyright © 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>'

/** What cronos does, one line a part. */
export const PARTS: { title: string; text: string }[] = [
  {
    title: 'Reports and dashboards',
    text: 'One definition, kept as a file and versioned, gives a typeset PDF, an interactive dashboard and a spreadsheet.',
  },
  {
    title: 'Charts and maps',
    text: 'Tables, pivots and more than thirty chart types, from bars and lines to sankeys, cohorts and forecasts, and maps a reader can zoom through.',
  },
  {
    title: 'Data sources',
    text: 'Postgres, MySQL, SQL Server and ClickHouse through the caduceus drivers, spreadsheets from Excel, Google Sheets and Synology, and joins across them.',
  },
  {
    title: 'Governed queries',
    text: 'Parameters are bound, never pasted into SQL, and row-level security narrows every read to what the reader may see.',
  },
  {
    title: 'Schedules and delivery',
    text: 'Reports run on a schedule, one document per recipient, and go out by email, to object storage, an SFTP folder or a signed webhook.',
  },
  {
    title: 'Workers',
    text: 'An organization’s reports served at its own address, by machines the platform enrols and keeps in step.',
  },
  {
    title: 'Embedding',
    text: 'A report placed inside another application as a single element, opened with a token that application’s own backend signs.',
  },
]

interface Build { name: string; version: string }

/** Which build of cronos is answering. Here rather than in lib/api, because only this page asks. */
function about() {
  return call<Build>('/v1/about')
}

/**
 * About cronos: what it is, which build is answering, and whose it is.
 *
 * The version is the server's, not the portal's: it is the build somebody is
 * asked for when they report a problem, and it is the one that answers.
 */
export function AboutPage() {
  const live = connected()
  const build = useQuery({ queryKey: ['about'], queryFn: about, enabled: live, staleTime: Number.POSITIVE_INFINITY })

  return (
    <>
      <PageHeader title="About cronos"
        description="A report engine and repository. Definitions are files, queries are governed, and a report can be embedded in someone else’s application." />

      <section className={CARD} data-testid="about-version">
        <dl className="flex flex-wrap items-baseline gap-4 p-4 text-body">
          <dt className="text-ink-secondary">Version</dt>
          <dd className="font-mono text-ink" data-testid="about-version-value">
            {!live ? 'Sample portal, not connected to a server'
              : build.data ? build.data.version
                : build.isError ? 'Could not be read' : 'Reading…'}
          </dd>
        </dl>
      </section>

      <section className={CARD}>
        <div className={HEAD}>
          <h2 className="text-lead font-semibold text-ink">What it does</h2>
        </div>
        <ul className="grid gap-4 p-4 sm:grid-cols-2">
          {PARTS.map((p) => (
            <li key={p.title}>
              <p className="font-medium text-ink">{p.title}</p>
              <p className="mt-1 text-small text-ink-secondary">{p.text}</p>
            </li>
          ))}
        </ul>
      </section>

      <p className="text-small text-ink-muted" data-testid="about-copyright">{COPYRIGHT}</p>
    </>
  )
}
