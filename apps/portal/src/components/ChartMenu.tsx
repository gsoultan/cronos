import { useState, type ReactNode, type RefObject } from 'react'
import type { ChartBlock } from '@cronos/charts'
import { csvOf, download, fileName, pngOf } from '../lib/chartExport'

/**
 * A chart's own menu: full screen, copy it as a picture, and its figures as a
 * CSV file. In the panel's corner, out of the way until it is wanted.
 */
export function ChartMenu({ block, panel }: { block: ChartBlock; panel: RefObject<HTMLElement | null> }) {
  const [said, setSaid] = useState('')
  const [open, setOpen] = useState(false)
  const csv = csvOf(block)
  const isMap = block.chart === 'map'

  const say = (text: string) => { setSaid(text); setTimeout(() => setSaid(''), 2500) }

  async function copy() {
    setOpen(false)
    const png = panel.current && await pngOf(panel.current)
    if (!png) return say('This chart cannot be copied as a picture.')
    try {
      await navigator.clipboard.write([new ClipboardItem({ 'image/png': png })])
      say('Copied')
    } catch {
      // A browser that will not write images to the clipboard still saves one.
      download(png, fileName(block.title, 'png'))
      say('Saved as a picture')
    }
  }

  return (
    <div className="absolute top-2 right-2 z-10 flex items-start gap-2"
      onBlur={(e) => { if (!e.currentTarget.contains(e.relatedTarget as Node)) setOpen(false) }}
      onKeyDown={(e) => { if (e.key === 'Escape') setOpen(false) }}>
      {said && <span role="status" className="text-caption text-ink-muted">{said}</span>}
      <div className="relative">
        <button type="button" aria-label={`More for ${block.title || 'this chart'}`} data-testid="chart-menu"
          aria-haspopup="menu" aria-expanded={open} onClick={() => setOpen(!open)}
          className="cursor-pointer rounded-md px-2 py-0.5 text-ink-muted hover:bg-hover hover:text-ink">
          ⋯
        </button>
        {open && (
          <div role="menu" className="absolute right-0 grid rounded-md border border-line bg-surface py-1 shadow-pop"
            style={{ minWidth: 168 }}>
            <Item onClick={() => { setOpen(false); fullScreen(panel.current) }} testId="chart-fullscreen">Full screen</Item>
            {!isMap && <Item onClick={copy} testId="chart-copy">Copy as picture</Item>}
            {csv && (
              <Item testId="chart-csv"
                onClick={() => { setOpen(false); download(new Blob([csv], { type: 'text/csv' }), fileName(block.title, 'csv')) }}>
                Download CSV
              </Item>
            )}
          </div>
        )}
      </div>
    </div>
  )
}

function Item({ onClick, testId, children }: { onClick: () => void; testId: string; children: ReactNode }) {
  return (
    <button type="button" role="menuitem" data-testid={testId} onClick={onClick}
      className="cursor-pointer px-3 py-1.5 text-left text-small text-ink hover:bg-hover">
      {children}
    </button>
  )
}

/**
 * The chart alone on the screen. Its frame is transparent on the page, so for
 * as long as it is full screen it takes the page's surface and some room;
 * set here rather than as classes every page's stylesheet would carry.
 */
function fullScreen(frame: HTMLElement | null) {
  if (!frame?.requestFullscreen) return
  const was = frame.getAttribute('style') ?? ''
  frame.style.cssText += ';background:var(--color-surface);padding:24px;overflow:auto'
  const done = () => {
    if (document.fullscreenElement) return
    frame.setAttribute('style', was)
    document.removeEventListener('fullscreenchange', done)
  }
  document.addEventListener('fullscreenchange', done)
  frame.requestFullscreen().catch(done)
}
