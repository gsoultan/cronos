import { useEffect, useRef, useState } from 'react'

/**
 * A hand-built dropdown's behaviour: open and closed, closing on a click
 * elsewhere and on Escape, focus returned to the trigger, and the arrow keys
 * walking the items.
 *
 * Shared by the two switchers in the header. Hand-built rather than Mantine's
 * Menu because the header is in the eager bundle on every page load, and the
 * library's menu costs ~90 KB there.
 */
export function useMenu<T extends HTMLElement = HTMLButtonElement>() {
  const [open, setOpen] = useState(false)
  const root = useRef<HTMLDivElement>(null)
  const trigger = useRef<T>(null)

  useEffect(() => {
    if (!open) return
    function onPointerDown(e: MouseEvent) {
      if (!root.current?.contains(e.target as Node)) setOpen(false)
    }
    function onKeyDown(e: KeyboardEvent) {
      if (e.key === 'Escape') {
        setOpen(false)
        trigger.current?.focus()   // never strand focus in a closed menu
      }
    }
    document.addEventListener('pointerdown', onPointerDown)
    document.addEventListener('keydown', onKeyDown)
    return () => {
      document.removeEventListener('pointerdown', onPointerDown)
      document.removeEventListener('keydown', onKeyDown)
    }
  }, [open])

  /* Arrow keys walk the options; the lists are short enough that a roving
     tabindex would be more machinery than it earns. */
  function onListKeyDown(e: React.KeyboardEvent<HTMLElement>) {
    if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return
    e.preventDefault()
    const items = [...(root.current?.querySelectorAll<HTMLElement>('[role="menuitem"]') ?? [])]
    const i = items.indexOf(document.activeElement as HTMLElement)
    const next = e.key === 'ArrowDown' ? i + 1 : i - 1
    items[(next + items.length) % items.length]?.focus()
  }

  function close() {
    setOpen(false)
    trigger.current?.focus()
  }

  return { open, setOpen, close, root, trigger, onListKeyDown }
}
