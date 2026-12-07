import { useEffect, useState } from 'react'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { Button, SegmentedControl } from '@mantine/core'
import { LiveReport } from '../LiveReport'
import { ReportFilters } from '../ReportFilters'
import { previewReport, type RunFilters } from '../../lib/api'
import { previewDocument } from '../../lib/previewDocument'
import { useSettled } from './ServerPreview'
import { ReportFrame, type Device } from './ReportFrame'

export type PreviewMedium = 'screen' | 'pdf'

/** As the canvas waits before drawing a block again. */
const SETTLE_MS = 600

interface Props {
  /** The draft as a save would publish it. */
  draft: string
  /** The same draft with its blocks in a paginated output — see paperOf. */
  paper: string
  /** For the downloaded file's name. */
  slug: string
  medium: PreviewMedium
  onMedium: (m: PreviewMedium) => void
  /** On screen, for a desktop or a phone: the canvas's choice, kept. */
  device: Device
}

/**
 * The whole report, unsaved, as somebody opening it would see it.
 *
 * The canvas already draws each block from the server, but a canvas is not a
 * report: it has selection outlines, no filter bar and spans chosen for
 * editing. This is the page itself — the same title, filter bar and
 * `LiveReport` the report page draws — and the PDF a schedule would attach,
 * typeset from the same blocks.
 *
 * Both are read as the signed-in author, through the server's own row scope,
 * so neither shows a row the published report would not show them. Nothing is
 * saved by looking.
 */
export function ReportPreview({ draft: typed, paper: typedPaper, slug, medium, onMedium, device }: Props) {
  /* The toolbar stays live while previewing, so a title being typed is not a
     render a keystroke. */
  const draft = useSettled(typed, SETTLE_MS)
  const paper = useSettled(typedPaper, SETTLE_MS)
  /* Asked for only once PDF is chosen: typesetting is the dearest render
     there is, and most looks at a draft are at the screen. */
  const doc = useQuery({
    queryKey: ['preview-document', paper],
    queryFn: ({ signal }) => previewDocument(paper, signal),
    enabled: medium === 'pdf',
    refetchOnWindowFocus: false,
    staleTime: 60_000,
    retry: false,
  })
  const url = useObjectUrl(doc.data)
  const filename = `${slug || 'report'}-preview.pdf`
  return (
    <section data-testid="report-preview" aria-label="Report preview"
      className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-lg border border-line bg-plane">
      <div className="flex flex-wrap items-center gap-3 border-b border-line bg-surface px-4 py-2">
        <SegmentedControl size="xs" value={medium} onChange={(v) => onMedium(v as PreviewMedium)}
          aria-label="Preview as" data-testid="preview-medium"
          data={[{ value: 'screen', label: 'On screen' }, { value: 'pdf', label: 'PDF' }]} />
        <p className="text-caption text-ink-muted">
          Unsaved draft, drawn with your data access. Nothing is published until you save.
        </p>
        {medium === 'pdf' && url && (
          <Button size="compact-sm" variant="subtle" component="a" href={url} download={filename}
            className="ml-auto">
            Download PDF
          </Button>
        )}
      </div>
      {medium === 'screen' ? <OnScreen draft={draft} device={device} />
        : doc.error ? <Refused message={doc.error.message} />
          : url ? <OnPaper url={url} filename={filename} />
            : <Waiting what="Typesetting the PDF…" />}
    </section>
  )
}

/** The report page, as a reader would open it. */
function OnScreen({ draft, device }: { draft: string; device: Device }) {
  const [filters, setFilters] = useState<RunFilters>({})
  const view = useQuery({
    // The draft and the filters are the key, so returning to a layout already
    // seen is drawn from memory; the cache is emptied with the session.
    queryKey: ['preview-report', draft, filters],
    queryFn: ({ signal }) => previewReport(draft, signal, filters),
    placeholderData: keepPreviousData,
    refetchOnWindowFocus: false,
    staleTime: 60_000,
    retry: false,
  })

  if (view.error) return <Refused message={view.error.message} />
  if (!view.data) return <Waiting what="Drawing the report…" />
  return (
    <div className="min-h-0 flex-1 overflow-auto">
      <ReportFrame width={0} device={device}>
        {/* The frame pads it, as it pads the canvas. */}
        <div style={{ maxWidth: 1536 }} className={`mx-auto transition-opacity
                         ${view.isFetching ? 'opacity-60' : ''}`} aria-busy={view.isFetching}>
          {/* The report page's heading, at the report page's size: the title is
              what a reader reads first, so it is previewed as they will see it. */}
          <header className="mb-6">
            <h1 className="text-display font-semibold tracking-tight text-ink">{view.data.title}</h1>
            {view.data.description && (
              <p className="mt-2 max-w-[60ch] text-ink-secondary">{view.data.description}</p>
            )}
          </header>
          <ReportFilters filters={view.data.filters ?? []} value={filters} onApply={setFilters} />
          <LiveReport view={view.data} applied={Object.keys(filters)}
            filter={(key, v) => {
              const next = { ...filters }
              if (v) next[key] = v as RunFilters[string]
              else delete next[key]
              setFilters(next)
            }} />
        </div>
      </ReportFrame>
    </div>
  )
}

/**
 * The PDF, in the browser's own viewer.
 *
 * The browser's rather than one shipped in the bundle: it pages, zooms, prints
 * and saves already, and costs nothing to load. It is a document this page
 * fetched with its own credentials and handed over as a blob, so the viewer
 * holds no session and asks the server for nothing.
 */
function OnPaper({ url, filename }: { url: string; filename: string }) {
  return (
    <object data={url} type="application/pdf" aria-label="PDF preview"
      data-testid="preview-pdf" className="min-h-0 w-full flex-1">
      {/* Where the browser has no viewer of its own. */}
      <div className="grid h-full place-items-center p-8 text-center">
        <p className="max-w-[44ch] text-small text-ink-secondary">
          This browser does not show PDFs inline.{' '}
          <a className="text-accent underline" href={url} download={filename}>Download the preview</a>
          {' '}to open it.
        </p>
      </div>
    </object>
  )
}

/** Why the server would not draw it: its own sentence, which says what to fix. */
function Refused({ message }: { message: string }) {
  return (
    <div className="grid flex-1 place-items-center p-8">
      <div role="alert" data-testid="preview-refused"
        className="max-w-[60ch] rounded-lg border border-line bg-surface px-4 py-4 shadow-card">
        <p className="text-small font-semibold text-ink">This draft cannot be drawn yet</p>
        <p className="mt-1 text-small text-ink-secondary">{message}</p>
      </div>
    </div>
  )
}

function Waiting({ what }: { what: string }) {
  return (
    <div className="grid flex-1 place-items-center p-8" aria-busy>
      <p className="text-small text-ink-muted">{what}</p>
    </div>
  )
}

/** A URL for a blob, revoked when the blob is replaced or the view closes. */
function useObjectUrl(blob: Blob | undefined): string | null {
  const [url, setUrl] = useState<string | null>(null)
  useEffect(() => {
    if (!blob) return setUrl(null)
    const next = URL.createObjectURL(blob)
    setUrl(next)
    return () => URL.revokeObjectURL(next)
  }, [blob])
  return url
}
