import type { Recommendation } from '../../lib/api'

/* The status colours, each beside its word, so colour never carries the
   meaning alone — the same pairing StatusPill makes. */
const TONE: Record<Recommendation['severity'], string> = {
  high: 'bg-critical/15 text-delta-bad',
  medium: 'bg-serious/20 text-ink',
  low: 'bg-sunken text-ink-secondary',
}

const WORD: Record<Recommendation['severity'], string> = { high: 'High', medium: 'Medium', low: 'Low' }

export function Severity({ value, children }: { value: Recommendation['severity']; children?: React.ReactNode }) {
  return (
    <span data-testid="severity"
      className={`inline-flex items-center gap-1 rounded-full px-2 py-px text-micro font-medium ${TONE[value]}`}>
      {WORD[value]}{children}
    </span>
  )
}
