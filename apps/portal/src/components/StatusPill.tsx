/**
 * Status colours are reserved and never reused as series colours, and they
 * always ship with a label — colour never carries the meaning alone.
 */
const TONE: Record<string, string> = {
  Paid: 'bg-good/15 text-delta-good',
  Delivered: 'bg-good/15 text-delta-good',
  Sent: 'bg-accent-wash text-ink',
  'In transit': 'bg-accent-wash text-ink',
  Draft: 'bg-sunken text-ink-secondary',
  Overdue: 'bg-critical/15 text-delta-bad',
  Delayed: 'bg-serious/20 text-ink',
  Online: 'bg-good/15 text-delta-good',
  Offline: 'bg-critical/15 text-delta-bad',
}

/** like: a status above whose colour this one takes, for a label of its own. */
export function StatusPill({ value, like }: { value: string; like?: string }) {
  return (
    <span className={`inline-flex items-center gap-1 rounded-full px-2 py-px text-micro
                      font-medium ${TONE[like ?? value] ?? 'bg-sunken text-ink-secondary'}`}>
      {value}
    </span>
  )
}

/** A neutral label chip — outputs, roles, counts. */
export function Tag({ children, accent, title }: {
  children: React.ReactNode
  accent?: boolean
  /** The longer form, for a tag whose short words leave a detail out. */
  title?: string
}) {
  return (
    <span title={title} className={`rounded-full px-2 py-px text-micro font-medium ${
      accent ? 'bg-accent-wash text-ink' : 'bg-sunken text-ink-secondary'
    }`}>
      {children}
    </span>
  )
}
