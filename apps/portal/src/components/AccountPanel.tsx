import { Link } from '@tanstack/react-router'
import { useQuery } from '@tanstack/react-query'
import { Icon } from './Icon'
import { connected, endSession, type SignedInUser } from '../lib/api'
import { platformSelf } from '../lib/platformSelf'

interface Props {
  me: SignedInUser | null
  theme: 'light' | 'dark'
  onToggleTheme: () => void
}

const ITEM = `flex w-full cursor-pointer items-center gap-2 rounded-md px-2.5 py-1.5 text-left
              text-body text-ink no-underline hover:bg-hover`

/**
 * The account menu's open panel: who is signed in, their account, the theme,
 * what cronos is, and leaving. Loaded when first opened, because the header is in the eager
 * bundle and this is opened a few times a day at most.
 *
 * The platform console is offered here, to its administrators only, rather
 * than in the tenant's menu: it is about the deployment and not about the
 * organisation on screen. Asked of the server the first time the panel opens,
 * and remembered for the session.
 */
export function AccountPanel({ me, theme, onToggleTheme }: Props) {
  const platform = useQuery({
    queryKey: ['platform-self'], queryFn: platformSelf,
    enabled: connected() && me !== null, staleTime: Number.POSITIVE_INFINITY,
  })
  return (
    <div role="menu" aria-label="Your account"
      className="absolute top-10 right-0 z-60 grid w-60 gap-0.5 rounded-lg border border-line
                 bg-surface p-1.5 shadow-pop">
      {me && (
        <div className="border-b border-line px-2.5 pt-1 pb-2">
          <p className="truncate text-body font-medium text-ink">{me.name || me.email}</p>
          {me.name && <p className="truncate text-caption text-ink-muted">{me.email}</p>}
        </div>
      )}
      <Link to="/account" role="menuitem" data-testid="account-link" className={ITEM}>
        <Icon name="user" className="size-4 text-ink-muted" />Your account
      </Link>
      {platform.data && (
        <Link to="/platform/$" params={{ _splat: '' }} role="menuitem" data-testid="platform-link" className={ITEM}>
          <Icon name="settings" className="size-4 text-ink-muted" />Platform console
        </Link>
      )}
      <button type="button" role="menuitem" onClick={onToggleTheme} className={ITEM}
        aria-label={`Switch to ${theme === 'light' ? 'dark' : 'light'} theme`}>
        <Icon name={theme === 'light' ? 'moon' : 'sun'} className="size-4 text-ink-muted" />
        {theme === 'light' ? 'Dark theme' : 'Light theme'}
      </button>
      <Link to="/about" role="menuitem" data-testid="about-link" className={ITEM}>
        <InfoIcon />About cronos
      </Link>
      {me && (
        <button type="button" role="menuitem" onClick={() => void endSession()}
          data-testid="sign-out" className={`${ITEM} border-t border-line`}>
          <Icon name="sign-out" className="size-4 text-ink-muted" />Sign out
        </button>
      )}
    </div>
  )
}

/* An "i" in a circle, drawn here rather than in Icon's set: that set is in the
   first screen's bundle, and this panel is not. Same grid and stroke. */
function InfoIcon() {
  return (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={1.75}
      strokeLinecap="round" aria-hidden className="size-4 shrink-0 text-ink-muted">
      <circle cx="12" cy="12" r="9" />
      <path d="M12 11v5M12 8h.01" />
    </svg>
  )
}
