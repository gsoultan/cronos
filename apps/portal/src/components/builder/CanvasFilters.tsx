import { useQuery } from '@tanstack/react-query'
import { ReportFilters } from '../ReportFilters'
import { previewReport } from '../../lib/api'
import { useSettled } from './ServerPreview'

/** As the canvas and the preview wait before drawing again. */
const SETTLE_MS = 600

/**
 * The report's filter bar, on the canvas, where the report draws it.
 *
 * The server's, not one assembled here: the server decides which control a
 * filter is operated by when the author named none, and a bar guessed in the
 * browser would be a second answer to that. Asked under the preview's own
 * key, so the draft drawn here is the draft Preview opens with, from memory.
 *
 * A picture of the bar: on the canvas a click selects, it does not filter.
 */
export function CanvasFilters({ draft: typed }: { draft: string }) {
  const draft = useSettled(typed, SETTLE_MS)
  const view = useQuery({
    queryKey: ['preview-report', draft, {}],
    queryFn: ({ signal }) => previewReport(draft, signal, {}),
    refetchOnWindowFocus: false,
    staleTime: 60_000,
    retry: false,
  })
  const filters = view.data?.filters ?? []
  if (filters.length === 0) return null
  return (
    <div className="pointer-events-none" aria-hidden data-testid="canvas-filters">
      <ReportFilters filters={filters} value={{}} onApply={() => {}} />
    </div>
  )
}
