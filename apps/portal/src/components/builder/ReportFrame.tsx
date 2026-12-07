import { useLayoutEffect, useRef, useState, type ReactNode } from 'react'
import { useMeasure } from '../../lib/useMeasure'

/** Which reader the canvas and the preview are drawn for. */
export type Device = 'desktop' | 'phone'

/** A phone's width in CSS pixels: the narrow end of the phones in use. */
export const PHONE_WIDTH = 390

/**
 * The report, laid out at the width a reader will read it at, and scaled to
 * the room the editor has for it.
 *
 * The canvas sits between the block list and the inspector, so it is a good
 * deal narrower than the report: two charts that share a row on the page had
 * no room to share one on the canvas and stacked, and the canvas was a report
 * at a width nobody reads it at. Laid out at the report's width and drawn
 * smaller, every row breaks where the report's does.
 *
 * Scaled with a transform rather than `zoom`: a transform leaves layout alone,
 * so a chart measuring its container measures the report's width, which is
 * the width it draws its axis for. The frame takes the scaled height, or the
 * scroller would scroll through the space the unscaled report would take.
 *
 * Never scaled up: where the editor is as wide as the report — a phone, where
 * the editor stacks — the frame is the report at its own size.
 */
export function ReportFrame({ width, device, children, onBackground }: {
  /** The width the report is read at on a desktop: the preview's. */
  width: number
  device: Device
  children: ReactNode
  /** A click on the frame itself — its padding, the room around a phone —
   *  rather than on anything drawn in it. */
  onBackground?: () => void
}) {
  const [outer, room] = useMeasure<HTMLDivElement>()
  const inner = useRef<HTMLDivElement | null>(null)
  const [height, setHeight] = useState(0)

  useLayoutEffect(() => {
    const el = inner.current
    if (!el) return
    const ro = new ResizeObserver(() => setHeight(el.offsetHeight))
    ro.observe(el)
    return () => ro.disconnect()
  }, [])

  const phone = device === 'phone'
  const target = phone ? PHONE_WIDTH : Math.max(width, room)
  const scale = room > 0 ? Math.min(1, room / target) : 1
  return (
    <div ref={outer} className="min-h-full" data-testid="report-frame" data-device={device}
      onClick={(e) => {
        if (onBackground && (e.target === e.currentTarget || e.target === inner.current)) onBackground()
      }}
      data-scale={scale.toFixed(3)}
      style={{ height: height ? Math.ceil(height * scale) : undefined }}>
      {/* The report page's padding — 16px, 32px from 768 — answering to the
          frame's width and not the window's: a phone frame on a desktop is a
          phone. */}
      <div ref={inner}
        className={`origin-top-left ${phone ? 'mx-auto border-x border-line' : ''}`}
        style={{
          width: target, transform: scale < 1 ? `scale(${scale})` : undefined,
          padding: target >= 768 ? 32 : 16,
        }}>
        {children}
      </div>
    </div>
  )
}
