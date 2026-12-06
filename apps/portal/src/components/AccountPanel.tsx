import { Link } from '@tanstack/react-router'
import { Icon } from './Icon'
import { endSession, type SignedInUser } from '../lib/api'

interface Props {
  me: SignedInUser | null
  theme: 'light' | 'dark'
  onToggleTheme: () => void
}

const ITEM = `flex w-full cursor-pointer items-center gap-2 rounded-md px-2.5 py-1.5 text-left
              text-body text-ink no-underline hover:bg-hover`

/**
 * The account menu's open panel: who is signed in, their account, the theme,
 * and leaving. Loaded when first opened, because the header is in the eager
 * bundle and this is opened a few times a day at most.
 */
export function AccountPanel({ me, theme, onToggleTheme }: Props) {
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
      <button type="button" role="menuitem" onClick={onToggleTheme} className={ITEM}
        aria-label={`Switch to ${theme === 'light' ? 'dark' : 'light'} theme`}>
        <Icon name={theme === 'light' ? 'moon' : 'sun'} className="size-4 text-ink-muted" />
        {theme === 'light' ? 'Dark theme' : 'Light theme'}
      </button>
      {me && (
        <button type="button" role="menuitem" onClick={() => void endSession()}
          data-testid="sign-out" className={`${ITEM} border-t border-line`}>
          <Icon name="sign-out" className="size-4 text-ink-muted" />Sign out
        </button>
      )}
    </div>
  )
}
